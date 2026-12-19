import { useCallback, useEffect, useRef, useState } from "react";
import { ChartNoAxesCombined, Maximize, Minimize, Monitor, PanelsTopLeft, RefreshCw, RotateCcw, Terminal, Wifi, X } from "lucide-react";
import type { Parsed, Reply } from "./cliEngine";
import { XtermCli } from "./XtermCli";
import { storeKey } from "../../releases";

const url = "/app-demo/demo.html";
const scenes = [
  { label: "连接状态", tab: "overview", icon: Wifi },
  { label: "流量账单", tab: "account", icon: ChartNoAxesCombined },
  { label: "在线设备", tab: "sessions", icon: Monitor },
  { label: "自动重连", tab: "reconnect", icon: RefreshCw },
  { label: "命令行", tab: "cli", icon: Terminal },
];

function sendTheme(frame: HTMLIFrameElement | null) {
  const theme = document.documentElement.dataset.theme === "dark" ? "dark" : "light";
  frame?.contentWindow?.postMessage({ type: "ipgw-demo:theme", theme }, location.origin);
}

export function SimulatorShowcase() {
  const desktop = useRef<HTMLIFrameElement>(null);
  const tray = useRef<HTMLIFrameElement>(null);
  const trayButton = useRef<HTMLButtonElement>(null);
  const [generation, setGeneration] = useState(0);
  const [ready, setReady] = useState(false);
  const [failed, setFailed] = useState(false);
  const [tab, setTab] = useState("overview");
  const [terminal, setTerminal] = useState(false);
  const [trayOpen, setTrayOpen] = useState(false);
  const [online, setOnline] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const [minimized, setMinimized] = useState(false);

  // Install the message listener before mounting the same-origin frame.
  useEffect(() => setGeneration(1), []);

  useEffect(() => {
    if (ready) return;
    const timeout = setTimeout(() => setFailed(true), 12000);
    return () => clearTimeout(timeout);
  }, [ready, generation]);

  useEffect(() => {
    const escape = () => {
      if (trayOpen) { setTrayOpen(false); trayButton.current?.focus(); }
      else setExpanded(false);
    };
    function receive(event: MessageEvent) {
      if (event.origin !== location.origin || !event.source) return;
      const fromTray = event.source === tray.current?.contentWindow;
      if (!fromTray && event.source !== desktop.current?.contentWindow) return;
      const { type, snapshot, action, tab } = event.data ?? {};
      if (type === "ipgw-demo:ready") {
        sendTheme(fromTray ? tray.current : desktop.current);
        if (!fromTray) { setReady(true); setFailed(false); setTab(tab); }
      } else if (type === "ipgw-demo:state" && !fromTray && typeof snapshot?.online === "boolean") {
        setOnline(snapshot.online);
      } else if (type === "ipgw-demo:open-dashboard") {
        setTrayOpen(false); setTerminal(false); setMinimized(false);
        desktop.current?.focus();
      } else if (type === "ipgw-demo:window") {
        if (action === "maximize") setExpanded(value => !value);
        if (action === "minimize" || action === "close") { setMinimized(true); setExpanded(false); }
      } else if (type === "ipgw-demo:escape") escape();
      else if (type === "ipgw-demo:focus" && !fromTray) setTrayOpen(false);
    }
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") escape(); };
    const outside = (event: PointerEvent) => {
      if (event.target instanceof Element && !event.target.closest(".tray-control")) setTrayOpen(false);
    };
    window.addEventListener("message", receive);
    window.addEventListener("keydown", onKey);
    document.addEventListener("pointerdown", outside);
    const observer = new MutationObserver(() => { sendTheme(desktop.current); sendTheme(tray.current); });
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
    return () => {
      window.removeEventListener("message", receive);
      window.removeEventListener("keydown", onKey);
      document.removeEventListener("pointerdown", outside);
      observer.disconnect();
    };
  }, [trayOpen]);

  const request = useCallback(async ({ command, effect }: Parsed): Promise<Reply> => {
    const target = desktop.current?.contentWindow;
    if (!target) throw new Error("演示尚未就绪");
    const { port1, port2 } = new MessageChannel();
    try {
      return await new Promise<Reply>((resolve, reject) => {
        const timeout = window.setTimeout(() => reject(new Error("演示响应超时")), 5000);
        port1.onmessage = ({ data }) => {
          clearTimeout(timeout);
          if (data?.command === command && data.data) resolve(data);
          else reject(new Error(data?.error || "演示请求失败"));
        };
        const kick = effect?.type === "kick" ? { sid: effect.sid, all: effect.all } : {};
        target.postMessage({ type: "ipgw-demo:cli", command, ...kick }, location.origin, [port2]);
      });
    } finally {
      port1.close();
      port2.close();
    }
  }, []);

  function navigate(next: string) {
    if (!expanded) document.getElementById("demo")?.scrollIntoView({ block: "start" });
    setTerminal(next === "cli");
    setMinimized(false);
    setTrayOpen(false);
    if (next !== "cli") desktop.current?.contentWindow?.postMessage({ type: "ipgw-demo:navigate", tab: next }, location.origin);
  }

  function reset() {
    sessionStorage.removeItem(storeKey);
    localStorage.removeItem("ipgw_sidebar_collapsed");
    setFailed(false); setReady(false); setMinimized(false); setTerminal(false); setTrayOpen(false);
    setGeneration(value => value + 1);
  }

  return <div className="simulator" data-expanded={expanded}>
    <div className="demo-bar">
      <div role="group" aria-label="演示场景" className="scenes">
        {scenes.map(({ label, tab: value, icon: Icon }) => <button type="button" key={value}
          aria-pressed={(terminal ? "cli" : tab) === value && !minimized}
          disabled={!ready} onClick={() => navigate(value)}><Icon size={16}/>{label}</button>)}
      </div>
      <div className="demo-tools">
        <small>模拟数据</small>
        <div className="tray-control">
          <button type="button" ref={trayButton} disabled={!ready} className="tray-button" aria-expanded={trayOpen}
            aria-label="托盘快控" title="托盘快控" onClick={() => {
              if (!trayOpen && !expanded) document.getElementById("demo")?.scrollIntoView({ block: "start" });
              setTrayOpen(value => !value);
            }}>
            <span data-online={online}></span>托盘快控
          </button>
          {trayOpen && <div className="tray-popover">
            <iframe ref={tray} src={url + "?view=tray"} title="系统托盘快控" onLoad={() => sendTheme(tray.current)} />
          </div>}
        </div>
        <button type="button" title="重置演示" aria-label="重置演示" onClick={reset}><RotateCcw size={16}/></button>
        <button type="button" title={expanded ? "退出全屏" : "全屏体验"} aria-label={expanded ? "退出全屏" : "全屏体验"}
          onClick={() => setExpanded(value => !value)}>{expanded ? <Minimize size={17}/> : <Maximize size={17}/>}</button>
      </div>
    </div>
    <div className="demo-window">
      {generation > 0 && <iframe key={generation} ref={desktop} src={url} title="IPGW-Meta 客户端交互演示"
        hidden={terminal || minimized} onLoad={() => sendTheme(desktop.current)} />}
      {terminal && <XtermCli ready={ready} request={request}/>}
      {(!ready || minimized) && <div className="demo-cover" role="status">
        {minimized ? <button type="button" onClick={() => setMinimized(false)}><PanelsTopLeft size={19}/>重新打开演示窗口</button>
          : failed ? <button type="button" onClick={reset}><RotateCcw size={18}/>演示未能加载，点击重试</button> : "正在加载交互演示…"}
      </div>}
    </div>
    {expanded && <button className="exit-demo" type="button" onClick={() => setExpanded(false)}><X size={15}/>退出全屏</button>}
  </div>;
}
export default SimulatorShowcase;
