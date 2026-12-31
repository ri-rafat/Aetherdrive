// Accounts hub (Phase 8C-1): full-width command layout — a sleek top filter
// & groups toolbar above the complete accounts table. No left sidebar, no
// horizontal scrollbar; Edit pencil + ••• stay always visible.
import { useCallback, useEffect, useState } from "react";
import * as adminApi from "../../api/admin";
import { ApiError } from "../../api/client";
import type { GroupRow, User } from "../../api/types";
import { ConfirmModal } from "../../components/Modal";
import { toast } from "../../components/Toast";
import UserModal, { type UserModalState } from "./UserModal";
import UsersTable from "./UsersTable";
import AccountsToolbar, { type FilterCounts, type StatusFilter } from "./AccountsToolbar";
import ResetLinkModal from "./ResetLinkModal";

const PAGE_SIZE = 20;

export default function AccountsHub() {
  const [status, setStatus] = useState<StatusFilter>("all");
  const [groupId, setGroupId] = useState("");
  const [query, setQuery] = useState("");
  const [debounced, setDebounced] = useState("");
  const [offset, setOffset] = useState(0);

  const [users, setUsers] = useState<User[]>([]);
  const [total, setTotal] = useState(0);
  const [groups, setGroups] = useState<GroupRow[]>([]);
  const [counts, setCounts] = useState<FilterCounts>({
    all: 0, admins: 0, pending: 0, recently_active: 0, disabled: 0,
  });
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);

  const [modal, setModal] = useState<UserModalState | null>(null);
  const [deleting, setDeleting] = useState<User | null>(null);
  const [deletingGroup, setDeletingGroup] = useState<GroupRow | null>(null);
  const [resetLink, setResetLink] = useState<{ user: User; url: string; expiresAt: string } | null>(null);

  useEffect(() => {
    const id = setTimeout(() => {
      setDebounced(query);
      setOffset(0);
    }, 250);
    return () => clearTimeout(id);
  }, [query]);

  const loadGroups = useCallback(async () => {
    try {
      const { groups: gs } = await adminApi.listGroups();
      setGroups(gs);
    } catch { /* keep last known groups */ }
  }, []);

  const loadCounts = useCallback(async () => {
    const filters: StatusFilter[] = ["all", "admins", "pending", "recently_active", "disabled"];
    const results = await Promise.all(
      filters.map((f) => adminApi.listUsers({ status: f, limit: 1 }).catch(() => null)),
    );
    setCounts({
      all: results[0]?.total ?? 0,
      admins: results[1]?.total ?? 0,
      pending: results[2]?.total ?? 0,
      recently_active: results[3]?.total ?? 0,
      disabled: results[4]?.total ?? 0,
    });
  }, []);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const list = await adminApi.listUsers({
        status, q: debounced, group_id: groupId || undefined, limit: PAGE_SIZE, offset,
      });
      setUsers(list.users);
      setTotal(list.total);
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Failed to load accounts", "error");
    } finally {
      setLoading(false);
    }
  }, [status, debounced, groupId, offset]);

  useEffect(() => { void load(); }, [load]);
  useEffect(() => { void loadGroups(); void loadCounts(); }, [loadGroups, loadCounts]);

  async function mutate(fn: () => Promise<unknown>, doneMsg?: string) {
    setBusy(true);
    try {
      await fn();
      await Promise.all([load(), loadGroups(), loadCounts()]);
      if (doneMsg) toast(doneMsg);
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Action failed", "error");
    } finally {
      setBusy(false);
    }
  }

  async function createResetLink(u: User) {
    setBusy(true);
    try {
      const res = await adminApi.createResetLink(u.id);
      setResetLink({ user: u, url: window.location.origin + res.reset_path, expiresAt: res.expires_at });
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Could not create a reset link", "error");
    } finally {
      setBusy(false);
    }
  }

  const pageStart = total === 0 ? 0 : offset + 1;
  const pageEnd = Math.min(offset + PAGE_SIZE, total);

  return (
    <div className="w-full space-y-4" data-accounts-hub="true">
      <AccountsToolbar
        status={status}
        onStatus={(s) => { setStatus(s); setGroupId(""); setOffset(0); }}
        query={query}
        onQuery={setQuery}
        counts={counts}
        groups={groups}
        groupId={groupId}
        onGroup={(id) => { setGroupId(id); setOffset(0); }}
        onNewAccount={() => setModal({ mode: "create" })}
        onCreateGroup={async (name) => {
          try {
            await adminApi.createGroup(name);
            await Promise.all([loadGroups(), loadCounts()]);
            toast(`Group "${name}" created`);
            return true;
          } catch (e) {
            toast(e instanceof ApiError ? e.message : "Group creation failed", "error");
            return false;
          }
        }}
        onDeleteGroup={(g) => setDeletingGroup(g)}
      />

      <UsersTable
        users={users}
        total={total}
        offset={offset}
        pageSize={PAGE_SIZE}
        loading={loading}
        busy={busy}
        pageStart={pageStart}
        pageEnd={pageEnd}
        onOffset={setOffset}
        onEdit={(u) => setModal({ mode: "edit", user: u })}
        onReset={(u) => setModal({ mode: "reset", user: u })}
        onResetLink={(u) => void createResetLink(u)}
        onApprove={(u) => mutate(() => adminApi.updateUser(u.id, { is_approved: true }), "Account approved")}
        onDisconnect={(u) =>
          mutate(
            () => adminApi.disconnectUser(u.id),
            `Disconnected all devices for ${u.display_name || u.username}`,
          )
        }
        onToggleActive={(u) =>
          mutate(
            () => adminApi.updateUser(u.id, { is_active: !u.is_active }),
            u.is_active ? "Account disabled" : "Account enabled",
          )
        }
        onDelete={(u) => setDeleting(u)}
      />

      {modal && (
        <UserModal
          state={modal}
          groups={groups}
          onClose={() => setModal(null)}
          onDone={() => {
            setModal(null);
            void Promise.all([load(), loadGroups(), loadCounts()]);
          }}
        />
      )}

      {resetLink && (
        <ResetLinkModal
          user={resetLink.user}
          url={resetLink.url}
          expiresAt={resetLink.expiresAt}
          onClose={() => setResetLink(null)}
        />
      )}

      {deleting && (
        <ConfirmModal
          title={`Delete ${deleting.display_name || deleting.username}?`}
          message="This permanently removes the account, its sessions, group memberships, and its storage directory. This cannot be undone."
          confirmLabel="Delete Account"
          danger
          busy={busy}
          onClose={() => setDeleting(null)}
          onConfirm={() =>
            mutate(() => adminApi.deleteUser(deleting.id), "Account deleted")
              .then(() => setDeleting(null))
          }
        />
      )}

      {deletingGroup && (
        <ConfirmModal
          title={`Delete group "${deletingGroup.name}"?`}
          message="Members are kept — they simply lose this group. This cannot be undone."
          confirmLabel="Delete Group"
          danger
          busy={busy}
          onClose={() => setDeletingGroup(null)}
          onConfirm={() =>
            mutate(() => adminApi.deleteGroup(deletingGroup.id), "Group deleted")
              .then(() => setDeletingGroup(null))
          }
        />
      )}
    </div>
  );
}
