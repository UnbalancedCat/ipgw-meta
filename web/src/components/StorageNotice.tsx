import { useState } from "react";
import type { Vault } from "../lib/vault";
import { Button } from "./ui";
import { Sheet } from "./Overlays";

export function StorageNotice({ vault }: { vault: Vault }) {
  const [confirming, confirm] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, fail] = useState("");
  const temporary = vault.storage === "temporary";
  if (!temporary && !vault.warning && !vault.readError) return null;
  async function retry() {
    confirm(false);
    fail("");
    setBusy(true);
    try {
      await vault.retryStorage();
    } catch (e) {
      fail(e instanceof Error ? e.message : "暂时无法恢复存储，请稍后重试。");
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="text-sm space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        <span role="alert" className="flex-1 min-w-44 text-amber-700 dark:text-amber-300">
          {vault.warning || (temporary && "历史存储不可用，当前仅支持临时查询。")}
          {vault.readError}
        </span>
        {vault.readError && (
          <Button variant="outline" size="sm" disabled={busy} onClick={vault.reload}>重试读取</Button>
        )}
        {temporary && (
          <Button variant="outline" size="sm" disabled={busy} onClick={() => confirm(true)}>
            {busy ? "正在检查…" : "重试存储"}
          </Button>
        )}
      </div>
      {temporary && error && <p role="alert">{error}</p>}
      {temporary && confirming && (
        <Sheet title="重试历史存储？" close={() => confirm(false)}>
          <p>恢复成功会停止此服务中正在进行的临时拉取，清除所有窗口的临时记录。需要保留的数据请先导出。</p>
          <p>已保存的历史会重新载入。临时记录不会自动补存，可在恢复后重新拉取。</p>
          <div className="flex justify-end gap-2">
            <Button variant="outline" size="sm" onClick={() => confirm(false)}>取消</Button>
            <Button size="sm" onClick={() => void retry()}>确认重试</Button>
          </div>
        </Sheet>
      )}
    </div>
  );
}
