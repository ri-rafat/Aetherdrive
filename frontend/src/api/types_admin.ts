// Admin/account/settings request-response types (re-exported by types.ts).

export type UserStatusFilter = "all" | "active" | "pending" | "disabled" | "admins" | "recently_active";

export interface CreateUserBody {
  username: string;
  email: string;
  display_name?: string;
  password: string;
  role?: "admin" | "user";
  quota_bytes?: number;
  group_ids?: string[];
}

export interface UpdateUserBody {
  display_name?: string;
  role?: "admin" | "user";
  quota_bytes?: number;
  is_active?: boolean;
  is_approved?: boolean;
  group_ids?: string[];
}

export interface UpdateSettingsBody {
  site_name?: string;
  site_tagline?: string;
  allow_registration?: boolean;
  require_admin_approval?: boolean;
  default_quota_bytes?: number;
  theme_preset?: "emerald" | "daylight" | "midnight";
  default_accent_hex?: string;
  default_night_mode?: "dark" | "light";
  allow_user_theming?: boolean;
  username_min_len?: number;
  username_max_len?: number;
  allowed_email_domains?: string;
  password_min_len?: number;
  password_require_upper?: boolean;
  password_require_lower?: boolean;
  password_require_number?: boolean;
  password_require_special?: boolean;
  login_max_attempts?: number;
  login_lockout_minutes?: number;
  session_ttl_days?: number;
  max_file_size_mb?: number;
  blocked_extensions?: string;
  server_country_code?: string;
  server_country_name?: string;
  server_city?: string;
  enforce_windows_filenames?: boolean;
  smtp_enabled?: boolean;
  smtp_host?: string;
  smtp_port?: number;
  smtp_encryption?: "starttls" | "tls" | "none";
  smtp_from_address?: string;
  smtp_from_name?: string;
  smtp_auth_required?: boolean;
  smtp_username?: string;
  smtp_password?: string;
  email_domains_mode?: "allow" | "block";
  show_allowed_domains_hint?: boolean;
  username_regex?: string;
  register_show_full_name?: boolean;
  register_show_phone?: boolean;
  	registration_instructions?: string;
  default_user_group?: string;
  encryption_at_rest?: boolean;
  // Phase 5A sharing policies.
  sharing_allow_public_links?: boolean;
  sharing_allow_public_upload?: boolean;
  sharing_require_password?: boolean;
  sharing_default_expiry_days?: number;
  sharing_default_max_downloads?: number;
  sharing_allow_internal?: boolean;
  // Phase 5B file versioning retention (0-50, 0 = disabled).
  max_versions_per_file?: number;
  // Phase 6B admin backups & maintenance.
  backup_auto_daily?: boolean;
  backup_retention_days?: number;
}

// --- Phase 6B: backups & maintenance hub ------------------------------------

export interface BackupSnapshot {
  filename: string;
  size_bytes: number;
  created_at: string;
}

export interface BackupsPayload {
  snapshots: BackupSnapshot[];
  auto_daily: boolean;
  retention_days: number;
  db_size_bytes: number;
  temp_uploads_bytes: number;
  key_source: string;
  key_path_hint: string;
}

export interface CleanTempResult {
  files_removed: number;
  bytes_reclaimed: number;
}

export interface RecalcResult {
  users_checked: number;
  users_adjusted: number;
}

export interface EncryptionStatusPayload {
  enabled: boolean;
  algorithm: string;
  key_source: string;
  key_file_mode_ok: boolean;
  encrypted_files_count: number;
  legacy_plaintext_count: number;
  encrypted_bytes: number;
  plaintext_bytes: number;
  migrating: boolean;
}

export interface MigrationTriggerResult {
  queued: number;
  migrating: boolean;
}

export interface Tag {
  id: string;
  user_id?: string;
  name: string;
  color: string;
  created_at?: string;
}

export interface ActivityLogRow {
  id: number;
  user_id: string | null;
  username: string;
  action: string;
  target: string;
  ip_address: string;
  created_at: string;
}

export interface LogsPayload {
  logs: ActivityLogRow[];
  total: number;
  limit: number;
  offset: number;
}

export interface HealthCheckRow {
  id: string;
  title: string;
  status: "ok" | "warn" | "error";
  detail: string;
  action?: string;
}

export interface HealthChecksPayload {
  checks: HealthCheckRow[];
  generated_at: string;
}
