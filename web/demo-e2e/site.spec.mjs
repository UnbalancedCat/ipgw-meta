import { test as base, expect } from "@playwright/test";

const test = base.extend({
  site: async ({ page, baseURL }, use) => {
    const problems = [];
    page.on("pageerror", e => problems.push(e.name));
    page.on("response", r => { if (r.status() >= 400) problems.push(r.status()); });
    await page.route("**/*", route => {
      const { origin, pathname } = new URL(route.request().url());
      if (origin === baseURL && !pathname.startsWith("/api/")) return route.continue();
      problems.push("unexpected network request");
      return route.abort();
    });
    await page.goto("/");
    await expect(button(page, "流量账单")).toBeEnabled();
    await use(page.frameLocator('iframe[title*="客户端"]'));
    expect(problems).toEqual([]);
  },
});
const button = (scope, name) => scope.getByRole("button", { name, exact: true });

test("desktop, tray and terminal share a synthetic session", async ({ page, site }) => {
  await expect(site.locator("main")).toContainText("已在线");
  await button(page, "命令行").click();
  await button(page, "logout").click();
  const indicator = page.locator(".tray-button span");
  await expect(indicator).toHaveAttribute("data-online", "false");
  await button(page, "托盘快控").click();
  const tray = page.frameLocator('iframe[title*="托盘"]');
  await expect(tray.locator("body")).toContainText("离线");
  await button(tray, "登录").click();
  await expect(indicator).toHaveAttribute("data-online", "true");
  await tray.getByTitle("打开完整仪表盘").click();
  await expect(site.locator("main")).toContainText("已在线");
  await button(site, "密码登录").click();
  await expect(site.locator("body")).toContainText("演示不接收个人资料");
  await expect(site.locator('input[type="password"]:not([readonly])')).toHaveCount(0);
});

test("remaining desktop views, QR simulation and safe profile form", async ({ page, site }) => {
  for (const [tab, title] of [
    ["网络网卡", "多网卡枚举"],
    ["日志", "运行日志"],
    ["设置与安全", "通用偏好"],
    ["账号配置", "已保存的账号配置"],
  ]) {
    await button(site, tab).click();
    await expect(site.locator("main")).toContainText(title);
  }
  await button(site, "新增配置").first().click();
  await expect(site.locator("input[readonly]").first()).toBeVisible();
  await button(page, "重置演示").click();
  await button(site, "扫码登录").click();
  await expect(site.locator("body")).toContainText("仅作演示，无需扫码");
  await expect(site.locator("body")).not.toContainText("仅作演示，无需扫码");
  await expect(site.locator("main")).toContainText("模拟扫码登录完成");
});

test("charts, navigation, theme and fullscreen", async ({ page, site }) => {
  await button(page, "流量账单").click();
  await expect(site.locator(".calendar-cells")).toBeVisible();
  await expect(site.locator(".calendar-cells button[data-date]").first()).toBeAttached();
  await button(site, "结算账单").click();
  await expect(site.locator("main")).toContainText("BILL-");
  await button(site, "缴费记录").click();
  await expect(site.locator("main")).toContainText("PAY-");
  await button(page, "在线设备").click();
  await expect(site.locator("main")).toContainText("手机");
  await button(page, "自动重连").click();
  await expect(site.locator("main")).toContainText("添加规则");
  await button(page, "切换明暗主题").click();
  await expect(site.locator("html")).toHaveClass(/dark/);
  await button(page, "全屏体验").click();
  await expect(page.locator(".home-nav")).toBeHidden();
  await button(page, "连接状态").click({ timeout: 4000 });
  await page.keyboard.press("Escape");
  await expect(page.locator(".home-nav")).toBeVisible();
});

test("release asset selection and Chinese documentation search", async ({ page, site }) => {
  await expect(site.locator("main")).toBeVisible();
  await page.locator(".intro .primary").click();
  const links = page.locator(".downloads .primary");
  await expect(links).toHaveAttribute("href", /ui-v0\.2\.0-beta\/ipgw-gui-windows-amd64\.zip$/);
  await button(page, "Linux x64").click();
  await expect(links).toHaveCount(2);
  await button(page, "独立 WebUI").click();
  await button(page, "Linux ARM64").click();
  await expect(links).toHaveAttribute("href", /ipgw-web-linux-arm64\.tar\.gz$/);
  await button(page, "命令行 CLI").click();
  await expect(links).toHaveAttribute("href", /v1\.9\.5\/ipgw-meta-linux-arm64\.tar\.gz$/);
  await button(page, "Docker").click();
  await expect(page.locator(".command")).toContainText("ipgw-meta:0.2.0-beta");
  await page.locator("[data-open-modal]").click();
  await page.locator("dialog input").first().fill("热力图");
  await expect(page.locator("dialog[open]")).toContainText("找到");
  await page.locator('dialog a[href*="/guides/devices-and-billing/"]').first().click({ timeout: 5000 });
  await expect(page.locator("h1")).toHaveText("在线设备与账单");
});

for (const width of [320, 390, 768, 1024]) {
  test("responsive demo and downloads at " + width, async ({ page, site }) => {
    await page.setViewportSize({ width, height: 820 });
    await expect(site.locator("main")).toBeVisible();
    // The decorative SVG extends from the text column to both viewport edges.
    const fits = element => {
      const rect = element.getBoundingClientRect();
      return rect.left >= -1 && rect.right <= innerWidth + 1 && element.scrollWidth <= element.clientWidth + 1;
    };
    for (const selector of ["html", ".demo-bar", ".scenes", ".home-nav", ".intro h1", ".actions", ".installer"]) {
      expect(await page.locator(selector).evaluate(fits), selector).toBe(true);
    }
    await button(page, "流量账单").click();
    await expect(site.locator(".calendar-cells")).toBeVisible();
    await button(page, "托盘快控").click();
    await expect(page.locator(".tray-popover")).toBeInViewport({ ratio: 0.98 });
    await button(page, "重置演示").click();
    await expect(site.locator("main")).toContainText("校园网连接状态");
    await page.goto("/getting-started/desktop-gui/");
    await expect(page.locator('img[src="/screenshots/tray.png"]')).toBeVisible();
    expect(await page.locator("html").evaluate(fits)).toBe(true);
  });
}
