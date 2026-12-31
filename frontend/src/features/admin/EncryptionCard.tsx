// Administration > Basic settings — Phase 4C/6C "Protect files on disk"
// card. Live status from GET /admin/encryption/status (3s polling):
// algorithm badge, key source, instant-save toggle for new uploads,
// protected vs legacy coverage counters, and one-click legacy migration.
import { useCallback, useEffect, useState } from "react";
import { KeyRound, ShieldCheck } from "lucide-react";
import * as adminApi from "../../api/admin";
import type { EncryptionStatusPayload } from "../../api/types";
import { formatBytes } from "../../lib/format";
import { Button, Toggle } from "../../components/controls";
import { SettingsSection } from "../../components/SettingsLayout";
import { toast } from "../../components/Toast";

export default function EncryptionCard() {
  const [status, setStatus] = useState<EncryptionStatusPayload | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const s = await adminApi.getEncryptionStatus();
      setStatus(s);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "encryption status failed to load");
    }
  }, []);

  useEffect(() => {
    void load();
    const id = setInterval(() => void load(), 3000);
    return () => clearInterval(id);
  }, [load]);

  useEffect(() => {
    if (status && !status.migrating && status.legacy_plaintext_count === 0) {
      setNotice((n) =>
        n && n.includes("Queued")
          ? "Legacy migration complete — all files are encrypted at rest."
          : n,
      );
    }
  }, [status]);

  async function onToggle(next: boolean) {
    setSaving(true);
    try {
      await adminApi.updateSettings({ encryption_at_rest: next });
      setStatus((s) => (s ? { ...s, enabled: next } : s));
      setNotice(
        next
          ? "File protection is on for new uploads."
          : "File protection is paused for new uploads — existing protected files remain readable.",
      );
      await load();
      toast(next ? "File protection on" : "File protection paused");
    } catch (e) {
      toast(e instanceof Error ? e.message : "Save failed", "error");
    } finally {
      setSaving(false);
    }
  }

  async function onMigrate() {
    setBusy(true);
    try {
      const res = await adminApi.migrateLegacyEncryption();
      setNotice(
        res.queued > 0
          ? `Queued ${res.queued} legacy file${res.queued === 1 ? "" : "s"} — encrypting in the background…`
          : res.migrating
            ? "Legacy migration is already running…"
            : "No legacy plaintext files to encrypt.",
      );
      await load();
    } catch (e) {
      toast(e instanceof Error ? e.message : "Migration trigger failed", "error");
    } finally {
      setBusy(false);
    }
  }

  // Phase 5A: on filesystems that ignore POSIX bits (e.g. WSL NTFS mounts)
  // the 0600 check cannot be enforced — show a calm "Key file active" note
  // instead of an alarming permission warning. Native Linux strictly warns.
  const keySource =
    status?.key_source === "env"
      ? "Environment variable"
      : status?.key_file_mode_ok
        ? "Key file (0600)"
        : "Key file active";
  const keySourceNote =
    status != null && status.key_source === "file" && !status.key_file_mode_ok
      ? "This mount does not enforce POSIX permissions — the key file is active and working. Native Linux servers strictly verify 0600."
      : status?.algorithm ?? "";

  return (
    <SettingsSection
      title="Protect files on disk"
      description="Automatically locks newly uploaded files on the server disk. Older files keep working normally."
      actions={
        <span
          data-enc-algorithm="true"
          className="inline-flex items-center gap-1.5 rounded-full bg-success/15 text-success px-2.5 py-1 text-[11px] font-semibold uppercase tracking-wider"
        >
          AES-256-GCM · 64 KB
        </span>
      }
    >
      <div data-encryption-card="true" className="space-y-4 px-5 py-4">
        {error && !status && <p className="text-[13px] text-danger">Encryption status failed — {error}</p>}
        {!status ? (
          <p className="text-[13.5px] text-secondary animate-pulse">Loading encryption status…</p>
        ) : (
          <>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3.5" data-encryption-metrics="true">
              <Tile
                icon={ShieldCheck}
                label="Encrypted files"
                value={String(status.encrypted_files_count)}
                sub={`${formatBytes(status.encrypted_bytes)} protected on disk`}
                dataAttr={{ "data-encrypted-count": String(status.encrypted_files_count) }}
                tone="text-success"
              />
              <Tile
                icon={ShieldCheck}
                label="Legacy plaintext files"
                value={String(status.legacy_plaintext_count)}
                sub={`${formatBytes(status.plaintext_bytes)} awaiting encryption`}
                dataAttr={{ "data-legacy-count": String(status.legacy_plaintext_count) }}
                tone={status.legacy_plaintext_count > 0 ? "text-warning" : "text-tertiary"}
              />
              <Tile
                icon={KeyRound}
                label="Key source"
                value={keySource}
                sub={keySourceNote}
                dataAttr={{ "data-key-source": status.key_source }}
                dataAttr2={{ "data-key-mode-ok": status.key_file_mode_ok ? "true" : "false" }}
                tone="text-accent"
              />
            </div>

            <div className="px-1 flex flex-col sm:flex-row sm:items-center gap-3">
              <div className="min-w-0 flex-1">
                <p className="text-[13px] font-semibold text-primary">Protect files on disk</p>
                <p className="text-[12.5px] text-secondary mt-0.5 leading-relaxed">
                  When off, new uploads are not protected. Existing protected files never break.
                </p>
              </div>
              <div className="flex items-center gap-2.5 shrink-0">
                <span
                  data-enc-enabled={status.enabled ? "true" : "false"}
                  className={`text-[11px] font-semibold uppercase tracking-wider ${
                    status.enabled ? "text-success" : "text-warning"
                  }`}
                >
                  {status.enabled ? "Active" : "Paused"}
                </span>
                <Toggle
                  checked={status.enabled}
                  onChange={(v) => void onToggle(v)}
                  label="Protect files on disk"
                />
              </div>
            </div>

            {(status.legacy_plaintext_count > 0 || status.migrating) && (
              <div
                data-migration-panel="true"
                className="px-1 flex flex-col sm:flex-row sm:items-center gap-3"
              >
                <div className="min-w-0 flex-1">
                  <p className="text-[13px] font-semibold text-primary">
                    {status.migrating ? "Migrating legacy files…" : "Legacy plaintext files detected"}
                  </p>
                  <p className="text-[12.5px] text-secondary mt-0.5 leading-relaxed">
                    A single background worker encrypts each legacy blob with a fresh DEK and swaps it atomically.
                  </p>
                </div>
                <Button
                  type="button"
                  variant="secondary"
                  data-migrate-legacy="true"
                  busy={busy || status.migrating}
                  disabled={status.migrating || saving}
                  onClick={() => void onMigrate()}
                >
                  <ShieldCheck size={14} strokeWidth={1.75} />
                  Encrypt Legacy Files
                </Button>
              </div>
            )}

            {status.migrating && (
              <p data-migration-status="running" className="text-[12.5px] text-accent animate-pulse tnum">
                Encrypting {status.legacy_plaintext_count} legacy file
                {status.legacy_plaintext_count === 1 ? "" : "s"} in the background…
              </p>
            )}
            {notice && !status.migrating && (
              <p data-encryption-notice="true" className="text-[12.5px] text-secondary">
                {notice}
              </p>
            )}
          </>
        )}
      </div>
    </SettingsSection>
  );
}

function Tile({
  icon: Icon, label, value, sub, dataAttr, dataAttr2, tone,
}: {
  icon: typeof ShieldCheck; label: string; value: string; sub: string;
  dataAttr: Record<string, string>; dataAttr2?: Record<string, string>; tone: string;
}) {
  return (
    <div className="px-1 py-1" {...dataAttr} {...dataAttr2}>
      <div className="flex items-center gap-2 mb-1.5 text-tertiary">
        <Icon size={14} strokeWidth={1.75} />
        <span className="text-[12px] font-semibold uppercase tracking-[0.08em]">{label}</span>
      </div>
      <p className={`text-[18px] font-semibold tnum leading-tight break-words ${tone}`}>{value}</p>
      <p className="text-[12px] text-secondary mt-1 break-words">{sub}</p>
    </div>
  );
}
