import { HistoryView, initialView } from "./HistoryCenter";
import { useState, useRef } from "react";
import { Database, ChevronDown, GitCompare } from "lucide-react";
import { type ProfileItem } from "../lib/api";
import {
  categories,
  kinds,
  postHistory,
  upload,
  download,
  type Vault,
  type Retention,
  type Account,
  type HistoryKind,
  historyKinds,
  historyLabels,
} from "../lib/vault";
import { campusTime } from "../lib/history";
import { formatFileSize } from "../lib/utils";
import { Switch, Select, NumberStepper } from "./ui";
import { Menu, Sheet, Help } from "./Overlays";
import { SnapshotTool } from "./SnapshotTool";

type Props = {
  vault: Vault;
  profiles: ProfileItem[];
  current: ProfileItem | null;
  secure: boolean;
  id: string;
  choose: (id: string) => void;
  addSource: (username: string) => void;
};
const row = "flex items-center gap-2 flex-wrap";
const defaultMonths = (k: HistoryKind) => (k === "daily" ? 12 : 24);
function allMonths(draft: Retention, saved: Retention): Retention {
  return Object.fromEntries(historyKinds.map((k) => [k, draft[k] ?? saved[k] ?? defaultMonths(k)]));
}
export function HistorySettings({ vault, profiles, current, secure, id, choose, addSource }: Props) {
  // Policy changes intentionally remount the editor, not its disclosure state.
  const [expandedByAccount, remember] = useState<Record<string, boolean>>({});
  const x = vault.accounts[id] ?? vault.list.find((a) => a.user === current?.username) ?? vault.list[0];
  const [notice, setNotice] = useState<{ id: string; text: string }>();
  const show = (text: string) => setNotice({ id: x?.id ?? "", text });
  return (
    <section
      id="history-settings"
      tabIndex={-1}
      className="vault space-y-4 rounded-xl border border-border bg-card p-5 scroll-mt-4"
      aria-label="账单与历史"
    >
      <div className={row}>
        <Database size={16} />
        <h2 className="font-semibold text-sm mr-auto">账单与历史</h2>
        <span className="text-muted-foreground">本机 {formatFileSize(vault.bytes)}</span>
        {x && (
          <Select
            ariaLabel="管理历史账号"
            value={x.id}
            onValueChange={(v) => {
              choose(v);
              show("");
            }}
            options={vault.list.map((a) => ({
              value: a.id,
              label: a.user + " · " + (a.policy.archived ? "已归档" : a.profiles?.join(" / ")),
            }))}
          />
        )}
      </div>
      {vault.warning && <p role="alert">{vault.warning}</p>}
      {x ? (
        <Editor
          key={x.id + x.policy.revision}
          expanded={!!expandedByAccount[x.id]}
          expand={(value) => remember((prev) => ({ ...prev, [x.id]: value }))}
          {...{ x, vault, profiles, show, secure, addSource }}
        />
      ) : (
        <p>暂无可管理的账号</p>
      )}
      {notice?.text && notice.id === x?.id && <p role="status">{notice.text}</p>}
    </section>
  );
}
const privacy =
  "同一账号的配置共享历史。数据保存在服务端配置目录的 history 下，实例管理员无需再次认证即可查看。";
