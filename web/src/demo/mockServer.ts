/// <reference types="vite/client" />
import type {
  AccountSummary, ActivityEntry, GatewayStatus, KeepAliveRuleStatus,
  KeepAliveSnapshot, LogEntry, LogLevel, OnlineSession, Preferences, ProfileItem, QRProvider,
} from "../lib/api";

const version = "ui-v0.1.5-beta";
const core_version = "v1.7.1";
const interfaces = [
  { name: "以太网", index: 1, ip: "10.10.24.108" },
  { name: "WLAN", index: 2, ip: "10.10.32.56" },
  { name: "WLAN 2", index: 3, ip: "10.10.8.105" },
];
const locations = ["本机有线", "实验室 Linux", "宿舍路由器"];
const now = () => new Date().toISOString();
const balance = { currency: "CNY", minor_units: 12000 };
const summary = { traffic_bytes: 1374389534, duration_seconds: 4980, balance };
const storeKey = "ipgw-demo.snapshot.v1";
const logDir = "/demo/logs";
type Fields = Record<string, unknown>;
type Target = { username: string; ip: string };
type EventName = "status" | "keepalive" | "qr_prompt" | "qr_status" | "sms_captcha" |
  "sms_status" | "dashboard_data" | "activity" | "log" | "update_progress";
type DemoEvent = [EventName, unknown];

