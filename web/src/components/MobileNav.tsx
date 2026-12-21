import React, { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Settings, SlidersHorizontal, Wifi } from "lucide-react";

import { useDockMotion } from "../hooks/useDockMotion";
import { groupForTab, MOBILE_NAV_GROUPS, type MobileGroupKey, type MobileTabKey } from "../lib/mobileTabs";
import { DockRefraction } from "./DockGlass";

const groupIcons: Record<MobileGroupKey, React.ReactNode> = {
  status: <Wifi />,
  config: <SlidersHorizontal />,
  system: <Settings />,
};

function useMobileBottomAvoidance(): boolean {
  const [needsGestureAvoidance, setNeedsGestureAvoidance] = useState(false);
  const minHeightRef = useRef<number>(
    typeof window !== "undefined" ? window.innerHeight : 0
  );

  useEffect(() => {
    if (typeof window === "undefined") return;

    const standaloneMQ = window.matchMedia(
      "(display-mode: standalone), (display-mode: fullscreen)"
    );

    const evaluate = () => {
      const h = window.innerHeight;
      if (h > 0 && (minHeightRef.current === 0 || h < minHeightRef.current)) {
        minHeightRef.current = h;
      }
      const isFullscreenOrPWA =
        standaloneMQ.matches ||
        Boolean(document.fullscreenElement) ||
        Boolean((navigator as Navigator & { standalone?: boolean }).standalone);
      const toolbarCollapsed =
        minHeightRef.current > 0 && h - minHeightRef.current >= 36;
      setNeedsGestureAvoidance(isFullscreenOrPWA || toolbarCollapsed);
    };

    evaluate();
    window.addEventListener("resize", evaluate);
    document.addEventListener("fullscreenchange", evaluate);
    standaloneMQ.addEventListener("change", evaluate);
    window.visualViewport?.addEventListener("resize", evaluate);

    return () => {
      window.removeEventListener("resize", evaluate);
      document.removeEventListener("fullscreenchange", evaluate);
      standaloneMQ.removeEventListener("change", evaluate);
      window.visualViewport?.removeEventListener("resize", evaluate);
    };
  }, []);

  return needsGestureAvoidance;
}

