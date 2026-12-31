// Chunked Uploader Store — direct-offset, resumable, XHR live progress,
// automatic retry, real Pause/Resume, Cancel. Phase 8C-2: worker count obeys
// the server's recommended_concurrency (1 on HDD, 2 on SSD) from init/status.
// Phase 6C: fingerprint resume across tab close/crash and auto-resume on
// network loss. Snapshots are IMMUTABLE for useSyncExternalStore.
import { useSyncExternalStore } from "react";
import { uploadInit, uploadStatus, uploadComplete, uploadAbort, putChunkXhr } from "../api/uploads";
import { toast } from "../components/Toast";
import { queueThumb } from "../utils/thumbGen";
import {
  DEFAULT_CHUNK, LARGE_CHUNK, LARGE_THRESHOLD, MAX_PARALLEL, MAX_RETRIES, safeId,
  expectedChunkSize, type Runtime, type Transfer,
} from "./uploadsModel";
import {
  rememberUpload, takeResumableUpload, forgetUpload, isConnectionError, waitOnline, sleepMs,
} from "./uploadsResume";

export type { Transfer, TransferStatus } from "./uploadsModel";

let transfers: Transfer[] = [];
let runtime = new Map<string, Runtime>();
const listeners = new Set<() => void>();

function emit() { listeners.forEach((l) => l()); }
function getSnapshot(): Transfer[] { return transfers; }
function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => { listeners.delete(listener); };
}
export function useTransfers(): Transfer[] {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}

function get(id: string): Transfer | undefined {
  return transfers.find((x) => x.id === id);
}

/** Immutable update: always produces a fresh array + fresh object. */
function patch(id: string, changes: Partial<Transfer>): Transfer | undefined {
  let next: Transfer | undefined;
  transfers = transfers.map((x) => {
    if (x.id !== id) return x;
    next = { ...x, ...changes, updatedAt: Date.now() };
    return next;
  });
  emit();
  return next;
}

function fail(id: string, message: string) {
  const t = patch(id, { status: "error", error: message, speedMBps: 0, etaSecs: null });
  if (t) toast(`Upload failed (${t.name}): ${message}`, "error", 4200);
}

function setSpeed(id: string, rt: Runtime, loaded: number, size: number) {
  const now = Date.now();
  rt.samples.push({ t: now, loaded });
  while (rt.samples.length > 2 && now - rt.samples[0].t > 3000) rt.samples.shift();
  const first = rt.samples[0];
  const dt = Math.max((now - first.t) / 1000, 0.25);
  const speed = Math.max(0, (loaded - first.loaded) / (1024 * 1024) / dt);
  const etaSecs = speed > 0.01 ? Math.max(0, (size - loaded) / (1024 * 1024 * speed)) : null;
  patch(id, {
    loaded,
    speedMBps: Number(speed.toFixed(2)),
    etaSecs: etaSecs === null ? null : Math.round(etaSecs),
  });
}

/** Add one or more files to the queue. */
export async function addFiles(fileList: FileList | File[], parentId: string | null): Promise<void> {
  const files = Array.from(fileList);
  for (const file of files) {
    // Phase 6C: re-selecting the SAME file after a tab close / crash /
    // server restart resumes the persisted server session (missing only).
    const resumable = takeResumableUpload(file, parentId || null);
    const t: Transfer = {
      id: safeId(), upload_id: resumable, file, name: file.name, size: file.size,
      status: "queued", loaded: 0, speedMBps: 0, etaSecs: null, error: null,
      parent_id: parentId || null, createdAt: Date.now(), updatedAt: Date.now(),
    };
    transfers = [...transfers, t];
    emit();
    await runTransfer(t.id);
  }
}

