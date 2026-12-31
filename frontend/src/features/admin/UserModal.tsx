// Modal for creating/editing a user or resetting a password (Phase 4B →
// Phase 10 responsive overhaul): side-by-side Display Name/Role grid,
// segmented quota presets (UserModalQuota), check-pill group picker
// (UserModalGroups) and a sticky modal footer for the primary actions.
import { useState, type FormEvent } from "react";
import Modal from "../../components/Modal";
import { Button, Field, PasswordInput, Select, TextInput } from "../../components/controls";
import * as adminApi from "../../api/admin";
import { ApiError } from "../../api/client";
import type { GroupRow, User } from "../../api/types";
import UserModalQuota, { splitQuota } from "./UserModalQuota";
import UserModalGroups from "./UserModalGroups";

export type UserModalState =
  | { mode: "create" }
  | { mode: "edit"; user: User }
  | { mode: "reset"; user: User };

interface UserModalProps {
  state: UserModalState;
  groups: GroupRow[];
  onClose: () => void;
  onDone: () => void;
}

export default function UserModal({ state, groups, onClose, onDone }: UserModalProps) {
  const editing = state.mode === "edit" ? state.user : null;
  const resetting = state.mode === "reset" ? state.user : null;

  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState(editing?.display_name ?? "");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [role, setRole] = useState<"admin" | "user">(editing?.role ?? "user");
  const initial = splitQuota(editing?.quota_bytes ?? 5 * 1024 ** 3);
  const [quotaValue, setQuotaValue] = useState(initial.value);
  const [quotaUnit, setQuotaUnit] = useState(initial.unit);
  const [groupIds, setGroupIds] = useState<string[]>(
    editing?.groups ? groups.filter((g) => editing.groups.includes(g.name)).map((g) => g.id) : [],
  );
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  function quotaBytes(): number {
    const unit = [
      { label: "MB", factor: 1024 ** 2 },
      { label: "GB", factor: 1024 ** 3 },
      { label: "TB", factor: 1024 ** 4 },
      { label: "Unlimited", factor: 0 },
    ].find((u) => u.label === quotaUnit);
    if (!unit || unit.factor === 0) return -1;
    const n = Number(quotaValue);
    if (!Number.isFinite(n) || n <= 0) return -2; // invalid sentinel
    return Math.round(n * unit.factor);
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);

    if (resetting) {
      if (password.length < 8) return setError("Password must be at least 8 characters.");
      if (password !== confirm) return setError("Passwords do not match.");
      setBusy(true);
      try {
        await adminApi.resetPassword(resetting.id, password);
        onDone();
      } catch (err) {
        setError(err instanceof ApiError ? err.message : "Reset failed");
        setBusy(false);
      }
      return;
    }

    const quota = quotaBytes();
    if (quota === -2) return setError("Quota must be a positive number, or Unlimited.");

    setBusy(true);
    try {
      if (state.mode === "create") {
        await adminApi.createUser({
          username,
          email,
          display_name: displayName || undefined,
          password,
          role,
          quota_bytes: quota,
          group_ids: groupIds,
        });
      } else if (editing) {
        await adminApi.updateUser(editing.id, {
          display_name: displayName,
          role,
          quota_bytes: quota,
          group_ids: groupIds,
        });
      }
      onDone();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Save failed");
      setBusy(false);
    }
  }

  const title =
    state.mode === "create"
      ? "New account"
      : state.mode === "reset"
        ? `Reset Password — ${resetting?.username}`
        : `Edit account — ${editing?.username}`;

  const submitLabel =
    state.mode === "create"
      ? "Create Account"
      : state.mode === "reset"
        ? "Reset Password"
        : "Save Changes";

  return (
    <Modal
      size="md"
      title={title}
      subtitle={
        state.mode === "create"
          ? "Created accounts are active and approved immediately."
          : state.mode === "reset"
            ? "The user's existing sessions will be signed out."
            : "Changes apply immediately; disabling signs the user out everywhere."
      }
      onClose={onClose}
      footer={
        <>
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="user-modal-form" busy={busy}>
            {submitLabel}
          </Button>
        </>
      }
    >
      <form id="user-modal-form" onSubmit={onSubmit} className="space-y-4">
        {error && (
          <div className="rounded-lg bg-danger/10 border border-danger/20 px-3 py-2 text-[12.5px] text-danger">
            {error}
          </div>
        )}

        {state.mode === "create" && (
          <>
            <Field label="Username">
              <TextInput
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="ada"
                autoFocus
                required
                minLength={3}
                maxLength={32}
              />
            </Field>
            <Field label="Email">
              <TextInput
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="ada@example.com"
                required
              />
            </Field>
            <Field label="Password" hint="Minimum 8 characters">
              <PasswordInput
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                autoComplete="new-password"
                required
                minLength={8}
              />
            </Field>
          </>
        )}

        {resetting && (
          <>
            <Field label="New Password" hint="Minimum 8 characters">
              <PasswordInput
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                autoComplete="new-password"
                autoFocus
                required
                minLength={8}
              />
            </Field>
            <Field label="Confirm Password">
              <PasswordInput
                value={confirm}
                onChange={(e) => setConfirm(e.target.value)}
                placeholder="••••••••"
                autoComplete="new-password"
                required
                minLength={8}
              />
            </Field>
          </>
        )}

        {state.mode !== "reset" && (
          <>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
              <Field label="Display Name">
                <TextInput
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                  placeholder="Ada Lovelace"
                  maxLength={64}
                />
              </Field>
              <Field label="Role">
                <Select value={role} onChange={(e) => setRole(e.target.value as "admin" | "user")}>
                  <option value="user">User</option>
                  <option value="admin">Admin</option>
                </Select>
              </Field>
            </div>

            <UserModalQuota
              quotaValue={quotaValue}
              quotaUnit={quotaUnit}
              onValue={setQuotaValue}
              onUnit={setQuotaUnit}
            />

            {groups.length > 0 && (
              <UserModalGroups
                groups={groups}
                selected={groupIds}
                onToggle={(id) =>
                  setGroupIds((prev) =>
                    prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id],
                  )
                }
              />
            )}
          </>
        )}
      </form>
    </Modal>
  );
}
