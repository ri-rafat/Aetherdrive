// Full-width accounts table (Phase 8C-1): combined User column (avatar +
// bold display name + @username · email), Groups, Storage Quota, Last login,
// always-visible Edit pencil + ••• menu. md+ uses a fixed-layout table with
// ZERO horizontal scroll; < md stacks into tidy user cards.
import { ChevronLeft, ChevronRight } from "lucide-react";
import type { User } from "../../api/types";
import { Button } from "../../components/controls";
import UserRow from "./UserRow";
import UserCard from "./UserCard";

interface UsersTableProps {
  users: User[];
  total: number;
  offset: number;
  pageSize: number;
  loading: boolean;
  busy: boolean;
  pageStart: number;
  pageEnd: number;
  onOffset: (fn: (o: number) => number) => void;
  onEdit: (u: User) => void;
  onReset: (u: User) => void;
  onResetLink: (u: User) => void;
  onApprove: (u: User) => void;
  onDisconnect: (u: User) => void;
  onToggleActive: (u: User) => void;
  onDelete: (u: User) => void;
}

export default function UsersTable(props: UsersTableProps) {
  const { users, total, loading, busy, pageStart, pageEnd, onOffset } = props;
  const handlers = (user: User) => ({
    busy,
    onApprove: () => props.onApprove(user),
    onEdit: () => props.onEdit(user),
    onResetPassword: () => props.onReset(user),
    onResetLink: () => props.onResetLink(user),
    onDisconnect: () => props.onDisconnect(user),
    onToggleActive: () => props.onToggleActive(user),
    onDelete: () => props.onDelete(user),
  });

  return (
    <div className="space-y-3">
      {/* Desktop table (md+) — fixed layout, zero horizontal scrollbar */}
      <div
        data-users-table-wrap="true"
        className="hidden md:block card rounded-2xl overflow-hidden"
      >
        <table className="w-full table-fixed text-left border-collapse">
          <colgroup>
            <col />
            <col className="w-[150px]" />
            <col className="w-[170px]" />
            <col className="w-[120px]" />
            <col className="w-[88px]" />
          </colgroup>
          <thead>
            <tr className="text-[11.5px] uppercase tracking-[0.12em] text-tertiary border-b border-subtle">
              <th className="font-semibold px-4 py-3">User</th>
              <th className="font-semibold px-3 py-3">Groups</th>
              <th className="font-semibold px-3 py-3">Storage quota</th>
              <th className="font-semibold px-3 py-3">Last login</th>
              <th className="px-3 py-3" />
            </tr>
          </thead>
          <tbody className={loading ? "opacity-50 transition-opacity" : "transition-opacity"}>
            {users.map((user) => (
              <UserRow key={user.id} user={user} {...handlers(user)} />
            ))}
            {!loading && users.length === 0 && (
              <tr>
                <td colSpan={5} className="px-4 py-10 text-center text-[13px] text-tertiary">
                  No accounts match this view.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {/* Mobile cards (< md) */}
      <div data-users-cards="true" className="md:hidden space-y-2.5">
        {users.map((user) => (
          <UserCard key={user.id} user={user} {...handlers(user)} />
        ))}
        {!loading && users.length === 0 && (
          <p className="px-4 py-8 text-center text-[13px] text-tertiary">
            No accounts match this view.
          </p>
        )}
      </div>

      <div className="flex items-center justify-between">
        <p className="text-[11px] text-tertiary tnum">
          {pageStart}–{pageEnd} of {total}
        </p>
        <div className="flex gap-1.5">
          <Button
            variant="secondary"
            disabled={props.offset === 0}
            onClick={() => onOffset((o) => Math.max(0, o - props.pageSize))}
          >
            <ChevronLeft size={14} strokeWidth={1.75} />
            Prev
          </Button>
          <Button
            variant="secondary"
            disabled={pageEnd >= total}
            onClick={() => onOffset((o) => o + props.pageSize)}
          >
            Next
            <ChevronRight size={14} strokeWidth={1.75} />
          </Button>
        </div>
      </div>
    </div>
  );
}
