// Admin overview (Phase 8C-1 symmetrical KPI dashboard): four balanced
// cards — Server RAM, Disk Free, Users, Storage Used. Crisp elevated card
// surface, short non-truncating titles, one-line subtitles. Refreshes every
// 10s while visible.
import { useEffect, useState, type ReactNode } from "react";
import { Activity, Database, HardDrive, Users } from "lucide-react";
import * as adminApi from "../../api/admin";
import type { OverviewPayload } from "../../api/types";
import { formatBytes, formatUptime } from "../../lib/format";
import { Badge } from "../../components/controls";
import { getUpdateStatus, type UpdateStatusPayload } from "../../api/system";

function Card({
  icon: Icon, label, right, children,
}: {
  icon: typeof Activity;
  label: string;
  right?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section
      data-canvas-card="true"
      className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-4 flex flex-col min-w-0"
    >
      <div className="flex items-center justify-between gap-2 mb-3">
        <div className="flex items-center gap-2.5 min-w-0">
          <span className="w-8 h-8 rounded-lg bg-[var(--accent-soft)] text-[var(--accent)] grid place-items-center shrink-0">
            <Icon size={16} strokeWidth={2} />
          </span>
          <span
            data-kpi-label="true"
            className="text-[13px] font-semibold text-[var(--text-secondary)] whitespace-nowrap"
          >
            {label}
          </span>
        </div>
        {right}
      </div>
      {children}
    </section>
  );
}

function Stat({ value, tone = "" }: { value: string; tone?: string }) {
  return (
    <p className={`text-[22px] font-bold -tracking-[0.02em] tnum leading-none ${tone}`}>
      {value}
    </p>
  );
}

/** Slim meter bar — transform-scaled, 60fps safe. */
function Meter({ fraction, tone = "bg-accent" }: { fraction: number; tone?: string }) {
  return (
    <div className="mt-3 h-1.5 rounded-full bg-[var(--border-subtle)] overflow-hidden">
      <div
        className={`h-full w-full rounded-full origin-left transition-transform duration-300 ease-out ${tone}`}
        style={{ transform: `scaleX(${Math.min(Math.max(fraction, 0), 1)})` }}
      />
    </div>
  );
}

function Meta({ children }: { children: ReactNode }) {
  return <p className="text-[12.5px] text-[var(--text-secondary)] mt-2.5 leading-relaxed tnum">{children}</p>;
}

export default function AdminOverview() {
  const [data, setData] = useState<OverviewPayload | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [update, setUpdate] = useState<UpdateStatusPayload | null>(null);

  useEffect(() => {
    let alive = true;
    const load = () =>
      adminApi
        .getOverview()
        .then((d) => alive && (setData(d), setError(null)))
        .catch((e: Error) => alive && setError(e.message));
    load();
    getUpdateStatus().then((s) => alive && setUpdate(s)).catch(() => {});
    const id = setInterval(load, 10_000);
    return () => { alive = false; clearInterval(id); };
  }, []);

  if (error && !data) {
    return <p className="text-[13.5px] text-danger">Overview failed — {error}</p>;
  }
  if (!data) {
    return <p className="text-[13.5px] text-secondary animate-pulse">Loading metrics…</p>;
  }

  const { server, users, storage } = data;
  const ramUnderBudget = server.mem_alloc_mb < 60;
  const diskFraction =
    server.disk_total_bytes > 0 ? 1 - server.disk_free_bytes / server.disk_total_bytes : 0;
  const storageFraction =
    storage.allocated_bytes > 0 ? Math.min(storage.used_bytes / storage.allocated_bytes, 1) : 0;

  const latestLabel = update?.latest_version
    ? (update.latest_version.startsWith("v") ? update.latest_version : `v${update.latest_version}`)
    : "";
  return (
    <div className="space-y-4">
      {update?.update_available && (
        <a
          href="/about"
          data-update-banner="true"
          className="flex flex-wrap items-center gap-2 rounded-2xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] px-4 py-3 text-[13px] font-semibold text-[var(--accent)] hover:underline"
        >
          AetherDrive {latestLabel} is available — View update command →
        </a>
      )}
    <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4" data-kpi-grid="true">
      {/* 1 — Server RAM: memory figure + CPU/goroutines/uptime subtitle */}
      <Card
        icon={Activity}
        label="Server RAM"
        right={
          <span className="flex items-center gap-1.5 text-[12px] font-semibold uppercase tracking-wide shrink-0">
            <span className={`w-1.5 h-1.5 rounded-full ${server.wal_mode ? "bg-success" : "bg-danger"}`} />
            <span className={server.wal_mode ? "text-success" : "text-danger"}>
              {server.wal_mode ? "WAL" : "no WAL"}
            </span>
          </span>
        }
      >
        <Stat
          value={`${server.mem_alloc_mb.toFixed(1)} MB`}
          tone={ramUnderBudget ? "text-success" : "text-warning"}
        />
        <Meter fraction={server.mem_alloc_mb / 60} tone={ramUnderBudget ? "bg-success" : "bg-warning"} />
        <Meta>
          {server.cpu_count} cores · {server.goroutines} grt · up {formatUptime(server.uptime_secs)}
        </Meta>
      </Card>

      {/* 2 — Disk free */}
      <Card icon={HardDrive} label="Disk Free">
        <Stat value={formatBytes(server.disk_free_bytes)} />
        <Meter fraction={diskFraction} />
        <Meta>
          {server.disk_total_bytes > 0
            ? `of ${formatBytes(server.disk_total_bytes)} total`
            : "unavailable"}
        </Meta>
      </Card>

      {/* 3 — Users: tidy inline status pills */}
      <Card icon={Users} label="Users">
        <Stat value={String(users.total)} />
        <div className="flex flex-wrap items-center gap-1.5 mt-3">
          <Badge tone="success">{users.active} active</Badge>
          <Badge tone="accent">{users.admins} admin</Badge>
          {users.pending > 0 ? (
            <Badge tone="warning">{users.pending} pending</Badge>
          ) : (
            <Badge>0 pending</Badge>
          )}
        </div>
      </Card>

      {/* 4 — Storage used: one bold line + clean allocation subtitle */}
      <Card icon={Database} label="Storage Used">
        <Stat value={formatBytes(storage.used_bytes)} />
        <Meter fraction={storageFraction} />
        <Meta>
          of {formatBytes(storage.allocated_bytes)} allocated · {storage.unlimited_users} unlimited
        </Meta>
      </Card>
    </div>
    </div>
  );
}
