import assert from "node:assert/strict";
import test from "node:test";
import { pageDecision, mergeBills, mergePoints, recentPoints, profileKey, chartScale, sliceBills } from "../src/lib/history.ts";
import { formatBytes, formatFileSize } from "../src/lib/utils.ts";

test("empty, short, full and repeated pages never advance past the last real page", () => {
  const seen = new Map();
  const full = Array.from({length:10}, (_, id) => ({id}));
  assert.equal(pageDecision(1, [], seen).last, true);
  assert.equal(pageDecision(1, full, seen).last, false);
  seen.set(1, JSON.stringify(full));
  assert.equal(pageDecision(2, [], seen).accept, false);
  assert.equal(pageDecision(2, full, seen).accept, false);
  assert.equal(pageDecision(2, [{id:11}], seen).last, true);
  assert.equal(pageDecision(1, full, seen).accept, true);
});

test("records update by identity, same-day bills remain distinct", () => {
  const rows = Array.from({length:13}, (_, id) => ({id, date:"2026-03-01"}));
  const merged = mergeBills(rows, [{...rows[0], traffic_bytes:70}]);
  assert.equal(merged.length,13);
  assert.equal(merged[0].traffic_bytes,70);
  assert.equal(sliceBills(merged,2,10).length,3);
  assert.equal(sliceBills(merged,1,50).length,13);
  const p = {key:"one", date:"2026-03", queried_at:"2026-03-01T00:00:00Z", traffic_bytes:5};
  const list = mergePoints([p], [{...p,key:"two"},{...p,traffic_bytes:12},{...p,key:"three",date:"2025-12"}]);
  assert.deepEqual(list.map(x => x.traffic_bytes),[5,12,5]);
  assert.equal(recentPoints(list,3,new Date("2026-03-01T00:00:00+08:00")).length,2);
  assert.notEqual(profileKey("a","first"),profileKey("a","second"));
});

test("traffic and chart use decimal units while log files keep binary scaling", () => {
  assert.equal(formatBytes(18500000000),"18.50 GB");
  assert.equal(formatFileSize(1024),"1.00 KB");
  assert.equal(chartScale([{traffic_bytes:18500000000}]).label,"GB");
  assert.ok(chartScale([{traffic_bytes:0}]).top>0);
});
