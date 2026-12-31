// Phase 11C: calm Trash retention notice for the Deleted files view.
// Hidden when the administrator sets trash_retention_days to 0 (Never).
import { useAuth } from "../../stores/auth";

export default function TrashRetentionNotice() {
  const { status } = useAuth();
  const days = status?.trash_retention_days ?? 30;
  if (days <= 0) return null;
  return (
    <div
      data-trash-retention-notice="true"
      className="mb-3 flex items-center gap-2 rounded-xl border border-[var(--border-subtle)] bg-[var(--accent-soft)] px-3.5 py-2.5 text-[12.5px] font-medium text-[var(--text-secondary)]"
    >
      Items in Trash are automatically deleted after {days} days.
    </div>
  );
}
