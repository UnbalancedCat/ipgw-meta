import { CredentialHelp } from "./components/CredentialHelp";
import { suggestProfileName, providerLabels, canAutoQuery, manualChoice, purposeLabels, purposeOf, verifiedLogin } from "./lib/credentials";
import { CredentialChoice } from "./components/CredentialChoice";
import { Help } from "./components/Overlays";
import { AuthRecoveryCard } from "./components/AuthRecoveryCard";
import { HistorySettings } from "./components/HistorySettings";
import { HistoryCenter, SyncIndicator, initialView, type Memory } from "./components/HistoryCenter";
import { renewHistoryWindow } from "./lib/api";
import { discardOrphan, useVault } from "./lib/vault";
import { campusTime } from "./lib/history";
import { useAccountHistory } from "./lib/useAccountHistory";
import { paused, recovery, ruleTitle, triggerTargets, triggerResult } from "./lib/keepalive";
import React, { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import {
  Activity,
  AlertTriangle,
  ArrowUpRight,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Copy,
  Cpu,
  Download,
  FolderOpen,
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
  type ActivityEntry,
  type AuthStatus,
  type AuthRecovery,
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
  type ProfileChange,
  type CredentialPurpose,
  type QRLoginStatus,
  type QRPromptPayload,
  type QRProvider,
  type SelfUpdateStatus,
  type SMSCaptchaPayload,
  type SMSLoginStatus,
  type SystemInfo,
  type TrayMode,
  type TrayModeStatus,
} from "./lib/api";
import { uiVersion, uiUpdateState, type UIUpdateState } from "./lib/update";
import { formatBytes, formatDuration, formatMoney } from "./lib/utils";
import {
  Badge,
  Button,
  Card,
  ConfirmDialog,
  Input,
  Select,
  Switch,
  ToastBanner,
  type ToastMessage,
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
import { WhatsNewModal, BillingIntro, type Preview } from "./components/WhatsNewModal";
import { WebSecurityCard } from "./components/WebSecurityCard";
import { QrModal } from "./components/QrModal";
import { SmsModal } from "./components/SmsModal";
import { OneTimeLoginDialog, type OneTimeMode } from "./components/OneTimeLoginDialog";
import { DiagnosticsExport } from "./components/DiagnosticsExport";
import { LogsView } from "./components/LogsView";
import { TrayView } from "./tray/TrayView";


type ThemeMode = "system" | "light" | "dark";

interface PendingPromptAction {
  purpose: string;
  method: "password" | "key";
  profile: ProfileItem;
  login: boolean;
  run: (password?: string) => Promise<void>;
}

interface PendingConfirm {
  title: string;
  description: string;
  confirmLabel: string;
  destructive?: boolean;
  dontAskAgainLabel?: string;
  successors?: string[];
  run: (dontAskAgain?: boolean, successor?: string) => Promise<void>;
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
  const { isDev, versionText } = uiVersion(auth);
  const [tokenInput, setTokenInput] = useState("");
  const [authError, setAuthError] = useState("");

  const [tab, setTab] = useState<TabKey>("overview");
  const selectTab = useCallback((next: TabKey) => {
    swipeEntryRef.current = null;
    setTab(next);
  }, []);
  const [status, setStatus] = useState<GatewayStatus | null>(null);
  const [statusError, setStatusError] = useState<string>("");
  const [authRecovery, setAuthRecovery] = useState<AuthRecovery>();
  const coreRequest = useRef(0);
  const profileRequest = useRef(0);
  const [profileLoad, setProfileLoad] = useState<"loading" | "error" | "ready">("loading");
  useEffect(() => { try { localStorage.removeItem("ipgw_last_username"); } catch { /* storage disabled */ } }, []);
  const [profiles, setProfiles] = useState<ProfileItem[]>([]);
  const [selectedProfile, setSelectedProfile] = useState("");
  const followDefault = useRef(true);
  const selectProfile = (name: string) => {
    followDefault.current = false;
    setSelectedProfile(name);
  };
  const [keepAlive, setKeepAlive] = useState<KeepAliveSnapshot | null>(null);
  const defaultFollowers = keepAlive?.rules.filter(r=>r.rule.enabled && !r.rule.profile).map(r=>r.rule.name || r.rule.id) ?? [];
  const defaultImpact = defaultFollowers.length ? "更改默认配置将影响跟随默认项的自动重连规则，需重新确认。" + defaultFollowers.join("、") : "";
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
  const [toast, setToast] = useState<ToastMessage | null>(null);
  const [historyTarget, setHistoryTarget] = useState("");
  useEffect(() => {
    if (tab !== "settings" || !auth?.authenticated) setHistoryTarget("");
  }, [tab, auth?.authenticated]);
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
  const [addedSource, setAddedSource] = useState("");
  const [profileDialog, setProfileDialog] = useState<{ open: boolean; editing: ProfileItem | null; home?: boolean; reconnectUser?: string; syncUser?: string; suggestedName?: string }>({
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
  const [preferencesReady, setPreferencesReady] = useState(false);
  const [preview, setPreview] = useState<Preview>();
  const [billingIntro, setBillingIntro] = useState(false);
  const [introError, setIntroError] = useState(false);
  const logRequest = useRef(0);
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
        description: `${providerLabels[p.credential.provider]} · ${purposeLabels[purposeOf(p)]}${p.bind_ip ? ` · ${p.bind_ip}` : ""}${
          p.is_default ? " · 默认" : ""
        }`,
      })),
    [profiles]
  );

  const notify = useCallback((tone: "info" | "error", text: string, action?: ToastMessage["action"]) => {
    const next = { tone, text, action };
    setToast(next);
    window.setTimeout(() => setToast((cur) => (cur === next ? null : cur)), action ? 12000 : 5500);
  }, []);

  function openHistorySettings(account = "") {
    setHistoryTarget(account);
    selectTab("settings");
    requestAnimationFrame(() => requestAnimationFrame(() => {
      const section = document.getElementById("history-settings");
      section?.focus({ preventScroll: true });
      section?.scrollIntoView({ block: "start" });
    }));
  }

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
    const core = ++coreRequest.current;
    const request = ++profileRequest.current;
    const prefsRevision = prefsEventRevision.current;
    // Window controls also need the platform when profile or gateway data is unavailable.
    void api.getSystemInfo().then(info => { if(core===coreRequest.current)setSystemInfo(info); }).catch(() => {});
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
      if (core !== coreRequest.current) return;
      // Declaring a purpose refreshes just the profile list, not the rest of the snapshot.
      if (request === profileRequest.current) {
        setAuthRecovery(profRes.auth_recovery);
        setProfileLoad("ready");
        setProfiles(profRes.profiles);
        setSelectedProfile((cur) => {
          if (!followDefault.current && cur && profRes.profiles.some((p) => p.name === cur)) return cur;
          return profRes.default_profile || "";
        });
      }
      setKeepAlive(kaRes);
      setActivities(actRes.activities.slice().reverse());
      setAutostart(autoRes);
      if (prefsRevision === prefsEventRevision.current) {
        setPrefs(prefRes);
        setQrProvider(prefRes.default_qr_provider || "neu");
      }
      setInterfaces(ifaceRes.interfaces ?? []);
      if (logRes) setLogs(logRes);
      setPreferencesReady(true);
      if (!isDev && prefRes.auto_check_update !== false) void checkUIUpdate();
    } catch (e) {
      if (core !== coreRequest.current || (e instanceof ApiError && e.code === "session_changed")) return;
      if (e instanceof ApiError && e.status === 401) {
        setAuth((cur) => (cur ? { ...cur, authenticated: false } : cur));
      } else {
        setProfileLoad("error");
        notify("error", e instanceof Error ? e.message : "加载配置失败");
      }
    }
  }, [checkUIUpdate, isDev, notify]);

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

  const loginMethod = currentProfile && purposeOf(currentProfile) === "key" ? "key" : "password";

  function runWithPromptIfNeeded(
    purpose: string, action: (password?: string) => Promise<void>, loginMethod?: "password" | "key"
  ) {
    if (!currentProfile) {
      notify("error", "请先选择账号配置。");
      return;
    }
    const method = loginMethod ?? "password";
    if (manualChoice(currentProfile, method) === "stored") return void action();
    setPendingPrompt({ purpose, profile: currentProfile, method, login: !!loginMethod, run: action });
  }

  const history = useAccountHistory(currentProfile, Boolean(auth?.authenticated), notify);
  const {account, setAccount, busy: accountLoading} = history;
  const vault = useVault(Boolean(auth?.authenticated) && !isTrayRoute, profiles, notify);
  const [historyView, setHistoryView] = useState(initialView);
  const activeHistory = vault.list.find(a => a.user === currentProfile?.username);
  const historyIdentity = JSON.stringify([auth?.authenticated, currentProfile?.name, activeHistory?.id, vault.storage, activeHistory?.policy.data_revision ?? activeHistory?.policy.revision]);
  const historyMemory = useMemo<Memory>(() => ({}), [historyIdentity]);
  useLayoutEffect(() => setHistoryView(initialView), [historyIdentity]);
  const recent = vault.list.find(a => a.user === currentProfile?.username && !a.policy.archived)?.recent;
  const summary = recent && (!account || recent.observed > Date.parse(account.observed_at)) ? {
    identity: {username:currentProfile?.username,name:""},
    package: {used_traffic_bytes:recent.value,balance:recent.balance == null ? undefined : {currency:"CNY", minor_units:recent.balance},overdue:recent.overdue},
    online_session_count: recent.devices ?? 0, observed_at:new Date(recent.observed).toISOString(),
  } : account;
  const activeUser = useRef("");
  const deviceRequest = useRef(0);

  useLayoutEffect(() => {
    activeUser.current = currentProfile?.username ?? "";
    deviceRequest.current++;
    setSessions([]);
    setSessionsLoading(false);
    sessionsAutoLoadedRef.current = false;
    setPendingPrompt(null);
    if (!auth?.authenticated) {
      followDefault.current = true;
      coreRequest.current++;
      profileRequest.current++;
      setAuthRecovery(undefined);
      setProfileLoad("loading");
      setPreferencesReady(false);
      setProfiles([]);
      setSelectedProfile("");
      setStatus(null);
    }
  }, [history.scope, auth?.authenticated]);

  useEffect(() => {
    const end = () => setAuth((prev) => prev?.authenticated ? { ...prev, authenticated: false } : prev);
    window.addEventListener("ipgw-session-ended", end);
    return () => window.removeEventListener("ipgw-session-ended", end);
  }, []);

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
    es.addEventListener("history_changed", (event) => {
      window.dispatchEvent(new Event("history-local"));
      try {
        const {data} = JSON.parse((event as MessageEvent).data);
        if (data?.profiles) void loadCoreData();
      } catch { /* A later snapshot will refresh the profile list. */ }
    });
    es.addEventListener("history_sync", () => window.dispatchEvent(new Event("history-progress")));
    es.addEventListener("dashboard_data", (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data);
        if (!parsed?.data?.summary || (activeUser.current && parsed.data.summary.identity?.username !== activeUser.current)) return;
        setAccount(parsed.data.summary);
        window.dispatchEvent(new Event("history-local"));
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
      return res;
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
      setOneTimeDialog({ mode: "sms", bindIP: bindIPOverride });
      return;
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

  // Do not open self-service while displaying saved bills.
  useEffect(() => {
    if (tab !== "overview" || isTrayRoute || !auth?.authenticated || status?.session !== "online"
      || status.summary || account || !currentProfile || !canAutoQuery(currentProfile)
      || (status.username && currentProfile.username !== status.username)) return;
    void history.summary(undefined, false, true);
  }, [tab, isTrayRoute, auth?.authenticated, status?.session, status?.summary, status?.username, account, history.scope, currentProfile?.purpose, currentProfile?.keyring_sync]);

  const handleLoginClick = (method: "password" | "key" | "qr") => {
    if (!selectedProfile) {
      if ((method === "password" || method === "key") && !auth?.secure_credential_transport) {
        notify("error", "当前连接不允许输入密码或 IPGW Key。请使用 HTTPS、本机回环地址或扫码登录。");
        return;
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
    runWithPromptIfNeeded(method === "key" ? "IPGW Key 登录" : "校园网登录",
      async (pw) => { await executeLogin(method, false, pw); }, method);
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

    const result = await executeLogin(payload.mode, false, payload.secret, undefined, payload.username, payload.bindIP);
    if (!result) return;
    if (!verifiedLogin(result.outcome, result.status, payload.username)) {
      if (payload.rememberAsProfile) notify("info", result.outcome === "already_online"
        ? "账号已在线，本次未验证凭据，未保存配置。" : "未确认登录结果，未保存配置。");
      return;
    }
    if (payload.rememberAsProfile && payload.secret && payload.profileName) {
      try {
        await api.upsertProfile({
          name: payload.profileName,
          create_only: true,
          purpose: payload.mode,
          username: payload.username,
          provider: auth?.desktop_mode ? "keyring" : "file",
          reference: "",
          secret: payload.secret,
          bind_ip: payload.bindIP,
          default_if_first: true,
        });
        await loadCoreData();
        notify("info", `已保存账号配置 ${payload.profileName}`);
      } catch (e) {
        notify("error", `登录已完成，但保存账号配置失败：${e instanceof Error ? e.message : "未知错误"}`);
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
    const switching = targets.filter((item) => item.rule.auto_switch && (id || !item.pause_reason));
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

  const handleSaveKeepAliveRule = async (rule: KeepAliveRule, authorization?: ProfileItem) => {
    setBusy(true);
    try {
      const isEdit = Boolean(ruleDialog.editing);
      const source = authorization ? await declarePassword(authorization) : undefined;
      if (source && !source.binding) throw new Error("请重新确认目标配置。");
      const snap = await api.upsertKeepAliveRule({
        ...rule,
        ...(source && { authorize: true, binding: source.binding }),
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

  function profileFeedback(result: ProfileChange, success: string) {
    const history = result.history_sync;
    const cleanup = result.cleanup_warning ? " 旧凭据可能仍在原处，确认不再共用后请手动清理。" : "";
    if (history || result.reconnect_paused) {
      const changes = [
        history === "archived" ? "自动同步已关闭，历史已归档" : history ? "自动同步已暂停" : "",
        result.reconnect_paused ? "自动重连已暂停" : "",
      ].filter(Boolean);
      notify("error", changes.join("，") + (history === "archived" ? "。" : "，请重新授权。") + cleanup,
        history ? {label: "前往设置", run: () => openHistorySettings(result.history_account)}
          : {label: "查看重连", run: () => selectTab("reconnect")});
    } else notify("info", success+cleanup);
  }

  // Declaring a purpose is a separate action from authorizing a background task.
  async function declarePassword(profile: ProfileItem) {
    if (purposeOf(profile) === "password") return profile;
    if (!profile.binding || profile.purpose_unavailable || purposeOf(profile) === "key" || profile.credential.provider === "prompt")
      throw new Error("请先在账号配置中确认凭据用途。");
    const result = await api.setProfilePurpose(profile.name, profile.binding, "password");
    const request = ++profileRequest.current;
    const {profiles: fresh, auth_recovery} = await api.listProfiles();
    if (request === profileRequest.current) {
      setAuthRecovery(auth_recovery);
      setProfiles(fresh);
    }
    if (result.history_sync || result.reconnect_paused) {
      await vault.reload();
      profileFeedback(result, "");
    }
    const next = fresh.find(p => p.name === profile.name && p.username === profile.username);
    if (!next || purposeOf(next) !== "password" || next.credential.provider !== profile.credential.provider ||
        (next.credential.reference ?? "") !== (profile.credential.reference ?? "") || next.bind_ip !== profile.bind_ip)
      throw new Error("账号配置已变化，请重新确认。");
    return next;
  }

  const handleSaveProfileDialog = async (payload: {
    name: string;
    username: string;
    provider: "env" | "file" | "keyring" | "prompt";
    purpose: CredentialPurpose;
    reference: string;
    secret?: string;
    bind_ip: string;
    set_default: boolean;
  }) => {
    setBusy(true);
    try {
      const { editing, syncUser, home, reconnectUser } = profileDialog;
      const result = await api.upsertProfile({
        ...payload, binding: editing?.binding, create_only: !editing, default_if_first: !syncUser && !reconnectUser && !editing, username: syncUser ?? payload.username, set_default: !syncUser && payload.set_default,
        purpose: editing?.purpose_unavailable ? undefined : payload.purpose,
        switch: editing?.switch, qr_provider: editing?.qr_provider,
      });
      setProfileDialog({ open: false, editing: null });
      await loadCoreData();
      if (reconnectUser) selectTab("reconnect");
      if (home) { selectProfile(payload.name); void refreshStatus(payload.name); }
      if (editing || syncUser) await vault.reload();
      if (syncUser) { setAddedSource(payload.name); openHistorySettings(vault.list.find(a=>a.user===syncUser)?.id); }
      profileFeedback(result, syncUser ? "已保存同步配置。请核对同步范围后确认授权。"
        : editing ? "已更新配置 " + payload.name : "已保存配置 " + payload.name);
    } catch (err) {
      if (err instanceof ApiError && (err.status >= 500 || err.status === 409)) {
        if (["purpose_save_failed","commit_uncertain"].includes(err.code)) setProfileDialog({open:false,editing:null});
        await loadCoreData();
        await vault.reload();
      }
      notify("error", err instanceof Error ? err.message : "保存配置失败");
    } finally {
      setBusy(false);
    }
  };

  const openReleaseNotes = useCallback((simulation?: Preview) => {
    ++logRequest.current;
    setChangelog({ current_version: versionText, should_show_whats_new: false, releases: [] });
    setChangelogLoading(false);
    setPreview(simulation);
    setWhatsNewOpen(true);
  }, [versionText]);

  const loadOlderReleases = async () => {
    const requestID = ++logRequest.current;
    setChangelogLoading(true);
    try {
      const { releases, error } = await api.getChangelog(false);
      if (requestID === logRequest.current) setChangelog(cur => cur && { ...cur, releases, error });
    } catch {
      if (requestID === logRequest.current) setChangelog(cur => cur && { ...cur, error: "请稍后重试" });
    } finally {
      if (requestID === logRequest.current) setChangelogLoading(false);
    }
  };

  const handleCloseWhatsNew = () => {
    ++logRequest.current;
    setWhatsNewOpen(false);
    setChangelog(null);
    setPreview(undefined);
    if (changelog?.claim && !preview && !isDev) {
      void api.markChangelogSeen("seen", changelog.claim).catch(() =>
        notify("error", "未能保存已读状态，下次启动将再次展示。"));
    }
  };

  function dismissBillingIntro() {
    setBillingIntro(false);
    void api.markChangelogSeen("dismiss_billing").catch(() =>
      notify("error", "未能保存账单引导偏好，下次可能再次展示。"));
  }

  const executeLoadSessions = useCallback(
    async (password?: string, silent = false) => {
      const request = ++deviceRequest.current;
      setSessionsLoading(true);
      try {
        const res = await api.listSessions(selectedProfile || undefined, password, silent);
        if (deviceRequest.current !== request) return;
        setSessions(res.sessions ?? []);
        if (!silent) {
          notify("info", `已拉取 ${(res.sessions ?? []).length} 台在线设备`);
        }
      } catch (err) {
        if (deviceRequest.current === request && !silent) {
          notify("error", err instanceof Error ? err.message : "加载在线设备失败");
        }
      } finally {
        if (deviceRequest.current === request) setSessionsLoading(false);
      }
    },
    [selectedProfile, notify]
  );

  useEffect(() => {
    if (
      tab === "sessions" &&
      !sessionsAutoLoadedRef.current &&
      currentProfile &&
      canAutoQuery(currentProfile)
    ) {
      sessionsAutoLoadedRef.current = true;
      void executeLoadSessions(undefined, true);
    }
  }, [tab, currentProfile, executeLoadSessions]);

  const handleLoadSessionsClick = () => {
    sessionsAutoLoadedRef.current = true;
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

  const handleLoadAccountClick = (force = true) =>
    runWithPromptIfNeeded("查询账户套餐与余额", (pw) => history.summary(pw, force));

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
    if (isDev) {
      notify("info", "开发版，已视为最新");
      return;
    }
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

  const credentialDialog = pendingPrompt && (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 p-0 sm:p-4 backdrop-blur-xs">
      <Card className="w-full sm:max-w-sm rounded-t-2xl rounded-b-none sm:rounded-xl p-5 safe-bottom-sheet max-h-[88dvh] overflow-y-auto space-y-4">
        <h3 className="text-sm font-semibold">{pendingPrompt.login ? "本次网关登录" : pendingPrompt.purpose}</h3>
        <CredentialChoice profile={pendingPrompt.profile} method={pendingPrompt.method}
          login={pendingPrompt.login} secure={!!auth?.secure_credential_transport}
          confirmLabel="确认继续" onCancel={() => setPendingPrompt(null)}
          onConfirm={async (password, remember, method) => {
            setPendingPrompt(null);
            try {
              if (pendingPrompt.login && method) {
                await executeLogin(method, false, password);
                return;
              }
              if (remember) await declarePassword(pendingPrompt.profile);
              await pendingPrompt.run(password);
            } catch (e) {
              notify("error", e instanceof Error ? e.message : "请检查凭据用途后重试。");
            }
          }}
        />
      </Card>
    </div>
  );

  const isMainMiniMode = !isTrayRoute && Boolean(auth?.desktop_mode) && prefs.window_mode === "mini";
  const isMobileLayout = (!auth?.desktop_mode && mobileViewport) || isMobilePreview;
  const overlayOpen = qrOpen || smsOpen || oneTimeDialog !== null ||
    pendingPrompt !== null || pendingConfirm !== null || profileDialog.open ||
    ruleDialog.open || whatsNewOpen || advancedSettingsOpen || logoutMenuOpen;
  const historyConfigured = vault.list.some(a => !a.policy.archived &&
    (a.policy.auto || Object.keys(a.policy.months).length > 0));
  const introReady = auth?.authenticated && preferencesReady && !isTrayRoute && !isMainMiniMode &&
    !overlayOpen && !introError && profileLoad === "ready" && !vault.loading && !vault.readError &&
    vault.storage === "ready" && systemInfo?.data_directory_state !== "invalid";
  const readyRef = useRef(introReady);
  readyRef.current = introReady;
  useEffect(() => {
    if (!auth?.authenticated) {
      changelogCheckedRef.current = false;
      setWhatsNewOpen(false);
      setBillingIntro(false);
      setChangelog(null);
      return;
    }
    if (!introReady) return;
    let retry: number | undefined;
    let disposed = false;
    const later = (delay: number) => {
      changelogCheckedRef.current = false;
      if (!disposed) retry = window.setTimeout(check, delay);
    };
    const check = () => {
      if (document.hidden || changelogCheckedRef.current) return;
      window.clearTimeout(retry);
      changelogCheckedRef.current = true;
      if (isDev) {
        void api.claimDevPreview().then(({ show, deferred }) => {
          if (deferred) later(3000);
          else if (show && readyRef.current) openReleaseNotes("upgrade");
        }).catch(() => { changelogCheckedRef.current = false; setIntroError(true); });
        return;
      }
      void api.getChangelog(true).then((res) => {
        if (res.deferred || res.claimed_elsewhere) return later(res.deferred ? 3000 : 16000);
        if (!readyRef.current || document.hidden) {
          if (res.claim) void api.markChangelogSeen("release", res.claim).catch(() => {});
          later(1000);
          return;
        }
        setIntroError(false);
        setBillingIntro(!!res.billing_intro);
        if (res.should_show_whats_new && res.claim) {
          setPreview(undefined);
          setChangelog(res);
          setChangelogLoading(false);
          setWhatsNewOpen(true);
        }
      }).catch(() => {
        changelogCheckedRef.current = false;
        setIntroError(true);
      });
    };
    check();
    window.addEventListener("focus", check);
    document.addEventListener("visibilitychange", check);
    return () => {
      disposed = true;
      window.clearTimeout(retry);
      window.removeEventListener("focus", check);
      document.removeEventListener("visibilitychange", check);
    };
  }, [auth?.authenticated, introReady, isDev, openReleaseNotes, notify]);

  useEffect(() => {
    const id = changelog?.claim;
    if (!id || !whatsNewOpen) return;
    let live = true;
    const abandon = () => {
      if (!live) return;
      live = false;
      setWhatsNewOpen(false);
      setChangelog(null);
      changelogCheckedRef.current = false;
      void api.markChangelogSeen("release", id).catch(() => {});
    };
    const renew = () => {
      if (document.hidden) return abandon();
      void api.markChangelogSeen("renew", id).catch(abandon);
    };
    const timer = window.setInterval(renew, 15000);
    window.addEventListener("pagehide", abandon);
    document.addEventListener("visibilitychange", renew);
    if (isMainMiniMode) abandon();
    return () => {
      live = false;
      window.clearInterval(timer);
      window.removeEventListener("pagehide", abandon);
      document.removeEventListener("visibilitychange", renew);
    };
  }, [changelog?.claim, whatsNewOpen, isMainMiniMode]);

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
              <p className="text-xs text-muted-foreground">请输入部署者设置的 WebUI 管理令牌，请勿填写学校密码或 IPGW Key。</p>
            </div>
          </div>
          <form onSubmit={handleAuthSubmit} className="space-y-3">
            <Input
              type="password"
              placeholder="WebUI 管理令牌 (IPGW_WEB_TOKEN)"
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
          onSelectProfile={selectProfile}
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
          onLogin={() => handleLoginClick(loginMethod)}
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
        {credentialDialog}
        <ProfileEditDialog
        open={profileDialog.open}
        profile={profileDialog.editing}
        syncUser={profileDialog.syncUser || profileDialog.reconnectUser}
        reconnect={!!profileDialog.reconnectUser}
        first={!profiles.length}
        onlineUser={!profiles.length && status?.session==="online" ? status.username : undefined}
        defaultImpact={defaultImpact}
        suggestedName={profileDialog.suggestedName || suggestProfileName(profiles)}
        keyringSync={!!auth.keyring_sync}
        interfaces={interfaces}
        runtimeMode={auth.desktop_mode ? "desktop" : systemInfo?.runtime_mode}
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
        addPassword={username => {
          setRuleDialog({open:false,editing:null});
          setProfileDialog({open:true,editing:null,reconnectUser:username,suggestedName:suggestProfileName(profiles)});
        }}
        profiles={profiles}
        reason={keepAlive?.rules.find(item => item.rule.id === ruleDialog.editing?.id)?.pause_reason}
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
        desktop={!!auth.desktop_mode}
        canSaveSecret={Boolean(auth.secure_credential_transport)}
        suggestedName={suggestProfileName(profiles)}
        onlineUser={status?.session==="online" ? status.username : undefined}
        defaultUsername={
          currentProfile?.username || ""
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
        successors={pendingConfirm?.successors}
        onConfirm={(dontAskAgain,successor) => {
          const action = pendingConfirm;
          setPendingConfirm(null);
          if (action) void action.run(dontAskAgain,successor);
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
  const availableUpdate = !isDev && updateCheck?.kind === "available" ? updateCheck.version : "";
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
          <Button size="sm" variant="outline" onClick={() => openReleaseNotes()}>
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
            <span className="font-mono text-muted-foreground">{versionText}</span>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {isDev ? <Badge tone="success">开发版，已视为最新</Badge> : updateCheck?.kind === "error" ? (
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
      <SyncIndicator vault={vault} />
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
              ? "px-3 pt-[calc(4.25rem+env(safe-area-inset-top,0px))] pb-28 scroll-pt-[calc(4.25rem+env(safe-area-inset-top,0px))] scroll-pb-28"
              : `px-5 md:px-6 pb-6 ${auth.desktop_mode ? "pt-1" : "pt-5"}`
          }`}
        >
        <div ref={mainTabContentRef} className="max-w-5xl w-full mx-auto space-y-5">
        {introError && systemInfo?.data_directory_state !== "invalid" && (
          <Card className="p-4 text-sm space-y-2" role="alert">
            <p>无法读取或保存本机更新记录。请保留原文件，检查配置目录和 webui-state.json 后重启。</p>
            <Button size="sm" variant="outline" onClick={() => setIntroError(false)}>重新检查</Button>
          </Card>
        )}
        {systemInfo?.data_directory_state === "invalid" && (
          <Card className="p-5 space-y-3 text-sm" role="alert">
            <strong>配置目录权限异常</strong>
            <p>当前目录无法安全保存账号配置。</p>
            <details className="text-muted-foreground">
              <summary className="cursor-pointer">查看修复步骤</summary>
              <p className="mt-2">先退出其他实例，保留原目录和所有文件。使用新的配置路径启动，让程序创建尚不存在的目录。也可由本机管理员检查目录归属、链接和访问权限，修复后重新启动。</p>
              {systemInfo.os === "windows" && <p>在目录属性的「安全 → 高级」中检查所有者与继承，确保目录归本人所有，禁用继承并仅允许本人完全控制。不要删除配置或凭据文件。</p>}
              <code className="break-all">{systemInfo.config_dir}</code>
            </details>
            <Button size="sm" variant="outline" onClick={() => {void loadCoreData(); void refreshStatus();}}>重新检查</Button>
          </Card>
        )}
        {profileLoad==="error" && systemInfo?.data_directory_state!=="invalid" &&
          <Card className="p-4 text-sm" role="alert">账号配置读取失败。 <Button size="sm" onClick={()=>void loadCoreData()}>重新检查</Button></Card>}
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
                {profileLoad==="loading" && <div role="status" className="text-xs text-muted-foreground">正在读取账号配置…</div>}
                {profileLoad==="ready" && profiles.length===0 && online &&
                  <Button size="sm" onClick={()=>setProfileDialog({open:true,editing:null,home:true})}><Plus size={14}/>添加账号配置</Button>}
                {/* Primary Row: Mobile stacks full-width Select + 2-col actions; Desktop keeps single adaptive row */}
                <div className={isMobileLayout ? "space-y-2" : "flex items-center gap-2 min-w-0"}>
                  {profiles.length>0 && profileLoad==="ready" && <div className={isMobileLayout ? "flex items-center gap-2" : "contents"}>
                    <span className={`text-xs text-muted-foreground shrink-0 ${isMobileLayout ? "" : "hidden @[430px]:inline"}`}>
                      目标配置
                    </span>
                    <Select
                      value={selectedProfile}
                      onValueChange={(val) => {
                        selectProfile(val);
                        void refreshStatus(val);
                      }}
                      options={profileSelectOptions}
                      placeholder="选择账号配置"
                      disabled={profiles.length === 0}
                      className="h-8 flex-1 min-w-32"
                    />
                  </div>}
                  <div className={isMobileLayout ? "grid grid-cols-2 gap-2" : "contents"}>
                    {profiles.length>0 && profileLoad==="ready" && <Button
                      size="sm"
                      className={isMobileLayout ? "w-full justify-center" : undefined}
                      onClick={() => handleLoginClick(loginMethod)}
                      disabled={busy || !selectedProfile}
                    >
                      <LogIn className="h-3.5 w-3.5 shrink-0" />
                      {loginMethod === "key" ? "IPGW Key 登录" : currentProfile?.credential.provider === "prompt" ? (
                        "临时输入登录"
                      ) : isMobileLayout ? (
                        "托管登录"
                      ) : (
                        <span>
                          <span className="hidden @[520px]:inline">托管</span>登录
                        </span>
                      )}
                    </Button>}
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
                {profileLoad==="ready" && <div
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
                        : "text-xs font-medium text-muted-foreground shrink-0 pr-1 inline"
                    }
                  >
                    临时登录 <CredentialHelp desktop={!!auth.desktop_mode}/>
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
                      variant={profiles.length || online ? "ghost" : "primary"}
                      className={`${
                        isMobileLayout ? "w-full" : "flex-1 @[540px]:flex-none px-2.5 @[540px]:px-3"
                      } justify-center border border-border/60 hover:bg-background`}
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
                      onClick={() => setOneTimeDialog({ mode: "password", allowModeSwitch: true })}
                      disabled={busy}
                    >
                      <LogIn className="h-3.5 w-3.5 shrink-0" />
                      密码登录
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
                      IPGW Key 登录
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
                </div>}
                {profileLoad==="ready" && !profiles.length && !online && <div className="flex flex-wrap gap-2 justify-between items-center text-xs text-muted-foreground">
                  经常在这台设备上使用？
                  <Button variant="ghost" size="sm" onClick={()=>setProfileDialog({open:true,editing:null,home:true})}>添加账号配置 →</Button>
                </div>}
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

        {tab === "profiles" && profileLoad==="ready" && (
          <Card className="p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-semibold">已保存的账号配置（不含明文密码）</h2>
                <p className="text-xs text-muted-foreground">
                  管理账号、凭据保存方式和网络出口。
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
                  添加常用账号后，无需每次填写学号或工号。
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
                        {p.credential.provider === "prompt" ? "每次临时输入" : (p.purpose_unavailable ? "用途不可用" : purposeLabels[purposeOf(p)])} · {providerLabels[p.credential.provider]}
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
                          onClick={() => setPendingConfirm({
                            title:"设为默认配置",
                            description:"将「"+p.name+"」设为默认。"+defaultImpact,
                            confirmLabel:"设为默认", run:async () => {
                            setBusy(true);
                            try {
                              const result = await api.setDefaultProfile(p.name);
                              await loadCoreData();
                              profileFeedback(result, `已将 ${p.name} 设为默认`);
                            } catch (err) {
                              notify("error", err instanceof Error ? err.message : "设置默认失败");
                            } finally {
                              setBusy(false);
                            }
                          }})}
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
                        title="删除配置"
                        aria-label={"删除配置 " + p.name}
                        onClick={() =>
                          setPendingConfirm({
                            title: `删除配置 ${p.name}？`,
                            successors: p.is_default ? profiles.filter(other=>other.name!==p.name).map(other=>other.name) : undefined,
                            description: (p.is_default ? defaultImpact : "") + (keepAlive?.rules.some(r=>r.rule.enabled && r.rule.profile===p.name) ? "相关自动重连规则将暂停。" : "") + (vault.list.some(a => a.user === p.username && a.policy.auto && a.policy.profile === p.name)
                              ? profiles.some(other => other.username === p.username && other.name !== p.name)
                                ? "此配置正用于自动同步。删除后保留历史并暂停同步，需要在「账单与历史」重新授权。"
                                : "这是该账号最后一个配置。删除后自动同步关闭，历史默认归档。恢复时需添加同账号配置并重新关联。"
                              : "仅移除配置引用。最后一个关联配置移除时，历史默认归档，自动同步停止。可在设置与安全中删除归档。"),
                            confirmLabel: "确认删除",
                            destructive: true,
                            dontAskAgainLabel: vault.list.some(a=>a.user===p.username && !a.policy.archived && a.profiles?.length===1 && Object.keys(a.policy.months).length>0) ? "同时永久删除该账号的本机历史" : undefined,
                            run: async (removeHistory, successor) => {
                              setBusy(true);
                              try {
                                const result = await api.deleteProfile(p.name,successor);
                                await loadCoreData();
                                if (removeHistory) {
                                  await discardOrphan(p.username);
                                  await vault.reload();
                                  notify("info", result.history_sync ? "配置和本机历史已删除，自动同步已关闭。" : "配置和本机历史已删除。");
                                } else {
                                  profileFeedback(result, "已删除 " + p.name);
                                }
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
                  {loginMethod==="key" ? "IPGW Key 仅用于网关登录。请扫码或临时输入密码。" : "查询并管理已登录终端"}
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <Select
                  value={selectedProfile}
                  onValueChange={selectProfile}
                  options={profileSelectOptions}
                  placeholder="选择配置"
                  disabled={profiles.length === 0}
                  className="h-8 min-w-44"
                />
                <Button size="sm" variant="outline" onClick={handleLoadSessionsClick} disabled={sessionsLoading || !currentProfile || (loginMethod==="key" && !auth.secure_credential_transport)}>
                  <RefreshCw className={`h-3.5 w-3.5 ${sessionsLoading ? "animate-spin" : ""}`} />
                  {loginMethod==="key" ? "本次输入密码" : "查询在线设备"}
                </Button>
                <Button size="sm" variant="outline" onClick={() => void startDashboardQRFetch()} disabled={sessionsLoading || !currentProfile}>
                  <QrCode className="h-3.5 w-3.5" />
                  扫码查询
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
            {billingIntro && !historyConfigured && !vault.loading && !vault.readError && (
              <BillingIntro close={dismissBillingIntro} settings={() => {
                dismissBillingIntro();
                openHistorySettings(activeHistory?.id);
              }} />
            )}
            {/* Top Card: Standalone Account Package Summary */}
            <Card className="p-5 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 className="text-sm font-semibold">套餐总览</h2>
                  <p className="text-xs text-muted-foreground">
                    {summary ? "套餐快照 · "+campusTime(summary.observed_at) : loginMethod==="key" ? "IPGW Key 仅用于网关登录。请扫码或本次输入密码。" : "查询需要统一身份认证密码或扫码。"}
                  </p>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <Select
                    value={selectedProfile}
                    onValueChange={selectProfile}
                    options={profileSelectOptions}
                    placeholder="选择配置"
                    disabled={profiles.length === 0}
                    className="h-8 min-w-44"
                  />
                  <Button size="sm" variant="outline" onClick={() => void startDashboardQRFetch()} disabled={accountLoading || !currentProfile}>
                    <QrCode className="h-3.5 w-3.5" />
                    扫码查询
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => handleLoadAccountClick(true)}
                    disabled={accountLoading || !currentProfile || (loginMethod==="key" && !auth.secure_credential_transport)}
                  >
                    <RefreshCw className={`h-3.5 w-3.5 ${accountLoading ? "animate-spin" : ""}`} />
                    {loginMethod==="key" ? "本次输入密码" : "刷新总览"}
                  </Button>
                </div>
              </div>

              {!summary ? (
                <p className="text-xs text-muted-foreground py-4 text-center">
                  {loginMethod==="key" ? "点击「本次输入密码」或「扫码查询」查看套餐。" : "点击「刷新总览」或「扫码查询」查询当前套餐、流量与余额"}
                </p>
              ) : (
                <div className="grid grid-cols-2 @[560px]:grid-cols-4 gap-3">
                  <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                    <div className="text-[11px] text-muted-foreground">账号 / 姓名</div>
                    <div className="mt-1 text-sm font-semibold font-mono tabular-nums truncate">
                      {summary.identity.username || "--"}
                    </div>
                    {summary.identity.name && (
                      <div className="text-xs text-muted-foreground truncate">
                        {summary.identity.name}
                      </div>
                    )}
                  </div>
                  <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                    <div className="text-[11px] text-muted-foreground">套餐已用流量</div>
                    <div className="mt-1 text-sm font-semibold tabular-nums truncate">
                      {formatBytes(summary.package.used_traffic_bytes)}
                    </div>
                  </div>
                  <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                    <div className="text-[11px] text-muted-foreground">账户余额</div>
                    <div className="mt-1 text-sm font-semibold tabular-nums truncate">
                      {formatMoney(summary.package.balance)}
                    </div>
                  </div>
                  <div className="rounded-lg bg-muted/50 p-3 min-w-0">
                    <div className="text-[11px] text-muted-foreground">在线设备数</div>
                    <div className="mt-1 flex items-center gap-2 text-sm font-semibold tabular-nums">
                      <span>{summary.online_session_count} 台</span>
                      {summary.package.overdue && <Badge tone="danger">欠费</Badge>}
                    </div>
                  </div>
                </div>
              )}
            </Card>

            <Card className="min-w-0 p-3 sm:p-5">
              <HistoryCenter memory={historyMemory} vault={vault} profile={currentProfile} declarePassword={declarePassword} secure={!!auth.secure_credential_transport} view={historyView} change={setHistoryView} />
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
                            : item.pause_reason
                              ? (item.wake_retry ? "系统唤醒后最多自动重试一次。" : "请手动处理，网络变化不会自动重试。") + "关闭规则可释放出口。"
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
                        onClick={() => item.pause_reason === "reauthorize"
                          ? setRuleDialog({ open: true, editing: item.rule })
                          : requestCheck(item.rule.id)}
                      >
                        <RefreshCw className={`h-3.5 w-3.5 ${triggeringRule === item.rule.id ? "animate-spin" : ""}`} />
                        {item.pause_reason === "reauthorize" ? "重新授权" : "检查并重连"}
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
                      <Help label="启动时不弹出主窗口，直接驻留系统托盘">启动时不弹出主窗口，直接驻留系统托盘</Help>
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
                      <Help label="开启时点击关闭按钮隐藏到托盘；关闭则直接退出应用">开启时点击关闭按钮隐藏到托盘；关闭则直接退出应用</Help>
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
                    <Help label="切换应用界面浅色、深色或跟随系统外观">切换应用界面浅色、深色或跟随系统外观</Help>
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
                    <Help label="全局扫码登录默认展示的二维码类型，扫码弹窗内仍可临时切换">全局扫码登录默认展示的二维码类型，扫码弹窗内仍可临时切换</Help>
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
                    <Help label="控制内存缓冲与手动磁盘日志记录的最低采集级别，不含任何敏感凭据">控制内存缓冲与手动磁盘日志记录的最低采集级别，不含任何敏感凭据</Help>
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

                {!isDev && (
                <div className="flex items-center justify-between gap-3 px-5 py-3.5">
                  <div className="flex items-center gap-1.5">
                    <span className="font-medium">启动时自动检查更新</span>
                    <Help label="启动时静默检查新版本并在侧边栏显示提示圆点，不会自动重启">启动时静默检查新版本并在侧边栏显示提示圆点，不会自动重启</Help>
                  </div>
                  <Switch
                    checked={prefs.auto_check_update !== false}
                    ariaLabel="切换启动时自动检查更新"
                    onCheckedChange={(next) => void handleSavePrefs({ ...prefs, auto_check_update: next })}
                  />
                </div>
                )}

                <div className="flex items-center justify-between gap-3 px-5 py-3.5">
                  <div className="flex items-center gap-1.5">
                    <span className="font-medium">注销 / 全部注销前二次确认</span>
                    <Help label="开启后，在首页执行注销或本机全部注销前会弹出确认窗口；在弹窗勾选「不再提醒」后可在此重新开启">开启后，在首页执行注销或本机全部注销前会弹出确认窗口；在弹窗勾选「不再提醒」后可在此重新开启</Help>
                  </div>
                  <Switch
                    checked={prefs.confirm_before_logout !== false}
                    ariaLabel="切换注销前二次确认"
                    onCheckedChange={(next) => void handleSavePrefs({ ...prefs, confirm_before_logout: next })}
                  />
                </div>
              </div>
            </Card>

            {authRecovery && (
              <AuthRecoveryCard
                key={authRecovery.revision ?? authRecovery.state}
                recovery={authRecovery}
                notify={notify}
                reload={async () => { await Promise.all([loadCoreData(), vault.reload()]); }}
              />
            )}

            <HistorySettings
              keyringSync={!!auth.keyring_sync}
              declarePassword={declarePassword}
              addedSource={addedSource} onSourceSelected={()=>setAddedSource("")}
              editProfile={editing => setProfileDialog({ open: true, editing })}
              secure={!!auth.secure_credential_transport}
              profiles={profiles}
              current={currentProfile}
              vault={vault}
              id={historyTarget}
              choose={setHistoryTarget}
              addSource={(syncUser) => {
                const names = new Set(profiles.map(p => p.name));
                let suggestedName = "history-sync";
                for (let suffix = 2; names.has(suggestedName); suffix++) suggestedName = "history-sync-" + suffix;
                setProfileDialog({ open: true, editing: null, syncUser, suggestedName });
              }}
            />

            {isDev && (
              <Card className="p-5 space-y-3">
                <h2 className="font-semibold text-sm">开发调试</h2>
                <div className="flex items-center gap-3 flex-wrap text-xs">
                  <span className="mr-auto">启动时演示新版本体验</span>
                  <Switch
                    ariaLabel="启动时演示新版本体验"
                    checked={prefs.dev_history_preview !== false}
                    onCheckedChange={(next) => void handleSavePrefs({ ...prefs, dev_history_preview: next })}
                  />
                </div>
                <div className="flex flex-wrap gap-2">
                  <Button size="sm" variant="outline" onClick={() => openReleaseNotes("fresh")}>首次安装</Button>
                  <Button size="sm" variant="outline" onClick={() => openReleaseNotes("upgrade")}>老用户升级</Button>
                  <Button size="sm" variant="outline" onClick={() => openReleaseNotes("billing")}>账单引导</Button>
                </div>
              </Card>
            )}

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
                      {systemInfo.data_directory_state === "uninitialized" ? "配置目录尚未初始化" : systemInfo.data_writable ? "配置目录可写" : "目录不可写"}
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
                  void api.authStatus().then((st) => {
                    if (!st.authenticated) renewHistoryWindow();
                    setAuth(st);
                  }).catch(() => {});
                }}
              />
            )}

            {auth.auth_required && (
              <Card className="p-5 flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h2 className="text-sm font-semibold">WebUI 会话</h2>
                  <p className="text-xs text-muted-foreground">
                    退出当前浏览器的控制台登录状态，下次访问需重新输入 WebUI 管理令牌。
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
        desktop={!!auth.desktop_mode}
        canSaveSecret={Boolean(auth.secure_credential_transport)}
        suggestedName={suggestProfileName(profiles)}
        onlineUser={status?.session==="online" ? status.username : undefined}
        defaultUsername={
          currentProfile?.username || ""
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
        successors={pendingConfirm?.successors}
        onConfirm={(dontAskAgain,successor) => {
          const action = pendingConfirm;
          setPendingConfirm(null);
          if (action) void action.run(dontAskAgain,successor);
        }}
      />

      {credentialDialog}

      <ProfileEditDialog
        open={profileDialog.open}
        profile={profileDialog.editing}
        syncUser={profileDialog.syncUser || profileDialog.reconnectUser}
        reconnect={!!profileDialog.reconnectUser}
        first={!profiles.length}
        onlineUser={!profiles.length && status?.session==="online" ? status.username : undefined}
        defaultImpact={defaultImpact}
        suggestedName={profileDialog.suggestedName || suggestProfileName(profiles)}
        keyringSync={!!auth.keyring_sync}
        interfaces={interfaces}
        runtimeMode={auth.desktop_mode ? "desktop" : systemInfo?.runtime_mode}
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
        addPassword={username => {
          setRuleDialog({open:false,editing:null});
          setProfileDialog({open:true,editing:null,reconnectUser:username,suggestedName:suggestProfileName(profiles)});
        }}
        profiles={profiles}
        reason={keepAlive?.rules.find(item => item.rule.id === ruleDialog.editing?.id)?.pause_reason}
        defaultProfile={selectedProfile}
        busy={busy}
        onSave={handleSaveKeepAliveRule}
        onCancel={() => setRuleDialog({ open: false, editing: null })}
      />

      <WhatsNewModal
        open={whatsNewOpen}
        preview={preview}
        configured={!preview && historyConfigured}
        onSettings={() => {
          handleCloseWhatsNew();
          openHistorySettings();
        }}
        loading={changelogLoading}
        changelog={changelog}
        onRetry={() => void loadOlderReleases()}
        onLoadAll={() => void loadOlderReleases()}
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
