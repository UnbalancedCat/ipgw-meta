import { useEffect, useImperativeHandle, useRef, useState, type Ref } from "react";
import { Eraser } from "lucide-react";
import stringWidth from "string-width";
import "@xterm/xterm/css/xterm.css";
import { banner, parseCommand, prompt, renderCommand, shortcuts, TAB_COMPLETIONS, VERSION, type Parsed, type Reply } from "./cliEngine";

export interface CliHandle { focus(): void }
interface Props {
  ref: Ref<CliHandle>;
  ready: boolean;
  request(parsed: Parsed): Promise<Reply>;
}
const theme = {
  background: "#0c0c0e", foreground: "#e4e4e7", cursor: "#a7f3d0", selectionBackground: "#344456",
  black: "#18181b", red: "#f87171", green: "#6ee7b7", yellow: "#fcd34d", blue: "#93c5fd",
  magenta: "#c4b5fd", cyan: "#67e8f9", white: "#d4d4d8", brightBlack: "#71717a",
  brightRed: "#fda4af", brightGreen: "#a7f3d0", brightYellow: "#fde68a", brightBlue: "#bfdbfe",
  brightMagenta: "#ddd6fe", brightCyan: "#a5f3fc", brightWhite: "#fafafa",
};
export function XtermCli({ ref, ready, request }: Props) {
  const host = useRef<HTMLDivElement>(null);
  const controls = useRef<{ focus(): void; run(command: string): void } | null>(null);
  const [json, setJson] = useState(false);
  const jsonRef = useRef(false);
  const [loaded, setLoaded] = useState(false);
  const [failed, setFailed] = useState(false);
  useImperativeHandle(ref, () => ({ focus() {
    if (controls.current) controls.current.focus();
    else host.current?.focus({ preventScroll: true });
  } }), []);

  useEffect(() => {
    if (!ready) return;
    let disposed = false;
    let cleanup: (() => void) | undefined;
    async function init() {
      const [{ Terminal }, { FitAddon }] = await Promise.all([import("@xterm/xterm"), import("@xterm/addon-fit")]);
      if (disposed || !host.current) return;
      const hadFocus = document.activeElement === host.current;
      const term = new Terminal({ theme, fontFamily: "JetBrains Mono, Cascadia Code, Consolas, ui-monospace, monospace",
        fontSize: 12.5, lineHeight: 1.45, cursorBlink: true, cursorStyle: "bar", convertEol: true, screenReaderMode: true });
      const fit = new FitAddon();
      term.loadAddon(fit);
      term.open(host.current);
      term.textarea?.setAttribute("aria-label", "IPGW-Meta CLI 命令行");
      fit.fit();
      let input = "";
      let draft = "";
      const history: string[] = [];
      let index = 0;
      let queue = Promise.resolve();
      function enqueue(action: () => void | Promise<void>) {
        queue = queue.then(() => { if (!disposed) return action(); });
      }
      // Keep an editable prompt on one physical row even after a narrow resize.
      function redraw() {
        const cells = Math.max(1, term.cols - 4);
        let visible = Array.from(input).slice(-cells).join("");
        while (stringWidth(visible) > cells) visible = Array.from(visible).slice(1).join("");
        term.write("\r\x1b[2K" + prompt + (visible !== input ? "…" : "") + visible);
      }
      async function run(line: string) {
        term.write("\r\x1b[2K" + prompt + line + "\r\n");
        input = draft = "";
        if (line.trim()) {
          if (history.at(-1) !== line) history.push(line);
          index = history.length;
          const parsed = parseCommand(line, jsonRef.current);
          let reply: Reply | undefined;
          let error: string | undefined;
          if (parsed.command === "clear") term.write("\x1b[2J\x1b[H\x1b[3J");
          if (parsed.effect || ["status", "session list", "account"].includes(parsed.command)) {
            try { reply = await request(parsed); }
            catch (cause) { error = cause instanceof Error ? cause.message : "演示请求失败"; }
          }
          if (disposed) return;
          const output = renderCommand(parsed, reply, error);
          if (output) term.writeln(output);
        }
        term.write(prompt);
      }
      function complete() {
        if ("ipgw-meta ".startsWith(input) && input) { input = "ipgw-meta "; redraw(); return; }
        const prefix = input.startsWith("ipgw-meta ") ? "ipgw-meta " : "";
        const partial = input.slice(prefix.length);
        const matches = TAB_COMPLETIONS.filter(c => c.startsWith(partial));
        if (!matches.length) return;
        let common = matches[0];
        while (!matches.every(c => c.startsWith(common))) common = common.slice(0, -1);
        if (common === partial && matches.length > 1) term.write("\r\n" + matches.join("  ") + "\r\n");
        input = prefix + common;
        redraw();
      }
      const observer = new ResizeObserver(() => fit.fit());
      observer.observe(host.current);
      const resize = term.onResize(() => enqueue(redraw));
      const keyboard = term.onData(data => enqueue(async () => {
        for (const key of data.match(/\x1b\[[0-?]*[ -/]*[@-~]|\x1bO.|\r\n|[^\p{Cc}\p{Cf}]+|[\s\S]/gu) ?? []) {
          if (disposed) break;
          switch (key) {
            case "\r\n": case "\r": case "\n": await run(input); break;
            case "\x7f": case "\b": input = Array.from(input).slice(0, -1).join(""); redraw(); break;
            case "\x1b[A": case "\x1b[B":
              if (index === history.length) draft = input;
              index = Math.max(0, Math.min(history.length, index + (key.endsWith("A") ? -1 : 1)));
              input = history[index] ?? draft;
              redraw();
              break;
            case "\t": complete(); break;
            case "\x03": term.writeln("^C"); input = draft = ""; index = history.length; redraw(); break;
            case "\x0c": term.write("\x1b[2J\x1b[H\x1b[3J"); redraw(); break;
            default:
              if (!/[\p{Cc}\p{Cf}]/u.test(key)) { input = (input + key).slice(0, 1024); redraw(); }
          }
        }
      }));
      controls.current = { focus: () => term.focus(), run: cmd => { term.focus(); enqueue(() => run(cmd)); } };
      cleanup = () => { controls.current = null; observer.disconnect(); resize.dispose(); keyboard.dispose(); term.dispose(); };
      term.writeln(banner + "\r\n");
      enqueue(() => run("ipgw-meta status"));
      setLoaded(true);
      if (hadFocus) term.focus();
    }
    void init().catch(() => { if (!disposed) setFailed(true); });
    return () => { disposed = true; cleanup?.(); };
  }, [ready, request]);

  const chip = "cursor-pointer rounded-full border border-solid border-zinc-700 bg-transparent px-2 py-1 text-xs text-zinc-300 hover:bg-zinc-800 disabled:opacity-50";
  return <div className="flex h-full min-w-0 flex-col bg-[#0c0c0e] font-mono text-zinc-200">
    <header className="flex flex-wrap items-center gap-2 border-0 border-b border-solid border-zinc-800 bg-zinc-900 px-3 py-2 text-xs">
      <span aria-hidden="true" className="flex gap-1"><i className="size-2 rounded-full bg-rose-400/75"/><i className="size-2 rounded-full bg-amber-300/75"/><i className="size-2 rounded-full bg-emerald-400/75"/></span>
      <span className="mr-auto">zsh · ipgw-meta {VERSION}</span>
      <button type="button" className={chip + " aria-pressed:text-emerald-300"} aria-pressed={json}
        onClick={() => { jsonRef.current = !jsonRef.current; setJson(jsonRef.current); controls.current?.focus(); }}>--json</button>
      <button type="button" title="清屏" aria-label="清屏" className={chip} disabled={!loaded} onClick={() => controls.current?.run("clear")}><Eraser size={14}/></button>
    </header>
    {failed && <p role="alert">终端加载失败，请刷新页面。</p>}
    <div className="min-h-0 flex-1 p-3"><div ref={host} tabIndex={-1} className="h-full min-w-0"/></div>
    <div role="group" aria-label="终端快捷命令" className="flex flex-wrap gap-1 border-0 border-t border-solid border-zinc-800 px-3 py-2">
      {shortcuts.map(cmd => <button key={cmd} type="button" className={chip} disabled={!loaded}
        onClick={() => controls.current?.run("ipgw-meta " + cmd + (jsonRef.current ? " --json" : ""))}>{cmd}</button>)}
    </div>
  </div>;
}

