import React from "react";
import {
  ExternalLink,
  LogIn,
  LogOut,
  Maximize2,
  Pin,
  PinOff,
  QrCode,
  RefreshCw,
  ShieldCheck,
  X,
} from "lucide-react";
import type { GatewayStatus, KeepAliveSnapshot, ProfileItem } from "../lib/api";
import { Badge, Button, Switch } from "../components/ui";
import { formatBytes, formatDuration } from "../lib/utils";

const TEAR_OFF_THRESHOLD_PX = 6;

export function TrayView({
  variant = "popover",
  status,
  profiles,
  selectedProfile,
  onSelectProfile,
  keepAlive,
  busy,
  alwaysOnTop = false,
  onToggleAlwaysOnTop,
  onStartDrag,
  onDetachDrag,
  onExpandFull,
  onCloseWindow,
  onRefresh,
  onLogin,
  onQRLogin,
  onLogout,
  onToggleKeepAlive,
}: {
  variant?: "popover" | "detached" | "mini";
  status: GatewayStatus | null;
  profiles: ProfileItem[];
  selectedProfile: string;
  onSelectProfile: (name: string) => void;
  keepAlive: KeepAliveSnapshot | null;
  busy: boolean;
  alwaysOnTop?: boolean;
  onToggleAlwaysOnTop?: (enabled: boolean) => void;
  onStartDrag?: () => void;
  onDetachDrag?: () => void;
  onExpandFull?: () => void;
  onCloseWindow?: () => void;
  onRefresh: () => void;
  onLogin: () => void;
  onQRLogin: () => void;
  onLogout: () => void;
  onToggleKeepAlive: (enabled: boolean) => void;
}) {
  const online = status?.session === "online";
  const isFloatingMini = variant === "mini" || variant === "detached";

  const handleHeaderMouseDown = (e: React.MouseEvent) => {
    if (e.button !== 0) return;
    if ((e.target as HTMLElement).closest("button, a, input, select")) return;

    if (isFloatingMini) {
      onStartDrag?.();
      return;
    }

    if (!onDetachDrag) return;
    const startX = e.clientX;
    const startY = e.clientY;
    const cleanup = () => {
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("mouseup", onUp);
    };
    const onMove = (me: MouseEvent) => {
      if (Math.hypot(me.clientX - startX, me.clientY - startY) >= TEAR_OFF_THRESHOLD_PX) {
        cleanup();
        onDetachDrag();
      }
    };
    const onUp = () => {
      cleanup();
    };
    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
  };

  const handleExpandClick = async () => {
    if (onExpandFull) {
      onExpandFull();
      return;
    }
    try {
      const res = await fetch("/api/v1/desktop/open-dashboard", {
        method: "POST",
        credentials: "same-origin",
      });
      const body = (await res.json().catch(() => null)) as {
        ok?: boolean;
        data?: { handled?: boolean };
      } | null;
      if (body?.ok && body.data?.handled) return;
    } catch {}
    window.open("/", "_blank");
  };

  return (
    <div className="min-h-screen w-full bg-background p-3 flex flex-col justify-between gap-3">
      {/* Header */}
      <div className="space-y-3">
        <div
          onMouseDown={handleHeaderMouseDown}
          title={
            variant === "popover" && onDetachDrag
              ? "拖动顶栏可脱离为独立 Mini 窗口"
              : "按住拖动窗口"
          }
          className="flex items-center justify-between pb-2 border-b border-border select-none cursor-grab active:cursor-grabbing"
        >
          <div className="flex items-center gap-2 min-w-0">
            <img
              src="/logo.png"
              alt="IPGW-Meta"
              className="h-5 w-5 shrink-0 object-contain"
            />
            <span className="text-sm font-semibold truncate">IPGW-Meta</span>
            <Badge tone={online ? "success" : "neutral"} className="shrink-0">
              {online ? "已在线" : "离线"}
            </Badge>
          </div>
          <div className="flex items-center gap-0.5 shrink-0">
            <Button variant="ghost" size="icon" onClick={onRefresh} disabled={busy} title="刷新状态">
              <RefreshCw className={`h-3.5 w-3.5 ${busy ? "animate-spin" : ""}`} />
            </Button>
            {isFloatingMini && onToggleAlwaysOnTop && (
              <Button
                variant="ghost"
                size="icon"
                onClick={() => onToggleAlwaysOnTop(!alwaysOnTop)}
                title={alwaysOnTop ? "取消置顶" : "窗口置顶"}
                className={alwaysOnTop ? "text-primary" : ""}
              >
                {alwaysOnTop ? <Pin className="h-3.5 w-3.5" /> : <PinOff className="h-3.5 w-3.5" />}
              </Button>
            )}
            <Button
              variant="ghost"
              size="icon"
              onClick={() => void handleExpandClick()}
              title={isFloatingMini ? "切换完整窗口" : "打开完整仪表盘"}
            >
              {isFloatingMini ? (
                <Maximize2 className="h-3.5 w-3.5" />
              ) : (
                <ExternalLink className="h-3.5 w-3.5" />
              )}
            </Button>
            {isFloatingMini && onCloseWindow && (
              <Button
                variant="ghost"
                size="icon"
                onClick={onCloseWindow}
                title="关闭 Mini 窗口"
                className="hover:bg-destructive hover:text-destructive-foreground"
              >
                <X className="h-3.5 w-3.5" />
              </Button>
            )}
          </div>
        </div>

        {/* Status Card */}
        <div className="rounded-lg border border-border bg-card p-3 space-y-1.5 text-xs">
          <div className="flex justify-between">
            <span className="text-muted-foreground">当前账号</span>
            <span className="font-medium font-mono">{status?.username || "--"}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-muted-foreground">IPv4 地址</span>
            <span className="font-mono">{status?.online_ip || "--"}</span>
          </div>
          {status?.summary && (
            <div className="flex justify-between pt-1 border-t border-border/60">
              <span className="text-muted-foreground">本次用量</span>
              <span>
                {formatBytes(status.summary.traffic_bytes)} ·{" "}
                {formatDuration(status.summary.duration_seconds)}
              </span>
            </div>
          )}
        </div>

        {/* Quick Profile Switcher */}
        {profiles.length > 0 && (
          <div className="space-y-1.5">
            <div className="text-[11px] font-medium text-muted-foreground px-0.5">账号配置</div>
            <div className="grid grid-cols-1 gap-1 max-h-32 overflow-y-auto">
              {profiles.map((p) => (
                <button
                  key={p.name}
                  type="button"
                  onClick={() => onSelectProfile(p.name)}
                  className={`flex items-center justify-between rounded-lg border px-2.5 py-1.5 text-xs text-left transition-colors cursor-pointer ${
                    selectedProfile === p.name
                      ? "border-primary bg-primary/8 font-medium"
                      : "border-border bg-card hover:bg-muted/60"
                  }`}
                >
                  <span className="truncate">{p.name}</span>
                  <span className="font-mono text-[11px] text-muted-foreground">{p.username}</span>
                </button>
              ))}
            </div>
          </div>
        )}

        {/* Quick Actions */}
        <div className="grid grid-cols-3 gap-1.5">
          <Button size="sm" onClick={onLogin} disabled={busy} className="justify-center">
            <LogIn className="h-3.5 w-3.5" />
            登录
          </Button>
          <Button size="sm" variant="outline" onClick={onQRLogin} disabled={busy} className="justify-center">
            <QrCode className="h-3.5 w-3.5" />
            扫码
          </Button>
          <Button size="sm" variant="secondary" onClick={onLogout} disabled={busy || !online} className="justify-center">
            <LogOut className="h-3.5 w-3.5" />
            注销
          </Button>
        </div>
      </div>

      {/* Footer Auto-Reconnect */}
      <div className="flex items-center justify-between rounded-lg border border-border bg-card px-3 py-2">
        <div className="flex items-center gap-2 min-w-0">
          <ShieldCheck className="h-4 w-4 text-muted-foreground shrink-0" />
          <div className="truncate">
            <div className="text-xs font-medium">自动重连</div>
            <div className="text-[10px] text-muted-foreground truncate">
              {keepAlive && keepAlive.enabled_count > 0
                ? `${keepAlive.online_count}/${keepAlive.enabled_count} 网卡在线`
                : "已关闭"}
            </div>
          </div>
        </div>
        <Switch
          checked={Boolean(keepAlive && keepAlive.enabled_count > 0)}
          onCheckedChange={onToggleKeepAlive}
          ariaLabel="切换自动重连"
        />
      </div>
    </div>
  );
}
