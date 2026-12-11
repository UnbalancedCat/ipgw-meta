import { useLayoutEffect, useRef, type RefObject } from "react";
import { isTabSwipeStart, lockTabSwipeAxis, tabSwipeDirection, type MobileSwipeDirection } from "../lib/mobileSwipe";

const EDITABLE_TARGETS = "input, textarea, select, [contenteditable]:not([contenteditable='false'])";
const PROTECTED_TARGETS = [
  EDITABLE_TARGETS,
  "a, button, form, label, summary, iframe, audio[controls], video[controls]",
  "[data-no-tab-swipe], [aria-modal='true'], [draggable='true'], [tabindex]:not([tabindex='-1'])",
  "[role~='button'], [role~='link'], [role~='switch'], [role~='checkbox'], [role~='radio']",
  "[role~='combobox'], [role~='listbox'], [role~='option'], [role~='slider'], [role~='tab']",
  "[role~='menu'], [role~='menuitem'], [role~='dialog'], [role~='alertdialog'], [role~='textbox']",
].join(", ");

type TabSwipeOptions = {
  contentRef: RefObject<HTMLElement | null>;
  enabled: boolean;
  activeTab: string;
  onSwipe: (direction: MobileSwipeDirection) => void;
};

type Gesture = {
  touchId: number;
  startX: number;
  startY: number;
  coordinates: (number | undefined)[];
  horizontal: boolean;
};

function canStartFrom(event: TouchEvent, content: HTMLElement, view: Window): boolean {
  const path = event.composedPath();
  if (!path.includes(content)) return false;
  for (const target of path) {
    if (!(target instanceof Element)) continue;
    if (target.matches(PROTECTED_TARGETS)) return false;
    if (target === content) return true;

    // A horizontal scroller owns the swipe even at either end of its range.
    if (target.scrollWidth > target.clientWidth) {
      const { overflowX } = view.getComputedStyle(target);
      if (overflowX === "auto" || overflowX === "scroll" || overflowX === "overlay") return false;
    }
  }
  return false;
}

function hasSelectedText(doc: Document): boolean {
  const selection = doc.getSelection();
  return selection !== null && !selection.isCollapsed;
}

export function useMobileTabSwipe({ contentRef, enabled, activeTab, onSwipe }: TabSwipeOptions) {
  const onSwipeRef = useRef(onSwipe);
  useLayoutEffect(() => {
    onSwipeRef.current = onSwipe;
  }, [onSwipe]);

  useLayoutEffect(() => {
    const content = contentRef.current;
    if (!enabled || !content) return;
    const doc = content.ownerDocument;
    const view = doc.defaultView;
    if (!view) return;
    const viewport = view.visualViewport;
    let gesture: Gesture | null = null;

    const reset = () => {
      gesture = null;
    };
    const readCoordinates = () => [
      content.scrollLeft,
      content.scrollTop,
      view.innerWidth,
      view.innerHeight,
      viewport?.width,
      viewport?.height,
      viewport?.offsetLeft,
      viewport?.offsetTop,
      viewport?.scale,
    ];

    const start = (event: TouchEvent) => {
      // The document sees a second finger even when it lands outside the main content.
      reset();
      if (event.touches.length !== 1 || (viewport?.scale ?? 1) !== 1) return;
      const touch = event.touches.item(0);
      if (!touch) return;
      const visibleX = touch.clientX - (viewport?.offsetLeft ?? 0);
      if (!isTabSwipeStart(visibleX, viewport?.width ?? view.innerWidth)) return;
      if (hasSelectedText(doc) || doc.activeElement?.matches(EDITABLE_TARGETS) || !canStartFrom(event, content, view)) return;

      gesture = {
        touchId: touch.identifier,
        startX: touch.clientX,
        startY: touch.clientY,
        coordinates: readCoordinates(),
        horizontal: false,
      };
    };

    const move = (event: TouchEvent) => {
      if (!gesture) return;
      const touch = event.touches.item(0);
      if (event.touches.length !== 1 || touch?.identifier !== gesture.touchId) {
        reset();
        return;
      }
      if (gesture.horizontal) return;

      const axis = lockTabSwipeAxis(touch.clientX - gesture.startX, touch.clientY - gesture.startY);
      if (axis === "cancelled") reset();
      else if (axis === "horizontal") gesture.horizontal = true;
    };

    const finish = (event: TouchEvent) => {
      const started = gesture;
      reset();
      if (!started || event.touches.length !== 0 || event.changedTouches.length !== 1) return;
      const touch = event.changedTouches.item(0);
      if (touch?.identifier !== started.touchId || hasSelectedText(doc)) return;
      if (readCoordinates().some((value, index) => value !== started.coordinates[index])) return;

      const direction = tabSwipeDirection(touch.clientX - started.startX, touch.clientY - started.startY);
      if (direction) onSwipeRef.current(direction);
    };

    const listeners = new AbortController();
    const passiveCapture = { capture: true, passive: true, signal: listeners.signal };
    doc.addEventListener("touchstart", start, passiveCapture);
    content.addEventListener("touchmove", move, passiveCapture);
    content.addEventListener("touchend", finish, passiveCapture);
    content.addEventListener("touchcancel", reset, passiveCapture);
    content.addEventListener("scroll", reset, passiveCapture);
    doc.addEventListener("visibilitychange", reset, passiveCapture);
    view.addEventListener("blur", reset, passiveCapture);
    view.addEventListener("pagehide", reset, passiveCapture);
    view.addEventListener("resize", reset, passiveCapture);
    view.addEventListener("orientationchange", reset, passiveCapture);
    viewport?.addEventListener("resize", reset, passiveCapture);
    viewport?.addEventListener("scroll", reset, passiveCapture);

    return () => listeners.abort();
  }, [contentRef, enabled, activeTab]);
}
