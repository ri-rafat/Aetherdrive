// Auth endpoints — /api/v1/auth/* + user avatars + privacy.

import { ApiError, deleteJson, getJson, patchJson, postJson } from "./client";
import type {
  AuthStatus,
  LoginResult,
  MePayload,
  PrivacyPayload,
  RegisterResult,
  SessionView,
  User,
} from "./types";

export interface SetupBody {
  username: string;
  email: string;
  display_name?: string;
  password: string;
}

export interface RegisterBody {
  username: string;
  email: string;
  display_name?: string;
  phone?: string;
  password: string;
}

export interface LoginBody {
  identity: string;
  password: string;
}

export interface ChangePasswordBody {
  current_password: string;
  new_password: string;
  revoke_other_sessions?: boolean;
}

export interface UpdateProfileBody {
  display_name?: string;
  phone?: string;
  bio?: string;
  timezone?: string;
  username?: string;
  email?: string;
  current_password?: string;
}

export const getStatus = () => getJson<AuthStatus>("/auth/status");

export const setup = (body: SetupBody) => postJson<LoginResult>("/auth/setup", body);

export const register = (body: RegisterBody) =>
  postJson<RegisterResult>("/auth/register", body);

export const login = (body: LoginBody) => postJson<LoginResult>("/auth/login", body);

export const logout = () => postJson<{ logged_out: boolean }>("/auth/logout");

export const getMe = () => getJson<MePayload>("/auth/me");

export const changePassword = (body: ChangePasswordBody) =>
  patchJson<{ changed: boolean }>("/auth/password", body);

export const updateProfile = (body: UpdateProfileBody) =>
  patchJson<{ user: User }>("/auth/profile", body);

export const listSessions = () =>
  getJson<{ sessions: SessionView[] }>("/auth/sessions");

export const revokeSession = (id: string) =>
  deleteJson<{ revoked: boolean }>(`/auth/sessions/${encodeURIComponent(id)}`);

export const getPrivacy = () => getJson<PrivacyPayload>("/auth/privacy");

export interface AvatarResult {
  has_avatar: boolean;
  avatar_url: string;
}

/** Multipart avatar upload (field "file", max 2 MB, PNG/JPG/WebP). */
export async function uploadAvatar(file: File): Promise<AvatarResult> {
  const form = new FormData();
  form.append("file", file);
  const res = await fetch("/api/v1/auth/avatar", {
    method: "POST",
    credentials: "same-origin",
    body: form,
  });
  const env = await res.json().catch(() => null);
  if (!env?.ok || env?.error) {
    throw new ApiError(res.status, env?.error?.code ?? "internal", env?.error?.message ?? "avatar upload failed");
  }
  return env.data as AvatarResult;
}

export const deleteAvatar = () =>
  deleteJson<AvatarResult>("/auth/avatar");

// --- Phase 8C-2: dual-mode password recovery -------------------------------

export interface ForgotPasswordResult {
  ok: boolean;
  mode: "email" | "disabled";
  message: string;
}

export interface ResetPasswordBody {
  identifier?: string;
  code?: string;
  recovery_code?: string;
  token?: string;
  new_password: string;
}

export interface ResetPasswordResult {
  reset: boolean;
  method: "email_otp" | "recovery_code" | "admin_link";
  recovery_code_used: boolean;
}

export const forgotPassword = (identifier: string) =>
  postJson<ForgotPasswordResult>("/auth/forgot-password", { identifier });

export const resetPassword = (body: ResetPasswordBody) =>
  postJson<ResetPasswordResult>("/auth/reset-password", body);

export const requestAdminReset = (identifier: string, note: string) =>
  postJson<{ ok: boolean; message: string }>("/auth/forgot-password/request-admin", { identifier, note });

export const generateRecoveryCode = (currentPassword: string) =>
  postJson<{ recovery_code: string }>("/auth/recovery-code/generate", { current_password: currentPassword });

// --- Phase 11C: TOTP 2FA + revocable WebDAV app passwords ------------------

export interface TotpSetupResult {
  secret: string;
  otpauth_uri: string;
}

export const setup2FA = () => postJson<TotpSetupResult>("/auth/2fa/setup");

export const enable2FA = (body: { secret: string; code: string; current_password: string }) =>
  postJson<{ enabled: boolean; backup_codes: string[] }>("/auth/2fa/enable", body);

export const disable2FA = (body: { current_password: string; code: string }) =>
  postJson<{ enabled: boolean }>("/auth/2fa/disable", body);

export const login2FA = (body: { challenge_token: string; code: string }) =>
  postJson<LoginResult>("/auth/login/2fa", body);

export interface AppPasswordView {
  id: string;
  label: string;
  token_prefix: string;
  last_used_at: string | null;
  created_at: string;
}

export interface CreateAppPasswordResult {
  id: string;
  label: string;
  password: string;
  created_at: string;
}

export const listAppPasswords = () =>
  getJson<{ app_passwords: AppPasswordView[] }>("/auth/app-passwords");

export const createAppPassword = (body: { label: string; current_password: string }) =>
  postJson<CreateAppPasswordResult>("/auth/app-passwords", body);

export const revokeAppPassword = (id: string) =>
  deleteJson<{ revoked: boolean }>(`/auth/app-passwords/${encodeURIComponent(id)}`);
