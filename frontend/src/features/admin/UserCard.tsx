// Mobile user card (< md) for the Accounts hub (Phase 8C-1): stacks the same
// identity, groups, quota, last login and row actions into a tidy card with
// zero horizontal overflow.
import { Pencil } from "lucide-react";
import type { User } from "../../api/types";
import { formatBytes, formatDate } from "../../lib/format";
import UserAvatar from "../../components/UserAvatar";
import UserRowMenu from "./UserRowMenu";

interface UserCardProps {
  user: User;
  busy: boolean;
  onApprove: () => void;
  onEdit: () => void;
  onResetPassword: () => void;
  onResetLink: () => void;
  onDisconnect: () => void;
  onToggleActive: () => void;
  onDelete: () => void;
}

export default function UserCard({
  user, busy, onApprove, onEdit, onResetPassword, onResetLink, onDisconnect, onToggleActive, onDelete,
}: UserCardProps) {
  const groups = user.groups ?? [];
  const quota = user.quota_bytes < 0
    ? "Unlimited"
    : `${formatBytes(user.used_bytes)} / ${formatBytes(user.quota_bytes)}`;
  const fraction =
    user.quota_bytes < 0 ? 1 : Math.min(user.used_bytes / Math.max(user.quota_bytes, 1), 1);

  return (
    <div
      className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] p-3.5"
      data-user-card={user.id}
    >
      <div className="flex items-start justify-between gap-2">
        <div className="flex items-center gap-2.5 min-w-0">
          <UserAvatar user={user} size={34} />
          <div className="min-w-0">
            <p className="text-[13.5px] font-semibold text-primary truncate">
              {user.display_name || user.username}
            </p>
            <p className="text-[12px] text-tertiary truncate">@{user.username} · {user.email}</p>
            {!user.is_approved && user.is_active && (
              <button
                onClick={onApprove}
                disabled={busy}
                className="micro mt-1 inline-flex items-center px-2 py-0.5 rounded-full bg-success/15 text-success text-[10.5px] font-semibold uppercase tracking-wider disabled:opacity-50"
              >
                Approve
              </button>
            )}
            {!user.is_active && (
              <span className="mt-1 block text-[10.5px] font-semibold uppercase tracking-wider text-danger">
                Disabled
              </span>
            )}
          </div>
        </div>
        <div className="flex items-center gap-0.5 shrink-0">
          <button
            type="button"
            onClick={onEdit}
            aria-label={`Edit ${user.username}`}
            title="Edit account"
            data-row-edit={user.id}
            className="micro w-8 h-8 grid place-items-center rounded-lg text-tertiary hover:text-primary hover:bg-white/5"
          >
            <Pencil size={14} strokeWidth={1.75} />
          </button>
          <UserRowMenu
            user={user}
            onApprove={onApprove}
            onEdit={onEdit}
            onResetPassword={onResetPassword}
            onResetLink={onResetLink}
            onDisconnect={onDisconnect}
            onToggleActive={onToggleActive}
            onDelete={onDelete}
          />
        </div>
      </div>

      <div className="mt-3 grid grid-cols-2 gap-2 min-w-0">
        <div className="min-w-0">
          <p className="text-[10.5px] font-semibold uppercase tracking-wider text-tertiary">Groups</p>
          <p className="text-[12px] text-secondary truncate mt-0.5">{groups.join(", ") || "—"}</p>
        </div>
        <div className="min-w-0">
          <p className="text-[10.5px] font-semibold uppercase tracking-wider text-tertiary">Last login</p>
          <p className="text-[12px] text-secondary tnum mt-0.5">{formatDate(user.last_login_at)}</p>
        </div>
      </div>

      <div className="mt-3">
        <div className="h-1.5 rounded-full bg-[var(--tabular-nums-bg)] overflow-hidden mb-1.5">
          <div
            className="h-full w-full rounded-full origin-left bg-accent"
            style={{ transform: `scaleX(${fraction})` }}
          />
        </div>
        <p className="text-[11.5px] text-secondary tnum">{quota}</p>
      </div>
    </div>
  );
}
