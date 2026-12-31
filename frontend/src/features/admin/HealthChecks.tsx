// Security & Setup Health Checks (Phase 8B calm executive panel):
// one spacious structured list from GET /api/v1/admin/health-checks with a
// compact Refresh checks button in the header. No duplicated KPI cards.
import { useEffect, useState } from "react";
import { CheckCircle2, AlertTriangle, XCircle, RefreshCw } from "lucide-react";
import * as adminApi from "../../api/admin";
import type { HealthCheckRow, HealthChecksPayload } from "../../api/types";
import { Badge, Button } from "../../components/controls";

function StatusIcon({ status }: { status: HealthCheckRow["status"] }) {
  if (status === "ok") return <CheckCircle2 size={18} strokeWidth={2} className="text-success shrink-0 mt-0.5" />;
  if (status === "warn") return <AlertTriangle size={18} strokeWidth={2} className="text-warning shrink-0 mt-0.5" />;
  return <XCircle size={18} strokeWidth={2} className="text-danger shrink-0 mt-0.5" />;
}

function tone(status: string): "success" | "warning" | "danger" {
  if (status === "ok") return "success";
  if (status === "warn") return "warning";
  return "danger";
}

export default function HealthChecks() {
  const [payload, setPayload] = useState<HealthChecksPayload | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const load = () => {
    setBusy(true);
    adminApi
      .getHealthChecks()
      .then((checks) => { setPayload(checks); setError(null); })
      .catch((e: Error) => setError(e.message))
      .finally(() => setBusy(false));
  };

  useEffect(() => {
    load();
    const id = setInterval(load, 30_000);
    return () => clearInterval(id);
  }, []);

  return (
    <section
      className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] overflow-hidden"
      data-health-checks="true"
    >
      <div className="flex flex-wrap items-center justify-between gap-3 px-4 sm:px-5 py-3.5 border-b border-[var(--border-subtle)]">
        <div className="min-w-0">
          <h2 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)]">
            Security &amp; Setup Health Checks
          </h2>
          <p className="text-[12.5px] text-[var(--text-secondary)] mt-0.5 tnum">
            {payload ? `Checked ${new Date(payload.generated_at).toLocaleString()}` : "Running checks…"}
          </p>
        </div>
        <Button variant="secondary" onClick={load} busy={busy} className="!h-8 !px-3 !text-[12.5px]">
          <RefreshCw size={13} strokeWidth={2} />
          Refresh checks
        </Button>
      </div>

      {error && (
        <div className="mx-5 mt-4 rounded-xl bg-danger/10 border border-danger/20 px-4 py-3 text-[13px] text-danger">
          Failed to load health data: {error}
        </div>
      )}

      {payload && (
        <ul>
          {payload.checks.map((c) => (
            <li
              key={c.id}
              className="flex items-start gap-3 px-4 sm:px-5 py-3.5 border-b border-[var(--border-subtle)] last:border-0"
            >
              <StatusIcon status={c.status} />
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-[13px] font-semibold text-[var(--text-primary)]">{c.title}</span>
                  <Badge tone={tone(c.status)}>{c.status}</Badge>
                </div>
                <p className="text-[13px] text-[var(--text-secondary)] mt-0.5 leading-relaxed break-words">
                  {c.detail}
                </p>
                {c.action && (
                  <p className="text-[12.5px] text-[var(--text-secondary)] mt-1.5 leading-relaxed break-words">
                    Recommendation: {c.action}
                  </p>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
