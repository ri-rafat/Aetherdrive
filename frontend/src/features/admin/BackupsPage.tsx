// Administration > Backups & maintenance (Phase 6B/6C): an admin-only intro
// banner, then three calm sections — Database snapshots (daily automatic
// backup, keep-for days, Backup Now, download/delete), an Encryption Key
// Safety reminder (metadata only — never key bytes), and Storage
// Maintenance one-click utilities (clean unfinished uploads + refresh
// storage totals). User files are NEVER duplicated by backups.
import { useCallback, useEffect, useState } from "react";
import { DatabaseBackup, Download, KeyRound, Trash2, Wrench } from "lucide-react";
import * as adminApi from "../../api/admin";
import { ApiError } from "../../api/client";
import type { BackupsPayload } from "../../api/types";
import { formatBytes } from "../../lib/format";
import { Button, TextInput, Toggle } from "../../components/controls";
import { SettingsSection, SettingRow } from "../../components/SettingsLayout";
import { toast } from "../../components/Toast";

function fmtTime(iso: string): string {
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString();
}

export default function BackupsPage() {
  const [payload, setPayload] = useState<BackupsPayload | null>(null);
  const [retention, setRetention] = useState("7");
  const [busy, setBusy] = useState<"create" | "clean" | "recalc" | null>(null);

  const load = useCallback(async () => {
    try {
      const p = await adminApi.getBackups();
      setPayload(p);
      setRetention(String(p.retention_days));
    } catch (e) {
      toast(e instanceof Error ? e.message : "backups status failed", "error");
    }
  }, []);

  useEffect(() => { void load(); }, [load]);

  const errMsg = (e: unknown, fallback: string) =>
    toast(e instanceof ApiError ? e.message : fallback, "error");

  async function onCreate() {
    setBusy("create");
    try {
      const p = await adminApi.createBackup();
      setPayload(p);
      toast("Backup created");
    } catch (e) { errMsg(e, "Backup failed"); } finally { setBusy(null); }
  }

  async function onSaveRetention() {
    const days = Number(retention);
    if (!Number.isInteger(days) || days < 1 || days > 90) {
      toast("Keep-backups days must be between 1 and 90", "error");
      return;
    }
    try {
      await adminApi.updateSettings({ backup_retention_days: days });
      toast("Backup settings saved");
      void load();
    } catch (e) { errMsg(e, "Save failed"); }
  }

  async function onToggleAuto(next: boolean) {
    try {
      await adminApi.updateSettings({ backup_auto_daily: next });
      setPayload((p) => (p ? { ...p, auto_daily: next } : p));
      toast(next ? "Daily backups enabled" : "Daily backups disabled");
    } catch (e) { errMsg(e, "Save failed"); }
  }

  async function onDelete(filename: string) {
    try {
      await adminApi.deleteBackup(filename);
      toast("Backup deleted");
      void load();
    } catch (e) { errMsg(e, "Delete failed"); }
  }

  async function onCleanTemp() {
    setBusy("clean");
    try {
      const r = await adminApi.cleanTempUploads();
      toast(`Removed ${r.files_removed} temp file${r.files_removed === 1 ? "" : "s"} · reclaimed ${formatBytes(r.bytes_reclaimed)}`);
      void load();
    } catch (e) { errMsg(e, "Clean failed"); } finally { setBusy(null); }
  }

  async function onRecalc() {
    setBusy("recalc");
    try {
      const r = await adminApi.recalculateQuotas();
      toast(`Storage totals refreshed · ${r.users_checked} checked, ${r.users_adjusted} adjusted`);
    } catch (e) { errMsg(e, "Refresh failed"); } finally { setBusy(null); }
  }

  if (!payload) {
    return <p className="text-[13.5px] text-secondary animate-pulse">Loading backups…</p>;
  }

  return (
    <div className="space-y-5" data-backups-page="true">
      {/* Admin-only intro banner — plain-English explanation of what backups
          do (and explicitly do NOT do) before any control is touched. */}
      <div
        data-backups-intro="true"
        className="rounded-xl border border-accent/25 bg-accent/[0.06] px-5 py-4"
      >
        <p className="text-[13.5px] font-semibold text-primary">For server administrators only</p>
        <p className="text-[13px] text-secondary mt-1 leading-relaxed">
          Backups save your user accounts, folder lists, share links, and settings into a small
          backup file. Your users&apos; actual uploaded files stay untouched, so backups never
          fill up your hard drive.
        </p>
      </div>

      <SettingsSection
        title="Database snapshots"
        description={`A backup of your server's accounts and settings database (${formatBytes(payload.db_size_bytes)} right now). Your users' uploaded files are never copied.`}
      >
        <SettingRow title="Daily automatic backup" description="Creates a backup automatically once a day whenever the newest copy is older than 24 hours.">
          <Toggle checked={payload.auto_daily} onChange={(v) => void onToggleAuto(v)} label="Daily automatic backup" />
        </SettingRow>
        <SettingRow title="Keep backups for (days)" description="Backups older than this many days (1–90) are removed automatically.">
          <div className="flex items-center gap-2">
            <TextInput
              aria-label="Keep backups for (days)"
              type="number"
              min={1}
              max={90}
              value={retention}
              onChange={(e) => setRetention(e.target.value)}
              className="w-24 tnum"
              data-retention-input="true"
            />
            <span className="text-[13px] text-secondary">days</span>
            <Button type="button" variant="secondary" onClick={() => void onSaveRetention()}>
              Save
            </Button>
          </div>
        </SettingRow>
        <SettingRow title="Create a backup now" description="Creates a fresh backup immediately and removes expired ones.">
          <Button type="button" busy={busy === "create"} onClick={() => void onCreate()} data-create-snapshot="true">
            <DatabaseBackup size={14} strokeWidth={1.75} />
            Backup Now
          </Button>
        </SettingRow>

        <div data-backup-list="true" className="px-5 divide-y divide-[var(--border-subtle)]">
          {payload.snapshots.length === 0 ? (
            <p className="text-[13px] text-tertiary py-2">No backups yet — create the first one above.</p>
          ) : (
            payload.snapshots.map((sn) => (
              <div
                key={sn.filename}
                data-backup-row={sn.filename}
                className="flex items-center gap-3 py-2.5"
              >
                <div className="min-w-0 flex-1">
                  <p className="text-[13px] font-medium text-primary truncate">{fmtTime(sn.created_at)}</p>
                  <p className="text-[12px] text-tertiary tnum truncate">{formatBytes(sn.size_bytes)} · {sn.filename}</p>
                </div>
                <a
                  href={adminApi.backupDownloadUrl(sn.filename)}
                  data-backup-download={sn.filename}
                  className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg text-[12.5px] font-medium text-secondary hover:text-primary hover:bg-white/5 transition-colors"
                >
                  <Download size={13} strokeWidth={1.8} />
                  Download
                </a>
                <button
                  type="button"
                  data-backup-delete={sn.filename}
                  onClick={() => void onDelete(sn.filename)}
                  aria-label={`Delete snapshot ${sn.filename}`}
                  className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg text-[12.5px] font-medium text-danger hover:bg-danger/10 transition-colors"
                >
                  <Trash2 size={13} strokeWidth={1.8} />
                  Delete
                </button>
              </div>
            ))
          )}
        </div>
      </SettingsSection>

      <section className="w-full" data-settings-section="true">
        <div className="mb-2.5">
          <h2 className="text-[14.5px] font-semibold text-[var(--text-primary)] tracking-[-0.01em]">
            Encryption key safety
          </h2>
          <p className="text-[12.5px] text-[var(--text-secondary)] mt-0.5 max-w-2xl leading-relaxed">
            Where the master encryption key lives — and why you must back it up separately.
          </p>
        </div>
        <div
          data-key-safety="true"
          className="rounded-xl border border-[color-mix(in_srgb,var(--warning)_35%,transparent)] bg-warning/[0.07] px-4 py-3.5 space-y-2"
        >
          <div className="flex items-center gap-2">
            <KeyRound size={15} strokeWidth={1.75} className="text-warning shrink-0" />
            <p className="text-[13px] font-semibold text-primary">
              Key source: {payload.key_source === "env" ? "environment variable" : "key file"}
            </p>
            <span className="text-[12px] text-secondary tnum truncate" data-key-path-hint="true">{payload.key_path_hint}</span>
          </div>
          <p className="text-[12.5px] text-secondary leading-relaxed">
            Complete disaster recovery = these database snapshots + a safe offline copy of the master key +
            an <span className="font-medium text-primary">rsync of data/storage/</span>. Losing the master key
            makes every encrypted file unrecoverable — back it up now, store it away from this server.
          </p>
        </div>
      </section>

      <SettingsSection
        title="Storage maintenance"
        description="One-click cleanup tools. Neither touches user files — they only remove leftover temporary data and fix storage counters."
      >
        <SettingRow
          title="Clean unfinished uploads"
          description={`Removes incomplete uploads that were interrupted or abandoned. Current temporary space used: ${formatBytes(payload.temp_uploads_bytes)}.`}
        >
          <Button type="button" variant="secondary" busy={busy === "clean"} onClick={() => void onCleanTemp()} data-clean-temp="true">
            <Wrench size={14} strokeWidth={1.75} />
            Clean Unfinished Uploads
          </Button>
        </SettingRow>
        <SettingRow
          title="Refresh storage totals"
          description="Recalculates each user's storage usage to fix any counting errors."
        >
          <Button type="button" variant="secondary" busy={busy === "recalc"} onClick={() => void onRecalc()} data-recalc-quotas="true">
            Refresh Storage Totals
          </Button>
        </SettingRow>
      </SettingsSection>
    </div>
  );
}
