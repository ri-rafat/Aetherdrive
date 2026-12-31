// Admin endpoints — /api/v1/admin/* (admin role required).

import { ApiError, deleteJson, getJson, patchJson, postJson } from "./client";
import type {
  BackupsPayload,
  CleanTempResult,
  CreateUserBody,
  EncryptionStatusPayload,
  GroupRow,
  HealthChecksPayload,
  LogsPayload,
  MigrationTriggerResult,
  OverviewPayload,
  RecalcResult,
  SettingsMap,
  UpdateSettingsBody,
  UpdateUserBody,
  User,
  UserListPayload,
  UserStatusFilter,
} from "./types";

export const getOverview = () => getJson<OverviewPayload>("/admin/overview");

export interface ListUsersParams {
  status?: UserStatusFilter;
  q?: string;
  group_id?: string;
  limit?: number;
  offset?: number;
}

export function listUsers(params: ListUsersParams = {}) {
  const qs = new URLSearchParams();
  if (params.status && params.status !== "all") qs.set("status", params.status);
  if (params.q) qs.set("q", params.q);
  if (params.group_id) qs.set("group_id", params.group_id);
  qs.set("limit", String(params.limit ?? 50));
  qs.set("offset", String(params.offset ?? 0));
  return getJson<UserListPayload>(`/admin/users?${qs.toString()}`);
}

// --- groups (Phase 4B) ------------------------------------------------------

export const listGroups = () => getJson<{ groups: GroupRow[] }>("/admin/groups");

export const createGroup = (name: string, description = "") =>
  postJson<GroupRow>("/admin/groups", { name, description });

export const deleteGroup = (id: string) =>
  deleteJson<{ deleted: boolean }>(`/admin/groups/${encodeURIComponent(id)}`);

/** Immediately revoke ALL active sessions for one user. */
export const disconnectUser = (id: string) =>
  postJson<{ revoked_count: number }>(`/admin/users/${encodeURIComponent(id)}/disconnect`, {});

/** Send a real test email through the saved SMTP configuration. */
export const testSMTP = (toEmail: string) =>
  postJson<{ ok: boolean }>("/admin/smtp/test", { to_email: toEmail });

export const createUser = (body: CreateUserBody) => postJson<User>("/admin/users", body);

export const updateUser = (id: string, body: UpdateUserBody) =>
  patchJson<User>(`/admin/users/${encodeURIComponent(id)}`, body);

export const resetPassword = (id: string, password: string) =>
  postJson<{ reset: boolean }>(
    `/admin/users/${encodeURIComponent(id)}/reset-password`,
    { password },
  );

export const deleteUser = (id: string) =>
  deleteJson<{ deleted: boolean }>(`/admin/users/${encodeURIComponent(id)}`);

/** Phase 8C-2: create a 15-minute single-use password reset link. */
export const createResetLink = (id: string) =>
  postJson<{ reset_path: string; expires_at: string }>(
    `/admin/users/${encodeURIComponent(id)}/reset-link`,
    {},
  );

export const getSettings = () => getJson<{ settings: SettingsMap }>("/admin/settings");

export const updateSettings = (body: UpdateSettingsBody) =>
  patchJson<{ settings: SettingsMap }>("/admin/settings", body);

export interface ListLogsParams {
  action?: string;
  userId?: string;
  limit?: number;
  offset?: number;
}

export function getLogs(params: ListLogsParams = {}) {
  const qs = new URLSearchParams();
  if (params.action) qs.set("action", params.action);
  if (params.userId) qs.set("user_id", params.userId);
  qs.set("limit", String(params.limit ?? 50));
  qs.set("offset", String(params.offset ?? 0));
  return getJson<LogsPayload>(`/admin/logs?${qs.toString()}`);
}

export const getHealthChecks = () =>
  getJson<HealthChecksPayload>("/admin/health-checks");

// --- Phase 4C: encryption at rest -------------------------------------------

export const getEncryptionStatus = () =>
  getJson<EncryptionStatusPayload>("/admin/encryption/status");

export const migrateLegacyEncryption = () =>
  postJson<MigrationTriggerResult>("/admin/encryption/migrate-legacy", {});

// --- Phase 6B: backups & maintenance -----------------------------------------

export const getBackups = () => getJson<BackupsPayload>("/admin/backups");

/** Immediately creates a fresh gzipped SQLite snapshot + prunes expired. */
export const createBackup = () => postJson<BackupsPayload>("/admin/backups", {});

export const deleteBackup = (filename: string) =>
  deleteJson<{ deleted: boolean }>(`/admin/backups/${encodeURIComponent(filename)}`);

/** Direct download URL (HttpOnly session cookie rides along). */
export const backupDownloadUrl = (filename: string) =>
  `/api/v1/admin/backups/${encodeURIComponent(filename)}/download`;

export const cleanTempUploads = () =>
  postJson<CleanTempResult>("/admin/maintenance/clean-temp", {});

export const recalculateQuotas = () =>
  postJson<RecalcResult>("/admin/maintenance/recalculate-quotas", {});

export interface BrandingLogoResult {
  has_custom_logo: boolean;
  logo_url: string;
}

/** Multipart custom logo upload (field "file", max 1 MB). */
export async function uploadBrandingLogo(file: File): Promise<BrandingLogoResult> {
  const form = new FormData();
  form.append("file", file);
  const res = await fetch("/api/v1/admin/branding/logo", {
    method: "POST",
    credentials: "same-origin",
    body: form,
  });
  const env = await res.json().catch(() => null);
  if (!env?.ok || env?.error) {
    throw new ApiError(res.status, env?.error?.code ?? "internal", env?.error?.message ?? "logo upload failed");
  }
  return env.data as BrandingLogoResult;
}

export const deleteBrandingLogo = () =>
  deleteJson<BrandingLogoResult>("/admin/branding/logo");
