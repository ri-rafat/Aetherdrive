// Personal > Security & sessions (Phase 8B human-crafted redesign):
// two spacious macOS/Linear-grade surfaces — Change password (PATCH
// /auth/password) and Active sessions (GET/DELETE /auth/sessions).
// Generous 24px padding, 44px high-contrast inputs, zero clipped headings.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Monitor, RotateCcw, Smartphone, Terminal } from "lucide-react";
import * as authApi from "../../api/auth";
import { ApiError } from "../../api/client";
import type { SessionView } from "../../api/types";
import { Badge, Button, Field, PasswordInput, Toggle } from "../../components/controls";
import { formatDateTime } from "../../lib/format";
import { authActions, useAuth } from "../../stores/auth";
import { parseUserAgent } from "../../utils/parseUA";
import PasswordRequirements, { firstPasswordError } from "../../components/PasswordRequirements";
import RecoveryCodeCard from "./RecoveryCodeCard";
import TwoFactorCard from "./TwoFactorCard";
import AppPasswordsCard from "./AppPasswordsCard";

const DEVICE_ICON = { desktop: Monitor, mobile: Smartphone, cli: Terminal } as const;
const SURFACE =
  "rounded-2xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-5 space-y-4";

export default function SecuritySettings() {
  const { status } = useAuth();
  const policy = status?.policy;
  const pwMin = policy?.password_min_len ?? 8;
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
      .then(({ sessions: s }) => { setSessions(s); setSessionError(null); })
      .catch((e: Error) => setSessionError(e.message));
  }, []);
  useEffect(loadSessions, [loadSessions]);

  const onChangePassword = async (e: FormEvent) => {
    e.preventDefault();
    setPwError(null);
    setPwDone(false);
    const pwErr = firstPasswordError(policy, next);
    if (pwErr) { setPwError(pwErr); return; }
    if (next !== confirm) { setPwError("New passwords do not match."); return; }
    setPwBusy(true);
    try {
      await authApi.changePassword({
        current_password: current, new_password: next, revoke_other_sessions: revokeOthers,
      });
      setCurrent(""); setNext(""); setConfirm("");
      setPwDone(true);
      loadSessions();
      await authActions.refreshMe();
    } catch (err) {
      setPwError(err instanceof ApiError ? err.message : "Password change failed");
    } finally {
      setPwBusy(false);
    }
  };

  const revoke = async (id: string) => {
    setSessionError(null);
    try {
      await authApi.revokeSession(id);
      loadSessions();
    } catch (err) {
      setSessionError(err instanceof ApiError ? err.message : "Revoke failed");
    }
  };

  const inputCls = "!text-[13.5px] !border-[var(--border-strong)]";

  return (
    <div className="grid grid-cols-1 xl:grid-cols-12 gap-4 w-full" data-settings-grid="security">
      {/* ── Change password ── */}
      <section
        className={`xl:col-span-6 ${SURFACE}`}
        data-settings-section="true"
        data-settings-group="true"
        data-security-card="password"
      >
        <header className="space-y-0.5">
          <h2 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)]">
            Change password
          </h2>
          <p className="text-[12.5px] text-[var(--text-secondary)] leading-relaxed">
            Use at least {pwMin} characters. Changing your password can sign out other devices.
          </p>
        </header>

        <form onSubmit={onChangePassword} className="space-y-3">
          {pwError && (
            <div role="alert" className="rounded-xl border border-danger/25 bg-danger/10 px-3.5 py-2 text-[12.5px] font-medium text-danger">
              {pwError}
            </div>
          )}
          {pwDone && (
            <div role="status" className="rounded-xl border border-success/25 bg-success/10 px-3.5 py-2 text-[12.5px] font-medium text-success">
              Password updated.
            </div>
          )}
          <Field label="Current password">
            <PasswordInput
              value={current}
              onChange={(e) => setCurrent(e.target.value)}
              autoComplete="current-password"
              className={inputCls}
              required
            />
          </Field>
          <div className="space-y-2">
            <Field label="New password">
              <PasswordInput
                value={next}
                onChange={(e) => setNext(e.target.value)}
                autoComplete="new-password"
                className={inputCls}
                required
                minLength={pwMin}
                aria-label="New password"
              />
            </Field>
            <PasswordRequirements policy={policy} password={next} />
          </div>
          <Field label="Confirm new password">
            <PasswordInput
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              autoComplete="new-password"
              className={inputCls}
              required
              minLength={pwMin}
            />
          </Field>
          <label className="flex items-center justify-between gap-4 rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] px-3.5 py-2.5">
            <span className="text-[13px] font-medium text-[var(--text-primary)]">
              Sign out all other sessions
            </span>
            <Toggle checked={revokeOthers} onChange={setRevokeOthers} label="Revoke other sessions" />
          </label>
          <Button type="submit" busy={pwBusy} className="w-full">
            Update Password
          </Button>
        </form>
      </section>

      {/* ── Active sessions ── */}
      <section
        className={`xl:col-span-6 ${SURFACE}`}
        data-settings-section="true"
        data-settings-group="true"
        data-security-card="sessions"
      >
        <header className="space-y-0.5">
          <h2 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)]">
            Active sessions
          </h2>
          <p className="text-[12.5px] text-[var(--text-secondary)] leading-relaxed">
            Devices signed in to your account. Revoke any session you do not recognize.
          </p>
        </header>

        {sessionError && (
          <div role="alert" className="rounded-xl border border-danger/25 bg-danger/10 px-3.5 py-2 text-[12.5px] font-medium text-danger">
            {sessionError}
          </div>
        )}
        {sessions === null ? (
          <p className="text-[13px] text-[var(--text-secondary)] animate-pulse">Loading sessions…</p>
        ) : sessions.length === 0 ? (
          <p className="text-[13px] text-[var(--text-secondary)]">No active sessions found.</p>
        ) : (
          <ul className="space-y-2 max-h-[400px] overflow-y-auto pr-1">
            {sessions.map((s) => {
              const parsed = parseUserAgent(s.user_agent);
              const Icon = DEVICE_ICON[parsed.kind];
              return (
                <li
                  key={s.id}
                  data-session-item="true"
                  title={s.user_agent || "Unknown device"}
                  className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] px-3.5 py-2.5 flex items-center gap-3"
                >
                  <span className="w-8 h-8 rounded-lg bg-[var(--accent-soft)] text-[var(--accent)] grid place-items-center shrink-0">
                    <Icon size={15} strokeWidth={2} />
                  </span>
                  <div className="min-w-0 flex-1">
                    <p className="text-[13.5px] font-semibold text-[var(--text-primary)] truncate">
                      {parsed.title}
                    </p>
                    <p className="text-[12px] text-[var(--text-secondary)] tnum mt-0.5 truncate">
                      {s.ip_address || "—"} · {formatDateTime(s.created_at)}
                    </p>
                  </div>
                  {s.current ? (
                    <Badge tone="success">This device</Badge>
                  ) : (
                    <button
                      onClick={() => void revoke(s.id)}
                      aria-label="Revoke session"
                      title="Revoke session"
                      className="micro inline-flex items-center gap-1 h-7 px-2.5 rounded-lg border border-[var(--border-subtle)] text-[12px] font-semibold text-[var(--text-secondary)] hover:text-danger hover:border-danger/40 hover:bg-danger/10 shrink-0"
                    >
                      <RotateCcw size={12} strokeWidth={2.1} />
                      Revoke
                    </button>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </section>

      {/* ── Phase 11C: TOTP 2FA + revocable WebDAV app passwords ── */}
      <TwoFactorCard />
      <AppPasswordsCard />

      {/* ── Account recovery code (Phase 8C-2) ── */}
      <RecoveryCodeCard />
    </div>
  );
}
