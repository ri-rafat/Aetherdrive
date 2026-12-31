// Phase 11C: Personal > Security & sessions — Two-Factor Authentication
// (RFC 6238 TOTP). Setup renders a client-side pure-SVG QR code (0% server
// load), a copyable manual secret, a 6-digit verify input, and 8 single-use
// backup codes shown ONCE.
import { useEffect, useState, type FormEvent } from "react";
import { Check, Copy, ShieldCheck, ShieldOff } from "lucide-react";
import * as QRCode from "qrcode";
import * as authApi from "../../api/auth";
import { ApiError } from "../../api/client";
import { Badge, Button, Field, PasswordInput, TextInput } from "../../components/controls";
import { authActions, useAuth } from "../../stores/auth";

const CARD =
  "xl:col-span-6 rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-5 space-y-3.5";

export default function TwoFactorCard() {
  const { totpEnabled } = useAuth();
  const [setup, setSetup] = useState<authApi.TotpSetupResult | null>(null);
  const [qrSvg, setQrSvg] = useState("");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [backupCodes, setBackupCodes] = useState<string[]>([]);
  const [disableOpen, setDisableOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState<"secret" | "codes" | null>(null);

  useEffect(() => {
    if (!setup) {
      setQrSvg("");
      return;
    }
    let alive = true;
    QRCode.toString(setup.otpauth_uri, {
      type: "svg", margin: 1, width: 176, errorCorrectionLevel: "M",
    })
      .then((svg) => { if (alive) setQrSvg(svg); })
      .catch(() => { if (alive) setQrSvg(""); });
    return () => { alive = false; };
  }, [setup]);

  async function copy(text: string, what: "secret" | "codes") {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(what);
      setTimeout(() => setCopied(null), 1800);
    } catch {
      setError("Clipboard unavailable — select and copy manually.");
    }
  }

  async function startSetup() {
    setError(null);
    setBackupCodes([]);
    setBusy(true);
    try {
      const res = await authApi.setup2FA();
      setSetup(res);
      setCode("");
      setPassword("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not start 2FA setup.");
    } finally {
      setBusy(false);
    }
  }

  async function onEnable(e: FormEvent) {
    e.preventDefault();
    if (!setup) return;
    setError(null);
    setBusy(true);
    try {
      const res = await authApi.enable2FA({
        secret: setup.secret, code: code.trim(), current_password: password,
      });
      setBackupCodes(res.backup_codes);
      setSetup(null);
      setCode("");
      setPassword("");
      await authActions.refreshMe();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not enable 2FA.");
    } finally {
      setBusy(false);
    }
  }

  async function onDisable(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      await authApi.disable2FA({ current_password: password, code: code.trim() });
      setDisableOpen(false);
      setPassword("");
      setCode("");
      setBackupCodes([]);
      await authActions.refreshMe();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not disable 2FA.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section
      className={CARD}
      data-settings-section="true"
      data-settings-group="true"
      data-two-factor-card="true"
    >
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-0.5 min-w-0">
          <h2 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)] flex items-center gap-2">
            <ShieldCheck size={15} strokeWidth={2} className="text-[var(--accent)] shrink-0" />
            Two-Factor Authentication (2FA)
          </h2>
          <p className="text-[12.5px] text-[var(--text-secondary)] leading-relaxed">
            Protect sign-in with a 6-digit code from an authenticator app.
          </p>
        </div>
        <Badge tone={totpEnabled ? "success" : "neutral"}>{totpEnabled ? "Enabled" : "Off"}</Badge>
      </header>

      {error && (
        <div role="alert" className="rounded-xl border border-danger/25 bg-danger/10 px-3.5 py-2 text-[12.5px] font-medium text-danger">
          {error}
        </div>
      )}

      {backupCodes.length > 0 && (
        <div data-totp-backup-codes="true" className="rounded-xl border border-[var(--accent-primary)]/35 bg-[var(--accent-soft)] p-3.5 space-y-2.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-[13px] font-semibold text-[var(--text-primary)]">
              Save these 8 single-use backup codes now — shown once.
            </p>
            <Button type="button" variant="secondary" onClick={() => void copy(backupCodes.join("\n"), "codes")}>
              {copied === "codes" ? <Check size={14} strokeWidth={2.2} /> : <Copy size={14} strokeWidth={2} />}
              {copied === "codes" ? "Copied" : "Copy all"}
            </Button>
          </div>
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-1.5">
            {backupCodes.map((c) => (
              <code key={c} className="rounded-md bg-[var(--canvas-surface)] border border-[var(--border-subtle)] px-2 py-1.5 text-[12.5px] font-semibold text-[var(--text-primary)] text-center select-all tnum">
                {c}
              </code>
            ))}
          </div>
        </div>
      )}

      {setup ? (
        <div className="space-y-3" data-totp-setup="true">
          <div className="flex flex-col sm:flex-row gap-4">
            <div
              data-totp-qr="true"
              className="w-[176px] h-[176px] max-w-full shrink-0 rounded-xl bg-white p-1.5 border border-[var(--border-subtle)] grid place-items-center"
              dangerouslySetInnerHTML={{ __html: qrSvg }}
            />
            <div className="min-w-0 flex-1 space-y-2">
              <p className="text-[12.5px] text-[var(--text-secondary)] leading-relaxed">
                Scan the QR code with your authenticator app, or enter this secret manually:
              </p>
              <div className="flex items-center gap-2">
                <code data-totp-secret="true" className="flex-1 min-w-0 break-all text-[12px] font-semibold text-[var(--text-primary)] bg-[var(--canvas-input)] border border-[var(--border-subtle)] rounded-lg px-2.5 py-2 select-all">
                  {setup.secret}
                </code>
                <button
                  type="button"
                  onClick={() => void copy(setup.secret, "secret")}
                  aria-label="Copy 2FA secret"
                  className="micro shrink-0 inline-flex items-center gap-1 h-8 px-2.5 rounded-lg hairline bg-surface text-[12px] font-medium text-primary hover:bg-white/5"
                >
                  {copied === "secret" ? <Check size={12} strokeWidth={2} /> : <Copy size={12} strokeWidth={1.8} />}
                  Copy
                </button>
              </div>
            </div>
          </div>
          <form onSubmit={onEnable} className="space-y-2.5">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
              <Field label="Confirm current password">
                <PasswordInput
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  autoComplete="current-password"
                  className="!border-[var(--border-strong)]"
                  required
                />
              </Field>
              <Field label="6-digit code">
                <TextInput
                  value={code}
                  onChange={(e) => setCode(e.target.value)}
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  maxLength={6}
                  placeholder="123456"
                  className="tnum !border-[var(--border-strong)]"
                  data-totp-enable-code="true"
                  required
                />
              </Field>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button type="submit" busy={busy} data-enable-2fa-submit="true">Verify &amp; Enable</Button>
              <Button
                type="button"
                variant="secondary"
                onClick={() => { setSetup(null); setError(null); setPassword(""); setCode(""); }}
              >
                Cancel
              </Button>
            </div>
          </form>
        </div>
      ) : totpEnabled ? (
        disableOpen ? (
          <form onSubmit={onDisable} className="space-y-2.5" data-totp-disable-form="true">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
              <Field label="Confirm current password">
                <PasswordInput
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  autoComplete="current-password"
                  required
                />
              </Field>
              <Field label="Authenticator or backup code">
                <TextInput
                  value={code}
                  onChange={(e) => setCode(e.target.value)}
                  autoComplete="one-time-code"
                  placeholder="123456 or XXXX-XXXX"
                  className="tnum"
                  required
                />
              </Field>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button type="submit" variant="danger" busy={busy} data-disable-2fa-submit="true">Disable 2FA</Button>
              <Button
                type="button"
                variant="secondary"
                onClick={() => { setDisableOpen(false); setError(null); setPassword(""); setCode(""); }}
              >
                Cancel
              </Button>
            </div>
          </form>
        ) : (
          <div className="flex flex-wrap items-center gap-2">
            <Button type="button" variant="secondary" onClick={() => setDisableOpen(true)} data-disable-2fa="true">
              <ShieldOff size={14} strokeWidth={2} /> Disable 2FA
            </Button>
            <span className="text-[12.5px] text-[var(--text-secondary)]">
              You&apos;ll need your password and a current code to turn it off.
            </span>
          </div>
        )
      ) : (
        <Button type="button" busy={busy} onClick={() => void startSetup()} data-enable-2fa="true">
          <ShieldCheck size={14} strokeWidth={2} /> Enable 2FA
        </Button>
      )}
    </section>
  );
}
