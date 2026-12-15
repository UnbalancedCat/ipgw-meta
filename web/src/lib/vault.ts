import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { request, historyWindow, renewHistoryWindow, type ProfileItem } from "./api";

export const categories = {
  usage: "上网明细",
  bills: "结算账单",
  recharges: "缴费记录",
};
export type Kind = keyof typeof categories;
export const kinds = Object.keys(categories) as Kind[];
export const historyLabels = { ...categories, snapshots: "流量快照", daily: "每日流量" };
export type HistoryKind = keyof typeof historyLabels;
export const historyKinds = Object.keys(historyLabels) as HistoryKind[];
export type Retention = Partial<Record<HistoryKind, number>>;
export type Policy = {
  scope?: "windows_desktop";
  pause_reason?: string;
  wake_retry?: boolean;
  waiting_manual?: boolean;
  revision: string;
  data_revision?: string;
  months: Retention;
  archived: boolean;
  auto: boolean;
  hours: number;
  next?: number;
  pause?: string;
  profile?: string;
};
export type HistoryRow = {
  kind: HistoryKind;
  key: string;
  date: string;
  at: string;
  value: number;
  number?: string;
  ip?: string;
  start?: string;
  seconds?: number;
  cost?: number;
  balance?: number;
  devices?: number;
  overdue?: boolean;
  source?: string;
  observed: number;
  imported?: boolean;
  unit?: string;
  decimals?: number;
};
export type Account = {
  id: string;
  user: string;
  profiles: string[] | null;
  policy: Policy;
  count: number;
  reduced: number;
  recent?: HistoryRow;
};
export type Job = {
  account: string;
  id: string;
  state: string;
  kind: HistoryKind;
  page: number;
  count: number;
  full: boolean;
  automatic: boolean;
  message: string;
  updated: number;
};
type Index = { accounts: Record<string, Account>; bytes: number; warning: string };
export type Point = {
  date: string;
  key: string;
  value: number;
  count: number;
  source?: string;
  partial?: boolean;
  break?: boolean;
  unknown?: boolean;
};
export type Stats = {
  points: Point[];
  sources: Point[];
  skipped: number;
  coverage?: { complete: boolean; from: string; to: string; updated: number };
};
export type Filter = {
  kind: HistoryKind;
  from?: string;
  to?: string;
  search?: string;
  source?: string;
  sort?: string;
  asc?: boolean;
  page?: number;
  size?: number;
};
const root = "/api/v1/account/history/";
const empty: Index = { accounts: {}, bytes: 0, warning: "" };
export function postHistory<T>(op: string, x: Account, payload: object = {}) {
  return request<T>(root + op, {
    method: "POST",
    body: JSON.stringify({ account: x.id, revision: x.policy.revision, ...payload }),
  });
}
export async function download(x: Account, action: string, filter: Partial<Filter> = {}) {
  const r = await fetch(root + "export", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-History-Window": historyWindow },
    body: JSON.stringify({ account: x.id, action, filter }),
  });
  if (!r.ok) throw new Error("导出失败，请缩小范围重试");
  const a = document.createElement("a");
  a.href = URL.createObjectURL(await r.blob());
  a.download =
    action === "archive"
      ? "ipgw-history.zip"
      : "ipgw-" + filter.kind + (action === "redacted" ? "-redacted" : "") + ".csv";
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 30000);
}
type Preview = {
  added: number;
  duplicates: number;
  conflicts: number;
  disabled: number;
  expired: number;
  digest: string;
};
export function upload(x: Account, file: File, apply = "") {
  return request<Preview>(
    root + "import?" + new URLSearchParams({ account: x.id, revision: x.policy.revision, apply }),
    { method: "POST", body: file, headers: { "Content-Type": "application/zip" } },
  );
}
export async function releaseHistory() {
  const closing = request(root + "release", { method: "POST", keepalive: true });
  renewHistoryWindow();
  await closing.catch(() => undefined);
}
export function useVault(active: boolean, profiles: ProfileItem[]) {
  const [index, setIndex] = useState<Index>(empty);
  const [jobs, setJobs] = useState<Record<string, Job>>({});
  const [epoch, advance] = useState(0);
  const [loading, setLoading] = useState(true);
  const requestID = useRef(0);
  const seen = useRef("");
  const profileID = JSON.stringify(profiles.map((p) => [p.name, p.username, p.is_default]));
  const reload = useCallback(async () => {
    const id = ++requestID.current;
    try {
      const result = await request<Index>(root + "accounts");
      if (id !== requestID.current) return;
      setIndex(result);
      advance((i) => i + 1);
    } catch {
      if (id === requestID.current) setIndex({ ...empty, warning: "读取历史失败，请重试" });
    } finally {
      if (id === requestID.current) setLoading(false);
    }
  }, []);
  useLayoutEffect(() => {
    setIndex(empty);
    setLoading(active);
    setJobs({});
    seen.current = "";
    if (!active) return;
    void reload();
    const close = (event: PageTransitionEvent) => {
      if (!event.persisted) void releaseHistory();
    };
    window.addEventListener("pagehide", close);
    return () => {
      requestID.current++;
      window.removeEventListener("pagehide", close);
    };
  }, [active, profileID, reload]);
  useEffect(() => {
    if (!active) return;
    let stopped = false,
      timer: number,
      pollID = 0;
    async function poll() {
      const current = ++pollID;
      let delay = 15000;
      try {
        const result = await request<Record<string, Job>>(root + "sync");
        if (stopped || current !== pollID) return;
        const list = Object.values(result);
        const stamp = JSON.stringify(list.map((j) => [j.id, j.state, j.kind, Math.floor(j.page / 10)]));
        if (seen.current && seen.current !== stamp) void reload();
        seen.current = stamp;
        setJobs(result);
        if (list.some((j) => j.state === "running")) delay = 1200;
      } catch {
        /* A transient error must not clear the open account. */
      }
      if (!stopped && current === pollID) timer = window.setTimeout(poll, delay);
    }
    const refresh = () => {
      window.clearTimeout(timer);
      void poll();
    };
    const local = () => void reload();
    window.addEventListener("history-local", local);
    window.addEventListener("history-progress", refresh);
    void poll();
    return () => {
      stopped = true;
      window.clearTimeout(timer);
      window.removeEventListener("history-progress", refresh);
      window.removeEventListener("history-local", local);
    };
  }, [active, profileID, reload]);
  async function sync(x: Account, payload: object) {
    await postHistory("sync", x, payload);
    if (!seen.current) seen.current = "[]";
    window.dispatchEvent(new Event("history-progress"));
  }
  return {
    ...index,
    list: Object.values(index.accounts).sort((a, b) => a.user.localeCompare(b.user)),
    jobs,
    loading,
    epoch,
    reload,
    sync,
  };
}
export type Vault = ReturnType<typeof useVault>;

// Declaring a credential may pause an existing policy and rotate its revision.
// Never continue against a different account or silently widen a storage consent.
export async function afterDeclaration(x: Account) {
  const { accounts } = await request<Index>(root + "accounts");
  const next = accounts[x.id];
  if (!next || next.user !== x.user || next.policy.archived || next.policy.auto !== x.policy.auto ||
      next.policy.profile !== x.policy.profile || next.policy.hours !== x.policy.hours ||
      historyKinds.some((k) => next.policy.months[k] !== x.policy.months[k]) ||
      (next.policy.data_revision ?? next.policy.revision) !== (x.policy.data_revision ?? x.policy.revision))
    throw new Error("历史设置已变化，请重新确认。");
  return next;
}
export async function discardOrphan(user: string) {
  const { accounts } = await request<Index>(root + "accounts");
  const orphan = Object.values(accounts).find(
    (a) => a.user === user && a.policy.archived && !a.profiles?.length,
  );
  if (!orphan) throw new Error("配置已删除，归档状态已变化，请在设置中核对");
  await postHistory("delete", orphan);
}
