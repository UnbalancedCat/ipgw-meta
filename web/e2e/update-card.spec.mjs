import { test, expect } from "./fixture.mjs";

const settings = "前往设置 →";

for (const mode of ["upgrade", "dev"]) {
  test(mode + " opens history settings directly from the first screen", async ({ app, page }) => {
    const dev = mode === "dev";
    const acknowledgements = [];
    if (!dev) await page.setViewportSize({ width: 320, height: 710 });
    await page.emulateMedia({
      colorScheme: dev ? "dark" : "light",
      reducedMotion: dev ? "reduce" : "no-preference",
    });
    await app.start({
      mode,
      desktop: dev,
      // The startup demo simulates a new feature even when storage is already configured.
      accounts: dev ? ["demo"] : [],
      response: (op, request) => {
        if (op === "update/changelog/seen") acknowledgements.push(request.postDataJSON());
      },
    });

    const dialog = page.getByRole("dialog");
    const card = dialog.getByRole("region", { name: "账单与历史" });
    await expect(card).toBeInViewport({ ratio: 0.99 });
    const link = card.getByRole("button", { name: settings });
    await expect(link).toBeEnabled();
    const firstNote = dialog.getByText("登录与账号", { exact: true });
    expect((await card.boundingBox()).y).toBeLessThan((await firstNote.boundingBox()).y);
    await expect(dialog).toContainText("修复与兼容");
    expect(acknowledgements).toEqual([]);

    await link.click();
    const target = page.locator("#history-settings");
    await expect(target).toHaveAttribute("data-highlight", "");
    await expect(target).toBeInViewport();
    await expect(target).toBeFocused();
    await expect(dialog).toHaveCount(0);
    if (dev) await expect(target).toHaveCSS("transition-duration", "0s");
    const height = (await target.boundingBox()).height;
    await expect(target).not.toHaveAttribute("data-highlight", "");
    expect((await target.boundingBox()).height).toBe(height);
    expect(acknowledgements).toEqual(dev ? [] : [{ action: "seen", claim: "local" }]);
  });
}

test("an upgrade does not promote history when already enabled", async ({ app, page }) => {
  await app.start({ mode: "upgrade", accounts: ["demo"] });
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("修复与兼容");
  await expect(dialog.getByRole("button", { name: settings })).toHaveCount(0);
});

test("manual upgrade and billing previews remain display-only", async ({ app, page }) => {
  await app.start({ mode: "dev", desktop: true });
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await page.keyboard.press("Escape");
  await app.navigate("设置与安全", "开发调试");
  for (const name of ["老用户升级", "账单引导"]) {
    await app.button(name).click();
    await expect(dialog.getByRole("button", { name: settings })).toBeDisabled();
    await dialog.getByRole("button", { name: "知道了" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(page.locator("#history-settings")).not.toHaveAttribute("data-highlight", "");
  }
  expect(app.operations.some((op) => op.startsWith("update/changelog"))).toBe(false);
});
