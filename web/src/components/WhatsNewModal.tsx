import { FreshInstallPreview } from "./TemporaryLogin";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { ArrowUpRight, ChevronDown, Database, History, RefreshCw, Sparkles, X } from "lucide-react";
import type { ChangelogResponse, ReleaseNoteItem } from "../lib/api";
import bundledNotes from "../release-notes.md?raw";
import { MarkdownView } from "./MarkdownView";
import { Badge, Button, Card } from "./ui";

const COLLAPSED_BODY_MAX_PX = 224; // Tailwind max-h-56 (14rem)

function formatReleaseDate(raw?: string): string {
  if (!raw) return "";
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return raw;
  return d.toLocaleDateString();
}

function ReleaseBlock({
  rel,
  isCurrent,
  expanded,
  onToggleExpand,
}: {
  rel: ReleaseNoteItem;
  isCurrent: boolean;
  expanded: boolean;
  onToggleExpand: () => void;
}) {
  const bodyRef = useRef<HTMLDivElement | null>(null);
  const [showFullBody, setShowFullBody] = useState(false);
  const [isOverflowing, setIsOverflowing] = useState(false);

  useEffect(() => {
    setShowFullBody(false);
  }, [rel.tag_name, rel.body]);

  useEffect(() => {
    if (!expanded || !rel.body) {
      setIsOverflowing(false);
      return;
    }
    const el = bodyRef.current;
    if (!el) return;

    const measure = () => {
      setIsOverflowing(el.scrollHeight > COLLAPSED_BODY_MAX_PX + 8);
    };
    measure();

    if (typeof ResizeObserver !== "undefined") {
      const ro = new ResizeObserver(measure);
      ro.observe(el);
      return () => ro.disconnect();
    }
    return undefined;
  }, [expanded, rel.body]);

  return (
    <div className="rounded-lg border border-border bg-muted/25 overflow-hidden">
      <div
        role="button"
        tabIndex={0}
        aria-expanded={expanded}
        onClick={onToggleExpand}
        onKeyDown={(e) => {
          if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            onToggleExpand();
          }
        }}
        className="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 cursor-pointer select-none hover:bg-muted/40 transition-colors"
      >
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 min-w-0">
          <ChevronDown
            className={`h-3.5 w-3.5 text-muted-foreground shrink-0 transition-transform duration-150 motion-reduce:transition-none ${
              expanded ? "rotate-0" : "-rotate-90"
            }`}
          />
          <span className="font-mono font-semibold text-foreground whitespace-nowrap shrink-0">
            {rel.tag_name}
          </span>
          {isCurrent && (
            <Badge tone="success" className="whitespace-nowrap shrink-0">
              当前版本
            </Badge>
          )}
          {rel.prerelease && (
            <Badge tone="warning" className="whitespace-nowrap shrink-0">
              Beta
            </Badge>
          )}
          {rel.published_at && (
            <span className="text-xs tabular-nums text-muted-foreground whitespace-nowrap shrink-0">
              {formatReleaseDate(rel.published_at)}
            </span>
          )}
        </div>
        {rel.html_url && (
          <a
            href={rel.html_url}
            target="_blank"
            rel="noreferrer noopener"
            onClick={(e) => e.stopPropagation()}
            className="inline-flex items-center gap-1 text-xs text-primary hover:underline shrink-0"
          >
            详情
            <ArrowUpRight className="h-3 w-3" />
          </a>
        )}
      </div>

      {expanded && (
        <div className="border-t border-border/60 px-3.5 py-3">
          {rel.body ? (
            <div className="space-y-2">
              <div className="relative">
                <div ref={bodyRef} className={showFullBody ? "" : "max-h-56 overflow-hidden"}>
                  <MarkdownView content={rel.body} />
                </div>
                {!showFullBody && isOverflowing && (
                  <div className="pointer-events-none absolute inset-x-0 bottom-0 h-12 bg-gradient-to-t from-card via-card/85 to-transparent" />
                )}
              </div>
              {isOverflowing && (
                <button
                  type="button"
                  onClick={() => setShowFullBody((v) => !v)}
                  className="inline-flex items-center gap-1 text-xs font-medium text-primary hover:text-emerald-600 dark:hover:text-emerald-400 cursor-pointer"
                >
                  {showFullBody ? "收起部分内容" : "展开全部说明"}
                </button>
              )}
            </div>
          ) : (
            <p className="text-muted-foreground">该版本未附带正文摘要。</p>
          )}
        </div>
      )}
    </div>
  );
}

// Startup simulates the upgrade but allows navigation. Manual previews are display-only.
export type Preview = "startup" | "fresh" | "upgrade" | "billing";

export function BillingIntro({ close, settings }: { close?: () => void; settings?: () => void }) {
  const title = close ? "保存和同步账单历史" : "账单与历史";
  return (
    <section className="billing-intro" aria-label={title}>
      <div>
        <h4 className="flex items-center gap-2 text-sm font-semibold">
          <Database size={16} className="shrink-0 text-emerald-700 dark:text-emerald-400" />
          {title}
          {!close && <Badge tone="success" className="text-emerald-800 dark:text-emerald-300">新功能</Badge>}
        </h4>
        <p className="mt-1 text-note text-foreground/80">保存历史，按需自动同步账单和流量。</p>
      </div>
      <Button size="sm" disabled={!settings} onClick={settings}>
        前往设置 →
      </Button>
      {close && (
        <Button variant="ghost" size="icon" aria-label="关闭账单引导" onClick={close}>
          <X size={14} />
        </Button>
      )}
    </section>
  );
}

