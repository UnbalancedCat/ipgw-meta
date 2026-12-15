const day = (ms: number) => new Date(ms).toISOString().slice(0, 10);
export const moveMonth = (s: string, delta: number) =>
  day(Date.UTC(+s.slice(0, 4), +s.slice(5, 7) - 1 + delta, 1)).slice(0, 7);
export function ranges(today: string) {
  const start = today.slice(0, 7) + "-01";
  return [
    ["今天", today, today],
    ["近 7 天", day(Date.parse(today) - 6 * 86400000), today],
    ["近 30 天", day(Date.parse(today) - 29 * 86400000), today],
    ["本月", start, today],
    ["上月", moveMonth(today, -1) + "-01", day(Date.parse(start) - 86400000)],
    ["全部", "", ""],
  ];
}
export function calendarPage(month: string) {
  const start = Date.parse(month + "-01");
  const skip = (new Date(start).getUTCDay() + 6) % 7;
  return Array.from({ length: 42 }, (_, i) => day(start + (i - skip) * 86400000));
}
export function rangeName(from = "", to = "") {
  if (!from && !to) return "全部日期";
  const compact = (s: string) => s.slice(5).replace("-", "/");
  if (from === to) return from.replaceAll("-", "/");
  if (from && to && from.slice(0, 4) === to.slice(0, 4)) return compact(from) + " – " + compact(to);
  return (
    (from ? from.slice(2).replaceAll("-", "/") : "…") + " – " + (to ? to.slice(2).replaceAll("-", "/") : "…")
  );
}
