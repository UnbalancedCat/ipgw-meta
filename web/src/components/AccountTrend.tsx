import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { ChartColumn, ChartLine, ChevronDown, Info } from "lucide-react";
import { Button } from "./ui";
import { TrafficHeatmap } from "./TrafficHeatmap";
import { SeriesChart } from "./SeriesChart";
import { campusTime } from "../lib/history";
import type { useAccountHistory } from "../lib/useAccountHistory";

type History = ReturnType<typeof useAccountHistory>;

function ChartInfo({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState(false);
  const id = useId();
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const close = (e: PointerEvent) => { if (!ref.current?.contains(e.target as Node)) setOpen(false); };
    document.addEventListener("pointerdown", close);
    return () => document.removeEventListener("pointerdown", close);
  }, [open]);
  return (
    <div ref={ref} onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget)) setOpen(false); }}
      onKeyDown={(e) => { if (e.key === "Escape" && open) { e.stopPropagation(); setOpen(false); } }}>
      <button type="button" aria-label="图表信息" aria-expanded={open} aria-controls={id}
        onClick={() => setOpen(!open)} className="p-1 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground">
        <Info size={14} />
      </button>
      {open && <div id={id} className="absolute z-20 left-0 top-full mt-1 w-72 max-w-full rounded-xl border border-border bg-card p-3 text-xs leading-relaxed text-muted-foreground shadow-lg">
        {children}
      </div>}
    </div>
  );
}

export function AccountTrend({ model }: { model: History }) {
  const { kind, bills, points, traffic, paymentsTrend, local, view, setView } = model;
  const usage = kind === "usage";
  const money = kind === "recharges";
  const title = { usage: "上网流量", bills: "历史结算流量", recharges: "月度缴费" }[kind];
  const series = usage ? [] : money ? paymentsTrend.points : points.map((p) => ({
    key: p.key, date: p.date, value: p.traffic_bytes,
  }));
  const dates = usage ? [...traffic.days.keys()].sort() : series.map((p) => p.date);
  const { queried, skipped, count } = usage ? traffic : money ? paymentsTrend : {
    queried: points.reduce((t, p) => Math.max(t, Date.parse(p.queried_at)), Date.parse(bills.queried) || 0),
    skipped: bills.skipped, count: points.length,
  };
  const source = usage ? "上网明细按校园时间的下线日汇总，跨日连接计入下线当天。斜纹表示缺数，灰色表示零流量。虚线周柱仅含已取得的日期。"
    : money ? "缴费记录按校园自然月汇总，仅统计已加载的人民币金额。"
    : "自助服务结算账单" + (local?.points.length ? "与本地趋势" : "") + "，每笔单独展示。";
  const partial = skipped > 0 || (model.page.loaded && model.page.last === null);
  const chip = usage ? "明细小计" : partial ? "部分" : "";
  return (
    <section className="min-w-0 space-y-2 rounded-xl border border-border bg-muted/15 p-3 sm:p-4" data-no-tab-swipe="" aria-label={title}>
      <div className="relative flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-1">
          <button type="button" className="inline-flex items-center gap-1.5 text-sm font-semibold"
            aria-expanded={!view.collapsed} onClick={() => setView({ collapsed: !view.collapsed })}>
            <ChevronDown size={15} className={view.collapsed ? "-rotate-90" : ""} />{title}
          </button>
          {chip && <span className="rounded-md bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">{chip}</span>}
          <ChartInfo>
            <p className="mb-1 font-medium text-foreground">已加载 {count} {usage ? "条" : "笔"}</p>
            {dates.length > 0 && <p>{dates[0]} 至 {dates.at(-1)}</p>}
            {queried > 0 && <p>最近查询 {campusTime(new Date(queried))}</p>}
            <p className="mt-1">{source}</p>
            {!usage && partial && <p>仅反映已加载的有效记录。</p>}
            {usage && <p>明细小计无法计算完整月累计。</p>}
            {skipped > 0 && <p className="text-amber-700 dark:text-amber-300">{skipped} 条日期或数值无效，未计入图表。</p>}
          </ChartInfo>
        </div>
        {!view.collapsed && <div className="inline-flex items-center rounded-lg bg-muted p-0.5 text-xs">
          {[false, true].map((alternate) => (
            <button type="button" key={String(alternate)} aria-pressed={view.alternate === alternate}
              onClick={() => setView({ alternate })}
              className={"inline-flex items-center gap-1 rounded-md px-2.5 py-1.5 " +
                (view.alternate === alternate ? "bg-card shadow-sm font-medium" : "text-muted-foreground")}>
              {usage ? (alternate ? "周" : "日") : alternate ? <><ChartLine size={14} />折线</> : <><ChartColumn size={14} />柱状</>}
            </button>
          ))}
          {usage && <button type="button" className="px-2 py-1.5 text-muted-foreground/60 cursor-not-allowed"
            disabled title="明细小计无法计算完整月累计">累计</button>}
        </div>}
      </div>
      {!view.collapsed && dates.length > 0 && (usage
        ? <TrafficHeatmap days={traffic.days} weekly={view.alternate} />
        : <SeriesChart points={series} money={money} line={view.alternate} />)}
      {!view.collapsed && !dates.length && skipped > 0 && (
        <p className="py-4 text-center text-xs text-muted-foreground">没有可绘制的记录</p>
      )}
    </section>
  );
}

export function EarlierBills({ model }: { model: History }) {
  return model.canFetch && <Button size="sm" variant="outline" disabled={model.busy || !model.ready}
    onClick={() => model.load("bills", model.bills.page.page + 1)}><ChevronDown size={14} />加载更早账单</Button>;
}
