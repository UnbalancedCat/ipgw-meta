import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { api, type AccountSummary, type BillHistory, type BillPoint, type BillRecord,
  type ProfileItem, type RechargeRecord, type UsageRecord } from "./api";
import { CACHE_MS, mergeBills, mergePoints, pageDecision, profileKey, recentPoints,
  sliceBills, type HistoryKind } from "./history";

type Prompt = (label: string, action: (password?: string) => Promise<void>) => void;
type Notice = (tone: "info" | "error", text: string) => void;
type Rows = UsageRecord[] | RechargeRecord[];
type CacheEntry = { expires: number; rows: Rows };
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
  const cache = useRef(new Map<string, CacheEntry>());
  const seen = useRef({ usage: new Map<number, string>(), recharges: new Map<number, string>() });
  const generation = useRef(0);
  const summaryRequest = useRef(0);
  const pageRequest = useRef(0);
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
    cache.current.clear();
    seen.current = { usage: new Map(), recharges: new Map() };
    setBills(sessions.current.get(scope) ?? emptyBills());
    return () => { generation.current++; live.current = ""; };
  }, [scope]);

  // Look up local history before considering any remote account query.
  useLayoutEffect(() => {
    if (!visible || !scope) { setReady(false); return; }
    let active = true;
    const id = generation.current;
    setReady(false);
    api.billHistory(name).then((h) => {
      if (!active || id !== generation.current) return;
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
      if (!active || id !== generation.current) return;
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
    const key = target + "/" + number;
    const cached = cache.current.get(key);
    const hit = !force && cached && cached.expires > Date.now() ? cached.rows : null;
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
          if (force) {
            known.clear();
            for (const k of cache.current.keys()) if (k.startsWith(target + "/")) cache.current.delete(k);
          }
          known.set(number, result.fingerprint);
          if (!hit) cache.current.set(key, { rows: rows as Rows, expires: Date.now() + CACHE_MS });
          if (target === "usage") setUsage(rows as UsageRecord[]);
          else setPayments(rows as RechargeRecord[]);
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

  async function settings(action: "save" | "clear", enabled: boolean, months: number) {
    if (!local || !scope || busy) return;
    const epoch = generation.current;
    const request = ++pageRequest.current;
    setLoading(true);
    try {
      const include = enabled && !local.enabled
        ? recentPoints(bills.points.filter((p) => p.proof), months) : [];
      const h = action === "clear" ? await api.clearBillHistory(name, local.revision)
        : await api.saveBillHistory(name, { enabled, months, revision: local.revision }, include);
      if (epoch !== generation.current || request !== pageRequest.current) return;
      setLocal(h);
      setHistoryError("");
      if (!h.enabled || action === "clear") {
        remember(emptyBills());
        setLocalPage(1);
        setOffline(true);
      } else {
        remember({ ...bills, revision: h.revision });
      }
      notify("info", action === "clear" ? "已清空此账号的本地趋势" : "已更新本地保存设置");
      return true;
    } catch {
      if (epoch === generation.current) setHistoryError("保存操作失败，请重新打开套餐页核对设置和存储权限。");
    } finally {
      if (epoch === generation.current && request === pageRequest.current) setLoading(false);
    }
    return false;
  }

  const canFetch = bills.page.loaded && bills.page.last === null;
  return {
    scope, account, setAccount, summary, busy, ready, kind,
    selectKind(next: HistoryKind) {
      if (kind === next) return;
      setOffline(false);
      setKind(next);
    },
    load, usage, payments, pages, page, local, historyError, bills, settings, canFetch,
    points: mergePoints(local?.points ?? [], bills.points),
    details: sliceBills(bills.details, localPage, size), localPage, size,
    changeSize(n: number) { setSize(n); setLocalPage(1); },
    prev() { setLocalPage((n) => Math.max(1, n - 1)); },
    hasNext: localPage * size < bills.details.length || canFetch,
    next() {
      if (localPage * size < bills.details.length) setLocalPage((n) => n + 1);
      else if (canFetch) load("bills", bills.page.page + 1, false, true);
    },
    refresh() { load(kind, kind === "bills" ? 1 : page.page, true); },
  };
}
