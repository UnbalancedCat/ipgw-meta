import { useCallback, useEffect, useId, useRef, useState } from "react";
import type { Parsed, Reply } from "./cliEngine";
import { XtermCli, type CliHandle } from "./XtermCli";

const base = import.meta.env.BASE_URL.replace(/\/?$/, "/");
const scenes = [
  { label: "总览面板", tab: "overview" },
  { label: "扫码登录", tab: "overview", action: "qr" },
  { label: "在线设备", tab: "sessions" },
  { label: "多网卡重连", tab: "reconnect" },
  { label: "脱敏日志", tab: "logs" },
] as const;
const button = "cursor-pointer rounded-full border border-solid border-border bg-card px-3 py-1.5 text-xs font-medium text-foreground hover:bg-muted disabled:opacity-50";

function syncTheme(frame: HTMLIFrameElement | null) {
  const theme = document.documentElement.dataset.theme === "dark" ? "dark" : "light";
  frame?.contentWindow?.postMessage({ type: "ipgw-demo:theme", theme }, window.location.origin);
}
function frameStyle(active: boolean) {
  return "relative w-full min-w-0 overflow-hidden rounded-xl border border-solid transition-shadow " +
    (active ? "z-20 border-primary/50 shadow-2xl ring-1 ring-primary/20" : "z-10 border-border shadow-md");
}

export function SimulatorShowcase() {
  const desktopRef = useRef<HTMLIFrameElement>(null);
  const trayRef = useRef<HTMLIFrameElement>(null);
  const cli = useRef<CliHandle>(null);
  const trayId = useId();
  const [mounted, setMounted] = useState(false);
  const [ready, setReady] = useState(false);
  const [focused, setFocused] = useState<"desktop" | "cli">("desktop");
  const [trayOpen, setTrayOpen] = useState(false);
  const [state, setState] = useState<{ online: boolean; username: string } | null>(null);

  useEffect(() => {
    function receive(event: MessageEvent) {
      if (event.origin !== location.origin || !event.source) return;
      const fromTray = event.source === trayRef.current?.contentWindow;
      if (!fromTray && event.source !== desktopRef.current?.contentWindow) return;
      const { type, snapshot } = event.data ?? {};
      if (type === "ipgw-demo:state" && !fromTray && typeof snapshot?.online === "boolean" && typeof snapshot.username === "string") {
        setState({ online: snapshot.online, username: snapshot.username });
      } else if (!fromTray && type === "ipgw-demo:focus") {
        setFocused("desktop");
      } else if (fromTray && type === "ipgw-demo:open-dashboard") {
        setTrayOpen(false);
        setFocused("desktop");
        desktopRef.current?.focus();
      }
    }
    window.addEventListener("message", receive);
    const observer = new MutationObserver(() => {
      syncTheme(desktopRef.current);
      syncTheme(trayRef.current);
    });
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
    setMounted(true);
    return () => { window.removeEventListener("message", receive); observer.disconnect(); };
  }, []);

  const request = useCallback(async ({ command, effect }: Parsed): Promise<Reply> => {
    const target = desktopRef.current?.contentWindow;
    if (!target) throw new Error("桌面窗口尚未就绪");
    const msg = effect?.type === "kick"
      ? { type: "ipgw-demo:navigate", tab: "sessions", action: "kick", sid: effect.sid, all: effect.all }
      : { type: "ipgw-demo:cli", command };
    const { port1, port2 } = new MessageChannel();
    try {
      return await new Promise<Reply>((resolve, reject) => {
        const timeout = window.setTimeout(() => reject(new Error("桌面窗口响应超时")), 5000);
        port1.onmessage = ({ data }) => {
          clearTimeout(timeout);
          if (data?.command === command && data.data) resolve(data);
          else reject(new Error(data?.error || "演示请求失败"));
        };
        target.postMessage(msg, location.origin, [port2]);
      });
    } finally {
      port1.close();
      port2.close();
    }
  }, []);

  function navigate(scene: typeof scenes[number]) {
    setFocused("desktop");
    setTrayOpen(false);
    desktopRef.current?.focus();
    desktopRef.current?.contentWindow?.postMessage({ type: "ipgw-demo:navigate", ...scene }, location.origin);
  }

  return <section aria-label="IPGW-Meta 交互模拟器" className="not-content isolate min-w-0 space-y-3 text-sm leading-normal text-foreground">
    <div role="group" aria-label="快捷场景" className="flex flex-wrap gap-1.5">
      {scenes.map(scene => <button type="button" className={button} key={scene.label} disabled={!ready} onClick={() => navigate(scene)}>{scene.label}</button>)}
    </div>
    <p className="m-0 text-xs text-muted-foreground">点击任意窗口即可置顶交互 · 左侧终端可直接键入命令</p>
    <div className="flex min-w-0 flex-col gap-4 lg:relative lg:h-[680px]">
      <div className={frameStyle(focused === "cli") + " h-[460px] lg:absolute lg:left-0 lg:top-0 lg:h-[580px] lg:w-[56%]"}
        onFocusCapture={() => setFocused("cli")} onPointerDownCapture={() => { setFocused("cli"); cli.current?.focus(); }}
        onClick={() => cli.current?.focus()}>
        <XtermCli ref={cli} request={request} ready={ready}/>
      </div>
      <div className={frameStyle(focused === "desktop") + " h-[580px] bg-card lg:absolute lg:right-0 lg:top-[64px] lg:h-[616px] lg:w-[74%]"}
        onPointerDown={() => setFocused("desktop")} onFocusCapture={() => setFocused("desktop")}>
        {mounted && <iframe ref={desktopRef} src={base + "app-demo/demo.html"} title="IPGW-Meta 桌面客户端 1:1 交互演示"
          className="block h-full w-full border-0" onLoad={() => { syncTheme(desktopRef.current); setReady(true); }}/>}
      </div>
    </div>
    <div className="relative flex min-w-0 justify-end">
      <button type="button" className={button + " inline-flex items-center gap-2"} aria-expanded={trayOpen} aria-controls={trayId}
        onClick={() => setTrayOpen(open => !open)}>
        <img src={base + "logo.png"} alt="" width={16} height={16}/>
        <span aria-hidden="true" className={"size-2 rounded-full " + (state?.online ? "bg-emerald-500" : "bg-zinc-400")}/>
        <span>{state ? [state.username, state.online ? "在线" : "离线"].filter(Boolean).join(" · ") : "正在同步…"}</span>
        <span>托盘快控</span>
      </button>
      {trayOpen && <div id={trayId} className="absolute right-0 bottom-full z-30 mb-2 w-[340px] max-w-full overflow-hidden rounded-xl border border-solid border-border bg-card shadow-xl">
        <iframe ref={trayRef} src={base + "app-demo/demo.html?view=tray"} title="IPGW-Meta 系统托盘快控面板"
          className="block h-[420px] w-full border-0" onLoad={() => syncTheme(trayRef.current)}/>
      </div>}
    </div>
  </section>;
}
export default SimulatorShowcase;

