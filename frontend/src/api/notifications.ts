// Phase 6A notification center + live online users API client. All calls
// ride the HttpOnly session cookie (same-origin fetch, canonical envelope).
import { getJson, postJson, deleteJson } from "./client";

export type NotificationCategory =
  | "approval" | "security" | "system" | "share" | "upload" | "quota" | "announcement";
export type NotificationSeverity = "info" | "warning" | "danger";

export interface NotificationItem {
  id: string;
  user_id: string;
  audience: "user" | "admin";
  category: NotificationCategory;
  severity: NotificationSeverity;
  title: string;
  body: string;
  action_url: string;
  is_read: boolean;
  created_at: string;
}

export interface NotificationsPayload {
  unread_count: number;
  items: NotificationItem[];
}

export const listNotifications = () =>
  getJson<NotificationsPayload>("/notifications");

export const markNotificationRead = (id: string) =>
  postJson<{ read: boolean }>(`/notifications/${encodeURIComponent(id)}/read`);

export const markAllNotificationsRead = () =>
  postJson<{ all_read: boolean }>("/notifications/read-all");

export const deleteNotification = (id: string) =>
  deleteJson<{ deleted: boolean }>(`/notifications/${encodeURIComponent(id)}`);

export interface BroadcastInput {
  target: "all" | "group" | "user";
  target_id?: string;
  severity: NotificationSeverity;
  title: string;
  body: string;
}

export const broadcastAnnouncement = (body: BroadcastInput) =>
  postJson<{ sent: number }>("/admin/notifications/broadcast", body);

/* ── Live online users monitor (strictly admin — 403 otherwise) ── */

export interface OnlineUser {
  id: string;
  username: string;
  display_name: string;
  email: string;
  role: string;
  has_avatar: boolean;
  avatar_url: string;
  is_online: boolean;
  last_seen_at: string;
  ip_address: string;
  device_label: string;
}

export interface OnlineUsersPayload {
  users: OnlineUser[];
  online_count: number;
  total_active: number;
}

export const listOnlineUsers = () =>
  getJson<OnlineUsersPayload>("/admin/online-users");