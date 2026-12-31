// Phase 11A dual-pipeline upload orchestrator: batched small files and the
// existing resumable chunk engine for large files.
import { useSyncExternalStore } from "react";
import { ensureFolderTree } from "../api/folders";
import { uploadBatch, type BatchManifestItem, type BatchItemResult } from "../api/uploadsBatch";
import { addFiles } from "./uploads";
import { queueThumb } from "../utils/thumbGen";
import type { WalkedFile } from "../utils/folderWalk";

const SMALL_MAX = 512 * 1024;
const BATCH_MAX_FILES = 25;
const BATCH_MAX_BYTES = 6 * 1024 * 1024;

export interface BatchJob {
  id: string;
  name: string;
  total: number;
  done: number;
  failed: number;
  totalBytes: number;
  loadedBytes: number;
  status: "running" | "done" | "error";
  error: string | null;
}

let jobs: BatchJob[] = [];
const listeners = new Set<() => void>();
const cancelled = new Set<string>();

function emit() { listeners.forEach((l) => l()); }
function snapshot() { return jobs; }
function subscribe(fn: () => void) {
  listeners.add(fn);
  return () => { listeners.delete(fn); };
}

export function useBatchJobs(): BatchJob[] {
  return useSyncExternalStore(subscribe, snapshot, snapshot);
}

function patchJob(id: string, changes: Partial<BatchJob>) {
  jobs = jobs.map((j) => (j.id === id ? { ...j, ...changes } : j));
  emit();
}

export function cancelBatchJob(id: string) {
  cancelled.add(id);
  patchJob(id, { status: "error", error: "cancelled" });
}

interface QueuedFile extends WalkedFile {
  parentId: string | null;
}

interface BatchGroup {
  items: QueuedFile[];
  bytes: number;
}

function jobId(): string {
  return `batch-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`;
}

async function resolveFolders(files: QueuedFile[], baseParent: string | null): Promise<void> {
  const dirSet = new Set<string>();
  for (const f of files) {
    if (!f.relativeDir) continue;
    let cur = "";
    for (const part of f.relativeDir.split("/").filter(Boolean)) {
      cur = cur ? `${cur}/${part}` : part;
      dirSet.add(cur);
    }
  }
  const dirs = Array.from(dirSet).sort((a, b) => a.split("/").length - b.split("/").length);
  if (dirs.length === 0) return;
  const map = new Map<string, string>();
  for (let i = 0; i < dirs.length; i += 400) {
    const chunk = dirs.slice(i, i + 400);
    const res = await ensureFolderTree(baseParent, chunk);
    for (const [k, v] of Object.entries(res.folders)) map.set(k, v);
  }
  for (const f of files) {
    f.parentId = f.relativeDir ? (map.get(f.relativeDir) ?? baseParent) : baseParent;
  }
}

function makeGroups(files: QueuedFile[]): BatchGroup[] {
  const groups: BatchGroup[] = [];
  let cur: BatchGroup = { items: [], bytes: 0 };
  for (const f of files) {
    if (cur.items.length >= BATCH_MAX_FILES || (cur.items.length > 0 && cur.bytes + f.file.size > BATCH_MAX_BYTES)) {
      groups.push(cur);
      cur = { items: [], bytes: 0 };
    }
    cur.items.push(f);
    cur.bytes += f.file.size;
  }
  if (cur.items.length > 0) groups.push(cur);
  return groups;
}

function manifestFor(group: BatchGroup, prefix: string): { manifest: BatchManifestItem[]; files: Map<string, File> } {
  const manifest: BatchManifestItem[] = [];
  const files = new Map<string, File>();
  group.items.forEach((item, i) => {
    const field = `${prefix}${i}`;
    manifest.push({
      field, parent_id: item.parentId, filename: item.file.name, mime_type: item.file.type || undefined,
    });
    files.set(field, item.file);
  });
  return { manifest, files };
}

interface BatchOutcome {
  ok: QueuedFile[];
  failed: BatchItemResult[];
  concurrency: number;
}

