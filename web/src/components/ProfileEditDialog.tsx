import React, { useEffect, useState } from "react";
import { Pencil, Plus, X } from "lucide-react";
import { purposeLabels, purposeOf } from "../lib/credentials";
import type { CredentialPurpose, NetworkInterface, ProfileItem } from "../lib/api";
import { BindIPField } from "./BindIPField";
import { Button, Card, Switch, Input, Select } from "./ui";

export type EditableProvider = "env" | "file" | "keyring" | "prompt";

export function providerHelpText(
  provider: EditableProvider,
  runtimeMode?: "desktop" | "docker" | "local_web",
  secureTransport = true
): string {
  switch (provider) {
    case "keyring":
      if (runtimeMode === "docker") {
        return "当前处于 Docker 容器环境，无系统钥匙串服务，建议改用 file（0600 受限文件）或 env（环境变量）。";
      }
      return secureTransport
        ? "keyring 模式：密码加密保存在操作系统钥匙串中，config.yaml 仅保存引用名（零明文）。填密码时引用名可留空自动生成。"
        : "keyring 模式：当前为非回环明文 HTTP，禁止网页录入密码；请通过本机回环、HTTPS 或 CLI 写入钥匙串。";
    case "file":
      return secureTransport
        ? "file 模式：密码写入 config.yaml 同目录下的 0600 权限受限文件（默认 secrets/<配置名>.secret），config.yaml 仅保存相对路径，适合 Docker / NAS。"
        : "file 模式：当前为非回环明文 HTTP，禁止网页录入密码；请通过 HTTPS 或在宿主机直接创建 0600 密钥文件。";
    case "env":
      return "env 模式：不写入任何本地密钥文件，运行时从指定环境变量（如 IPGW_PASSWORD）读取密码，适合容器编排与 CI 环境。";
    case "prompt":
      return "prompt 模式：不托管密码，每次登录或查询自助服务时临时弹窗输入密码（仅在内存中传递，绝不落盘）。";
  }
}

