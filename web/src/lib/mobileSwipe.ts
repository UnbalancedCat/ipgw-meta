const EDGE_INSET = 24;
const DIRECTION_LOCK_DISTANCE = 12;
const SWIPE_DISTANCE = 56;
const HORIZONTAL_RATIO = 1.5;

export type MobileSwipeDirection = "left" | "right";

function favorsHorizontal(dx: number, dy: number): boolean {
  return Math.abs(dx) >= Math.abs(dy) * HORIZONTAL_RATIO;
}

export function isTabSwipeStart(clientX: number, viewportWidth: number): boolean {
  return clientX > EDGE_INSET && clientX < viewportWidth - EDGE_INSET;
}

export function lockTabSwipeAxis(dx: number, dy: number): "pending" | "horizontal" | "cancelled" {
  if (Math.max(Math.abs(dx), Math.abs(dy)) < DIRECTION_LOCK_DISTANCE) return "pending";
  return favorsHorizontal(dx, dy) ? "horizontal" : "cancelled";
}

export function tabSwipeDirection(dx: number, dy: number): MobileSwipeDirection | null {
  if (Math.abs(dx) < SWIPE_DISTANCE || !favorsHorizontal(dx, dy)) return null;
  return dx < 0 ? "left" : "right";
}
