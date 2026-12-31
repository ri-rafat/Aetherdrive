// Dual-mode Forgot Password page (Phase 8C-2), compact enough to fit a
// 1366x600 viewport inside the curved auth card. When SMTP is enabled the
// default tab is Email Code (6-digit OTP) with Recovery Code as secondary;
// otherwise the user picks Personal Recovery Code (instant self-reset) or
// Ask Administrator (notifies the admin's notification bell).
import { useState, type FormEvent } from "react";
import AuthLayout from "./AuthLayout";
import { ApiError } from "../../api/client";
import * as authApi from "../../api/auth";
import PasswordRequirements, { firstPasswordError } from "../../components/PasswordRequirements";
import type { PublicPolicy } from "../../api/types";

type Tab = "email" | "recovery" | "ask";

interface ForgotPasswordPageProps {
  siteName: string;
  policy?: PublicPolicy;
  smtpEnabled: boolean;
  onBackToLogin: () => void;
}

const INPUT = "auth-input !h-10 !pl-3.5 !pr-3.5 !rounded-lg !text-[14px]";
const BTN = "auth-btn-primary !mt-2 h-10 rounded-lg text-[14px] font-semibold";

export default function ForgotPasswordPage({ siteName, policy, smtpEnabled, onBackToLogin }: ForgotPasswordPageProps) {
  const [tab, setTab] = useState<Tab>(smtpEnabled ? "email" : "recovery");
  const [identifier, setIdentifier] = useState("");
  const [code, setCode] = useState("");
  const [recoveryCode, setRecoveryCode] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [note, setNote] = useState("");
  const [otpSent, setOtpSent] = useState(false);
  const [info, setInfo] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState(false);
  const [busy, setBusy] = useState(false);

  const tabs: { id: Tab; label: string }[] = smtpEnabled
    ? [{ id: "email", label: "Email Code" }, { id: "recovery", label: "Recovery Code" }]
    : [{ id: "recovery", label: "Personal Recovery Code" }, { id: "ask", label: "Ask Administrator" }];

  function switchTab(t: Tab) {
    setTab(t);
    setError(null);
    setInfo(null);
  }

  function validateNewPassword(): boolean {
    const pwErr = firstPasswordError(policy, newPassword);
    if (pwErr) { setError(pwErr); return false; }
    return true;
  }

  async function sendOtp(e: FormEvent) {
    e.preventDefault();
    setError(null); setInfo(null); setBusy(true);
    try {
      const res = await authApi.forgotPassword(identifier.trim());
      setInfo(res.message);
      setOtpSent(res.mode === "email");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not send the reset code.");
    } finally { setBusy(false); }
  }

  async function submitOtpReset(e: FormEvent) {
    e.preventDefault();
    setError(null);
    if (!validateNewPassword()) return;
    setBusy(true);
    try {
      await authApi.resetPassword({ identifier: identifier.trim(), code: code.trim(), new_password: newPassword });
      setDone(true);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Password reset failed.");
    } finally { setBusy(false); }
  }

  async function submitRecoveryReset(e: FormEvent) {
    e.preventDefault();
    setError(null);
    if (!validateNewPassword()) return;
    setBusy(true);
    try {
      await authApi.resetPassword({
        identifier: identifier.trim(), recovery_code: recoveryCode.trim(), new_password: newPassword,
      });
      setDone(true);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Password reset failed.");
    } finally { setBusy(false); }
  }

  async function submitAskAdmin(e: FormEvent) {
    e.preventDefault();
    setError(null); setInfo(null); setBusy(true);
    try {
      const res = await authApi.requestAdminReset(identifier.trim(), note.trim());
      setInfo(res.message);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not send the request.");
    } finally { setBusy(false); }
  }

  return (
    <AuthLayout
      title="Reset your password"
      subtitle="Choose how to recover access."
      brand={siteName}
      footer={
        <button
          type="button"
          onClick={onBackToLogin}
          data-forgot-back="true"
          className="text-[13px] font-semibold text-[var(--accent-primary)] hover:underline"
        >
          ← Back to sign in
        </button>
      }
    >
      <div data-forgot-password-page="true" className="space-y-2">
        {done ? (
          <div role="status" className="rounded-xl border border-success/25 bg-success/10 px-3.5 py-3 text-[13px] font-medium text-success">
            Password updated. You can sign in with your new password now.
          </div>
        ) : (
          <>
            <div className="flex gap-1 p-1 rounded-xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)]" role="tablist" aria-label="Recovery method">
              {tabs.map((t) => (
                <button
                  key={t.id}
                  type="button"
                  role="tab"
                  data-forgot-tab={t.id}
                  aria-selected={tab === t.id}
                  onClick={() => switchTab(t.id)}
                  className={`flex-1 h-8 px-2 rounded-lg text-[12px] font-semibold transition-colors ${
                    tab === t.id
                      ? "bg-[var(--accent-primary)] text-[var(--accent-fg)]"
                      : "text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>

            {error && (
              <div role="alert" className="auth-error">
                {error}
              </div>
            )}
            {info && (
              <div role="status" className="rounded-xl border border-[var(--accent-primary)]/30 bg-[var(--accent-soft)] px-3.5 py-2 text-[12.5px] font-medium text-[var(--text-primary)] leading-snug">
                {info}
              </div>
            )}

            {tab === "email" && !otpSent && (
              <form onSubmit={sendOtp} className="space-y-2.5">
                <div>
                  <label className="auth-label !mb-1" htmlFor="forgot-ident">Username or Email</label>
                  <input id="forgot-ident" className={INPUT} value={identifier} onChange={(e) => setIdentifier(e.target.value)} placeholder="admin or you@example.com" autoComplete="username" required />
                </div>
                <button type="submit" disabled={busy} className={BTN}>
                  {busy ? "Sending…" : "Send reset code"}
                </button>
              </form>
            )}

            {tab === "email" && otpSent && (
              <form onSubmit={submitOtpReset} className="space-y-2.5">
                <div>
                  <label className="auth-label !mb-1" htmlFor="forgot-code">6-digit code</label>
                  <input id="forgot-code" className={`${INPUT} tracking-[0.3em] font-semibold`} value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, "").slice(0, 6))} placeholder="000000" inputMode="numeric" autoComplete="one-time-code" required />
                </div>
                <div>
                  <label className="auth-label !mb-1" htmlFor="forgot-new">New password</label>
                  <input id="forgot-new" className={INPUT} type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} autoComplete="new-password" required />
                </div>
                {newPassword.length > 0 && <PasswordRequirements policy={policy} password={newPassword} />}
                <button type="submit" disabled={busy} className={BTN}>
                  {busy ? "Resetting…" : "Reset password"}
                </button>
                <button type="button" onClick={() => { setOtpSent(false); setInfo(null); setError(null); }} className="w-full text-[12px] font-semibold text-[var(--text-secondary)] hover:text-[var(--text-primary)]">
                  Use a different account
                </button>
              </form>
            )}

            {tab === "recovery" && (
              <form onSubmit={submitRecoveryReset} className="space-y-2.5">
                <div>
                  <label className="auth-label !mb-1" htmlFor="rec-ident">Username or Email</label>
                  <input id="rec-ident" className={INPUT} value={identifier} onChange={(e) => setIdentifier(e.target.value)} autoComplete="username" required />
                </div>
                <div>
                  <label className="auth-label !mb-1" htmlFor="rec-code">Recovery code</label>
                  <input id="rec-code" className={`${INPUT} uppercase tracking-[0.08em] !text-[13px]`} value={recoveryCode} onChange={(e) => setRecoveryCode(e.target.value)} placeholder="XXXX-XXXX-XXXX-XXXX" autoComplete="off" spellCheck={false} required />
                </div>
                <div>
                  <label className="auth-label !mb-1" htmlFor="rec-new">New password</label>
                  <input id="rec-new" className={INPUT} type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} autoComplete="new-password" required />
                </div>
                {newPassword.length > 0 && <PasswordRequirements policy={policy} password={newPassword} />}
                <button type="submit" disabled={busy} className={BTN}>
                  {busy ? "Resetting…" : "Reset with recovery code"}
                </button>
              </form>
            )}

            {tab === "ask" && (
              <form onSubmit={submitAskAdmin} className="space-y-2.5">
                <div>
                  <label className="auth-label !mb-1" htmlFor="ask-ident">Username or Email</label>
                  <input id="ask-ident" className={INPUT} value={identifier} onChange={(e) => setIdentifier(e.target.value)} autoComplete="username" required />
                </div>
                <div>
                  <label className="auth-label !mb-1" htmlFor="ask-note">Note for your administrator <span className="font-normal text-[var(--text-tertiary)]">(optional)</span></label>
                  <input id="ask-note" className={INPUT} value={note} onChange={(e) => setNote(e.target.value)} placeholder="Hi, I forgot my password…" maxLength={200} />
                </div>
                <button type="submit" disabled={busy} className={BTN}>
                  {busy ? "Sending…" : "Notify my administrator"}
                </button>
              </form>
            )}
          </>
        )}
      </div>
    </AuthLayout>
  );
}
