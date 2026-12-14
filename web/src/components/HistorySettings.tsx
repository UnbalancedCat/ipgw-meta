import { HistoryView, initialView } from "./HistoryCenter";
import { useState } from "react";
import { Database, Download, Upload } from "lucide-react";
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

type Props = { vault: Vault; profiles: ProfileItem[]; current: ProfileItem | null };
const row = "flex items-center gap-2 flex-wrap";
export function HistorySettings({ vault, profiles, current }: Props) {
  const [id, choose] = useState("");
  const x = vault.accounts[id] ?? vault.list.find((a) => a.user === current?.username) ?? vault.list[0];
  const [notice, show] = useState("");
  return (
    <section className="vault space-y-4 rounded-xl border border-border bg-card p-5" aria-label="账单与历史">
      <div className={row}>
        <Database size={16} />
        <h2 className="font-semibold text-sm mr-auto">账单与历史</h2>
        <span className="text-muted-foreground">本机 {formatFileSize(vault.bytes)}</span>
        {x && (
          <select
            aria-label="管理历史账号"
            value={x.id}
            onChange={(e) => {
              choose(e.target.value);
              show("");
            }}
          >
            {vault.list.map((a) => (
              <option key={a.id} value={a.id}>
                {a.user} · {a.policy.archived ? "已归档" : a.profiles?.join(" / ")}
              </option>
            ))}
          </select>
        )}
      </div>
      {vault.warning ? (
        <p role="alert">{vault.warning}</p>
      ) : x ? (
        <Editor key={x.id + x.policy.revision} {...{ x, vault, profiles, show }} />
      ) : (
        <p>暂无可管理的账号</p>
      )}
      {notice && <p role="status">{notice}</p>}
    </section>
  );
}
function Editor({
  x,
  vault,
  profiles,
  show,
}: {
  x: Account;
  vault: Vault;
  profiles: ProfileItem[];
  show: (s: string) => void;
}) {
  const p = x.policy;
  const [view, change] = useState(initialView);
  const sources = profiles.filter(
    (v) => v.username === x.user && ["env", "file"].includes(v.credential.provider),
  );
  const [months, set] = useState<Retention>({ ...p.months });
  const [auto, setAuto] = useState(p.auto);
  const [hours, setHours] = useState(p.hours);
  const [profile, select] = useState(p.profile ?? sources[0]?.name ?? "");
  const [busy, pending] = useState(false);
  const [confirm, ask] = useState<{ text: string; run: () => Promise<void> }>();
  const [error, fail] = useState("");
  const authorized = sources.some((v) => v.name === profile);
  const enabled = Object.keys(months).length > 0;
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
      "清空 " +
        x.user +
        " 的" +
        (k ? historyLabels[k] : "全部历史") +
        "？将停止当前同步，保留保存设置。手动拉取全部可重新获取官网仍有的记录。",
      { filter: { kind: k ?? "" } },
    );
  }
  const removed = historyKinds.filter(
    (k) =>
      p.months[k] != null &&
      (months[k] == null || (months[k] !== 0 && (p.months[k] === 0 || months[k]! < p.months[k]!))),
  );
  return (
    <>
      <p className="text-muted-foreground leading-relaxed">
        已保存 {x.count} 条{x.reduced > 0 ? " · 旧版趋势 " + x.reduced + " 笔" : ""}
        。同一账号的配置共享历史。数据保存在 GUI 或 WebUI 服务所在设备的配置目录 history
        下，实例管理员可直接查看。
      </p>
      {p.archived && (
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
      )}
      {!p.archived && (
        <>
          <div className="divide-y divide-border">
            {historyKinds.map((k) => (
              <div key={k} className={row + " py-2.5"}>
                <label className={row + " mr-auto"}>
                  <input
                    type="checkbox"
                    checked={months[k] != null}
                    onChange={(e) => {
                      const next = { ...months };
                      if (e.target.checked) next[k] = k === "daily" ? 12 : 24;
                      else delete next[k];
                      set(next);
                      if (!Object.keys(next).length) setAuto(false);
                    }}
                  />
                  保存{historyLabels[k]}
                </label>
                {months[k] != null && (
                  <select
                    aria-label={historyLabels[k] + "保留期"}
                    value={months[k]}
                    onChange={(e) => set({ ...months, [k]: Number(e.target.value) })}
                  >
                    {[3, 6, 12, 24, 36, 48, 0].map((n) => (
                      <option key={n} value={n}>
                        {n ? n + " 个月" : "永久"}
                      </option>
                    ))}
                  </select>
                )}
                <button
                  className="v-btn"
                  disabled={busy || (p.months[k] == null && !(k === "bills" && x.reduced))}
                  onClick={() => clear(k)}
                >
                  清空
                </button>
              </div>
            ))}
          </div>
          <div className="v-panel space-y-3">
            <div className={row}>
              <label className={row + " mr-auto"}>
                <input
                  type="checkbox"
                  checked={auto}
                  disabled={!enabled && !auto}
                  onChange={(e) => setAuto(e.target.checked)}
                />
                自动同步
              </label>
              {auto && (
                <>
                  <select aria-label="同步配置" value={profile} onChange={(e) => select(e.target.value)}>
                    {!authorized && <option value={profile}>选择配置</option>}
                    {sources.map((v) => (
                      <option key={v.name} value={v.name}>
                        {v.name} · {v.credential.provider}
                      </option>
                    ))}
                  </select>
                  <label>
                    每{" "}
                    <input
                      aria-label="同步间隔"
                      type="number"
                      className="w-16"
                      value={hours}
                      min="1"
                      max="168"
                      onChange={(e) => setHours(Number(e.target.value))}
                    />{" "}
                    小时
                  </label>
                </>
              )}
            </div>
            {auto && (
              <p className="text-muted-foreground">
                仅使用 env 或受限文件中的 CAS
                密码。仅同步已开启保存的类别。上网明细与套餐快照按间隔更新，官方每日流量、账单和缴费每天最多自动更新一次。应用退出后暂停。
              </p>
            )}
            {p.pause ? (
              <p role="alert">{p.pause}</p>
            ) : p.auto && p.next ? (
              <p>下次同步 {campusTime(new Date(p.next * 1000))}</p>
            ) : null}
          </div>
          <button
            className="v-btn primary"
            disabled={busy || (auto && (!authorized || hours < 1 || hours > 168 || !Number.isInteger(hours)))}
            onClick={() =>
              void run(async () => {
                const preview = await postHistory<Record<string, number>>("preview", x, { months });
                const count = Object.values(preview).reduce((a, b) => a + b, 0);
                update(
                  "settings",
                  "确认更新 " +
                    x.user +
                    " 的历史设置？" +
                    (count > 0 ? "将纳入本窗口 " + count + " 条记录。" : "") +
                    (months.daily != null ? "每日流量仅保存官方日期、用量和查询时间。" : "") +
                    (months.usage != null ? "上网明细包含 IP 和上下线时间。" : "") +
                    (months.bills != null || months.recharges != null
                      ? "账单或缴费记录包含编号与金额。"
                      : "") +
                    (months.snapshots != null ? "快照可能包含套餐费用和余额。" : "") +
                    (removed.length
                      ? "立即删除超出范围的数据（" + removed.map((k) => historyLabels[k]).join("、") + "）。"
                      : "") +
                    (auto ? "授权 " + profile + " 按上述间隔使用配置的 CAS 密码查询自助服务。" : ""),
                  { months, auto, profile, hours: auto ? hours : p.hours, consent: auto },
                );
              })
            }
          >
            {p.pause ? "保存并恢复同步" : "保存设置"}
          </button>
        </>
      )}
      <div className={row}>
        <button
          className="v-btn"
          disabled={busy}
          onClick={() =>
            ask({
              text: "导出本机和当前窗口的完整历史？ZIP 包包含私人信息，未加密，请妥善保管。",
              run: () => download(x, "archive"),
            })
          }
        >
          <Download size={14} />
          导出 ZIP
        </button>
        {!p.archived && (
          <label className="v-btn">
            <Upload size={14} />
            导入 ZIP
            <input
              type="file"
              accept=".zip"
              className="sr-only"
              disabled={busy}
              onChange={(e) => {
                const file = e.target.files?.[0];
                e.target.value = "";
                if (!file) return;
                void run(async () => {
                  if (!Object.keys(p.months).length) throw new Error("请先开启并保存需要导入的类别");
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
              }}
            />
          </label>
        )}
        {p.archived && !!x.profiles?.length && (
          <button className="v-btn" onClick={() => update("link", "关联到同名账号？自动同步仍将关闭。")}>
            重新关联
          </button>
        )}
        <button
          className="v-btn text-destructive ml-auto"
          disabled={busy}
          onClick={() => (p.archived ? update("delete", "永久删除 " + x.user + " 的归档历史？") : clear())}
        >
          {p.archived ? "删除归档" : "清空全部"}
        </button>
      </div>
      {confirm && (
        <div role="alertdialog" aria-label="确认历史操作" className="v-panel space-y-3">
          <p>{confirm.text}</p>
          <div className={row}>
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
            <button className="v-btn" onClick={() => ask(undefined)}>
              取消
            </button>
          </div>
        </div>
      )}
      {error && <p role="alert">{error}</p>}
    </>
  );
}
