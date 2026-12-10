import type { DualUpdateCheckResult } from "./api";

export type UIUpdateState =
  | { kind: "error"; detail: string }
  | { kind: "no_release" }
  | { kind: "available" | "no_update"; version: string; releaseURL?: string };

export function uiUpdateState({ ui }: Pick<DualUpdateCheckResult, "ui">): UIUpdateState {
  if (ui.error) return { kind: "error", detail: ui.error };
  if (!ui.latest_version) return { kind: "no_release" };
  return {
    kind: ui.update_available ? "available" : "no_update",
    version: ui.latest_version,
    releaseURL: ui.release_url,
  };
}
