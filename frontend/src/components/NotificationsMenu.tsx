// NotificationsMenu (Phase 6A) — the header bell popover: unread/recent
// notifications with category icons, relative timestamps, 1-click action_url
// navigation, "Mark all read", per-item delete, and (for admins) a sleek
// inline "Send Announcement" broadcast composer. Pure text, zero images.
import { useCallback, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  Bell, BellOff, CheckCheck, Megaphone, ShieldAlert, Share2, UploadCloud,
  HardDrive, UserPlus, X, Trash2,
} from "lucide-react";
import {
  listNotifications, markNotificationRead, markAllNotificationsRead,
  deleteNotification, broadcastAnnouncement,
  type NotificationItem, type NotificationCategory,
} from "../api/notifications";
import { formatRelativeTime } from "../lib/format";
import { toast } from "./Toast";
import { errMessage } from "../features/files/fileIcons";

const CATEGORY_ICON: Record<NotificationCategory, React.ElementType> = {
  approval: UserPlus, security: ShieldAlert, system: Bell, share: Share2,
  upload: UploadCloud, quota: HardDrive, announcement: Megaphone,
};

const SEVERITY_DOT: Record<string, string> = {
  info: "bg-sky-400", warning: "bg-amber-400", danger: "bg-rose-500",
};

interface Props {
  open: boolean;
  isAdmin: boolean;
  anchorEl: HTMLElement | null;
  onClose: () => void;
  /** Navigate to a notification action_url ("/admin/...", "/files?..."). */
  onNavigate: (actionUrl: string) => void;
  /** Report the live unread count to the header bell badge. */
  onUnreadChange?: (n: number) => void;
}

