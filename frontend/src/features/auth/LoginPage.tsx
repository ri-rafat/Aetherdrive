// Sign-in page (Phase 11C): crisp aligned fields with space-y-5 rhythm and
// a clear 24px gap before the "Sign in to Drive" button. Distinct states for
// ACCOUNT_PENDING / ACCOUNT_DISABLED render dedicated inline notices, and a
// 2FA-enabled account smoothly transitions to the 6-digit verification step.
import { useState, type FormEvent } from "react";
import { AlertCircle, Clock, Eye, EyeOff, Lock, ShieldCheck, User } from "lucide-react";
import AuthLayout, { FormError } from "./AuthLayout";
import { ApiError } from "../../api/client";
import { authActions } from "../../stores/auth";

interface LoginPageProps {
  siteName: string;
  allowRegistration: boolean;
  onRegister: () => void;
  onForgot?: () => void;
}

export default function LoginPage({ siteName, allowRegistration, onRegister, onForgot }: LoginPageProps) {
  const [identity, setIdentity] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pendingNotice, setPendingNotice] = useState(false);
  const [disabledNotice, setDisabledNotice] = useState(false);
  const [busy, setBusy] = useState(false);
  const [step, setStep] = useState<"password" | "2fa">("password");
  const [challengeToken, setChallengeToken] = useState("");
  const [code, setCode] = useState("");

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setPendingNotice(false);
    setDisabledNotice(false);
    setBusy(true);
    try {
      const result = await authActions.login(identity, password);
      if (result.requires_2fa && result.challenge_token) {
        setChallengeToken(result.challenge_token);
        setCode("");
        setStep("2fa");
        setBusy(false);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === "ACCOUNT_PENDING") setPendingNotice(true);
        else if (err.code === "ACCOUNT_DISABLED") setDisabledNotice(true);
        else setError(err.message);
      } else {
        setError("Sign-in failed. Please try again.");
      }
      setBusy(false);
    }
  }

  async function onVerify(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      await authActions.complete2FA(challengeToken, code.trim());
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Verification failed. Please try again.");
      setBusy(false);
    }
  }

  function backToSignIn() {
    setStep("password");
    setChallengeToken("");
    setCode("");
    setError(null);
    setBusy(false);
    setPassword("");
  }

  return (
    <AuthLayout
      title={step === "2fa" ? "Two-factor verification" : "Welcome back"}
      subtitle={
        step === "2fa"
          ? "Enter the 6-digit code from your authenticator app"
          : "Sign in to your private cloud"
      }
      brand={siteName}
      footer={
        step === "2fa" ? (
          <button type="button" onClick={backToSignIn} className="auth-btn-secondary" data-login-back="true">
            Back to sign in
          </button>
        ) : allowRegistration ? (
          <button onClick={onRegister} className="auth-btn-secondary">
            Create an account
          </button>
        ) : (
          <span className="text-[13.5px] text-secondary">
            Registration is currently disabled
          </span>
        )
      }
    >
      {step === "2fa" ? (
        <form onSubmit={onVerify} className="auth-form space-y-3.5" data-login-2fa-step="true">
          <FormError message={error} />
          <div className="auth-field">
            <label className="auth-label" htmlFor="login-2fa-code">Authenticator code</label>
            <div className="relative">
              <ShieldCheck size={18} className="auth-input-icon" aria-hidden="true" />
              <input
                id="login-2fa-code"
                name="code"
                data-login-2fa-code="true"
                className="auth-input"
                value={code}
                onChange={(e) => setCode(e.target.value)}
                placeholder="123456 or backup code"
                inputMode="numeric"
                autoComplete="one-time-code"
                autoFocus
                spellCheck={false}
                maxLength={12}
                required
              />
            </div>
            <p className="text-[12px] text-[var(--text-secondary)] mt-1.5 leading-snug">
              You can also enter one of your one-time backup codes.
            </p>
          </div>
          <button
            type="submit"
            disabled={busy}
            data-login-2fa-submit="true"
            className="auth-btn-primary !mt-4 h-11 rounded-xl text-[15px] font-semibold shadow-sm"
          >
            {busy ? (
              <>
                <span className="auth-spinner" aria-hidden="true" />
                <span>Verifying…</span>
              </>
            ) : (
              "Verify & Sign in"
            )}
          </button>
        </form>
      ) : (
        <form onSubmit={onSubmit} className="auth-form space-y-3.5">
          <FormError message={error} />

          {pendingNotice && (
            <div
              className="rounded-xl border border-warning/30 bg-warning/5 p-3.5"
              role="status"
              aria-live="polite"
            >
              <div className="flex items-start gap-2.5">
                <Clock size={16} strokeWidth={1.75} className="text-warning shrink-0 mt-0.5" />
                <div className="text-[13px] leading-relaxed">
                  <p className="font-semibold text-warning mb-1">Account pending admin approval</p>
                  <p className="text-secondary">
                    Your account exists but an administrator hasn&apos;t approved it yet. You&apos;ll be able
                    to sign in once it does.
                  </p>
                </div>
              </div>
            </div>
          )}

          {disabledNotice && (
            <div className="rounded-xl border border-danger/30 bg-danger/5 p-3.5" role="status" aria-live="polite">
              <div className="flex items-start gap-2.5">
                <AlertCircle size={16} strokeWidth={1.75} className="text-danger shrink-0 mt-0.5" />
                <div className="text-[13px] leading-relaxed">
                  <p className="font-semibold text-danger mb-1">Account disabled</p>
                  <p className="text-secondary">
                    This account has been disabled. Contact your administrator.
                  </p>
                </div>
              </div>
            </div>
          )}

          <div className="auth-field" data-login-identity-field="true">
            <label className="auth-label" htmlFor="login-identity">Username or Email</label>
            <div className="relative">
              <User size={18} className="auth-input-icon" aria-hidden="true" />
              <input
                id="login-identity"
                name="identity"
                className="auth-input pr-11"
                value={identity}
                onChange={(e) => setIdentity(e.target.value)}
                placeholder="admin"
                autoComplete="username"
                autoFocus
                spellCheck={false}
                required
              />
            </div>
          </div>

          <div className="auth-field" data-login-password-field="true">
            <div className="flex items-center justify-between mb-1.5">
              <label className="auth-label !mb-0" htmlFor="login-password">Password</label>
              <button
                type="button"
                onClick={onForgot}
                data-forgot-password-link="true"
                className="text-[12.5px] font-semibold text-[var(--accent-primary)] hover:underline"
              >
                Forgot password?
              </button>
            </div>
            <div className="relative">
              <Lock size={18} className="auth-input-icon" aria-hidden="true" />
              <input
                id="login-password"
                name="password"
                className="auth-input pr-11"
                type={showPassword ? "text" : "password"}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                autoComplete="current-password"
                required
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

          <button
            type="submit"
            disabled={busy}
            data-login-submit="true"
            className="auth-btn-primary !mt-4 h-11 rounded-xl text-[15px] font-semibold shadow-sm"
          >
            {busy ? (
              <>
                <span className="auth-spinner" aria-hidden="true" />
                <span>Signing in…</span>
              </>
            ) : (
              "Sign in to Drive"
            )}
          </button>
        </form>
      )}
    </AuthLayout>
  );
}
