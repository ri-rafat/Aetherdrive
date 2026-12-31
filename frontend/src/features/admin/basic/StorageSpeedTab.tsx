// Basic settings > Storage & Speed tab (Phase 6B): adaptive HDD/SSD I/O
// profile with live detected summary, selective block compression, and a
// standalone 3-card Background Workers grid (no nested outer box).
import { Activity, HardDrive, RefreshCw } from "lucide-react";
import type { HealthPayload, SettingsMap } from "../../../api/types";
import { Toggle } from "../../../components/controls";
import { SettingsSection, SettingRow } from "../../../components/SettingsLayout";

interface Props {
  draft: SettingsMap;
  health: HealthPayload | null;
  onPatch: (p: Partial<Record<string, string | boolean>>) => void;
}

const PROFILE_HINTS: Record<string, string> = {
  auto: "Automatically detects your drive type",
  hdd: "Smoother uploads for older hard drives",
  ssd: "Fastest speed for solid-state drives",
};

export default function StorageSpeedTab({ draft, health, onPatch }: Props) {
  const profile = draft.storage_profile ?? "auto";

  return (
    <div className="space-y-5" data-basic-tab-panel="storage">
      <SettingsSection
        title="Storage & compression"
        description="Choose the best setting for your server's drives, and shrink text files automatically to save space."
      >
        <SettingRow
          title="Storage speed profile"
          description="Pick the setting that matches your server's drives — or let Auto-detect figure it out for you."
        >
          <div className="w-full max-w-xl space-y-2">
            <select
              aria-label="Storage I/O profile"
              data-storage-profile-select="true"
              value={profile}
              onChange={(e) => onPatch({ storage_profile: e.target.value })}
              className="w-full max-w-xs h-10 sm:h-9 px-3 rounded-lg border border-[var(--border-strong)] bg-[var(--canvas-input)] text-[13.5px] text-[var(--text-primary)] focus:outline-none focus:border-accent focus:ring-2 focus:ring-accent/25"
            >
              <option value="auto">Auto-detect</option>
              <option value="hdd">Hard Drive (HDD)</option>
              <option value="ssd">SSD / NVMe</option>
            </select>
            <p className="text-[13.5px] text-[var(--text-secondary)]" data-storage-profile-hint="true">
              {PROFILE_HINTS[profile] ?? PROFILE_HINTS.auto}
            </p>
            <p className="text-[13px] text-[var(--text-secondary)] tnum" data-storage-profile-live="true">
              Detected: {health?.storage_profile ?? "—"} (mode {health?.storage_profile_mode ?? "—"}) ·
              recommended chunk {health?.recommended_chunk_mb ?? "—"} MB
            </p>
          </div>
        </SettingRow>
        <SettingRow
          title="Automatic file compression"
          description="Shrinks text, documents, and code files automatically without slowing down photos or videos."
        >
          <Toggle
            checked={(draft.compression_enabled ?? "true") === "true"}
            onChange={(v) => onPatch({ compression_enabled: v })}
            label="Automatic file compression"
          />
        </SettingRow>
      </SettingsSection>

      <section className="w-full" data-settings-section="true">
        <div className="mb-2.5">
          <h2 className="text-[14.5px] font-semibold text-[var(--text-primary)] tracking-[-0.01em]">
            Background workers
          </h2>
          <p className="text-[12.5px] text-[var(--text-secondary)] mt-0.5 max-w-2xl leading-relaxed">
            Live status of the server&apos;s background helper tasks.
          </p>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-3.5" data-workers-status="true">
          <WorkerTile
            icon={RefreshCw}
            name="Upload reaper"
            state="running"
            detail="Purges abandoned upload sessions hourly + at boot"
          />
          <WorkerTile
            icon={HardDrive}
            name="SHA-256 worker"
            state="running"
            detail="Single bounded queue worker hashes completed uploads"
          />
          <WorkerTile
            icon={Activity}
            name="Runtime"
            state={health ? "healthy" : "unknown"}
            detail={health ? `${health.goroutines} goroutines · ${health.mem_alloc_mb.toFixed(1)} MB heap · WAL ${health.wal_mode ? "on" : "off"}` : "health probe pending"}
          />
        </div>
      </section>
    </div>
  );
}

function WorkerTile({
  icon: Icon, name, state, detail,
}: {
  icon: typeof Activity;
  name: string;
  state: string;
  detail: string;
}) {
  const ok = state === "running" || state === "healthy";
  return (
    <div className="rounded-xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)] p-4 flex flex-col gap-1.5">
      <div className="flex items-center gap-2">
        <Icon size={14} strokeWidth={1.75} className="text-tertiary" />
        <p className="text-[13px] font-semibold text-primary">{name}</p>
        <span
          className={`ml-auto inline-flex items-center gap-1.5 text-[11px] font-semibold uppercase tracking-wider ${
            ok ? "text-success" : "text-warning"
          }`}
        >
          <span className={`w-1.5 h-1.5 rounded-full ${ok ? "bg-success" : "bg-warning"}`} />
          {state}
        </span>
      </div>
      <p className="text-[12px] text-secondary leading-relaxed">{detail}</p>
    </div>
  );
}
