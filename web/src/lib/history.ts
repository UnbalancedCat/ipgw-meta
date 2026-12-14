import type { BillPoint, BillRecord } from "./api";

export type HistoryKind = "usage" | "bills" | "recharges";
export const REMOTE_SIZE = 10;
export const CACHE_MS = 3 * 60 * 1000;

export function profileKey(name: string, username: string) {
  return JSON.stringify([name, username]);
}

export function pageDecision(page: number, rows: unknown[], seen: Map<number, string>) {
  const fingerprint = JSON.stringify(rows);
  const repeated = page > 1 && [...seen].some(([index, prev]) => index < page && prev === fingerprint);
  const empty = rows.length === 0;
  const accept = !repeated && (page === 1 || !empty);
  const last = repeated || rows.length < REMOTE_SIZE;
  const notice = repeated ? "服务返回了已加载的页面，已停止翻页。"
    : empty && page === 1 ? "暂无记录" : last ? "已到本次查询的末页" : "";
  return { fingerprint, accept, last, notice };
}

export function mergeBills(previous: BillRecord[], rows: BillRecord[]) {
  const entries = new Map([...previous, ...rows].map((r) => [JSON.stringify([r.id, r.date]), r]));
  return [...entries.values()];
}

export function mergePoints(previous: BillPoint[], incoming: BillPoint[]) {
  const all = new Map(previous.map((r) => [r.key, r]));
  for (const point of incoming) {
    const old = all.get(point.key);
    if (!old || Date.parse(point.queried_at) >= Date.parse(old.queried_at)) all.set(point.key, point);
  }
  return [...all.values()].sort((a, b) => a.date.localeCompare(b.date));
}

export function recentPoints(points: BillPoint[], months: number, now = new Date()) {
  const thisMonth = now.getFullYear() * 12 + now.getMonth() + 1;
  return points.filter((p) => {
    const age = thisMonth - (Number(p.date.slice(0, 4)) * 12 + Number(p.date.slice(5, 7)));
    return age >= 0 && age < months;
  });
}

export function sliceBills(rows: BillRecord[], page: number, size: number) {
  return rows.slice((page - 1) * size, page * size);
}

export function chartScale(points: BillPoint[]) {
  const max = points.reduce((peak, p) => Math.max(peak, p.traffic_bytes), 0);
  const unit = max >= 1e12 ? 1e12 : max >= 1e9 ? 1e9 : max >= 1e6 ? 1e6 : max >= 1e3 ? 1e3 : 1;
  const label = unit === 1e12 ? "TB" : unit === 1e9 ? "GB" : unit === 1e6 ? "MB" : unit === 1e3 ? "KB" : "B";
  const step = Math.max(max / unit / 4, unit === 1 ? 1 : 0.01);
  const power = 10 ** Math.floor(Math.log10(step));
  const tick = ([1, 2, 2.5, 5, 10].find((x) => x * power >= step) ?? 10) * power;
  return { unit, label, tick, top: tick * 4 * unit };
}
