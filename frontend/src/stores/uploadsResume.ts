// Upload resume persistence + connection-wait helpers (Phase 6C). Split
// from uploads.ts so every file stays within the 300-line budget.
//
// 1) FINGERPRINT RESUME — { filename, size, lastModified, parentId } maps
//    to the live server uploadId in localStorage ("aetherdrive:resume-
//    uploads", 24h TTL pruned on read). Re-selecting the SAME file after a
//    tab close / browser crash / server restart therefore resumes the
//    existing server session (missing chunks only) instead of starting
//    over.
// 2) CONNECTION WAIT — a lost network is NOT a failure: waitOnline()
//    resolves on the window "online" event (1s polling fallback) so the
//    uploader can show "Waiting for connection..." and auto-resume with
//    exponential backoff.
import type { Runtime } from "./uploadsModel";

const RESUME_KEY = "aetherdrive:resume-uploads";
const RESUME_TTL_MS = 24 * 60 * 60 * 1000; // matches the server session TTL

export interface ResumeRecord {
  upload_id: string;
  filename: string;
  size: number;
  lastModified: number;
  parent_id: string | null;
  savedAt: number;
}

type ResumeMap = Record<string, ResumeRecord>;

function isBrowser(): boolean {
  return typeof window !== "undefined" && typeof window.localStorage !== "undefined";
}

/** Stable fingerprint for one (file, destination folder) pair. */
export function uploadFingerprint(file: File, parentId: string | null): string {
  return JSON.stringify([file.name, file.size, file.lastModified, parentId ?? ""]);
}

function loadMap(): ResumeMap {
  if (!isBrowser()) return {};
  try {
    const raw = window.localStorage.getItem(RESUME_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw) as ResumeMap;
    // Prune entries older than 24h on every read.
    const cutoff = Date.now() - RESUME_TTL_MS;
    let changed = false;
    for (const [k, v] of Object.entries(parsed)) {
      if (!v || typeof v.savedAt !== "number" || v.savedAt < cutoff) {
        delete parsed[k];
        changed = true;
      }
    }
    if (changed) saveMap(parsed);
    return parsed;
  } catch {
    return {};
  }
}

function saveMap(map: ResumeMap): void {
  if (!isBrowser()) return;
  try { window.localStorage.setItem(RESUME_KEY, JSON.stringify(map)); } catch { /* quota */ }
}

/** Remember that this exact file maps to this live server session. */
export function rememberUpload(file: File, parentId: string | null, uploadId: string): void {
  const map = loadMap();
  map[uploadFingerprint(file, parentId)] = {
    upload_id: uploadId, filename: file.name, size: file.size,
    lastModified: file.lastModified, parent_id: parentId ?? null, savedAt: Date.now(),
  };
  saveMap(map);
}

/** Consume (one-shot) the saved session for this exact file, if any. */
export function takeResumableUpload(file: File, parentId: string | null): string | null {
  const map = loadMap();
  const key = uploadFingerprint(file, parentId);
  const rec = map[key];
  if (!rec) return null;
  delete map[key];
  saveMap(map);
  return rec.upload_id;
}

/** Forget every saved record pointing at this uploadId (done/cancelled). */
export function forgetUpload(uploadId: string | null): void {
  if (!uploadId || !isBrowser()) return;
  const map = loadMap();
  let changed = false;
  for (const [k, v] of Object.entries(map)) {
    if (v && v.upload_id === uploadId) { delete map[k]; changed = true; }
  }
  if (changed) saveMap(map);
}

/** True when an XHR failure looks like a lost connection (not 4xx/5xx). */
export function isConnectionError(err: unknown): boolean {
  const status = (err as { status?: number })?.status;
  const msg = String((err as Error)?.message ?? "");
  return status === 0 || /network error|upload timeout|failed to fetch|load failed/i.test(msg);
}

/** Sleep helper (ms) — resolves via setTimeout. */
export function sleepMs(ms: number): Promise<void> {
  return new Promise((r) => setTimeout(r, ms));
}

/**
 * Wait until the browser is back online — the window "online" event OR a
 * 1s polling fallback — or until the user pauses/cancels. Never throws.
 */
export async function waitOnline(rt: Runtime): Promise<void> {
  const offline = () => typeof navigator !== "undefined" && navigator.onLine === false;
  if (!offline()) return;
  await new Promise<void>((resolve) => {
    let timer = 0;
    const onOnline = () => { if (navigator.onLine !== false) finish(); };
    const finish = () => {
      if (timer) window.clearInterval(timer);
      window.removeEventListener("online", onOnline);
      resolve();
    };
    window.addEventListener("online", onOnline);
    timer = window.setInterval(() => {
      if (!offline() || rt.paused || rt.cancelled) finish();
    }, 1000);
  });
}