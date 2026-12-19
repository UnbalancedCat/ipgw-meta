import assert from "node:assert/strict";
import test from "node:test";
import { groupForTab, MOBILE_NAV_GROUPS, neighboringMobileTab } from "../src/lib/mobileTabs.ts";

test("mobile swipe follows the top bar order within each group", () => {
  const expected = [
    ["status", ["overview", "sessions", "account"]],
    ["config", ["profiles", "network", "reconnect"]],
    ["system", ["settings", "logs", "about"]],
  ];
  assert.deepEqual(
    MOBILE_NAV_GROUPS.map((group) => [group.key, group.tabs.map((tab) => tab.key)]),
    expected,
  );
  for (const [group, tabs] of expected) {
    for (const [index, tab] of tabs.entries()) {
      assert.equal(groupForTab(tab), group);
      assert.equal(neighboringMobileTab(tab, "left"), tabs[index + 1]);
      assert.equal(neighboringMobileTab(tab, "right"), tabs[index - 1]);
    }
  }
});