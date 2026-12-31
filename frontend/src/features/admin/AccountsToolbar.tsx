// Full-width Accounts command toolbar (Phase 8C-1): replaces the cramped
// left filter sidebar with two tidy rows above the table — search + group
// filter + inline "+ New group" + "+ New account" on row 1, and a horizontal
// status pill bar with live counts on row 2.
import { useState } from "react";
import { Plus, Search, Trash2, Users as UsersIcon, X } from "lucide-react";
import type { GroupRow, UserStatusFilter } from "../../api/types";

export type StatusFilter = Extract<UserStatusFilter, "all" | "admins" | "pending" | "recently_active" | "disabled">;

export interface FilterCounts {
  all: number;
  admins: number;
  pending: number;
  recently_active: number;
  disabled: number;
}

export const STATUS_ITEMS: { id: StatusFilter; label: string }[] = [
  { id: "all", label: "All accounts" },
  { id: "admins", label: "Admins" },
  { id: "pending", label: "Pending" },
  { id: "recently_active", label: "Recently active" },
  { id: "disabled", label: "Disabled" },
];

interface Props {
  status: StatusFilter;
  onStatus: (s: StatusFilter) => void;
  query: string;
  onQuery: (q: string) => void;
  counts: FilterCounts;
  groups: GroupRow[];
  groupId: string; // "" = no group filter
  onGroup: (id: string) => void;
  onNewAccount: () => void;
  onCreateGroup: (name: string) => Promise<boolean>;
  onDeleteGroup: (g: GroupRow) => void;
}

export default function AccountsToolbar({
  status, onStatus, query, onQuery, counts, groups, groupId, onGroup,
  onNewAccount, onCreateGroup, onDeleteGroup,
}: Props) {
  const [creating, setCreating] = useState(false);
  const [groupName, setGroupName] = useState("");
  const [groupError, setGroupError] = useState<string | null>(null);

  const submitGroup = async () => {
    const name = groupName.trim();
    if (!name) return;
    setGroupError(null);
    const ok = await onCreateGroup(name);
    if (ok) {
      setGroupName("");
      setCreating(false);
    } else {
      setGroupError("Group name already exists or is invalid.");
    }
  };

  const selectedGroup = groups.find((g) => g.id === groupId) ?? null;

  return (
    <div
      className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[0_1px_2px_rgba(15,23,42,0.04)] p-4 space-y-3"
      data-accounts-filters="true"
    >
      {/* Row 1 — Command header */}
      <div className="flex flex-col lg:flex-row lg:items-center gap-2.5">
        <div className="flex flex-1 flex-wrap items-center gap-2 min-w-0">
          <div className="relative flex-1 min-w-[180px] max-w-[280px]">
            <Search size={14} strokeWidth={1.75} className="absolute left-3 top-1/2 -translate-y-1/2 text-tertiary" />
            <input
              value={query}
              onChange={(e) => onQuery(e.target.value)}
              placeholder="Search accounts..."
              aria-label="Search accounts"
              data-accounts-search="true"
              className="w-full h-10 pl-8 pr-8 rounded-xl hairline bg-[var(--canvas-bg)] text-[13px] placeholder:text-tertiary outline-none focus:border-accent transition-colors"
            />
            {query && (
              <button
                type="button"
                aria-label="Clear search"
                onClick={() => onQuery("")}
                className="micro absolute right-2.5 top-1/2 -translate-y-1/2 text-tertiary hover:text-primary"
              >
                <X size={13} strokeWidth={1.75} />
              </button>
            )}
          </div>

          <div className="flex items-center gap-1.5 min-w-0" data-groups-pane="true">
            <UsersIcon size={15} strokeWidth={1.75} className="text-tertiary shrink-0" />
            <select
              aria-label="Filter by group"
              data-group-select="true"
              value={groupId}
              onChange={(e) => onGroup(e.target.value)}
              className="h-10 px-3 rounded-xl hairline bg-[var(--canvas-bg)] text-[13px] text-primary outline-none focus:border-accent max-w-[170px] cursor-pointer"
            >
              <option value="">All groups</option>
              {groups.map((g) => (
                <option key={g.id} value={g.id}>
                  {g.name} ({g.member_count})
                </option>
              ))}
            </select>
            <button
              type="button"
              data-create-group="true"
              aria-label="Create group"
              onClick={() => setCreating((c) => !c)}
              className="micro h-10 px-3 inline-flex items-center gap-1.5 rounded-xl hairline text-[13px] font-semibold text-secondary hover:text-primary hover:bg-white/5 whitespace-nowrap"
            >
              <Plus size={14} strokeWidth={2} />
              New group
            </button>
            {selectedGroup && selectedGroup.name.toLowerCase() !== "users" && (
              <button
                type="button"
                aria-label={`Delete group ${selectedGroup.name}`}
                title={`Delete group ${selectedGroup.name}`}
                onClick={() => onDeleteGroup(selectedGroup)}
                className="micro w-9 h-9 grid place-items-center rounded-xl hairline text-tertiary hover:text-danger shrink-0"
              >
                <Trash2 size={14} strokeWidth={1.75} />
              </button>
            )}
          </div>
        </div>

        <button
          type="button"
          onClick={onNewAccount}
          data-new-account="true"
          className="micro h-10 px-4 shrink-0 inline-flex items-center justify-center gap-1.5 rounded-xl bg-accent text-[var(--accent-fg)] text-[13px] font-semibold hover:opacity-90 self-start lg:self-auto"
        >
          <Plus size={15} strokeWidth={2} />
          New account
        </button>
      </div>

      {creating && (
        <div className="flex flex-wrap items-center gap-2">
          <input
            value={groupName}
            onChange={(e) => setGroupName(e.target.value)}
            onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); void submitGroup(); } }}
            placeholder="Group name…"
            aria-label="New group name"
            autoFocus
            className="h-9 px-3 rounded-lg hairline bg-[var(--canvas-bg)] text-[13px] outline-none focus:border-accent w-48"
          />
          <button
            type="button"
            onClick={() => void submitGroup()}
            className="micro h-9 px-3.5 rounded-lg bg-accent text-[var(--accent-fg)] text-[12.5px] font-semibold"
          >
            Create
          </button>
          <button
            type="button"
            onClick={() => { setCreating(false); setGroupError(null); }}
            className="micro h-9 px-3 rounded-lg hairline text-[12.5px] text-secondary"
          >
            Cancel
          </button>
          {groupError && <p className="text-[12px] text-danger">{groupError}</p>}
        </div>
      )}

      {/* Row 2 — Status filter pills with live counts */}
      <div className="flex flex-wrap items-center gap-1.5" role="tablist" aria-label="Account filters">
        {STATUS_ITEMS.map((it) => {
          const active = status === it.id && groupId === "";
          return (
            <button
              key={it.id}
              type="button"
              role="tab"
              aria-selected={active}
              aria-current={active ? "true" : undefined}
              data-filter={it.id}
              onClick={() => onStatus(it.id)}
              className={`micro inline-flex items-center gap-1.5 h-8 px-3 rounded-full text-[12.5px] font-semibold whitespace-nowrap ${
                active
                  ? "bg-accent text-[var(--accent-fg)]"
                  : "hairline bg-[var(--canvas-bg)] text-secondary hover:text-primary"
              }`}
            >
              {it.label}
              <span
                className={`tnum text-[11px] px-1.5 py-0.5 rounded-full ${
                  active ? "bg-white/20" : "bg-[var(--tabular-nums-bg)]"
                }`}
              >
                {counts[it.id]}
              </span>
            </button>
          );
        })}
      </div>
    </div>
  );
}
