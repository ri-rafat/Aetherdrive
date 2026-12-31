// One desktop row of the Accounts table (Phase 8C-1): combined User cell
// (avatar + bold display name + @username · email), group chips, compact
// quota bar with "0 B / 5 GB" or "Unlimited", last login date, always-visible
// Edit pencil + portaled ••• menu.
import { Pencil } from "lucide-react";
import type { User } from "../../api/types";
import { formatBytes, formatDate } from "../../lib/format";
import UserAvatar from "../../components/UserAvatar";
import UserRowMenu from "./UserRowMenu";

interface UserRowProps {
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

function quotaTone(user: User): string {
  if (user.quota_bytes < 0) return "bg-accent/50";
  if (user.quota_bytes === 0) return "bg-[var(--tabular-nums-bg)]";
  const pct = user.used_bytes / user.quota_bytes;
  if (pct >= 0.9) return "bg-danger";
  if (pct >= 0.7) return "bg-warning";
  return "bg-accent";
}

function quotaLabel(user: User): string {
  if (user.quota_bytes < 0) return "Unlimited";
  return `${formatBytes(user.used_bytes)} / ${formatBytes(user.quota_bytes)}`;
}

export default function UserRow({
  user, busy, onApprove, onEdit, onResetPassword, onResetLink, onDisconnect, onToggleActive, onDelete,
}: UserRowProps) {
  const groups = user.groups ?? [];
  const fraction =
    user.quota_bytes < 0 ? 1 : Math.min(user.used_bytes / Math.max(user.quota_bytes, 1), 1);

  return (
    <tr
      className="group border-b border-subtle last:border-b-0 hover:bg-white/[0.02] transition-colors"
      data-user-row={user.id}
    >
      <td className="px-4 py-3 min-w-0">
        <div className="flex items-center gap-3 min-w-0">
          <UserAvatar user={user} size={34} />
          <div className="min-w-0 flex-1">
            <p className="text-[13.5px] font-semibold text-primary flex items-center gap-2 min-w-0">
              <span className="truncate">{user.display_name || user.username}</span>
              {!user.is_approved && user.is_active && (
                <button
                  onClick={onApprove}
                  disabled={busy}
                  className="micro shrink-0 inline-flex items-center px-2 py-0.5 rounded-full bg-success/15 text-success text-[10.5px] font-semibold uppercase tracking-wider hover:bg-success/25 disabled:opacity-50"
                >
                  Approve
                </button>
              )}
              {!user.is_active && (
                <span className="shrink-0 text-[10.5px] font-semibold uppercase tracking-wider text-danger">
                  Disabled
                </span>
              )}
            </p>
            <p className="text-[12px] text-tertiary truncate mt-0.5">
              @{user.username} · {user.email}
            </p>
          </div>
        </div>
      </td>

      <td className="px-3 py-3">
        <div className="flex flex-wrap items-center gap-1 min-w-0">
          {groups.slice(0, 2).map((g) => (
            <span
              key={g}
              className="inline-flex max-w-full px-2 py-0.5 rounded-full bg-[var(--tabular-nums-bg)] text-secondary text-[11px] font-medium"
            >
              <span className="truncate">{g}</span>
            </span>
          ))}
          {groups.length === 0 && <span className="text-[11px] text-tertiary">—</span>}
          {groups.length > 2 && (
            <span className="text-[11px] text-tertiary">+{groups.length - 2}</span>
          )}
        </div>
      </td>

      <td className="px-3 py-3">
        <div className="h-1.5 rounded-full bg-[var(--tabular-nums-bg)] overflow-hidden mb-1.5">
          <div
            className={`h-full w-full rounded-full origin-left transition-transform duration-300 ease-out ${quotaTone(user)}`}
            style={{ transform: `scaleX(${fraction})` }}
          />
        </div>
        <p className="text-[11.5px] text-secondary tnum truncate">{quotaLabel(user)}</p>
      </td>

      <td className="px-3 py-3 text-[12px] text-secondary tnum whitespace-nowrap">
        {formatDate(user.last_login_at)}
      </td>

      <td className="px-3 py-3">
        <div className="flex items-center justify-end gap-1">
          <button
            type="button"
            onClick={onEdit}
            aria-label={`Edit ${user.username}`}
            title="Edit account"
            data-row-edit={user.id}
            className="micro w-8 h-8 grid place-items-center rounded-lg text-tertiary hover:text-primary hover:bg-white/5 transition-colors"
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
      </td>
    </tr>
  );
}
