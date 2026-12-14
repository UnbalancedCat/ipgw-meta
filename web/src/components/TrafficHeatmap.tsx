import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { annualCalendar, heatScale, type CalendarMode } from "../lib/trends";
import { campusDay } from "../lib/history";
import type { Point } from "../lib/vault";
import { formatBytes } from "../lib/utils";
const weekdays = ["一", "二", "三", "四", "五", "六", "日"];
const sources: Record<string, string> = {
  official: "官方统计",
  usage: "明细小计",
  gateway: "网关估算",
  package: "套餐估算",
};
type Props = {
  points: Point[];
  alternatives: Point[];
  year: number;
  mode: CalendarMode;
  onChoose: (from: string, to: string) => void;
};
export function TrafficHeatmap({ points, alternatives, year, mode, onChoose }: Props) {
  const cells = useMemo(() => annualCalendar(year, points, mode), [year, points, mode]);
  const scale = useMemo(() => heatScale(cells.map((c) => c.value ?? 0)), [cells]);
  const max = Math.max(1, ...cells.map((c) => c.value ?? 0));
  const today = campusDay(new Date());
  const fallback =
    points
      .filter((v) => v.date.startsWith(String(year)) && v.date <= today)
      .map((v) => v.date)
      .sort()
      .pop() ?? (today.startsWith(String(year)) ? today : year + "-01-01");
  const [date, setDate] = useState("");
  const [hover, setHover] = useState("");
  const active = cells.find((c) => c.date === (hover || date || fallback)) ?? cells.find((c) => c.inside)!;
  const container = useRef<HTMLDivElement>(null);
  const first = cells.findIndex((c) => c.inside);
  const last = cells.length - 1 - [...cells].reverse().findIndex((c) => c.inside);
  const week = mode === "week";
  useLayoutEffect(() => {
    const el = container.current;
    if (!el || date) return;
    const i = cells.findIndex((c) => c.date === fallback);
    el.scrollLeft = Math.max(0, Math.floor(i / 7) * 17 - el.clientWidth * 0.75);
  }, [year, fallback, date]);
  const alternative = alternatives.filter(
    (p) => p.date === active.date && p.source !== active.sample?.source,
  );
  const label = (c: typeof active) => (c.from === c.to ? c.date : c.from + " – " + c.to.slice(5));
  return (
    <div className="annual">
      <div className="flex items-center gap-2 whitespace-nowrap overflow-x-auto mb-3 tabular-nums text-xs text-muted-foreground h-8">
        <b className="text-lg text-foreground">{active.value == null ? "—" : formatBytes(active.value)}</b>
        <span>{label(active)}</span>
        <span>
          {week || mode === "cumulative"
            ? active.count + " / " + active.expected + " 天" + (active.mixed ? " · 含小计或估算" : "")
            : active.sample
              ? sources[active.sample.source ?? "usage"] +
                (active.sample.source === "usage" ? " · " + active.sample.count + " 笔" : "")
              : active.date > today
                ? ""
                : "无记录"}
        </span>
        {mode === "day" &&
          alternative.map((p) => (
            <span key={p.source}>
              {sources[p.source!]} {formatBytes(p.value)}
            </span>
          ))}
      </div>
      <div className="flex gap-1 min-w-0 text-[10px] text-muted-foreground">
        <div className="flex flex-col shrink-0 pt-[22px]">
          {weekdays.map((d) => (
            <span key={d} className="h-[17px] leading-[14px] pr-1">
              {d}
            </span>
          ))}
        </div>
        <div ref={container} className="overflow-x-auto overscroll-x-contain min-w-0 pb-1">
          <div className="relative pt-[22px] w-max">
            {cells.map(
              (c, i) =>
                c.inside &&
                c.date.endsWith("-01") && (
                  <span key={c.date} className="absolute top-0" style={{ left: Math.floor(i / 7) * 17 + 2 }}>
                    {Number(c.date.slice(5, 7))}月
                  </span>
                ),
            )}
            <div
              className="calendar-cells"
              role="group"
              aria-label={year + " 年上网流量"}
              onMouseLeave={() => setHover("")}
            >
              {cells.map((c, i) => {
                if (!c.inside) return <span key={c.date} />;
                const lit = !week || i % 7 >= 7 - Math.ceil((7 * (c.value ?? 0)) / max);
                const level = lit ? scale(c.value ?? 0) : 0;
                const selected = week ? active.from === c.from : active.date === c.date;
                return (
                  <button
                    type="button"
                    key={c.date}
                    data-date={c.date}
                    data-level={level}
                    tabIndex={c.date === (date || fallback) ? 0 : -1}
                    aria-label={label(c) + "，" + (c.value == null ? "无记录" : formatBytes(c.value))}
                    aria-pressed={selected}
                    onMouseEnter={() => setHover(c.date)}
                    onFocus={() => {
                      setDate(c.date);
                      setHover("");
                    }}
                    onClick={() => {
                      setDate(c.date);
                      setHover("");
                      onChoose(c.from, c.to);
                    }}
                    onKeyDown={(e) => {
                      const delta: Record<string, number> = {
                        ArrowDown: 1,
                        ArrowUp: -1,
                        ArrowRight: 7,
                        ArrowLeft: -7,
                      };
                      if (!(e.key in delta)) return;
                      e.preventDefault();
                      const index = Math.max(first, Math.min(last, i + delta[e.key]));
                      (e.currentTarget.parentElement!.children[index] as HTMLElement).focus();
                    }}
                  />
                );
              })}
            </div>
          </div>
        </div>
      </div>
      <div className="flex items-center gap-1 justify-end text-[10px] text-muted-foreground mt-2">
        少
        {[0, 1, 2, 3, 4].map((n) => (
          <i key={n} data-level={n} />
        ))}
        多
      </div>
    </div>
  );
}
