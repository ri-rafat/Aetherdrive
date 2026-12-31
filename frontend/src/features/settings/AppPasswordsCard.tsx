// Phase 11C: Personal > Security & sessions — revocable App Passwords for
// WebDAV & sync. Create a named ad_app_... password (shown ONCE), see last
// used time, and revoke any one instantly.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Check, Copy, KeyRound, Plus, Trash2 } from "lucide-react";
import * as authApi from "../../api/auth";
import { ApiError } from "../../api/client";
import { Badge, Button, Field, PasswordInput, TextInput } from "../../components/controls";
import { formatDateTime } from "../../lib/format";

const CARD =
  "xl:col-span-6 rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-5 space-y-3.5";

export default function AppPasswordsCard() {
  const [items, setItems] = useState<authApi.AppPasswordView[] | null>(null);
  const [label, setLabel] = useState("");
  const [password, setPassword] = useState("");
  const [created, setCreated] = useState<authApi.CreateAppPasswordResult | null>(null);
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(() => {
    authApi.listAppPasswords()
      .then(({ app_passwords }) => { setItems(app_passwords); setError(null); })
      .catch((e: Error) => setError(e.message));
  }, []);
  useEffect(load, [load]);

  async function onCreate(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      const res = await authApi.createAppPassword({ label, current_password: password });
      setCreated(res);
      setCopied(false);
      setLabel("");
      setPassword("");
      load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not create the app password.");
    } finally {
      setBusy(false);
    }
  }

  async function revoke(id: string) {
    setError(null);
    try {
      await authApi.revokeAppPassword(id);
      load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Revoke failed.");
    }
  }

  async function copyCreated() {
    if (!created) return;
    try {
      await navigator.clipboard.writeText(created.password);
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      setError("Clipboard unavailable — select and copy manually.");
    }
  }

  return (
    <section
      className={CARD}
      data-settings-section="true"
      data-settings-group="true"
      data-app-passwords-card="true"
    >
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-0.5 min-w-0">
          <h2 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)] flex items-center gap-2">
            <KeyRound size={15} strokeWidth={2} className="text-[var(--accent)] shrink-0" />
            App Passwords (WebDAV &amp; Sync)
          </h2>
          <p className="text-[12.5px] text-[var(--text-secondary)] leading-relaxed">
            Dedicated passwords for sync clients. Works with 2FA and can be revoked anytime.
          </p>
        </div>
        <Badge tone="neutral">{items ? `${items.length} active` : "…"}</Badge>
      </header>

      {error && (
        <div role="alert" className="rounded-xl border border-danger/25 bg-danger/10 px-3.5 py-2 text-[12.5px] font-medium text-danger">
          {error}
        </div>
      )}

      {created && (
        <div data-app-password-reveal="true" className="rounded-xl border border-[var(--accent-primary)]/35 bg-[var(--accent-soft)] p-3.5 space-y-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-[13px] font-semibold text-[var(--text-primary)]">
              {created.label} — copy this password now; it is shown once.
            </p>
            <Button type="button" variant="secondary" onClick={() => void copyCreated()}>
              {copied ? <Check size={14} strokeWidth={2.2} /> : <Copy size={14} strokeWidth={2} />}
              {copied ? "Copied" : "Copy"}
            </Button>
          </div>
          <code data-app-password-value="true" className="block break-all rounded-lg bg-[var(--canvas-surface)] border border-[var(--border-subtle)] px-2.5 py-2 text-[12.5px] font-semibold text-[var(--text-primary)] select-all">
            {created.password}
          </code>
        </div>
      )}

      <form onSubmit={onCreate} className="space-y-2.5" data-app-password-form="true">
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
          <Field label="App name">
            <TextInput
              value={label}
              onChange={(e) => setLabel(e.target.value)}
              placeholder="Windows Laptop"
              maxLength={64}
              data-app-password-label="true"
              className="!border-[var(--border-strong)]"
              required
            />
          </Field>
          <Field label="Confirm current password">
            <PasswordInput
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="current-password"
              data-app-password-current="true"
              className="!border-[var(--border-strong)]"
              required
            />
          </Field>
        </div>
        <Button type="submit" busy={busy} data-create-app-password="true">
          <Plus size={14} strokeWidth={2.2} /> Create App Password
        </Button>
      </form>

      {items === null ? (
        <p className="text-[13px] text-[var(--text-secondary)] animate-pulse">Loading app passwords…</p>
      ) : items.length === 0 ? (
        <p className="text-[13px] text-[var(--text-secondary)]">No app passwords yet.</p>
      ) : (
        <ul className="space-y-2 max-h-[320px] overflow-y-auto pr-1">
          {items.map((it) => (
            <li
              key={it.id}
              data-app-password-item="true"
              className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] px-3.5 py-2.5 flex flex-wrap items-center gap-2"
            >
              <div className="min-w-0 flex-1">
                <p className="text-[13.5px] font-semibold text-[var(--text-primary)] truncate">{it.label}</p>
                <p className="text-[12px] text-[var(--text-secondary)] tnum mt-0.5 break-all">
                  {it.token_prefix}… · Last used {it.last_used_at ? formatDateTime(it.last_used_at) : "never"}
                </p>
              </div>
              <button
                type="button"
                onClick={() => void revoke(it.id)}
                aria-label={`Revoke ${it.label}`}
                data-revoke-app-password="true"
                className="micro inline-flex items-center gap-1 h-7 px-2.5 rounded-lg border border-[var(--border-subtle)] text-[12px] font-semibold text-[var(--text-secondary)] hover:text-danger hover:border-danger/40 hover:bg-danger/10 shrink-0"
              >
                <Trash2 size={12} strokeWidth={2.1} /> Revoke
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
