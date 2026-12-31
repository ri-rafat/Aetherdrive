// Registration page. When require_admin_approval is on, a successful
// signup swaps the form for a dedicated "pending approval" state view
// (no session is issued until an admin approves the account).
import { useState, type FormEvent } from "react";
import { MailCheck, Mail, User, Lock, Eye, EyeOff, Phone } from "lucide-react";
import AuthLayout, { FormError } from "./AuthLayout";
import { ApiError } from "../../api/client";
import { register } from "../../api/auth";
import { authActions } from "../../stores/auth";
import PasswordRequirements, { firstPasswordError } from "../../components/PasswordRequirements";
import type { PublicPolicy } from "../../api/types";

interface RegisterPageProps {
  siteName: string;
  requireApproval: boolean;
  policy?: PublicPolicy;
  onBackToLogin: () => void;
}

export default function RegisterPage({ siteName, requireApproval, policy, onBackToLogin }: RegisterPageProps) {
  const pwMin = policy?.password_min_len ?? 8;
  const userMin = policy?.username_min_len ?? 3;
  const userMax = policy?.username_max_len ?? 32;
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [phone, setPhone] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirm, setShowConfirm] = useState(false);
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [submitted, setSubmitted] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    if (username.length < userMin || username.length > userMax) {
      setError(`Username must be ${userMin}-${userMax} characters.`);
      return;
    }
    const pwErr = firstPasswordError(policy, password);
    if (pwErr) {
      setError(pwErr);
      return;
    }
    if (password !== confirm) {
      setError("Passwords do not match.");
      return;
    }
    setBusy(true);
    try {
      const result = await register({
        username,
        email,
        display_name: displayName || undefined,
        phone: phone || undefined,
        password,
      });
      if (result.pending_approval) {
        setSubmitted(true);
      } else if (result.token) {
        await authActions.afterAuthChange();
      }
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Registration failed.");
      setBusy(false);
    }
  }

  if (submitted) {
    return (
      <AuthLayout
        title="Account pending approval"
        subtitle="Your registration was received."
        brand={siteName}
        footer={
          <button onClick={onBackToLogin} className="auth-btn-secondary">
            Back to sign in
          </button>
        }
      >
        <div className="flex flex-col items-center text-center py-4">
          <div className="w-14 h-14 rounded-full bg-amber/15 grid place-items-center mb-4">
            <MailCheck size={24} className="text-amber" strokeWidth={1.75} />
          </div>
          {requireApproval ? (
            <p className="text-[13px] text-secondary leading-relaxed max-w-[280px]">
              An administrator needs to approve the account{" "}
              <span className="text-primary font-medium">{email}</span> before you
              can sign in. You&apos;ll be able to log in as soon as it&apos;s approved.
            </p>
          ) : (
            <p className="text-[13px] text-secondary leading-relaxed max-w-[280px]">
              Thanks for joining {siteName}. You can sign in now.
            </p>
          )}
          <button
            onClick={onBackToLogin}
            className="auth-btn-secondary mt-5 w-full text-center border border-accent/40"
          >
            Back to Sign In
          </button>
        </div>
      </AuthLayout>
    );
  }

  return (
    <AuthLayout
      title="Create account"
      subtitle="Create your account for this private cloud drive."
      brand={siteName}
      footer={
        <span className="text-[13.5px] text-secondary">
          Already have an account?{" "}
          <button onClick={onBackToLogin} className="auth-btn-secondary">Sign in</button>
        </span>
      }
    >
      <form onSubmit={onSubmit} className="space-y-2">
        <FormError message={error} />

        {policy?.registration_instructions ? (
          <p
            data-testid="registration-instructions"
            className="text-[12.5px] text-secondary leading-relaxed border border-accent/25 rounded-lg px-3 py-2 bg-accent/5"
          >
            {policy.registration_instructions}
          </p>
        ) : null}

        <div className="auth-field">
          <label className="auth-label" htmlFor="reg-username">Username</label>
          <div className="relative">
            <User size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="reg-username"
              name="username"
              className="auth-input pr-11"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="ada"
              autoComplete="username"
              autoFocus
              spellCheck={false}
              required
              minLength={userMin}
              maxLength={userMax}
            />
          </div>
          <p className="text-[12.5px] text-tertiary mt-1.5">{userMin}–{userMax} characters: letters, digits, . _ -</p>
        </div>

        {policy?.show_allowed_domains_hint && policy.allowed_email_domains ? (
          <p data-testid="domain-hint" className="text-[12.5px] text-tertiary">
            {policy.email_domains_mode === "block"
              ? `Email from these domains cannot sign up: ${policy.allowed_email_domains}`
              : `Email must use one of: ${policy.allowed_email_domains}`}
          </p>
        ) : null}

        <div className="auth-field">
          <label className="auth-label" htmlFor="reg-email">Email</label>
          <div className="relative">
            <Mail size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="reg-email"
              name="email"
              type="email"
              className="auth-input pr-11"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="ada@example.com"
              autoComplete="email"
              required
            />
          </div>
        </div>

        {policy?.register_show_full_name !== false ? (
          <div className="auth-field">
            <label className="auth-label" htmlFor="reg-display-name">Full name</label>
            <div className="relative">
              <User size={18} className="auth-input-icon" aria-hidden="true" />
              <input
                id="reg-display-name"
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
        ) : null}

        {policy?.register_show_phone ? (
          <div className="auth-field">
            <label className="auth-label" htmlFor="reg-phone">Phone</label>
            <div className="relative">
              <Phone size={18} className="auth-input-icon" aria-hidden="true" />
              <input
                id="reg-phone"
                name="phone"
                type="tel"
                className="auth-input pr-11"
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                placeholder="+8801XXXXXXXXX"
                autoComplete="tel"
                maxLength={24}
              />
            </div>
          </div>
        ) : null}

        <div className="auth-field">
          <label className="auth-label" htmlFor="reg-password">Password</label>
          <div className="relative">
            <Lock size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="reg-password"
              name="password"
              className="auth-input pr-11"
              type={showPassword ? "text" : "password"}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
              autoComplete="new-password"
              required
              minLength={pwMin}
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
          <PasswordRequirements policy={policy} password={password} username={username} />
        </div>

        <div className="auth-field">
          <label className="auth-label" htmlFor="reg-confirm">Confirm Password</label>
          <div className="relative">
            <Lock size={18} className="auth-input-icon" aria-hidden="true" />
            <input
              id="reg-confirm"
              name="confirm_password"
              className="auth-input pr-11"
              type={showConfirm ? "text" : "password"}
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              placeholder="••••••••"
              autoComplete="new-password"
              required
              minLength={pwMin}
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
              <span>Creating account…</span>
            </>
          ) : (
            "Create Account"
          )}
        </button>

        {requireApproval && (
          <p className="text-[12.5px] text-tertiary text-center">
            New accounts require administrator approval before first sign-in.
          </p>
        )}
      </form>
    </AuthLayout>
  );
}
