import { useEffect, useRef, useState } from "react";
import { adjacentMonths, paymentAxis } from "../lib/trends";
import { chartScale } from "../lib/history";
import { formatBytes, formatMoney } from "../lib/utils";

type Point = { key: string; date: string; value: number; count: number; break?: boolean; unknown?: boolean };

export function SeriesChart({
  points,
  money,
  line,
  snapshots,
  onPick,
}: {
  points: Point[];
  money: boolean;
  line: boolean;
  snapshots?: boolean;
  onPick: (p: Point) => void;
}) {
  const [key, setKey] = useState("");
  const [width, setWidth] = useState(540);
  const viewport = useRef<HTMLDivElement>(null);
  const active =
    points.find((p) => p.key === key) ??
    [...points].reverse().find((p) => !p.unknown) ??
    points[points.length - 1];
  const display = (p: Point) =>
    p.unknown
      ? "未覆盖"
      : money
        ? formatMoney({ currency: "CNY", minor_units: p.value })
        : formatBytes(p.value);
  const scale = money ? paymentAxis(points.map((p) => p.value)) : byteAxis(points);
  const { label, unit, bottom, top } = scale;
  const ticks = Array.from(
    { length: Math.round((top - bottom) / scale.step) + 1 },
    (_, n) => bottom + scale.step * n,
  );
  const plot = Math.max(180, width, points.length * 38);
  const step = plot / points.length;
  const x = (i: number) => step * (i + 0.5);
  const y = (value: number) => 164 - ((value - bottom) / (top - bottom)) * 140;
  const bar = Math.min(44, step * 0.58);
  const every = Math.ceil(64 / step);

  useEffect(() => {
    const el = viewport.current;
    if (!el) return;
    const resize = new ResizeObserver(() => setWidth(el.clientWidth));
    resize.observe(el);
    return () => resize.disconnect();
  }, []);
  useEffect(() => {
    const el = viewport.current;
    if (el && !key) el.scrollLeft = el.scrollWidth;
  }, [width, points.length, key]);

  return (
    <>
      <div
        className="flex flex-wrap items-baseline gap-x-2 text-xs tabular-nums text-muted-foreground"
        aria-live="polite"
      >
        <strong className="text-lg text-foreground">{display(active)}</strong>
        <span>{active.date.split(".")[0]}</span>
        {money && !active.unknown && <span>· {active.count} 笔</span>}
      </div>
      <div className="flex text-muted-foreground select-none tabular-nums">
        <svg width={48} height={198} className="shrink-0" aria-hidden="true">
          <text x={40} y={11} textAnchor="end" fontSize={10} fill="currentColor">
            {label}
          </text>
          {ticks.map((t) => (
            <text key={t} x={40} y={y(t) + 4} textAnchor="end" fontSize={10} fill="currentColor">
              {Number((t / unit).toFixed(3))}
            </text>
          ))}
        </svg>
        <div ref={viewport} className="min-w-0 flex-1 overflow-x-auto overscroll-x-contain">
          <svg
            width={plot}
            height={198}
            role="group"
            aria-label={money ? "每月缴费金额" : snapshots ? "累计流量快照" : "每笔结算流量"}
            className="block"
          >
            {ticks.map((t) => (
              <line
                key={t}
                x1={0}
                x2={plot}
                y1={y(t)}
                y2={y(t)}
                stroke="currentColor"
                opacity={t ? 0.18 : 0.5}
                strokeDasharray={t ? "3 4" : undefined}
              />
            ))}
            {line &&
              points
                .slice(1)
                .map(
                  (p, i) =>
                    !p.break &&
                    !p.unknown &&
                    !points[i].unknown &&
                    (!money || adjacentMonths(points[i].date, p.date)) && (
                      <line
                        key={p.key}
                        x1={x(i)}
                        y1={y(points[i].value)}
                        x2={x(i + 1)}
                        y2={y(p.value)}
                        className="stroke-teal-600 dark:stroke-teal-400"
                        strokeWidth={2.5}
                      />
                    ),
                )}
            {points.map((p, i) => {
              const selected = p.key === active.key;
              const name = p.date + "，" + display(p) + (money && !p.unknown ? "，" + p.count + " 笔" : "");
              return (
                <g
                  key={p.key}
                  tabIndex={selected ? 0 : -1}
                  role="button"
                  aria-pressed={selected}
                  aria-label={name}
                  className="cursor-pointer outline-none focus-visible:stroke-foreground"
                  onMouseEnter={() => setKey(p.key)}
                  onClick={() => {
                    setKey(p.key);
                    onPick(p);
                  }}
                  onFocus={() => setKey(p.key)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      onPick(p);
                      return;
                    }
                    const next =
                      e.key === "ArrowLeft"
                        ? e.currentTarget.previousElementSibling
                        : e.key === "ArrowRight"
                          ? e.currentTarget.nextElementSibling
                          : null;
                    if (next?.getAttribute("role") === "button") {
                      e.preventDefault();
                      (next as SVGGElement).focus();
                      next.scrollIntoView({ block: "nearest", inline: "nearest" });
                    }
                  }}
                >
                  <title>{name}</title>
                  <rect
                    x={x(i) - step / 2}
                    width={step}
                    y={17}
                    height={173}
                    rx={5}
                    className={selected ? "fill-teal-500/10" : "fill-transparent"}
                  />
                  {p.unknown ? null : line || p.value === 0 ? (
                    <circle
                      cx={x(i)}
                      cy={y(p.value)}
                      r={selected ? 5 : 3.5}
                      className="fill-teal-600 dark:fill-teal-400 stroke-card"
                      strokeWidth={1.5}
                    />
                  ) : (
                    <rect
                      x={x(i) - bar / 2}
                      width={bar}
                      y={Math.min(y(0), y(p.value))}
                      height={Math.max(1, Math.abs(y(0) - y(p.value)))}
                      rx={4}
                      className={selected ? "fill-teal-700 dark:fill-teal-300" : "fill-teal-500/70"}
                    />
                  )}
                  {i % every === 0 && (
                    <text
                      x={x(i)}
                      y={184}
                      textAnchor="middle"
                      fontSize={10}
                      fill="currentColor"
                      stroke="none"
                    >
                      {money
                        ? Number(p.date.slice(5, 7)) + "月"
                        : snapshots
                          ? p.date.slice(5, 10)
                          : p.date.slice(2, 7)}
                    </text>
                  )}
                </g>
              );
            })}
          </svg>
        </div>
      </div>
    </>
  );
}

function byteAxis(points: Point[]) {
  const { unit, label, tick, top } = chartScale(points.map((p) => ({ traffic_bytes: p.value })));
  return { unit, label, bottom: 0, step: tick * unit, top };
}