async function runGroup(job: BatchJob, group: BatchGroup): Promise<BatchOutcome> {
  let remaining = group.items;
  const ok: QueuedFile[] = [];
  let failed: BatchItemResult[] = [];
  let concurrency = 1;
  for (let attempt = 0; attempt < 3 && remaining.length > 0; attempt++) {
    if (cancelled.has(job.id)) break;
    const retryGroup: BatchGroup = { items: remaining, bytes: remaining.reduce((s, f) => s + f.file.size, 0) };
    const { manifest, files } = manifestFor(retryGroup, `a${attempt}_`);
    try {
      const res = await uploadBatch(manifest, files);
      concurrency = res.recommended_concurrency || 2;
      const byField = new Map(manifest.map((m) => [m.field, m]));
      const okFields = new Set(res.items.filter((i) => i.ok).map((i) => i.field));
      for (const item of res.items) {
        const m = byField.get(item.field);
        const file = m ? files.get(item.field) : undefined;
        if (item.ok && file) {
          const orig = remaining.find((r) => r.file === file);
          if (orig) {
            ok.push(orig);
            if (item.file_id) queueThumb(orig.file, item.file_id);
          }
        }
      }
      failed = res.items.filter((i) => !i.ok);
      remaining = remaining.filter((_, i) => !okFields.has(manifest[i]?.field ?? ""));
      if (failed.length === 0) break;
    } catch (e) {
      failed = remaining.map((r, i) => ({
        field: manifest[i]?.field ?? `x${i}`, filename: r.file.name, ok: false,
        size_bytes: r.file.size, error: (e as Error).message,
      }));
    }
  }
  if (remaining.length > 0 && failed.length === 0) {
    failed = remaining.map((r) => ({ field: "", filename: r.file.name, ok: false, size_bytes: r.file.size, error: "upload failed" }));
  }
  return { ok, failed, concurrency };
}

async function processBatches(job: BatchJob, groups: BatchGroup[]): Promise<void> {
  if (groups.length === 0) return;
  const apply = async (group: BatchGroup) => {
    if (cancelled.has(job.id)) return;
    const out = await runGroup(job, group);
    const bytes = out.ok.reduce((s, f) => s + f.file.size, 0);
    const cur = jobs.find((j) => j.id === job.id)!;
    const done = cur.done + out.ok.length;
    patchJob(job.id, {
      done,
      failed: cur.failed + out.failed.length,
      loadedBytes: cur.loadedBytes + bytes,
      name: cur.name.replace(/\(\d+ \/ \d+ files\)/, `(${done} / ${cur.total} files)`),
    });
    return out.concurrency;
  };
  const first = await apply(groups[0]);
  const concurrency = Math.max(1, Math.min(2, first ?? 1));
  const rest = groups.slice(1);
  if (rest.length > 0) {
    let cursor = 0;
    const worker = async () => {
      while (cursor < rest.length) {
        const g = rest[cursor++];
        if (cancelled.has(job.id)) return;
        await apply(g);
      }
    };
    await Promise.all(Array.from({ length: Math.min(concurrency, rest.length) }, () => worker()));
  }
  const cur = jobs.find((j) => j.id === job.id);
  if (cur && !cancelled.has(job.id)) {
    patchJob(job.id, { status: cur.failed > 0 ? "error" : "done", error: cur.failed > 0 ? `${cur.failed} file(s) failed` : null });
  }
}

export async function enqueueWalked(files: WalkedFile[], baseParent: string | null): Promise<void> {
  if (files.length === 0) return;
  const queued: QueuedFile[] = files.map((f) => ({ ...f, parentId: baseParent }));
  try {
    await resolveFolders(queued, baseParent);
  } catch (e) {
    // Fall back to the base folder so uploads never silently disappear.
    for (const f of queued) f.parentId = baseParent;
    console.error("folder tree resolution failed", e);
  }
  const small = queued.filter((f) => f.file.size <= SMALL_MAX);
  const large = queued.filter((f) => f.file.size > SMALL_MAX);
  if (small.length >= 2) {
    const totalBytes = small.reduce((s, f) => s + f.file.size, 0);
    const top = small.find((f) => f.relativeDir)?.relativeDir.split("/")[0];
    const job: BatchJob = {
      id: jobId(), name: top ? `Uploading folder (0 / ${small.length} files)` : `Uploading (0 / ${small.length} files)`,
      total: small.length, done: 0, failed: 0, totalBytes, loadedBytes: 0, status: "running", error: null,
    };
    jobs = [...jobs, job];
    emit();
    void processBatches(job, makeGroups(small)).then(() => {
      window.dispatchEvent(new Event("aetherdrive:files-changed"));
    });
  } else {
    large.push(...small);
  }
  if (large.length > 0) {
    const byParent = new Map<string, File[]>();
    for (const f of large) {
      const key = f.parentId || "";
      const arr = byParent.get(key) || [];
      arr.push(f.file);
      byParent.set(key, arr);
    }
    for (const [pid, arr] of byParent) {
      await addFiles(arr, pid || null);
    }
    window.dispatchEvent(new Event("aetherdrive:files-changed"));
  }
}
