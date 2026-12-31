// Chunked upload API — /api/v1/uploads/*.
// Metadata calls use the JSON client; raw chunk PUTs use XMLHttpRequest so
// xhr.upload.onprogress streams smooth live byte-by-byte progress and the
// transfer can be aborted cleanly for Pause / Cancel.
import { getJson, postJson, deleteJson } from "./client";
import type { File } from "./types";

export interface UploadInitInput {
  parent_id?: string | null;
  filename: string;
  total_size: number;
  chunk_size?: number;
}
export interface UploadInitResult {
  upload_id: string;
  chunk_size: number;
  chunk_count: number;
  recommended_concurrency?: number;
  expires_at: string;
}
export interface UploadStatusResult {
  upload_id: string;
  total_size: number;
  chunk_size: number;
  chunk_count: number;
  received_chunks: number[];
  missing_chunks: number[];
  recommended_concurrency?: number;
  expires_at: string;
}

export const uploadInit = (body: UploadInitInput) =>
  postJson<UploadInitResult>("/uploads/init", {
    ...body,
    ...(body.parent_id ? {} : { parent_id: null }),
  });

export const uploadStatus = (uploadId: string) =>
  getJson<UploadStatusResult>(`/uploads/${encodeURIComponent(uploadId)}/status`);

export const uploadComplete = (uploadId: string) =>
  postJson<File>(`/uploads/${encodeURIComponent(uploadId)}/complete`, {});

export const uploadAbort = (uploadId: string) =>
  deleteJson<{ aborted: boolean }>(`/uploads/${encodeURIComponent(uploadId)}`);

/** Typed upload error carrying the HTTP status. */
export class UploadError extends Error {
  status: number;
  aborted: boolean;
  constructor(status: number, message: string, aborted = false) {
    super(message);
    this.name = "UploadError";
    this.status = status;
    this.aborted = aborted;
  }
  get retryable(): boolean {
    return this.status === 0 || this.status === 408 || this.status === 429 || this.status >= 500;
  }
}

export interface ChunkHandle {
  promise: Promise<void>;
  abort: () => void;
}

/** PUT one chunk via XHR with live upload progress + clean abort. */
export function putChunkXhr(
  uploadId: string,
  index: number,
  blob: Blob,
  onProgress: (loaded: number) => void,
): ChunkHandle {
  const xhr = new XMLHttpRequest();
  const promise = new Promise<void>((resolve, reject) => {
    xhr.open(
      "PUT",
      `/api/v1/uploads/${encodeURIComponent(uploadId)}/chunk/${index}`,
    );
    xhr.withCredentials = true;
    xhr.setRequestHeader("Content-Type", "application/octet-stream");
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress(Math.min(e.loaded, blob.size));
    };
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        onProgress(blob.size);
        resolve();
        return;
      }
      let msg = `chunk ${index} failed (HTTP ${xhr.status})`;
      try {
        const j = JSON.parse(xhr.responseText);
        if (j?.error?.message) msg = j.error.message;
      } catch { /* non-JSON */ }
      reject(new UploadError(xhr.status, msg));
    };
    xhr.onerror = () => reject(new UploadError(0, "network error"));
    xhr.ontimeout = () => reject(new UploadError(0, "upload timeout"));
    xhr.onabort = () => reject(new UploadError(0, "aborted", true));
    xhr.send(blob);
  });
  return { promise, abort: () => { try { xhr.abort(); } catch { /* noop */ } } };
}
