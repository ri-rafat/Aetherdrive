// First-run setup wizard: creates the initial admin account (unlimited
// quota, auto-approved) and signs straight in. Shown only while
// /auth/status reports needs_setup === true.
import { useState, type FormEvent } from "react";
import { ShieldCheck, User, Mail, Lock, Eye, EyeOff } from "lucide-react";
import AuthLayout, { FormError } from "./AuthLayout";
import { ApiError } from "../../api/client";
import { authActions } from "../../stores/auth";
import { setup } from "../../api/auth";

export default function SetupPage() {
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirm, setShowConfirm] = useState(false);
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    if (password.length < 8) {
      setError("Password must be at least 8 characters.");
      return;
    }
    if (password !== confirm) {
      setError("Passwords do not match.");
      return;
    }
    setBusy(true);
    try {
      await setup({
        username,
        email,
        display_name: displayName || undefined,
        password,
      });
      await authActions.afterAuthChange();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Setup failed. Is another admin setting up?");
      setBusy(false);
    }
  }

  return (
    <AuthLayout
      title="Set up your cloud"
      subtitle="Create the first administrator account. Unlimited storage and full admin access."
      brand="AetherDrive"
      footer={
        <span className="inline-flex items-center gap-1.5 text-[13px] text-secondary">
          <ShieldCheck size={13} strokeWidth={1.75} />
          One-time setup · stored locally on your server
        </span>
      }
    >
      <form onSubmit={onSubmit} className="space-y-2">
        <FormError message={error} />

        <div className="auth-field">
          <label className="auth-label" htmlFor="setup-username">Username</label>
          <div className="relative">
            <User size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="setup-username"
              name="username"
              className="auth-input pr-11"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="admin"
              autoComplete="username"
              autoFocus
              spellCheck={false}
              required
              minLength={3}
              maxLength={32}
            />
          </div>
          <p className="text-[12.5px] text-tertiary mt-1.5">3–32 characters: letters, digits, . _ -</p>
        </div>

        <div className="auth-field">
          <label className="auth-label" htmlFor="setup-email">Email</label>
          <div className="relative">
            <Mail size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="setup-email"
              name="email"
              type="email"
              className="auth-input pr-11"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="admin@example.com"
              autoComplete="email"
              required
            />
          </div>
        </div>

        <div className="auth-field">
          <label className="auth-label" htmlFor="setup-display-name">Display Name</label>
          <div className="relative">
            <User size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="setup-display-name"
              name="display_name"
              className="auth-input pr-11"
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              placeholder="Ada Lovelace"
              autoComplete="name"
              maxLength={64}
            />
          </div>
          <p className="text-[12.5px] text-tertiary mt-1.5">Optional — defaults to your username</p>
        </div>

        <div className="auth-field">
          <label className="auth-label" htmlFor="setup-password">Password</label>
          <div className="relative">
            <Lock size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="setup-password"
              name="password"
              className="auth-input pr-11"
              type={showPassword ? "text" : "password"}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
              autoComplete="new-password"
              required
              minLength={8}
            />
            <button
              type="button"
              onClick={() => setShowPassword((v) => !v)}
              aria-label={showPassword ? "Hide password" : "Show password"}
              className="auth-toggle"
            >
              {showPassword ? <EyeOff size={17} strokeWidth={1.75} /> : <Eye size={17} strokeWidth={1.75} />}
            </button>
          </div>
        </div>

        <div className="auth-field">
          <label className="auth-label" htmlFor="setup-confirm">Confirm Password</label>
          <div className="relative">
            <Lock size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="setup-confirm"
              name="confirm_password"
              className="auth-input pr-11"
              type={showConfirm ? "text" : "password"}
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              placeholder="••••••••"
              autoComplete="new-password"
              required
              minLength={8}
            />
            <button
              type="button"
              onClick={() => setShowConfirm((v) => !v)}
              aria-label={showConfirm ? "Hide password" : "Show password"}
              className="auth-toggle"
            >
              {showConfirm ? <EyeOff size={17} strokeWidth={1.75} /> : <Eye size={17} strokeWidth={1.75} />}
            </button>
          </div>
        </div>

        <button
          type="submit"
          disabled={busy}
          className="auth-btn-primary"
        >
          {busy ? (
            <>
              <span className="auth-spinner" aria-hidden="true" />
              <span>Creating admin account…</span>
            </>
          ) : (
            "Create Admin Account"
          )}
        </button>
      </form>
    </AuthLayout>
  );
}
