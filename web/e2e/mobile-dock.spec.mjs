import { test, expect } from "./fixture.mjs";

test.use({ viewport: { width: 390, height: 800 }, hasTouch: true });

test("touch drag previews a group, cancel restores it, release commits once", async ({ app, page }) => {
  await app.start();
  const nav = page.getByRole("navigation", { name: "主导航" });
  const buttons = nav.getByRole("button");
  const current = nav.locator('[aria-current="page"]');
  const pill = nav.locator(".apple-liquid-pill");
  const box = await nav.boundingBox();
  const touch = await page.context().newCDPSession(page);
  const send = (type, offset) => touch.send("Input.dispatchTouchEvent", {
    type,
    touchPoints: offset == null ? [] : [{ x: box.x + offset, y: box.y + box.height / 2 }],
  });
  const pressure = () => pill.evaluate(el => Number(getComputedStyle(el, "::before").opacity));
  const geometry = () => buttons.evaluateAll(nodes => nodes.map(node => {
    const { x, y, width, height } = node.getBoundingClientRect();
    return [x, y, width, height];
  }));
  const initial = await geometry();
  expect(initial.every(([, , w, h]) => w >= 44 && h >= 44)).toBe(true);
  await send("touchStart", 36);
  await expect.poll(pressure).toBeGreaterThan(0.9);
  await send("touchMove", 168);
  await expect(nav.locator(".dock-active")).toHaveText("系统");
  await expect(current).toHaveText("状态");
  expect(await geometry()).toEqual(initial);
  await send("touchCancel");
  await expect.poll(pressure).toBe(0);
  await expect(nav.locator(".dock-active")).toHaveText("状态");

  await send("touchStart", 36);
  await send("touchMove", 105);
  await send("touchEnd");
  await expect(current).toHaveText("配置");
  await app.navigate("网络网卡", "多网卡枚举");
  await buttons.nth(2).tap();
  await expect(current).toHaveText("系统");
  await buttons.nth(1).press("Enter");
  await expect(page.locator("main")).toContainText("多网卡枚举");
  await buttons.nth(1).tap();
  await expect(page.locator("main")).toContainText("已保存的账号配置");
});

test("refraction follows the actual frame and reduced motion keeps the lens still", async ({ app, page }) => {
  await page.emulateMedia({ reducedMotion: "reduce", colorScheme: "dark" });
  await app.start();
  const dock = page.locator(".apple-liquid-dock");
  const filter = dock.locator("filter");
  await expect(filter).toHaveAttribute("width", "204");
  await expect(filter).toHaveAttribute("height", "54");
  await expect(dock.locator("feImage")).toHaveAttribute("href", /^data:image\/png/);
  const { x, y } = await dock.boundingBox();
  await page.mouse.move(x + 36, y + 26);
  await page.mouse.down();
  await page.mouse.move(x + 166, y + 26);
  const pill = dock.locator(".apple-liquid-pill");
  // While held the lens follows the pointer, even just short of the last slot's center.
  await expect.poll(async () => {
    const bounds = await pill.boundingBox();
    return bounds.x + bounds.width / 2;
  }).toBeCloseTo(x + 166, 1);
  await expect(pill).toHaveCSS("scale", "none");
  expect(await pill.evaluate(el => new DOMMatrix(getComputedStyle(el).transform).a)).toBe(1);
  await page.mouse.up();
  await expect(pill).toHaveCSS("translate", "200%");
  await dock.evaluate(el => { el.parentElement.style.width = "246px"; });
  await expect(filter).toHaveAttribute("width", "246");
  await page.setViewportSize({ width: 640, height: 800 });
  await expect(dock).toHaveCount(0);
});

test("no canvas readback still leaves the blur and navigation usable", async ({ app, page }) => {
  await page.addInitScript(() => {
    HTMLCanvasElement.prototype.toDataURL = () => { throw new Error("readback blocked"); };
  });
  await app.start();
  await app.navigate("配置", "已保存的账号配置");
  const dock = page.locator(".apple-liquid-dock");
  await expect(dock.locator("filter")).toHaveCount(0);
  expect(await dock.evaluate(el => getComputedStyle(el, "::before").backdropFilter)).toContain("blur(");
});
