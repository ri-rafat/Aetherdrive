// Upload transfer model — types, tuning constants, and pure helpers split
// from uploads.ts so every file stays within the 300-line budget.
import type { ChunkHandle } from "../api/uploads";

export const DEFAULT_CHUNK = 8 * 1024 * 1024;
export const LARGE_CHUNK = 16 * 1024 * 1024;
export const LARGE_THRESHOLD = 2 * 1024 * 1024 * 1024;
export const MAX_PARALLEL = 2;
export const MAX_RETRIES = 3;

export type TransferStatus = "queued" | "uploading" | "paused" | "done" | "error" | "cancelled";

export interface Transfer {
  id: string;
  upload_id: string | null;
  file: File;
  name: string;
  size: number;
  status: TransferStatus;
  loaded: number;
  speedMBps: number;
  etaSecs: number | null;
  error: string | null;
  parent_id: string | null;
  createdAt: number;
  updatedAt: number;
}

export interface Runtime {
  paused: boolean;
  cancelled: boolean;
  xhrs: Set<ChunkHandle>;
  loadedChunks: Map<number, number>;
  samples: { t: number; loaded: number }[];
  lastEmit: number;
  failed: string | null;
}

export function safeId(): string {
  const c = globalThis.crypto as Crypto | undefined;
  if (c && typeof c.randomUUID === "function") {
    try { return c.randomUUID(); } catch { /* insecure context */ }
  }
  const rand = () => Math.random().toString(36).slice(2, 10);
  return `u-${Date.now().toString(36)}-${rand()}-${rand()}`;
}

export function expectedChunkSize(size: number, chunkSize: number, index: number, count: number): number {
  if (index === count - 1) return size - chunkSize * (count - 1);
  return chunkSize;
}