function Editor({
  x,
  vault,
  profiles,
  show,
  secure,
  expanded,
  expand,
  addSource,
}: Omit<Props, "current" | "id" | "choose"> & {
  x: Account;
  show: (s: string) => void;
  expanded: boolean;
  expand: (b: boolean) => void;
}) {
  const p = x.policy;
  const [view, change] = useState(initialView);
  const sources = profiles.filter(
    (v) =>
      v.username === x.user &&
      x.profiles?.includes(v.name) &&
      ["env", "file"].includes(v.credential.provider),
  );
  const [months, set] = useState<Retention>({ ...p.months });
  const [hours, setHours] = useState(p.hours);
  const [chosen, select] = useState(p.profile);
  const source = sources.find((v) => v.name === chosen) ?? sources[0];
  const [setup, openSetup] = useState(false);
  const [busy, pending] = useState(false);
  const [confirm, ask] = useState<{
    text: string;
    run: () => Promise<void>;
    title?: string;
    initial?: Retention;
  }>();
  const [error, fail] = useState("");
  const [tool, openTool] = useState(false);
  const selected = Object.keys(months).length;
  const input = useRef<HTMLInputElement>(null);
  const saved = Object.keys(p.months).length;
  const locked = busy || !!vault.warning;
  const changed = historyKinds.some((k) => p.months[k] !== months[k]);
  const additions = historyKinds.filter((k) => p.months[k] == null && months[k] != null);
  const removed = historyKinds.filter(
    (k) =>
      p.months[k] != null &&
      (months[k] == null || (months[k] !== 0 && (p.months[k] === 0 || months[k]! < p.months[k]!))),
  );
  async function run(fn: () => Promise<void>) {
    pending(true);
    show("");
    fail("");
    try {
      await fn();
    } catch (e) {
      fail(e instanceof Error ? e.message : "操作失败，请重试");
    } finally {
      pending(false);
    }
  }
  function update(op: string, text: string, payload: object = {}, title?: string, initial?: Retention) {
    ask({
      title,
      initial,
      text,
      run: async () => {
        await postHistory(op, x, payload);
        await vault.reload();
        show("本机历史设置已更新");
      },
    });
  }
  function clear(k?: HistoryKind) {
    update(
      "clear",
      "清空 " + x.user + " 的" + (k ? historyLabels[k] : "全部历史") + "？将停止当前拉取，保留保存设置。",
      { filter: { kind: k ?? "" } },
    );
  }
  function relink() {
    update("link", "重新关联 " + x.user + " 的归档历史？将保留保存设置，自动同步保持关闭，需另行授权。");
  }
  function savedContent(items: Retention) {
    return (
      privacy +
      (items.daily != null ? "每日流量仅保存官方日期、用量和查询时间。" : "") +
      (items.usage != null ? "上网明细包含 IP 和上下线时间。" : "") +
      (items.bills != null || items.recharges != null ? "账单或缴费记录包含编号与金额。" : "") +
      (items.snapshots != null ? "快照可能包含套餐费用和余额。" : "")
    );
  }
  async function preview(items: Retention) {
    const counts = await postHistory<Record<string, number>>("preview", x, { months: items });
    return Object.values(counts).reduce((a, b) => a + b, 0);
  }
  function apply() {
    void run(async () => {
      const count = await preview(months);
      const last = Object.keys(months).length === 0;
      update(
        "settings",
        "确认更新 " +
          x.user +
          " 的持久保存设置？" +
          (last
            ? "将删除已保存的历史、关闭自动同步并取消该账号尚未完成的拉取。"
            : "将纳入本窗口 " +
              count +
              " 条记录。" +
              savedContent(months) +
              (removed.length
                ? "立即删除超出范围的历史（" + removed.map((k) => historyLabels[k]).join("、") + "）。"
                : "") +
              (p.auto && additions.length
                ? additions.map((k) => historyLabels[k]).join("、") + "将加入自动同步。"
                : "") +
              (p.pause ? "同步仍将暂停。" : "")),
        { action: "storage", months, consent: true },
      );
    });
  }
  function schedule(auto: boolean) {
    if (!auto) {
      void run(async () => {
        await postHistory("settings", x, { action: "schedule", auto: false, hours: p.hours });
        await vault.reload();
        show("已关闭自动同步，保留历史和手动拉取");
      });
      return;
    }
    if (!source) {
      openSetup(true);
      return;
    }
    if (saved && changed) {
      fail("请先应用或撤销持久保存更改，再授权同步。");
      expand(true);
      return;
    }
    const profile = source.name;
    const payload = { auto: true, profile, hours, consent: true };
    const access =
      "授权「" +
      profile +
      "」使用" +
      (source.credential.provider === "env" ? "环境变量" : "受限文件") +
      "中的 CAS 密码，每 " +
      hours +
      " 小时同步 " +
      x.user +
      " 的已保存类别。官方每日流量、账单和缴费每天最多自动更新一次。应用退出后停止。";
    if (saved) {
      update(
        "settings",
        access,
        { ...payload, action: "schedule" },
        p.pause ? "重新授权自动同步" : "确认自动同步",
      );
      return;
    }
    void run(async () => {
      const initial = selected ? months : allMonths(months, p.months);
      const count = await preview(initial);
      update(
        "settings",
        "将纳入本窗口 " + count + " 条记录。\n" + access + "\n\n" + savedContent(initial),
        { ...payload, months: initial },
        "开启自动同步",
        initial,
      );
    });
  }
  function importFile(file: File) {
    void run(async () => {
      if (file.size > 128 * 1024 * 1024) throw new Error("压缩包超过 128 MB");
      const r = await upload(x, file);
      ask({
        text:
          "预计新增 " +
          r.added +
          " 条，重复 " +
          r.duplicates +
          " 条，冲突 " +
          r.conflicts +
          " 条（保留本机），已过期 " +
          r.expired +
          " 条，未开启保存 " +
          r.disabled +
          " 条。",
        run: async () => {
          const result = await upload(x, file, r.digest);
          await vault.reload();
          show("已导入 " + result.added + " 条");
        },
      });
    });
  }
  return (
    <>
      {p.archived ? (
        <>
          <div className={"v-panel " + row}>
            <div className="mr-auto">
              <p className="font-medium">已归档 · 自动同步已关闭</p>
              <p className="text-muted-foreground mt-1">
                {x.profiles?.length
                  ? "重新关联历史后，可单独开启自动同步。"
                  : "先添加同账号配置，再重新关联历史并授权同步。"}
              </p>
            </div>
            <button
              className="v-btn"
              disabled={locked}
              onClick={() => (x.profiles?.length ? relink() : addSource(x.user))}
            >
              {x.profiles?.length ? "重新关联" : "添加同步配置"}
            </button>
          </div>
          <div className="v-switch">
            {kinds.map((k) => (
              <button key={k} aria-pressed={view.kind === k} onClick={() => change({ ...view, kind: k })}>
                {categories[k]}
              </button>
            ))}
          </div>
          <HistoryView key={view.kind} x={x} vault={vault} view={view} change={change} />
        </>
      ) : (
        <>
          <div className="v-panel space-y-3">
            <div className={row}>
              <span className="font-medium">自动同步</span>
              <Help label="自动同步说明" info>
                只用 env 或受限文件中的 CAS
                密码同步已保存类别。系统钥匙串可能弹窗等待解锁，后台无法确认或取消。本次手动查询仍可用钥匙串。
              </Help>
              <span className="ml-auto text-muted-foreground">
                {p.pause
                  ? "已暂停"
                  : p.auto && p.next
                    ? "下次 " + campusTime(new Date(p.next * 1000))
                    : p.auto
                      ? "已开启"
                      : "已关闭"}
              </span>
              <Switch ariaLabel="自动同步" checked={p.auto} disabled={locked} onCheckedChange={schedule} />
            </div>
            {p.pause && <p role="alert">{p.pause}</p>}
            {!source ? (
              <div className={row}>
                <p className="text-muted-foreground flex-1 min-w-44">
                  钥匙串解锁或手动输入需要交互。请为同一账号添加使用环境变量或受限文件的 CAS 密码配置。
                </p>
                <button className="v-btn" disabled={locked} onClick={() => openSetup(true)}>
                  {p.pause ? "重新授权" : "配置同步来源"}
                </button>
              </div>
            ) : (
              <div className={row}>
                <Select
                  ariaLabel="同步配置"
                  className="max-w-full [&>span:first-child]:truncate"
                  value={source.name}
                  onValueChange={select}
                  options={sources.map((v) => ({
                    value: v.name,
                    label: v.name === v.credential.provider ? v.name : v.name + " · " + v.credential.provider,
                  }))}
                />
                <div className="flex items-center gap-2 whitespace-nowrap">
                  每
                  <div className="flex w-40">
                    <NumberStepper value={hours} onChange={setHours} min={1} max={168} step={1} unit="小时" />
                  </div>
                </div>
                {p.auto && (
                  <button
                    className="v-btn ml-auto"
                    onClick={() => schedule(true)}
                    disabled={locked || (!p.pause && source.name === p.profile && hours === p.hours)}
                  >
                    {p.pause ? "重新授权" : "应用同步设置"}
                  </button>
                )}
              </div>
            )}
          </div>
          <div className="v-panel">
            <div className={row}>
              <button
                className={row + " flex-1 text-left font-medium"}
                aria-expanded={expanded}
                onClick={() => expand(!expanded)}
              >
                持久保存
                <span className="text-muted-foreground font-normal ml-auto">
                  {selected} / {historyKinds.length}
                </span>
                <ChevronDown size={16} className={expanded ? "rotate-180" : ""} />
              </button>
              <Help info label="保存与隐私">
                {privacy}
              </Help>
              <span className="text-muted-foreground">全部</span>
              <Switch
                ariaLabel="全部持久保存"
                checked={selected === historyKinds.length}
                disabled={locked}
                onCheckedChange={(on) => set(on ? allMonths(months, p.months) : {})}
              />
            </div>
            {expanded && (
              <div className="mt-3 divide-y divide-border">
                {historyKinds.map((k) => (
                  <div key={k} className={row + " min-h-12 py-1"}>
                    <span className="mr-auto">{historyLabels[k]}</span>
                    <Select
                      ariaLabel={historyLabels[k] + "保留期"}
                      value={String(months[k] ?? defaultMonths(k))}
                      disabled={locked || months[k] == null}
                      onValueChange={(v) => set({ ...months, [k]: Number(v) })}
                      options={[3, 6, 12, 24, 36, 48, 0].map((n) => ({
                        value: String(n),
                        label: n ? n + " 个月" : "永久",
                      }))}
                    />
                    <Switch
                      ariaLabel={"保存" + historyLabels[k]}
                      checked={months[k] != null}
                      disabled={locked}
                      onCheckedChange={(value) => {
                        const next = { ...months };
                        if (value) next[k] = p.months[k] ?? defaultMonths(k);
                        else delete next[k];
                        set(next);
                      }}
                    />
                  </div>
                ))}
              </div>
            )}
            {(expanded || changed) && (
              <div className={row + " justify-end border-t border-border mt-2 pt-3"}>
                <button className="v-btn" disabled={!changed || locked} onClick={() => set({ ...p.months })}>
                  撤销
                </button>
                <button className="v-btn primary" disabled={!changed || locked} onClick={apply}>
                  应用更改
                </button>
              </div>
            )}
          </div>
        </>
      )}
      <div className={row}>
        <span className="text-muted-foreground mr-auto">
          已保存 {x.count} 条{x.reduced > 0 ? " · 旧版趋势 " + x.reduced + " 笔" : ""}
        </span>
        <button className="v-btn" onClick={() => openTool(true)}>
          <GitCompare size={15} />
          流量对比
        </button>
        <Menu
          label="管理数据"
          button={
            <>
              管理数据 <ChevronDown size={14} />
            </>
          }
          disabled={locked}
        >
          {(close) => (
            <>
              <button
                onClick={() => {
                  close();
                  ask({
                    text: "导出本机和当前窗口的完整历史？ZIP 包包含私人信息，未加密，请妥善保管。",
                    run: () => download(x, "archive"),
                  });
                }}
              >
                导出 ZIP
              </button>
              {!p.archived && (
                <button
                  disabled={!saved}
                  onClick={() => {
                    close();
                    input.current?.click();
                  }}
                >
                  导入 ZIP
                </button>
              )}
              {!p.archived &&
                historyKinds
                  .filter((k) => p.months[k] != null || (k === "bills" && x.reduced))
                  .map((k) => (
                    <button
                      key={k}
                      onClick={() => {
                        close();
                        clear(k);
                      }}
                    >
                      清空{historyLabels[k]}
                    </button>
                  ))}
              <button
                className="text-destructive"
                onClick={() => {
                  close();
                  if (p.archived) update("delete", "永久删除 " + x.user + " 的归档历史？");
                  else clear();
                }}
              >
                {p.archived ? "删除归档" : "清空全部"}
              </button>
            </>
          )}
        </Menu>
        <input
          ref={input}
          type="file"
          accept=".zip"
          hidden
          onChange={(e) => {
            const f = e.target.files?.[0];
            e.target.value = "";
            if (f) importFile(f);
          }}
        />
      </div>
      {setup && (
        <Sheet title={p.pause ? "重新授权自动同步" : "配置自动同步"} close={() => openSetup(false)}>
          <p>
            账号 {x.user} 暂无可在后台使用的配置。请添加使用环境变量或受限文件的 CAS 密码配置，网关 Key
            无法用于自助服务。
          </p>
          <p className="text-muted-foreground">
            原配置保持不变。保存后，返回此处{p.pause ? "选择新配置并点击「重新授权」" : "开启自动同步"}。
            {!saved && "届时可一并开启推荐的全部持久保存项，也可自行选择。"}
          </p>
          <div className={row + " justify-end"}>
            <button className="v-btn" onClick={() => openSetup(false)}>
              取消
            </button>
            <button
              className="v-btn primary"
              onClick={() => {
                openSetup(false);
                addSource(x.user);
              }}
            >
              添加同步配置
            </button>
          </div>
        </Sheet>
      )}
      {confirm && (
        <Sheet title={confirm.title ?? "确认历史操作"} close={() => ask(undefined)}>
          {confirm.initial && (
            <>
              <p>
                自动同步需要至少一项持久保存。
                {!selected
                  ? "推荐开启全部 " + historyKinds.length + " 项，也可自选类别和期限。"
                  : "将开启以下保存项。"}
              </p>
              <ul className="divide-y divide-border rounded-lg border border-border px-3">
                {historyKinds.map((k) => {
                  const n = confirm.initial?.[k];
                  return n == null ? null : (
                    <li key={k} className="flex justify-between py-1.5">
                      <span>{historyLabels[k]}</span>
                      <span className="text-muted-foreground">{n ? n + " 个月" : "永久"}</span>
                    </li>
                  );
                })}
              </ul>
            </>
          )}
          <p className="whitespace-pre-line leading-relaxed">{confirm.text}</p>
          <div className={row + " justify-end"}>
            {confirm.initial && (
              <button
                className="v-btn mr-auto"
                onClick={() => {
                  ask(undefined);
                  expand(true);
                }}
              >
                自定义保存项
              </button>
            )}
            <button className="v-btn" onClick={() => ask(undefined)}>
              取消
            </button>
            <button
              className="v-btn primary"
              disabled={busy}
              onClick={() => {
                ask(undefined);
                void run(confirm.run);
              }}
            >
              {confirm.initial ? "确认保存并开启" : "确认"}
            </button>
          </div>
        </Sheet>
      )}
      {tool && <SnapshotTool {...{ x, vault, profiles, secure }} close={() => openTool(false)} />}
      {error && <p role="alert">{error}</p>}
    </>
  );
}