async function runTransfer(id: string): Promise<void> {
  const initial = get(id);
  if (!initial || initial.status === "cancelled") return;
  const rt: Runtime = {
    paused: false, cancelled: false, xhrs: new Set(), loadedChunks: new Map(),
    samples: [], lastEmit: 0, failed: null,
  };
  runtime.set(id, rt);
  patch(id, { status: "uploading", error: null, speedMBps: 0, etaSecs: null });

  let uploadId = initial.upload_id;
  let chunkSize = initial.size > LARGE_THRESHOLD ? LARGE_CHUNK : DEFAULT_CHUNK;
  let totalChunks = 0;
  let maxParallel = MAX_PARALLEL;

  if (uploadId) {
    // Resume: ask the server which chunks are already received.
    try {
      const st = await uploadStatus(uploadId);
      chunkSize = st.chunk_size;
      totalChunks = st.chunk_count;
      maxParallel = st.recommended_concurrency || MAX_PARALLEL;
      const got = new Set(st.received_chunks);
      for (let i = 0; i < totalChunks; i++) {
        if (got.has(i)) {
          rt.loadedChunks.set(i, expectedChunkSize(initial.size, chunkSize, i, totalChunks));
        }
      }
    } catch {
      uploadId = null; // expired session → start a fresh one
      rt.loadedChunks.clear();
    }
  }
  if (!uploadId) {
    try {
      const init = await uploadInit({
        parent_id: initial.parent_id, filename: initial.name,
        total_size: initial.size, chunk_size: chunkSize,
      });
      uploadId = init.upload_id;
      chunkSize = init.chunk_size;
      totalChunks = init.chunk_count;
      maxParallel = init.recommended_concurrency || MAX_PARALLEL;
      patch(id, { upload_id: uploadId });
      rememberUpload(initial.file, initial.parent_id, uploadId);
    } catch (e) {
      fail(id, (e as Error)?.message ?? "init failed");
      return;
    }
  }

  const pending: number[] = [];
  for (let i = 0; i < totalChunks; i++) {
    if (!rt.loadedChunks.has(i)) pending.push(i);
  }
  let loadedNow = rt.loadedChunks.size
    ? Array.from(rt.loadedChunks.values()).reduce((a, b) => a + b, 0)
    : 0;
  rt.samples.push({ t: Date.now(), loaded: loadedNow });
  patch(id, { loaded: loadedNow, speedMBps: 0 });
  let cursor = 0;
  let netWaits = 0;

  const uploadOne = async (index: number): Promise<void> => {
    const start = Number(BigInt(index) * BigInt(chunkSize));
    const end = index === totalChunks - 1 ? initial.size : Number(BigInt(index + 1) * BigInt(chunkSize));
    const blob = initial.file.slice(start, end);
    let lastAttempt = 0;
    for (let attempt = 0; attempt < MAX_RETRIES; attempt++) {
      if (rt.paused || rt.cancelled) return;
      if (attempt > 0) {
        await new Promise((r) => setTimeout(r, 400 * Math.pow(2, attempt - 1)));
        if (rt.paused || rt.cancelled) return;
      }
      const handle = putChunkXhr(uploadId!, index, blob, (loaded) => {
        const abs = Math.min(loaded, blob.size);
        if (abs <= lastAttempt) return;
        lastAttempt = abs;
        rt.loadedChunks.set(index, abs);
        const total = Array.from(rt.loadedChunks.values()).reduce((a, b) => a + b, 0);
        const now = Date.now();
        if (now - rt.lastEmit >= 60 || abs === blob.size) {
          rt.lastEmit = now;
          setSpeed(id, rt, total, initial.size);
          loadedNow = total;
        }
      });
      rt.xhrs.add(handle);
      try {
        await handle.promise;
        rt.xhrs.delete(handle);
        rt.loadedChunks.set(index, blob.size);
        const total = Array.from(rt.loadedChunks.values()).reduce((a, b) => a + b, 0);
        loadedNow = total;
        setSpeed(id, rt, total, initial.size);
        return;
      } catch (e) {
        rt.xhrs.delete(handle);
        if (rt.paused || rt.cancelled) return;
        const isAbort = (e as { aborted?: boolean })?.aborted;
        if (isAbort) return;
        // Phase 6C: a lost connection is NOT a failure — show "Waiting for
        // connection...", wait for the online event (or 1s polling), then
        // retry with exponential backoff; the retry budget is untouched.
        if (isConnectionError(e)) {
          netWaits++;
          if (netWaits > 500) { rt.failed = "connection lost"; return; }
          patch(id, { error: "Waiting for connection...", speedMBps: 0, etaSecs: null });
          await waitOnline(rt);
          if (rt.paused || rt.cancelled) return;
          await sleepMs(Math.min(30_000, 500 * 2 ** Math.min(netWaits, 7)));
          if (rt.paused || rt.cancelled) return;
          patch(id, { error: null });
          lastAttempt = 0;
          attempt--;
          continue;
        }
        const retryable = (e as { retryable?: boolean })?.retryable ?? false;
        if (!retryable || attempt === MAX_RETRIES - 1) {
          rt.failed = (e as Error)?.message ?? `chunk ${index} failed`;
          return;
        }
      }
    }
  };

  const worker = async () => {
    while (!rt.paused && !rt.cancelled && !rt.failed) {
      const next = pending[cursor++];
      if (next === undefined) return;
      await uploadOne(next);
      if (rt.failed || rt.paused || rt.cancelled) return;
    }
  };
  const workers = Array.from({ length: Math.min(maxParallel, Math.max(pending.length, 0)) }, () => worker());
  await Promise.all(workers);

  if (rt.failed) {
    fail(id, rt.failed);
    return;
  }
  if (rt.paused) {
    patch(id, { status: "paused", speedMBps: 0, etaSecs: null });
    return;
  }
  if (rt.cancelled) {
    if (uploadId) { await uploadAbort(uploadId).catch(() => {}); forgetUpload(uploadId); }
    patch(id, { status: "cancelled", speedMBps: 0, etaSecs: null });
    return;
  }

  try {
    const doneFile = await uploadComplete(uploadId!);
    queueThumb(initial.file, doneFile.id);
    forgetUpload(uploadId);
    const elapsed = Math.max((Date.now() - initial.createdAt) / 1000, 0.001);
    patch(id, {
      status: "done", loaded: initial.size,
      speedMBps: Number(((initial.size / (1024 * 1024)) / elapsed).toFixed(2)),
      etaSecs: 0, upload_id: null,
    });
    toast(`Uploaded ${initial.name}`);
    if (typeof window !== "undefined") {
      window.dispatchEvent(new Event("aetherdrive:files-changed"));
    }
  } catch (e) {
    fail(id, (e as Error)?.message ?? "complete failed");
  }
}