class InvalidInput extends Error {}
function fields(value: unknown): Fields {
  if (!value || typeof value !== "object" || Array.isArray(value)) throw new InvalidInput("无效的模拟请求");
  return value as Fields;
}
function demoUser(value: unknown) {
  if (typeof value !== "string" || !/^2026\d{4}$/.test(value)) throw new InvalidInput("请使用演示学号 20260001 至 20269999");
  return value;
}
function demoIP(value: unknown) {
  if (!value) return "";
  const iface = interfaces.find(i => i.ip === value);
  if (!iface) throw new InvalidInput("请选择演示网卡 IP");
  return iface.ip;
}
function label(value: unknown) {
  if (typeof value !== "string" || !/^[\p{L}\p{N}_. -]{1,48}$/u.test(value)) throw new InvalidInput("请输入简短的演示名称");
  return value;
}
function qrProvider(value: unknown): QRProvider { return value === "wechat" ? "wechat" : "neu"; }
function level(value: unknown): LogLevel {
  return value === "warn" || value === "error" || value === "debug" ? value : "info";
}
function preferences(b: Fields): Preferences {
  return { silent_start: b.silent_start === true, close_to_tray: b.close_to_tray !== false,
    default_qr_provider: qrProvider(b.default_qr_provider), auto_check_update: b.auto_check_update !== false,
    log_level: level(b.log_level) };
}
function profile(b: Fields): ProfileItem {
  const provider = b.provider;
  return { name: label(b.name), username: demoUser(b.username), is_default: false,
    bind_ip: demoIP(b.bind_ip), qr_provider: b.qr_provider ? qrProvider(b.qr_provider) : "",
    switch: b.switch === "logout-current" ? "logout-current" : "refuse",
    credential: { provider: provider === "file" || provider === "env" || provider === "prompt" ? provider : "keyring" } };
}
function rule(b: Fields): KeepAliveRuleStatus {
  const bind_ip = demoIP(b.bind_ip);
  const enabled = b.enabled === true;
  return { rule: { id: b.id ? label(b.id) : crypto.randomUUID(), enabled,
    name: label(b.name || interfaces.find(i => i.ip === bind_ip)?.name || "默认网卡"),
    profile: b.profile ? label(b.profile) : "", bind_ip, auto_switch: b.auto_switch === true,
    interval_seconds: Math.max(1, Number(b.interval_seconds) || 60),
    max_backoff_seconds: Math.max(1, Number(b.max_backoff_seconds) || 300) },
    state: enabled ? "online" : "stopped", last_check_at: now(), consecutive_failures: 0 };
}
interface State {
  scope: string;
  revision: number;
  status: GatewayStatus;
  profiles: ProfileItem[];
  selectedProfile?: string;
  sessions: (OnlineSession & { username: string })[];
  rules: KeepAliveRuleStatus[];
  prefs: Preferences;
  autostart: boolean;
  recording: boolean;
  logs: LogEntry[];
  activities: ActivityEntry[];
  qr?: { target: Target; due: number; dashboard: boolean; provider: QRProvider };
  sms?: { target: Target; stage: "waiting_captcha" | "waiting_code" };
}
function online({ username, ip }: Target): GatewayStatus {
  return { network: "reachable", session: "online", username, online_ip: ip, summary, observed_at: now() };
}
function offline(): GatewayStatus { return { network: "reachable", session: "offline", observed_at: now() }; }
function qrPrompt(qr: NonNullable<State["qr"]>) {
  return { provider: qr.provider, payload: "IPGW-META-DEMO",
    expires_at: new Date(qr.due + 57800).toISOString(), poll_interval_ms: 500 };
}
function initial(): State {
  const username = "20260001";
  const rules = interfaces.slice(0, 2).map(i => rule({ id: "rule-" + i.index, name: i.name,
    enabled: true, profile: "campus", bind_ip: i.ip }));
  rules[1].state = "reconnecting";
  const campus = profile({ name: "campus", username });
  campus.is_default = true;
  return { scope: crypto.randomUUID(), revision: 1, status: online({ username, ip: interfaces[0].ip }),
    profiles: [campus, profile({ name: "lab-nas", username: "20260002" })],
    sessions: interfaces.map((i, n) => ({ id: "SID-" + (9001 + n), username, ip: i.ip,
      started_at: new Date(Date.now() - 4980000).toISOString(), location: locations[n] })),
    rules, prefs: preferences({}), autostart: false, recording: true, activities: [],
    logs: ["认证响应 ticket=[REDACTED]", "托管登录 password=[REDACTED]", "短信认证 phone=138****0001"].map(
      (message, i) => ({ id: i + 1, timestamp: now(), level: "info", source: "demo", message })) };
}
function keepAlive(s: State): KeepAliveSnapshot {
  const enabled = s.rules.filter(r => r.rule.enabled);
  const count = enabled.filter(r => r.state === "online").length;
  return { rules: s.rules, enabled_count: enabled.length, online_count: count, alert_count: enabled.length - count,
    state: !enabled.length ? "stopped" : count === enabled.length ? "online" : "reconnecting",
    config: { ...(s.rules.at(0)?.rule ?? { interval_seconds: 60, max_backoff_seconds: 300, auto_switch: false }),
      enabled: enabled.length > 0 } };
}
function dashboard(s: State, username: string) {
  const sessions = s.sessions.filter(d => d.username === username).map(({ username: _owner, ...d }) => d);
  const account: AccountSummary = { identity: { username, name: "演示用户" },
    package: { used_traffic_bytes: summary.traffic_bytes, used_duration_seconds: summary.duration_seconds,
      package_cost: { currency: "CNY", minor_units: 2000 }, balance, overdue: false },
    online_session_count: sessions.length, observed_at: now() };
  return { summary: account, sessions };
}
function logSnapshot(s: State) {
  return { recording: s.recording, level: s.prefs.log_level, log_dir: logDir, log_file: logDir + "/demo.log",
    file_size_bytes: 0, entries: s.logs };
}
function observeRules(s: State, ips: string[], events: DemoEvent[]) {
  const affected = s.rules.filter(r => ips.includes(r.rule.bind_ip || interfaces[0].ip));
  for (const item of affected) {
    const ip = item.rule.bind_ip || interfaces[0].ip;
    const device = s.sessions.find(d => d.ip === ip);
    const owner = s.profiles.find(p => p.name === item.rule.profile)?.username;
    item.state = !item.rule.enabled ? "stopped" : !device ? "reconnecting"
      : owner && device.username !== owner ? "paused_conflict" : "online";
    item.username = device?.username;
    item.online_ip = device?.ip;
    item.last_check_at = now();
  }
  if (affected.length) events.push(["keepalive", keepAlive(s)]);
}
function audit(s: State, events: DemoEvent[], action: string, mutation: boolean) {
  const timestamp = now();
  const entry: LogEntry = { id: (s.logs.at(-1)?.id ?? 0) + 1, timestamp, level: "info", source: "demo", message: action };
  s.logs = [...s.logs.slice(-199), entry];
  events.push(["log", entry]);
  if (mutation) {
    const activity = { id: (s.activities.at(-1)?.id ?? 0) + 1, timestamp, action, outcome: "succeeded" };
    s.activities = [...s.activities.slice(-49), activity];
    events.push(["activity", activity]);
  }
}
function connect(s: State, target: Target, events: DemoEvent[]) {
  const i = interfaces.findIndex(iface => iface.ip === target.ip);
  s.sessions = s.sessions.filter(d => d.ip !== target.ip);
  s.sessions.push({ id: "SID-" + (9001 + i), ...target, started_at: now(), location: locations[i] });
  s.status = online(target);
  observeRules(s, [target.ip], events);
  events.push(["status", s.status], ["dashboard_data", dashboard(s, target.username)]);
}

