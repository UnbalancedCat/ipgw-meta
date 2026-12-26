// After building the site, run node web/demo-e2e/capture-readme.mjs [preview-port].
import { strict as assert } from "node:assert";
import { mkdir, writeFile } from "node:fs/promises";
import { chromium, expect } from "@playwright/test";
import versions from "../../site/src/download-versions.json" with { type: "json" };

const port = Number(process.argv[2] ?? 4321);
assert(Number.isInteger(port) && port > 0 && port < 65536);
const origin = "http://127.0.0.1:" + port;
assert.match(versions.ui, /^ui-v\d+\.\d+\.\d+(?:-beta)?$/);
const output = new URL("../../docs/assets/screenshots/" + versions.ui + "/", import.meta.url);
const browser = await chromium.launch({
  channel: process.env.IPGW_TEST_BROWSER || (process.platform === "win32" ? "msedge" : undefined),
  headless: true,
  // Keep shadow and icon rasterization on the same software path for both themes.
  args: ["--disable-gpu", "--num-raster-threads=1"],
});
const captures = new Map();
try {
  for (const colorScheme of ["light", "dark"]) {
    const page = await browser.newPage({
      viewport: { width: 1700, height: 940 }, deviceScaleFactor: 2, colorScheme,
      reducedMotion: "reduce", locale: "zh-CN", timezoneId: "Asia/Shanghai", serviceWorkers: "block",
    });
    const problems = [];
    page.setDefaultTimeout(10000);
    await page.route("**/*", route => {
      const url = new URL(route.request().url());
      if (url.origin === origin && !url.pathname.startsWith("/api/") && route.request().method() === "GET") {
        return route.continue();
      }
      problems.push("unexpected request");
      return route.abort();
    });
    page.on("pageerror", error => problems.push(error.name));
    page.on("response", r => { if (r.status() >= 400) problems.push(r.status()); });
    const time = new Date("2026-12-18T20:30:00+08:00");
    await page.clock.setFixedTime(time);
    await page.addInitScript(value => Object.defineProperty(performance, "timeOrigin", { value }), time.getTime());
    await page.goto(origin + "/#demo");
    const manifest = await page.evaluate(async () => (await fetch("/download-versions.json")).json());
    assert.deepEqual(manifest, versions, "rebuild the site before taking screenshots");
    await expect(page.locator("html")).toHaveAttribute("data-theme", colorScheme);
    const stage = page.locator("#demo .demo-window");
    const terminal = stage.locator(".terminal-window");
    const history = terminal.locator(".xterm-accessibility-tree");
    const input = terminal.locator("textarea.xterm-helper-textarea");
    await stage.scrollIntoViewIfNeeded();
    await expect(terminal.locator("header")).toContainText(versions.cli);
    await expect(history).toContainText("Username");
    // Use the same CLI commands in both themes instead of a random logo style.
    await terminal.getByRole("button", { name: "清屏" }).click();
    for (const line of ["ipgw-meta logo --style ascii", "ipgw-meta status"]) {
      await input.pressSequentially(line);
      await input.press("Enter");
      await expect(history).toContainText(line);
    }
    await expect(history).toContainText(/________[\s\S]*Username[\s\S]*20260001[\s\S]*10\.10\.24\.108/);
    await page.locator("#demo").getByRole("button", { name: "桌面", exact: true }).click();
    await page.mouse.move(0, 0);
    for (const selector of [".desktop-window", ".phone-window"]) {
      const client = stage.frameLocator(selector + " iframe");
      await expect(client.locator("main")).toContainText("已在线");
      await expect(client.locator("main")).toContainText("20260001");
      await expect(client.locator("main")).toContainText("WLAN");
      await expect.poll(() => client.locator("html").evaluate(el => el.classList.contains("dark"))).toBe(colorScheme === "dark");
    }
    await stage.evaluate(el => el.scrollIntoView({ block: "center" }));
    for (const frame of page.frames()) await frame.evaluate(() => document.fonts.ready);
    const box = await stage.boundingBox();
    assert(box && box.width > 1500 && box.height > 530);
    const clip = { x: Math.floor(box.x) - 23, y: Math.floor(box.y) - 16,
      width: Math.ceil(box.width) + 46, height: Math.ceil(box.height) + 28 };
    const toolbar = await page.locator("#demo .demo-bar").boundingBox();
    assert(toolbar && toolbar.y > clip.y + clip.height);
    // Preserve the three windows and their shadows on GitHub's own page colour.
    await stage.evaluate(el => {
      for (let node = el; node; node = node.parentElement) node.style.setProperty("background", "transparent", "important");
    });
    for (const selector of [".terminal-window", ".desktop-window", ".phone-window"]) {
      const rect = await stage.locator(selector).boundingBox();
      assert(rect && rect.x >= clip.x && rect.x + rect.width <= clip.x + clip.width);
      assert(rect.y >= clip.y && rect.y + rect.height <= clip.y + clip.height);
    }
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    const data = await page.screenshot({ animations: "disabled", scale: "device", clip, omitBackground: true });
    assert.deepEqual([data.readUInt32BE(16), data.readUInt32BE(20)], [clip.width * 2, clip.height * 2]);
    assert.deepEqual(problems, []);
    captures.set(colorScheme === "dark" ? "readme-dark.png" : "readme.png", data);
    await page.close();
  }
} finally {
  await browser.close();
}
assert(!captures.get("readme.png").equals(captures.get("readme-dark.png")));
await mkdir(output, { recursive: true });
for (const [name, data] of captures) {
  await writeFile(new URL(name, output), data);
  console.log(versions.cli, versions.ui, name, data.readUInt32BE(16), data.readUInt32BE(20), data.length);
}