export function MobileTopBar({
  activeTab,
  onSelectTab,
  hasUpdate,
}: {
  activeTab: MobileTabKey;
  onSelectTab: (tab: MobileTabKey) => void;
  hasUpdate: boolean;
}) {
  const activeGroupKey = groupForTab(activeTab);
  const activeGroup = MOBILE_NAV_GROUPS.find((g) => g.key === activeGroupKey) ?? MOBILE_NAV_GROUPS[0];

  const rowRef = useRef<HTMLDivElement>(null);
  const activeButtonRef = useRef<HTMLButtonElement>(null);

  useLayoutEffect(() => {
    const row = rowRef.current;
    const button = activeButtonRef.current;
    if (!row || !button) return;

    const reveal = () => {
      const viewport = row.getBoundingClientRect();
      const selected = button.getBoundingClientRect();
      if (selected.left < viewport.left) row.scrollLeft += selected.left - viewport.left;
      else if (selected.right > viewport.right) row.scrollLeft += selected.right - viewport.right;
    };

    reveal();
    if (typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(reveal);
    observer.observe(row);
    observer.observe(button);
    return () => observer.disconnect();
  }, [activeTab]);

  return (
    <header className="safe-top-bar fixed top-0 left-0 right-0 z-30 pointer-events-none">
      {/* Extended progressive-blur immersive backdrop: stays solid behind title text, fades smoothly lower down */}
      <div className="harmony-topbar-bg absolute inset-0 -bottom-9 pointer-events-none" />

      <div ref={rowRef} className="relative z-10 pointer-events-auto flex h-[56px] items-end gap-5 px-4 pb-3 overflow-x-auto">
        {activeGroup.tabs.map((item) => {
          const active = item.key === activeTab;
          return (
            <button
              key={item.key}
              ref={active ? activeButtonRef : undefined}
              type="button"
              aria-current={active ? "page" : undefined}
              onClick={() => onSelectTab(item.key)}
              className={`relative inline-flex items-end shrink-0 whitespace-nowrap leading-none transition-all duration-200 cursor-pointer select-none ${
                active
                  ? "text-[26px] font-bold tracking-tight text-foreground"
                  : "text-[18px] font-medium text-muted-foreground/80 hover:text-foreground"
              }`}
            >
              <span>{item.label}</span>
              {item.key === "about" && hasUpdate && (
                <span className="pointer-events-none absolute -top-0.5 -right-2 h-1.5 w-1.5 rounded-full bg-amber-500" />
              )}
            </button>
          );
        })}
      </div>
    </header>
  );
}

export function MobileBottomDock({
  activeTab,
  onSelectGroup,
  hasUpdate,
}: {
  activeTab: MobileTabKey;
  onSelectGroup: (group: MobileGroupKey) => void;
  hasUpdate: boolean;
}) {
  const needsGestureAvoidance = useMobileBottomAvoidance();
  const activeGroupKey = groupForTab(activeTab);
  const activeIdx = MOBILE_NAV_GROUPS.findIndex((g) => g.key === activeGroupKey);
  const count = MOBILE_NAV_GROUPS.length;

  const { pill, move } = useDockMotion(activeIdx);
  const gesture = useRef<{
    id: number;
    start: number;
    left: number;
    slot: number;
    timer: number;
    dragging: boolean;
    preview: number;
  } | null>(null);
  const [preview, setPreview] = useState<number | null>(null);
  // A tap can end before the first frame. Keep only the optical effect
  // alive for the rise, without delaying navigation or pointer release.
  const [lifting, setLifting] = useState(false);
  const liftTimer = useRef<number>(undefined);
  const highlightedIdx = preview ?? activeIdx;

  useLayoutEffect(() => {
    if (preview === null) move.current(activeIdx, false);
  }, [activeIdx, preview, move]);

  useEffect(() => {
    const cancel = () => {
      clearTimeout(gesture.current?.timer);
      clearTimeout(liftTimer.current);
      setLifting(false);
      gesture.current = null;
      setPreview(null);
    };
    window.addEventListener("blur", cancel);
    return () => {
      window.removeEventListener("blur", cancel);
      clearTimeout(liftTimer.current);
      clearTimeout(gesture.current?.timer);
    };
  }, []);

  const clamp = (n: number) => Math.max(0, Math.min(count - 1, n));
  const drag = (clientX: number) => {
    const g = gesture.current;
    if (!g) return;
    g.dragging = true;
    const position = clamp((clientX - g.left) / g.slot - 0.5);
    move.current(position, true);
    const idx = Math.round(position);
    if (idx !== g.preview) {
      g.preview = idx;
      setPreview(idx);
      navigator.vibrate?.(8);
    }
  };

  const handlePointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!e.isPrimary || e.button !== 0 || gesture.current) return;
    const track = e.currentTarget;
    const { left, width } = track.getBoundingClientRect();
    if (!width) return;
    const start = e.clientX;
    const slot = width / count;
    const idx = clamp(Math.floor((start - left) / slot));
    track.setPointerCapture(e.pointerId);
    clearTimeout(liftTimer.current);
    setLifting(true);
    liftTimer.current = window.setTimeout(() => setLifting(false), 170);
    gesture.current = {
      id: e.pointerId, start, left, slot, dragging: false, preview: idx,
      timer: window.setTimeout(() => {
        drag(start);
        navigator.vibrate?.(10);
      }, 140),
    };
    setPreview(idx);
    move.current(idx, true);
  };

  const handlePointerMove = (e: React.PointerEvent<HTMLDivElement>) => {
    const g = gesture.current;
    if (!g || g.id !== e.pointerId) return;
    if (!g.dragging && Math.abs(e.clientX - g.start) <= 5) return;
    clearTimeout(g.timer);
    drag(e.clientX);
  };

  const finishPointer = (e: React.PointerEvent<HTMLDivElement>, cancelled: boolean) => {
    const g = gesture.current;
    if (!g || g.id !== e.pointerId) return;
    clearTimeout(g.timer);
    gesture.current = null;
    setPreview(null);
    if (cancelled) {
      clearTimeout(liftTimer.current);
      setLifting(false);
    } else {
      const index = clamp(Math.floor((e.clientX - g.left) / g.slot));
      onSelectGroup(MOBILE_NAV_GROUPS[index].key);
    }
  };

  const bottomOffset = needsGestureAvoidance
    ? "max(28px, env(safe-area-inset-bottom, 0px))"
    : "max(16px, env(safe-area-inset-bottom, 0px))";

  return (
    <nav
      aria-label="主导航"
      style={{ bottom: bottomOffset }}
      className="fixed left-1/2 -translate-x-1/2 z-40 w-[min(calc(100%-2rem),264px)] transition-[bottom] duration-200"
    >
      <div className="apple-liquid-dock rounded-full">
        <DockRefraction />
        <div
          onPointerDown={handlePointerDown}
          onPointerMove={handlePointerMove}
          onPointerUp={(e) => finishPointer(e, false)}
          onPointerCancel={(e) => finishPointer(e, true)}
          onLostPointerCapture={(e) => {
            if (e.target === e.currentTarget) finishPointer(e, true);
          }}
          onContextMenu={(e) => e.preventDefault()}
          className="dock-track relative grid grid-cols-3 touch-none select-none"
        >
          <div
            ref={pill}
            aria-hidden="true"
            data-pressed={preview !== null || lifting || undefined}
            className="apple-liquid-pill pointer-events-none absolute inset-y-0 left-0 w-1/3 rounded-full"
          >
            {/* A shallow bevel avoids duplicating the label under the moving rim. */}
            <DockRefraction depth={0.26} />
          </div>

          {MOBILE_NAV_GROUPS.map((group, idx) => {
            const active = idx === highlightedIdx;
            return (
              <button
                key={group.key}
                type="button"
                aria-current={idx === activeIdx ? "page" : undefined}
                onClick={(e) => {
                  if (e.detail === 0) onSelectGroup(group.key);
                }}
                className={active ? "dock-active" : undefined}
              >
                <span className="relative">
                  {groupIcons[group.key]}
                  {group.key === "system" && hasUpdate && (
                    <span className="absolute -top-0.5 -right-1 h-2 w-2 rounded-full bg-amber-500 ring-2 ring-background/80" />
                  )}
                </span>
                <span className="text-meta leading-none">{group.label}</span>
              </button>
            );
          })}
        </div>
      </div>
    </nav>
  );
}
