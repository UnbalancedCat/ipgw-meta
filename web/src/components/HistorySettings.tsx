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

type Props = { vault: Vault; profiles: ProfileItem[]; current: ProfileItem | null; secure: boolean };
const row = "flex items-center gap-2 flex-wrap";
export function HistorySettings({ vault, profiles, current, secure }: Props) {
  const [id, choose] = useState("");
  const x = vault.accounts[id] ?? vault.list.find((a) => a.user === current?.username) ?? vault.list[0];
  const [notice, show] = useState("");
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
        <Editor key={x.id + x.policy.revision} {...{ x, vault, profiles, show, secure }} />
      ) : (
        <p>暂无可管理的账号</p>
      )}
      {notice && <p role="status">{notice}</p>}
    </section>
  );
}
const privacy =
  "同一账号的配置共享历史。数据保存在 GUI 或 WebUI 服务所在设备的配置目录 history 下，实例管理员无需再次认证即可查看。";
function Editor({
  x,
  vault,
  profiles,
  show,
  secure,
}: Omit<Props, "current"> & { x: Account; show: (s: string) => void }) {
  const p = x.policy;
  const [view, change] = useState(initialView);
  const sources = profiles.filter(
    (v) => v.username === x.user && ["env", "file"].includes(v.credential.provider),
  );
  const [months, set] = useState<Retention>({ ...p.months });
  const [hours, setHours] = useState(p.hours);
  const [profile, select] = useState(
    sources.find((v) => v.name === p.profile)?.name ?? sources[0]?.name ?? "",
  );
  const [busy, pending] = useState(false);
  const [confirm, ask] = useState<{ text: string; run: () => Promise<void> }>();
  const [error, fail] = useState("");
  const [tool, openTool] = useState(false);
  const [expanded, expand] = useState(false);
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
  function update(op: string, text: string, payload: object = {}) {
    ask({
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
  function apply() {
    void run(async () => {
      const preview = await postHistory<Record<string, number>>("preview", x, { months });
      const count = Object.values(preview).reduce((a, b) => a + b, 0);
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
              privacy +
              (months.daily != null ? "每日流量仅保存官方日期、用量和查询时间。" : "") +
              (months.usage != null ? "上网明细包含 IP 和上下线时间。" : "") +
              (months.bills != null || months.recharges != null ? "账单或缴费记录包含编号与金额。" : "") +
              (months.snapshots != null ? "快照可能包含套餐费用和余额。" : "") +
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
    update(
      "settings",
      "确认授权「" +
        profile +
        "」使用配置中的 CAS 密码，每 " +
        hours +
        " 小时同步 " +
        x.user +
        " 已开启保存的类别？官方每日流量、账单和缴费每天最多自动更新一次。应用退出后停止。",
      { action: "schedule", auto: true, profile, hours, consent: true },
    );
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
  const eligible = !!saved && !!profile;
  return (
    <>
      {p.archived ? (
        <>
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
              <Switch
                ariaLabel="自动同步"
                checked={p.auto}
                disabled={locked || (!p.auto && !eligible)}
                onCheckedChange={schedule}
              />
            </div>
            {!saved && <p className="text-muted-foreground">先开启至少一项持久保存。</p>}
            {!sources.length && (
              <p className="text-muted-foreground">
                后台无法处理钥匙串解锁或手动输入。请为此账号配置环境变量或受限文件中的 CAS 密码。
              </p>
            )}
            {p.pause && <p role="alert">{p.pause}</p>}
            {eligible && (
              <div className={row}>
                <Select
                  ariaLabel="同步配置"
                  className="max-w-full [&>span:first-child]:truncate"
                  value={profile}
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
                    disabled={locked || (!p.pause && profile === p.profile && hours === p.hours)}
                  >
                    {p.pause ? "恢复同步" : "应用同步设置"}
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
                  {saved} / {historyKinds.length}
                </span>
                <ChevronDown size={16} className={expanded ? "rotate-180" : ""} />
              </button>
              <Help info label="保存与隐私">
                {privacy}
              </Help>
            </div>
            {expanded && (
              <div className="mt-3 divide-y divide-border">
                {historyKinds.map((k) => (
                  <div key={k} className={row + " min-h-12 py-1"}>
                    <span className="mr-auto">{historyLabels[k]}</span>
                    <Select
                      ariaLabel={historyLabels[k] + "保留期"}
                      value={String(months[k] ?? (k === "daily" ? 12 : 24))}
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
                        if (value) next[k] = p.months[k] ?? (k === "daily" ? 12 : 24);
                        else delete next[k];
                        set(next);
                      }}
                    />
                  </div>
                ))}
                <div className={row + " justify-end pt-3"}>
                  <button
                    className="v-btn"
                    disabled={!changed || locked}
                    onClick={() => set({ ...p.months })}
                  >
                    撤销
                  </button>
                  <button className="v-btn primary" disabled={!changed || locked} onClick={apply}>
                    应用更改
                  </button>
                </div>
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
              {p.archived && !!x.profiles?.length && (
                <button
                  onClick={() => {
                    close();
                    update("link", "关联到同名账号？自动同步仍将关闭。");
                  }}
                >
                  重新关联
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
      {confirm && (
        <Sheet title="确认历史操作" close={() => ask(undefined)}>
          <p className="leading-relaxed">{confirm.text}</p>
          <div className={row + " justify-end"}>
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
              确认
            </button>
          </div>
        </Sheet>
      )}
      {tool && <SnapshotTool {...{ x, vault, profiles, secure }} close={() => openTool(false)} />}
      {error && <p role="alert">{error}</p>}
    </>
  );
}