function route(s: State, method: string, path: string, query: URLSearchParams, b: Fields, events: DemoEvent[]): unknown {
  const selected = s.profiles.find(p => p.name === (b.profile || query.get("profile"))) ?? s.profiles.find(p => p.is_default);
  const username = selected?.username || s.status.username || "20260001";
  const target = (): Target => ({ username: b.expected_username ? demoUser(b.expected_username) : username,
    ip: demoIP(b.bind_ip || selected?.bind_ip) || interfaces[0].ip });
  const setDefault = (name: string) => s.profiles.forEach(p => { p.is_default = p.name === name; });
  const emitRules = () => {
    const snap = keepAlive(s);
    events.push(["keepalive", snap]);
    return snap;
  };
  const removeSessions = (ids: string[]) => {
    const removed = s.sessions.filter(d => ids.includes(d.id));
    s.sessions = s.sessions.filter(d => !ids.includes(d.id));
    observeRules(s, removed.map(d => d.ip), events);
    if (removed.some(d => d.ip === s.status.online_ip)) {
      s.status = offline();
      events.push(["status", s.status]);
    }
    events.push(["dashboard_data", dashboard(s, username)]);
    return removed.length;
  };
  const key = method + " " + path;
  // Only fixed route labels enter the audit trail. Never include a body, query or dynamic path segment.
  const dynamic = path.match(/^\/(profiles|keepalive\/rules)\/([^/]+)(\/default)?$/);
  audit(s, events, method + " " + (dynamic ? "/" + dynamic[1] + "/:id" : path), method !== "GET");
  switch (key) {
    case "GET /auth/status": return { auth_required: false, authenticated: true, secure_credential_transport: true, desktop_mode: false, version, core_version };
    case "POST /auth/session": case "DELETE /auth/session": return { authenticated: true };
    case "GET /status": return s.status;
    case "POST /login":
    case "POST /dashboard/qr/start": {
      const t = target();
      if (b.method !== "qr" && path === "/login") {
        const already = s.status.username === t.username && s.status.online_ip === t.ip;
        connect(s, t, events);
        return { outcome: already ? "already_online" : "logged_in", status: s.status };
      }
      const provider = qrProvider(b.qr_provider);
      s.qr = { target: t, due: Date.now() + 2200, dashboard: path !== "/login", provider };
      const prompt = qrPrompt(s.qr);
      const status = { state: "waiting_scan", provider, expires_at: prompt.expires_at };
      events.push(["qr_prompt", prompt], ["qr_status", status]);
      return status;
    }
    case "DELETE /login/qr":
      delete s.qr;
      events.push(["qr_status", { state: "canceled" }]);
      return { state: "canceled" };
    case "POST /login/sms/start": {
      s.sms = { target: target(), stage: "waiting_captcha" };
      const svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 48"><rect width="160" height="48" fill="#edf3ff"/><text x="22" y="35" font-family="monospace" font-size="32" letter-spacing="8" fill="#16345a">N8E2</text></svg>';
      events.push(["sms_captcha", { image_data_url: "data:image/svg+xml," + encodeURIComponent(svg) }],
        ["sms_status", { state: s.sms.stage }]);
      return { state: s.sms.stage };
    }
    case "POST /login/sms/captcha":
      if (s.sms?.stage !== "waiting_captcha" || String(b.captcha_code).toUpperCase() !== "N8E2") throw new InvalidInput("请重新输入演示图形验证码");
      s.sms.stage = "waiting_code";
      events.push(["sms_status", { state: s.sms.stage, message: "演示模式可输入任意六位数字" }]);
      return { state: s.sms.stage };
    case "POST /login/sms/code":
      if (s.sms?.stage !== "waiting_code" || !/^\d{6}$/.test(String(b.code))) throw new InvalidInput("请输入六位演示数字");
      connect(s, s.sms.target, events);
      delete s.sms;
      events.push(["sms_status", { state: "succeeded" }]);
      return { state: "succeeded" };
    case "DELETE /login/sms":
      delete s.sms;
      events.push(["sms_status", { state: "canceled" }]);
      return { state: "canceled" };
    case "POST /logout": {
      const ip = demoIP(b.bind_ip) || s.status.online_ip;
      removeSessions(s.sessions.filter(d => d.ip === ip).map(d => d.id));
      return { outcome: "logged_out", status: offline() };
    }
    case "GET /profiles": return { profiles: s.profiles, default_profile: s.profiles.find(p => p.is_default)?.name || "" };
    case "POST /profiles": {
      const p = profile(b);
      const index = s.profiles.findIndex(old => old.name === p.name);
      if (index >= 0) {
        p.is_default = s.profiles[index].is_default;
        s.profiles[index] = p;
      } else s.profiles.push(p);
      if (b.set_default || s.profiles.length === 1) setDefault(p.name);
      return { name: p.name };
    }
    case "GET /sessions": case "POST /sessions": return { sessions: dashboard(s, username).sessions };
    case "POST /sessions/kick": {
      if (b.all && !b.confirm) throw new InvalidInput("请确认全部下线");
      const devices = dashboard(s, username).sessions;
      const ids = devices.filter(d => b.all || (Array.isArray(b.ids) && b.ids.includes(d.id))).map(d => d.id);
      return { succeeded: removeSessions(ids), failed: Array.isArray(b.ids) ? b.ids.length - ids.length : 0 };
    }
    case "GET /account/summary": case "POST /account/summary": return dashboard(s, username).summary;
    case "GET /account/usage": case "POST /account/usage":
    case "GET /account/bills": case "POST /account/bills":
    case "GET /account/recharges": case "POST /account/recharges": {
      const page = Math.max(1, Number(query.get("page")) || 1);
      const date = new Date(Date.now() - 86400000).toISOString();
      const usage = { traffic_bytes: summary.traffic_bytes, duration_seconds: summary.duration_seconds };
      const record = path.endsWith("/usage") ? { ...usage, started_at: date, ended_at: new Date(Date.parse(date) + 4980000).toISOString(), ip: interfaces[0].ip }
        : path.endsWith("/bills") ? { ...usage, id: "BILL-01", date, cost: { currency: "CNY", minor_units: 2000 } }
        : { id: "PAY-01", paid_at: date, amount: { currency: "CNY", minor_units: 10000 } };
      return { page, records: page === 1 ? [record] : [] };
    }
    case "GET /preferences": return s.prefs;
    case "PUT /preferences": return s.prefs = preferences(b);
    case "GET /keepalive": return keepAlive(s);
    case "PUT /keepalive":
      if (!s.rules.length) s.rules.push(rule(b));
      for (const item of s.rules) {
        item.rule.enabled = b.enabled === true;
        item.state = item.rule.enabled ? "online" : "stopped";
      }
      Object.assign(s.rules[0].rule, { profile: b.profile ? label(b.profile) : "", bind_ip: demoIP(b.bind_ip),
        auto_switch: b.auto_switch === true, interval_seconds: Number(b.interval_seconds) || 60,
        max_backoff_seconds: Number(b.max_backoff_seconds) || 300 });
      return emitRules();
    case "POST /keepalive/rules": {
      const item = rule(b);
      const index = s.rules.findIndex(r => r.rule.id === item.rule.id);
      if (index < 0) s.rules.push(item);
      else s.rules[index] = item;
      return emitRules();
    }
    case "POST /keepalive/trigger":
      for (const item of s.rules.filter(r => r.rule.enabled && (!b.rule_id || r.rule.id === b.rule_id))) {
        item.last_check_at = now();
        item.state = "online";
        const p = s.profiles.find(p => p.name === item.rule.profile);
        if (p) connect(s, { username: p.username, ip: item.rule.bind_ip || interfaces[0].ip }, events);
      }
      return emitRules();
    case "GET /activities": return { activities: s.activities };
    case "PUT /desktop/autostart": s.autostart = b.enabled === true; return { available: true, enabled: s.autostart };
    case "GET /desktop/autostart": return { available: true, enabled: s.autostart };
    case "POST /desktop/open-dashboard":
      window.parent.postMessage({ type: "ipgw-demo:open-dashboard" }, window.location.origin);
      return { handled: true };
    case "POST /desktop/window": return { ok: true };
    case "POST /desktop/open-path": return { opened: b.target };
    case "GET /network/interfaces": return { interfaces };
    case "POST /network/scan":
      return { results: interfaces.filter(i => b.scope !== "bound" || i.ip === (b.bind_ip || interfaces[0].ip)).map(i => {
        const device = s.sessions.find(d => d.ip === i.ip);
        return { interface: i, status: device ? online(device) : offline() };
      }) };
    case "GET /update/check": {
      const channel = (v: string) => ({ current_version: v, latest_version: v, update_available: false, platform: "windows/amd64" });
      return { ui: channel(version), core: channel(core_version) };
    }
    case "POST /update/apply": events.push(["update_progress", { state: "idle", progress_percent: 0 }]); return { state: "idle", progress_percent: 0 };
    case "GET /update/status": return { state: "idle", progress_percent: 0 };
    case "GET /system/info":
      return { runtime_mode: "local_web", version, core_version, os: "windows", arch: "amd64", listen_addr: "demo",
        config_dir: "/demo", config_file: "/demo/config.json", state_file: "/demo/state.json", log_dir: logDir,
        data_writable: true, auth_required: false, secure_credential_transport: true, can_open_paths: false };
    case "GET /system/backup": return { schema_version: 1, exported_at: now(), app_version: version,
      default_profile: s.profiles.find(p => p.is_default)?.name, profiles: s.profiles, preferences: s.prefs,
      keepalive_rules: s.rules.map(r => r.rule) };
    case "POST /system/restore": {
      if (b.schema_version !== 1 || !Array.isArray(b.profiles)) throw new InvalidInput("无效的演示备份");
      s.profiles = b.profiles.map(value => {
        const p = fields(value);
        return profile({ ...p, provider: fields(p.credential).provider });
      });
      setDefault(s.profiles.find(p => p.name === b.default_profile)?.name || s.profiles[0]?.name || "");
      s.rules = Array.isArray(b.keepalive_rules) ? b.keepalive_rules.map(r => rule(fields(r))) : [];
      s.prefs = preferences(fields(b.preferences));
      emitRules();
      return { profiles_restored: s.profiles.length, rules_restored: s.rules.length, preferences: s.prefs };
    }
    case "GET /system/diagnostics": return { text: "IPGW-Meta Demo " + version + "\nSDK " + core_version + "\n凭据：[REDACTED]" };
    case "GET /logs": return logSnapshot(s);
    case "POST /logs/recording": s.recording = b.enabled === true; return logSnapshot(s);
    case "PUT /logs/level": s.prefs.log_level = level(b.level); return logSnapshot(s);
    case "DELETE /logs": s.logs = []; return logSnapshot(s);
  }
  if (dynamic) {
    const name = decodeURIComponent(dynamic[2]);
    if (method === "DELETE" && dynamic[1] === "keepalive/rules" && !dynamic[3]) {
      s.rules = s.rules.filter(r => r.rule.id !== name);
      return emitRules();
    }
    if (dynamic[1] === "profiles" && s.profiles.some(p => p.name === name)) {
      if (method === "POST" && dynamic[3]) { setDefault(name); return { default_profile: name }; }
      if (method === "DELETE" && !dynamic[3]) {
        s.profiles = s.profiles.filter(p => p.name !== name);
        if (!s.profiles.some(p => p.is_default)) setDefault(s.profiles[0]?.name || "");
        return { deleted: name };
      }
    }
  }
  throw new InvalidInput("此演示接口或资源不存在");
}

