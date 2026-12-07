import React, { useEffect, useState } from "react";
import { Pencil, Plus, X } from "lucide-react";
import type { KeepAliveRule, NetworkInterface } from "../lib/api";
import { Button, Card, Checkbox, Input, NumberStepper, Select, type SelectOption } from "./ui";

export function KeepAliveRuleDialog({
  open,
  editingRule,
  interfaces,
  profileOptions,
  defaultProfile,
  busy,
  onSave,
  onCancel,
}: {
  open: boolean;
  editingRule: KeepAliveRule | null;
  interfaces: NetworkInterface[];
  profileOptions: SelectOption[];
  defaultProfile: string;
  busy: boolean;
  onSave: (rule: KeepAliveRule) => Promise<void>;
  onCancel: () => void;
}) {
  const [name, setName] = useState("");
  const [bindIP, setBindIP] = useState("__default__");
  const [profile, setProfile] = useState("");
  const [intervalSeconds, setIntervalSeconds] = useState(60);
  const [autoSwitch, setAutoSwitch] = useState(false);

  useEffect(() => {
    if (!open) return;
    if (editingRule) {
      setName(editingRule.name || "");
      setBindIP(editingRule.bind_ip || "__default__");
      setProfile(editingRule.profile || defaultProfile);
      setIntervalSeconds(editingRule.interval_seconds || 60);
      setAutoSwitch(Boolean(editingRule.auto_switch));
    } else {
      setName("");
      setBindIP("__default__");
      setProfile(defaultProfile);
      setIntervalSeconds(60);
      setAutoSwitch(false);
    }
  }, [open, editingRule, defaultProfile]);

  if (!open) return null;

  const isEdit = editingRule !== null;

  const nicOptions: SelectOption[] = [
    { value: "__default__", label: "默认路由（不绑定特定网卡）" },
    ...interfaces.map((iface) => ({
      value: iface.ip,
      label: `${iface.name} (${iface.ip})`,
    })),
  ];
  if (bindIP && bindIP !== "__default__" && !interfaces.some((i) => i.ip === bindIP)) {
    nicOptions.push({ value: bindIP, label: `当前绑定 (${bindIP})` });
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const resolvedBindIP = bindIP === "__default__" ? "" : bindIP.trim();
    const rule: KeepAliveRule = {
      id: editingRule?.id || `rule-${Date.now()}`,
      name: name.trim() || (resolvedBindIP ? `网卡 ${resolvedBindIP}` : "默认网卡"),
      enabled: editingRule ? editingRule.enabled : false,
      profile: profile || defaultProfile,
      bind_ip: resolvedBindIP,
      interval_seconds: intervalSeconds,
      max_backoff_seconds: editingRule?.max_backoff_seconds || 300,
      auto_switch: autoSwitch,
    };
    await onSave(rule);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 p-0 sm:p-4 backdrop-blur-xs">
      <Card className="w-full sm:max-w-md rounded-t-2xl rounded-b-none sm:rounded-xl p-5 safe-bottom-sheet sm:pb-5 max-h-[88dvh] overflow-y-auto space-y-4">
        <div className="mx-auto -mt-1 mb-1 h-1 w-10 rounded-full bg-muted-foreground/30 sm:hidden" />
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 text-sm font-semibold">
            {isEdit ? <Pencil className="h-4 w-4" /> : <Plus className="h-4 w-4" />}
            <span>{isEdit ? "编辑自动重连规则" : "添加自动重连规则"}</span>
          </div>
          <Button variant="ghost" size="icon" onClick={onCancel} title="关闭">
            <X className="h-4 w-4" />
          </Button>
        </div>

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-3 text-xs">
          <div className="space-y-1">
            <label className="text-[11px] font-medium text-muted-foreground">规则备注</label>
            <Input
              placeholder="如 宿舍有线 / 实验室 Wi-Fi"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>

          <div className="space-y-1">
            <label className="text-[11px] font-medium text-muted-foreground">绑定网卡 / 路由</label>
            <Select
              value={bindIP}
              onValueChange={setBindIP}
              options={nicOptions}
              className="w-full"
            />
          </div>

          <div className="space-y-1">
            <label className="text-[11px] font-medium text-muted-foreground">目标账号配置（Profile）</label>
            <Select
              value={profile}
              onValueChange={setProfile}
              options={profileOptions}
              placeholder="选择目标 Profile"
              disabled={profileOptions.length === 0}
              className="w-full"
            />
          </div>

          <div className="space-y-1">
            <label className="text-[11px] font-medium text-muted-foreground">状态检测间隔</label>
            <NumberStepper
              value={intervalSeconds}
              min={15}
              max={3600}
              step={15}
              unit="秒"
              onChange={setIntervalSeconds}
            />
          </div>

          <div className="pt-1">
            <Checkbox
              id="keepalive-dialog-autoswitch"
              checked={autoSwitch}
              onCheckedChange={setAutoSwitch}
              label="检测到其他账号在线时自动注销并切换（默认关闭，防止误踢他人）"
            />
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="outline" size="sm" onClick={onCancel} disabled={busy}>
              取消
            </Button>
            <Button type="submit" size="sm" disabled={busy || profileOptions.length === 0}>
              {isEdit ? "保存修改" : "添加规则"}
            </Button>
          </div>
        </form>
      </Card>
    </div>
  );
}
