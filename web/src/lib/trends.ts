import type { UsageRecord, RechargeRecord } from "./api";
import { campusDay } from "./history.ts";

export type Entry<T> = { rows: T[]; queried: number };
export type Book<T> = Map<number, Entry<T>>;

// A changed page can shift every subsequent page. Replace only after a
// successful fetch so a failed refresh leaves both the page and graph intact.
export function acceptPage<T>(book: Book<T>, page: number, rows: T[], refresh: boolean, now = Date.now()) {
  if (refresh) book.clear();
  const old = book.get(page);
  const changed = old && JSON.stringify(old.rows) !== JSON.stringify(rows);
  if (changed) for (const n of book.keys()) if (n > page) book.delete(n);
  book.set(page, { rows, queried: now });
  return !!changed;
}

export function contiguous<T>(book: Book<T>) {
  const pages: T[][] = [];
  let queried = 0;
  for (let i = 1; book.has(i); i++) {
    const entry = book.get(i)!;
    pages.push(entry.rows);
    queried = Math.max(queried, entry.queried);
  }
  return { pages, queried };
}

function fingerprint(r: UsageRecord) {
  return JSON.stringify([r.started_at, r.ended_at, r.ip, r.traffic_bytes, r.duration_seconds]);
}

// No session IDs. Remove the longest exact overlap at adjacent page
// boundaries only. Identical rows within one page may be distinct sessions.
function overlap(previous: string[], next: string[]) {
  for (let n = Math.min(previous.length, next.length); n > 0; n--) {
    if (previous.slice(-n).every((key, i) => key === next[i])) return n;
  }
  return 0;
}

export type Amount = { value: number; count: number };
function add(data: Map<string, Amount>, key: string, value: number) {
  const old = data.get(key);
  const sum = (old?.value ?? 0) + value;
  if (!key || !Number.isSafeInteger(value) || !Number.isSafeInteger(sum)) return false;
  data.set(key, { value: sum, count: (old?.count ?? 0) + 1 });
  return true;
}

export function usageTotals(book: Book<UsageRecord>, today = campusDay(new Date())) {
  const { pages, queried } = contiguous(book);
  const days = new Map<string, Amount>();
  let count = 0, skipped = 0;
  let previous: string[] = [];
  for (const rows of pages) {
    const keys = rows.map(fingerprint);
    for (const row of rows.slice(overlap(previous, keys))) {
      const date = campusDay(row.ended_at);
      if (date > today || row.traffic_bytes < 0 || !add(days, date, row.traffic_bytes)) skipped++;
      else count++;
    }
    previous = keys;
  }
  return { days, count, skipped, queried };
}

export function monthlyPayments(book: Book<RechargeRecord>) {
  const { pages, queried } = contiguous(book);
  const byID = new Map(pages.flat().map((r) => [JSON.stringify([r.id, r.paid_at]), r]));
  const months = new Map<string, Amount>();
  let skipped = 0;
  for (const r of byID.values()) {
    const month = campusDay(r.paid_at).slice(0, 7);
    if (!r.amount || r.amount.currency !== "CNY" || !add(months, month, r.amount.minor_units)) {
      skipped++;
    }
  }
  const points = [...months].sort(([a], [b]) => a.localeCompare(b))
    .map(([date, amount]) => ({ date, key: date, ...amount }));
  return { points, count: byID.size - skipped, skipped, queried };
}

export function adjacentMonths(a: string, b: string) {
  const index = (s: string) => Number(s.slice(0, 4)) * 12 + Number(s.slice(5, 7));
  return index(b) === index(a) + 1;
}

const DAY = 86400000;
const iso = (ms: number) => new Date(ms).toISOString().slice(0, 10);
function monday(date: string) {
  const ms = Date.parse(date);
  return ms - (new Date(ms).getUTCDay() + 6) % 7 * DAY;
}

// Only a verified daily series may be accumulated. Never call this with
// usage subtotals, even if every date happens to have a session.
export function monthlyCumulative(verified: ReadonlyMap<string, Amount>) {
  const result = new Map<string, Amount>();
  for (const date of [...verified.keys()].sort()) {
    const prior = result.get(iso(Date.parse(date) - DAY));
    const base = date.endsWith("-01") ? 0 : prior?.value;
    if (base === undefined) continue;
    const value = verified.get(date)!.value + base;
    if (Number.isSafeInteger(value)) result.set(date, { value, count: Number(date.slice(-2)) });
  }
  return result;
}

export function calendar(days: ReadonlyMap<string, Amount>, today = campusDay(new Date())) {
  const keys = [...days.keys()].filter((d) => d <= today).sort();
  const weeks = [];
  if (!keys.length) return [];
  const end = monday(keys[keys.length - 1]);
  for (let start = monday(keys[0]); start <= end; start += 7 * DAY) {
    let covered = 0, value = 0, count = 0;
    const cells = Array.from({ length: 7 }, (_, i) => {
      const date = iso(start + i * DAY);
      const amount = date <= today ? days.get(date) : undefined;
      if (amount) {
        covered++;
        value += amount.value;
        count += amount.count;
      }
      return { date, amount, future: date > today };
    });
    weeks.push({ cells, date: cells[0].date, end: cells[6].date, covered, value, count });
  }
  return weeks;
}

// Both axes include zero. Payment amounts stay in integer fen through summation.
export function paymentAxis(values: number[]) {
  const min = values.reduce((a, b) => Math.min(a, b), 0);
  const max = values.reduce((a, b) => Math.max(a, b), 0);
  const target = Math.max(1, (max - min) / 4);
  const power = 10 ** Math.floor(Math.log10(target));
  const step = ([1, 2, 5, 10].find((x) => x * power >= target) ?? 10) * power;
  const bottom = Math.floor(min / step) * step;
  const top = Math.ceil(max / step) * step || (min === 0 ? 4 * step : 0);
  return { unit: 100, label: "元", bottom, top, step };
}
