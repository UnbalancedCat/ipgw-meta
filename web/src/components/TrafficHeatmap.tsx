import { useEffect, useMemo, useRef, useState } from "react";
import { calendar, type Amount } from "../lib/trends";
import { formatBytes } from "../lib/utils";

const shades = [
  "bg-zinc-300 dark:bg-zinc-600",
  "bg-teal-100 dark:bg-teal-900",
  "bg-teal-300 dark:bg-teal-700",
  "bg-teal-500 dark:bg-teal-500",
  "bg-teal-700 dark:bg-teal-300",
];
const square = "block size-[14px] shrink-0 rounded-[3px]";
const missing = "repeating-linear-gradient(135deg, transparent 0 3px, currentColor 3px 4px)";
const weekdays = ["一", "二", "三", "四", "五", "六", "日"];

export function TrafficHeatmap({ days, weekly }: { days: Map<string, Amount>; weekly: boolean }) {
  const weeks = useMemo(() => calendar(days), [days]);
  const [date, setDate] = useState("");
  const viewport = useRef<HTMLDivElement>(null);
  const cells = weeks.flatMap((w) => w.cells);
  const latest = [...cells].reverse().find((c) => c.amount);
  const active = cells.find((c) => c.date === date) ?? latest;
  const week = weeks.find((w) => active && active.date >= w.date && active.date <= w.end);
  const peak = weekly ? weeks.reduce((n, w) => Math.max(n, w.value), 1)
    : cells.reduce((n, c) => Math.max(n, c.amount?.value ?? 0), 1);
  const shade = (value: number) => shades[Math.ceil(value / peak * 4)];
  const focusDate = weekly ? week?.date : active?.date;

  useEffect(() => {
    const el = viewport.current;
    if (el && !date) el.scrollLeft = el.scrollWidth;
  }, [date, weeks.length]);

  if (!active || !week) return null;
  const amount = weekly ? (week.covered ? week : undefined) : active.amount;
  function controls(key: string, index: number) {
    const choose = () => {
      const latestDay = weekly && [...weeks[index].cells].reverse().find((cell) => cell.amount);
      setDate(latestDay ? latestDay.date : key);
    };
    return {
      "aria-pressed": key === focusDate, tabIndex: key === focusDate ? 0 : -1,
      onMouseEnter: choose, onFocus: choose, onClick: choose,
      onKeyDown: (e: React.KeyboardEvent) => {
        const step = weekly ? 1 : 7;
        const delta = e.key === "ArrowLeft" ? -step : e.key === "ArrowRight" ? step
          : !weekly && e.key === "ArrowUp" ? -1 : !weekly && e.key === "ArrowDown" ? 1 : 0;
        if (!delta) return;
        e.preventDefault();
        const next = viewport.current?.querySelectorAll("button")[index + delta];
        next?.focus();
        next?.scrollIntoView({ block: "nearest", inline: "nearest" });
      },
    };
  }
  return <>
    <div className="flex flex-wrap items-baseline gap-x-2 tabular-nums text-xs text-muted-foreground" aria-live="polite">
      <strong className="text-lg text-foreground">{amount ? formatBytes(amount.value) : "未取得数据"}</strong>
      <span>{weekly ? week.date + " – " + week.end : active.date}</span>
      {amount && <span>· {weekly ? "已统计 " + week.covered + "/7 天" : amount.count + " 条"}</span>}
    </div>
    <div className="flex gap-1 text-[10px] text-muted-foreground select-none">
      {!weekly && <div className="flex flex-col pt-[22px] gap-[3px]" aria-hidden="true">
        {weekdays.map((d) => <span key={d} className="h-[14px] leading-[14px]">{d}</span>)}
      </div>}
      <div ref={viewport} className="min-w-0 flex-1 overflow-x-auto overscroll-x-contain">
        <div className="flex w-max gap-[3px] px-1 pb-1 pt-[22px] pr-5" role="group" aria-label={weekly ? "每周流量" : "每日流量"}>
          {weeks.map((w, i) => {
            const monthStart = w.cells.find((c) => c.date.endsWith("-01"));
            const label = monthStart?.date ?? (i === 0 ? w.date : "");
            const height = Math.ceil(w.value / peak * 7);
            return <div key={w.date} className="relative flex flex-col gap-[3px]">
              {label && !(i === 0 && weeks[1]?.cells.some((c) => c.date.endsWith("-01"))) &&
                <span className="absolute -top-[21px] left-0 whitespace-nowrap">{Number(label.slice(5,7))}月</span>}
              {weekly ? (
                <button type="button" {...controls(w.date, i)}
                  aria-label={w.date + " 至 " + w.end + (w.covered ? "，" + formatBytes(w.value) + "，已统计 " + w.covered + "/7 天" : "，未取得数据")}
                  className={"flex flex-col gap-[3px] rounded-[3px] cursor-pointer outline-offset-1 " +
                    (w.covered < 7 ? "outline-1 outline-dashed " : "outline-1 ") +
                    (w.date === focusDate ? "outline-foreground" : w.covered < 7 ? "outline-muted-foreground/60" : "outline-transparent")}>
                  {Array.from({ length: 7 }, (_, j) => (
                    <span key={j} className={square + " " + (w.covered === 0 ? "opacity-25"
                      : j >= 7 - height ? shade(w.value) : w.value === 0 && j === 6 ? shades[0] : "bg-muted/50")}
                      style={w.covered ? undefined : { backgroundImage: missing }} />
                  ))}
                </button>
              ) : w.cells.map((c, j) => c.future ? <span key={c.date} className={square} /> : (
                <button type="button" key={c.date} {...controls(c.date, i * 7 + j)}
                  aria-label={c.date + "，" + (c.amount ? formatBytes(c.amount.value) : "未取得数据")}
                  className={square + " cursor-pointer outline-offset-1 " +
                    (focusDate === c.date ? "outline-1 outline-foreground " : "") +
                    (c.amount ? shade(c.amount.value) : "bg-muted/40 text-muted-foreground/30")}
                  style={c.amount ? undefined : { backgroundImage: missing }} />
              ))}
            </div>;
          })}
        </div>
      </div>
    </div>
    <div className="flex items-center gap-1 text-[10px] text-muted-foreground" aria-hidden="true">
      少 {shades.slice(1).map((s) => <span key={s} className={"size-2.5 rounded-[2px] " + s} />)} 多
    </div>
  </>;
}
