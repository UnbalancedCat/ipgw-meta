import { ArrowUpRight, RefreshCw, Sparkles, X } from "lucide-react";
import type { ChangelogResponse } from "../lib/api";
import { Badge, Button, Card } from "./ui";

function formatReleaseDate(raw?: string): string {
  if (!raw) return "";
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return raw;
  return d.toLocaleDateString();
}

export function WhatsNewModal({
  open,
  loading,
  changelog,
  onRetry,
  onClose,
}: {
  open: boolean;
  loading: boolean;
  changelog: ChangelogResponse | null;
  onRetry: () => void;
  onClose: () => void;
}) {
  if (!open) return null;

  const releases = changelog?.releases ?? [];

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 backdrop-blur-xs">
      <Card className="w-full max-w-xl max-h-[82vh] flex flex-col overflow-hidden">
        <div className="flex items-center justify-between gap-2 border-b border-border px-5 py-4 shrink-0">
          <div className="flex items-center gap-2 min-w-0">
            <Sparkles className="h-4 w-4 text-emerald-500 shrink-0" />
            <h3 className="text-sm font-semibold truncate">
              {changelog?.should_show_whats_new ? "已更新至新版本" : "最近版本更新日志"}
            </h3>
            {changelog?.current_version && (
              <Badge tone="success" className="font-mono shrink-0">
                {changelog.current_version}
              </Badge>
            )}
          </div>
          <Button variant="ghost" size="icon" onClick={onClose} title="关闭">
            <X className="h-4 w-4" />
          </Button>
        </div>

        <div className="flex-1 overflow-y-auto px-5 py-4 space-y-3 text-xs">
          {loading ? (
            <div className="flex items-center justify-center gap-2 py-10 text-muted-foreground">
              <RefreshCw className="h-4 w-4 animate-spin" />
              <span>正在拉取最近版本更新日志…</span>
            </div>
          ) : changelog?.error ? (
            <div className="rounded-lg border border-border bg-muted/40 p-4 space-y-2 text-center">
              <p className="text-muted-foreground">
                暂无法在线拉取更新日志：{changelog.error}
              </p>
              <div className="flex items-center justify-center gap-2">
                <Button size="sm" variant="outline" onClick={onRetry}>
                  <RefreshCw className="h-3.5 w-3.5" />
                  重试
                </Button>
                <a
                  href="https://github.com/UnbalancedCat/ipgw-meta/releases"
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
                >
                  前往 GitHub Releases
                  <ArrowUpRight className="h-3.5 w-3.5" />
                </a>
              </div>
            </div>
          ) : releases.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">暂无可展示的版本更新日志。</p>
          ) : (
            releases.map((rel) => (
              <div
                key={rel.tag_name}
                className="rounded-lg border border-border bg-muted/25 p-3.5 space-y-2"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2 min-w-0">
                    <span className="font-mono font-semibold text-foreground">{rel.tag_name}</span>
                    {rel.tag_name === changelog?.current_version && (
                      <Badge tone="success">当前版本</Badge>
                    )}
                    {rel.prerelease && <Badge tone="warning">Beta</Badge>}
                    {rel.published_at && (
                      <span className="text-[11px] text-muted-foreground">
                        {formatReleaseDate(rel.published_at)}
                      </span>
                    )}
                  </div>
                  {rel.html_url && (
                    <a
                      href={rel.html_url}
                      target="_blank"
                      rel="noreferrer"
                      className="inline-flex items-center gap-1 text-[11px] text-primary hover:underline shrink-0"
                    >
                      详情
                      <ArrowUpRight className="h-3 w-3" />
                    </a>
                  )}
                </div>
                {rel.body ? (
                  <pre className="whitespace-pre-wrap break-words font-sans text-xs leading-relaxed text-muted-foreground">
                    {rel.body}
                  </pre>
                ) : (
                  <p className="text-muted-foreground">该版本未附带正文摘要。</p>
                )}
              </div>
            ))
          )}
        </div>

        <div className="flex items-center justify-end border-t border-border px-5 py-3 shrink-0">
          <Button size="sm" onClick={onClose}>
            知道了
          </Button>
        </div>
      </Card>
    </div>
  );
}