export function installMockBackend() {
  const nativeFetch = window.fetch.bind(window);
  const streams = new Set<MockEventSource>();
  const channel = new BroadcastChannel("ipgw-demo-sync");
  let timer: number;

  function read(): State {
    const stored = sessionStorage.getItem(storeKey);
    if (stored) return JSON.parse(stored);
    const seed = initial();
    sessionStorage.setItem(storeKey, JSON.stringify(seed));
    return seed;
  }
  // Sibling frames share sessionStorage. Read immediately before each synchronous
  // transaction so interleaved fetches never commit an older in-memory copy.
  let state = read();
  function parentState() {
    const { status, sessions, rules } = state;
    window.parent.postMessage({ type: "ipgw-demo:state", snapshot: {
      online: status.session === "online",
      username: status.username || "",
      online_ip: status.online_ip || "",
      sessions: sessions.length,
      session_list: sessions.map(s => ({ id: s.id, ip: s.ip, started_at: s.started_at, location: s.location })),
      traffic_bytes: status.summary?.traffic_bytes ?? 1374389534,
      duration_seconds: status.summary?.duration_seconds ?? 4980,
      balance_minor_units: status.summary?.balance?.minor_units ?? 12000,
      enabled_rules: rules.filter(r => r.rule.enabled).length,
    } }, "*");
  }
  function apply(next: State, events: DemoEvent[], settings: boolean) {
    state = next;
    for (const [name, data] of events) {
      for (const stream of streams) stream.emit(name, data);
    }
    if (settings) notifySettings();
    parentState();
    window.clearTimeout(timer);
    if (next.qr) timer = window.setTimeout(finishQR, Math.max(0, next.qr.due - Date.now()));
  }
  function notifySettings() {
    window.dispatchEvent(new CustomEvent("ipgw-demo:settings", { detail: {
      profiles: state.profiles, selected: state.selectedProfile || state.profiles.find(p => p.is_default)?.name || "",
      preferences: state.prefs, logs: logSnapshot(state), autostart: { available: true, enabled: state.autostart },
    } }));
  }
  function commit(next: State, events: DemoEvent[], settings = false) {
    next.revision++;
    sessionStorage.setItem(storeKey, JSON.stringify(next));
    channel.postMessage({ snapshot: next, events, settings });
    apply(next, events, settings);
  }
  function finishQR() {
    const next = read();
    const qr = next.qr;
    if (!qr || qr.due > Date.now()) return;
    delete next.qr;
    const events: DemoEvent[] = [["qr_status", { state: "succeeded", provider: qr.provider }]];
    if (qr.dashboard) events.push(["dashboard_data", dashboard(next, qr.target.username)]);
    else connect(next, qr.target, events);
    audit(next, events, qr.dashboard ? "自助服务扫码完成" : "扫码登录完成", true);
    commit(next, events);
  }
  channel.onmessage = ({ data }) => {
    if (data.snapshot.scope !== state.scope) return;
    // A local read/write can overtake an in-flight broadcast. Replay its events,
    // deriving current state from storage so an old status cannot undo a logout.
    const next = read();
    const events: DemoEvent[] = data.events;
    for (const event of events) {
      if (event[0] === "status") event[1] = next.status;
      if (event[0] === "keepalive") event[1] = keepAlive(next);
      if (event[0] === "dashboard_data") {
        const owner = (event[1] as ReturnType<typeof dashboard>).summary.identity.username;
        event[1] = dashboard(next, owner);
      }
    }
    apply(next, events, data.settings);
  };
  window.addEventListener("ipgw-demo:select", event => {
    const next = read();
    const name = (event as CustomEvent<string>).detail;
    if (!next.profiles.some(p => p.name === name)) return;
    next.selectedProfile = name;
    const events: DemoEvent[] = [];
    audit(next, events, "选择目标配置", true);
    commit(next, events, true);
  });

  class MockEventSource extends EventTarget {
    readyState: number = EventSource.OPEN;
    constructor() {
      super();
      streams.add(this);
      queueMicrotask(() => {
        if (!streams.has(this)) return;
        this.dispatchEvent(new Event("open"));
        const latest = read();
        this.emit("status", latest.status);
        this.emit("keepalive", keepAlive(latest));
        if (latest.qr) {
          this.emit("qr_prompt", qrPrompt(latest.qr));
          this.emit("qr_status", { state: "waiting_scan", provider: latest.qr.provider });
        }
        this.emit("dashboard_data", dashboard(latest, latest.status.username || latest.profiles.find(p => p.is_default)?.username || "20260001"));
        notifySettings();
      });
    }
    emit(name: EventName, data: unknown) {
      this.dispatchEvent(new MessageEvent(name, { data: JSON.stringify({ data }) }));
    }
    close() {
      streams.delete(this);
      this.readyState = EventSource.CLOSED;
    }
  }
  window.EventSource = new Proxy(window.EventSource, {
    construct(native, args) {
      const url = new URL(args[0], location.href);
      if (url.origin === location.origin && url.pathname === "/api/v1/events") return new MockEventSource();
      return Reflect.construct(native, args);
    },
  });
  window.fetch = async (input, init) => {
    const url = new URL(input instanceof Request ? input.url : input, location.href);
    if (url.origin !== location.origin || !url.pathname.startsWith("/api/v1/")) return nativeFetch(input, init);
    try {
      const request = new Request(input, init);
      const body = await request.text();
      const data = body ? fields(JSON.parse(body)) : {};
      const next = read();
      const events: DemoEvent[] = [];
      const path = url.pathname.slice("/api/v1".length);
      const result = route(next, request.method, path, url.searchParams, data, events);
      const settings = request.method !== "GET" && /^\/(profiles|preferences|logs|desktop\/autostart|system\/restore)(\/|$)/.test(path);
      if (!next.profiles.some(p => p.name === next.selectedProfile)) delete next.selectedProfile;
      commit(next, events, settings);
      return Response.json({ ok: true, data: result });
    } catch (error) {
      const message = error instanceof InvalidInput ? error.message : "无法读取演示请求";
      const next = read();
      const events: DemoEvent[] = [];
      audit(next, events, "模拟请求未完成：" + message, false);
      commit(next, events);
      return Response.json({ ok: false, error: { code: "demo_request_error", message } }, { status: 400 });
    }
  };
  apply(state, [], false);
}
