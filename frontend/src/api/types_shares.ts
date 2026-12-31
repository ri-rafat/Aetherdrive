// Phase 5A sharing types — mirrors of the shares module payloads.

export type ShareType = "public" | "user" | "group";
export type SharePermission = "view" | "download" | "edit" | "upload_only";

export interface Share {
  id: string;
  token?: string;
  url_path?: string;
  share_type: ShareType;
  permission: SharePermission;
  label: string;
  note: string;
  expires_at: string | null;
  max_downloads: number;
  download_count: number;
  view_count: number;
  total_bytes_served: number;
  last_accessed_at: string | null;
  is_active: boolean;
  created_at: string;
  has_password: boolean;
  owner_name?: string;
  target_name?: string;
  file_name: string;
  is_folder: boolean;
  size_bytes: number;
  mime_type: string;
  active_downloads: number;
  downloads_remaining: number;
  after_download_enabled?: boolean;
  after_download_note?: string;
}

export interface ShareListPayload {
  shares: Share[];
}

export interface CreateShareBody {
  file_id: string;
  share_type: ShareType;
  permission?: SharePermission;
  label?: string;
  note?: string;
  password?: string;
  target_user_id?: string;
  target_group_id?: string;
  expires_at?: string | null;
  max_downloads?: number;
  after_download_enabled?: boolean;
  after_download_note?: string;
}

export interface PatchShareBody {
  label?: string;
  note?: string;
  permission?: SharePermission;
  password?: string;
  expires_at?: string | null;
  max_downloads?: number;
  is_active?: boolean;
  after_download_enabled?: boolean;
  after_download_note?: string;
}

export interface ShareBranding {
  allowed_by_admin: boolean;
  brand_name: string;
  brand_bio: string;
  brand_url: string;
  has_logo: boolean;
  logo_url: string;
  after_download_enabled: boolean;
  after_download_note: string;
}

export interface ShareEventRow {
  event_type: "view" | "download" | "upload";
  file_name: string;
  bytes_transferred: number;
  ip_address: string;
  user_agent: string;
  created_at: string;
}

export interface ShareAnalytics {
  share_id: string;
  views: number;
  downloads: number;
  active_downloads: number;
  total_bytes_served: number;
  unique_ips: number;
  max_downloads: number;
  last_accessed_at: string | null;
  events: ShareEventRow[];
}

export interface RecipientUserMatch {
  id: string;
  username: string;
  display_name: string;
  has_avatar: boolean;
  avatar_url: string;
}

export interface RecipientGroupMatch {
  id: string;
  name: string;
}

export interface RecipientsPayload {
  users: RecipientUserMatch[];
  groups: RecipientGroupMatch[];
}

/** Public unauthenticated share metadata (locked or unlocked envelope). */
export interface PublicShareMeta {
  requires_password: boolean;
  locked: boolean;
  label?: string;
  site_name?: string;
  site_tagline?: string;
  has_custom_logo?: boolean;
  logo_url?: string;
  default_accent_hex?: string;
  default_night_mode?: boolean;
  file_name?: string;
  is_folder?: boolean;
  size_bytes?: number;
  mime_type?: string;
  permission?: SharePermission;
  note?: string;
  shared_by_name?: string;
  expires_at?: string | null;
  max_downloads?: number;
  download_count?: number;
  downloads_remaining?: number;
  active_downloads?: number;
  children?: { id: string; name: string; size_bytes: number; mime_type: string }[];
  branding?: { allow_registration: boolean };
  sharer_branding?: {
    brand_name: string;
    brand_bio: string;
    brand_url: string;
    has_logo: boolean;
    logo_url: string;
  } | null;
  after_download?: { enabled: boolean; note: string };
}

/** Recipient browse payload (Shared with me). */
export interface SharedWithMePayload {
  share_id: string;
  file_name: string;
  is_folder: boolean;
  size_bytes: number;
  mime_type: string;
  permission: SharePermission;
  shared_by_name: string;
  active_downloads: number;
  items: { id: string; name: string; size_bytes: number; mime_type: string }[];
}