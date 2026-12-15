import type { UsageRecord, RechargeRecord } from "./api";
import { weekStart } from "./dates.ts";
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
  let count = 0,
    skipped = 0;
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
  const points = [...months]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([date, amount]) => ({ date, key: date, ...amount }));
  return { points, count: byID.size - skipped, skipped, queried };
}

export function adjacentMonths(a: string, b: string) {
  const index = (s: string) => Number(s.slice(0, 4)) * 12 + Number(s.slice(5, 7));
  return index(b) === index(a) + 1;
}

const DAY = 86400000;
const iso = (ms: number) => new Date(ms).toISOString().slice(0, 10);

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
  const end = weekStart(keys[keys.length - 1]);
  for (let start = weekStart(keys[0]); start <= end; start += 7 * DAY) {
    let covered = 0,
      value = 0,
      count = 0;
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

export type CalendarMode = "day" | "week" | "cumulative";
type Sample = { date: string; value: number; count: number; key: string; partial?: boolean; source?: string };
export function annualCalendar(
  year: number,
  values: Sample[],
  mode: CalendarMode,
  today = campusDay(new Date()),
) {
  const start = year + "-01-01",
    end = year + "-12-31";
  const days = new Map(
    values.filter((p) => p.date >= start && p.date <= end && p.date <= today).map((p) => [p.date, p]),
  );
  const cells = [];
  let sum = 0,
    known = 0,
    official = 0;
  for (let w = weekStart(start); w <= Date.parse(end); w += 7 * DAY) {
    const from = iso(Math.max(w, Date.parse(start))),
      to = iso(Math.min(w + 6 * DAY, Date.parse(end)));
    const dates = Array.from({ length: 7 }, (_, i) => iso(w + i * DAY));
    const available = dates.flatMap((d) => (days.has(d) ? [days.get(d)!] : []));
    const total = available.reduce((s, p) => s + p.value, 0);
    const reported = available.filter((p) => p.source === "official").length;
    for (const date of dates) {
      const inside = date >= start && date <= end;
      const sample = days.get(date);
      if (date.endsWith("-01")) {
        sum = 0;
        known = 0;
        official = 0;
      }
      if (sample) {
        if (sample.source === "official") official++;
        sum += sample.value;
        known++;
      }
      const week = mode === "week",
        cumulative = mode === "cumulative";
      const expected = week
        ? 1 + (Date.parse(to) - Date.parse(from)) / DAY
        : cumulative
          ? Number(date.slice(-2))
          : 1;
      const count = week ? available.length : cumulative ? known : sample ? 1 : 0;
      // A week occupies all seven rows, including the padding at either end
      // of a year. Only samples from the requested year contribute to it.
      const value = !inside && !week
        ? undefined
        : week
          ? count
            ? total
            : undefined
          : cumulative
            ? count === expected
              ? sum
              : undefined
            : sample?.value;
      cells.push({
        date,
        inside,
        value,
        count,
        expected,
        sample,
        from: week ? from : cumulative ? date.slice(0, 8) + "01" : date,
        to: week ? to : date,
        mixed: week ? reported > 0 && reported < count : cumulative && official > 0 && official < count,
        partial: count < expected || Boolean(week ? available.some((v) => v.partial) : sample?.partial),
      });
    }
  }
  return cells;
}
export function heatScale(values: number[]) {
  const sorted = values.filter((v) => v > 0).sort((a, b) => a - b);
  const breaks = [0.25, 0.5, 0.75].map((q) => sorted[Math.max(0, Math.ceil(sorted.length * q) - 1)]);
  return (n: number) => (n <= 0 ? 0 : 1 + breaks.filter((b) => b < n).length);
}
export function paymentMonths(
  year: number,
  values: Sample[],
  coverage?: { from: string; to: string; complete: boolean; updated: number },
  today = campusDay(new Date()),
) {
  const known = new Map(values.map((p) => [p.date, p]));
  // A full fetch covers gaps through its check time, even if the last payment was earlier.
  const checked = coverage?.complete && coverage.updated > 0
    ? campusDay(new Date(coverage.updated * 1000)).slice(0, 7)
    : "";
  const end = today.startsWith(String(year)) ? Number(today.slice(5, 7)) : 12;
  return Array.from({ length: end }, (_, i) => {
    const date = year + "-" + String(i + 1).padStart(2, "0");
    const actual = known.get(date);
    const covered =
      !!coverage?.from && coverage.from.slice(0, 7) <= date && date <= checked && date <= today.slice(0, 7);
    return actual ?? { date, key: date, value: 0, count: 0, unknown: !covered };
  });
}

export function weekHeight(value: number, peak: number) {
  return value <= 0 || peak <= 0 ? 0 : Math.min(7, Math.ceil((7 * value) / peak));
}
export function calendarMonths(cells: ReturnType<typeof annualCalendar>) {
  const months = new Map<string, { value: number; date: string; mixed: boolean }>();
  for (const c of cells)
    if (c.inside && c.value != null && c.count === c.expected)
      months.set(c.date.slice(0, 7), { value: c.value, date: c.date, mixed: c.mixed });
  return months;
}
