import { test, expect } from "./fixture.mjs";

for (const scale of [1, 1.25, 1.5, 1.75, 2]) {
  test.describe("display scale " + scale, () => {
    test.use({ deviceScaleFactor: scale, colorScheme: scale === 1 || scale === 1.5 ? "light" : "dark" });
    test("login help is centered and can be pinned without reflow", async ({ app, page }) => {
      await app.start();
      const label = page.getByText("临时登录", { exact: true });
      const help = page.getByRole("button", { name: "密码和 IPGW Key 怎么选" });
      const before = await label.boundingBox();
      const icon = await help.locator("svg").boundingBox();
      expect(Math.abs(before.y + before.height / 2 - icon.y - icon.height / 2)).toBeLessThanOrEqual(1);
      await help.hover();
      await expect(help).toHaveAttribute("aria-expanded", "true");
      await help.click();
      await page.mouse.move(0, 0);
      await expect(page.getByRole("link", { name: /获取 IPGW Key/ })).toBeVisible();
      expect(await label.boundingBox()).toEqual(before);
      await page.keyboard.press("Escape");
      await expect(help).toHaveAttribute("aria-expanded", "false");
    });
  });
}

test("rule navigation and switch remain independent", async ({ app, page }) => {
  const rule = { id: "one", name: "演示规则", interval_seconds: 60, enabled: true };
  const snapshot = { rules: [{ rule, state: "online" }], enabled_count: 1, online_count: 1, alert_count: 0 };
  await app.start({
    fixtures: {
      keepalive: snapshot,
      "keepalive/rules": { ...snapshot, rules: [{ rule: { ...rule, enabled: false }, state: "disabled" }] },
    },
  });
  const link = page.getByTitle("查看规则与恢复指引");
  const toggle = page.getByRole("switch", { name: "切换 演示规则 自动重连" });
  await toggle.click();
  await expect(toggle).not.toBeChecked();
  await expect(link).toBeVisible();
  await link.hover();
  await expect(link).toHaveCSS("text-decoration-line", "none");
  await expect(link).not.toHaveCSS("background-color", "rgba(0, 0, 0, 0)");
  await link.press("Enter");
  await expect(page.locator("#keepalive-one")).toBeFocused();
  expect(app.operations.filter((op) => op === "keepalive/rules")).toHaveLength(1);
  expect(app.operations).not.toContain("keepalive/trigger");
});

test("native disclosures have one rotating outline arrow and keyboard support", async ({ app, page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await app.start({ fixtures: { "system/info": { os: "windows", data_directory_state: "invalid" } } });
  const summary = page.locator("summary").filter({ hasText: "查看修复步骤" });
  await expect(summary).toHaveCSS("list-style-type", "none");
  const arrow = summary.locator("svg");
  await expect(arrow).toHaveCount(1);
  await expect(arrow).toHaveCSS("transition-duration", "0s");
  await summary.press("Enter");
  await expect(arrow).not.toHaveCSS("transform", "none");
  await summary.press("Space");
  await expect(arrow).toHaveCSS("transform", "none");
  await app.navigate("账号配置", "已保存的账号配置");
  await app.button("新增配置").click();
  const more = page.locator("summary").filter({ hasText: "更多选项" });
  await expect(more.locator("svg")).toHaveCount(1);
  await more.click();
  await expect(more.locator("svg")).not.toHaveCSS("transform", "none");
});
