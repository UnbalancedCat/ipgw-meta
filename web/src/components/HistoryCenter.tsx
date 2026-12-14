import { useEffect, useMemo, useState } from "react";
import { ChevronDown, ChevronUp, Download, Info, RefreshCw, History, X } from "lucide-react";
import {
  categories,
  historyKinds,
  historyLabels,
  kinds,
  postHistory,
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
import { formatBytes, formatMoney, formatDuration } from "../lib/utils";
import { paymentMonths, type CalendarMode } from "../lib/trends";
import { TrafficHeatmap } from "./TrafficHeatmap";
import { SeriesChart } from "./SeriesChart";
import "./history.css";

const titles = { usage: "上网流量", bills: "结算流量", recharges: "每月缴费", snapshots: "流量快照" };
const sourceNames: Record<string, string> = { package: "套餐", gateway: "网关" };
const amount = (n?: number) => (n == null ? "—" : formatMoney({ currency: "CNY", minor_units: n }));
const errorText = (e: unknown) => (e instanceof Error ? e.message : "操作失败，请重试");
const shortTime = (s?: string) => s?.split(".")[0].replace("T", " ") ?? "—";
const header = "flex flex-wrap items-center gap-2";
export type ViewState = {
  kind: Kind;
  mode: CalendarMode;
  line: Partial<Record<Kind, boolean>>;
  collapsed: Partial<Record<Kind, boolean>>;
};
export const initialView: ViewState = {
  kind: "usage",
  mode: "day",
  line: { snapshots: true },
  collapsed: {},
};
type Props = {
  vault: Vault;
  profile: ProfileItem | null;
  prompt: (purpose: string, cb: (pw?: string) => Promise<void>) => void;
  view: ViewState;
  change: (v: ViewState) => void;
};
export function HistoryCenter({ vault, profile, ...rest }: Props) {
  const x = vault.list.find((a) => a.user === profile?.username);
  if (vault.warning && !x)
    return (
      <div role="alert" className="text-sm">
        {vault.warning} <button onClick={vault.reload}>重试</button>
      </div>
    );
  if (!x || !profile || x.policy.archived)
    return (
      <div className="text-sm text-muted-foreground">
        {vault.loading
          ? "正在读取本地历史…"
          : x?.policy.archived
            ? "此账号已归档，可在设置中重新关联。"
            : "请选择账号配置"}
      </div>
    );
  return (
    <AccountHistory
      {...rest}
      vault={vault}
      profile={profile}
      x={x}
      key={x.id + profile.name + x.policy.revision}
    />
  );
}

function AccountHistory({
  x,
  profile,
  vault,
  prompt,
  view,
  change,
}: Props & { x: Account; profile: ProfileItem }) {
  const [action, setAction] = useState<"full" | "refresh" | null>(null);
  const [scope, setScope] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const job = vault.jobs[x.id];
  const running = job?.state === "running";
  const kind = view.kind;
  async function run(password?: string) {
    setError("");
    setBusy(true);
    try {
      await vault.sync(x, {
        filter: { kind: scope },
        profile: profile.name,
        consent: true,
        password,
        full: action === "full",
      });
      setAction(null);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <section className="vault space-y-4 min-w-0">
      {vault.warning && <p role="alert">{vault.warning}</p>}
      <div className={header}>
        <div className="v-switch mr-auto" aria-label="历史类别">
          {kinds.map((k) => (
            <button
              key={k}
              aria-pressed={kind === k}
              onClick={() => {
                change({ ...view, kind: k });
                setAction(null);
              }}
            >
              {categories[k]}
            </button>
          ))}
        </div>
        <button
          className="v-btn"
          disabled={running}
          onClick={() => {
            setScope(kind);
            setAction("refresh");
          }}
        >
          <RefreshCw size={14} />
          刷新最新
        </button>
        <button
          className="v-btn primary"
          disabled={running}
          onClick={() => {
            setScope("");
            setAction("full");
          }}
        >
          <History size={14} />
          拉取全部历史
        </button>
      </div>
      {action && (
        <div className="v-panel space-y-3">
          <div className={header}>
            <strong>{action === "full" ? "拉取全部历史" : "刷新最新"}</strong>
            <select aria-label="同步范围" value={scope} onChange={(e) => setScope(e.target.value)}>
              <option value="">全部类别</option>
              {historyKinds.map((k) => (
                <option key={k} value={k}>
                  {k === "usage" ? "上网明细与每日流量" : historyLabels[k]}
                </option>
              ))}
            </select>
          </div>
          <p>
            使用 {profile.name} 的{profile.credential.provider === "prompt" ? "本次输入" : "已配置凭据"}作为
            CAS 密码查询自助服务。Gateway Key 不适用。
          </p>
          <p className="text-muted-foreground">
            {action === "full"
              ? "获取官网仍可见的记录，可能重新获取清空过的数据。"
              : "合并最近的记录，保留已加载历史。"}
            {(!scope || scope === "daily" || scope === "usage") && "每日流量以官网提供的日期为限。"}
            未开启保存的类别仅在当前窗口可见。
          </p>
          <div className={header}>
            <button
              className="v-btn primary"
              disabled={busy || running}
              onClick={() => prompt("同步自助服务历史", run)}
            >
              确认查询
            </button>
            <button className="v-btn" onClick={() => setAction(null)}>
              取消
            </button>
          </div>
        </div>
      )}
      {error && <p role="alert">{error}</p>}
      {job && !running && (
        <p role="status" className="text-muted-foreground">
          {job.message} · {job.count} 条 · {campusTime(new Date(job.updated * 1000))}
        </p>
      )}
      <HistoryView key={kind} x={x} vault={vault} view={view} change={change} />
    </section>
  );
}

export function HistoryView({
  x,
  vault,
  view,
  change,
}: Pick<Props, "vault" | "view" | "change"> & { x: Account }) {
  const { kind, mode } = view;
  const usage = kind === "usage",
    money = kind === "recharges",
    snap = kind === "snapshots";
  const currentYear = Number(campusDay(new Date()).slice(0, 4));
  const [year, setYear] = useState(currentYear);
  const [month, setMonth] = useState(campusDay(new Date()).slice(0, 7));
  const [source, setSource] = useState(usage ? "combined" : snap ? "package" : "");
  const [stats, setStats] = useState<Stats>();
  const official = usage && stats?.sources ? stats.sources.filter((v) => v.source === "official") : [];
  const [filter, set] = useState<Filter>({ kind, page: 1, size: 10, source: snap ? source : "" });
  const [details, setDetails] = useState<{ records: HistoryRow[]; total: number }>();
  const [error, setError] = useState("");
  const [chartError, setChartError] = useState("");
  const [compare, setCompare] = useState<HistoryRow[]>([]);
  const [delta, setDelta] = useState("");
  const [info, showInfo] = useState(false);
  const [search, setSearch] = useState("");
  const collapsed = view.collapsed[kind],
    line = Boolean(view.line[kind]);
  const update = (f: Partial<Filter>) => {
    set((prev) => ({ ...prev, page: 1, ...f }));
    setError("");
  };
  const choose = (from: string, to: string) => {
    if (filter.from === from && filter.to === to) update({ from: "", to: "" });
    else update({ from, to });
  };
  const displayYear = usage || money;
  useEffect(() => {
    if (collapsed) return;
    let live = true;
    setChartError("");
    postHistory<Stats>("statistics", x, {
      filter: {
        kind,
        source,
        ...(displayYear
          ? { from: year + "-01-01", to: year + "-12-31" }
          : snap
            ? { from: month + "-01", to: month + "-31" }
            : {}),
      },
    })
      .then((data) => {
        if (live) setStats(data);
      })
      .catch((e) => {
        if (live) setChartError(errorText(e));
      });
    return () => {
      live = false;
    };
  }, [x.id, kind, source, year, vault.epoch, collapsed, displayYear, snap, month]);
  useEffect(() => {
    let live = true;
    setError("");
    const timer = window.setTimeout(() => {
      postHistory<{ records: HistoryRow[]; total: number }>("records", x, { filter })
        .then((data) => {
          if (live) {
            if (!data.records.length && (filter.page ?? 1) > 1) {
              update({ page: 1 });
              return;
            }
            setDetails(data);
          }
        })
        .catch((e) => {
          if (live) setError(errorText(e));
        });
    }, 40);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [x.id, filter, vault.epoch]);
  useEffect(() => {
    setDelta("");
    if (compare.length !== 2) return;
    let live = true;
    const [a, b] = [...compare].sort((a, b) => a.at.localeCompare(b.at));
    postHistory<{ increase_bytes: number }>("snapshots", x, { filter: { kind }, first: a.key, second: b.key })
      .then((d) => {
        if (live) setDelta("约增加 " + formatBytes(d.increase_bytes));
      })
      .catch(() => {
        if (live) setDelta("请选择同一来源、同一自然月且计数连续的两个快照");
      });
    return () => {
      live = false;
    };
  }, [compare, kind, x.id]);
  const points = useMemo(() => {
    if (!stats) return [];
    if (money) return paymentMonths(year, stats.points, stats.coverage);
    return [...stats.points].sort((a, b) => a.date.localeCompare(b.date));
  }, [stats, year, money]);
  const page = filter.page ?? 1,
    pages = Math.max(1, Math.ceil((details?.total ?? 0) / (filter.size ?? 10)));
  const [csv, setCSV] = useState(false);
  const pickPoint = (p: Point) => {
    if (money)
      choose(
        p.date + "-01",
        new Date(Date.UTC(year, Number(p.date.slice(-2)), 0)).toISOString().slice(0, 10),
      );
    else {
      const d = p.date.length === 7 ? p.date + "-01" : p.date.slice(0, 10);
      choose(d, d);
    }
  };
  return (
    <>
      <div className="v-panel min-w-0 space-y-3" data-no-tab-swipe="" aria-label={titles[kind]}>
        <div className={header}>
          <button
            className="inline-flex items-center gap-1 font-semibold text-sm"
            aria-expanded={!collapsed}
            onClick={() => change({ ...view, collapsed: { ...view.collapsed, [kind]: !collapsed } })}
          >
            {collapsed ? <ChevronDown size={15} /> : <ChevronUp size={15} />}
            {titles[kind]}
          </button>
          {(usage || snap) && (
            <select
              aria-label="数据来源"
              value={source}
              onChange={(e) => {
                const value = e.target.value;
                setSource(value);
                if (snap) {
                  setStats(undefined);
                  setCompare([]);
                  update({ source: value, from: "", to: "" });
                }
              }}
            >
              {usage ? (
                <>
                  <option value="combined">综合</option>
                  <option value="official">官方统计</option>
                  <option value="usage">明细小计</option>
                  <option value="estimates">快照估算</option>
                </>
              ) : (
                <>
                  <option value="package">套餐</option>
                  <option value="gateway">网关</option>
                </>
              )}
            </select>
          )}
          <button
            className="text-muted-foreground"
            aria-label="图表说明"
            aria-expanded={info}
            onClick={() => showInfo(!info)}
          >
            <Info size={15} />
          </button>
          {!collapsed && (
            <div className={header + " ml-auto"}>
              {snap && (
                <input
                  aria-label="快照月份"
                  className="w-36"
                  type="month"
                  value={month}
                  onChange={(e) => {
                    if (e.target.value) {
                      setMonth(e.target.value);
                      setStats(undefined);
                    }
                  }}
                />
              )}
              {displayYear && (
                <select
                  aria-label="年份"
                  value={year}
                  onChange={(e) => {
                    setYear(Number(e.target.value));
                    setStats(undefined);
                    update({ from: "", to: "" });
                  }}
                >
                  {Array.from({ length: currentYear - 1999 }, (_, i) => currentYear - i).map((n) => (
                    <option key={n} value={n}>
                      {n} 年
                    </option>
                  ))}
                </select>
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
        {info && (
          <div className="text-muted-foreground leading-relaxed">
            {usage
              ? "综合模式每天只取一项，依次为官方统计、按下线日汇总的明细、套餐估算、网关估算。月累计每月 1 日重置，缺日后留空。"
              : snap
                ? "每月 1 日重新计量。不同来源、跨月或计数回退时不连线。"
                : money
                  ? "按校园自然月汇总，保留金额正负号。未覆盖的月份显示空位。"
                  : "每笔按结算日期展示，同月可有多笔。"}
            {official.length > 0 && (
              <div>
                官方统计 {official[0].date} 至 {official[official.length - 1].date} · {official.length} 天
              </div>
            )}
            {stats?.coverage && (
              <>
                {" "}
                {usage ? "明细同步" : "最近同步"} {campusTime(new Date(stats.coverage.updated * 1000))} ·{" "}
                {stats.coverage.complete ? "已到官网末页" : "部分记录"}
              </>
            )}
            {Boolean(stats?.skipped) && <> · {stats!.skipped} 笔未纳入</>}
          </div>
        )}
        {!collapsed &&
          (chartError ? (
            <p role="alert">
              {chartError} <button onClick={vault.reload}>重试</button>
            </p>
          ) : !stats ? (
            <p>读取中…</p>
          ) : usage ? (
            <TrafficHeatmap
              key={year}
              points={stats.points}
              alternatives={source === "combined" ? stats.sources : []}
              year={year}
              mode={mode}
              onChoose={choose}
            />
          ) : points.length ? (
            <SeriesChart points={points} money={money} line={line} snapshots={snap} onPick={pickPoint} />
          ) : (
            <p className="text-center text-muted-foreground py-6">暂无记录</p>
          ))}
      </div>
      <div className={header}>
        <strong className="mr-auto">
          {categories[kind]}{" "}
          <span className="font-normal text-muted-foreground">{details?.total ?? 0} 条</span>
        </strong>
        {!snap && (
          <input
            type="search"
            className="w-32"
            placeholder={usage ? "查找 IP" : "查找编号"}
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              update({ search: e.target.value.trim() });
            }}
          />
        )}
        <input
          type="date"
          aria-label="起始日期"
          value={filter.from ?? ""}
          onChange={(e) => update({ from: e.target.value })}
        />
        <input
          type="date"
          aria-label="结束日期"
          value={filter.to ?? ""}
          onChange={(e) => update({ to: e.target.value })}
        />
        {(filter.from || filter.to || search) && (
          <button
            className="v-btn"
            onClick={() => {
              setSearch("");
              update({ from: "", to: "", search: "" });
            }}
          >
            清除筛选
          </button>
        )}
        <button className="v-btn" onClick={() => setCSV(!csv)}>
          <Download size={14} />
          CSV
        </button>
      </div>
      {csv && (
        <div className={header}>
          导出所有符合筛选条件的行
          <button
            className="v-btn"
            onClick={() => void download(x, "redacted", filter).catch((e) => setError(errorText(e)))}
          >
            隐藏 IP 和编号
          </button>
          <button
            className="v-btn"
            onClick={() => void download(x, "csv", filter).catch((e) => setError(errorText(e)))}
          >
            含完整信息
          </button>
        </div>
      )}
      {snap && (
        <div className={header}>
          {compare.length === 0
            ? "勾选两条记录比较流量"
            : compare.map((r) => (
                <button
                  className="v-btn"
                  key={r.key}
                  onClick={() => setCompare(compare.filter((c) => c.key !== r.key))}
                >
                  {shortTime(r.at)} <X size={12} />
                </button>
              ))}
          <strong>{delta}</strong>
        </div>
      )}
      {error && (
        <p role="alert">
          {error} <button onClick={vault.reload}>重试</button>
        </p>
      )}
      <div className="sm:hidden space-y-2">
        <select
          aria-label="排序"
          value={(filter.sort ?? "stamp") + (filter.asc ? "+" : "-")}
          onChange={(e) => update({ sort: e.target.value.slice(0, -1), asc: e.target.value.endsWith("+") })}
        >
          <option value="stamp-">时间从新到旧</option>
          <option value="stamp+">时间从旧到新</option>
          <option value="value-">数值从高到低</option>
          <option value="value+">数值从低到高</option>
        </select>
        {details?.records.map((r) => (
          <article className="border-b border-border py-2 space-y-1 tabular-nums" key={r.key}>
            <div className={header + " justify-between"}>
              <span>{shortTime(r.at)}</span>
              <strong>{money ? amount(r.value) : formatBytes(r.value)}</strong>
            </div>
            <div className={header + " text-muted-foreground justify-between"}>
              {usage ? (
                <>
                  <span>{r.ip}</span>
                  <span>{formatDuration(r.seconds ?? 0)}</span>
                </>
              ) : snap ? (
                <label className={header}>
                  <input
                    type="checkbox"
                    checked={compare.some((c) => c.key === r.key)}
                    onChange={(e) =>
                      setCompare(
                        e.target.checked ? [...compare.slice(-1), r] : compare.filter((c) => c.key !== r.key),
                      )
                    }
                  />
                  {sourceNames[r.source!]} · 选择比较
                </label>
              ) : (
                <span className="break-all">{r.number}</span>
              )}
              {kind === "bills" && (
                <span>
                  {amount(r.cost)} · {formatDuration(r.seconds ?? 0)}
                </span>
              )}
              {snap && r.source === "package" && (
                <span>
                  {amount(r.balance)} · {r.devices ?? 0} 台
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
              {snap && <th>比较</th>}
              <th>{usage ? "上线时间" : snap ? "来源" : "编号"}</th>
              <th>
                <button
                  onClick={() =>
                    update({ sort: "stamp", asc: filter.sort === "value" ? false : !filter.asc })
                  }
                >
                  {usage ? "下线时间" : snap ? "采集时间" : money ? "缴费时间" : "结算日期"}{" "}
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
              {snap && (
                <>
                  <th>余额</th>
                  <th>设备</th>
                </>
              )}
            </tr>
          </thead>
          <tbody>
            {details?.records.map((r) => (
              <tr key={r.key}>
                {snap && (
                  <td>
                    <input
                      type="checkbox"
                      aria-label={"比较 " + shortTime(r.at)}
                      checked={compare.some((c) => c.key === r.key)}
                      onChange={(e) =>
                        setCompare(
                          e.target.checked
                            ? [...compare.slice(-1), r]
                            : compare.filter((c) => c.key !== r.key),
                        )
                      }
                    />
                  </td>
                )}
                <td>
                  {usage ? shortTime(r.start) : snap ? sourceNames[r.source!] : r.number}
                  {r.imported && " · 导入"}
                </td>
                <td>{shortTime(r.at)}</td>
                {usage && <td className="font-mono">{r.ip}</td>}
                <td>{money ? amount(r.value) : formatBytes(r.value)}</td>
                {!money && <td>{r.source === "gateway" ? "—" : formatDuration(r.seconds ?? 0)}</td>}
                {kind === "bills" && <td>{amount(r.cost)}</td>}
                {snap && (
                  <>
                    <td>{amount(r.balance)}</td>
                    <td>{r.source === "gateway" ? "—" : (r.devices ?? 0)}</td>
                  </>
                )}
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
        <select
          aria-label="每页显示"
          className="mr-auto"
          value={filter.size}
          onChange={(e) => update({ size: Number(e.target.value) })}
        >
          {[10, 20, 50, 100].map((n) => (
            <option key={n} value={n}>
              {n} 条 / 页
            </option>
          ))}
        </select>
        <button className="v-btn" disabled={page <= 1} onClick={() => update({ page: page - 1 })}>
          上一页
        </button>
        <span>
          {page} / {pages}
        </span>
        <button className="v-btn" disabled={page >= pages} onClick={() => update({ page: page + 1 })}>
          下一页
        </button>
      </div>
    </>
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
              {j.kind !== "daily" && " · 第 " + (j.page || 1) + " 页"}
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
