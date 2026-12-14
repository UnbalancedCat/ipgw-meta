import { useEffect, useState } from "react";
import { Trash2 } from "lucide-react";
import { Button, Card, Select, Switch } from "./ui";
import { api, ApiError, type BillHistory, type ProfileItem } from "../lib/api";
import { profileKey, recentPoints } from "../lib/history";
import type { useAccountHistory } from "../lib/useAccountHistory";

type History = ReturnType<typeof useAccountHistory>;

export function HistorySettings({ profiles, current, model }: {
  profiles: ProfileItem[]; current: ProfileItem | null; model: History;
}) {
  const [choice, setChoice] = useState("");
  const [saving, setSaving] = useState(false);
  const profile = profiles.find((p) => p.name === choice) ?? current ?? profiles[0];
  return (
    <Card className="overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-5 py-3.5">
        <h2 className="text-sm font-semibold">账单与历史</h2>
        {profile && <Select value={profile.name} onValueChange={setChoice} disabled={saving}
          className="h-8 min-w-40 max-w-full"
          options={profiles.map((p) => ({ value: p.name, label: p.name + " (" + p.username + ")" }))} />}
      </div>
      <div className="px-5 py-4 text-xs">
        {profile ? <Policy key={profileKey(profile.name, profile.username)}
          profile={profile} model={model} saving={saving} setSaving={setSaving} />
          : <p className="text-muted-foreground">添加账号后可管理结算趋势。</p>}
      </div>
    </Card>
  );
}

function Policy({ profile, model, saving, setSaving }: {
  profile: ProfileItem; model: History; saving: boolean; setSaving: (v: boolean) => void;
}) {
  const { name, username } = profile;
  const key = profileKey(name, username);
  const [policy, setPolicy] = useState<BillHistory>();
  const [reload, setReload] = useState(0);
  const [enabled, setEnabled] = useState(false);
  const [months, setMonths] = useState(12);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    let active = true;
    setError("");
    setPolicy(undefined);
    setDeleting(false);
    api.billHistory(name).then((data) => {
      if (!active) return;
      setPolicy(data);
      setEnabled(data.enabled);
      setMonths(data.months);
    }).catch(() => { if (active) setError("无法读取本地趋势，请检查存储权限。"); });
    return () => { active = false; };
  }, [name, reload]);

  const busy = (model.busy && key === model.scope) || saving;
  const dirty = policy && (policy.enabled !== enabled || (enabled && policy.months !== months));
  const include = policy && enabled && !policy.enabled
    ? recentPoints(model.candidates(key, policy.revision), months) : [];
  const retained = policy?.enabled ? recentPoints(policy.points, months).length : include.length;
  const shortening = policy?.enabled && enabled && months < policy.months;

  async function apply(clear: boolean) {
    if (busy || !policy) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      const data = clear ? await api.clearBillHistory(name, policy.revision)
        : await api.saveBillHistory(name, { enabled, months, revision: policy.revision }, include);
      model.settingsChanged(key, policy.revision, data, clear || !data.enabled);
      setPolicy(data);
      setMonths(data.months);
      setEnabled(data.enabled);
      setDeleting(false);
      setMessage(clear ? "已清空，后续查询仍会保存。" : data.enabled ? "已保存设置。" : "已关闭并删除本地趋势。");
    } catch (e) {
      setError(e instanceof ApiError && e.status === 409 ? "账号或保存设置已变化，请重新读取。"
        : "无法保存更改，请检查存储权限并重试。");
    } finally {
      setSaving(false);
    }
  }

  return <div className="space-y-3">
    {policy && <>
      <div className="flex flex-wrap items-center gap-3">
        <Switch checked={enabled} disabled={busy || deleting} ariaLabel="保存本账号结算趋势"
          onCheckedChange={(v) => { setEnabled(v); setMessage(""); }} />
        <span className="font-medium">保存结算趋势</span>
        {enabled && <select className="rounded-md border border-border bg-card p-1.5" aria-label="保留期限"
          disabled={busy || deleting} value={months}
          onChange={(e) => { setMonths(Number(e.target.value)); setMessage(""); }}>
          {[3, 6, 12, 24].map((n) => <option key={n} value={n}>最近 {n} 个月</option>)}
        </select>}
        {policy.enabled && !dirty && !deleting && <Button variant="outline" size="sm" className="ml-auto"
          disabled={busy || !policy.points.length} onClick={() => { setDeleting(true); setMessage(""); }}>
          <Trash2 size={13} />清空历史
        </Button>}
      </div>
      <p className="text-muted-foreground leading-relaxed">
        仅保存结算日期、流量、查询时间和去重标识。文件位于运行 GUI 或 WebUI 的设备配置目录下的 bill-history 子目录，Docker 中位于数据卷。
        同一实例的管理员无需校园网密码即可查看。上网明细和缴费记录只在本窗口使用。
      </p>
      {(dirty || deleting) && <div className="space-y-2">
        <p role="status">{deleting ? "将删除本账号的全部本地趋势，保留保存开关。" :
          !enabled ? "关闭后将删除本账号的全部本地趋势。" :
          "将保留 " + retained + " 笔结算趋势。" + (shortening ? "超期数据会立即删除。" : "")}</p>
        <div className="flex flex-wrap gap-2">
          <Button size="sm" disabled={busy} onClick={() => void apply(deleting)}>
            {deleting ? "确认清空" : !enabled ? "确认关闭并删除" : shortening ? "确认缩短期限" : "确认保存"}
          </Button>
          <Button size="sm" variant="ghost" disabled={busy}
            onClick={() => { setDeleting(false); setMonths(policy.months); setEnabled(policy.enabled); }}>取消</Button>
        </div>
      </div>}
    </>}
    {error ? <div role="alert" className="flex flex-wrap items-center gap-2 text-amber-700 dark:text-amber-300">
      {error}<Button size="sm" variant="outline" disabled={busy} onClick={() => setReload(reload + 1)}>重新读取</Button>
    </div> : !policy ? <p>读取中…</p> : message && <p role="status">{message}</p>}
  </div>;
}