export default function NotificationsMenu({ open, isAdmin, anchorEl, onClose, onNavigate, onUnreadChange }: Props) {
  const menuRef = useRef<HTMLDivElement>(null);
  const [items, setItems] = useState<NotificationItem[]>([]);
  const [unread, setUnread] = useState(0);
  const [loading, setLoading] = useState(true);
  const [composerOpen, setComposerOpen] = useState(false);

  const reload = useCallback(async () => {
    try {
      const data = await listNotifications();
      setItems(data.items);
      setUnread(data.unread_count);
      onUnreadChange?.(data.unread_count);
    } catch { /* keep last known list */ } finally {
      setLoading(false);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    if (!open) return;
    setLoading(true);
    void reload();
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") onClose(); };
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node;
      if (menuRef.current?.contains(t) || anchorEl?.contains(t)) return;
      onClose();
    };
    window.addEventListener("keydown", onKey);
    document.addEventListener("mousedown", onDown);
    return () => {
      window.removeEventListener("keydown", onKey);
      document.removeEventListener("mousedown", onDown);
    };
  }, [open, anchorEl, onClose, reload]);

  if (!open) return null;

  const pos = anchorPosition(anchorEl, 360);
  const act = async (fn: () => Promise<unknown>, okMsg: string) => {
    try {
      await fn();
      toast(okMsg);
      await reload();
    } catch (e) {
      toast(errMessage(e, "Action failed"), "error");
    }
  };

  return createPortal(
    <div
      ref={menuRef}
      role="menu"
      aria-label="Notifications"
      data-notifications-menu="true"
      className="menu-pop ad-pop-in fixed z-[60] w-[360px] max-w-[92vw] rounded-2xl bg-elevated shadow-pop border border-subtle overflow-hidden"
      style={{ top: pos.top, left: pos.left }}
    >
      <div className="flex items-center justify-between gap-2 px-4 py-3 border-b border-subtle">
        <p className="text-[14px] font-semibold text-primary">
          Notifications
          {unread > 0 && (
            <span className="ml-2 inline-flex items-center justify-center min-w-[18px] h-[18px] px-1 rounded-full bg-accent text-[var(--accent-fg)] text-[10.5px] font-bold tnum">
              {unread > 99 ? "99+" : unread}
            </span>
          )}
        </p>
        <div className="flex items-center gap-1">
          {isAdmin && (
            <button
              type="button"
              data-broadcast-toggle="true"
              onClick={() => setComposerOpen((o) => !o)}
              aria-label="Send announcement"
              title="Send announcement"
              className="micro h-7 w-7 grid place-items-center rounded-lg text-secondary hover:text-primary hover:bg-white/5"
            >
              <Megaphone size={14} strokeWidth={1.75} />
            </button>
          )}
          <button
            type="button"
            data-mark-all-read="true"
            onClick={() => void act(() => markAllNotificationsRead(), "All notifications marked read")}
            aria-label="Mark all read"
            title="Mark all read"
            className="micro h-7 w-7 grid place-items-center rounded-lg text-secondary hover:text-primary hover:bg-white/5"
          >
            <CheckCheck size={14} strokeWidth={1.75} />
          </button>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close notifications"
            className="micro h-7 w-7 grid place-items-center rounded-lg text-secondary hover:text-primary hover:bg-white/5"
          >
            <X size={14} strokeWidth={1.75} />
          </button>
        </div>
      </div>

      {composerOpen && isAdmin && (
        <AnnouncementComposer
          onSent={async () => { setComposerOpen(false); await reload(); }}
        />
      )}

      <div className="max-h-[380px] overflow-y-auto" data-notifications-list="true">
        {loading ? (
          <p className="px-4 py-6 text-center text-[13px] text-secondary animate-pulse">Loading…</p>
        ) : items.length === 0 ? (
          <div className="px-4 py-8 text-center">
            <BellOff size={22} className="mx-auto text-tertiary mb-2" />
            <p className="text-[13px] text-secondary">You are all caught up.</p>
          </div>
        ) : (
          items.map((n) => {
            const Icon = CATEGORY_ICON[n.category] ?? Bell;
            return (
              <div
                key={n.id}
                data-notification-id={n.id}
                className={`group flex items-start gap-2.5 px-4 py-3 border-b border-subtle last:border-b-0 ${n.is_read ? "" : "bg-accent/[0.05]"}`}
              >
                <span className={`mt-0.5 shrink-0 w-7 h-7 rounded-lg grid place-items-center bg-white/5 ${n.severity === "danger" ? "text-rose-400" : n.severity === "warning" ? "text-amber-400" : "text-accent"}`}>
                  <Icon size={14} strokeWidth={1.75} />
                </span>
                <button
                  type="button"
                  className="min-w-0 flex-1 text-left"
                  onClick={() => {
                    if (!n.is_read) void act(() => markNotificationRead(n.id), "");
                    if (n.action_url) {
                      onClose();
                      onNavigate(n.action_url);
                    }
                  }}
                >
                  <span className="flex items-center gap-1.5">
                    {!n.is_read && <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${SEVERITY_DOT[n.severity] ?? "bg-sky-400"}`} />}
                    <span className="text-[13px] font-semibold text-primary truncate">{n.title}</span>
                  </span>
                  <span className="block text-[12.5px] text-secondary mt-0.5 leading-relaxed">{n.body}</span>
                  <span className="block text-[11px] text-tertiary mt-1">{formatRelativeTime(n.created_at)}</span>
                </button>
                <button
                  type="button"
                  onClick={() => void act(() => deleteNotification(n.id), "")}
                  aria-label={`Delete notification: ${n.title}`}
                  className="micro shrink-0 h-6 w-6 grid place-items-center rounded-md text-tertiary opacity-0 group-hover:opacity-100 hover:text-danger"
                >
                  <Trash2 size={12} strokeWidth={1.75} />
                </button>
              </div>
            );
          })
        )}
      </div>
    </div>,
    document.body,
  );
}

/** Sleek inline admin broadcast composer (all users / one user). */
function AnnouncementComposer({ onSent }: { onSent: () => void | Promise<void> }) {
  const [target, setTarget] = useState<"all" | "user">("all");
  const [userId, setUserId] = useState("");
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [busy, setBusy] = useState(false);

  const send = async () => {
    if (!title.trim() || !body.trim()) {
      toast("Title and message are required", "error");
      return;
    }
    setBusy(true);
    try {
      const res = await broadcastAnnouncement({
        target,
        target_id: target === "user" ? userId.trim() : undefined,
        severity: "info",
        title: title.trim(),
        body: body.trim(),
      });
      toast(`Announcement sent to ${res.sent} user${res.sent === 1 ? "" : "s"}`);
      await onSent();
    } catch (e) {
      toast(errMessage(e, "Broadcast failed"), "error");
    } finally {
      setBusy(false);
    }
  };

  const input =
    "w-full h-9 px-3 rounded-lg border border-[var(--border-strong)] bg-[var(--canvas-input)] text-[13px] text-primary placeholder:text-tertiary focus:outline-none focus:border-accent";

  return (
    <div className="px-4 py-3 border-b border-subtle bg-[var(--canvas-surface)] space-y-2" data-broadcast-composer="true">
      <div className="flex gap-2">
        {(["all", "user"] as const).map((t) => (
          <button
            key={t}
            type="button"
            data-broadcast-target={t}
            onClick={() => setTarget(t)}
            className={`micro h-7 px-3 rounded-lg text-[12px] font-semibold ${target === t ? "bg-accent text-[var(--accent-fg)]" : "bg-white/5 text-secondary hover:text-primary"}`}
          >
            {t === "all" ? "All users" : "One user"}
          </button>
        ))}
      </div>
      {target === "user" && (
        <input className={input} value={userId} onChange={(e) => setUserId(e.target.value)} placeholder="User ID" aria-label="Target user ID" />
      )}
      <input className={input} value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Announcement title" aria-label="Announcement title" maxLength={120} />
      <textarea
        className={`${input} h-16 py-2 resize-none`}
        value={body}
        onChange={(e) => setBody(e.target.value)}
        placeholder="Message…"
        aria-label="Announcement message"
        maxLength={1000}
      />
      <button
        type="button"
        data-broadcast-send="true"
        onClick={() => void send()}
        disabled={busy}
        className="micro h-8 px-4 rounded-lg bg-accent text-[var(--accent-fg)] text-[12.5px] font-semibold disabled:opacity-50"
      >
        {busy ? "Sending…" : "Send announcement"}
      </button>
    </div>
  );
}

/** Anchor a fixed popover below-right of a header button, clamped in view. */
export function anchorPosition(anchorEl: HTMLElement | null, width: number) {
  const a = anchorEl?.getBoundingClientRect();
  const right = a ? Math.max(8, Math.min(a.right - width, window.innerWidth - width - 8)) : window.innerWidth - width - 12;
  return { top: a ? a.bottom + 6 : 52, left: right };
}