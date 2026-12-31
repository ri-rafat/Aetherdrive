// Personal > Security & sessions — Account Recovery Code card (Phase 8C-2).
// Generates a 16-char one-time-shown recovery code (Argon2id hashed on the
// server) used when SMTP email reset is unavailable.
import { useState, type FormEvent } from "react";
import { Check, Copy, KeyRound, ShieldAlert } from "lucide-react";
import * as authApi from "../../api/auth";
import { ApiError } from "../../api/client";
import { Badge, Button, Field, PasswordInput } from "../../components/controls";
import { authActions, useAuth } from "../../stores/auth";

export default function RecoveryCodeCard() {
  const { hasRecoveryCode } = useAuth();
  const [current, setCurrent] = useState("");
  const [code, setCode] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function onGenerate(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setCopied(false);
    setBusy(true);
    try {
      const res = await authApi.generateRecoveryCode(current);
      setCode(res.recovery_code);
      setCurrent("");
      await authActions.refreshMe();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not generate a recovery code.");
    } finally {
      setBusy(false);
    }
  }

  async function copyCode() {
    if (!code) return;
    try {
      await navigator.clipboard.writeText(code);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      setError("Clipboard unavailable — select and copy the code manually.");
    }
  }

  return (
    <section
      className="xl:col-span-12 rounded-2xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-5 space-y-3.5"
      data-settings-section="true"
      data-settings-group="true"
      data-recovery-code-card="true"
    >
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-0.5 min-w-0">
          <h2 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)] flex items-center gap-2">
            <KeyRound size={15} strokeWidth={2} className="text-[var(--accent)]" />
            Account Recovery Code
          </h2>
          <p className="text-[12.5px] text-[var(--text-secondary)] leading-relaxed max-w-2xl">
            Generate a personal 16-character code to reset your password instantly when email
            delivery is not configured. The code is shown once and stored only as a hash.
          </p>
        </div>
        <Badge tone={hasRecoveryCode ? "success" : "neutral"}>
          {hasRecoveryCode ? "Recovery code active" : "No recovery code"}
        </Badge>
      </header>

      {code && (
        <div
          data-recovery-code-output="true"
          className="rounded-xl border border-[var(--accent-primary)]/35 bg-[var(--accent-soft)] p-3.5 space-y-2.5"
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-[15px] font-bold tracking-[0.14em] text-[var(--text-primary)] select-all">
              {code}
            </p>
            <Button type="button" variant="secondary" onClick={() => void copyCode()}>
              {copied ? <Check size={14} strokeWidth={2.2} /> : <Copy size={14} strokeWidth={2} />}
              {copied ? "Copied" : "Copy code"}
            </Button>
          </div>
          <p className="flex items-center gap-1.5 text-[13px] font-medium text-warning">
            <ShieldAlert size={14} strokeWidth={2} className="shrink-0" />
            Shown once — save it safely now. It cannot be viewed again.
          </p>
        </div>
      )}

      <form onSubmit={onGenerate} className="flex flex-col sm:flex-row sm:items-end gap-3 max-w-2xl">
        <Field label="Confirm your current password" className="flex-1 min-w-0">
          <PasswordInput
            value={current}
            onChange={(e) => setCurrent(e.target.value)}
            autoComplete="current-password"
            className="!border-[var(--border-strong)]"
            required
          />
        </Field>
        <Button
          type="submit"
          busy={busy}
          data-generate-recovery-code="true"
          className="sm:min-w-[190px]"
        >
          {hasRecoveryCode ? "Regenerate Recovery Code" : "Generate Recovery Code"}
        </Button>
      </form>

      {error && (
        <div role="alert" className="rounded-xl border border-danger/25 bg-danger/10 px-3.5 py-2 text-[12.5px] font-medium text-danger">
          {error}
        </div>
      )}
    </section>
  );
}
