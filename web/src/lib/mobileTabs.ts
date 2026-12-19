import type { MobileSwipeDirection } from "./mobileSwipe";

export const MOBILE_NAV_GROUPS = [
  {
    key: "status",
    label: "状态",
    tabs: [
      { key: "overview", label: "首页" },
      { key: "sessions", label: "在线设备" },
      { key: "account", label: "套餐与账单" },
    ],
  },
  {
    key: "config",
    label: "配置",
    tabs: [
      { key: "profiles", label: "账号配置" },
      { key: "network", label: "网络网卡" },
      { key: "reconnect", label: "自动重连" },
    ],
  },
  {
    key: "system",
    label: "系统",
    tabs: [
      { key: "settings", label: "设置与安全" },
      { key: "logs", label: "日志" },
      { key: "about", label: "关于" },
    ],
  },
] as const;

export type MobileGroupKey = (typeof MOBILE_NAV_GROUPS)[number]["key"];
export type MobileTabKey = (typeof MOBILE_NAV_GROUPS)[number]["tabs"][number]["key"];

function mobileGroup(tab: MobileTabKey) {
  return MOBILE_NAV_GROUPS.find((group) => group.tabs.some((item) => item.key === tab));
}

export function groupForTab(tab: MobileTabKey): MobileGroupKey {
  return mobileGroup(tab)?.key ?? MOBILE_NAV_GROUPS[0].key;
}

export function neighboringMobileTab(
  tab: MobileTabKey,
  direction: MobileSwipeDirection,
): MobileTabKey | undefined {
  const tabs = mobileGroup(tab)?.tabs;
  if (!tabs) return undefined;
  const offset = direction === "left" ? 1 : -1;
  return tabs[tabs.findIndex((item) => item.key === tab) + offset]?.key;
}