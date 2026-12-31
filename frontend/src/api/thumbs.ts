// Client-generated thumbnail endpoints (Phase 11A).
export const thumbUrl = (id: string) =>
  `/api/v1/files/${encodeURIComponent(id)}/thumb`;

export async function putThumb(id: string, blob: Blob): Promise<void> {
  const res = await fetch(thumbUrl(id), {
    method: "PUT",
    credentials: "same-origin",
    headers: { "Content-Type": blob.type || "image/webp" },
    body: blob,
  });
  if (!res.ok) throw new Error(`thumb upload failed (HTTP ${res.status})`);
}
