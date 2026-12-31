// Phase 5A shares API — authenticated /shares/* + unauthenticated
// /public/shares/* endpoints. Same-origin fetch rides the HttpOnly
// session cookie; public share unlock rides the scoped share cookie.
import { ApiError, getJson, postJson, patchJson, deleteJson } from "./client";
import type {
  CreateShareBody, PatchShareBody, PublicShareMeta, RecipientsPayload,
  Share, ShareAnalytics, ShareBranding, ShareListPayload, SharedWithMePayload,
} from "./types_shares";

/* ───────────── authenticated (owner / recipient) ───────────── */

export const listShares = (scope: "by_link" | "by_me" | "with_me" = "by_me", fileId = "") => {
  const qs = new URLSearchParams({ scope });
  if (fileId) qs.set("file_id", fileId);
  return getJson<ShareListPayload>(`/shares?${qs.toString()}`);
};

export const createShare = (body: CreateShareBody) => postJson<Share>("/shares", body);

export const patchShare = (id: string, body: PatchShareBody) =>
  patchJson<Share>(`/shares/${encodeURIComponent(id)}`, body);

export const revokeShare = (id: string) =>
  deleteJson<{ revoked: boolean }>(`/shares/${encodeURIComponent(id)}`);

export const getShareAnalytics = (id: string) =>
  getJson<ShareAnalytics>(`/shares/${encodeURIComponent(id)}/analytics`);

export const getRecipients = (q: string) =>
  getJson<RecipientsPayload>(`/shares/recipients?q=${encodeURIComponent(q)}`);

export const getSharedWithMeFiles = (shareId: string) =>
  getJson<SharedWithMePayload>(`/shares/shared-with-me/${encodeURIComponent(shareId)}/files`);

export const sharedDownloadUrl = (shareId: string, fileId = "") =>
  `/api/v1/shares/shared-with-me/${encodeURIComponent(shareId)}/download` +
  (fileId ? `?file_id=${encodeURIComponent(fileId)}` : "");

/* ───────────── public unauthenticated ───────────── */

export const publicUrl = (token: string) => `/api/v1/public/shares/${encodeURIComponent(token)}`;

export const getPublicShare = (token: string) =>
  getJson<PublicShareMeta>(`/public/shares/${encodeURIComponent(token)}`);

export const unlockPublicShare = (token: string, password: string) =>
  postJson<{ unlocked: boolean }>(`/public/shares/${encodeURIComponent(token)}/unlock`, { password });

/* ───────────── Phase 9C: user share branding ───────────── */

export const getBranding = () => getJson<ShareBranding>("/shares/branding");

export const patchBranding = (body: Partial<{
  brand_name: string;
  brand_bio: string;
  brand_url: string;
  after_download_enabled: boolean;
  after_download_note: string;
}>) => patchJson<ShareBranding>("/shares/branding", body);

export const deleteBrandingLogo = () =>
  deleteJson<{ has_logo: boolean; logo_url: string }>("/shares/branding/logo");

/** Multipart user logo upload (field "file", PNG/JPG/WebP, max 1 MB). */
export async function uploadBrandingLogo(file: File): Promise<{ has_logo: boolean; logo_url: string }> {
  const form = new FormData();
  form.append("file", file);
  const res = await fetch("/api/v1/shares/branding/logo", {
    method: "POST",
    credentials: "same-origin",
    body: form,
  });
  const env = await res.json().catch(() => null);
  if (!env?.ok || env?.error) {
    throw new ApiError(res.status, env?.error?.code ?? "internal", env?.error?.message ?? "logo upload failed");
  }
  return env.data as { has_logo: boolean; logo_url: string };
}

export const publicDownloadUrl = (token: string, fileId = "", inline = false) =>
  publicUrl(token) + "/download" +
  (fileId || inline
    ? "?" + new URLSearchParams({ ...(fileId ? { file_id: fileId } : {}), ...(inline ? { inline: "1" } : {}) }).toString()
    : "");