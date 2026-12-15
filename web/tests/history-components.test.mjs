import assert from "node:assert/strict";
import { after, test } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createServer } from "vite";

// Exercise the real TSX modules without a browser, campus requests or a build.
const vite = await createServer({
  configFile: false,
  server: { middlewareMode: true, hmr: false, watch: null },
  optimizeDeps: { noDiscovery: true },
  esbuild: { jsx: "automatic" },
});
after(() => vite.close());
const component = async (name) => (await vite.ssrLoadModule("/src/components/" + name + ".tsx"))[name];
const render = (View, props) => renderToStaticMarkup(createElement(View, props));

test("recovery requires a resettable state and an inspected revision", async () => {
  const Card = await component("AuthRecoveryCard");
  const card = (state, revision) => render(Card, { recovery: { state, revision } });
  for (const state of ["missing", "corrupt"]) {
    assert.match(card(state, "current"), /重置本机授权/);
    assert.doesNotMatch(card(state), /重置本机授权/);
  }
  const blocked = card("unavailable", "current");
  assert.match(blocked, /刷新授权状态/);
  assert.doesNotMatch(blocked, /重置/);
});

test("temporary storage is recoverable, busy reads and cleanup warnings stay distinct", async () => {
  const Notice = await component("StorageNotice");
  const notice = (vault) => render(Notice, { vault });
  assert.match(notice({ storage: "temporary" }), /重试存储/);
  const busy = notice({ storage: "ready", readError: "存储繁忙" });
  assert.match(busy, /重试读取/);
  assert.doesNotMatch(busy, /重试存储/);
  const ready = notice({ storage: "ready", warning: "清理失败" });
  assert.match(ready, /清理失败/);
  assert.doesNotMatch(ready, /重试存储/);
});

test("history settings wait for the index and keep the account visible during a busy retry", async () => {
  const HistorySettings = await component("HistorySettings");
  const base = { accounts: {}, list: [], loading: true, bytes: 0 };
  const view = (vault) => render(HistorySettings, { vault, profiles: [] });
  assert.match(view(base), /正在读取本地历史/);
  assert.doesNotMatch(view(base), /暂无可管理的账号/);
  const account = { id: "a", user: "sample", profiles: ["profile"], count: 6, policy: { months: {}, hours: 6 } };
  const busy = view({ ...base, accounts: { a: account }, list: [account], readError: "存储繁忙" });
  assert.match(busy, /重试读取/);
  assert.match(busy, /已保存 6 条/);
  assert.match(busy, /流量对比/);
});

test("payment chart keeps uncovered months empty and zeroes have no bar markers", async () => {
  const SeriesChart = await component("SeriesChart");
  const points = [7, 0, 0, 8].map((value, i) => ({
    key: String(i), date: "2026-0" + (i + 1), value, count: value ? 1 : 0, unknown: i === 2,
  }));
  const chart = (line) => render(SeriesChart, { points, money: true, line, scroll: {} });
  assert.doesNotMatch(chart(false), /<circle/);
  assert.match(chart(false), /2026-03，未覆盖/);
  assert.equal(chart(true).match(/<circle/g)?.length, 3);
});

test("plain LAN login explains disabled secrets and the profile form asks for fresh input", async () => {
  const Login = await component("OneTimeLoginDialog");
  const props = { open: true, mode: "password", canSaveSecret: false };
  assert.match(render(Login, props), /HTTPS 或本机回环地址/);
  assert.doesNotMatch(render(Login, { ...props, canSaveSecret: true }), /HTTPS 或本机回环地址/);
  const Edit = await component("ProfileEditDialog");
  const form = render(Edit, { open: true, interfaces: [], profile: null, secureTransport: true });
  assert.match(form, /autocomplete="new-password"/i);
});

test("imported gateway records on mobile and desktop agree about missing duration", async () => {
  const { HistoryView, initialView } = await vite.ssrLoadModule("/src/components/HistoryCenter.tsx");
  const row = {
    key: "sample", at: "2026-03-01T12:30", date: "2026-03-01", value: 0, source: "gateway", imported: true,
  };
  const view = { ...initialView, collapsed: { usage: true } };
  const usage = { details: { total: 1, records: [row] } };
  const html = render(HistoryView, { x: { id: "a" }, vault: {}, view, memory: { usage } });
  const article = html.match(/<article[\s\S]*?<\/article>/)?.[0];
  const table = html.match(/<tbody[\s\S]*?<\/tbody>/)?.[0];
  assert.match(article, / · 导入/);
  assert.match(article, /<span>—<\/span>/);
  assert.match(table, / · 导入/);
  assert.match(table, /<td>—<\/td>/);
});

test("reset sends only the inspected revision and explicit confirmation", async (t) => {
  const { api } = await vite.ssrLoadModule("/src/lib/api.ts");
  t.mock.method(globalThis, "fetch", async (path, options) => {
    assert.equal(path, "/api/v1/profiles/purpose/reset");
    assert.equal(options.method, "POST");
    assert.deepEqual(JSON.parse(options.body), { revision: "current", confirm: true });
    return Response.json({ ok: true, data: { reset: true } });
  });
  assert.deepEqual(await api.resetProfilePurposes("current"), { reset: true });
});
