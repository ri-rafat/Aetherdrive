// Small-file batch upload API — POST /api/v1/uploads/batch.
import type { ApiEnvelope } from "./client";

export interface BatchManifestItem {
  field: string;
  parent_id: string | null;
  filename: string;
  mime_type?: string;
}

export interface BatchItemResult {
  field: string;
  filename: string;
  ok: boolean;
  file_id?: string;
  size_bytes: number;
  error?: string;
}

export interface BatchUploadResult {
  uploaded: number;
  failed: number;
  items: BatchItemResult[];
  recommended_concurrency?: number;
}

export async function uploadBatch(
  manifest: BatchManifestItem[],
  files: Map<string, File>,
): Promise<BatchUploadResult> {
  const form = new FormData();
  form.append("manifest", JSON.stringify(manifest));
  for (const item of manifest) {
    const file = files.get(item.field);
    if (file) form.append(item.field, file, file.name);
  }
  const res = await fetch("/api/v1/uploads/batch", {
    method: "POST",
    credentials: "same-origin",
    body: form,
  });
  let env: ApiEnvelope<BatchUploadResult>;
  try {
    env = (await res.json()) as ApiEnvelope<BatchUploadResult>;
  } catch {
    throw new Error(`batch upload failed (HTTP ${res.status})`);
  }
  if (!env.ok || env.error || !env.data) {
    throw new Error(env.error?.message ?? `batch upload failed (HTTP ${res.status})`);
  }
  return env.data;
}
