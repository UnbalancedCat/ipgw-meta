import assert from "node:assert/strict";
import test from "node:test";
import { uiUpdateState } from "../src/lib/update.ts";

const ui = {
  current_version: "ui-v0.1.14-beta",
  latest_version: "ui-v0.1.15-beta",
  update_available: true,
  platform: "windows-amd64",
  release_url: "https://example.com/ui-release",
};

test("only the UI result supplies the application update and release link", () => {
  const core = { ...ui, latest_version: "v1.8.2", release_url: "https://example.com/cli-release" };
  assert.deepEqual(uiUpdateState({ ui, core }), {
    kind: "available",
    version: ui.latest_version,
    releaseURL: ui.release_url,
  });
  assert.equal(uiUpdateState({ ui: { ...ui, update_available: false }, core }).kind, "no_update");
  assert.equal(uiUpdateState({ ui: { ...ui, latest_version: undefined }, core }).kind, "no_release");
});

test("a UI error takes precedence over application and CLI release fields", () => {
  assert.deepEqual(uiUpdateState({ ui: { ...ui, error: "release check failed" }, core: ui }), {
    kind: "error",
    detail: "release check failed",
  });
});
