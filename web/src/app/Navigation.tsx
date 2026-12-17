import React from "react";
import {
  Laptop,
  Network,
  PanelLeftClose,
  PanelLeftOpen,
  ScrollText,
  Settings,
  ShieldCheck,
  Users,
  Wallet,
  Wifi,
} from "lucide-react";
import { api } from "../lib/api";
import { Button } from "../components/ui";
import { MobileTopBar } from "../components/MobileNav";
import { type MobileTabKey as TabKey } from "../lib/mobileTabs";
import { type AppView } from "./useApplication";

export function Navigation({
  app,
  handleTopBarMouseDown,
}: {
  app: AppView;
  handleTopBarMouseDown: React.MouseEventHandler;
}) {
  const {
    sidebarCollapsed,
    setSidebarCollapsed,
    narrowViewport,
    auth,
    tab,
    selectTab,
    isMobileLayout,
    isBetaVersion,
    availableUpdate,
  } = app;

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
  const toggleSidebar = () => {
    setSidebarCollapsed((prev) => {
      const next = !prev;
      localStorage.setItem("ipgw_sidebar_collapsed", next ? "1" : "0");
      return next;
    });
  };

  return (
    <>
      {/* Mobile Top Bar (WebUI < 640px or ?preview=mobile; never shown in Desktop GUI) */}
      {isMobileLayout && (
        <MobileTopBar activeTab={tab} onSelectTab={selectTab} hasUpdate={Boolean(availableUpdate)} />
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
                <img src="/logo.png" alt="IPGW-Meta" className="h-6 w-6 shrink-0 object-contain" />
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
                        className={`relative flex items-center rounded-lg py-2 font-medium transition-colors whitespace-nowrap cursor-pointer ${
                          isCompactSidebar ? "justify-center px-2 text-xs" : "gap-2.5 px-3 text-sm"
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
    </>
  );
}
