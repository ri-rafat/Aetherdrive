// Activity logs: paginated real audit trail from GET /api/v1/admin/logs.
import { useCallback, useEffect, useState } from "react";
import { Activity, ChevronLeft, ChevronRight } from "lucide-react";
import * as adminApi from "../../api/admin";
import type { ActivityLogRow } from "../../api/types";
import { Button } from "../../components/controls";
import { formatDateTime } from "../../lib/format";

const PAGE_SIZE = 25;
const FILTERS = [
  { id: "", label: "All actions" },
  { id: "auth.", label: "Auth" },
  { id: "files.", label: "Files" },
  { id: "admin.", label: "Admin" },
];

export default function ActivityLogs() {
  const [logs, setLogs] = useState<ActivityLogRow[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [action, setAction] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await adminApi.getLogs({ action: action || undefined, limit: PAGE_SIZE, offset });
      setLogs(data.logs);
      setTotal(data.total);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load activity logs");
    } finally {
      setLoading(false);
    }
  }, [action, offset]);

  useEffect(() => { void load(); }, [load]);

  const start = total === 0 ? 0 : offset + 1;
  const end = Math.min(offset + PAGE_SIZE, total);

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-[12px] text-secondary">Server activity, authentication, and file events.</span>
        <div className="flex hairline rounded-lg bg-surface p-0.5">
          {FILTERS.map((f) => (
            <button
              key={f.id || "all"}
              onClick={() => { setAction(f.id); setOffset(0); }}
              className={`micro px-3 py-1.5 rounded-md text-[12px] font-medium ${
                action === f.id ? "bg-accent/15 text-accent" : "text-secondary hover:text-primary"
              }`}
            >
              {f.label}
            </button>
          ))}
        </div>
      </div>

      {error && (
        <div className="rounded-md bg-danger/10 border border-danger/20 px-3 py-2 text-[12px] text-danger">{error}</div>
      )}

      <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] overflow-x-auto">
        <table className="w-full text-left border-collapse">
          <thead>
            <tr className="text-[12px] uppercase tracking-[0.12em] text-tertiary border-b border-subtle">
              <th className="px-4 py-2.5 font-semibold">Time</th>
              <th className="px-3 py-2.5 font-semibold">User</th>
              <th className="px-3 py-2.5 font-semibold">Action</th>
              <th className="hidden md:table-cell px-3 py-2.5 font-semibold">Target</th>
              <th className="hidden lg:table-cell px-3 py-2.5 font-semibold">IP</th>
            </tr>
          </thead>
          <tbody className={loading ? "opacity-50" : ""}>
            {logs.map((log) => (
              <tr key={log.id} className="border-b border-subtle last:border-0 hover:bg-white/[0.02]">
                <td className="px-4 py-2.5 text-[12px] text-secondary tnum whitespace-nowrap">
                  {formatDateTime(log.created_at)}
                </td>
                <td className="px-3 py-2.5 text-[12px] text-primary">{log.username || "system"}</td>
                <td className="px-3 py-2.5">
                  <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-accent">
                    <Activity size={12} strokeWidth={1.8} />
                    {log.action}
                  </span>
                </td>
                <td className="hidden md:table-cell px-3 py-2.5 text-[12px] text-secondary truncate max-w-[220px]">
                  {log.target || "—"}
                </td>
                <td className="hidden lg:table-cell px-3 py-2.5 text-[12px] text-tertiary tnum">
                  {log.ip_address || "—"}
                </td>
              </tr>
            ))}
            {!loading && logs.length === 0 && (
              <tr>
                <td colSpan={5} className="px-4 py-10 text-center text-[13px] text-tertiary">
                  No activity logged for this filter.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <div className="flex items-center justify-between">
        <p className="text-[11px] text-tertiary tnum">{start}–{end} of {total}</p>
        <div className="flex gap-1.5">
          <Button variant="secondary" disabled={offset === 0} onClick={() => setOffset((o) => Math.max(0, o - PAGE_SIZE))}>
            <ChevronLeft size={14} strokeWidth={1.75} /> Prev
          </Button>
          <Button variant="secondary" disabled={end >= total} onClick={() => setOffset((o) => o + PAGE_SIZE)}>
            Next <ChevronRight size={14} strokeWidth={1.75} />
          </Button>
        </div>
      </div>
    </div>
  );
}
