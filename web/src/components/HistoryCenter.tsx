import { CredentialChoice } from "./CredentialChoice";
import type { DeclarePassword } from "../lib/credentials";
import { useEffect, useLayoutEffect, useMemo, useState } from "react";
import { ChevronDown, ChevronUp, Download, RefreshCw, History, RotateCcw, Clock3, X } from "lucide-react";
import {
  categories,
  kinds,
  historyLabels,
  postHistory,
  afterDeclaration,
  download,
  type Account,
  type HistoryRow,
  type Filter,
  type Kind,
  type Stats,
  type Vault,
  type Point,
} from "../lib/vault";
import type { ProfileItem } from "../lib/api";
import { campusDay, campusTime } from "../lib/history";
import { formatMoney, formatBytes, formatDuration } from "../lib/utils";
import { paymentMonths, type CalendarMode } from "../lib/trends";
import { TrafficHeatmap } from "./TrafficHeatmap";
import { SeriesChart } from "./SeriesChart";
import { Button, Select } from "./ui";
import { Help, Menu, Sheet } from "./Overlays";
import { StorageNotice } from "./StorageNotice";
import { DatePicker } from "./DatePicker";
const titles = { usage: "上网流量", bills: "结算流量", recharges: "每月缴费" };
const amount = (n?: number) => (n == null ? "—" : formatMoney({ currency: "CNY", minor_units: n }));
const errorText = (e: unknown) => (e instanceof Error ? e.message : "操作失败，请重试");
const shortTime = (s?: string) => s?.split(".")[0].replace("T", " ") ?? "—";
const duration = (r: HistoryRow) => r.source === "gateway" ? "—" : formatDuration(r.seconds ?? 0);
const header = "flex flex-wrap items-center gap-2";
type Details = { records: HistoryRow[]; total: number; coverage?: Stats["coverage"] };
type PageMemory = {
  filter: Filter;
  search: string;
  year: number;
  source: string;
  stats?: Stats;
  details?: Details;
  scroll: { left?: number };
};
export type Memory = Partial<Record<Kind, PageMemory>>;
export type ViewState = {
  kind: Kind;
  mode: CalendarMode;
  line: Partial<Record<Kind, boolean>>;
  collapsed: Partial<Record<Kind, boolean>>;
};
export const initialView: ViewState = { kind: "usage", mode: "day", line: {}, collapsed: {} };
type Props = {
  vault: Vault;
  profile: ProfileItem | null;
  declarePassword: DeclarePassword;
  secure: boolean;
  view: ViewState;
  change: (v: ViewState) => void;
  memory: Memory;
};
export function HistoryCenter({ vault, profile, ...rest }: Props) {
  const x = vault.list.find((a) => a.user === profile?.username);
  if (!x || !profile || x.policy.archived)
    return (
      <div className="text-sm text-muted-foreground">
        <StorageNotice vault={vault} />
        {!vault.readError && (vault.loading
          ? "正在读取本地历史…"
          : x?.policy.archived
            ? "此账号已归档，可在设置中重新关联。"
            : "请选择账号配置")}
      </div>
    );
  return (
    <AccountHistory
      {...rest}
      vault={vault}
      profile={profile}
      x={x}
      key={JSON.stringify([x.id, profile.name, vault.storage, x.policy.data_revision ?? x.policy.revision])}
    />
  );
}
function AccountHistory({
  x,
  profile,
  vault,
  declarePassword,
  secure,
  view,
  change,
  memory,
}: Props & { x: Account; profile: ProfileItem }) {
  const [action, setAction] = useState<"full" | "refresh" | null>(null);
  const [scope, setScope] = useState("all");
  const [failure, setFailure] = useState<{ message: string; full: boolean; scope: string }>();
  const [busy, setBusy] = useState(false);
  const job = vault.jobs[x.id];
  const running = job?.state === "running";
  const kind = view.kind;
  function open(full: boolean, selected = full ? "all" : kind) {
    setFailure(undefined);
    setScope(selected);
    setAction(full ? "full" : "refresh");
  }
  async function run(password?: string, remember?: boolean) {
    setBusy(true);
    try {
      if (remember) await declarePassword(profile);
      await vault.sync(remember ? await afterDeclaration(x) : x, {
        filter: { kind: scope === "all" ? "" : scope },
        profile: profile.name,
        consent: true,
        password,
        full: action === "full",
      });
    } catch (e) {
      setFailure({ message: errorText(e), full: action === "full", scope });
    } finally {
      setBusy(false);
    }
  }
  return (
    <section className="vault space-y-4 min-w-0">
      <StorageNotice vault={vault} />
      <div className={header}>
        <div className="v-switch mr-auto" aria-label="历史类别">
          {kinds.map((k) => (
            <button key={k} aria-pressed={kind === k} onClick={() => change({ ...view, kind: k })}>
              {categories[k]}
            </button>
          ))}
        </div>
        <div className="flex gap-2 items-center">
          <Menu
            label="最近同步"
            button={
              <Clock3 size={15} className={job && !running && job.state !== "done" ? "text-amber-500" : ""} />
            }
          >
            {(close) => (
              <div className="p-3 max-w-64 space-y-2">
                <strong>最近同步</strong>
                <p>
                  {job
                    ? (running ? "同步中" : job.message) +
                      (job.kind === "snapshots" ? "" : " · " + job.count + " 条")
                    : "尚无同步记录"}
                </p>
                {job && (
                  <p className="text-xs text-muted-foreground">{campusTime(new Date(job.updated * 1000))}</p>
                )}
                {!running && x.policy.backfill_status && !(x.policy.backfill_status === "waiting" && x.policy.waiting_manual) ? (
                  <>
                    <p>历史未补齐，可手动继续。</p>
                    <Button size="sm" onClick={() => { close(); open(true); }}>选择范围并继续</Button>
                  </>
                ) : job && !running && job.state !== "done" && (
                  <Button
                    size="sm"
                    onClick={() => {
                      close();
                      open(job.full || !!job.backfill_once);
                    }}
                  >
                    重新选择范围并重试
                  </Button>
                )}
              </div>
            )}
          </Menu>
          <button className="v-btn" disabled={busy || running} onClick={() => open(false)}>
            <RefreshCw size={14} />
            刷新最新
          </button>
          <button className="v-btn primary" disabled={busy || running} onClick={() => open(true)}>
            <History size={14} />
            拉取全部历史
          </button>
        </div>
      </div>
      {action && (
        <Sheet title={action === "full" ? "拉取全部历史" : "刷新最新"} close={() => setAction(null)}>
          <div className={header}>
            同步范围
            <Select
              ariaLabel="同步范围"
              value={scope}
              onValueChange={setScope}
              options={[
                { value: "all", label: "全部类别" },
                ...[...kinds, "daily" as const].map((k) => ({
                  value: k,
                  label: k === "usage" ? "上网明细与每日流量" : historyLabels[k],
                })),
              ]}
            />
          </div>
          <p className="text-muted-foreground">
            {action === "full"
              ? "获取官网仍可见的记录，可能重新获取清空过的数据。"
              : "合并最近的记录，保留已加载历史。"}
            未开启保存的类别仅在当前窗口可见。
          </p>
          <CredentialChoice
            profile={profile}
            secure={secure}
            busy={busy || running}
            onCancel={() => setAction(null)}
            onConfirm={(password, remember) => {
              setAction(null);
              void run(password, remember);
            }}
          />
        </Sheet>
      )}
      {failure && (
        <Sheet title="未能启动同步" close={() => setFailure(undefined)}>
          <p role="alert">{failure.message}</p>
          <Button onClick={() => open(failure.full, failure.scope)}>重试</Button>
        </Sheet>
      )}
      <HistoryView pull={busy || running ? undefined : () => open(true, kind)} key={kind} x={x} vault={vault} view={view} change={change} memory={memory} />
    </section>
  );
}
export function ExportCSV({ x, filter }: { x: Account; filter: Filter }) {
  const [error, setError] = useState("");
  return (
    <>
      <Menu
        label="导出 CSV"
        button={
          <>
            <Download size={14} />
            <span className="csv-label">CSV</span>
          </>
        }
      >
        {(close) => (
          <>
            {["redacted", "csv"].map((a) => (
              <button
                key={a}
                onClick={() => {
                  close();
                  void download(x, a, filter).catch((e) => setError(errorText(e)));
                }}
              >
                {a === "redacted" ? "隐藏 IP 和编号" : "含完整信息"}
              </button>
            ))}
          </>
        )}
      </Menu>
      {error && (
        <Sheet title="导出失败" close={() => setError("")}>
          {error}
        </Sheet>
      )}
    </>
  );
}
export function HistoryView({
  pull,
  x,
  vault,
  view,
  change,
  memory,
}: Pick<Props, "vault" | "view" | "change"> & { x: Account; memory?: Memory; pull?: () => void }) {
  const { kind, mode } = view;
  const usage = kind === "usage",
    money = kind === "recharges",
    displayYear = usage || money;
  const currentYear = Number(campusDay(new Date()).slice(0, 4));
  const cached = memory?.[kind];
  const [year, setYear] = useState(cached?.year ?? currentYear);
  const [source, setSource] = useState(cached?.source ?? (usage ? "combined" : ""));
  const [stats, setStats] = useState<Stats | undefined>(cached?.stats);
  const [filter, set] = useState<Filter>(cached?.filter ?? { kind, page: 1, size: 10 });
  const [details, setDetails] = useState<Details | undefined>(cached?.details);
  const [error, setError] = useState("");
  const [chartError, setChartError] = useState("");
  const [search, setSearch] = useState(cached?.search ?? "");
  const [scroll, setScroll] = useState<{ left?: number }>(cached?.scroll ?? {});
  const collapsed = view.collapsed[kind],
    line = Boolean(view.line[kind]);
  const update = (f: Partial<Filter>) => {
    set((prev) => ({ ...prev, page: 1, ...f }));
    setError("");
  };
  useLayoutEffect(() => {
    if (memory) memory[kind] = { year, source, stats, filter, search, details, scroll };
  }, [memory, kind, year, source, stats, filter, search, details, scroll]);
  useEffect(() => {
    if (collapsed) return;
    let live = true;
    setChartError("");
    postHistory<Stats>("statistics", x, {
      filter: { kind, source, ...(displayYear ? { from: year + "-01-01", to: year + "-12-31" } : {}) },
    })
      .then((data) => {
        if (!live) return;
        if (source === "estimates" && !data.points.length) {
          setSource("combined");
          setStats(undefined);
          return;
        }
        setStats(data);
      })
      .catch((e) => {
        if (live) setChartError(errorText(e));
      });
    return () => {
      live = false;
    };
  }, [x.id, kind, source, year, vault.epoch, collapsed, displayYear]);
  useEffect(() => {
    let live = true;
    setError("");
    const timer = window.setTimeout(
      () => {
        postHistory<Details>("records", x, { filter })
          .then((data) => {
            if (!live) return;
            if (!data.records.length && (filter.page ?? 1) > 1) {
              update({ page: 1 });
              return;
            }
            setDetails(data);
          })
          .catch((e) => {
            if (live) setError(errorText(e));
          });
      },
      filter.search ? 120 : 0,
    );
    return () => {
      live = false;
      window.clearTimeout(timer);
    };
  }, [x.id, filter, vault.epoch]);
  const points = useMemo(
    () =>
      !stats
        ? []
        : money
          ? paymentMonths(year, stats.points, stats.coverage)
          : [...stats.points].sort((a, b) => a.date.localeCompare(b.date)),
    [stats, year, money],
  );
  const page = filter.page ?? 1,
    pages = Math.max(1, Math.ceil((details?.total ?? 0) / (filter.size ?? 10)));
  const pickPoint = (p: Point) => {
    const d = p.date.length === 7 ? p.date + "-01" : p.date.slice(0, 10);
    update({
      from: d,
      to: money ? new Date(Date.UTC(year, Number(p.date.slice(-2)), 0)).toISOString().slice(0, 10) : d,
    });
  };
  const official = stats?.sources?.filter((v) => v.source === "official") ?? [];
  const estimates = stats?.sources?.some((v) => v.source === "package" || v.source === "gateway");
  const options = [
    { value: "combined", label: "综合" },
    { value: "official", label: "官方统计" },
    { value: "usage", label: "明细小计" },
  ];
  if (estimates || source === "estimates") options.push({ value: "estimates", label: "快照估算" });
  const clear = () => {
    setSearch("");
    update({ from: "", to: "", search: "" });
  };
  return (
    <>
      <div className="v-panel min-w-0" data-no-tab-swipe="" aria-label={titles[kind]}>
        <div className="chart-head" data-collapsed={!!collapsed}>
          <div className="flex items-center gap-2">
            <button
              className="inline-flex items-center gap-1 font-semibold text-sm"
              aria-expanded={!collapsed}
              onClick={() => change({ ...view, collapsed: { ...view.collapsed, [kind]: !collapsed } })}
            >
              {collapsed ? <ChevronDown size={15} /> : <ChevronUp size={15} />}
              {titles[kind]}
            </button>
            {usage && (
              <Select
                ariaLabel="数据来源"
                className="w-28"
                value={source}
                onValueChange={setSource}
                options={options}
              />
            )}
            <Help info label="图表说明">
              {usage
                ? "每天优先采用官方统计，缺日时依次取下线日明细、套餐和网关估算。月累计每月 1 日重置，缺日后留空。"
                : money
                  ? "按校园自然月汇总，保留金额正负号。未覆盖的月份留空。"
                  : "每笔按结算日期展示，同月可有多笔。"}
              {official.length > 0 && (
                <div>
                  官方统计 {official[0].date} 至 {official.at(-1)?.date} · {official.length} 天
                </div>
              )}
              {usage && !estimates && <div>同日同来源至少两次有效采样才可估算。</div>}
              {stats?.coverage && (
                <div>
                  最近同步 {campusTime(new Date(stats.coverage.updated * 1000))} ·{" "}
                  {stats.coverage.complete ? "已到官网末页" : "部分记录"}
                </div>
              )}
              {Boolean(stats?.skipped) && <div>{stats?.skipped} 笔未纳入</div>}
            </Help>
          </div>
          {!collapsed && (
            <div className="flex gap-2 items-center justify-between">
              {displayYear && (
                <Select
                  ariaLabel="年份"
                  value={String(year)}
                  onValueChange={(v) => {
                    setYear(+v);
                    setStats(undefined);
                    setScroll({});
                    setSource(usage ? "combined" : "");
                    update({ from: "", to: "" });
                  }}
                  options={Array.from({ length: currentYear - 1999 }, (_, i) => ({
                    value: String(currentYear - i),
                    label: currentYear - i + " 年",
                  }))}
                />
              )}
              <div className="v-switch">
                {usage
                  ? (["day", "week", "cumulative"] as const).map((m) => (
                      <button key={m} aria-pressed={mode === m} onClick={() => change({ ...view, mode: m })}>
                        {{ day: "日", week: "周", cumulative: "月累计" }[m]}
                      </button>
                    ))
                  : ["柱状图", "折线图"].map((t, i) => (
                      <button
                        key={t}
                        aria-pressed={line === Boolean(i)}
                        onClick={() => change({ ...view, line: { ...view.line, [kind]: Boolean(i) } })}
                      >
                        {t}
                      </button>
                    ))}
              </div>
            </div>
          )}
        </div>
        {!collapsed && (
          <div className="chart-slot" aria-busy={!stats && !chartError}>
            {chartError && (
              <div role="alert" className="chart-alert">
                {chartError} <button onClick={vault.reload}>重试</button>
              </div>
            )}
            {!stats ? (
              !chartError && <div className="chart-skeleton" role="status" aria-label="正在读取图表" />
            ) : usage ? (
              <TrafficHeatmap
                key={year}
                points={stats.points}
                year={year}
                mode={mode}
                scroll={scroll}
                onChoose={(from, to) => update({ from, to })}
              />
            ) : points.length ? (
              <SeriesChart
                key={year}
                points={points}
                money={money}
                line={line}
                onPick={pickPoint}
                scroll={scroll}
              />
            ) : (
              <div className="m-auto text-muted-foreground">暂无记录</div>
            )}
          </div>
        )}
      </div>
      <div className="history-tools">
        <strong>
          {categories[kind]}{" "}
          <span className="font-normal text-muted-foreground tabular-nums">
            {details ? details.total + " 条" : "—"}
          </span>
          <span className="history-coverage">
            {details?.coverage?.complete === false && (
              <Help info label="部分记录" trigger="部分记录">
                <p>尚未拉到末页。增量查询每类最多 5 页，保存范围受期限限制。</p>
                {details.coverage.from && details.coverage.to && (
                  <p>{details.coverage.from} 至 {details.coverage.to}</p>
                )}
                <p>最近查询 {campusTime(new Date(details.coverage.updated * 1000))}</p>
                <button className="v-btn mt-2" disabled={!pull} onClick={pull}>拉取全部历史</button>
              </Help>
            )}
          </span>
        </strong>
        <div className="history-search">
          <input
            type="text"
            aria-label={usage ? "查找 IP" : "查找编号"}
            placeholder={usage ? "查找 IP" : "查找编号"}
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              update({ search: e.target.value.trim() });
            }}
          />
          {search && (
            <button
              aria-label="清空搜索"
              onClick={() => {
                setSearch("");
                update({ search: "" });
              }}
            >
              <X size={14} />
            </button>
          )}
        </div>
        <DatePicker from={filter.from} to={filter.to} apply={(from, to) => update({ from, to })} />
        <button
          className="v-btn"
          aria-label="重置筛选"
          disabled={!filter.from && !filter.to && !search}
          onClick={clear}
        >
          <RotateCcw size={15} />
        </button>
        <ExportCSV x={x} filter={filter} />
      </div>
      {error && (
        <div role="alert">
          {error} <button onClick={vault.reload}>重试</button>
        </div>
      )}
      <div className="sm:hidden space-y-2">
        <Select
          ariaLabel="排序"
          value={(filter.sort ?? "stamp") + (filter.asc ? "+" : "-")}
          onValueChange={(v) => update({ sort: v.slice(0, -1), asc: v.endsWith("+") })}
          options={["时间从新到旧", "时间从旧到新", "数值从高到低", "数值从低到高"].map((label, i) => ({
            label,
            value: ["stamp-", "stamp+", "value-", "value+"][i],
          }))}
        />
        {details?.records.map((r) => (
          <article className="border-b border-border py-2 space-y-1 tabular-nums" key={r.key}>
            <div className={header + " justify-between"}>
              <span>{shortTime(r.at)}{r.imported && " · 导入"}</span>
              <strong>{money ? amount(r.value) : formatBytes(r.value)}</strong>
            </div>
            <div className={header + " text-muted-foreground justify-between"}>
              {usage ? (
                <>
                  <span>{r.ip}</span>
                  <span>{duration(r)}</span>
                </>
              ) : (
                <span className="break-all">{r.number}</span>
              )}
              {kind === "bills" && (
                <span>
                  {amount(r.cost)} · {duration(r)}
                </span>
              )}
            </div>
            {usage && <div className="text-muted-foreground">上线 {shortTime(r.start)}</div>}
          </article>
        ))}
      </div>
      <div className="hidden sm:block overflow-x-auto overscroll-x-contain" data-no-tab-swipe="">
        <table className="w-full text-left whitespace-nowrap tabular-nums">
          <thead>
            <tr>
              <th>{usage ? "上线时间" : "编号"}</th>
              <th>
                <button
                  onClick={() =>
                    update({ sort: "stamp", asc: filter.sort === "value" ? false : !filter.asc })
                  }
                >
                  {usage ? "下线时间" : money ? "缴费时间" : "结算日期"}{" "}
                  {filter.sort !== "value" ? (filter.asc ? "↑" : "↓") : "↕"}
                </button>
              </th>
              {usage && <th>IP 地址</th>}
              <th>
                <button
                  onClick={() =>
                    update({ sort: "value", asc: filter.sort === "value" ? !filter.asc : false })
                  }
                >
                  {money ? "缴费金额" : "流量"} {filter.sort === "value" ? (filter.asc ? "↑" : "↓") : "↕"}
                </button>
              </th>
              {!money && <th>时长</th>}
              {kind === "bills" && <th>费用</th>}
            </tr>
          </thead>
          <tbody>
            {details?.records.map((r) => (
              <tr key={r.key}>
                <td>
                  {usage ? shortTime(r.start) : r.number}
                  {r.imported && " · 导入"}
                </td>
                <td>{shortTime(r.at)}</td>
                {usage && <td className="font-mono">{r.ip}</td>}
                <td>{money ? amount(r.value) : formatBytes(r.value)}</td>
                {!money && <td>{duration(r)}</td>}
                {kind === "bills" && <td>{amount(r.cost)}</td>}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {!details?.records.length && (
        <p className="text-muted-foreground text-center">
          {!details
            ? "读取中…"
            : filter.from || filter.to || search
              ? "没有符合筛选的记录"
              : "暂无记录，可刷新最新或拉取全部历史"}
        </p>
      )}
      <div className={header + " justify-end"}>
        <Select
          className="mr-auto max-sm:px-2"
          ariaLabel="每页显示"
          value={String(filter.size)}
          onValueChange={(v) => update({ size: +v })}
          options={[10, 20, 50, 100].map((v) => ({ value: String(v), label: v + " 条 / 页" }))}
        />
        <HistoryPager page={page} pages={pages} onChange={(page) => update({ page })} />
      </div>
    </>
  );
}

type PagerProps = { page: number; pages: number; onChange: (page: number) => void };

export function HistoryPager({ page, pages, onChange }: PagerProps) {
  // Reserve both sides of "999 / 999" even when filtering reduces the total.
  const digits = Math.max(3, String(pages).length);
  return (
    <div className="flex shrink-0 items-center gap-1 sm:gap-2">
      <button type="button" className="v-btn" disabled={page <= 1} onClick={() => onChange(page - 1)}>
        上一页
      </button>
      <span className="text-center tabular-nums whitespace-nowrap" style={{ minWidth: (digits * 2 + 3) + "ch" }}>
        {page} / {pages}
      </span>
      <button type="button" className="v-btn" disabled={page >= pages} onClick={() => onChange(page + 1)}>
        下一页
      </button>
    </div>
  );
}

export function SyncIndicator({ vault }: { vault: Vault }) {
  const [open, setOpen] = useState(false);
  const [error, setError] = useState("");
  const active = Object.values(vault.jobs).filter((j) => j.state === "running" && vault.accounts[j.account]);
  if (!active.length) return null;
  return (
    <div className="vault fixed right-5 bottom-24 sm:bottom-6 z-30 rounded-xl border border-border bg-card shadow-lg max-w-[90vw] p-3 space-y-2">
      <button className={header} onClick={() => setOpen(!open)}>
        <RefreshCw size={14} className="animate-spin" />
        正在同步 {active.length} 个账号 · {active[0].count} 条 <ChevronUp size={14} />
      </button>
      {open &&
        active.map((j) => (
          <div key={j.id} className={header}>
            <span>
              {vault.accounts[j.account].user} · {historyLabels[j.kind]}
              {j.kind !== "daily" && j.kind !== "snapshots" && " · 第 " + (j.page || 1) + " 页"}
            </span>
            <button
              className="v-btn"
              onClick={() =>
                void vault
                  .sync(vault.accounts[j.account], { action: "cancel", first: j.id })
                  .catch((e) => setError(errorText(e)))
              }
            >
              取消同步
            </button>
          </div>
        ))}
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
