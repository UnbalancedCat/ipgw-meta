import stringWidth from "string-width";
import type { AccountSummary, GatewayStatus, Money, OnlineSession } from "../../../../web/src/lib/api";

import { cliVersion as VERSION } from "../../releases";
export { VERSION };
export const shortcuts = ["status", "login", "logout", "account", "session list", "update --check"] as const;
export const TAB_COMPLETIONS = ["help", ...shortcuts, "session kick ", "session kick -a --yes", "clear"];
const color = (code: string, value: string) => "\x1b[" + code + "m" + value + "\x1b[0m";
const green = (s: string) => color("38;2;110;231;183", s);
const dim = (s: string) => color("38;2;152;155;165", s);
const red = (s: string) => color("38;2;253;164;175", s);
export const prompt = green("❯") + " ";
export const banner = color("1;38;2;147;197;253", "IPGW-Meta CLI " + VERSION) + dim(" · 东北大学校园网客户端");

function pad(value: string, width: number) {
  return value + " ".repeat(Math.max(0, width - stringWidth(value)));
}
function renderKV(rows: string[][]) {
  const width = Math.max(...rows.map(([key]) => stringWidth(key) + 1));
  return rows.map(([key, value]) => dim(pad(key + ":", width)) + "  " + value).join("\n");
}
function table(headers: string[], rows: string[][]) {
  if (!rows.length) return "No online sessions found.";
  const widths = headers.map((h, i) => Math.max(stringWidth(h), ...rows.map(row => stringWidth(row[i]))));
  const line = (row: string[]) => row.map((s, i) => i === row.length - 1 ? s : pad(s, widths[i])).join("  ");
  return [dim(line(headers)), ...rows.map(line)].join("\n");
}

export type Effect = { type: "login" | "logout" } | { type: "kick"; sid?: string; all?: boolean };
type Query = "status" | "account" | "session list";
type Command = Query | "login" | "logout" | "session kick" | "update --check" | "clear" | "help";
export interface Parsed {
  command: Command | "unknown";
  json: boolean;
  effect?: Effect;
}
export function parseCommand(input: string, jsonMode = false): Parsed {
  const words = input.trim().split(/\s+/);
  const json = jsonMode || words.includes("--json");
  const args = words.filter(word => word !== "--json");
  if (args[0] === "ipgw-meta" || args[0] === "ipgw") args.shift();
  const name = args.join(" ");
  if (["", "-h", "--help", "help"].includes(name)) return { command: "help", json };
  if (name === "login" || name === "logout") return { command: name, json, effect: { type: name } };
  if (/^session kick \d+$/.test(name)) {
    return { command: "session kick", json, effect: { type: "kick", sid: args[2] } };
  }
  if (/^session kick (-a|--all) (-y|--yes)$/.test(name)) {
    return { command: "session kick", json, effect: { type: "kick", all: true } };
  }
  switch (name) {
    case "status": case "account": case "session list": case "update --check": case "clear": return { command: name, json };
    default: return { command: "unknown", json };
  }
}

export type Reply =
  | { command: "status"; data: GatewayStatus }
  | { command: "login" | "logout"; data: { outcome: string; status: GatewayStatus } }
  | { command: "account"; data: AccountSummary }
  | { command: "session list"; data: { sessions: OnlineSession[] } }
  | { command: "session kick"; data: { items: { session_id: string; outcome: string }[]; succeeded: number; failed: number } };

function bytes(n: number) {
  for (const [unit, size] of [["GB", 1e9], ["MB", 1e6], ["KB", 1e3]] as const) {
    if (n >= size) return (n / size).toFixed(2) + " " + unit + " (" + n + " B)";
  }
  return n + " B";
}
function money(m?: Money | null) {
  return m ? (m.minor_units / 100).toFixed(2) + " " + m.currency : "-";
}
function human(reply: Reply) {
  switch (reply.command) {
    case "login": case "logout": case "status": {
      const status = reply.command === "status" ? reply.data : reply.data.status;
      const rows = reply.command === "status" ? [] : [["Outcome", (reply.command === "login" ? green : dim)(reply.data.outcome)]];
      rows.push(["Network", status.network], ["Session", (status.session === "online" ? green : dim)(status.session)]);
      if (status.username) rows.push(["Username", status.username]);
      if (status.online_ip) rows.push(["Online IP", status.online_ip]);
      return renderKV(rows);
    }
    case "session list":
      return table(["SID", "IP", "STARTED (UTC)", "LOCATION"], reply.data.sessions.map(s =>
        [s.id, s.ip, new Date(s.started_at).toISOString().replace(/\.\d{3}Z$/, "Z"), s.location]));
    case "session kick":
      return table(["SID", "OUTCOME"], reply.data.items.map(i => [i.session_id, (i.outcome === "kicked" ? green : red)(i.outcome)]));
    case "account": {
      const { identity, package: pkg, online_session_count } = reply.data;
      const s = pkg.used_duration_seconds;
      const two = (n: number) => String(n).padStart(2, "0");
      return renderKV([["Username", identity.username], ["Name", identity.name],
        ["Used Traffic", bytes(pkg.used_traffic_bytes)], ["Used Duration", [Math.floor(s / 3600), two(Math.floor(s / 60) % 60), two(s % 60)].join(":")],
        ["Package Cost", money(pkg.package_cost)], ["Balance", money(pkg.balance)],
        ["Status", pkg.overdue ? red("overdue") : green("normal")], ["Online Sessions", String(online_session_count)]]);
    }
  }
}

const help = { "认证": ["login", "logout", "status"], "自助服务": ["account", "session list", "session kick <数字 ID> | -a --yes"], "维护": ["update --check", "clear"] };
const update = { current_version: VERSION, latest_version: VERSION, platform: "windows/amd64", update_available: false };
export function renderCommand(parsed: Parsed, reply?: Reply, error?: string) {
  const { command, json } = parsed;
  const name = command === "account" ? "account.summary" : command === "update --check" ? "update" : command.replace(" ", ".");
  let data: unknown;
  let output = "";
  if (reply && reply.command === command) {
    data = reply.data;
    output = human(reply);
    if (reply.command === "status" || reply.command === "login" || reply.command === "logout") {
      const s = reply.command === "status" ? reply.data : reply.data.status;
      const status = { ...s, username: s.username ?? null, online_ip: s.online_ip ?? null, summary: s.summary ?? null };
      data = reply.command === "status" ? status : { outcome: reply.data.outcome, status };
    }
  } else if (command === "help") {
    data = help;
    output = renderKV(Object.entries(help).map(([k, v]) => [k, v.join("  ·  ")]));
  } else if (command === "update --check") {
    data = update;
    output = renderKV([["Status", green("up_to_date")], ["Current", VERSION], ["Latest", VERSION], ["Platform", update.platform]]);
  } else if (command === "clear") {
    data = {};
  } else {
    error ??= command === "unknown" ? "命令或参数无效。输入 help 查看用法。" : "演示窗口尚未就绪";
  }
  if (!json) return error ? red(error) : output;
  if (reply?.command === "session kick" && reply.data.failed) {
    return JSON.stringify({ schema_version: 1, command: name, ok: false, error: {
      code: "kick_failed", message: "指定设备下线失败", retryable: false, details: { kick: reply.data },
    } }, null, 2);
  }
  return JSON.stringify({ schema_version: 1, command: name, ok: !error,
    ...(error ? { error: { code: command === "unknown" ? "invalid_argument" : "demo_error", message: error, retryable: false, details: {} } } : { data }) }, null, 2);
}
