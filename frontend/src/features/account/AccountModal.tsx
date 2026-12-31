// Account Security modal: change own password (verifying the current one,
// optional "sign out other sessions") plus view/revoke active sessions.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Monitor, RotateCcw } from "lucide-react";
import Modal from "../../components/Modal";
import { Badge, Button, Field, PasswordInput, Toggle } from "../../components/controls";
import * as authApi from "../../api/auth";
import { ApiError } from "../../api/client";
import type { SessionView } from "../../api/types";
import { formatDateTime } from "../../lib/format";
import { authActions } from "../../stores/auth";

export default function AccountModal({ onClose }: { onClose: () => void }) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [revokeOthers, setRevokeOthers] = useState(false);
  const [pwError, setPwError] = useState<string | null>(null);
  const [pwBusy, setPwBusy] = useState(false);
  const [pwDone, setPwDone] = useState(false);

  const [sessions, setSessions] = useState<SessionView[] | null>(null);
  const [sessionError, setSessionError] = useState<string | null>(null);

  const loadSessions = useCallback(() => {
    authApi
      .listSessions()
      .then(({ sessions: s }) => {
        setSessions(s);
        setSessionError(null);
      })
      .catch((e: Error) => setSessionError(e.message));
  }, []);

  useEffect(loadSessions, [loadSessions]);

  async function onChangePassword(e: FormEvent) {
    e.preventDefault();
    setPwError(null);
    setPwDone(false);
    if (next.length < 8) return setPwError("New password must be at least 8 characters.");
    if (next !== confirm) return setPwError("New passwords do not match.");
    setPwBusy(true);
    try {
      await authApi.changePassword({
        current_password: current,
        new_password: next,
        revoke_other_sessions: revokeOthers,
      });
      setCurrent("");
      setNext("");
      setConfirm("");
      setPwDone(true);
      loadSessions();
      await authActions.refreshMe();
    } catch (err) {
      setPwError(err instanceof ApiError ? err.message : "Password change failed");
    } finally {
      setPwBusy(false);
    }
  }

  async function revoke(id: string) {
    setSessionError(null);
    try {
      await authApi.revokeSession(id);
      loadSessions();
    } catch (err) {
      setSessionError(err instanceof ApiError ? err.message : "Revoke failed");
    }
  }

  return (
    <Modal
      title="Account Security"
      subtitle="Password and active sessions for this account"
      onClose={onClose}
      size="lg"
      footer={
        <Button type="button" variant="secondary" onClick={onClose}>
          Close
        </Button>
      }
    >
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {/* --- change password ------------------------------------------- */}
        <form onSubmit={onChangePassword} className="space-y-3">
          <h3 className="text-[11px] uppercase tracking-wider text-tertiary">Change Password</h3>
          {pwError && (
            <div className="rounded-md bg-danger/10 border border-danger/20 px-3 py-2 text-[12px] text-danger">
              {pwError}
            </div>
          )}
          {pwDone && (
            <div className="rounded-md bg-success/10 border border-success/20 px-3 py-2 text-[12px] text-success">
              Password updated.
            </div>
          )}
          <Field label="Current Password">
            <PasswordInput
              value={current}
              onChange={(e) => setCurrent(e.target.value)}
              autoComplete="current-password"
              required
            />
          </Field>
          <Field label="New Password" hint="Minimum 8 characters">
            <PasswordInput
              value={next}
              onChange={(e) => setNext(e.target.value)}
              autoComplete="new-password"
              required
              minLength={8}
            />
          </Field>
          <Field label="Confirm New Password">
            <PasswordInput
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              autoComplete="new-password"
              required
              minLength={8}
            />
          </Field>
          <label className="flex items-center justify-between gap-3 py-1">
            <span className="text-[12px] text-secondary">
              Sign out all other sessions
            </span>
            <Toggle checked={revokeOthers} onChange={setRevokeOthers} label="Revoke other sessions" />
          </label>
          <Button type="submit" busy={pwBusy} className="w-full">
            Update Password
          </Button>
        </form>

        {/* --- active sessions -------------------------------------------- */}
        <div className="space-y-2.5">
          <h3 className="text-[11px] uppercase tracking-wider text-tertiary">Active Sessions</h3>
          {sessionError && (
            <div className="rounded-md bg-danger/10 border border-danger/20 px-3 py-2 text-[12px] text-danger">
              {sessionError}
            </div>
          )}
          {sessions === null ? (
            <p className="text-[12px] text-secondary animate-pulse">Loading sessions…</p>
          ) : sessions.length === 0 ? (
            <p className="text-[12px] text-tertiary">No active sessions found.</p>
          ) : (
            <ul className="space-y-2">
              {sessions.map((s) => (
                <li
                  key={s.id}
                  className="hairline rounded-lg bg-canvas/40 px-3 py-2.5 flex items-start gap-2.5"
                >
                  <Monitor size={15} strokeWidth={1.75} className="text-tertiary mt-0.5 shrink-0" />
                  <div className="min-w-0 flex-1">
                    <p className="text-[12px] truncate" title={s.user_agent || "Unknown device"}>
                      {s.user_agent || "Unknown device"}
                    </p>
                    <p className="text-[11px] text-tertiary tnum mt-0.5">
                      {s.ip_address || "—"} · {formatDateTime(s.created_at)} · expires{" "}
                      {formatDateTime(s.expires_at)}
                    </p>
                  </div>
                  {s.current ? (
                    <Badge tone="success">This device</Badge>
                  ) : (
                    <button
                      onClick={() => revoke(s.id)}
                      aria-label="Revoke session"
                      className="micro w-7 h-7 grid place-items-center rounded-lg text-tertiary hover:text-danger hover:bg-danger/10 shrink-0"
                    >
                      <RotateCcw size={13} strokeWidth={1.75} />
                    </button>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </Modal>
  );
}
