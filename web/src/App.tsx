import { paused, recovery, ruleTitle, triggerTargets, triggerResult } from "./lib/keepalive";
import React, { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import {
  Activity,
  AlertTriangle,
  ArrowUpRight,
  CheckCircle2,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Copy,
  Cpu,
  Download,
  FolderOpen,
  HelpCircle,
  KeyRound,
  Laptop,
  LogIn,
  LogOut,
  MessageSquareText,
  Minimize2,
  Minus,
  Moon,
  Network,
  PanelLeftClose,
  PanelLeftOpen,
  Pencil,
  Plus,
  QrCode,
  RefreshCw,
  ScrollText,
  Settings,
  ShieldAlert,
  ShieldCheck,
  Sparkles,
  Square,
  Sun,
  Trash2,
  Upload,
  UserCheck,
  Users,
  Wallet,
  Wifi,
  X,
} from "lucide-react";
import {
  api,
  ApiError,
  type AccountSummary,
  type ActivityEntry,
  type AuthStatus,
  type BillRecord,
  type ChangelogResponse,
  type ConfigBackup,
  type GatewayStatus,
  type KeepAliveRule,
  type KeepAliveSnapshot,
  type LogEntry,
  type LogLevel,
  type LogSnapshot,
  type NetworkInterface,
  type NetworkScanItem,
  type OnlineSession,
  type Preferences,
  type ProfileItem,
  type QRLoginStatus,
  type QRPromptPayload,
  type QRProvider,
  type RechargeRecord,
  type SelfUpdateStatus,
  type SMSCaptchaPayload,
  type SMSLoginStatus,
  type SystemInfo,
  type TrayMode,
  type TrayModeStatus,
  type UsageRecord,
} from "./lib/api";
import { uiUpdateState, type UIUpdateState } from "./lib/update";
import { formatBytes, formatDuration, formatMoney } from "./lib/utils";
import {
  Badge,
  Button,
  Card,
  ConfirmDialog,
  Input,
  PasswordPromptDialog,
  Select,
  Switch,
  ToastBanner,
} from "./components/ui";
import { KeepAliveRuleDialog } from "./components/KeepAliveRuleDialog";
import { MobileBottomDock, MobileTopBar } from "./components/MobileNav";
import { useMobileTabSwipe } from "./hooks/useMobileTabSwipe";
import type { MobileSwipeDirection } from "./lib/mobileSwipe";
import {
  MOBILE_NAV_GROUPS,
  groupForTab,
  neighboringMobileTab,
  type MobileGroupKey,
  type MobileTabKey as TabKey,
} from "./lib/mobileTabs";
import { ProfileEditDialog } from "./components/ProfileEditDialog";
import { WhatsNewModal } from "./components/WhatsNewModal";
import { WebSecurityCard } from "./components/WebSecurityCard";
import { QrModal } from "./components/QrModal";
import { SmsModal } from "./components/SmsModal";
import { OneTimeLoginDialog, type OneTimeMode } from "./components/OneTimeLoginDialog";
import { DiagnosticsExport } from "./components/DiagnosticsExport";
import { LogsView } from "./components/LogsView";
import { TrayView } from "./tray/TrayView";

type AccountSubTab = "usage" | "bills" | "recharges";
type ThemeMode = "system" | "light" | "dark";

interface PendingPromptAction {
  purpose: string;
  run: (password: string) => Promise<void>;
}

interface PendingConfirm {
  title: string;
  description: string;
  confirmLabel: string;
  destructive?: boolean;
  dontAskAgainLabel?: string;
  run: (dontAskAgain?: boolean) => Promise<void>;
}

function applyTheme(mode: ThemeMode) {
  const root = document.documentElement;
  const dark =
    mode === "dark" ||
    (mode === "system" && window.matchMedia("(prefers-color-scheme: dark)").matches);
  root.classList.toggle("dark", dark);
}

export default function App() {
  const isTrayRoute = window.location.pathname === "/tray";

  const [theme, setTheme] = useState<ThemeMode>(
    () => (localStorage.getItem("ipgw_theme") as ThemeMode) || "system"
  );
  const [sidebarCollapsed, setSidebarCollapsed] = useState<boolean>(
    () => localStorage.getItem("ipgw_sidebar_collapsed") === "1"
  );
  const [narrowViewport, setNarrowViewport] = useState<boolean>(
    () => typeof window !== "undefined" && window.matchMedia("(max-width: 919px)").matches
  );
  const [mobileViewport, setMobileViewport] = useState<boolean>(
    () => typeof window !== "undefined" && window.matchMedia("(max-width: 639px)").matches
  );
  const isMobilePreview = useMemo(
    () =>
      typeof window !== "undefined" &&
      new URLSearchParams(window.location.search).get("preview") === "mobile",
    []
  );
  const mainScrollRef = useRef<HTMLElement | null>(null);
  const mainTabContentRef = useRef<HTMLDivElement>(null);
  const swipeEntryRef = useRef<{ tab: TabKey; direction: MobileSwipeDirection } | null>(null);
  const groupLastTabRef = useRef<Record<MobileGroupKey, TabKey>>({
    status: "overview",
    config: "profiles",
    system: "settings",
  });
  const [auth, setAuth] = useState<AuthStatus | null>(null);
  const [tokenInput, setTokenInput] = useState("");
  const [authError, setAuthError] = useState("");

  const [tab, setTab] = useState<TabKey>("overview");
  const selectTab = useCallback((next: TabKey) => {
    swipeEntryRef.current = null;
    setTab(next);
  }, []);
  const [status, setStatus] = useState<GatewayStatus | null>(null);
  const [statusError, setStatusError] = useState<string>("");
  const [profiles, setProfiles] = useState<ProfileItem[]>([]);
  const [selectedProfile, setSelectedProfile] = useState("");
  const [keepAlive, setKeepAlive] = useState<KeepAliveSnapshot | null>(null);
  const [activities, setActivities] = useState<ActivityEntry[]>([]);
  const [autostart, setAutostart] = useState<{ available: boolean; enabled: boolean } | null>(null);
  const [trayMode, setTrayMode] = useState<TrayModeStatus | null>(null);
  const [savingTrayMode, setSavingTrayMode] = useState(false);
  const [advancedSettingsOpen, setAdvancedSettingsOpen] = useState(false);
  const advancedSettingsTriggerRef = useRef<HTMLButtonElement>(null);
  const [prefs, setPrefs] = useState<Preferences>({
    silent_start: false,
    close_to_tray: true,
    default_qr_provider: "neu",
    log_level: "info",
    auto_check_update: true,
    confirm_before_logout: true,
  });
  const prefsEventRevision = useRef(0);
  const [systemInfo, setSystemInfo] = useState<SystemInfo | null>(null);
  const [logs, setLogs] = useState<LogSnapshot | null>(null);
  const [selfUpdate, setSelfUpdate] = useState<SelfUpdateStatus | null>(null);

  const [sessions, setSessions] = useState<OnlineSession[]>([]);
  const [sessionsLoading, setSessionsLoading] = useState(false);
  const [account, setAccount] = useState<AccountSummary | null>(null);
  const [accountLoading, setAccountLoading] = useState(false);
  const [accountSubTab, setAccountSubTab] = useState<AccountSubTab>("usage");
  const [usagePage, setUsagePage] = useState(1);
  const [usageRecords, setUsageRecords] = useState<UsageRecord[]>([]);
  const [billsPage, setBillsPage] = useState(1);
  const [billRecords, setBillRecords] = useState<BillRecord[]>([]);
  const [rechargesPage, setRechargesPage] = useState(1);
  const [rechargeRecords, setRechargeRecords] = useState<RechargeRecord[]>([]);

  const [interfaces, setInterfaces] = useState<NetworkInterface[]>([]);
  const [scanResults, setScanResults] = useState<NetworkScanItem[]>([]);
  const [networkLoading, setNetworkLoading] = useState(false);

  const [updateCheck, setUpdateCheck] = useState<UIUpdateState | null>(null);
  const [updateChecking, setUpdateChecking] = useState(false);
  const updateRequestRef = useRef<Promise<UIUpdateState> | null>(null);

  const [busy, setBusy] = useState(false);
  const [logoutMenuOpen, setLogoutMenuOpen] = useState(false);
  const logoutMenuRef = useRef<HTMLDivElement | null>(null);
  const networkAutoScannedRef = useRef(false);
  const sessionsAutoLoadedRef = useRef(false);
  const [loggingOutBindIP, setLoggingOutBindIP] = useState<string | null>(null);
  const keepAliveEvents = useRef(0);
  const [triggeringRule, setTriggeringRule] = useState<string | null>(null);
  const [toast, setToast] = useState<{ tone: "info" | "error"; text: string } | null>(null);
  const accountCacheRef = useRef<Map<string, { data: unknown; expiresAt: number }>>(new Map());

  // Dialogs
  const [qrOpen, setQrOpen] = useState(false);
  const [qrMode, setQrMode] = useState<"login" | "dashboard">("login");
  const [qrProvider, setQrProvider] = useState<QRProvider>("neu");
  const [qrTargetUser, setQrTargetUser] = useState<string>("");
  const [qrBindIP, setQrBindIP] = useState<string | undefined>(undefined);
  const [qrStatus, setQrStatus] = useState<QRLoginStatus | null>(null);
  const [qrPrompt, setQrPrompt] = useState<QRPromptPayload | null>(null);

  const [smsOpen, setSmsOpen] = useState(false);
  const [smsTargetUser, setSmsTargetUser] = useState<string>("");
  const [smsBindIP, setSmsBindIP] = useState<string | undefined>(undefined);
  const [smsStatus, setSmsStatus] = useState<SMSLoginStatus | null>(null);
  const [smsCaptcha, setSmsCaptcha] = useState<SMSCaptchaPayload | null>(null);
  const [oneTimeDialog, setOneTimeDialog] = useState<{
    mode: OneTimeMode;
    bindIP?: string;
    allowModeSwitch?: boolean;
  } | null>(null);

  const [pendingPrompt, setPendingPrompt] = useState<PendingPromptAction | null>(null);
  const [pendingConfirm, setPendingConfirm] = useState<PendingConfirm | null>(null);

  // Modal states (Profile add/edit, KeepAlive rule add/edit, What's New changelog)
  const [profileDialog, setProfileDialog] = useState<{ open: boolean; editing: ProfileItem | null }>({
    open: false,
    editing: null,
  });
  const [ruleDialog, setRuleDialog] = useState<{ open: boolean; editing: KeepAliveRule | null }>({
    open: false,
    editing: null,
  });
  const [whatsNewOpen, setWhatsNewOpen] = useState(false);
  const [changelogLoading, setChangelogLoading] = useState(false);
  const [changelog, setChangelog] = useState<ChangelogResponse | null>(null);
  const changelogCheckedRef = useRef(false);

  const currentProfile = useMemo(
    () => profiles.find((p) => p.name === selectedProfile) ?? null,
    [profiles, selectedProfile]
  );

  const localIPSet = useMemo(() => {
    const set = new Set<string>();
    for (const iface of interfaces) {
      if (iface.ip) set.add(iface.ip.trim());
    }
    if (status?.online_ip) set.add(status.online_ip.trim());
    return set;
  }, [interfaces, status?.online_ip]);

  const profileSelectOptions = useMemo(
    () =>
      profiles.map((p) => ({
        value: p.name,
        label: `${p.name} (${p.username})`,
        description: `${p.credential.provider}${p.bind_ip ? ` · ${p.bind_ip}` : ""}${
          p.is_default ? " · 默认" : ""
        }`,
      })),
    [profiles]
  );

  const notify = useCallback((tone: "info" | "error", text: string) => {
    setToast({ tone, text });
    window.setTimeout(() => setToast((cur) => (cur?.text === text ? null : cur)), 5500);
  }, []);

  const checkUIUpdate = useCallback(() => {
    if (!updateRequestRef.current) {
      updateRequestRef.current = api.checkUpdate()
        .then(uiUpdateState)
        .catch((err: unknown): UIUpdateState => ({
          kind: "error",
          detail: err instanceof Error && err.message ? err.message : "请求失败",
        }))
        .then((result) => {
          setUpdateCheck(result);
          return result;
        })
        .finally(() => {
          updateRequestRef.current = null;
        });
    }
    return updateRequestRef.current;
  }, []);

  useEffect(() => {
    applyTheme(theme);
    localStorage.setItem("ipgw_theme", theme);
    if (theme !== "system") return;
    const mq = window.matchMedia("(prefers-color-scheme: dark)");
    const listener = () => applyTheme("system");
    mq.addEventListener("change", listener);
    return () => mq.removeEventListener("change", listener);
  }, [theme]);

  useEffect(() => {
    const mq = window.matchMedia("(max-width: 919px)");
    const update = () => setNarrowViewport(mq.matches);
    update();
    mq.addEventListener("change", update);
    return () => mq.removeEventListener("change", update);
  }, []);

  useEffect(() => {
    const mq = window.matchMedia("(max-width: 639px)");
    const update = () => setMobileViewport(mq.matches);
    update();
    mq.addEventListener("change", update);
    return () => mq.removeEventListener("change", update);
  }, []);

  useEffect(() => {
    if (!mobileViewport && !isMobilePreview && tab === "about") {
      selectTab("settings");
    }
  }, [mobileViewport, isMobilePreview, tab, selectTab]);

  useLayoutEffect(() => {
    groupLastTabRef.current[groupForTab(tab)] = tab;
    mainScrollRef.current?.scrollTo({ top: 0 });

    const entry = swipeEntryRef.current;
    swipeEntryRef.current = null;
    if (entry?.tab !== tab || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const distance = entry.direction === "left" ? 12 : -12;
    const animation = mainTabContentRef.current?.animate?.(
      [{ transform: "translateX(" + distance + "px)" }, { transform: "translateX(0)" }],
      { duration: 160, easing: "ease-out" },
    );
    return () => animation?.cancel();
  }, [tab]);

  useEffect(() => {
    setAdvancedSettingsOpen(false);
    if (!auth?.authenticated || !auth.desktop_mode || tab !== "settings") return;
    let canceled = false;
    setTrayMode(null);
    api.getTrayMode().then((mode) => {
      if (!canceled) setTrayMode(mode);
    }).catch(() => {});
    return () => {
      canceled = true;
    };
  }, [auth?.authenticated, auth?.desktop_mode, tab]);

  const loadCoreData = useCallback(async () => {
    const prefsRevision = prefsEventRevision.current;
    // Window controls also need the platform when profile or gateway data is unavailable.
    void api.getSystemInfo().then(setSystemInfo).catch(() => {});
    try {
      const [profRes, kaRes, actRes, autoRes, prefRes, ifaceRes, logRes] = await Promise.all([
        api.listProfiles(),
        api.getKeepAlive(),
        api.listActivities(),
        api.getAutostart().catch(() => ({ available: false, enabled: false })),
        api.getPreferences().catch(() => ({
          silent_start: false,
          close_to_tray: true,
          default_qr_provider: "neu" as QRProvider,
          log_level: "info" as LogLevel,
          auto_check_update: true,
          confirm_before_logout: true,
        })),
        api.listInterfaces().catch(() => ({ interfaces: [] as NetworkInterface[] })),
        api.getLogs().catch(() => null),
      ]);
      setProfiles(profRes.profiles);
      setSelectedProfile((cur) => {
        if (cur && profRes.profiles.some((p) => p.name === cur)) return cur;
        return profRes.default_profile || profRes.profiles[0]?.name || "";
      });
      setKeepAlive(kaRes);
      setActivities(actRes.activities.slice().reverse());
      setAutostart(autoRes);
      if (prefsRevision === prefsEventRevision.current) {
        setPrefs(prefRes);
        setQrProvider(prefRes.default_qr_provider || "neu");
      }
      setInterfaces(ifaceRes.interfaces ?? []);
      if (logRes) setLogs(logRes);
      if (prefRes.auto_check_update !== false) {
        void checkUIUpdate();
      }
      if (!isTrayRoute && !changelogCheckedRef.current) {
        changelogCheckedRef.current = true;
        api
          .getChangelog(true)
          .then((res) => {
            if (res.should_show_whats_new) {
              setChangelog(res);
              setWhatsNewOpen(true);
            }
          })
          .catch(() => {});
      }
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        setAuth((cur) => (cur ? { ...cur, authenticated: false } : cur));
      } else {
        notify("error", e instanceof Error ? e.message : "加载配置失败");
      }
    }
  }, [checkUIUpdate, isTrayRoute, notify]);

  const refreshStatus = useCallback(
    async (profileOverride?: string) => {
      setBusy(true);
      setStatusError("");
      try {
        const target = profileOverride ?? (selectedProfile || undefined);
        const st = await api.status(target);
        setStatus(st);
      } catch (e) {
        const msg = e instanceof Error ? e.message : "状态查询失败";
        setStatus(null);
        setStatusError(msg);
        notify("error", `状态探测失败：${msg}`);
      } finally {
        setBusy(false);
      }
    },
    [selectedProfile, notify]
  );

  useEffect(() => {
    if (!logoutMenuOpen) return;
    const onPointerDown = (e: MouseEvent) => {
      if (logoutMenuRef.current && !logoutMenuRef.current.contains(e.target as Node)) {
        setLogoutMenuOpen(false);
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") setLogoutMenuOpen(false);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [logoutMenuOpen]);

  // Helper: if active profile uses provider="prompt", ask for a one-time password on loopback/HTTPS.
  const runWithPromptIfNeeded = useCallback(
    (purpose: string, action: (password?: string) => Promise<void>) => {
      if (currentProfile?.credential.provider === "prompt") {
        if (!auth?.secure_credential_transport) {
          notify(
            "error",
            "当前为局域网明文 HTTP 连接，禁止网页输入密码；请切换为 env/file 托管配置、使用扫码登录或通过 HTTPS 访问"
          );
          return;
        }
        setPendingPrompt({
          purpose,
          run: async (password: string) => {
            await action(password);
          },
        });
        return;
      }
      void action(undefined);
    },
    [currentProfile, auth?.secure_credential_transport, notify]
  );

  // Initial auth check
  useEffect(() => {
    api
      .authStatus()
      .then((res) => setAuth(res))
      .catch(() => setAuthError("无法连接到 ipgw-web 服务"));
  }, []);

  // Load data & open SSE once authenticated
  useEffect(() => {
    if (!auth?.authenticated) return;
    void loadCoreData();
    api
      .status()
      .then((st) => {
        setStatus(st);
        setStatusError("");
      })
      .catch((e) => {
        setStatusError(e instanceof Error ? e.message : "状态探测失败");
      });

    const es = new EventSource("/api/v1/events");
    es.addEventListener("status", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) {
          setStatus(parsed.data);
          setStatusError("");
        }
      } catch {}
    });
    es.addEventListener("autostart", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data && typeof parsed.data.enabled === "boolean") {
          setAutostart({
            available: Boolean(parsed.data.available ?? true),
            enabled: parsed.data.enabled,
          });
        }
      } catch {}
    });
    es.addEventListener("preferences", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) {
          prefsEventRevision.current++;
          setPrefs(parsed.data);
          if (parsed.data.default_qr_provider) {
            setQrProvider(parsed.data.default_qr_provider);
          }
        }
      } catch {}
    });
    es.addEventListener("keepalive", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) { keepAliveEvents.current++; setKeepAlive(parsed.data); }
      } catch {}
    });
    es.addEventListener("qr_prompt", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) setQrPrompt(parsed.data);
      } catch {}
    });
    es.addEventListener("qr_status", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) setQrStatus(parsed.data);
      } catch {}
    });
    es.addEventListener("sms_captcha", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) setSmsCaptcha(parsed.data);
      } catch {}
    });
    es.addEventListener("sms_status", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) setSmsStatus(parsed.data);
      } catch {}
    });
    es.addEventListener("dashboard_data", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data?.summary) setAccount(parsed.data.summary);
        if (Array.isArray(parsed?.data?.sessions)) setSessions(parsed.data.sessions);
      } catch {}
    });
    es.addEventListener("activity", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) {
          setActivities((prev) => [parsed.data, ...prev].slice(0, 50));
        }
      } catch {}
    });
    es.addEventListener("log", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        const entry = parsed?.data as LogEntry | undefined;
        if (entry && typeof entry.id === "number") {
          setLogs((prev) =>
            prev
              ? { ...prev, entries: [...prev.entries, entry].slice(-500) }
              : {
                  recording: false,
                  level: "info",
                  log_dir: "",
                  log_file: "",
                  file_size_bytes: 0,
                  entries: [entry],
                }
          );
        }
      } catch {}
    });
    es.addEventListener("update_progress", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (parsed?.data) setSelfUpdate(parsed.data as SelfUpdateStatus);
      } catch {}
    });
    return () => es.close();
  }, [auth?.authenticated, loadCoreData]);

  const handleAuthSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setAuthError("");
    try {
      await api.loginSession(tokenInput);
      setTokenInput("");
      const st = await api.authStatus();
      setAuth(st);
    } catch (err) {
      setAuthError(err instanceof Error ? err.message : "Token 验证失败");
    }
  };

  const executeLogin = async (
    method: "password" | "key" | "qr",
    forceSwitch = false,
    password?: string,
    providerOverride?: QRProvider,
    expectedUsernameOverride?: string,
    bindIPOverride?: string,
    forceRefresh = false
  ) => {
    setBusy(true);
    try {
      const activeQRProvider = providerOverride ?? qrProvider;
      if (method === "qr") {
        const nextTargetUser = expectedUsernameOverride || currentProfile?.username || "";
        const canReuseLocal =
          !forceRefresh &&
          qrMode === "login" &&
          qrStatus?.state === "waiting_scan" &&
          qrPrompt !== null &&
          qrPrompt.provider === activeQRProvider &&
          qrTargetUser === nextTargetUser &&
          qrBindIP === bindIPOverride &&
          (!qrPrompt.expires_at || new Date(qrPrompt.expires_at).getTime() > Date.now() + 2000);

        setQrMode("login");
        setQrTargetUser(nextTargetUser);
        setQrBindIP(bindIPOverride);
        if (!canReuseLocal) {
          setQrPrompt(null);
          setQrStatus({
            state: "starting",
            provider: activeQRProvider,
            message: "正在初始化扫码登录…",
          });
        }
        setQrOpen(true);
      }
      const res = await api.login({
        profile: expectedUsernameOverride ? undefined : selectedProfile || undefined,
        expected_username: expectedUsernameOverride,
        bind_ip: bindIPOverride,
        method,
        qr_provider: method === "qr" ? activeQRProvider : undefined,
        force_refresh: method === "qr" && forceRefresh ? true : undefined,
        switch: forceSwitch,
        password,
      });
      if (method !== "qr") {
        if (res.status) {
          setStatus(res.status);
          setStatusError("");
        }
        if (res.outcome === "already_online") {
          const onlineUser = res.status?.username || expectedUsernameOverride || currentProfile?.username || "";
          notify("info", onlineUser ? `账号 ${onlineUser} 当前已在线，无需重复登录` : "当前账号已在线，无需重复登录");
        } else {
          notify("info", `登录成功 (${res.outcome || "ok"})`);
        }
      }
    } catch (e) {
      if (method === "qr") setQrOpen(false);
      notify("error", e instanceof Error ? e.message : "登录失败");
    } finally {
      setBusy(false);
    }
  };

  const startDashboardQRFetch = async (providerOverride?: QRProvider) => {
    const activeQRProvider = providerOverride ?? qrProvider;
    setQrMode("dashboard");
    setQrTargetUser(currentProfile?.username || "");
    setQrBindIP(undefined);
    setQrPrompt(null);
    setQrStatus({
      state: "starting",
      provider: activeQRProvider,
      message: "正在初始化自助服务扫码认证…",
    });
    setQrOpen(true);
    try {
      await api.startDashboardQR({
        profile: selectedProfile || undefined,
        qr_provider: activeQRProvider,
      });
    } catch (e) {
      setQrOpen(false);
      notify("error", e instanceof Error ? e.message : "启动自助服务扫码失败");
    }
  };

  const handleChangeQRProvider = (next: QRProvider) => {
    setQrProvider(next);
    localStorage.setItem("ipgw_qr_provider", next);
    if (qrMode === "dashboard") {
      void startDashboardQRFetch(next);
    } else {
      const overrideUser = selectedProfile ? undefined : qrTargetUser || undefined;
      void executeLogin("qr", false, undefined, next, overrideUser, qrBindIP, true);
    }
  };

  const handleRefreshQR = () => {
    if (qrMode === "dashboard") {
      void startDashboardQRFetch(qrProvider);
    } else {
      const overrideUser = selectedProfile ? undefined : qrTargetUser || undefined;
      void executeLogin("qr", false, undefined, qrProvider, overrideUser, qrBindIP, true);
    }
  };

  const handleStartSMSLogin = async (expectedUsernameOverride?: string, bindIPOverride?: string) => {
    if (!auth?.secure_credential_transport) {
      notify("error", "局域网明文 HTTP 禁止短信登录，请通过本机回环或 HTTPS 访问");
      return;
    }
    let resolvedOverride = expectedUsernameOverride;
    if (!resolvedOverride && !selectedProfile) {
      const remembered = localStorage.getItem("ipgw_last_username") || status?.username || "";
      if (remembered) {
        resolvedOverride = remembered;
      } else {
        setOneTimeDialog({ mode: "sms", bindIP: bindIPOverride });
        return;
      }
    }
    const targetUser = resolvedOverride || currentProfile?.username || "";
    if (!bindIPOverride && status?.session === "online" && targetUser && status.username === targetUser) {
      notify("info", `账号 ${targetUser} 当前已在线，无需重复登录`);
      return;
    }
    setSmsTargetUser(targetUser);
    setSmsBindIP(bindIPOverride);
    setSmsCaptcha(null);
    setSmsStatus({ state: "starting", message: "正在获取官方图形验证码…" });
    setSmsOpen(true);
    try {
      await api.startSMSLogin({
        profile: resolvedOverride ? undefined : selectedProfile || undefined,
        expected_username: resolvedOverride,
        bind_ip: bindIPOverride,
      });
    } catch (e) {
      setSmsOpen(false);
      notify("error", e instanceof Error ? e.message : "启动短信登录失败");
    }
  };

  // Best-effort sync of traffic & balance from self-service dashboard when
  // gateway Status() does not include Summary and the active profile has managed credentials.
  useEffect(() => {
    if (
      !auth?.authenticated ||
      status?.session !== "online" ||
      status.summary ||
      account ||
      !currentProfile ||
      currentProfile.credential.provider === "prompt"
    ) {
      return;
    }
    let canceled = false;
    api
      .accountSummary(currentProfile.name)
      .then((res) => {
        if (!canceled) setAccount(res);
      })
      .catch(() => {});
    return () => {
      canceled = true;
    };
  }, [auth?.authenticated, status?.session, status?.summary, account, currentProfile]);

  const handleLoginClick = (method: "password" | "key" | "qr") => {
    if (!selectedProfile) {
      if ((method === "password" || method === "key") && !auth?.secure_credential_transport) {
        notify("error", "局域网明文 HTTP 禁止网页输入密码，请先在 CLI 配置 Profile 或使用扫码登录");
        return;
      }
      if (method === "qr") {
        const remembered = localStorage.getItem("ipgw_last_username") || status?.username || "";
        if (remembered) {
          if (status?.session === "online" && status.username === remembered) {
            notify("info", `账号 ${remembered} 当前已在线，无需重复扫码`);
            return;
          }
          void executeLogin("qr", false, undefined, undefined, remembered);
          return;
        }
      }
      setOneTimeDialog({ mode: method });
      return;
    }
    if (
      status?.session === "online" &&
      currentProfile?.username &&
      status.username === currentProfile.username
    ) {
      notify("info", `账号 ${status.username} 当前已在线，无需重复登录`);
      return;
    }
    if (method === "qr") {
      void executeLogin("qr");
      return;
    }
    runWithPromptIfNeeded(method === "key" ? "Key 登录" : "校园网登录", (pw) =>
      executeLogin(method, false, pw)
    );
  };

  const handleOneTimeSubmit = async (payload: {
    mode: OneTimeMode;
    username: string;
    secret?: string;
    bindIP?: string;
    rememberAsProfile?: boolean;
    profileName?: string;
  }) => {
    setOneTimeDialog(null);
    if (payload.username.trim()) {
      localStorage.setItem("ipgw_last_username", payload.username.trim());
    }

    if (payload.mode === "sms") {
      await handleStartSMSLogin(payload.username, payload.bindIP);
      return;
    }
    if (payload.mode === "qr") {
      if (!payload.bindIP && status?.session === "online" && status.username === payload.username) {
        notify("info", `账号 ${payload.username} 当前已在线，无需重复扫码`);
        return;
      }
      await executeLogin("qr", false, undefined, undefined, payload.username, payload.bindIP);
      return;
    }

    await executeLogin(payload.mode, false, payload.secret, undefined, payload.username, payload.bindIP);
    if (payload.rememberAsProfile && payload.secret && payload.profileName) {
      try {
        await api.upsertProfile({
          name: payload.profileName,
          username: payload.username,
          provider: auth?.desktop_mode ? "keyring" : "file",
          reference: "",
          secret: payload.secret,
          bind_ip: payload.bindIP,
          set_default: profiles.length === 0,
        });
        await loadCoreData();
        notify("info", `已将账号记住并保存为 Profile: ${payload.profileName}`);
      } catch (e) {
        notify("error", `登录已完成，但保存 Profile 失败：${e instanceof Error ? e.message : "未知错误"}`);
      }
    }
  };

  const executeLogoutTarget = async (bindIP?: string, targetLabel?: string) => {
    setBusy(true);
    try {
      const res = await api.logout(bindIP ? undefined : selectedProfile || undefined, bindIP);
      if (!bindIP && res.status) {
        setStatus(res.status);
        setStatusError("");
      } else {
        void refreshStatus();
      }
      notify("info", `${targetLabel ? `${targetLabel} ` : ""}已注销 (${res.outcome})`);
    } catch (e) {
      notify("error", e instanceof Error ? e.message : "注销失败");
    } finally {
      setBusy(false);
    }
  };

  const executeLogoutAll = async () => {
    setBusy(true);
    try {
      const res = await api.logoutAll();
      if (res.status) {
        setStatus(res.status);
        setStatusError("");
      }
      if (res.failed === 0) {
        notify("info", `本机全部注销完成（${res.succeeded}/${res.total}）`);
      } else if (res.succeeded > 0) {
        notify("error", `部分网卡注销失败（成功 ${res.succeeded}/${res.total}，失败 ${res.failed}）`);
      } else {
        notify("error", `全部注销失败（0/${res.total}）`);
      }
    } catch (e) {
      notify("error", e instanceof Error ? e.message : "全部注销失败");
    } finally {
      setBusy(false);
    }
  };

  const maybeDisableLogoutConfirm = async (dontAskAgain?: boolean) => {
    if (!dontAskAgain) return;
    const prefsRevision = prefsEventRevision.current;
    try {
      const saved = await api.updatePreferences({ ...prefs, confirm_before_logout: false });
      if (prefsRevision === prefsEventRevision.current) setPrefs(saved);
    } catch {
      // Ignore preference save error so logout still completes.
    }
  };

  const requestLogoutWithConfirm = (bindIP?: string, targetLabel?: string) => {
    setLogoutMenuOpen(false);
    const label = targetLabel || (bindIP ? `网卡 ${bindIP}` : "默认路由");
    if (prefs.confirm_before_logout === false) {
      void executeLogoutTarget(bindIP, label);
      return;
    }
    setPendingConfirm({
      title: `确认注销「${label}」？`,
      description: bindIP
        ? `将仅注销绑定网卡 ${label} 的校园网网关会话。`
        : "将注销当前默认路由的校园网网关会话，操作后该路由将断开校园网。",
      confirmLabel: "确认注销",
      destructive: true,
      dontAskAgainLabel: "不再提醒（可在「设置与安全」中重新开启）",
      run: async (dontAskAgain) => {
        await maybeDisableLogoutConfirm(dontAskAgain);
        await executeLogoutTarget(bindIP, label);
      },
    });
  };

  const requestLogoutAllWithConfirm = () => {
    setLogoutMenuOpen(false);
    if (prefs.confirm_before_logout === false) {
      void executeLogoutAll();
      return;
    }
    const countDesc = interfaces.length > 0 ? `本机全部 ${interfaces.length} 张活跃 IPv4 网卡` : "本机默认路由";
    setPendingConfirm({
      title: "确认执行本机全部注销？",
      description: `将逐一对${countDesc}执行校园网网关注销（不影响其他手机/电脑等远端设备的会话）。`,
      confirmLabel: "确认全部注销",
      destructive: true,
      dontAskAgainLabel: "不再提醒（可在「设置与安全」中重新开启）",
      run: async (dontAskAgain) => {
        await maybeDisableLogoutConfirm(dontAskAgain);
        await executeLogoutAll();
      },
    });
  };

  const requestCheck = (id?: string) => {
    if (!keepAlive || triggeringRule) return;
    const targets = triggerTargets(keepAlive, id);
    const run = async () => {
      setTriggeringRule(id ?? "__all__");
      const revision = keepAliveEvents.current;
      try {
        const snap = await api.triggerKeepAlive(id);
        if (revision === keepAliveEvents.current) setKeepAlive(snap);
        notify("info", triggerResult(snap, id));
      } catch (err) {
        notify("error", err instanceof Error ? err.message : "检查请求失败");
      } finally {
        setTriggeringRule(null);
      }
    };
    const switching = targets.filter((item) => item.rule.auto_switch);
    if (switching.length === 0) return void run();
    setPendingConfirm({
      title: "确认检查并重连？",
      description: `本次检查 ${targets.length} 条规则，其中 ${switching.length} 条允许自动换号。可能断开原账号及当前远程连接。`,
      confirmLabel: "检查并重连",
      destructive: true,
      run,
    });
  };

  const openRule = (id: string) => {
    selectTab("reconnect");
    requestAnimationFrame(() => {
      const card = document.getElementById("keepalive-" + id);
      card?.focus({ preventScroll: true });
      card?.scrollIntoView({ block: "center" });
    });
  };

  const handleToggleKeepAlive = async (enabled: boolean) => {
    try {
      const snap = await api.toggleAllKeepAlive(enabled);
      setKeepAlive(snap);
      notify("info", snap.enabled_count > 0 ? "自动重连已开启" : "自动重连已关闭");
    } catch (e) {
      notify("error", e instanceof Error ? e.message : "更新自动重连设置失败");
    }
  };

  const handleSavePrefs = async (next: Preferences) => {
    const prefsRevision = prefsEventRevision.current;
    try {
      const saved = await api.updatePreferences(next);
      if (prefsRevision === prefsEventRevision.current) {
        setPrefs(saved);
        setQrProvider(saved.default_qr_provider);
      }
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "保存偏好设置失败");
    }
  };

  const handleToggleRule = async (rule: KeepAliveRule, enabled: boolean) => {
    try {
      const snap = await api.upsertKeepAliveRule({ ...rule, enabled });
      setKeepAlive(snap);
      notify("info", enabled ? `已开启自动重连：${rule.name || rule.bind_ip || "默认网卡"}` : "已关闭该规则自动重连");
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "更新自动重连规则失败");
    }
  };

  const handleSaveKeepAliveRule = async (rule: KeepAliveRule) => {
    setBusy(true);
    try {
      const isEdit = Boolean(ruleDialog.editing);
      const snap = await api.upsertKeepAliveRule({
        ...rule,
        id: isEdit ? rule.id : "",
        enabled: isEdit ? rule.enabled : true,
        max_backoff_seconds: Math.max(300, rule.interval_seconds * 4),
      });
      setKeepAlive(snap);
      setRuleDialog({ open: false, editing: null });
      notify("info", isEdit ? "已更新自动重连规则" : "已添加自动重连规则");
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "保存规则失败");
    } finally {
      setBusy(false);
    }
  };

  const handleSaveProfileDialog = async (payload: {
    name: string;
    username: string;
    provider: "env" | "file" | "keyring" | "prompt";
    reference: string;
    secret?: string;
    bind_ip: string;
    set_default: boolean;
  }) => {
    setBusy(true);
    try {
      const isEdit = Boolean(profileDialog.editing);
      await api.upsertProfile(payload);
      setProfileDialog({ open: false, editing: null });
      await loadCoreData();
      notify("info", isEdit ? `已更新配置 ${payload.name}` : payload.secret ? "Profile 与凭据已安全保存" : `已保存配置 ${payload.name}`);
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "保存配置失败");
    } finally {
      setBusy(false);
    }
  };

  const handleOpenChangelog = async () => {
    setWhatsNewOpen(true);
    setChangelogLoading(true);
    try {
      const res = await api.getChangelog(false);
      setChangelog(res);
    } catch (err) {
      setChangelog({
        current_version: auth?.version || "",
        should_show_whats_new: false,
        releases: [],
        error: err instanceof Error ? err.message : "拉取更新日志失败",
      });
    } finally {
      setChangelogLoading(false);
    }
  };

  const handleCloseWhatsNew = () => {
    const shouldMark = Boolean(changelog?.should_show_whats_new);
    setWhatsNewOpen(false);
    if (shouldMark) {
      setChangelog((cur) => (cur ? { ...cur, should_show_whats_new: false } : cur));
      void api.markChangelogSeen().catch(() => {});
    }
  };

  const executeLoadSessions = useCallback(
    async (password?: string, silent = false) => {
      setSessionsLoading(true);
      try {
        const res = await api.listSessions(selectedProfile || undefined, password);
        setSessions(res.sessions ?? []);
        if (!silent) {
          notify("info", `已拉取 ${(res.sessions ?? []).length} 台在线设备`);
        }
      } catch (err) {
        if (!silent) {
          notify("error", err instanceof Error ? err.message : "加载在线设备失败");
        }
      } finally {
        setSessionsLoading(false);
      }
    },
    [selectedProfile, notify]
  );

  useEffect(() => {
    if (
      tab === "sessions" &&
      !sessionsAutoLoadedRef.current &&
      currentProfile &&
      currentProfile.credential.provider !== "prompt"
    ) {
      sessionsAutoLoadedRef.current = true;
      void executeLoadSessions(undefined, true);
    }
  }, [tab, currentProfile, executeLoadSessions]);

  const handleLoadSessionsClick = () => {
    runWithPromptIfNeeded("查询在线设备", executeLoadSessions);
  };

  const executeKick = async (ids?: string[], all = false, password?: string) => {
    setSessionsLoading(true);
    try {
      const res = await api.kickSessions({
        profile: selectedProfile || undefined,
        ids,
        all,
        confirm: all,
        password,
      });
      notify("info", `下线完成：成功 ${res.succeeded}，失败 ${res.failed}`);
      await executeLoadSessions(password);
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "踢下线失败");
    } finally {
      setSessionsLoading(false);
    }
  };

  const handleKickClick = (ids?: string[], all = false) => {
    const startKick = () =>
      runWithPromptIfNeeded(all ? "全部设备下线" : "下线指定设备", (pw) =>
        executeKick(ids, all, pw)
      );

    if (all) {
      setPendingConfirm({
        title: "确认全部下线？",
        description: "将向校园网自助服务发送指令，强制下线当前账号下的全部在线终端。",
        confirmLabel: "确认全部下线",
        destructive: true,
        run: async () => startKick(),
      });
      return;
    }
    startKick();
  };

  const ACCOUNT_CACHE_TTL_MS = 3 * 60 * 1000;

  const getAccountCacheKey = (kind: "summary" | "usage" | "bills" | "recharges", page: number) =>
    `${selectedProfile || "__default__"}:${kind}:${page}`;

  const executeLoadAccount = async (password?: string, forceRefresh = false) => {
    const cacheKey = getAccountCacheKey("summary", 1);
    if (!forceRefresh) {
      const cached = accountCacheRef.current.get(cacheKey);
      if (cached && cached.expiresAt > Date.now()) {
        setAccount(cached.data as AccountSummary);
        return;
      }
    }
    setAccountLoading(true);
    try {
      const res = await api.accountSummary(selectedProfile || undefined, password);
      accountCacheRef.current.set(cacheKey, {
        data: res,
        expiresAt: Date.now() + ACCOUNT_CACHE_TTL_MS,
      });
      setAccount(res);
      if (forceRefresh) notify("info", "账户信息已更新");
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "加载账户信息失败");
    } finally {
      setAccountLoading(false);
    }
  };

  const handleLoadAccountClick = (forceRefresh = true) => {
    runWithPromptIfNeeded("查询账户套餐与余额", (pw) => executeLoadAccount(pw, forceRefresh));
  };

  const loadAccountHistory = (
    kind: "usage" | "bills" | "recharges",
    page: number,
    forceRefresh = false
  ) => {
    const cacheKey = getAccountCacheKey(kind, page);
    if (!forceRefresh) {
      const cached = accountCacheRef.current.get(cacheKey);
      if (cached && cached.expiresAt > Date.now()) {
        if (kind === "usage") {
          setUsagePage(page);
          setUsageRecords(cached.data as UsageRecord[]);
        } else if (kind === "bills") {
          setBillsPage(page);
          setBillRecords(cached.data as BillRecord[]);
        } else {
          setRechargesPage(page);
          setRechargeRecords(cached.data as RechargeRecord[]);
        }
        return;
      }
    }
    const label = kind === "usage" ? "查询上网明细" : kind === "bills" ? "查询结算账单" : "查询缴费记录";
    runWithPromptIfNeeded(label, async (password) => {
      setAccountLoading(true);
      try {
        if (kind === "usage") {
          const res = await api.accountUsage(page, selectedProfile || undefined, password);
          const records = res.records ?? [];
          accountCacheRef.current.set(getAccountCacheKey("usage", res.page), {
            data: records,
            expiresAt: Date.now() + ACCOUNT_CACHE_TTL_MS,
          });
          setUsagePage(res.page);
          setUsageRecords(records);
        } else if (kind === "bills") {
          const res = await api.accountBills(page, selectedProfile || undefined, password);
          const records = res.records ?? [];
          accountCacheRef.current.set(getAccountCacheKey("bills", res.page), {
            data: records,
            expiresAt: Date.now() + ACCOUNT_CACHE_TTL_MS,
          });
          setBillsPage(res.page);
          setBillRecords(records);
        } else {
          const res = await api.accountRecharges(page, selectedProfile || undefined, password);
          const records = res.records ?? [];
          accountCacheRef.current.set(getAccountCacheKey("recharges", res.page), {
            data: records,
            expiresAt: Date.now() + ACCOUNT_CACHE_TTL_MS,
          });
          setRechargesPage(res.page);
          setRechargeRecords(records);
        }
      } catch (err) {
        notify("error", err instanceof Error ? err.message : `${label}失败`);
      } finally {
        setAccountLoading(false);
      }
    });
  };

  useEffect(() => {
    if (
      tab !== "account" ||
      !auth?.authenticated ||
      !currentProfile ||
      currentProfile.credential.provider === "prompt"
    ) {
      return;
    }
    void executeLoadAccount(undefined, false);
    if (accountSubTab === "usage") {
      loadAccountHistory("usage", usagePage, false);
    } else if (accountSubTab === "bills") {
      loadAccountHistory("bills", billsPage, false);
    } else {
      loadAccountHistory("recharges", rechargesPage, false);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tab, accountSubTab, selectedProfile, auth?.authenticated]);

  const handleNetworkLogout = async (bindIP: string) => {
    setLoggingOutBindIP(bindIP);
    try {
      const res = await api.logout(selectedProfile || undefined, bindIP);
      setScanResults((prev) =>
        prev.map((item) =>
          item.interface.ip === bindIP
            ? { ...item, status: res.status, error: undefined }
            : item
        )
      );
      if (status?.online_ip === bindIP) {
        setStatus(res.status);
        setStatusError("");
      }
      notify("info", `网卡 ${bindIP} 已下线 (${res.outcome})`);
    } catch (e) {
      notify("error", e instanceof Error ? e.message : `网卡 ${bindIP} 下线失败`);
    } finally {
      setLoggingOutBindIP(null);
    }
  };

  const loadNetworkInterfaces = async () => {
    setNetworkLoading(true);
    try {
      const res = await api.listInterfaces();
      setInterfaces(res.interfaces ?? []);
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "获取网卡列表失败");
    } finally {
      setNetworkLoading(false);
    }
  };

  const handleScanNetwork = useCallback(
    async (silent = false) => {
      setNetworkLoading(true);
      try {
        const res = await api.scanNetwork("all");
        setScanResults(res.results ?? []);
        setInterfaces((res.results ?? []).map((r) => r.interface));
        if (!silent) {
          notify("info", `已扫描 ${(res.results ?? []).length} 张本地网卡`);
        }
      } catch (err) {
        if (!silent) {
          notify("error", err instanceof Error ? err.message : "网卡扫描失败");
        }
      } finally {
        setNetworkLoading(false);
      }
    },
    [notify]
  );

  useEffect(() => {
    if (tab === "network" && !networkAutoScannedRef.current) {
      networkAutoScannedRef.current = true;
      void handleScanNetwork(true);
    }
  }, [tab, handleScanNetwork]);

  const handleCheckUpdate = async () => {
    setUpdateChecking(true);
    try {
      const result = await checkUIUpdate();
      if (result.kind === "error") {
        notify("error", `检查客户端更新失败：${result.detail}`);
      } else if (result.kind === "available") {
        notify("info", `客户端可更新至 ${result.version}`);
      } else if (result.kind === "no_release") {
        notify("info", "暂无客户端发布");
      } else {
        notify("info", "暂无可用的客户端更新");
      }
    } finally {
      setUpdateChecking(false);
    }
  };

  const handleApplySelfUpdate = async (targetVersion: string) => {
    try {
      const st = await api.applyUpdate(targetVersion);
      setSelfUpdate(st);
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "启动应用内更新失败");
    }
  };

  const handleOpenPath = async (target: "config_dir" | "config_file" | "state_file" | "log_dir") => {
    try {
      await api.openDesktopPath(target);
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "打开本地路径失败");
    }
  };

  const copyText = async (text: string, label: string) => {
    try {
      await navigator.clipboard.writeText(text);
      notify("info", `已复制${label}`);
    } catch {
      notify("error", `复制${label}失败，请检查剪贴板权限`);
    }
  };

  const handleExportBackup = async () => {
    try {
      const data = await api.exportBackup();
      const blob = new Blob([JSON.stringify(data, null, 2)], { type: "application/json" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `ipgw-meta-backup-${new Date().toISOString().slice(0, 10)}.json`;
      a.click();
      URL.revokeObjectURL(url);
      notify("info", "已导出无秘密配置备份（不含密码/Token）");
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "导出配置备份失败");
    }
  };

  const handleImportBackupFile = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    try {
      const raw = await file.text();
      const parsed = JSON.parse(raw) as ConfigBackup;
      const res = await api.restoreBackup(parsed);
      await loadCoreData();
      notify("info", `已恢复 ${res.profiles_restored} 个配置与 ${res.rules_restored} 条自动重连规则`);
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "导入配置备份失败");
    }
  };

  const handleChangeTrayMode = async (mode: TrayMode) => {
    setSavingTrayMode(true);
    try {
      setTrayMode(await api.setTrayMode(mode));
    } catch {
      notify("error", "保存托盘快控方式失败");
    } finally {
      setSavingTrayMode(false);
    }
  };

  const closeAdvancedSettings = () => {
    setAdvancedSettingsOpen(false);
    advancedSettingsTriggerRef.current?.focus();
  };

  const handleToggleLogRecording = async (enabled: boolean) => {
    try {
      const snap = await api.setLogRecording(enabled);
      setLogs(snap);
      notify("info", enabled ? "已开启磁盘日志记录（5 MB × 3 自动轮转）" : "已暂停磁盘日志记录");
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "切换日志记录状态失败");
    }
  };

  const handleChangeLogLevel = async (level: LogLevel) => {
    try {
      const snap = await api.setLogLevel(level);
      setLogs(snap);
      setPrefs((prev) => ({ ...prev, log_level: level }));
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "更新日志等级失败");
    }
  };

  const handleClearLogs = async () => {
    try {
      const snap = await api.clearLogs();
      setLogs(snap);
    } catch (err) {
      notify("error", err instanceof Error ? err.message : "清空日志失败");
    }
  };

  const isMainMiniMode = !isTrayRoute && Boolean(auth?.desktop_mode) && prefs.window_mode === "mini";
  const isMobileLayout = (!auth?.desktop_mode && mobileViewport) || isMobilePreview;
  const overlayOpen = qrOpen || smsOpen || oneTimeDialog !== null ||
    pendingPrompt !== null || pendingConfirm !== null || profileDialog.open ||
    ruleDialog.open || whatsNewOpen || advancedSettingsOpen || logoutMenuOpen;
  const handleMobileSwipe = useCallback((direction: MobileSwipeDirection) => {
    const next = neighboringMobileTab(tab, direction);
    if (!next) return;
    swipeEntryRef.current = { tab: next, direction };
    setTab(next);
  }, [tab]);
  useMobileTabSwipe({
    contentRef: mainScrollRef,
    enabled: isMobileLayout && !isTrayRoute && !isMainMiniMode && !overlayOpen &&
      Boolean(auth && (!auth.auth_required || auth.authenticated)),
    activeTab: tab,
    onSwipe: handleMobileSwipe,
  });

  // Auth Gate
  if (!auth) {
    return (
      <div className="min-h-screen flex items-center justify-center p-6 text-sm text-muted-foreground">
        {authError || "正在连接 IPGW-Meta…"}
      </div>
    );
  }

  if (auth.auth_required && !auth.authenticated) {
    return (
      <div className="min-h-screen flex items-center justify-center p-4">
        <Card className="w-full max-w-sm p-6 space-y-4">
          <div className="flex items-center gap-2.5">
            <div className="h-9 w-9 rounded-lg bg-primary text-primary-foreground flex items-center justify-center">
              <KeyRound className="h-4 w-4" />
            </div>
            <div>
              <h1 className="text-base font-semibold">IPGW-Meta WebUI</h1>
              <p className="text-xs text-muted-foreground">请输入 Admin Token 解锁控制面板</p>
            </div>
          </div>
          <form onSubmit={handleAuthSubmit} className="space-y-3">
            <Input
              type="password"
              placeholder="Admin Token (IPGW_WEB_TOKEN)"
              value={tokenInput}
              onChange={(e) => setTokenInput(e.target.value)}
              autoFocus
            />
            {authError && <p className="text-xs text-destructive">{authError}</p>}
            <Button type="submit" className="w-full justify-center">
              登录控制台
            </Button>
          </form>
        </Card>
      </div>
    );
  }

  const setDesktopMode = (mode: "full" | "mini") => {
    void api.windowAction("set_mode", undefined, { mode }).catch(() => {
      notify("error", "切换窗口模式失败");
    });
  };

  // Tray Compact Mode (/tray) & Desktop Main Window Mini Mode
  if (isTrayRoute || isMainMiniMode) {
    const canTearOff = isTrayRoute && Boolean(auth.desktop_mode);
    const useNativeTearOff = canTearOff && systemInfo?.os === "windows";
    return (
      <>
        <TrayView
          variant={isMainMiniMode ? "mini" : "popover"}
          status={status}
          profiles={profiles}
          selectedProfile={selectedProfile}
          onSelectProfile={setSelectedProfile}
          keepAlive={keepAlive}
          busy={busy}
          alwaysOnTop={Boolean(prefs.mini_always_on_top)}
          onToggleAlwaysOnTop={(enabled) => {
            void api.windowAction("set_always_on_top", undefined, { enabled }).catch(() => {
              notify("error", "更新窗口置顶设置失败");
            });
          }}
          onStartDrag={isMainMiniMode ? () => void api.windowAction("drag") : undefined}
          onDetachDrag={
            useNativeTearOff
              ? (anchorX, anchorY) => {
                  void api.windowAction("tray_drag", undefined, { anchor_x: anchorX, anchor_y: anchorY }).catch(() => {
                    notify("error", "拖离快控面板失败");
                  });
                }
              : undefined
          }
          onDetachDrop={
            canTearOff
              ? (dx, dy) => {
                  void api.windowAction("tray_drop", undefined, { dx, dy }).catch(() => {
                    notify("error", "拖离快控面板失败");
                  });
                }
              : undefined
          }
          onExpandFull={
            auth.desktop_mode
              ? () => {
                  if (isMainMiniMode) {
                    setDesktopMode("full");
                  } else {
                    void api.windowAction("tray_expand").catch(() => notify("error", "打开完整面板失败"));
                  }
                }
              : undefined
          }
          onCloseWindow={isMainMiniMode ? () => void api.windowAction("close") : undefined}
          onRefresh={() => void refreshStatus()}
          onLogin={() => handleLoginClick("password")}
          onQRLogin={() => handleLoginClick("qr")}
          onLogout={() => {
            if (isMainMiniMode) {
              requestLogoutWithConfirm(undefined, "默认路由");
            } else {
              void executeLogoutTarget(undefined, "默认路由");
            }
          }}
          onToggleKeepAlive={(enabled) => void handleToggleKeepAlive(enabled)}
        />
        <QrModal
          open={qrOpen}
          provider={qrProvider}
          targetUsername={qrMode === "login" ? qrTargetUser || currentProfile?.username : undefined}
          onChangeProvider={handleChangeQRProvider}
          onRefreshQR={handleRefreshQR}
          status={qrStatus}
          prompt={qrPrompt}
          onCancel={() => {
            void api.cancelQR();
            setQrPrompt(null);
            setQrStatus(null);
            setQrOpen(false);
          }}
          onClose={() => setQrOpen(false)}
        />
        <PasswordPromptDialog
          open={Boolean(pendingPrompt)}
          profileName={currentProfile?.name ?? selectedProfile}
          username={currentProfile?.username}
          purpose={pendingPrompt?.purpose ?? ""}
          onCancel={() => setPendingPrompt(null)}
          onSubmit={(pw) => {
            const action = pendingPrompt;
            setPendingPrompt(null);
            if (action) void action.run(pw);
          }}
        />
        <ProfileEditDialog
        open={profileDialog.open}
        profile={profileDialog.editing}
        interfaces={interfaces}
        runtimeMode={systemInfo?.runtime_mode}
        secureTransport={Boolean(auth.secure_credential_transport)}
        busy={busy}
        onSave={handleSaveProfileDialog}
        onCancel={() => setProfileDialog({ open: false, editing: null })}
      />

      <KeepAliveRuleDialog
        open={ruleDialog.open}
        editingRule={ruleDialog.editing}
        interfaces={interfaces}
        profileOptions={profileSelectOptions}
        defaultProfile={selectedProfile}
        busy={busy}
        onSave={handleSaveKeepAliveRule}
        onCancel={() => setRuleDialog({ open: false, editing: null })}
      />

      <OneTimeLoginDialog
        open={oneTimeDialog !== null}
        mode={oneTimeDialog?.mode ?? "password"}
        bindIP={oneTimeDialog?.bindIP}
        interfaces={interfaces}
        allowModeSwitch={oneTimeDialog?.allowModeSwitch}
        canSaveSecret={Boolean(auth.secure_credential_transport)}
        defaultUsername={
          currentProfile?.username || localStorage.getItem("ipgw_last_username") || status?.username || ""
        }
        onSubmit={(payload) => void handleOneTimeSubmit(payload)}
        onCancel={() => setOneTimeDialog(null)}
      />

      <ConfirmDialog
        open={Boolean(pendingConfirm)}
        title={pendingConfirm?.title ?? ""}
        description={pendingConfirm?.description ?? ""}
        confirmLabel={pendingConfirm?.confirmLabel}
        destructive={pendingConfirm?.destructive}
        dontAskAgainLabel={pendingConfirm?.dontAskAgainLabel}
        onCancel={() => setPendingConfirm(null)}
        onConfirm={(dontAskAgain) => {
          const action = pendingConfirm;
          setPendingConfirm(null);
          if (action) void action.run(dontAskAgain);
        }}
      />

      <ToastBanner toast={toast} onClose={() => setToast(null)} />
      </>
    );
  }

  const online = status?.session === "online";
  const kaTone =
    keepAlive?.state === "online"
      ? "success"
      : keepAlive?.state?.startsWith("paused_")
      ? "danger"
      : keepAlive?.enabled_count
      ? "warning"
      : "neutral";

  const navGroups: { key: TabKey; label: string; icon: React.ReactNode }[][] = [
    [
      { key: "overview", label: "首页", icon: <Wifi className="h-4 w-4" /> },
      { key: "sessions", label: "在线设备", icon: <Laptop className="h-4 w-4" /> },
      { key: "account", label: "套餐与账单", icon: <Wallet className="h-4 w-4" /> },
    ],
    [
      { key: "profiles", label: "账号配置", icon: <Users className="h-4 w-4" /> },
      { key: "network", label: "网络网卡", icon: <Network className="h-4 w-4" /> },
      { key: "reconnect", label: "自动重连", icon: <ShieldCheck className="h-4 w-4" /> },
    ],
    [
      { key: "logs", label: "日志", icon: <ScrollText className="h-4 w-4" /> },
      { key: "settings", label: "设置与安全", icon: <Settings className="h-4 w-4" /> },
    ],
  ];

  const isCompactSidebar = sidebarCollapsed || narrowViewport;
  const isBetaVersion = /beta/i.test(auth.version || "");
  const availableUpdate = updateCheck?.kind === "available" ? updateCheck.version : "";
  const uiReleaseURL = updateCheck && "releaseURL" in updateCheck ? updateCheck.releaseURL : "";

  const handleSelectMobileGroup = (groupKey: MobileGroupKey) => {
    const currentGroup = groupForTab(tab);
    const groupDef = MOBILE_NAV_GROUPS.find((g) => g.key === groupKey);
    if (!groupDef) return;
    if (currentGroup === groupKey) {
      selectTab(groupDef.tabs[0].key);
    } else {
      selectTab(groupLastTabRef.current[groupKey] || groupDef.tabs[0].key);
    }
  };

  // Desktop Settings and mobile About share the version and update card.
  const versionUpdateCard = (
    <Card className="@container p-5 space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="space-y-0.5 min-w-0">
          <div className="flex items-center gap-2">
            <Download className="h-4 w-4 text-muted-foreground shrink-0" />
            <h2 className="text-sm font-semibold">版本与安全更新</h2>
          </div>
          <p className="text-xs text-muted-foreground">
            内置协议内核随客户端一起发布。
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button size="sm" variant="outline" onClick={() => void handleOpenChangelog()}>
            <Sparkles className="h-3.5 w-3.5" />
            查看更新日志
          </Button>
          <Button size="sm" variant="outline" onClick={() => void handleCheckUpdate()} disabled={updateChecking}>
            <RefreshCw className={`h-3.5 w-3.5 ${updateChecking ? "animate-spin" : ""}`} />
            检查更新
          </Button>
        </div>
      </div>

      <div className="divide-y divide-border rounded-lg border border-border bg-muted/30 text-xs">
        <div className="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5">
          <div className="flex flex-wrap items-center gap-2 min-w-0">
            <span className="font-medium">客户端界面 ({auth.desktop_mode ? "Desktop GUI" : "WebUI"})</span>
            <span className="font-mono text-muted-foreground">{auth.version}</span>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {updateCheck?.kind === "error" ? (
              <Badge tone="danger">检查失败</Badge>
            ) : availableUpdate ? (
              <span title={`可更新至 ${availableUpdate}`}>
                <Badge tone="warning">
                  可更新<span className="hidden @[420px]:inline">至 {availableUpdate}</span>
                </Badge>
              </span>
            ) : updateCheck?.kind === "no_update" ? (
              <span title={`最新发布 ${updateCheck.version}`}>
                <Badge tone="success">无可用更新</Badge>
              </span>
            ) : updateCheck?.kind === "no_release" ? (
              <Badge>暂无发布</Badge>
            ) : null}
            {availableUpdate &&
              systemInfo?.can_self_update === true &&
              systemInfo.update_method === "in_place" && (
                <Button
                  size="sm"
                  disabled={
                    selfUpdate !== null &&
                    ["downloading", "verifying", "applying", "restarting"].includes(selfUpdate.state)
                  }
                  onClick={() => void handleApplySelfUpdate(availableUpdate)}
                >
                  <Download className="h-3.5 w-3.5" />
                  {selfUpdate &&
                  ["downloading", "verifying", "applying", "restarting"].includes(selfUpdate.state)
                    ? "更新中…"
                    : "立即更新并重启"}
                </Button>
              )}
            {uiReleaseURL && (
              <a
                href={uiReleaseURL}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-0.5 font-medium text-foreground hover:underline whitespace-nowrap shrink-0"
              >
                Release
                <ArrowUpRight className="h-3.5 w-3.5" />
              </a>
            )}
          </div>
        </div>

        {updateCheck?.kind === "error" && (
          <div role="status" className="px-3.5 py-2.5 break-words text-destructive">
            {updateCheck.detail}
          </div>
        )}

        {selfUpdate && selfUpdate.state !== "idle" && (
          <div className="px-3.5 py-2.5 space-y-1.5 bg-muted/40">
            <div className="flex items-center justify-between text-[11px]">
              <span className={selfUpdate.state === "error" ? "text-destructive" : "text-foreground"}>
                {selfUpdate.error ? `更新失败：${selfUpdate.error}` : selfUpdate.message}
              </span>
              <span className="font-mono text-muted-foreground">{selfUpdate.progress_percent}%</span>
            </div>
            <div className="h-1.5 w-full rounded-full bg-muted overflow-hidden">
              <div
                className={`h-full transition-all duration-200 ${
                  selfUpdate.state === "error" ? "bg-destructive" : "bg-emerald-500"
                }`}
                style={{ width: `${Math.min(100, Math.max(0, selfUpdate.progress_percent))}%` }}
              />
            </div>
          </div>
        )}

        {availableUpdate && systemInfo && systemInfo.can_self_update === false && (
          <div className="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 text-[11px] text-muted-foreground bg-muted/20">
            {systemInfo.update_method === "docker" ? (
              <>
                <span>
                  容器模式不支持应用内直接替换二进制，请执行{" "}
                  <span className="font-mono text-foreground">docker compose pull &amp;&amp; docker compose up -d</span>{" "}
                  完成升级。
                </span>
                <Button
                  size="sm"
                  variant="outline"
                  className="h-7 px-2.5 text-[11px]"
                  onClick={() =>
                    void copyText("docker compose pull && docker compose up -d", "Docker 升级命令")
                  }
                >
                  <Copy className="h-3 w-3" />
                  复制命令
                </Button>
              </>
            ) : systemInfo.update_method === "deb" ? (
              <>
                <span>
                  当前通过 Debian / Ubuntu 系统包（位于{" "}
                  <span className="font-mono text-foreground">{systemInfo.install_dir || "/usr/bin"}</span>
                  ）安装，请运行一键安装脚本或下载新版 `.deb` 由 `apt` 升级。
                </span>
                <Button
                  size="sm"
                  variant="outline"
                  className="h-7 px-2.5 text-[11px]"
                  onClick={() =>
                    void copyText(
                      "curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash",
                      "Linux 升级命令"
                    )
                  }
                >
                  <Copy className="h-3 w-3" />
                  复制升级命令
                </Button>
              </>
            ) : systemInfo.update_method === "rpm" ? (
              <span>
                当前通过 RPM 系统包（位于{" "}
                <span className="font-mono text-foreground">{systemInfo.install_dir || "/usr/bin"}</span>
                ）安装，请通过右侧 Release 页面下载新版包并使用系统包管理器（如 `dnf` / `rpm`）升级。
              </span>
            ) : (
              <span>
                {systemInfo.self_update_disabled_reason === "install_dir_not_writable"
                  ? `当前安装目录（${systemInfo.install_dir || "系统目录"}）不可写，普通用户无法应用内就地替换；请使用安装脚本、管理员权限或右侧 Release 页面手动升级。`
                  : "当前运行平台不支持应用内自动替换，请通过右侧 Release 页面下载新版本手动升级。"}
              </span>
            )}
          </div>
        )}

        <div className="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5">
          <div className="flex flex-wrap items-center gap-2 min-w-0">
            <span className="font-medium">内置协议内核</span>
            <span className="font-mono text-muted-foreground">{auth.core_version || "—"}</span>
            {auth.source_build && (
              <Badge>
                源码构建{auth.build_revision && <span className="ml-1 font-mono">{auth.build_revision}</span>}
              </Badge>
            )}
          </div>
        </div>
      </div>
    </Card>
  );

  const toggleSidebar = () => {
    setSidebarCollapsed((prev) => {
      const next = !prev;
      localStorage.setItem("ipgw_sidebar_collapsed", next ? "1" : "0");
      return next;
    });
  };

  const handleTopBarMouseDown = (e: React.MouseEvent) => {
    if (!auth.desktop_mode || e.button !== 0) return;
    if ((e.target as HTMLElement).closest("button, a, input, select")) return;
    void api.windowAction("drag");
  };

  const handleResizeMouseDown =
    (edge: "n" | "s" | "e" | "w" | "ne" | "nw" | "se" | "sw") =>
    (e: React.MouseEvent) => {
      if (!auth.desktop_mode || e.button !== 0) return;
      e.preventDefault();
      void api.windowAction("resize", edge);
    };

  return (
    <div className={`h-[100dvh] w-screen overflow-hidden flex relative ${isMobileLayout ? "flex-col" : "flex-row"}`}>
      {/* Native 8-directional resize handles for frameless desktop window */}
      {auth.desktop_mode && (
        <>
          <div onMouseDown={handleResizeMouseDown("n")} className="fixed top-0 left-2 right-2 h-1.5 z-40 cursor-ns-resize" />
          <div onMouseDown={handleResizeMouseDown("s")} className="fixed bottom-0 left-2 right-2 h-1.5 z-40 cursor-ns-resize" />
          <div onMouseDown={handleResizeMouseDown("w")} className="fixed left-0 top-2 bottom-2 w-1.5 z-40 cursor-ew-resize" />
          <div onMouseDown={handleResizeMouseDown("e")} className="fixed right-0 top-2 bottom-2 w-1.5 z-40 cursor-ew-resize" />
          <div onMouseDown={handleResizeMouseDown("nw")} className="fixed top-0 left-0 h-3 w-3 z-50 cursor-nwse-resize" />
          <div onMouseDown={handleResizeMouseDown("ne")} className="fixed top-0 right-0 h-3 w-3 z-50 cursor-nesw-resize" />
          <div onMouseDown={handleResizeMouseDown("sw")} className="fixed bottom-0 left-0 h-3 w-3 z-50 cursor-nesw-resize" />
          <div onMouseDown={handleResizeMouseDown("se")} className="fixed bottom-0 right-0 h-3 w-3 z-50 cursor-nwse-resize" />
        </>
      )}

      {/* Mobile Top Bar (WebUI < 640px or ?preview=mobile; never shown in Desktop GUI) */}
      {isMobileLayout && (
        <MobileTopBar
          activeTab={tab}
          onSelectTab={selectTab}
          hasUpdate={Boolean(availableUpdate)}
        />
      )}

      {/* Permanent Left Sidebar (Desktop GUI & WebUI >= 640px) */}
      {!isMobileLayout && (
      <aside
        className={`h-full shrink-0 border-r border-border bg-card/70 p-2.5 flex flex-col justify-between gap-2 transition-[width] duration-150 ${
          isCompactSidebar ? "w-16" : "w-56"
        }`}
      >
        <div className="flex flex-col gap-2 w-full min-h-0 overflow-y-auto">
          <div
            onMouseDown={handleTopBarMouseDown}
            onDoubleClick={() => auth.desktop_mode && void api.windowAction("maximize")}
            className={`flex items-center px-1.5 py-2 select-none shrink-0 ${
              isCompactSidebar ? "justify-center" : "justify-between"
            }`}
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <img
                src="/logo.png"
                alt="IPGW-Meta"
                className="h-6 w-6 shrink-0 object-contain"
              />
              {!isCompactSidebar && (
                <span className="font-semibold text-sm tracking-tight truncate">IPGW-Meta</span>
              )}
            </div>
            {!isCompactSidebar && isBetaVersion && (
              <span className="rounded bg-amber-500/15 px-1.5 py-0.5 text-[10px] font-semibold tracking-wide text-amber-600 dark:text-amber-400 shrink-0">
                BETA
              </span>
            )}
          </div>

          <nav className="flex flex-col">
            {navGroups.map((group, groupIdx) => (
              <React.Fragment key={groupIdx}>
                {groupIdx > 0 && (
                  <div
                    role="separator"
                    className={
                      isCompactSidebar
                        ? "mx-auto my-2 w-6 border-t border-border/60"
                        : "mx-2 my-2 border-t border-border/60"
                    }
                  />
                )}
                <div className="flex flex-col gap-1">
                  {group.map((item) => (
                    <button
                      key={item.key}
                      type="button"
                      title={item.label}
                      onClick={() => selectTab(item.key)}
                      className={`relative flex items-center rounded-lg py-2 text-xs font-medium transition-colors whitespace-nowrap cursor-pointer ${
                        isCompactSidebar ? "justify-center px-2" : "gap-2.5 px-3"
                      } ${
                        tab === item.key
                          ? "bg-primary text-primary-foreground"
                          : "text-muted-foreground hover:bg-muted hover:text-foreground"
                      }`}
                    >
                      {item.icon}
                      {!isCompactSidebar && <span>{item.label}</span>}
                      {item.key === "settings" && availableUpdate && (
                        <span
                          className={`h-2 w-2 rounded-full bg-amber-500 ${
                            isCompactSidebar ? "absolute top-1.5 right-2" : "ml-auto"
                          }`}
                          title={`可更新至 ${availableUpdate}`}
                        />
                      )}
                    </button>
                  ))}
                </div>
              </React.Fragment>
            ))}
          </nav>
        </div>

        <div
          className={`flex items-center border-t border-border pt-3 px-0.5 shrink-0 ${
            isCompactSidebar ? "justify-center" : "justify-end"
          }`}
        >
          <div className="flex items-center gap-1">
            {!narrowViewport && (
              <Button
                variant="ghost"
                size="icon"
                onClick={toggleSidebar}
                title={sidebarCollapsed ? "展开侧边栏" : "折叠侧边栏"}
              >
                {sidebarCollapsed ? (
                  <PanelLeftOpen className="h-3.5 w-3.5" />
                ) : (
                  <PanelLeftClose className="h-3.5 w-3.5" />
                )}
              </Button>
            )}
          </div>
        </div>
      </aside>
      )}

      {/* Main Column (independent viewport-locked scroll container; outer window has no scrollbar) */}
      <div className="flex-1 h-full flex flex-col min-w-0 overflow-hidden">
        {auth.desktop_mode && (
          <header
            onMouseDown={handleTopBarMouseDown}
            onDoubleClick={() => void api.windowAction("maximize")}
            className="h-9 shrink-0 flex items-center justify-end pl-2 pr-0 select-none"
          >
            <div className="flex items-stretch h-full">
              <button
                type="button"
                onClick={() => setDesktopMode("mini")}
                title="切换 Mini 模式"
                className="flex h-full w-11 items-center justify-center text-muted-foreground hover:bg-muted hover:text-foreground transition-colors cursor-pointer"
              >
                <Minimize2 className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                onClick={() => void api.windowAction("minimize")}
                title="最小化"
                className="flex h-full w-11 items-center justify-center text-muted-foreground hover:bg-muted hover:text-foreground transition-colors cursor-pointer"
              >
                <Minus className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                onClick={() => void api.windowAction("maximize")}
                title="最大化 / 还原"
                className="flex h-full w-11 items-center justify-center text-muted-foreground hover:bg-muted hover:text-foreground transition-colors cursor-pointer"
              >
                <Square className="h-3 w-3" />
              </button>
              <button
                type="button"
                onClick={() => void api.windowAction("close")}
                title={prefs.close_to_tray ? "隐藏到托盘" : "退出应用"}
                className="flex h-full w-11 items-center justify-center text-muted-foreground hover:bg-destructive hover:text-destructive-foreground transition-colors cursor-pointer"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
          </header>
        )}

        <main
          ref={mainScrollRef}
          className={`flex-1 overflow-y-auto ${
            isMobileLayout
              ? "px-3 pt-[calc(4.25rem+env(safe-area-inset-top,0px))] pb-28"
              : `px-5 md:px-6 pb-6 ${auth.desktop_mode ? "pt-1" : "pt-5"}`
          }`}
        >
        <div ref={mainTabContentRef} className="max-w-5xl w-full mx-auto space-y-5">
        {tab === "overview" && (
          <div className="space-y-4">
            {/* Hero Status Card */}
            <Card className="@container p-5 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="space-y-1">
                  <div className="flex items-center gap-2">
                    <h2 className="text-base font-semibold">校园网连接状态</h2>
                    <Badge
                      tone={
                        online
                          ? "success"
                          : statusError
                          ? "danger"
                          : status?.network === "unreachable" && status?.local_network !== "none"
                          ? "warning"
                          : "neutral"
                      }
                    >
                      {online
                        ? "已在线"
                        : status?.session === "offline"
                        ? "离线"
                        : status?.network === "unreachable" && status?.local_network === "none"
                        ? "无网络连接"
                        : status?.network === "unreachable"
                        ? "网关不可达"
                        : statusError
                        ? "探测异常"
                        : "未知"}
                    </Badge>
                  </div>
                  <p className="text-xs text-muted-foreground">
                    {status?.network === "unreachable" && status?.local_network === "none"
                      ? "未检测到可用本地网络连接，请检查 Wi-Fi 或网线"
                      : status?.network === "unreachable"
                      ? "当前网络无法访问校园网认证网关（可能处于非校园网环境）"
                      : "实时同步校园网网关在线状态"}
                  </p>
                </div>
                <Button variant="outline" size="sm" onClick={() => void refreshStatus()} disabled={busy}>
                  <RefreshCw className={`h-3.5 w-3.5 ${busy ? "animate-spin" : ""}`} />
                  刷新状态
                </Button>
              </div>

              {statusError && (
                <div className="flex items-start gap-2 rounded-lg border border-amber-500/35 bg-amber-500/10 px-3 py-2 text-xs text-amber-700 dark:text-amber-300">
                  <AlertTriangle className="h-4 w-4 shrink-0 mt-0.5" />
                  <span>{statusError}</span>
                </div>
              )}

              <div className="grid grid-cols-2 @[560px]:grid-cols-4 gap-3">
                <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                  <div className="text-[11px] text-muted-foreground">当前账号</div>
                  <div className="mt-1 text-sm font-semibold font-mono tabular-nums truncate">
                    {status?.username || "--"}
                  </div>
                </div>
                <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                  <div className="text-[11px] text-muted-foreground">在线 IPv4</div>
                  <div
                    className="mt-1 text-sm font-semibold font-mono tabular-nums truncate"
                    title={status?.online_ip || undefined}
                  >
                    {status?.online_ip || "--"}
                  </div>
                </div>
                <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                  <div className="text-[11px] text-muted-foreground">已用流量</div>
                  <div className="mt-1 text-sm font-semibold tabular-nums truncate">
                    {online ? (
                      status?.summary ? (
                        formatBytes(status.summary.traffic_bytes)
                      ) : account ? (
                        formatBytes(account.package.used_traffic_bytes)
                      ) : (
                        <button
                          type="button"
                          onClick={() => handleLoadAccountClick(true)}
                          disabled={accountLoading}
                          className="text-xs font-medium text-emerald-600 dark:text-emerald-400 hover:underline cursor-pointer disabled:opacity-50"
                        >
                          {accountLoading ? "拉取中…" : "从自助服务拉取"}
                        </button>
                      )
                    ) : (
                      "--"
                    )}
                  </div>
                </div>
                <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                  <div className="text-[11px] text-muted-foreground">余额 / 时长</div>
                  <div className="mt-1 text-sm font-semibold tabular-nums truncate">
                    {online ? (
                      status?.summary?.balance ? (
                        formatMoney(status.summary.balance)
                      ) : account?.package.balance ? (
                        formatMoney(account.package.balance)
                      ) : status?.summary ? (
                        formatDuration(status.summary.duration_seconds)
                      ) : account ? (
                        formatDuration(account.package.used_duration_seconds)
                      ) : (
                        <button
                          type="button"
                          onClick={() => handleLoadAccountClick(true)}
                          disabled={accountLoading}
                          className="text-xs font-medium text-emerald-600 dark:text-emerald-400 hover:underline cursor-pointer disabled:opacity-50"
                        >
                          {accountLoading ? "拉取中…" : "从自助服务拉取"}
                        </button>
                      )
                    ) : (
                      "--"
                    )}
                  </div>
                </div>
              </div>

              <div className="space-y-3 pt-3 border-t border-border">
                {/* Primary Row: Mobile stacks full-width Select + 2-col actions; Desktop keeps single adaptive row */}
                <div className={isMobileLayout ? "space-y-2" : "flex items-center gap-2 min-w-0"}>
                  <div className={isMobileLayout ? "flex items-center gap-2" : "contents"}>
                    <span className={`text-xs text-muted-foreground shrink-0 ${isMobileLayout ? "" : "hidden @[430px]:inline"}`}>
                      目标配置
                    </span>
                    <Select
                      value={selectedProfile}
                      onValueChange={(val) => {
                        setSelectedProfile(val);
                        void refreshStatus(val);
                      }}
                      options={profileSelectOptions}
                      placeholder="请先配置 Profile"
                      disabled={profiles.length === 0}
                      className="h-8 flex-1 min-w-32"
                    />
                  </div>
                  <div className={isMobileLayout ? "grid grid-cols-2 gap-2" : "contents"}>
                    <Button
                      size="sm"
                      className={isMobileLayout ? "w-full justify-center" : undefined}
                      onClick={() => handleLoginClick("password")}
                      disabled={busy}
                    >
                      <LogIn className="h-3.5 w-3.5 shrink-0" />
                      {currentProfile?.credential.provider === "prompt" ? (
                        "输入密码登录"
                      ) : isMobileLayout ? (
                        "托管登录"
                      ) : (
                        <span>
                          <span className="hidden @[520px]:inline">托管</span>登录
                        </span>
                      )}
                    </Button>
                    <div className={`relative ${isMobileLayout ? "w-full" : "shrink-0"}`} ref={logoutMenuRef}>
                      <Button
                        size="sm"
                        variant="secondary"
                        className={isMobileLayout ? "w-full justify-center" : undefined}
                        onClick={() => setLogoutMenuOpen((prev) => !prev)}
                        disabled={busy}
                        aria-expanded={logoutMenuOpen}
                        aria-haspopup="menu"
                      >
                        <LogOut className="h-3.5 w-3.5 shrink-0" />
                        注销
                        <ChevronDown className="h-3.5 w-3.5 opacity-75 shrink-0" />
                      </Button>
                      {logoutMenuOpen && (
                        <div
                          role="menu"
                          className="absolute right-0 mt-1.5 z-40 min-w-56 max-h-72 overflow-y-auto rounded-xl border border-border bg-popover p-1 text-popover-foreground shadow-lg"
                        >
                          <button
                            type="button"
                            role="menuitem"
                            onClick={() => requestLogoutWithConfirm(undefined, "默认路由")}
                            className="flex w-full flex-col items-start rounded-lg px-3 py-2 text-left text-xs transition-colors hover:bg-muted cursor-pointer"
                          >
                            <span className="font-medium">注销 · 默认路由</span>
                            <span className="text-[10px] text-muted-foreground">系统默认出站路由</span>
                          </button>
                          {interfaces.length > 0 && (
                            <div className="my-1 border-t border-border/60" />
                          )}
                          {interfaces.map((iface) => (
                            <button
                              key={`${iface.index}-${iface.ip}`}
                              type="button"
                              role="menuitem"
                              onClick={() =>
                                requestLogoutWithConfirm(iface.ip, `${iface.name} (${iface.ip})`)
                              }
                              className="flex w-full flex-col items-start rounded-lg px-3 py-2 text-left text-xs transition-colors hover:bg-muted cursor-pointer"
                            >
                              <span className="font-medium truncate max-w-full">
                                注销 · {iface.name}
                              </span>
                              <span className="font-mono text-[10px] text-muted-foreground">
                                {iface.ip}
                              </span>
                            </button>
                          ))}
                          <div className="my-1 border-t border-border/60" />
                          <button
                            type="button"
                            role="menuitem"
                            onClick={() => requestLogoutAllWithConfirm()}
                            className="flex w-full flex-col items-start rounded-lg px-3 py-2 text-left text-xs transition-colors hover:bg-destructive/10 text-destructive cursor-pointer"
                          >
                            <span className="font-medium">全部注销</span>
                            <span className="text-[10px] opacity-80">逐一注销本机全部 IPv4 网卡</span>
                          </button>
                        </div>
                      )}
                    </div>
                  </div>
                  {!isMobileLayout && (
                    <Button
                      size="sm"
                      variant="outline"
                      className="hidden @[600px]:inline-flex"
                      onClick={() => requestLogoutAllWithConfirm()}
                      disabled={busy}
                      title="逐一注销本机全部 IPv4 网卡的校园网会话"
                    >
                      <LogOut className="h-3.5 w-3.5 shrink-0" />
                      全部注销
                    </Button>
                  )}
                </div>

                {/* Secondary Row: 2x2 grid on mobile; single-line bar on desktop */}
                <div
                  className={
                    isMobileLayout
                      ? "space-y-2 rounded-lg bg-muted/40 p-2.5"
                      : "flex items-center gap-2 rounded-lg bg-muted/40 px-3 py-2 min-w-0"
                  }
                >
                  <span
                    className={
                      isMobileLayout
                        ? "block text-xs font-medium text-muted-foreground px-0.5"
                        : "text-xs font-medium text-muted-foreground shrink-0 pr-1 hidden @[460px]:inline"
                    }
                  >
                    临时登录
                  </span>
                  <div
                    className={
                      isMobileLayout
                        ? "grid grid-cols-2 gap-2"
                        : "flex items-center gap-2 flex-1 min-w-0"
                    }
                  >
                    <Button
                      size="sm"
                      variant="ghost"
                      className={`${
                        isMobileLayout ? "w-full" : "flex-1 @[540px]:flex-none px-2.5 @[540px]:px-3"
                      } justify-center bg-background/70 border border-border/60 hover:bg-background`}
                      onClick={() => setOneTimeDialog({ mode: "password", allowModeSwitch: true })}
                      disabled={busy}
                    >
                      <LogIn className="h-3.5 w-3.5 shrink-0" />
                      账号密码
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      className={`${
                        isMobileLayout ? "w-full" : "flex-1 @[540px]:flex-none px-2.5 @[540px]:px-3"
                      } justify-center bg-background/70 border border-border/60 hover:bg-background`}
                      onClick={() => setOneTimeDialog({ mode: "key", allowModeSwitch: true })}
                      disabled={busy}
                    >
                      <KeyRound className="h-3.5 w-3.5 shrink-0" />
                      Key 登录
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      className={`${
                        isMobileLayout ? "w-full" : "flex-1 @[540px]:flex-none px-2.5 @[540px]:px-3"
                      } justify-center bg-background/70 border border-border/60 hover:bg-background`}
                      onClick={() => setOneTimeDialog({ mode: "qr", allowModeSwitch: true })}
                      disabled={busy}
                    >
                      <QrCode className="h-3.5 w-3.5 shrink-0" />
                      扫码登录
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      className={`${
                        isMobileLayout ? "w-full" : "flex-1 @[540px]:flex-none px-2.5 @[540px]:px-3"
                      } justify-center bg-background/70 border border-border/60 hover:bg-background`}
                      onClick={() => setOneTimeDialog({ mode: "sms", allowModeSwitch: true })}
                      disabled={busy}
                    >
                      <MessageSquareText className="h-3.5 w-3.5 shrink-0" />
                      短信登录
                    </Button>
                  </div>
                </div>
              </div>
            </Card>

            {/* Auto-Reconnect & Activity Grid (fixed equal height h-64) */}
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
              <Card className="@container p-5 h-64 flex flex-col gap-3">
                <div className="flex flex-wrap items-center justify-between gap-2 shrink-0 min-w-0">
                  <div className="flex items-center gap-2 min-w-0">
                    <ShieldCheck className="h-4 w-4 text-emerald-500 shrink-0" />
                    <h3 className="text-sm font-semibold whitespace-nowrap shrink-0">自动重连</h3>
                    <Badge tone={kaTone} className="whitespace-nowrap shrink-0 tabular-nums">
                      {keepAlive && keepAlive.enabled_count > 0
                        ? `在线 ${keepAlive.online_count}/${keepAlive.enabled_count} · 暂停 ${keepAlive.alert_count}`
                        : "已关闭"}
                    </Badge>
                  </div>
                  <div className="flex items-center gap-1 shrink-0">
                    <Button
                      size="sm"
                      variant="ghost"
                      className="whitespace-nowrap px-2"
                      onClick={() => selectTab("reconnect")}
                    >
                      管理规则
                    </Button>
                    <Button
                      size="sm"
                      variant="outline"
                      className="whitespace-nowrap px-2"
                      title="全部检查并重连"
                      aria-label="全部检查并重连"
                      disabled={!keepAlive?.enabled_count || busy || triggeringRule !== null}
                      onClick={() => requestCheck()}
                    >
                      <RefreshCw className={`h-3.5 w-3.5 shrink-0 ${triggeringRule === "__all__" ? "animate-spin" : ""}`} />
                      <span className="hidden @[420px]:inline">全部检查并重连</span>
                    </Button>
                  </div>
                </div>

                <div className="flex-1 overflow-y-auto space-y-1.5 pr-1 text-xs">
                  {!keepAlive || keepAlive.rules.length === 0 ? (
                    <p className="text-muted-foreground py-4 text-center">
                      暂无自动重连规则，点击右上角「管理规则」添加
                    </p>
                  ) : (
                    keepAlive.rules.map((item) => {
                      const dotColor = !item.rule.enabled
                        ? "bg-zinc-400"
                        : item.state === "online"
                        ? "bg-emerald-500"
                        : paused(item)
                        ? "bg-amber-500"
                        : "bg-sky-500 animate-pulse";
                      return (
                        <div
                          key={item.rule.id}
                          className="flex items-center justify-between gap-2 rounded-lg bg-muted/40 px-3 py-2.5"
                        >
                          <button className="flex items-center gap-2.5 min-w-0 flex-1 text-left hover:underline"
                            onClick={() => openRule(item.rule.id)} title="查看规则与恢复指引">
                            <span className={`h-2 w-2 rounded-full shrink-0 ${dotColor}`} />
                            <div className="min-w-0 space-y-0.5">
                              <div className="text-sm font-semibold leading-snug truncate">
                                {item.rule.name || item.rule.bind_ip || "默认网卡"}
                                {item.rule.bind_ip && (
                                  <span className="ml-1.5 font-mono text-xs font-normal text-muted-foreground tabular-nums">
                                    {item.rule.bind_ip}
                                  </span>
                                )}
                              </div>
                              <div className="text-xs text-muted-foreground truncate">
                                {item.rule.profile || "默认配置"} · {ruleTitle(item)}
                              </div>
                            </div>
                            <ChevronRight className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                          </button>
                          <Switch
                            checked={item.rule.enabled}
                            onCheckedChange={(v) => void handleToggleRule(item.rule, v)}
                            ariaLabel={`切换 ${item.rule.name || item.rule.id} 自动重连`}
                          />
                        </div>
                      );
                    })
                  )}
                </div>
              </Card>

              <Card className="p-5 h-64 flex flex-col gap-3">
                <div className="flex items-center gap-2 shrink-0">
                  <Activity className="h-4 w-4 text-muted-foreground" />
                  <h3 className="text-sm font-semibold">最近活动</h3>
                </div>
                <div className="flex-1 overflow-y-auto space-y-1.5 pr-1 text-xs">
                  {activities.length === 0 ? (
                    <p className="text-muted-foreground py-4 text-center">暂无操作记录</p>
                  ) : (
                    activities.slice(0, 20).map((a) => (
                      <div
                        key={a.id}
                        className="flex items-center justify-between gap-2 rounded-md bg-muted/40 px-3 py-2"
                      >
                        <span className="text-[13px] truncate">
                          <span className="font-mono font-medium text-foreground">{a.action}</span> ·{" "}
                          <span className="text-muted-foreground">{a.message || a.outcome}</span>
                        </span>
                        <span className="text-[11px] text-muted-foreground shrink-0 tabular-nums">
                          {new Date(a.timestamp).toLocaleTimeString()}
                        </span>
                      </div>
                    ))
                  )}
                </div>
              </Card>
            </div>
          </div>
        )}

        {tab === "profiles" && (
          <Card className="p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-semibold">已保存的账号配置（不含明文密码）</h2>
                <p className="text-xs text-muted-foreground">
                  仅在 config.yaml 中保存凭据托管引用（keyring / file / env），支持多账号与出站网卡绑定
                </p>
              </div>
              <Button
                size="sm"
                onClick={() => setProfileDialog({ open: true, editing: null })}
                disabled={busy}
              >
                <Plus className="h-3.5 w-3.5" />
                新增配置
              </Button>
            </div>

            {profiles.length === 0 ? (
              <div className="flex flex-col items-center justify-center gap-3 py-10 text-center">
                <p className="text-xs text-muted-foreground">
                  暂无已保存的账号配置，点击下方按钮添加托管引用（keyring / file / env）。
                </p>
                <Button
                  size="sm"
                  onClick={() => setProfileDialog({ open: true, editing: null })}
                  disabled={busy}
                >
                  <Plus className="h-3.5 w-3.5" />
                  新增配置
                </Button>
              </div>
            ) : (
              <div className="space-y-2.5">
                {profiles.map((p) => (
                  <div
                    key={p.name}
                    className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border p-3.5"
                  >
                    <div className="space-y-1 min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-[15px] font-semibold leading-snug text-foreground">
                          {p.name}
                        </span>
                        <span className="font-mono text-[13px] font-medium text-foreground/80 tabular-nums">
                          {p.username}
                        </span>
                        {p.is_default && <Badge tone="success">默认</Badge>}
                      </div>
                      <div className="text-xs text-muted-foreground leading-relaxed break-all">
                        凭据托管：{p.credential.provider}
                        {p.credential.reference ? ` (${p.credential.reference})` : ""}
                        {p.bind_ip ? ` · 绑定 IP: ${p.bind_ip}` : ""}
                      </div>
                    </div>
                    <div className="flex items-center gap-1.5">
                      {!p.is_default && (
                        <Button
                          size="sm"
                          variant="outline"
                          className="h-7 px-2.5 text-xs"
                          disabled={busy}
                          onClick={async () => {
                            setBusy(true);
                            try {
                              await api.setDefaultProfile(p.name);
                              await loadCoreData();
                              notify("info", `已将 ${p.name} 设为默认`);
                            } catch (err) {
                              notify("error", err instanceof Error ? err.message : "设置默认失败");
                            } finally {
                              setBusy(false);
                            }
                          }}
                        >
                          <UserCheck className="h-3.5 w-3.5" />
                          设为默认
                        </Button>
                      )}
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 px-2.5 text-xs"
                        disabled={busy}
                        onClick={() => setProfileDialog({ open: true, editing: p })}
                        title="编辑配置"
                      >
                        <Pencil className="h-3.5 w-3.5" />
                        编辑
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        disabled={busy}
                        onClick={() =>
                          setPendingConfirm({
                            title: `删除配置 ${p.name}？`,
                            description: "仅移除 config.yaml 中的引用，不会删除系统钥匙串或本地密钥文件。",
                            confirmLabel: "确认删除",
                            destructive: true,
                            run: async () => {
                              setBusy(true);
                              try {
                                await api.deleteProfile(p.name);
                                await loadCoreData();
                                notify("info", `已删除 ${p.name}`);
                              } catch (err) {
                                notify("error", err instanceof Error ? err.message : "删除失败");
                              } finally {
                                setBusy(false);
                              }
                            },
                          })
                        }
                      >
                        <Trash2 className="h-3.5 w-3.5 text-destructive" />
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </Card>
        )}

        {tab === "sessions" && (
          <Card className="p-5 space-y-4 min-h-[240px]">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-semibold">在线设备管理（自助服务）</h2>
                <p className="text-xs text-muted-foreground">
                  当前目标：{selectedProfile || "未选择"} · 查询并管理已登录终端
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <Select
                  value={selectedProfile}
                  onValueChange={setSelectedProfile}
                  options={profileSelectOptions}
                  placeholder="选择配置"
                  disabled={profiles.length === 0}
                  className="h-8 min-w-44"
                />
                <Button size="sm" variant="outline" onClick={handleLoadSessionsClick} disabled={sessionsLoading}>
                  <RefreshCw className={`h-3.5 w-3.5 ${sessionsLoading ? "animate-spin" : ""}`} />
                  查询在线设备
                </Button>
                <Button size="sm" variant="outline" onClick={() => void startDashboardQRFetch()} disabled={sessionsLoading}>
                  <QrCode className="h-3.5 w-3.5" />
                  扫码拉取
                </Button>
                <Button
                  size="sm"
                  variant="destructive"
                  onClick={() => handleKickClick(undefined, true)}
                  disabled={sessionsLoading || sessions.length === 0}
                >
                  全部下线
                </Button>
              </div>
            </div>

            {sessions.length === 0 ? (
              <p className="text-xs text-muted-foreground py-6 text-center">
                点击「查询在线设备」从校园网自助服务拉取列表
              </p>
            ) : isMobileLayout ? (
              <div className="space-y-2.5">
                {sessions.map((s) => (
                  <div
                    key={s.id}
                    className="rounded-lg border border-border bg-muted/25 p-3.5 space-y-2"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex items-center gap-2 min-w-0">
                        <span className="font-mono text-[15px] font-semibold leading-snug tabular-nums truncate">
                          {s.ip}
                        </span>
                        {localIPSet.has(s.ip.trim()) && <Badge tone="success">本机</Badge>}
                      </div>
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 px-2.5 text-xs"
                        onClick={() => handleKickClick([s.id], false)}
                        disabled={sessionsLoading}
                      >
                        下线
                      </Button>
                    </div>
                    <div className="space-y-0.5 text-xs text-muted-foreground">
                      <div className="tabular-nums">
                        上线：{s.started_at ? new Date(s.started_at).toLocaleString() : "--"}
                      </div>
                      <div className="truncate">位置：{s.location || "--"}</div>
                      <div className="font-mono tabular-nums">ID：{s.id}</div>
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-[13px]">
                  <thead>
                    <tr className="border-b border-border text-left text-xs text-muted-foreground">
                      <th className="py-2 pr-3 whitespace-nowrap">Session ID</th>
                      <th className="py-2 pr-3 whitespace-nowrap">IP 地址</th>
                      <th className="py-2 pr-3 whitespace-nowrap">上线时间</th>
                      <th className="py-2 pr-3 whitespace-nowrap">位置</th>
                      <th className="py-2 text-right whitespace-nowrap">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {sessions.map((s) => (
                      <tr key={s.id} className="border-b border-border/60">
                        <td className="py-2.5 pr-3 font-mono text-xs text-muted-foreground tabular-nums whitespace-nowrap">{s.id}</td>
                        <td className="py-2.5 pr-3 font-mono font-medium tabular-nums whitespace-nowrap">
                          <div className="inline-flex items-center gap-1.5">
                            <span>{s.ip}</span>
                            {localIPSet.has(s.ip.trim()) && (
                              <Badge tone="success">本机</Badge>
                            )}
                          </div>
                        </td>
                        <td className="py-2.5 pr-3 tabular-nums whitespace-nowrap">
                          {s.started_at ? new Date(s.started_at).toLocaleString() : "--"}
                        </td>
                        <td className="py-2.5 pr-3">{s.location || "--"}</td>
                        <td className="py-2.5 text-right whitespace-nowrap">
                          <Button
                            size="sm"
                            variant="outline"
                            className="h-7 px-2.5 text-xs"
                            onClick={() => handleKickClick([s.id], false)}
                            disabled={sessionsLoading}
                          >
                            下线
                          </Button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </Card>
        )}

        {tab === "account" && (
          <div className="space-y-4">
            {/* Top Card: Standalone Account Package Summary */}
            <Card className="p-5 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 className="text-sm font-semibold">套餐总览</h2>
                  <p className="text-xs text-muted-foreground">
                    自助服务仅支持 CAS 密码或扫码认证（Gateway Key 用户请点「扫码拉取」）
                  </p>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <Select
                    value={selectedProfile}
                    onValueChange={setSelectedProfile}
                    options={profileSelectOptions}
                    placeholder="选择配置"
                    disabled={profiles.length === 0}
                    className="h-8 min-w-44"
                  />
                  <Button size="sm" variant="outline" onClick={() => void startDashboardQRFetch()} disabled={accountLoading}>
                    <QrCode className="h-3.5 w-3.5" />
                    扫码拉取
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => handleLoadAccountClick(true)}
                    disabled={accountLoading}
                  >
                    <RefreshCw className={`h-3.5 w-3.5 ${accountLoading ? "animate-spin" : ""}`} />
                    刷新总览
                  </Button>
                </div>
              </div>

              {!account ? (
                <p className="text-xs text-muted-foreground py-4 text-center">
                  点击「刷新总览」或「扫码拉取」查询当前套餐、流量与余额
                </p>
              ) : (
                <div className="grid grid-cols-2 @[560px]:grid-cols-4 gap-3">
                  <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                    <div className="text-[11px] text-muted-foreground">账号 / 姓名</div>
                    <div className="mt-1 text-sm font-semibold font-mono tabular-nums truncate">
                      {account.identity.username || "--"}
                    </div>
                    {account.identity.name && (
                      <div className="text-xs text-muted-foreground truncate">
                        {account.identity.name}
                      </div>
                    )}
                  </div>
                  <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                    <div className="text-[11px] text-muted-foreground">套餐已用流量</div>
                    <div className="mt-1 text-sm font-semibold tabular-nums truncate">
                      {formatBytes(account.package.used_traffic_bytes)}
                    </div>
                  </div>
                  <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                    <div className="text-[11px] text-muted-foreground">账户余额</div>
                    <div className="mt-1 text-sm font-semibold tabular-nums truncate">
                      {formatMoney(account.package.balance)}
                    </div>
                  </div>
                  <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                    <div className="text-[11px] text-muted-foreground">在线设备数</div>
                    <div className="mt-1 flex items-center gap-2 text-sm font-semibold tabular-nums">
                      <span>{account.online_session_count} 台</span>
                      {account.package.overdue && <Badge tone="danger">欠费</Badge>}
                    </div>
                  </div>
                </div>
              )}
            </Card>

            {/* Bottom Card: Usage / Bills / Recharges Details */}
            <Card className="p-5 space-y-4 min-h-[220px]">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="inline-flex rounded-lg bg-muted p-1 text-xs gap-1">
                  {(
                    [
                      ["usage", "上网明细"],
                      ["bills", "结算账单"],
                      ["recharges", "缴费记录"],
                    ] as [AccountSubTab, string][]
                  ).map(([k, label]) => (
                    <button
                      key={k}
                      type="button"
                      onClick={() => setAccountSubTab(k)}
                      className={`rounded-md px-3 py-1.5 font-medium whitespace-nowrap transition-colors cursor-pointer ${
                        accountSubTab === k
                          ? "bg-card text-foreground shadow-2xs"
                          : "text-muted-foreground hover:text-foreground"
                      }`}
                    >
                      {label}
                    </button>
                  ))}
                </div>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    if (accountSubTab === "usage") loadAccountHistory("usage", usagePage, true);
                    else if (accountSubTab === "bills") loadAccountHistory("bills", billsPage, true);
                    else loadAccountHistory("recharges", rechargesPage, true);
                  }}
                  disabled={accountLoading}
                >
                  <RefreshCw className={`h-3.5 w-3.5 ${accountLoading ? "animate-spin" : ""}`} />
                  刷新当前页
                </Button>
              </div>

            {accountSubTab === "usage" && (
              <div className="space-y-3">
                {usageRecords.length === 0 ? (
                  <p className="text-xs text-muted-foreground py-6 text-center">
                    点击「刷新当前页」拉取第 {usagePage} 页上网明细
                  </p>
                ) : isMobileLayout ? (
                  <div className="space-y-2.5">
                    {usageRecords.map((r, idx) => (
                      <div key={idx} className="rounded-lg border border-border bg-muted/25 p-3.5 space-y-1">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-mono text-[15px] font-semibold leading-snug tabular-nums">
                            {r.ip}
                          </span>
                          <span className="text-[13px] font-medium tabular-nums text-foreground/85">
                            {formatBytes(r.traffic_bytes)} · {formatDuration(r.duration_seconds)}
                          </span>
                        </div>
                        <div className="text-xs text-muted-foreground tabular-nums">
                          上线：{r.started_at ? new Date(r.started_at).toLocaleString() : "--"}
                        </div>
                        <div className="text-xs text-muted-foreground tabular-nums">
                          下线：{r.ended_at ? new Date(r.ended_at).toLocaleString() : "--"}
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="overflow-x-auto">
                    <table className="w-full text-[13px]">
                      <thead>
                        <tr className="border-b border-border text-left text-xs text-muted-foreground">
                          <th className="py-2 pr-3">上线时间</th>
                          <th className="py-2 pr-3">下线时间</th>
                          <th className="py-2 pr-3">IP 地址</th>
                          <th className="py-2 pr-3">流量</th>
                          <th className="py-2">时长</th>
                        </tr>
                      </thead>
                      <tbody>
                        {usageRecords.map((r, idx) => (
                          <tr key={idx} className="border-b border-border/60">
                            <td className="py-2 pr-3">{r.started_at ? new Date(r.started_at).toLocaleString() : "--"}</td>
                            <td className="py-2 pr-3">{r.ended_at ? new Date(r.ended_at).toLocaleString() : "--"}</td>
                            <td className="py-2 pr-3 font-mono">{r.ip}</td>
                            <td className="py-2 pr-3">{formatBytes(r.traffic_bytes)}</td>
                            <td className="py-2">{formatDuration(r.duration_seconds)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
                <div className="flex items-center justify-end gap-2 text-xs">
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={accountLoading || usagePage <= 1}
                    onClick={() => loadAccountHistory("usage", usagePage - 1)}
                  >
                    <ChevronLeft className="h-3.5 w-3.5" />
                    上一页
                  </Button>
                  <span className="font-mono text-muted-foreground">第 {usagePage} 页</span>
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={accountLoading}
                    onClick={() => loadAccountHistory("usage", usagePage + 1)}
                  >
                    下一页
                    <ChevronRight className="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
            )}

            {accountSubTab === "bills" && (
              <div className="space-y-3">
                {billRecords.length === 0 ? (
                  <p className="text-xs text-muted-foreground py-6 text-center">
                    点击「刷新当前页」拉取第 {billsPage} 页结算账单
                  </p>
                ) : isMobileLayout ? (
                  <div className="space-y-2.5">
                    {billRecords.map((b) => (
                      <div key={b.id} className="rounded-lg border border-border bg-muted/25 p-3.5 space-y-1">
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-sm font-semibold tabular-nums">{b.date}</span>
                          <span className="text-[15px] font-semibold tabular-nums">{formatMoney(b.cost)}</span>
                        </div>
                        <div className="flex items-center justify-between text-xs text-muted-foreground tabular-nums">
                          <span>{formatBytes(b.traffic_bytes)} · {formatDuration(b.duration_seconds)}</span>
                          <span className="font-mono">#{b.id}</span>
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="overflow-x-auto">
                    <table className="w-full text-[13px]">
                      <thead>
                        <tr className="border-b border-border text-left text-xs text-muted-foreground">
                          <th className="py-2 pr-3">账单号</th>
                          <th className="py-2 pr-3">结算日期</th>
                          <th className="py-2 pr-3">费用</th>
                          <th className="py-2 pr-3">流量</th>
                          <th className="py-2">时长</th>
                        </tr>
                      </thead>
                      <tbody>
                        {billRecords.map((b) => (
                          <tr key={b.id} className="border-b border-border/60">
                            <td className="py-2 pr-3 font-mono">{b.id}</td>
                            <td className="py-2 pr-3">{b.date}</td>
                            <td className="py-2 pr-3 font-medium">{formatMoney(b.cost)}</td>
                            <td className="py-2 pr-3">{formatBytes(b.traffic_bytes)}</td>
                            <td className="py-2">{formatDuration(b.duration_seconds)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
                <div className="flex items-center justify-end gap-2 text-xs">
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={accountLoading || billsPage <= 1}
                    onClick={() => loadAccountHistory("bills", billsPage - 1)}
                  >
                    <ChevronLeft className="h-3.5 w-3.5" />
                    上一页
                  </Button>
                  <span className="font-mono text-muted-foreground">第 {billsPage} 页</span>
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={accountLoading}
                    onClick={() => loadAccountHistory("bills", billsPage + 1)}
                  >
                    下一页
                    <ChevronRight className="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
            )}

            {accountSubTab === "recharges" && (
              <div className="space-y-3">
                {rechargeRecords.length === 0 ? (
                  <p className="text-xs text-muted-foreground py-6 text-center">
                    点击「刷新当前页」拉取第 {rechargesPage} 页只读缴费记录
                  </p>
                ) : isMobileLayout ? (
                  <div className="space-y-2.5">
                    {rechargeRecords.map((r) => (
                      <div key={r.id} className="rounded-lg border border-border bg-muted/25 p-3.5 space-y-1">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-mono text-[13px] text-muted-foreground tabular-nums">#{r.id}</span>
                          <span className="text-[15px] font-semibold tabular-nums">{formatMoney(r.amount)}</span>
                        </div>
                        <div className="text-xs text-muted-foreground tabular-nums">
                          缴费时间：{r.paid_at ? new Date(r.paid_at).toLocaleString() : "--"}
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="overflow-x-auto">
                    <table className="w-full text-[13px]">
                      <thead>
                        <tr className="border-b border-border text-left text-xs text-muted-foreground">
                          <th className="py-2 pr-3">流水号</th>
                          <th className="py-2 pr-3">金额</th>
                          <th className="py-2">缴费时间</th>
                        </tr>
                      </thead>
                      <tbody>
                        {rechargeRecords.map((r) => (
                          <tr key={r.id} className="border-b border-border/60">
                            <td className="py-2 pr-3 font-mono">{r.id}</td>
                            <td className="py-2 pr-3 font-medium">{formatMoney(r.amount)}</td>
                            <td className="py-2">{r.paid_at ? new Date(r.paid_at).toLocaleString() : "--"}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
                <div className="flex items-center justify-end gap-2 text-xs">
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={accountLoading || rechargesPage <= 1}
                    onClick={() => loadAccountHistory("recharges", rechargesPage - 1)}
                  >
                    <ChevronLeft className="h-3.5 w-3.5" />
                    上一页
                  </Button>
                  <span className="font-mono text-muted-foreground">第 {rechargesPage} 页</span>
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={accountLoading}
                    onClick={() => loadAccountHistory("recharges", rechargesPage + 1)}
                  >
                    下一页
                    <ChevronRight className="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
            )}
            </Card>
          </div>
        )}

        {tab === "network" && (
          <Card className="p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-semibold">多网卡枚举与校园网状态扫描</h2>
                <p className="text-xs text-muted-foreground">
                  仅枚举本地 UP 非回环 IPv4 网卡；扫描将逐一绑定网卡探测网关状态
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Button size="sm" variant="outline" onClick={() => void loadNetworkInterfaces()} disabled={networkLoading}>
                  枚举网卡
                </Button>
                <Button size="sm" onClick={() => void handleScanNetwork()} disabled={networkLoading}>
                  <RefreshCw className={`h-3.5 w-3.5 ${networkLoading ? "animate-spin" : ""}`} />
                  扫描全部网卡
                </Button>
              </div>
            </div>

            {scanResults.length === 0 && interfaces.length === 0 ? (
              <p className="text-xs text-muted-foreground py-6 text-center">
                点击「枚举网卡」查看本地 IPv4 网卡，或「扫描全部网卡」探测各网卡的校园网在线状态
              </p>
            ) : isMobileLayout ? (
              <div className="space-y-2.5">
                {(scanResults.length > 0
                  ? scanResults
                  : interfaces.map((iface) => ({ interface: iface } as NetworkScanItem))
                ).map((item) => (
                  <div
                    key={`${item.interface.index}-${item.interface.ip}`}
                    className="rounded-lg border border-border bg-muted/25 p-3 space-y-2.5 text-xs"
                  >
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0 space-y-0.5">
                        <div className="text-[15px] font-semibold leading-snug text-foreground truncate">
                          {item.interface.name}
                        </div>
                        <div className="font-mono text-[13px] text-muted-foreground tabular-nums">
                          {item.interface.ip}
                        </div>
                      </div>
                      {item.error ? (
                        <Badge tone={item.error.code === "network" ? "neutral" : "danger"}>
                          {item.error.code === "network"
                            ? "网关不可达"
                            : item.error.code === "canceled"
                            ? "已取消"
                            : `异常 (${item.error.code})`}
                        </Badge>
                      ) : item.status ? (
                        <Badge tone={item.status.session === "online" ? "success" : "neutral"}>
                          {item.status.session === "online"
                            ? `在线 (${item.status.username || "--"})`
                            : "离线"}
                        </Badge>
                      ) : (
                        <Badge tone="neutral">未扫描</Badge>
                      )}
                    </div>
                    <div className="grid grid-cols-2 gap-2 pt-0.5">
                      <Button
                        size="sm"
                        variant="secondary"
                        className="h-7.5 w-full justify-center text-xs"
                        onClick={() =>
                          setOneTimeDialog({
                            mode: "password",
                            bindIP: item.interface.ip,
                            allowModeSwitch: true,
                          })
                        }
                      >
                        <LogIn className="h-3.5 w-3.5" />
                        登录
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7.5 w-full justify-center text-xs"
                        disabled={loggingOutBindIP === item.interface.ip || busy}
                        onClick={() => void handleNetworkLogout(item.interface.ip)}
                      >
                        <LogOut className="h-3.5 w-3.5" />
                        {loggingOutBindIP === item.interface.ip ? "下线中…" : "下线"}
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-[13px]">
                  <thead>
                    <tr className="border-b border-border text-left text-xs text-muted-foreground">
                      <th className="py-2 pr-3 whitespace-nowrap">网卡名称</th>
                      <th className="py-2 pr-3 whitespace-nowrap">IPv4 地址</th>
                      <th className="py-2 px-3 text-center whitespace-nowrap">网关状态</th>
                      <th className="py-2 pl-3 text-center whitespace-nowrap">快捷操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {(scanResults.length > 0
                      ? scanResults
                      : interfaces.map((iface) => ({ interface: iface } as NetworkScanItem))
                    ).map((item) => (
                      <tr key={`${item.interface.index}-${item.interface.ip}`} className="border-b border-border/60">
                        <td className="py-2.5 pr-3 font-medium">{item.interface.name}</td>
                        <td className="py-2.5 pr-3 font-mono">{item.interface.ip}</td>
                        <td className="py-2.5 px-3 text-center">
                          {item.error ? (
                            <span
                              title={
                                item.error.code === "network"
                                  ? `无法经该网卡连通校园网网关（常见于虚拟机 / WSL / 本地虚拟网卡）：${item.error.message || "network"}`
                                  : item.error.message || item.error.code
                              }
                            >
                              <Badge tone={item.error.code === "network" ? "neutral" : "danger"}>
                                {item.error.code === "network"
                                  ? "网关不可达"
                                  : item.error.code === "canceled"
                                  ? "已取消"
                                  : `异常 (${item.error.code})`}
                              </Badge>
                            </span>
                          ) : item.status ? (
                            <Badge tone={item.status.session === "online" ? "success" : "neutral"}>
                              {item.status.session === "online"
                                ? `在线 (${item.status.username || "--"})`
                                : "离线"}
                            </Badge>
                          ) : (
                            <span className="text-muted-foreground">未扫描</span>
                          )}
                        </td>
                        <td className="py-2.5 pl-3 text-center">
                          <div className="inline-flex items-center justify-center gap-1.5">
                            <Button
                              size="sm"
                              variant="secondary"
                              className="h-7 px-2.5 text-xs"
                              onClick={() =>
                                setOneTimeDialog({
                                  mode: "password",
                                  bindIP: item.interface.ip,
                                  allowModeSwitch: true,
                                })
                              }
                            >
                              <LogIn className="h-3.5 w-3.5" />
                              登录
                            </Button>
                            <Button
                              size="sm"
                              variant="outline"
                              className="h-7 px-2.5 text-xs"
                              disabled={loggingOutBindIP === item.interface.ip || busy}
                              onClick={() => void handleNetworkLogout(item.interface.ip)}
                            >
                              <LogOut className="h-3.5 w-3.5" />
                              {loggingOutBindIP === item.interface.ip ? "下线中…" : "下线"}
                            </Button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </Card>
        )}

        {tab === "reconnect" && (
          <Card className="p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-semibold">自动重连规则（多网卡 / 多账号）</h2>
                <p className="text-xs text-muted-foreground">
                  同一出口只运行一条规则。检查并重连将在离线时尝试登录。
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Button size="sm" variant="outline" onClick={() => void loadNetworkInterfaces()}>
                  刷新本地网卡
                </Button>
                <Button
                  size="sm"
                  onClick={() => setRuleDialog({ open: true, editing: null })}
                  disabled={profiles.length === 0}
                  title={profiles.length === 0 ? "请先添加至少一个账号配置" : "添加自动重连规则"}
                >
                  <Plus className="h-3.5 w-3.5" />
                  添加规则
                </Button>
              </div>
            </div>

            {keepAlive?.rules.some((r) => r.rule.enabled && !r.rule.bind_ip) &&
              keepAlive.rules.some((r) => r.rule.enabled && r.rule.bind_ip) && (
                <p className="text-xs text-amber-700 dark:text-amber-300">默认路由可能与指定网卡共用实际出口，请核对账号和自动换号设置。</p>
              )}
            {!keepAlive || keepAlive.rules.length === 0 ? (
              <p className="py-8 text-center text-xs text-muted-foreground">
                暂无自动重连规则，点击右上角「添加规则」创建。
              </p>
            ) : (
              <div className="space-y-2.5">
                {keepAlive.rules.map((item) => (
                  <div
                    key={item.rule.id}
                    id={`keepalive-${item.rule.id}`} tabIndex={-1}
                    className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border p-3.5 focus:ring-2 focus:ring-sky-500"
                  >
                    <div className="space-y-1 min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-[15px] font-semibold leading-snug text-foreground">
                          {item.rule.name || item.rule.bind_ip || "默认网卡"}
                        </span>
                        <Badge
                          tone={
                            !item.rule.enabled
                              ? "neutral"
                              : item.state === "online"
                              ? "success"
                              : paused(item)
                              ? "danger"
                              : "warning"
                          }
                        >
                          {paused(item) ? "已暂停" : ruleTitle(item)}
                        </Badge>
                      </div>
                      <div className="text-muted-foreground font-mono text-xs leading-relaxed">
                        网卡：{item.rule.bind_ip || "默认路由"} · 配置：{item.rule.profile || "默认"} · 间隔 {item.rule.interval_seconds}s · 自动切换账号：{item.rule.auto_switch ? "开" : "关"}
                      </div>
                      {paused(item) && (
                        <div className="mt-2 space-y-1 rounded-lg border border-amber-500/25 bg-amber-500/5 p-3 text-xs leading-relaxed">
                          <p className="font-semibold text-amber-800 dark:text-amber-300">{ruleTitle(item)}</p>
                          <p>{recovery(item, keepAlive)}</p>
                          <p className="text-muted-foreground">{item.lock_reason
                            ? "未占用出口。网络变化不会自动重试。"
                            : "定时检查已暂停，网络变化时可能重新检查。当前仍占用出口，关闭规则可释放。"}
                          </p>
                          {item.last_help_id && <code>{item.last_help_id}</code>}
                        </div>
                      )}
                      {item.rule.enabled && item.last_check_at && (
                        <p className="text-xs text-muted-foreground">上次检查 {new Date(item.last_check_at).toLocaleString()}
                          {item.next_check_at && !paused(item) && ` · 下次检查 ${new Date(item.next_check_at).toLocaleTimeString()}`}
                        </p>
                      )}
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                      <Switch
                        checked={item.rule.enabled}
                        onCheckedChange={(v) => void handleToggleRule(item.rule, v)}
                        ariaLabel="切换规则自动重连"
                      />
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 px-2.5 text-xs"
                        disabled={busy}
                        onClick={() => setRuleDialog({ open: true, editing: item.rule })}
                        title="编辑规则参数"
                      >
                        <Pencil className="h-3.5 w-3.5" />
                        编辑
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 px-2.5 text-xs"
                        disabled={!item.rule.enabled || triggeringRule !== null}
                        onClick={() => requestCheck(item.rule.id)}
                      >
                        <RefreshCw className={`h-3.5 w-3.5 ${triggeringRule === item.rule.id ? "animate-spin" : ""}`} />
                        检查并重连
                      </Button>
                      {keepAlive.rules.length > 1 && (
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={async () => {
                            try {
                              const snap = await api.deleteKeepAliveRule(item.rule.id);
                              setKeepAlive(snap);
                              notify("info", "已删除规则");
                            } catch (err) {
                              notify("error", err instanceof Error ? err.message : "删除失败");
                            }
                          }}
                        >
                          <Trash2 className="h-3.5 w-3.5 text-destructive" />
                        </Button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </Card>
        )}

        {tab === "logs" && (
          <LogsView
            snapshot={logs}
            canOpenPaths={Boolean(systemInfo?.can_open_paths)}
            onToggleRecording={(enabled) => void handleToggleLogRecording(enabled)}
            onChangeLevel={(level) => void handleChangeLogLevel(level)}
            onClear={() => void handleClearLogs()}
            onOpenLogDir={() => void handleOpenPath("log_dir")}
          />
        )}

        {tab === "settings" && (
          <div className="space-y-4">
            {/* CC Switch / Clash Verge inspired Window & Startup Card */}
            {(autostart?.available || trayMode?.available) && (
              <Card className="overflow-hidden">
                <div className="px-5 py-3.5 border-b border-border">
                  <h2 className="text-sm font-semibold">窗口与启动</h2>
                </div>
                <div className="divide-y divide-border text-xs">
                  {autostart?.available && (
                    <div className="flex items-center justify-between px-5 py-3.5">
                      <span className="font-medium">开机自启</span>
                      <Switch
                        checked={autostart.enabled}
                        ariaLabel="切换开机自启"
                        onCheckedChange={async (next) => {
                          try {
                            const res = await api.setAutostart(next);
                            setAutostart(res);
                            notify("info", next ? "已开启开机自启" : "已关闭开机自启");
                          } catch (err) {
                            notify("error", err instanceof Error ? err.message : "更新开机自启失败");
                          }
                        }}
                      />
                    </div>
                  )}
                  <div className="flex items-center justify-between px-5 py-3.5">
                    <div className="flex items-center gap-1.5">
                      <span className="font-medium">静默启动</span>
                      <span title="启动时不弹出主窗口，直接驻留系统托盘" className="text-muted-foreground cursor-help">
                        <HelpCircle className="h-3.5 w-3.5" />
                      </span>
                    </div>
                    <Switch
                      checked={prefs.silent_start}
                      ariaLabel="切换静默启动"
                      onCheckedChange={(next) => void handleSavePrefs({ ...prefs, silent_start: next })}
                    />
                  </div>
                  <div className="flex items-center justify-between px-5 py-3.5">
                    <div className="flex items-center gap-1.5">
                      <span className="font-medium">关闭时最小化到托盘</span>
                      <span title="开启时点击关闭按钮隐藏到托盘；关闭则直接退出应用" className="text-muted-foreground cursor-help">
                        <HelpCircle className="h-3.5 w-3.5" />
                      </span>
                    </div>
                    <Switch
                      checked={prefs.close_to_tray}
                      ariaLabel="切换关闭时最小化到托盘"
                      onCheckedChange={(next) => void handleSavePrefs({ ...prefs, close_to_tray: next })}
                    />
                  </div>
                  {trayMode?.available && (
                    <button
                      ref={advancedSettingsTriggerRef}
                      type="button"
                      aria-haspopup="dialog"
                      onClick={() => setAdvancedSettingsOpen(true)}
                      className="w-full flex items-center justify-between px-5 py-3.5 hover:bg-muted/50 transition-colors cursor-pointer text-left"
                    >
                      <span className="font-medium">高级设置</span>
                      <ChevronRight className="h-4 w-4 text-muted-foreground shrink-0" aria-hidden="true" />
                    </button>
                  )}
                </div>
              </Card>
            )}

            {/* General Preferences Card (Theme, Default QR Provider, Log Level) */}
            <Card className="overflow-hidden">
              <div className="px-5 py-3.5 border-b border-border">
                <h2 className="text-sm font-semibold">通用偏好</h2>
              </div>
              <div className="divide-y divide-border text-xs">
                <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5">
                  <div className="flex items-center gap-1.5">
                    <span className="font-medium">外观主题</span>
                    <span title="切换应用界面浅色、深色或跟随系统外观" className="text-muted-foreground cursor-help">
                      <HelpCircle className="h-3.5 w-3.5" />
                    </span>
                  </div>
                  <div className="inline-flex rounded-lg bg-muted p-1 gap-1">
                    <button
                      type="button"
                      onClick={() => setTheme("light")}
                      className={`inline-flex items-center gap-1 rounded-md px-3 py-1 font-medium transition-colors cursor-pointer ${
                        theme === "light"
                          ? "bg-card text-foreground shadow-2xs"
                          : "text-muted-foreground hover:text-foreground"
                      }`}
                    >
                      <Sun className="h-3.5 w-3.5" />
                      浅色
                    </button>
                    <button
                      type="button"
                      onClick={() => setTheme("dark")}
                      className={`inline-flex items-center gap-1 rounded-md px-3 py-1 font-medium transition-colors cursor-pointer ${
                        theme === "dark"
                          ? "bg-card text-foreground shadow-2xs"
                          : "text-muted-foreground hover:text-foreground"
                      }`}
                    >
                      <Moon className="h-3.5 w-3.5" />
                      深色
                    </button>
                    <button
                      type="button"
                      onClick={() => setTheme("system")}
                      className={`inline-flex items-center gap-1 rounded-md px-3 py-1 font-medium transition-colors cursor-pointer ${
                        theme === "system"
                          ? "bg-card text-foreground shadow-2xs"
                          : "text-muted-foreground hover:text-foreground"
                      }`}
                    >
                      <Cpu className="h-3.5 w-3.5" />
                      跟随系统
                    </button>
                  </div>
                </div>

                <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5">
                  <div className="flex items-center gap-1.5">
                    <span className="font-medium">默认扫码方式</span>
                    <span title="全局扫码登录默认展示的二维码类型，扫码弹窗内仍可临时切换" className="text-muted-foreground cursor-help">
                      <HelpCircle className="h-3.5 w-3.5" />
                    </span>
                  </div>
                  <div className="inline-flex rounded-lg bg-muted p-1 gap-1">
                    <button
                      type="button"
                      onClick={() => void handleSavePrefs({ ...prefs, default_qr_provider: "neu" })}
                      className={`rounded-md px-3 py-1 font-medium transition-colors cursor-pointer ${
                        prefs.default_qr_provider === "neu"
                          ? "bg-card text-foreground shadow-2xs"
                          : "text-muted-foreground hover:text-foreground"
                      }`}
                    >
                      智慧东大 App
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleSavePrefs({ ...prefs, default_qr_provider: "wechat" })}
                      className={`rounded-md px-3 py-1 font-medium transition-colors cursor-pointer ${
                        prefs.default_qr_provider === "wechat"
                          ? "bg-card text-foreground shadow-2xs"
                          : "text-muted-foreground hover:text-foreground"
                      }`}
                    >
                      微信 / 企业微信
                    </button>
                  </div>
                </div>

                <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5">
                  <div className="flex items-center gap-1.5">
                    <span className="font-medium">日志等级</span>
                    <span title="控制内存缓冲与手动磁盘日志记录的最低采集级别，不含任何敏感凭据" className="text-muted-foreground cursor-help">
                      <HelpCircle className="h-3.5 w-3.5" />
                    </span>
                  </div>
                  <div className="w-44 ml-auto">
                    <Select
                      value={logs?.level ?? prefs.log_level ?? "info"}
                      onValueChange={(v) => void handleChangeLogLevel(v as LogLevel)}
                      className="w-full"
                      options={[
                        { value: "debug", label: "Debug" },
                        { value: "info", label: "Info" },
                        { value: "warn", label: "Warn" },
                        { value: "error", label: "Error" },
                      ]}
                    />
                  </div>
                </div>

                <div className="flex items-center justify-between gap-3 px-5 py-3.5">
                  <div className="flex items-center gap-1.5">
                    <span className="font-medium">启动时自动检查更新</span>
                    <span title="启动时静默检查新版本并在侧边栏显示提示圆点，不会自动重启" className="text-muted-foreground cursor-help">
                      <HelpCircle className="h-3.5 w-3.5" />
                    </span>
                  </div>
                  <Switch
                    checked={prefs.auto_check_update !== false}
                    ariaLabel="切换启动时自动检查更新"
                    onCheckedChange={(next) => void handleSavePrefs({ ...prefs, auto_check_update: next })}
                  />
                </div>

                <div className="flex items-center justify-between gap-3 px-5 py-3.5">
                  <div className="flex items-center gap-1.5">
                    <span className="font-medium">注销 / 全部注销前二次确认</span>
                    <span title="开启后，在首页执行注销或本机全部注销前会弹出确认窗口；在弹窗勾选「不再提醒」后可在此重新开启" className="text-muted-foreground cursor-help">
                      <HelpCircle className="h-3.5 w-3.5" />
                    </span>
                  </div>
                  <Switch
                    checked={prefs.confirm_before_logout !== false}
                    ariaLabel="切换注销前二次确认"
                    onCheckedChange={(next) => void handleSavePrefs({ ...prefs, confirm_before_logout: next })}
                  />
                </div>
              </div>
            </Card>

            {/* Clash Verge Style Directory, Runtime & Backup Card */}
            <Card className="overflow-hidden">
              <div className="px-5 py-3.5 border-b border-border flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <FolderOpen className="h-4 w-4 text-muted-foreground" />
                  <h2 className="text-sm font-semibold">目录、运行环境与备份</h2>
                </div>
                {systemInfo && (
                  <div className="flex items-center gap-1.5">
                    <Badge tone="neutral">
                      {systemInfo.runtime_mode === "desktop"
                        ? "Desktop GUI"
                        : systemInfo.runtime_mode === "docker"
                        ? "Docker 容器"
                        : "本机 WebUI"}
                    </Badge>
                    <Badge tone={systemInfo.data_writable ? "success" : "danger"}>
                      {systemInfo.data_writable ? "配置目录可写" : "目录不可写"}
                    </Badge>
                  </div>
                )}
              </div>

              <div className="divide-y divide-border text-xs">
                {systemInfo?.can_open_paths ? (
                  <>
                    <button
                      type="button"
                      onClick={() => void handleOpenPath("config_dir")}
                      className="w-full flex items-center justify-between px-5 py-3.5 hover:bg-muted/50 transition-colors cursor-pointer text-left"
                    >
                      <div className="min-w-0 pr-3">
                        <div className="font-medium">配置目录</div>
                        <div className="text-[11px] font-mono text-muted-foreground truncate">
                          {systemInfo.config_dir || "--"}
                        </div>
                      </div>
                      <ChevronRight className="h-4 w-4 text-muted-foreground shrink-0" />
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleOpenPath("config_file")}
                      className="w-full flex items-center justify-between px-5 py-3.5 hover:bg-muted/50 transition-colors cursor-pointer text-left"
                    >
                      <div className="min-w-0 pr-3">
                        <div className="font-medium">当前配置（config.yaml）</div>
                        <div className="text-[11px] font-mono text-muted-foreground truncate">
                          {systemInfo.config_file || "--"}
                        </div>
                      </div>
                      <ChevronRight className="h-4 w-4 text-muted-foreground shrink-0" />
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleOpenPath("log_dir")}
                      className="w-full flex items-center justify-between px-5 py-3.5 hover:bg-muted/50 transition-colors cursor-pointer text-left"
                    >
                      <div className="min-w-0 pr-3">
                        <div className="font-medium">日志目录</div>
                        <div className="text-[11px] font-mono text-muted-foreground truncate">
                          {systemInfo.log_dir || "--"}
                        </div>
                      </div>
                      <ChevronRight className="h-4 w-4 text-muted-foreground shrink-0" />
                    </button>
                  </>
                ) : (
                  <div className="px-5 py-3.5 space-y-2">
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-muted-foreground shrink-0">配置目录</span>
                      <div className="flex items-center gap-1.5 min-w-0">
                        <span className="font-mono truncate">{systemInfo?.config_dir || "--"}</span>
                        {systemInfo?.config_dir && (
                          <Button
                            size="icon"
                            variant="ghost"
                            onClick={() => void copyText(systemInfo.config_dir, "配置目录路径")}
                            title="复制路径"
                          >
                            <Copy className="h-3.5 w-3.5" />
                          </Button>
                        )}
                      </div>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-muted-foreground shrink-0">日志目录</span>
                      <div className="flex items-center gap-1.5 min-w-0">
                        <span className="font-mono truncate">{systemInfo?.log_dir || "--"}</span>
                        {systemInfo?.log_dir && (
                          <Button
                            size="icon"
                            variant="ghost"
                            onClick={() => void copyText(systemInfo.log_dir, "日志目录路径")}
                            title="复制路径"
                          >
                            <Copy className="h-3.5 w-3.5" />
                          </Button>
                        )}
                      </div>
                    </div>
                    {systemInfo?.runtime_mode === "docker" && (
                      <p className="text-[11px] text-muted-foreground">
                        容器模式已将配置、UI 偏好、自动重连规则与日志统一持久化至挂载卷 <span className="font-mono">/data</span>。
                      </p>
                    )}
                  </div>
                )}

                <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-3.5">
                  <div>
                    <div className="font-medium">配置备份与恢复（无秘密）</div>
                    <div className="text-[11px] text-muted-foreground">
                      仅包含 Profile 引用、偏好设置与自动重连规则，绝不含密码、Key 或 Token
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Button size="sm" variant="outline" onClick={() => void handleExportBackup()}>
                      <Download className="h-3.5 w-3.5" />
                      导出备份
                    </Button>
                    <label className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-card px-3 text-xs font-medium text-foreground hover:bg-muted transition-colors cursor-pointer">
                      <Upload className="h-3.5 w-3.5" />
                      导入备份
                      <input
                        type="file"
                        accept="application/json,.json"
                        className="hidden"
                        onChange={(e) => void handleImportBackupFile(e)}
                      />
                    </label>
                  </div>
                </div>

                <DiagnosticsExport notify={notify} />
              </div>
            </Card>

            {/* Mobile shows the version and update card in About. */}
            {!isMobileLayout && versionUpdateCard}

            <Card className="p-5 space-y-3">
              <h2 className="text-sm font-semibold">传输与凭据安全</h2>
              <div className="flex items-start gap-2.5 rounded-lg border border-border bg-muted/40 p-3 text-xs">
                {auth.secure_credential_transport ? (
                  <CheckCircle2 className="h-4 w-4 text-emerald-500 shrink-0 mt-0.5" />
                ) : (
                  <ShieldAlert className="h-4 w-4 text-amber-500 shrink-0 mt-0.5" />
                )}
                <div className="space-y-1">
                  <div className="font-medium">
                    {auth.secure_credential_transport
                      ? "当前为本机回环或受信任 HTTPS 传输"
                      : "当前为局域网明文 HTTP 连接（已启用凭据写保护）"}
                  </div>
                  <p className="text-muted-foreground">
                    所有校园网密码均由本地 profile 托管（env / file / keyring），绝不写入配置文件或前端存储；非回环明文 HTTP 下自动禁止提交明文密码。
                  </p>
                </div>
              </div>
            </Card>

            {!auth.desktop_mode && (
              <WebSecurityCard
                onNotify={notify}
                onSaved={() => {
                  void api.authStatus().then((st) => setAuth(st)).catch(() => {});
                }}
              />
            )}

            {auth.auth_required && (
              <Card className="p-5 flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h2 className="text-sm font-semibold">WebUI 会话</h2>
                  <p className="text-xs text-muted-foreground">
                    退出当前浏览器的控制台登录状态，下次访问需重新输入 Admin Token。
                  </p>
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={async () => {
                    try {
                      await api.logoutSession();
                      setAuth({ ...auth, authenticated: false });
                    } catch (err) {
                      notify("error", err instanceof Error ? err.message : "退出失败");
                    }
                  }}
                >
                  <LogOut className="h-3.5 w-3.5" />
                  退出控制台
                </Button>
              </Card>
            )}
          </div>
        )}

        {tab === "about" && (
          <div className="space-y-5">
            <div className="py-6 flex flex-col items-center text-center gap-3">
              <img
                src="/logo.png"
                alt="IPGW-Meta"
                width={192}
                height={192}
                className="h-[192px] w-[192px] object-contain drop-shadow-md"
              />
              <div className="flex items-center gap-2 pt-1">
                <h2 className="text-2xl font-bold tracking-tight">IPGW-Meta</h2>
                {isBetaVersion && (
                  <span className="rounded bg-amber-500/15 px-2 py-0.5 text-[11px] font-semibold tracking-wide text-amber-600 dark:text-amber-400">
                    BETA
                  </span>
                )}
              </div>
              <p className="text-xs text-muted-foreground">
                东北大学校园网跨平台认证与自动重连客户端
              </p>
            </div>
            {versionUpdateCard}
          </div>
        )}
        </div>
        </main>
      </div>

      {tab === "settings" && trayMode?.available && advancedSettingsOpen && (
        <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 p-0 sm:p-4 backdrop-blur-xs">
          <Card
            role="dialog"
            aria-modal="true"
            aria-labelledby="advanced-settings-title"
            className="w-full sm:max-w-md rounded-t-2xl rounded-b-none sm:rounded-xl p-5 safe-bottom-sheet sm:pb-5 max-h-[88dvh] overflow-y-auto space-y-4"
            onKeyDown={(event) => {
              if (event.key === "Escape" && !event.defaultPrevented) {
                event.preventDefault();
                closeAdvancedSettings();
              }
            }}
          >
            <div className="mx-auto -mt-1 mb-1 h-1 w-10 rounded-full bg-muted-foreground/30 sm:hidden" />
            <div className="flex items-center justify-between gap-2">
              <h3 id="advanced-settings-title" className="text-sm font-semibold">高级设置</h3>
              <Button type="button" variant="ghost" size="icon" onClick={closeAdvancedSettings} aria-label="关闭" autoFocus>
                <X className="h-4 w-4" aria-hidden="true" />
              </Button>
            </div>
            <div className="space-y-2 text-xs">
              <label className="flex flex-wrap items-center justify-between gap-2 font-medium">
                托盘快控方式
                <Select
                  value={trayMode.mode ?? "auto"}
                  onValueChange={(value) => void handleChangeTrayMode(value as TrayMode)}
                  disabled={savingTrayMode}
                  className="w-full sm:w-44"
                  options={[
                    { value: "auto", label: "自动" },
                    { value: "main_window", label: "复用主窗口" },
                    { value: "popover", label: "贴边快控" },
                  ]}
                />
              </label>
              <p className="text-muted-foreground">
                当前方式为「{trayMode.effective === "main_window" ? "复用主窗口" : "贴边快控"}」。设置仅保存在本机。
              </p>
            </div>
          </Card>
        </div>
      )}

      <QrModal
        open={qrOpen}
        provider={qrProvider}
        targetUsername={qrMode === "login" ? qrTargetUser || currentProfile?.username : undefined}
        onEditUsername={
          qrMode === "login"
            ? () => {
                void api.cancelQR();
                setQrPrompt(null);
                setQrStatus(null);
                setQrOpen(false);
                setOneTimeDialog({ mode: "qr", bindIP: qrBindIP });
              }
            : undefined
        }
        onChangeProvider={handleChangeQRProvider}
        onRefreshQR={handleRefreshQR}
        status={qrStatus}
        prompt={qrPrompt}
        onCancel={() => {
          void api.cancelQR();
          setQrPrompt(null);
          setQrStatus(null);
          setQrOpen(false);
        }}
        onClose={() => setQrOpen(false)}
      />

      <SmsModal
        open={smsOpen}
        targetUsername={smsTargetUser || currentProfile?.username}
        onEditUsername={() => {
          void api.cancelSMSLogin();
          setSmsOpen(false);
          setOneTimeDialog({ mode: "sms", bindIP: smsBindIP });
        }}
        status={smsStatus}
        captcha={smsCaptcha}
        onSubmitCaptcha={async (phone, captchaCode) => {
          try {
            await api.submitSMSCaptcha(phone, captchaCode);
          } catch (e) {
            notify("error", e instanceof Error ? e.message : "提交验证码失败");
          }
        }}
        onSubmitCode={async (code) => {
          try {
            await api.submitSMSCode(code);
          } catch (e) {
            notify("error", e instanceof Error ? e.message : "提交短信码失败");
          }
        }}
        onCancel={() => {
          void api.cancelSMSLogin();
          setSmsOpen(false);
        }}
        onClose={() => setSmsOpen(false)}
      />

      <OneTimeLoginDialog
        open={oneTimeDialog !== null}
        mode={oneTimeDialog?.mode ?? "password"}
        bindIP={oneTimeDialog?.bindIP}
        interfaces={interfaces}
        allowModeSwitch={oneTimeDialog?.allowModeSwitch}
        canSaveSecret={Boolean(auth.secure_credential_transport)}
        defaultUsername={
          currentProfile?.username || localStorage.getItem("ipgw_last_username") || status?.username || ""
        }
        onSubmit={(payload) => void handleOneTimeSubmit(payload)}
        onCancel={() => setOneTimeDialog(null)}
      />

      <ConfirmDialog
        open={Boolean(pendingConfirm)}
        title={pendingConfirm?.title ?? ""}
        description={pendingConfirm?.description ?? ""}
        confirmLabel={pendingConfirm?.confirmLabel}
        destructive={pendingConfirm?.destructive}
        dontAskAgainLabel={pendingConfirm?.dontAskAgainLabel}
        onCancel={() => setPendingConfirm(null)}
        onConfirm={(dontAskAgain) => {
          const action = pendingConfirm;
          setPendingConfirm(null);
          if (action) void action.run(dontAskAgain);
        }}
      />

      <PasswordPromptDialog
        open={Boolean(pendingPrompt)}
        profileName={currentProfile?.name ?? selectedProfile}
        username={currentProfile?.username}
        purpose={pendingPrompt?.purpose ?? ""}
        onCancel={() => setPendingPrompt(null)}
        onSubmit={(pw) => {
          const action = pendingPrompt;
          setPendingPrompt(null);
          if (action) void action.run(pw);
        }}
      />

      <ProfileEditDialog
        open={profileDialog.open}
        profile={profileDialog.editing}
        interfaces={interfaces}
        runtimeMode={systemInfo?.runtime_mode}
        secureTransport={Boolean(auth.secure_credential_transport)}
        busy={busy}
        onSave={handleSaveProfileDialog}
        onCancel={() => setProfileDialog({ open: false, editing: null })}
      />

      <KeepAliveRuleDialog
        open={ruleDialog.open}
        editingRule={ruleDialog.editing}
        interfaces={interfaces}
        profileOptions={profileSelectOptions}
        defaultProfile={selectedProfile}
        busy={busy}
        onSave={handleSaveKeepAliveRule}
        onCancel={() => setRuleDialog({ open: false, editing: null })}
      />

      <WhatsNewModal
        open={whatsNewOpen}
        loading={changelogLoading}
        changelog={changelog}
        onRetry={() => void handleOpenChangelog()}
        onLoadAll={() => void handleOpenChangelog()}
        onClose={handleCloseWhatsNew}
      />

      {isMobileLayout && (
        <MobileBottomDock
          activeTab={tab}
          onSelectGroup={handleSelectMobileGroup}
          hasUpdate={Boolean(availableUpdate)}
        />
      )}

      <ToastBanner toast={toast} onClose={() => setToast(null)} />
    </div>
  );
}
