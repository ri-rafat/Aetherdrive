// Admin 1-time reset link page (Phase 8C-2), reached at SPA route
// /reset/{token}. The user chooses a new password (live policy checklist);
// the 15-minute token is single-use and the server revokes all sessions.
import { useState, type FormEvent } from "react";
import AuthLayout from "./AuthLayout";
import { ApiError } from "../../api/client";
import * as authApi from "../../api/auth";
import PasswordRequirements, { firstPasswordError } from "../../components/PasswordRequirements";
import type { PublicPolicy } from "../../api/types";

interface ResetLinkPageProps {
  token: string;
  siteName: string;
  policy?: PublicPolicy;
}

const INPUT = "auth-input !h-10 !pl-3.5 !pr-3.5 !rounded-lg !text-[14px]";

function backToSignIn() {
  window.history.replaceState(null, "", "/");
  window.location.reload();
}

export default function ResetLinkPage({ token, siteName, policy }: ResetLinkPageProps) {
  const [newPassword, setNewPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState(false);
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    const pwErr = firstPasswordError(policy, newPassword);
    if (pwErr) { setError(pwErr); return; }
    if (newPassword !== confirm) { setError("Passwords do not match."); return; }
    setBusy(true);
    try {
      await authApi.resetPassword({ token, new_password: newPassword });
      setDone(true);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Password reset failed.");
    } finally { setBusy(false); }
  }

  return (
    <AuthLayout
      title="Choose a new password"
      subtitle="This 1-time reset link expires 15 minutes after it was created."
      brand={siteName}
      footer={
        <button type="button" onClick={backToSignIn} className="text-[13px] font-semibold text-[var(--accent-primary)] hover:underline">
          ← Go to sign in
        </button>
      }
    >
      <div data-reset-link-page="true" className="space-y-2.5">
        {done ? (
          <div className="space-y-3">
            <div role="status" className="rounded-xl border border-success/25 bg-success/10 px-3.5 py-3 text-[13px] font-medium text-success">
              Password updated. All previous sessions were signed out.
            </div>
            <button type="button" onClick={backToSignIn} className="auth-btn-primary h-11 rounded-xl text-[14.5px] font-semibold">
              Sign in with your new password
            </button>
          </div>
        ) : (
          <form onSubmit={onSubmit} className="space-y-2.5">
            {error && (
              <div role="alert" className="auth-error">
                {error}
              </div>
            )}
            <div>
              <label className="auth-label" htmlFor="rl-new">New password</label>
              <input id="rl-new" className={INPUT} type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} autoComplete="new-password" autoFocus required />
            </div>
            {newPassword.length > 0 && <PasswordRequirements policy={policy} password={newPassword} />}
            <div>
              <label className="auth-label" htmlFor="rl-confirm">Confirm new password</label>
              <input id="rl-confirm" className={INPUT} type="password" value={confirm} onChange={(e) => setConfirm(e.target.value)} autoComplete="new-password" required />
            </div>
            <button type="submit" disabled={busy} className="auth-btn-primary !mt-2 h-10 rounded-lg text-[14px] font-semibold">
              {busy ? "Updating…" : "Update password"}
            </button>
          </form>
        )}
      </div>
    </AuthLayout>
  );
}
