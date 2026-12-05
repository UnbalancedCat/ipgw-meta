import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "../App";
import "../index.css";
import { installMockBackend } from "./mockServer";
import { api } from "../lib/api";

installMockBackend();
createRoot(document.getElementById("root")!).render(<StrictMode><App /></StrictMode>);

if (window.parent !== window) {
  const view = new URLSearchParams(location.search).get("view") || "desktop";
  window.addEventListener("pointerdown", () => {
    window.parent.postMessage({ type: "ipgw-demo:focus", view }, location.origin);
  }, true);

  // CLI reads and writes use the same profile and mock API as the desktop.
  let profile: string | undefined;
  window.addEventListener("ipgw-demo:settings", event => {
    profile = (event as CustomEvent).detail.selected || undefined;
  });
  window.addEventListener("message", async event => {
    if (view !== "desktop" || event.source !== window.parent || event.origin !== location.origin ||
        event.data?.type !== "ipgw-demo:cli") return;
    const port = event.ports[0];
    if (!port) return;
    const command = event.data.command;
    try {
      let data;
      switch (command) {
        case "status": data = await api.status(profile); break;
        case "account": data = await api.accountSummary(profile); break;
        case "session list": data = await api.listSessions(profile); break;
        case "login": data = await api.login({ profile, method: "password" }); break;
        case "logout": {
          const status = await api.status(profile);
          data = status.session === "offline" ? { status, outcome: "already_offline" } : await api.logout(profile);
          break;
        }
        default: throw new Error();
      }
      port.postMessage({ command, data });
    } catch {
      port.postMessage({ error: "演示请求失败" });
    } finally {
      port.close();
    }
  });
}
