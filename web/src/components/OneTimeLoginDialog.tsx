import React, { useEffect, useState } from "react";
import { KeyRound, LogIn, Network, X } from "lucide-react";
import { Badge, Button, Card, Checkbox, Input } from "./ui";

export type OneTimeMode = "password" | "key" | "qr" | "sms";

export function OneTimeLoginDialog({
  open,
  mode,
  bindIP,
  allowModeSwitch = false,
  canSaveSecret,
  defaultUsername,
  onSubmit,
  onCancel,
}: {
  open: boolean;
  mode: OneTimeMode;
  bindIP?: string;
  allowModeSwitch?: boolean;
  canSaveSecret: boolean;
  defaultUsername?: string;
  onSubmit: (payload: {
    mode: OneTimeMode;
    username: string;
    secret?: string;
    bindIP?: string;
    rememberAsProfile?: boolean;
    profileName?: string;
  }) => void;
  onCancel: () => void;
}) {
  const [activeMode, setActiveMode] = useState<OneTimeMode>(mode);
  const [username, setUsername] = useState("");
  const [secret, setSecret] = useState("");
  const [remember, setRemember] = useState(false);
  const [profileName, setProfileName] = useState("");

  useEffect(() => {
    if (open) {
      setActiveMode(mode);
      setUsername(defaultUsername || localStorage.getItem("ipgw_last_username") || "");
      setSecret("");
      setRemember(false);
      setProfileName("");
    }
  }, [open, mode, defaultUsername]);

  if (!open) return null;

  const needsSecret = activeMode === "password" || activeMode === "key";
  const titles: Record<OneTimeMode, string> = {
    password: "一次性账密登录",
    key: "一次性 Gateway Key 登录",
    qr: "一次性扫码登录",
    sms: "一次性短信登录",
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const u = username.trim();
    if (!u) return;
    if (needsSecret && !secret) return;
    localStorage.setItem("ipgw_last_username", u);
    onSubmit({
      mode: activeMode,
      username: u,
      secret: needsSecret ? secret : undefined,
      bindIP,
      rememberAsProfile: needsSecret && canSaveSecret && remember,
      profileName: profileName.trim() || `account-${u}`,
    });
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 backdrop-blur-xs">
      <Card className="w-full max-w-sm p-5 space-y-4">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 font-semibold text-sm">
            {activeMode === "key" ? <KeyRound className="h-4 w-4" /> : <LogIn className="h-4 w-4" />}
            <span>{bindIP ? "指定网卡临时登录" : titles[activeMode]}</span>
          </div>
          <Button variant="ghost" size="icon" onClick={onCancel} title="关闭">
            <X className="h-4 w-4" />
          </Button>
        </div>

        {bindIP && (
          <div className="flex items-center gap-2">
            <Badge tone="neutral">
              <Network className="h-3 w-3" />
              绑定网卡：{bindIP}
            </Badge>
          </div>
        )}

        {allowModeSwitch && (
          <div className="grid grid-cols-4 gap-1 rounded-lg bg-muted p-1 text-xs">
            {(
              [
                ["password", "账密"],
                ["qr", "扫码"],
                ["sms", "短信"],
                ["key", "Key"],
              ] as [OneTimeMode, string][]
            ).map(([k, label]) => (
              <button
                key={k}
                type="button"
                onClick={() => setActiveMode(k)}
                className={`rounded-md py-1 font-medium transition-colors cursor-pointer ${
                  activeMode === k
                    ? "bg-card text-foreground shadow-2xs"
                    : "text-muted-foreground hover:text-foreground"
                }`}
              >
                {label}
              </button>
            ))}
          </div>
        )}

        <p className="text-xs text-muted-foreground leading-relaxed">
          无需提前创建 Profile。依据 PROTO-LOGIN-001，仍需填写目标学号以核验最终上线身份。
        </p>

        <form onSubmit={handleSubmit} className="space-y-3">
          <Input
            placeholder="目标学号 / 工号"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            autoFocus
            required
          />

          {needsSecret && (
            <Input
              type="password"
              placeholder={activeMode === "key" ? "官方 Gateway Key (ipgw-key)" : "校园网密码"}
              value={secret}
              onChange={(e) => setSecret(e.target.value)}
              required
            />
          )}

          {needsSecret && canSaveSecret && (
            <div className="space-y-2 pt-1">
              <Checkbox
                id="onetime-remember"
                checked={remember}
                onCheckedChange={setRemember}
                label="记住此账号并保存为 Profile（写入系统钥匙串）"
              />
              {remember && (
                <Input
                  placeholder={`配置名（默认 account-${username.trim() || "campus"}）`}
                  value={profileName}
                  onChange={(e) => setProfileName(e.target.value)}
                />
              )}
            </div>
          )}

          <div className="flex justify-end gap-2 pt-1">
            <Button type="button" variant="outline" size="sm" onClick={onCancel}>
              取消
            </Button>
            <Button
              type="submit"
              size="sm"
              disabled={!username.trim() || (needsSecret && !secret)}
            >
              继续登录
            </Button>
          </div>
        </form>
      </Card>
    </div>
  );
}
