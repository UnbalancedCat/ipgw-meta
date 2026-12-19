import assert from "node:assert/strict";
import test from "node:test";
import { isTabSwipeStart, lockTabSwipeAxis, tabSwipeDirection } from "../src/lib/mobileSwipe.ts";

test("reserves the first and last 24 pixels for system gestures", () => {
  const width = 360;
  assert.equal(isTabSwipeStart(24, width), false);
  assert.equal(isTabSwipeStart(25, width), true);
  assert.equal(isTabSwipeStart(width - 25, width), true);
  assert.equal(isTabSwipeStart(width - 24, width), false);
});

test("locks at 12 pixels only when movement clearly favors horizontal", () => {
  assert.equal(lockTabSwipeAxis(11, 8), "pending");
  assert.equal(lockTabSwipeAxis(12, 8), "horizontal");
  assert.equal(lockTabSwipeAxis(-12, -8), "horizontal");
  assert.equal(lockTabSwipeAxis(12, 9), "cancelled");
  assert.equal(lockTabSwipeAxis(4, -12), "cancelled");
});

test("requires a 56-pixel horizontal release and keeps the 1.5 ratio", () => {
  assert.equal(tabSwipeDirection(55, 0), null);
  assert.equal(tabSwipeDirection(56, 36), "right");
  assert.equal(tabSwipeDirection(-56, -36), "left");
  assert.equal(tabSwipeDirection(56, 38), null);
  assert.equal(tabSwipeDirection(-56, 70), null);
});
