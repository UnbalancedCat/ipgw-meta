import { useEffect, useRef, useState } from "react";
import { ChartColumn, ChartLine, ChevronDown, Database, Trash2 } from "lucide-react";
import { Button, Switch } from "./ui";
import { formatBytes } from "../lib/utils";
import { chartScale, recentPoints } from "../lib/history";
import type { BillPoint } from "../lib/api";
import type { useAccountHistory } from "../lib/useAccountHistory";

type History = ReturnType<typeof useAccountHistory>;

function TrendChart({ points }: { points: BillPoint[] }) {
  const [line, setLine] = useState(false);
  const [key, setKey] = useState("");
  const [width, setWidth] = useState(540);
  const viewport = useRef<HTMLDivElement>(null);
  const active = points.find((p) => p.key === key) ?? points[points.length - 1];
  const { label, top, tick } = chartScale(points);
  const plot = Math.max(180, width, points.length * 38);
  const step = plot / points.length;
  const x = (i: number) => step * (i + 0.5);
  const y = (p: BillPoint) => 164 - p.traffic_bytes / top * 140;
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
    <div className="space-y-3" data-no-tab-swipe="">
      <div className="flex flex-wrap justify-between items-center gap-2">
        <div aria-live="polite" className="flex flex-wrap items-baseline gap-2 tabular-nums">
          <strong className="text-2xl tracking-tight">{formatBytes(active.traffic_bytes)}</strong>
          <span className="text-xs text-muted-foreground">{active.date} · 第 {points.indexOf(active) + 1} 笔</span>
        </div>
        <div className="inline-flex gap-1 rounded-lg bg-muted p-1">
          {[false, true].map((value) => (
            <button key={String(value)} type="button" aria-pressed={line === value}
              onClick={() => setLine(value)}
              className={`inline-flex items-center gap-1.5 rounded-md px-2.5 py-1.5 text-xs ${line === value ? "bg-card shadow-sm font-semibold" : "text-muted-foreground"}`}>
              {value ? <ChartLine size={14} /> : <ChartColumn size={14} />}{value ? "折线" : "柱状"}
            </button>
          ))}
        </div>
      </div>
      <div className="flex text-muted-foreground select-none tabular-nums">
        <svg width={42} height={198} className="shrink-0" aria-hidden="true">
          <text x={34} y={11} textAnchor="end" fontSize={10} fill="currentColor">{label}</text>
          {[0, 1, 2, 3, 4].map((n) => (
            <text key={n} x={34} y={168 - n * 35} textAnchor="end" fontSize={10} fill="currentColor">
              {Number((tick * n).toFixed(3))}
            </text>
          ))}
        </svg>
        <div ref={viewport} className="min-w-0 flex-1 overflow-x-auto overscroll-x-contain">
          <svg width={plot} height={198} role="group" aria-label="按结算顺序查看流量，左右键切换账单" className="block">
            {[0, 1, 2, 3, 4].map((n) => (
              <line key={n} x1={0} x2={plot} y1={164 - n * 35} y2={164 - n * 35}
                stroke="currentColor" opacity={n ? 0.18 : 0.36} strokeDasharray={n ? "3 4" : undefined} />
            ))}
            {line && <polyline points={points.map((p, i) => `${x(i)},${y(p)}`).join(" ")}
              className="stroke-teal-600 dark:stroke-teal-400" strokeWidth={2.5} strokeLinejoin="round" fill="none" />}
            {points.map((p, i) => {
              const selected = p.key === active.key;
              const name = `第 ${i + 1} 笔，${p.date}，${formatBytes(p.traffic_bytes)}`;
              return (
                <g key={p.key} tabIndex={selected ? 0 : -1} role="button" aria-pressed={selected}
                  aria-label={name} className="cursor-pointer outline-none focus-visible:stroke-foreground"
                  onMouseEnter={() => setKey(p.key)} onClick={() => setKey(p.key)} onFocus={() => setKey(p.key)}
                  onKeyDown={(e) => {
                    const next = e.key === "ArrowLeft" ? e.currentTarget.previousElementSibling
                      : e.key === "ArrowRight" ? e.currentTarget.nextElementSibling : null;
                    if (next?.getAttribute("role") === "button") {
                      e.preventDefault();
                      (next as SVGGElement).focus();
                      next.scrollIntoView({ block: "nearest", inline: "nearest" });
                    }
                  }}>
                  <title>{name}</title>
                  <rect x={x(i) - step/2} width={step} y={17} height={173} rx={5}
                    className={selected ? "fill-teal-500/10" : "fill-transparent"} />
                  {line ? <circle cx={x(i)} cy={y(p)} r={selected ? 5 : 3.5}
                    className="fill-teal-600 dark:fill-teal-400 stroke-card" strokeWidth={1.5} />
                    : <rect x={x(i) - bar / 2} width={bar} y={y(p)} height={164 - y(p)} rx={4}
                        className={selected ? "fill-teal-700 dark:fill-teal-300" : "fill-teal-500/70"} />}
                  {i % every === 0 && (
                    <text x={x(i)} y={184} textAnchor="middle" fontSize={10} fill="currentColor" stroke="none">
                      {p.date.slice(2, 7)}
                    </text>
                  )}
                </g>
              );
            })}
          </svg>
        </div>
      </div>
    </div>
  );
}