export function WhatsNewModal({
  open,
  loading,
  changelog,
  onRetry,
  onLoadAll,
  preview,
  configured,
  onSettings,
  onClose,
}: {
  open: boolean;
  loading: boolean;
  changelog: ChangelogResponse | null;
  onRetry: () => void;
  onLoadAll?: () => void;
  preview?: Preview;
  configured?: boolean;
  onSettings?: () => void;
  onClose: () => void;
}) {
  const releases = changelog?.releases ?? [];
  const title =
    preview === "fresh"
      ? "首次安装预览"
      : preview === "billing"
        ? "账单引导预览"
        : changelog?.mode === "existing"
          ? "本版新内容"
          : preview || changelog?.mode === "upgrade"
            ? "本次更新"
            : "版本更新日志";
  const [expandedTags, setExpandedTags] = useState<Record<string, boolean>>({});
  const [loadedAll, setLoadedAll] = useState(false);

  useEffect(() => {
    if (!open) {
      setLoadedAll(false);
    }
  }, [open]);

  // Default: expand only the first (latest/current) release; fold older history releases.
  useEffect(() => {
    if (!open || releases.length === 0) return;
    const firstTag = releases[0].tag_name;
    setExpandedTags({ [firstTag]: true });
  }, [open, releases.map((r) => r.tag_name).join("|")]);

  // Escape must work from the first visible frame of the dialog.
  useLayoutEffect(() => {
    if (!open) return;
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    document.addEventListener("keydown", key);
    return () => document.removeEventListener("keydown", key);
  }, [open, onClose]);

  if (!open) return null;

  const toggleTag = (tag: string) => {
    setExpandedTags((prev) => ({ ...prev, [tag]: !prev[tag] }));
  };

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={title}
      className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 p-0 sm:p-4 backdrop-blur-xs"
    >
      <Card className="w-full sm:max-w-xl rounded-t-2xl rounded-b-none sm:rounded-xl max-h-[86dvh] sm:max-h-[82vh] flex flex-col overflow-hidden">
        <div className="mx-auto mt-2.5 h-1 w-10 rounded-full bg-muted-foreground/30 sm:hidden shrink-0" />
        <div className="flex items-center justify-between gap-2 border-b border-border px-4 py-3 sm:px-5 sm:py-4 shrink-0">
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1 min-w-0">
            <Sparkles className="h-4 w-4 text-emerald-500 shrink-0" />
            <h3 className="text-base font-semibold truncate">{title}</h3>
            {changelog?.current_version && (
              <Badge tone="success" className="font-mono max-w-full whitespace-normal break-all">
                {changelog.current_version}
              </Badge>
            )}
          </div>
          <Button
            variant="ghost"
            size="icon"
            className="shrink-0"
            onClick={onClose}
            aria-label="关闭更新说明"
            autoFocus
          >
            <X className="h-4 w-4" />
          </Button>
        </div>

        <div className="flex-1 min-h-0 overflow-y-auto px-4 py-3 sm:px-5 sm:py-4 space-y-2.5 text-xs">
          {preview === "fresh" ? (
            <FreshInstallPreview />
          ) : preview === "billing" ? (
            <BillingIntro close={onClose} />
          ) : (
            <>
              {!configured && onSettings && (
                <BillingIntro settings={preview === "upgrade" ? undefined : onSettings} />
              )}
              <MarkdownView content={bundledNotes} />
            </>
          )}
          {loading ? (
            <div className="flex items-center justify-center gap-2 py-10 text-muted-foreground">
              <RefreshCw className="h-4 w-4 animate-spin" />
              <span>正在拉取最近版本更新日志…</span>
            </div>
          ) : changelog?.error ? (
            <div className="rounded-lg border border-border bg-muted/40 p-4 space-y-2 text-center">
              <p className="text-muted-foreground">暂无法在线拉取更新日志：{changelog.error}</p>
              <div className="flex items-center justify-center gap-2">
                <Button size="sm" variant="outline" onClick={onRetry}>
                  <RefreshCw className="h-3.5 w-3.5" />
                  重试
                </Button>
                <a
                  href="https://github.com/UnbalancedCat/ipgw-meta/releases"
                  target="_blank"
                  rel="noreferrer noopener"
                  className="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
                >
                  前往 GitHub Releases
                  <ArrowUpRight className="h-3.5 w-3.5" />
                </a>
              </div>
            </div>
          ) : !loadedAll ? null : releases.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">暂无可展示的版本更新日志。</p>
          ) : (
            releases.map((rel) => (
              <ReleaseBlock
                key={rel.tag_name}
                rel={rel}
                isCurrent={rel.tag_name === changelog?.current_version}
                expanded={Boolean(expandedTags[rel.tag_name])}
                onToggleExpand={() => toggleTag(rel.tag_name)}
              />
            ))
          )}
        </div>

        <div className="safe-bottom-sheet sm:pb-3 flex items-center justify-between gap-2 border-t border-border px-5 pt-3 shrink-0">
          <div>
            {!preview && onLoadAll && !loading && !loadedAll && (
              <Button
                size="sm"
                variant="ghost"
                onClick={() => {
                  setLoadedAll(true);
                  onLoadAll();
                }}
              >
                <History className="h-3.5 w-3.5" />
                查看历史版本
              </Button>
            )}
          </div>
          <Button size="sm" onClick={onClose}>
            知道了
          </Button>
        </div>
      </Card>
    </div>
  );
}