export function ProfileEditDialog({
  open,
  profile,
  syncUser,
  suggestedName,
  interfaces,
  runtimeMode,
  secureTransport,
  keyringSync,
  busy,
  onSave,
  onCancel,
}: {
  open: boolean;
  profile: ProfileItem | null;
  syncUser?: string;
  suggestedName?: string;
  interfaces: NetworkInterface[];
  runtimeMode?: "desktop" | "docker" | "local_web";
  secureTransport: boolean;
  keyringSync: boolean;
  busy: boolean;
  onSave: (payload: {
    name: string;
    username: string;
    provider: EditableProvider;
    purpose: CredentialPurpose;
    reference: string;
    secret?: string;
    bind_ip: string;
    set_default: boolean;
  }) => Promise<void>;
  onCancel: () => void;
}) {
  const isEdit = profile !== null;
  const [name, setName] = useState("");
  const [username, setUsername] = useState("");
  const [provider, setProvider] = useState<EditableProvider>("keyring");
  const [purpose, setPurpose] = useState<CredentialPurpose>("unknown");
  const [reference, setReference] = useState("");
  const [newSecret, setNewSecret] = useState("");
  const [bindIP, setBindIP] = useState("");
  const [isDefault, setIsDefault] = useState(true);

  useEffect(() => {
    if (!open) { setNewSecret(""); return; }
    if (profile) {
      setPurpose(purposeOf(profile));
      setName(profile.name);
      setUsername(profile.username);
      setProvider(profile.credential.provider);
      setReference(profile.credential.reference || "");
      setNewSecret("");
      setBindIP(profile.bind_ip || "");
      setIsDefault(profile.is_default);
    } else {
      setName(suggestedName ?? "");
      setUsername(syncUser ?? "");
      setPurpose(syncUser ? "password" : "unknown");
      setProvider(syncUser ? (keyringSync ? "keyring" : "file") : runtimeMode === "docker" ? "file" : "keyring");
      setReference("");
      setNewSecret("");
      setBindIP("");
      setIsDefault(!syncUser);
    }
  }, [open, profile, runtimeMode, syncUser, suggestedName, keyringSync]);

  if (!open) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const resolvedName = (profile ? profile.name : name).trim();
    if (!resolvedName) return;
    await onSave({
      name: resolvedName,
      username: username.trim(),
      purpose: provider === "prompt" ? "unknown" : purpose,
      provider,
      reference: reference.trim(),
      secret: provider === "env" || provider === "prompt" ? undefined : newSecret || undefined,
      bind_ip: bindIP.trim(),
      set_default: isDefault,
    });
  };

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 p-0 sm:p-4 backdrop-blur-xs">
      <Card className="w-full sm:max-w-lg rounded-t-2xl rounded-b-none sm:rounded-xl p-5 safe-bottom-sheet sm:pb-5 max-h-[88dvh] overflow-y-auto space-y-4">
        <div className="mx-auto -mt-1 mb-1 h-1 w-10 rounded-full bg-muted-foreground/30 sm:hidden" />
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 text-sm font-semibold">
            {isEdit ? <Pencil className="h-4 w-4" /> : <Plus className="h-4 w-4" />}
            <span>{isEdit ? `编辑账号配置 · ${profile.name}` : syncUser ? "添加同步配置" : "新增账号配置"}</span>
          </div>
          <Button variant="ghost" size="icon" onClick={onCancel} title="关闭">
            <X className="h-4 w-4" />
          </Button>
        </div>

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-3 text-xs">
          {syncUser && (
            <p className="text-muted-foreground leading-relaxed">
              新增同账号配置，原配置保持不变。请使用 CAS 密码，网关 Key 不适用。保存后仍需单独授权自动同步。
            </p>
          )}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div className="space-y-1">
              <label className="text-[11px] font-medium text-muted-foreground">
                {isEdit ? "配置名（不可更改）" : "配置名"}
              </label>
              <Input
                placeholder="如 campus"
                value={name}
                onChange={(e) => setName(e.target.value)}
                disabled={isEdit}
                className={isEdit ? "opacity-70" : undefined}
                required
              />
            </div>
            <div className="space-y-1">
              <label className="text-[11px] font-medium text-muted-foreground">学号 / 工号</label>
              <Input
                placeholder="如 20260001"
                value={username}
                readOnly={!!syncUser}
                onChange={(e) => setUsername(e.target.value)}
                required
              />
            </div>

            <div className="space-y-1">
              <label className="text-[11px] font-medium text-muted-foreground">凭据托管方式</label>
              <Select
                ariaLabel="凭据托管方式"
                value={provider}
                onValueChange={(v) => {
                  setProvider(v as EditableProvider);
                  setReference("");
                  setNewSecret("");
                  if (!syncUser) setPurpose("unknown");
                }}
                options={[
                  {
                    value: "keyring",
                    label: "keyring（系统钥匙串）",
                    description: runtimeMode === "docker" ? "Docker 不可用" : "推荐桌面端",
                  },
                  {
                    value: "file",
                    label: "file（0600 密钥文件）",
                    description: "推荐 Docker / NAS",
                  },
                  {
                    value: "env",
                    label: "env（环境变量）",
                    description: "运行时读取环境变量",
                  },
                  {
                    value: "prompt",
                    label: "prompt（每次临时输入）",
                    description: "不保存密码",
                  },
                ].filter((opt) => !syncUser || opt.value === "file" || opt.value === "env" || (keyringSync && opt.value === "keyring"))}
                className="w-full"
              />
            </div>

            {provider !== "prompt" && (
              <div className="space-y-1">
                <label className="text-[11px] font-medium text-muted-foreground">凭据用途（仅本机 UI）</label>
                <Select
                  ariaLabel="凭据用途"
                  value={purpose}
                  onValueChange={(v) => setPurpose(v as CredentialPurpose)}
                  options={Object.entries(purposeLabels).map(([value,label]) => ({value,label}))}
                  disabled={!!syncUser || !!profile?.purpose_unavailable}
                  className="w-full"
                />
              </div>
            )}

            {provider !== "prompt" && (
              <div className="space-y-1">
                <label className="text-[11px] font-medium text-muted-foreground">
                  {provider === "env"
                    ? "环境变量名"
                    : provider === "keyring"
                    ? "钥匙串引用名"
                    : "密钥文件相对路径"}
                </label>
                <Input
                  placeholder={
                    provider === "env"
                      ? "如 IPGW_PASSWORD"
                      : provider === "keyring"
                      ? "留空则在填新密码时自动生成"
                      : "如 secrets/campus.secret"
                  }
                  value={reference}
                  disabled={!!syncUser && !!newSecret}
                  onChange={(e) => setReference(e.target.value)}
                  required={provider === "env" || !newSecret}
                />
              </div>
            )}

            {provider !== "env" && provider !== "prompt" && (
              <div className="space-y-1">
                <label className="text-[11px] font-medium text-muted-foreground">
                  {purpose === "key" ? "Gateway Key" : purpose === "password" ? "CAS 密码" : "凭据"}（可选）
                </label>
                <Input
                  type="password"
                  autoComplete="new-password"
                  placeholder={
                    secureTransport
                      ? isEdit
                        ? "留空使用所选引用"
                        : "可留空并使用现有引用"
                      : "非安全 HTTP 下禁止录入"
                  }
                  value={newSecret}
                  onChange={(e) => setNewSecret(e.target.value)}
                  disabled={!secureTransport || (!!syncUser && !!reference)}
                />
              </div>
            )}

            <div className="space-y-1 md:col-span-2">
              <label className="text-[11px] font-medium text-muted-foreground">绑定出站 IPv4</label>
              <BindIPField value={bindIP} onChange={setBindIP} interfaces={interfaces} disabled={busy} />
            </div>
          </div>

          <div className="rounded-lg bg-muted/50 px-3 py-2 text-[11px] leading-relaxed text-muted-foreground">
            {provider !== "prompt" && (
              <p className="mb-1">
                {profile?.purpose_unavailable ? "无法读取本机用途，自动任务需检查本机存储后再授权。" :
                  purpose === "key" ? "Gateway Key 仅用于网关 Key 登录，不能查询自助服务或用于密码自动任务。" :
                  purpose === "password" ? "用途声明不会开启自动同步或自动重连。" :
                  "未声明的凭据只按你的明确选择使用，不会用于自动查询。"}
              </p>
            )}
            {syncUser && provider === "file" && secureTransport
              ? "填写现有受限文件路径，或只输入 CAS 密码并创建新的私有文件。文件保存在服务端配置目录的 secrets 下，内容未加密。"
              : providerHelpText(provider, runtimeMode, secureTransport)}
          </div>

          {profile && (profile.username !== username.trim() || profile.credential.provider !== provider ||
            (profile.credential.reference ?? "") !== reference.trim() || (profile.bind_ip || "") !== bindIP.trim() ||
            newSecret || purposeOf(profile) !== purpose) && (
            <p className="text-xs text-amber-700 dark:text-amber-300">更换账号、凭据或用途可能暂停已有后台任务，需重新授权。</p>
          )}
          <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
            {!syncUser && <label className="inline-flex items-center gap-2 text-xs"><Switch ariaLabel="设为默认 Profile" checked={isDefault} onCheckedChange={setIsDefault} />设为默认 Profile</label>}
            <div className="flex items-center gap-2">
              <Button type="button" variant="outline" size="sm" onClick={onCancel} disabled={busy}>
                取消
              </Button>
              <Button type="submit" size="sm" disabled={busy}>
                {isEdit ? "保存修改" : "保存配置"}
              </Button>
            </div>
          </div>
        </form>
      </Card>
    </div>
  );
}
