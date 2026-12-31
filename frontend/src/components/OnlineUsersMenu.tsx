// OnlineUsersMenu (Phase 6A, ADMIN ONLY) — live online users popover:
// active cloud users with avatar, display name, email, green "Online now"
// vs "Active Xm ago" badges, and device/IP metadata. Strictly hidden for
// non-admins (the endpoint itself also returns 403 to non-admins).
import { useCallback, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Users, X } from "lucide-react";
import { listOnlineUsers, type OnlineUser } from "../api/notifications";
import { formatRelativeTime } from "../lib/format";
import UserAvatar from "./UserAvatar";
import { anchorPosition } from "./NotificationsMenu";

interface Props {
  open: boolean;
  /** STRICTLY ADMIN-ONLY: when false the menu renders nothing at all. */
  isAdmin: boolean;
  anchorEl: HTMLElement | null;
  onClose: () => void;
}

export default function OnlineUsersMenu({ open, isAdmin, anchorEl, onClose }: Props) {
  const menuRef = useRef<HTMLDivElement>(null);
  const [users, setUsers] = useState<OnlineUser[]>([]);
  const [onlineCount, setOnlineCount] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const reload = useCallback(async () => {
    try {
      const data = await listOnlineUsers();
      setUsers(data.users);
      setOnlineCount(data.online_count);
      setError(null);
    } catch {
      setError("Online users are available to administrators only.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!open) return;
    setLoading(true);
    void reload();
    const timer = window.setInterval(() => void reload(), 15000);
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") onClose(); };
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node;
      if (menuRef.current?.contains(t) || anchorEl?.contains(t)) return;
      onClose();
    };
    window.addEventListener("keydown", onKey);
    document.addEventListener("mousedown", onDown);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener("keydown", onKey);
      document.removeEventListener("mousedown", onDown);
    };
  }, [open, anchorEl, onClose, reload]);

  if (!open || !isAdmin) return null;

  const pos = anchorPosition(anchorEl, 340);
  // UserAvatar takes the structural AvatarSource (display_name, username,
  // avatar_url, has_avatar) — OnlineUser satisfies it directly, no cast hack.

  return createPortal(
    <div
      ref={menuRef}
      role="menu"
      aria-label="Online users"
      data-online-users-menu="true"
      className="menu-pop ad-pop-in fixed z-[60] w-[340px] max-w-[92vw] rounded-2xl bg-elevated shadow-pop border border-subtle overflow-hidden"
      style={{ top: pos.top, left: pos.left }}
    >
      <div className="flex items-center justify-between gap-2 px-4 py-3 border-b border-subtle">
        <p className="flex items-center gap-2 text-[14px] font-semibold text-primary">
          <Users size={15} strokeWidth={1.75} className="text-accent" />
          Online users
          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-emerald-400/15 text-emerald-500 text-[11px] font-bold tnum">
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
            {onlineCount} online
          </span>
        </p>
        <button
          type="button"
          onClick={onClose}
          aria-label="Close online users"
          className="micro h-7 w-7 grid place-items-center rounded-lg text-secondary hover:text-primary hover:bg-white/5"
        >
          <X size={14} strokeWidth={1.75} />
        </button>
      </div>

      <div className="max-h-[380px] overflow-y-auto" data-online-users-list="true">
        {loading ? (
          <p className="px-4 py-6 text-center text-[13px] text-secondary animate-pulse">Loading…</p>
        ) : error ? (
          <p className="px-4 py-6 text-center text-[13px] text-secondary">{error}</p>
        ) : users.length === 0 ? (
          <p className="px-4 py-6 text-center text-[13px] text-secondary">No active users.</p>
        ) : (
          users.map((u) => (
            <div
              key={u.id}
              data-online-user={u.id}
              className="flex items-center gap-2.5 px-4 py-2.5 border-b border-subtle last:border-b-0"
            >
              <span className="relative shrink-0">
                <UserAvatar user={u} size={30} solid />
                {u.is_online && (
                  <span className="absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full bg-emerald-400 border-2 border-[var(--canvas-bg)]" />
                )}
              </span>
              <span className="min-w-0 flex-1">
                <span className="block text-[13px] font-semibold text-primary truncate">
                  {u.display_name || u.username}
                </span>
                <span className="block text-[11.5px] text-tertiary truncate">
                  {u.email}
                  {u.device_label ? ` · ${u.device_label}` : ""}
                  {u.ip_address ? ` · ${u.ip_address}` : ""}
                </span>
              </span>
              {u.is_online ? (
                <span className="shrink-0 px-2 py-0.5 rounded-full bg-emerald-400/15 text-emerald-500 text-[10.5px] font-bold">
                  Online now
                </span>
              ) : (
                <span className="shrink-0 px-2 py-0.5 rounded-full bg-white/5 text-tertiary text-[10.5px] font-medium">
                  {u.last_seen_at ? `Active ${relativeAgo(u.last_seen_at)}` : "Inactive"}
                </span>
              )}
            </div>
          ))
        )}
      </div>
    </div>,
    document.body,
  );
}

function relativeAgo(iso: string): string {
  const label = formatRelativeTime(iso);
  return label === "now" ? "just now" : label.replace(" ago", "");
}