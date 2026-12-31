import { Activity, Cpu, Database, MemoryStick } from "lucide-react";
import type { HealthPayload } from "../../api/types";

interface HealthCardProps {
  health: HealthPayload | null;
  error: string | null;
}

function Metric({
  icon: Icon,
  label,
  value,
  tone = "primary",
}: {
  icon: typeof Activity;
  label: string;
  value: string;
  tone?: "primary" | "success" | "danger";
}) {
  const toneClass =
    tone === "success" ? "text-success" : tone === "danger" ? "text-danger" : "text-primary";
  return (
    <div className="hairline rounded-panel bg-surface p-4 flex flex-col gap-2">
      <div className="flex items-center gap-2 text-tertiary">
        <Icon size={14} strokeWidth={1.75} />
        <span className="text-[11px] uppercase tracking-wider">{label}</span>
      </div>
      <span className={`text-[20px] font-semibold tracking-tight tnum ${toneClass}`}>{value}</span>
    </div>
  );
}

// Live system-status card proving end-to-end integration with /api/v1/health.
export default function HealthCard({ health, error }: HealthCardProps) {
  if (error) {
    return (
      <div className="hairline rounded-panel bg-surface p-6 text-danger text-[13px]">
        Health check failed — {error}
      </div>
    );
  }
  if (!health) {
    return (
      <div className="hairline rounded-panel bg-surface p-6 text-secondary text-[13px] animate-pulse">
        Contacting server…
      </div>
    );
  }

  const underBudget = health.mem_alloc_mb < 60;
  return (
    <div className="grid grid-cols-2 gap-3">
      <Metric
        icon={Activity}
        label="Status"
        value={health.status === "ok" ? "Operational" : health.status}
        tone="success"
      />
      <Metric
        icon={Database}
        label="SQLite WAL"
        value={health.wal_mode ? "WAL active" : "not WAL"}
        tone={health.wal_mode ? "success" : "danger"}
      />
      <Metric
        icon={MemoryStick}
        label="RAM (alloc)"
        value={`${health.mem_alloc_mb.toFixed(1)} MB`}
        tone={underBudget ? "success" : "danger"}
      />
      <Metric icon={Cpu} label="CPU cores" value={String(health.cpu_count)} />
    </div>
  );
}
