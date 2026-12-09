import assert from "node:assert/strict";
import test from "node:test";
import { copyDiagnostics } from "../src/lib/clipboard.ts";

const diagnostics = { text: "脱敏诊断信息\n第 2 行\n" };

class ClipboardItemStub {
  constructor(data) {
    this.data = data;
  }
}

test("starts one clipboard write before the diagnostics request resolves", async () => {
  const { promise, resolve } = Promise.withResolvers();
  let requests = 0;
  let writes = 0;

  const result = copyDiagnostics(
    () => {
      requests++;
      return promise;
    },
    {
      async write(items) {
        writes++;
        assert.equal(items.length, 1);
        const data = items[0].data["text/plain"];
        assert.ok(data instanceof Promise);
        const blob = await data;
        assert.equal(blob.type, "text/plain");
        assert.equal(await blob.text(), diagnostics.text);
      },
    },
    ClipboardItemStub
  );

  assert.equal(requests, 1);
  assert.equal(writes, 1);
  resolve(diagnostics);
  assert.deepEqual(await result, { copied: true });
});

test("offers the fetched text for manual copy when the modern write is denied", async () => {
  let legacyWrites = 0;
  const result = await copyDiagnostics(
    async () => diagnostics,
    {
      async write() {
        throw new DOMException("Clipboard blocked", "NotAllowedError");
      },
      async writeText() {
        legacyWrites++;
      },
    },
    ClipboardItemStub
  );

  assert.deepEqual(result, { copied: false, text: diagnostics.text });
  assert.equal(legacyWrites, 0);
});

test("uses writeText for an older clipboard API", async () => {
  const writes = [];
  const result = await copyDiagnostics(
    async () => diagnostics,
    {
      async writeText(text) {
        writes.push(text);
      },
    },
    ClipboardItemStub
  );

  assert.deepEqual(result, { copied: true });
  assert.deepEqual(writes, [diagnostics.text]);
});

test("offers manual copy when the legacy clipboard write fails", async () => {
  const result = await copyDiagnostics(
    async () => diagnostics,
    {
      async writeText() {
        throw new DOMException("Clipboard blocked", "NotAllowedError");
      },
    },
    ClipboardItemStub
  );

  assert.deepEqual(result, { copied: false, text: diagnostics.text });
});

test("offers manual copy when clipboard methods are unavailable", async () => {
  const result = await copyDiagnostics(async () => diagnostics, {}, ClipboardItemStub);
  assert.deepEqual(result, { copied: false, text: diagnostics.text });
});

test("reports a request failure even when the clipboard rejects before consuming the data", async () => {
  const { promise, reject } = Promise.withResolvers();
  const result = copyDiagnostics(
    () => promise,
    {
      async write() {
        throw new DOMException("Clipboard blocked", "NotAllowedError");
      },
    },
    ClipboardItemStub
  );

  const failure = new Error("Diagnostics unavailable");
  reject(failure);
  await assert.rejects(result, (error) => error === failure);
});

test("reports a request failure without waiting for a pending clipboard write", async () => {
  const clipboard = Promise.withResolvers();
  const failure = new Error("Diagnostics unavailable");
  const result = copyDiagnostics(
    () => Promise.reject(failure),
    { write: () => clipboard.promise },
    ClipboardItemStub
  );

  await assert.rejects(result, (error) => error === failure);
  clipboard.resolve();
});
