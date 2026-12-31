// Shared API entity types — mirrors of the Go authctx/store payloads.

export interface User {
  id: string;
  username: string;
  email: string;
  display_name: string;
  role: "admin" | "user";
  quota_bytes: number; // -1 = unlimited
  used_bytes: number;
  is_active: boolean;
  is_approved: boolean;
  created_at: string;
  updated_at: string;
  last_login_at: string | null;
  phone: string;
  bio: string;
  timezone: string;
  has_avatar: boolean;
  avatar_url: string;
  groups: string[];
}

export interface PublicPolicy {
  username_min_len: number;
  username_max_len: number;
  allowed_email_domains: string;
  password_min_len: number;
  password_require_upper: boolean;
  password_require_lower: boolean;
  password_require_number: boolean;
  password_require_special: boolean;
  email_domains_mode: "allow" | "block";
  show_allowed_domains_hint: boolean;
  register_show_full_name: boolean;
  register_show_phone: boolean;
  registration_instructions: string;
}

export interface PrivacyAdmin {
  id: string;
  display_name: string;
  username: string;
  has_avatar: boolean;
  avatar_url: string;
}

export interface PrivacyPayload {
  site_name: string;
  administrators: PrivacyAdmin[];
  encryption: {
    enabled: boolean;
    mode: string;
    algorithm: string;
    encrypted_files_count: number;
    total_files_count: number;
    summary: string;
  };
  data_location: { country_code: string; country_name: string; city: string };
  shared_links_count: number;
  shared_with_count: number;
}

export interface GroupRow {
  id: string;
  name: string;
  description: string;
  created_at: string;
  member_count: number;
}

export interface AuthStatus {
  needs_setup: boolean;
  allow_registration: boolean;
  require_admin_approval: boolean;
  site_name: string;
  site_tagline?: string;
  has_custom_logo?: boolean;
  logo_url?: string;
  theme_preset?: string;
  default_accent_hex?: string;
  default_night_mode?: boolean;
  allow_user_theming?: boolean;
  smtp_enabled?: boolean;
  trash_retention_days?: number;
  policy?: PublicPolicy;
}

export interface QuotaSummary {
  used_bytes: number;
  quota_bytes: number;
  percent: number | null; // null = unlimited
}

export interface MePayload {
  user: User;
  quota: QuotaSummary;
  has_recovery_code?: boolean;
  totp_enabled?: boolean;
}

export interface LoginResult {
  token?: string;
  expires_at?: string;
  user?: User;
  requires_2fa?: boolean;
  challenge_token?: string;
}

export interface RegisterResult {
  pending_approval: boolean;
  user: User;
  token?: string;
  expires_at?: string;
}

export interface SessionView {
  id: string;
  user_agent: string;
  ip_address: string;
  created_at: string;
  expires_at: string;
  current: boolean;
}

export interface HealthPayload {
  status: string;
  version: string;
  build_time?: string;
  go_version?: string;
  wal_mode: boolean;
  mem_alloc_mb: number;
  mem_sys_mb: number;
  goroutines: number;
  cpu_count: number;
  uptime_secs: number;
  // Phase 6A adaptive storage profile telemetry (live detected values).
  storage_profile?: string;
  storage_profile_mode?: string;
  recommended_chunk_mb?: number;
  recommended_concurrency?: number;
}

export interface ServerMetrics {
  cpu_count: number;
  mem_alloc_mb: number;
  mem_sys_mb: number;
  goroutines: number;
  uptime_secs: number;
  wal_mode: boolean;
  disk_free_bytes: number;
  disk_total_bytes: number;
}

export interface UserCounts {
  total: number;
  active: number;
  pending: number;
  admins: number;
}

export interface StorageSummary {
  allocated_bytes: number;
  used_bytes: number;
  unlimited_users: number;
}

export interface OverviewPayload {
  server: ServerMetrics;
  users: UserCounts;
  storage: StorageSummary;
}

export interface UserListPayload {
  users: User[];
  total: number;
  limit: number;
  offset: number;
}

export type SettingsMap = Record<string, string>;

export interface File {
  id: string;
  user_id: string;
  parent_id: string | null;
  name: string;
  is_folder: boolean;
  storage_key: string;
  size_bytes: number;
  mime_type: string;
  sha256?: string;
  is_starred: boolean;
  trashed_at: string | null;
  original_parent_id: string | null;
  created_at: string;
  updated_at: string;
  tags?: TagRef[];
}

export interface TagRef {
  id: string;
  name: string;
  color: string;
}

export interface BreadcrumbCrumb {
  id: string;
  name: string;
}

export interface Summary {
  folder_count: number;
  file_count: number;
  total_bytes: number;
}

export interface ListPayload {
  items: File[];
  breadcrumbs: BreadcrumbCrumb[];
  summary: Summary;
  trash_count: number;
}

export interface TreeNode {
  id: string;
  parent_id: string | null;
  name: string;
  has_children: boolean;
  children: TreeNode[];
}

export interface TreePayload {
  tree: TreeNode[];
  trash_count: number;
}

export interface CreateFolderInput {
  parent_id: string | null;
  name: string;
}

export interface CreateNoteInput {
  parent_id: string | null;
  name: string;
  kind: "markdown" | "text";
}

export type MoveTarget = { set: true; id: string | null } | { set: false };

export interface PatchInput {
  name?: string;
  is_starred?: boolean;
  parent_id?: MoveTarget;
}

export interface CopyInput {
  ids: string[];
  parent_id: MoveTarget;
}

export interface BulkInput {
  action: "trash" | "restore" | "delete_permanent" | "move" | "star" | "unstar";
  ids: string[];
  parent_id?: string | null;
}

export interface BulkResult {
  affected: number;
}


export * from "./types_admin";
export * from "./types_shares";
