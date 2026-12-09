type ClipboardWriter = Partial<Pick<Clipboard, "write" | "writeText">>;

type DiagnosticsCopyResult = { copied: true } | { copied: false; text: string };

export async function copyDiagnostics(
  load: () => Promise<{ text: string }>,
  clipboard: ClipboardWriter | undefined = globalThis.navigator?.clipboard,
  Item: typeof ClipboardItem | undefined = globalThis.ClipboardItem
): Promise<DiagnosticsCopyResult> {
  const diagnostics = load().then(({ text }) => text);

  const write = async () => {
    if (typeof clipboard?.write === "function" && typeof Item === "function") {
      // WebKit requires write() to start during the click. Only the item data can wait for the API.
      const data = diagnostics.then((text) => new Blob([text], { type: "text/plain" }));
      // The browser may refuse the write before consuming the item's promise.
      void data.catch(() => {});
      await clipboard.write([new Item({ "text/plain": data })]);
      return true;
    }

    if (typeof clipboard?.writeText === "function") {
      await clipboard.writeText(await diagnostics);
      return true;
    }

    return false;
  };

  const written = write().catch(() => false);
  const text = await diagnostics;
  if (await written) return { copied: true };
  return { copied: false, text };
}