export function pause(id: string) {
  const t = get(id);
  const rt = runtime.get(id);
  if (!t || t.status !== "uploading" || !rt) return;
  rt.paused = true;
  rt.xhrs.forEach((h) => h.abort());
  rt.xhrs.clear();
  patch(id, { status: "paused", speedMBps: 0, etaSecs: null });
}
export function resume(id: string) {
  const t = get(id);
  if (t && t.status === "paused") void runTransfer(id);
}
export function retry(id: string) {
  const t = get(id);
  if (t && (t.status === "error" || t.status === "cancelled")) void runTransfer(id);
}
export function cancel(id: string) {
  const t = get(id);
  const rt = runtime.get(id);
  if (!t) return;
  if (rt) {
    rt.cancelled = true;
    rt.xhrs.forEach((h) => h.abort());
    rt.xhrs.clear();
  }
  const uploadId = t.upload_id;
  patch(id, { status: "cancelled", speedMBps: 0, etaSecs: null, upload_id: null });
  if (uploadId) { void uploadAbort(uploadId).catch(() => {}); forgetUpload(uploadId); }
}
export function remove(id: string) {
  cancel(id);
  transfers = transfers.filter((x) => x.id !== id);
  runtime.delete(id);
  emit();
}
export function activeCount() {
  return transfers.filter((t) => t.status === "uploading" || t.status === "queued").length;
}
export function totalInFlight() {
  return transfers.reduce((s, t) => s + (t.status === "done" ? t.size : t.loaded), 0);
}
