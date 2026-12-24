import { expect, test } from "./fixture.mjs";

test("history confirmation fits short content and scrolls to actions in a small viewport", async ({ page, app }) => {
  await page.setViewportSize({ width: 1040, height: 700 });
  await app.start({ accounts: ["demo"], fixtures: { "account/history/preview": {}, "account/history/settings": {} } });
  await app.navigate("设置与安全", "账单与历史");
  await page.getByLabel("全部持久保存", { exact: true }).click();
  await app.button("应用更改").click();
  const dialog = page.locator("dialog.ip-sheet[open]");
  const cancel = dialog.getByRole("button", { name: "取消" });
  const confirm = dialog.getByRole("button", { name: /^确认/ });
  await expect(cancel).toBeInViewport({ ratio: 1 });
  await expect(confirm).toBeInViewport({ ratio: 1 });
  await page.setViewportSize({ width: 360, height: 260 });
  await cancel.scrollIntoViewIfNeeded();
  await expect(cancel).toBeInViewport({ ratio: 1 });
  await cancel.click();
  await expect(dialog).toHaveCount(0);
  await app.button("应用更改").click();
  await confirm.click();
  await expect(dialog).toHaveCount(0);
});

test("shared history dialogs keep actions reachable without committing changes", async ({ page, app }) => {
  await page.setViewportSize({ width: 1040, height: 700 });
  await app.start({
    accounts: ["demo"],
    fixtures: { "account/history/import": { added: 1, duplicates: 0, conflicts: 0, expired: 0, disabled: 0 } },
  });
  const dialog = page.locator("dialog.ip-sheet[open]");
  const dismiss = async () => {
    const cancel = dialog.getByRole("button", { name: "取消" });
    await expect(cancel).toBeInViewport({ ratio: 1 });
    await cancel.click();
    await expect(dialog).toHaveCount(0);
  };
  await app.navigate("设置与安全", "账单与历史");
  await page.getByLabel("自动同步", { exact: true }).click();
  await dismiss();
  for (const action of ["导出 ZIP", "清空全部"]) {
    await app.button("管理数据").click();
    await page.getByText(action, { exact: true }).click();
    await dismiss();
  }
  await page.locator('input[type=file][accept*="zip"]').first().setInputFiles({
    name: "demo.zip", mimeType: "application/zip", buffer: Buffer.alloc(0),
  });
  await dismiss();
  await app.button("流量对比").click();
  await expect(dialog.getByText("记录当前用量", { exact: true })).toBeInViewport();
  await page.keyboard.press("Escape");
  await app.navigate("套餐与账单", "上网流量");
  await app.button("拉取全部历史").click();
  await dismiss();
});
