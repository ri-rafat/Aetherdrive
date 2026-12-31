// System metrics: live telemetry from GET /api/v1/admin/overview and build
// info from GET /api/v1/health. Refreshes every 10 seconds while visible.
import { useEffect, useState } from "react";
import { BarChart3, Activity, Database, HardDrive, Clock, Server } from "lucide-react";
import * as adminApi from "../../api/admin";
import * as healthApi from "../../api/health";
import type { HealthPayload, OverviewPayload } from "../../api/types";
import { formatBytes, formatUptime } from "../../lib/format";

function MetricCard({
  icon: Icon,
  label,
  value,
  sub,
}: {
  icon: React.ElementType;
  label: string;
  value: string;
  sub: string;
}) {
  return (
    <section className="sm:col-span-1 xl:col-span-4 rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-4 flex flex-col">
      <div className="flex items-center gap-2 mb-2 text-tertiary">
        <Icon size={15} strokeWidth={1.75} />
        <span className="text-[12px] font-semibold uppercase tracking-[0.1em]">{label}</span>
      </div>
      <p className="text-[20px] font-semibold tnum leading-tight break-words">{value}</p>
      <p className="text-[12.5px] text-tertiary mt-2 tnum break-words">{sub}</p>
    </section>
  );
}

export default function SystemMetrics() {
  const [overview, setOverview] = useState<OverviewPayload | null>(null);
  const [health, setHealth] = useState<HealthPayload | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    const load = () => {
      Promise.all([adminApi.getOverview(), healthApi.getHealth()])
        .then(([ov, h]) => {
          if (!alive) return;
          setOverview(ov);
          setHealth(h);
          setError(null);
        })
        .catch((e: Error) => alive && setError(e.message));
    };
    load();
    const id = setInterval(load, 10_000);
    return () => {
      alive = false;
      clearInterval(id);
    };
  }, []);

  if (error && !overview) {
    return <p className="text-[13px] text-danger">Metrics failed — {error}</p>;
  }
  if (!overview) {
    return <p className="text-[13px] text-secondary animate-pulse">Loading system metrics…</p>;
  }

  const s = overview.server;

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-12 gap-4 w-full" data-settings-grid="metrics">
        <MetricCard
          icon={BarChart3}
          label="CPU"
          value={`${s.cpu_count} cores`}
          sub={`${s.goroutines} goroutines running`}
        />
        <MetricCard
          icon={Activity}
          label="Memory"
          value={`${s.mem_alloc_mb.toFixed(1)} MB allocated`}
          sub={`${s.mem_sys_mb.toFixed(0)} MB system · budget 60 MB idle`}
        />
        <MetricCard
          icon={Database}
          label="Database"
          value={s.wal_mode ? "SQLite WAL active" : "No WAL"}
          sub="single writer · 8 concurrent readers"
        />
        <MetricCard
          icon={HardDrive}
          label="Disk"
          value={`${formatBytes(s.disk_free_bytes)} free`}
          sub={`${formatBytes(s.disk_total_bytes)} total on data partition`}
        />
        <MetricCard
          icon={Clock}
          label="Uptime"
          value={formatUptime(s.uptime_secs)}
          sub={health?.build_time ? `build ${health.build_time}` : "build time unavailable"}
        />
        <MetricCard
          icon={Server}
          label="Storage"
          value={`${formatBytes(overview.storage.used_bytes)} used`}
          sub={`${formatBytes(overview.storage.allocated_bytes)} allocated · ${overview.storage.unlimited_users} unlimited`}
        />
      </div>
    </div>
  );
}
