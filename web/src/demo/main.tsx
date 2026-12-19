import { useEffect, useLayoutEffect } from "react";
import { createRoot } from "react-dom/client";
import { AppShell } from "../app/AppShell";
import { CompactWindow } from "../app/CompactWindow";
import { useApplication, type AppView } from "../app/useApplication";
import { api } from "../lib/api";
import "../index.css";
import { installMockBackend } from "./mockServer";

const tray = new URLSearchParams(location.search).get("view") === "tray";
const send = (message: object) => window.parent.postMessage(message, location.origin);
const scenes = ["overview", "account", "sessions", "reconnect"] as const;

// No shell or user-supplied command arguments reach the application.
async function command(msg: Record<string, unknown>, profile: string | undefined) {
  switch (msg.command) {
    case "status": return api.status(profile);
    case "account": return api.accountSummary(profile);
    case "session list": return api.listSessions(profile);
    case "login": return api.login({ profile, method: "password" });
    case "logout": {
      const status = await api.status(profile);
      return status.session === "offline" ? { status, outcome: "already_offline" } : api.logout(profile);
    }
    case "session kick": {
      const { sessions } = await api.listSessions(profile);
      const all = msg.all === true;
      const ids = sessions.map(s => s.id).filter(id => all || id === msg.sid);
      if (!ids.length) throw new Error();
      const result = await api.kickSessions({ profile, ids: all ? undefined : ids, all, confirm: true });
      return { ...result, items: ids.map(session_id => ({ session_id, outcome: result.failed ? "failed" : "kicked" })) };
    }
    default: throw new Error();
  }
}

function Demo() {
  const model = useApplication();
  const { auth, notify, setTheme, selectTab, tab, selectedProfile, profileLoad } = model;

  useLayoutEffect(() => {
    // The published app uses native dialogs and portals. Only allow free text in
    // local filters. Never ask a website visitor to type a credential.
    function protect() {
      for (const input of document.querySelectorAll<HTMLInputElement>("input:not([readonly])")) {
        if (!["text", "tel", "password", "email", "url"].includes(input.type)) continue;
        if (input.closest(".history-search") || input.placeholder === "过滤日志关键词…") continue;
        input.readOnly = true;
        input.autocomplete = "off";
        input.title = "演示模式仅使用预设资料";
        input.placeholder = "演示模式下不可输入";
      }
    }
    const observer = new MutationObserver(protect);
    observer.observe(document.body, { subtree: true, childList: true });
    protect();
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    function sync(event: Event) {
      const next = (event as CustomEvent).detail;
      model.setProfiles(next.profiles);
      model.followDefault.current = false;
      model.setSelectedProfile(next.selected);
      model.setPrefs(next.preferences);
      model.setQrProvider(next.preferences.default_qr_provider);
      model.setLogs(next.logs);
      model.setAutostart(next.autostart);
    }
    const notice = (event: Event) => notify("info", (event as CustomEvent<string>).detail);
    window.addEventListener("ipgw-demo:settings", sync);
    window.addEventListener("ipgw-demo:notice", notice);
    return () => {
      window.removeEventListener("ipgw-demo:settings", sync);
      window.removeEventListener("ipgw-demo:notice", notice);
    };
  }, [notify]);

  useEffect(() => {
    let billing: MutationObserver | undefined;
    async function receive(event: MessageEvent) {
      if (event.origin !== location.origin || event.source !== window.parent) return;
      const msg = event.data;
      if (msg?.type === "ipgw-demo:theme" && ["light", "dark"].includes(msg.theme)) setTheme(msg.theme);
      if (tray) return;
      if (msg?.type === "ipgw-demo:navigate" && scenes.includes(msg.tab)) {
        billing?.disconnect();
        if (model.isMainMiniMode) model.setDesktopMode("full");
        selectTab(msg.tab);
        // The shortcut points at the charts. Normal app navigation still starts at the summary.
        if (msg.tab === "account") {
          const reveal = () => {
            const scroller = model.mainScrollRef.current;
            const section = scroller?.querySelector(".vault");
            if (!scroller || !section) return;
            billing?.disconnect();
            scroller.scrollTop += section.getBoundingClientRect().top - scroller.getBoundingClientRect().top
              - parseFloat(getComputedStyle(scroller).paddingTop) - 14;
          };
          billing = new MutationObserver(reveal);
          billing.observe(document.body, { childList: true, subtree: true });
          reveal();
        } else model.mainScrollRef.current?.scrollTo({ top: 0 });
      }
      const port = event.ports[0];
      if (msg?.type !== "ipgw-demo:cli" || !port) return;
      try {
        const data = await command(msg, selectedProfile || undefined);
        port.postMessage({ command: msg.command, data });
      } catch {
        port.postMessage({ error: "演示请求未完成，请核对命令和设备编号" });
      } finally {
        port.close();
      }
    }
    window.addEventListener("message", receive);
    return () => {
      window.removeEventListener("message", receive);
      billing?.disconnect();
    };
  }, [selectedProfile, selectTab, setTheme, model.isMainMiniMode]);

  useEffect(() => {
    if (auth?.authenticated && profileLoad === "ready") send({ type: "ipgw-demo:ready", tab });
  }, [auth?.authenticated, profileLoad, tab]);

  if (!auth?.authenticated) return <p role="status">正在加载演示…</p>;
  const app: AppView = {
    ...model, auth: { ...auth, desktop_mode: tray || !model.mobileViewport },
    isTrayRoute: tray, isMobileLayout: !tray && model.mobileViewport,
    selectProfile: name => window.dispatchEvent(new CustomEvent("ipgw-demo:select", { detail: name })),
    setOneTimeDialog: choice => {
      if (!choice) return model.setOneTimeDialog(null);
      if (typeof choice !== "function" && choice.mode === "qr") return void model.executeLogin("qr");
      notify("info", "演示不接收个人资料。请使用预设账号的托管登录或模拟扫码。");
    },
  };
  return <>
    {tray || app.isMainMiniMode ? <CompactWindow app={app} /> : <AppShell app={app} />}
    {app.qrOpen && app.qrStatus?.state === "waiting_scan" &&
      <div role="status" className="fixed inset-x-0 top-0 z-[200] bg-emerald-800 text-white text-center text-sm py-2 pointer-events-none">
        仅作演示，无需扫码，稍后自动完成
      </div>}
  </>;
}

installMockBackend();
window.addEventListener("pointerdown", () => send({ type: "ipgw-demo:focus" }), true);
window.addEventListener("keydown", event => {
  if (event.key === "Escape") send({ type: "ipgw-demo:escape" });
});
createRoot(document.getElementById("root")!).render(<Demo />);