function Settings({ model }: { model: History }) {
  const { local, busy } = model;
  const [enabled, setEnabled] = useState(local?.enabled ?? false);
  const [months, setMonths] = useState(local?.months ?? 12);
  const [deleting, setDeleting] = useState(false);
  if (!local) return null;
  const count = recentPoints(model.points, months).length;
  const dirty = enabled !== local.enabled || months !== local.months;
  return (
    <details className="rounded-lg border border-border bg-card px-3 text-xs">
      <summary className="cursor-pointer py-3 font-medium">
        历史保存设置 · {local.enabled ? `已开启，保留 ${local.months} 个月` : "未开启"}
      </summary>
      <div className="space-y-3 border-t border-border py-3">
        <div className="flex flex-wrap gap-3 items-center">
          <Switch checked={enabled} onCheckedChange={setEnabled} disabled={busy} ariaLabel="保存本账号结算趋势" />
          <span>保存当前账号的结算趋势</span>
          <select className="rounded-md border border-border bg-card p-1.5" aria-label="保留期限"
            disabled={!enabled || busy} value={months} onChange={(e) => setMonths(Number(e.target.value))}>
            {[3, 6, 12, 24].map((n) => <option key={n} value={n}>最近 {n} 个月</option>)}
          </select>
        </div>
        <p className="text-muted-foreground leading-relaxed">
          保存到运行 GUI 或 WebUI 的设备配置目录下的 bill-history 子目录（Docker 为数据卷）。同一实例的管理员无需校园网密码即可查看。
          仅保存日期、流量、查询时间和去重标识。完整账单仅保留在本窗口。
        </p>
        {dirty && <p role="status" className="font-medium">
          {enabled ? `将保留期限内的 ${count} 笔趋势，超期记录将被清除。` : "确认关闭会一并删除此账号的本地趋势。"}
        </p>}
        <div className="flex flex-wrap gap-2 items-center">
          <Button size="sm" disabled={busy || !dirty} onClick={() => void model.settings("save", enabled, months)}>
            {enabled ? "确认保存" : "确认关闭并删除"}
          </Button>
          {local.enabled && <Button variant="outline" size="sm" disabled={busy || dirty}
            onClick={() => deleting ? void model.settings("clear", true, months) : setDeleting(true)}>
            <Trash2 size={13} />{deleting ? "确认清空此账号的趋势" : "清空历史"}
          </Button>}
          {deleting && <Button variant="ghost" size="sm" onClick={() => setDeleting(false)}>取消</Button>}
        </div>
      </div>
    </details>
  );
}

export function BillTrend({ model }: { model: History }) {
  const { bills, local, points, busy } = model;
  const first = points[0];
  const last = points.at(-1);
  const latest = points.reduce((t, p) => Math.max(t, Date.parse(p.queried_at)), Date.parse(bills.queried) || 0);
  return (
    <section className="space-y-3 rounded-xl border border-border bg-muted/20 p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-sm font-semibold">历史结算流量</h3>
        <span className="flex items-center gap-1 text-xs text-muted-foreground">
          <Database size={13} />{local?.points.length ? "已保存趋势" + (bills.page.loaded ? "与本次查询" : "") : "本窗口查询"}
        </span>
      </div>
      {first && last ? <TrendChart points={points} /> : (
        <p className="py-5 text-center text-xs text-muted-foreground">
          {!model.ready || busy ? "读取中…" : bills.page.error ? "暂时无法取得结算数据" :
            bills.page.loaded ? "本次查询没有可绘制的记录" : "查询结算账单后即可查看趋势"}
        </p>
      )}
      <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
        <div className="text-muted-foreground space-y-1">
          <p>自助服务结算账单 · 已加载 {points.length} 笔</p>
          {first && last && <p className="tabular-nums">{first.date} 至 {last.date}</p>}
          {latest > 0 && <p>最近成功查询 {new Date(latest).toLocaleString()} · 仅反映已加载记录</p>}
          {bills.skipped > 0 && <p>{bills.skipped} 笔日期或流量无法识别，请查看明细。</p>}
        </div>
        {model.canFetch && <Button size="sm" variant="outline" disabled={busy}
          onClick={() => model.load("bills", bills.page.page + 1)}><ChevronDown size={14} />加载更早账单</Button>}
      </div>
      {local && <Settings model={model} key={local.revision} />}
    </section>
  );
}
