import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { api, type AccountSummary, type BillHistory, type BillPoint, type BillRecord,
  type ProfileItem, type RechargeRecord, type UsageRecord } from "./api";
import { CACHE_MS, mergeBills, mergePoints, pageDecision, profileKey,
  sliceBills, type HistoryKind } from "./history";
import { acceptPage, monthlyPayments, usageTotals, type Book } from "./trends";

type Prompt = (label: string, action: (password?: string) => Promise<void>) => void;
type Notice = (tone: "info" | "error", text: string) => void;
type Books = { usage: Book<UsageRecord>; recharges: Book<RechargeRecord> };
function emptyBooks(): Books {
  return { usage: new Map(), recharges: new Map() };
}
type Page = { page: number; last: number | null; loaded: boolean; notice: string; error: string };
type Bills = {
  details: BillRecord[];
  points: BillPoint[];
  page: Page;
  skipped: number;
  queried: string;
  revision: string;
  seen: Map<number, string>;
};

function emptyPage(): Page {
  return { page: 1, last: null, loaded: false, notice: "", error: "" };
}
function emptyBills(): Bills {
  return { details: [], points: [], page: emptyPage(), skipped: 0, queried: "", revision: "", seen: new Map() };
}

export function useAccountHistory(
  profile: ProfileItem | null, profiles: ProfileItem[], authenticated: boolean,
  visible: boolean, prompt: Prompt, notify: Notice,
) {
  const name = profile?.name ?? "";
  const scope = authenticated && profile ? profileKey(name, profile.username) : "";
  const [account, setAccount] = useState<AccountSummary | null>(null);
  const [kind, setKind] = useState<HistoryKind>("usage");
  const [usage, setUsage] = useState<UsageRecord[]>([]);
  const [payments, setPayments] = useState<RechargeRecord[]>([]);
  const [traffic, setTraffic] = useState(() => usageTotals(new Map()));
  const [paymentsTrend, setPaymentsTrend] = useState(() => monthlyPayments(new Map()));
  const [views, setViews] = useState({
    usage: { collapsed: false, alternate: false },
    bills: { collapsed: false, alternate: false },
    recharges: { collapsed: false, alternate: false },
  });
  const [pages, setPages] = useState({ usage: emptyPage(), recharges: emptyPage() });
  const [bills, setBills] = useState(emptyBills);
  const [local, setLocal] = useState<BillHistory | null>(null);
  const [historyError, setHistoryError] = useState("");
  const [localPage, setLocalPage] = useState(1);
  const [size, setSize] = useState(10);
  const [loading, setLoading] = useState(false);
  const [summaryBusy, setSummaryBusy] = useState(false);
  const [ready, setReady] = useState(false);
  const [offline, setOffline] = useState(false);
  const sessions = useRef(new Map<string, Bills>());
  const summaryCache = useRef(new Map<string, { data: AccountSummary; expires: number }>());
  const cache = useRef(emptyBooks());
  const seen = useRef({ usage: new Map<number, string>(), recharges: new Map<number, string>() });
  const generation = useRef(0);
  const summaryRequest = useRef(0);
  const pageRequest = useRef(0);
  const localRequest = useRef(0);
  const initialEntry = useRef(true);
  const live = useRef(scope);
  const busy = loading || summaryBusy;
  const page = kind === "bills" ? bills.page : pages[kind];

  useLayoutEffect(() => {
    const valid = new Set(authenticated ? profiles.map((p) => profileKey(p.name, p.username)) : []);
    for (const key of sessions.current.keys()) if (!valid.has(key)) sessions.current.delete(key);
    for (const key of summaryCache.current.keys()) if (!valid.has(key)) summaryCache.current.delete(key);
  }, [profiles, authenticated]);

  useLayoutEffect(() => {
    live.current = scope;
    generation.current++;
    initialEntry.current = true;
    setAccount(null);
    setSummaryBusy(false);
    setLoading(false);
    setKind("usage");
    setReady(false);
    setLocal(null);
    setOffline(false);
    setHistoryError("");
    setUsage([]);
    setPayments([]);
    setLocalPage(1);
    setPages({ usage: emptyPage(), recharges: emptyPage() });
    cache.current = emptyBooks();
    setTraffic(usageTotals(cache.current.usage));
    setPaymentsTrend(monthlyPayments(cache.current.recharges));
    seen.current = { usage: new Map(), recharges: new Map() };
    setBills(sessions.current.get(scope) ?? emptyBills());
    return () => { generation.current++; live.current = ""; };
  }, [scope]);

  // Look up local history before considering any remote account query.
  useLayoutEffect(() => {
    if (!visible || !scope) { setReady(false); return; }
    let active = true;
    const id = generation.current;
    const request = ++localRequest.current;
    setReady(false);
    api.billHistory(name).then((h) => {
      if (!active || id !== generation.current || request !== localRequest.current) return;
      setLocal(h);
      setHistoryError("");
      const prior = sessions.current.get(scope);
      if (prior?.revision && prior.revision !== h.revision) {
        sessions.current.delete(scope);
        setBills(emptyBills());
        setLocalPage(1);
      }
      if (initialEntry.current && h.points.length > 0) {
        setKind("bills");
        setOffline(true);
      }
    }).catch(() => {
      if (!active || id !== generation.current || request !== localRequest.current) return;
      setLocal(null);
      setOffline(true);
      setHistoryError("无法读取本地趋势，请检查历史文件或目录权限。仍可手动查询。");
    }).finally(() => {
      if (!active || id !== generation.current) return;
      initialEntry.current = false;
      setReady(true);
    });
    return () => { active = false; };
  }, [scope, visible, name]);

  async function summary(password?: string, force = false, silent = false) {
    if (!scope || live.current !== scope) return;
    const hit = summaryCache.current.get(scope);
    if (!force && hit && hit.expires > Date.now()) { setAccount(hit.data); return; }
    const id = ++summaryRequest.current;
    const epoch = generation.current;
    const valid = () => epoch === generation.current && id === summaryRequest.current;
    setSummaryBusy(true);
    try {
      const data = await api.accountSummary(name, password);
      if (!valid() || data.identity.username !== profile?.username) return;
      summaryCache.current.set(scope, { data, expires: Date.now() + CACHE_MS });
      setAccount(data);
      if (force) notify("info", "账户信息已更新");
    } catch {
      if (valid() && !silent) notify("error", "加载账户信息失败，请检查当前账号");
    } finally {
      if (valid()) setSummaryBusy(false);
    }
  }

  function remember(next: Bills) {
    sessions.current.set(scope, next);
    setBills(next);
  }

  function report(target: HistoryKind, next: Page) {
    if (target === "bills") remember({ ...bills, page: next });
    else setPages((p) => ({ ...p, [target]: next }));
  }

  function load(target: HistoryKind, number: number, force = false, advance = false) {
    if (!scope || loading || live.current !== scope || number < 1) return;
    const epoch = generation.current;
    const current = target === "bills" ? bills.page : pages[target];
    const cached = target === "bills" ? undefined : cache.current[target].get(number);
    const hit = !force && cached && cached.queried + CACHE_MS > Date.now() ? cached.rows : null;
    const query = async (password?: string) => {
      if (generation.current !== epoch) return;
      const request = ++pageRequest.current;
      const valid = () => epoch === generation.current && request === pageRequest.current;
      setLoading(true);
      try {
        const batch = target === "bills" ? await api.accountBills(number, name, password) : null;
        const rows = batch ? batch.records ?? [] : hit ?? (target === "usage"
          ? (await api.accountUsage(number, name, password)).records ?? []
          : (await api.accountRecharges(number, name, password)).records ?? []);
        if (!valid()) return;
        const known = target === "bills" ? bills.seen : seen.current[target];
        const result = pageDecision(number, rows, known);
        if (!result.accept) {
          report(target, { ...current, last: current.page, notice: result.notice, error: "" });
          return;
        }
        const next: Page = {
          page: number, loaded: true, notice: result.notice, error: "",
          last: result.last ? number : force ? null : current.last,
        };
        if (batch) {
          const reset = number === 1;
          const seenPages = reset ? new Map() : new Map(bills.seen);
          seenPages.set(number, result.fingerprint);
          const details = mergeBills(reset ? [] : bills.details, batch.records ?? []);
          const incoming = batch.points ?? [];
          const changed = bills.revision && bills.revision !== batch.revision;
          const points = mergePoints(changed ? [] : bills.points, incoming);
          remember({
            details, points, page: next, seen: seenPages, revision: batch.revision,
            skipped: (reset ? 0 : bills.skipped) + rows.length - incoming.length,
            queried: batch.queried_at,
          });
          if (changed || (local && batch.revision !== local.revision)) {
            setLocal(null);
            setHistoryError("保存设置已变化，请重新打开套餐页更新本地趋势。");
          }
          if (batch.history_warning) setHistoryError(batch.history_warning);
          if (reset) setLocalPage(1);
          else if (advance) setLocalPage(Math.min(localPage + 1, Math.ceil(details.length / size)));
        } else if (target !== "bills") {
          if (force) known.clear();
          if (target === "usage") {
            const pageRows = rows as UsageRecord[];
            if (!hit) {
              if (acceptPage(cache.current.usage, number, pageRows, force)) next.last = result.last ? number : null;
              setTraffic(usageTotals(cache.current.usage));
            }
            setUsage(pageRows);
          } else {
            const pageRows = rows as RechargeRecord[];
            if (!hit) {
              if (acceptPage(cache.current.recharges, number, pageRows, force)) next.last = result.last ? number : null;
              setPaymentsTrend(monthlyPayments(cache.current.recharges));
            }
            setPayments(pageRows);
          }
          for (const index of known.keys()) if (!cache.current[target].has(index)) known.delete(index);
          known.set(number, result.fingerprint);
          report(target, next);
        }
      } catch {
        if (valid()) report(target, { ...current, error: "查询失败，已保留上次结果，请重试。" });
      } finally {
        if (valid()) setLoading(false);
      }
    };
    if (hit) void query();
    else prompt({ usage: "查询上网明细", bills: "查询结算账单", recharges: "查询缴费记录" }[target], query);
  }

  useEffect(() => {
    if (!scope || !visible || !ready || offline || profile?.credential.provider === "prompt") return;
    void summary();
    if (kind !== "bills" || !bills.page.loaded) load(kind, page.page);
    // Page changes are explicit actions. Do not query in response to a result.
  }, [scope, visible, ready, kind, offline]);

  function candidates(key: string, revision: string) {
    const session = sessions.current.get(key);
    return session?.revision === revision ? session.points.filter((p) => p.proof) : [];
  }

  // Settings can target a different profile without switching the account tab.
  function settingsChanged(key: string, revision: string, h: BillHistory, erase: boolean) {
    const previous = sessions.current.get(key);
    // Do not transfer an older window's observations to a new policy.
    const reset = erase || (previous && previous.revision !== revision);
    if (reset) sessions.current.delete(key);
    else if (previous) sessions.current.set(key, { ...previous, revision: h.revision });
    if (!live.current || key !== live.current) return;
    pageRequest.current++;
    localRequest.current++;
    setLoading(false);
    setLocal(h);
    setHistoryError("");
    if (reset) {
      setLocalPage(1);
      setBills(emptyBills());
      setOffline(true);
    } else if (previous) {
      setBills({ ...previous, revision: h.revision });
    }
  }

  const canFetch = bills.page.loaded && bills.page.last === null;
  return {
    scope, account, setAccount, summary, busy, ready, kind,
    selectKind(next: HistoryKind) {
      if (kind === next) return;
      setOffline(false);
      setKind(next);
    },
    load, usage, payments, pages, page, local, historyError, bills, candidates, settingsChanged, canFetch,
    traffic, paymentsTrend, view: views[kind],
    setView(update: Partial<(typeof views)[HistoryKind]>) {
      setViews((old) => ({ ...old, [kind]: { ...old[kind], ...update } }));
    },
    points: mergePoints(local?.points ?? [], bills.points),
    details: sliceBills(bills.details, localPage, size), localPage, size,
    changeSize(n: number) { setSize(n); setLocalPage(1); },
    prev() { setLocalPage((n) => Math.max(1, n - 1)); },
    hasNext: localPage * size < bills.details.length || canFetch,
    next() {
      if (localPage * size < bills.details.length) setLocalPage((n) => n + 1);
      else if (canFetch) load("bills", bills.page.page + 1, false, true);
    },
    refresh() { load(kind, 1, true); },
  };
}
