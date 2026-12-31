// ShareAnalyticsDrawer — right-side analytics panel for one share.
// Auto-refreshes every 5s while open. 4 KPI tiles (Live Now, Total
// Downloads with limit bar, Page Views, Data Transferred) + a recent
// activity log with human-parsed user agents.
import { useCallback, useEffect, useState } from "react";
import { Activity, Database, Download, Eye, X } from "lucide-react";
import * as sharesApi from "../../api/shares";
import type { ShareAnalytics } from "../../api/types";
import { formatBytes, formatDateTime } from "../../lib/format";
import { parseUA } from "./parseUA";

interface ShareAnalyticsDrawerProps {
  shareId: string;
  onClose: () => void;
}

export default function ShareAnalyticsDrawer({ shareId, onClose }: ShareAnalyticsDrawerProps) {
  const [data, setData] = useState<ShareAnalytics | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      setData(await sharesApi.getShareAnalytics(shareId));
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "analytics failed");
    }
  }, [shareId]);

  useEffect(() => {
    void load();
    const t = setInterval(() => void load(), 5000); // live refresh
    return () => clearInterval(t);
  }, [load]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const limitPct = data && data.max_downloads > 0
    ? Math.min(100, Math.round((data.downloads / data.max_downloads) * 100))
    : null;

  return (
    <aside
      className="fixed right-2 top-[64px] bottom-2 z-40 w-[420px] max-w-[calc(100vw-1rem)] rounded-2xl hairline bg-elevated shadow-pop flex flex-col overflow-hidden"
      aria-label="Share analytics"
      data-share-analytics="true"
    >
      <div className="flex items-center justify-between px-4 py-3 border-b border-subtle">
        <span className="text-[12px] font-semibold uppercase tracking-[0.14em] text-tertiary">
          Share analytics · live
        </span>
        <button
          onClick={onClose}
          aria-label="Close analytics"
          className="micro w-7 h-7 grid place-items-center rounded-lg text-tertiary hover:text-primary hover:bg-white/5"
        >
          <X size={14} strokeWidth={1.8} />
        </button>
      </div>

      <div className="flex-1 overflow-y-auto p-4 space-y-4">
        {error && <p className="text-[13px] text-danger">{error}</p>}
        {!data && !error && <p className="text-[13px] text-secondary animate-pulse">Loading analytics…</p>}

        {data && (
          <>
            <div className="grid grid-cols-2 gap-2.5" data-analytics-kpis="true">
              <Kpi
                icon={Activity}
                label="Live now"
                value={String(data.active_downloads)}
                sub={data.active_downloads > 0 ? "downloading right now" : "idle"}
                tone={data.active_downloads > 0 ? "text-success" : "text-primary"}
                pulse={data.active_downloads > 0}
              />
              <Kpi
                icon={Download}
                label="Total downloads"
                value={String(data.downloads)}
                sub={data.max_downloads > 0 ? `limit ${data.max_downloads}` : "unlimited"}
                tone="text-primary"
              />
              <Kpi icon={Eye} label="Page views" value={String(data.views)} sub={`${data.unique_ips} unique IPs`} tone="text-primary" />
              <Kpi
                icon={Database}
                label="Data transferred"
                value={formatBytes(data.total_bytes_served)}
                sub={data.last_accessed_at ? `last access ${formatDateTime(data.last_accessed_at)}` : "no access yet"}
                tone="text-primary"
              />
            </div>

            {limitPct != null && (
              <div data-analytics-limit-bar="true" className="rounded-xl border border-subtle bg-canvas/40 px-4 py-3">
                <div className="flex items-center justify-between text-[12px] text-secondary mb-1.5">
                  <span>Download limit used</span>
                  <span className="tnum">{limitPct}%</span>
                </div>
                <div className="w-full h-[4px] rounded-full bg-white/10 overflow-hidden">
                  <div
                    className={`h-full rounded-full origin-left transition-transform duration-300 ${limitPct >= 100 ? "bg-danger" : "bg-accent"}`}
                    style={{ transform: `scaleX(${limitPct / 100})`, width: "100%" }}
                  />
                </div>
              </div>
            )}

            <div>
              <p className="text-[12px] font-semibold uppercase tracking-[0.14em] text-tertiary mb-2">
                Recent activity
              </p>
              {data.events.length === 0 ? (
                <p className="text-[12.5px] text-tertiary">No activity recorded yet.</p>
              ) : (
                <div className="space-y-1.5" data-analytics-events="true">
                  {data.events.map((ev, i) => (
                    <div
                      key={i}
                      className="rounded-lg border border-subtle bg-canvas/40 px-3 py-2 flex items-center gap-2.5"
                    >
                      <span
                        className={`text-[10px] font-semibold uppercase tracking-wider rounded-full px-1.5 py-0.5 shrink-0 ${
                          ev.event_type === "download"
                            ? "bg-accent/15 text-accent"
                            : ev.event_type === "upload"
                              ? "bg-success/15 text-success"
                              : "bg-white/10 text-secondary"
                        }`}
                      >
                        {ev.event_type}
                      </span>
                      <div className="min-w-0 flex-1">
                        <p className="text-[12px] text-primary truncate">{parseUA(ev.user_agent)}</p>
                        <p className="text-[11px] text-tertiary tnum truncate">
                          {ev.ip_address || "—"} · {formatBytes(ev.bytes_transferred)} · {formatDateTime(ev.created_at)}
                        </p>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </>
        )}
      </div>
    </aside>
  );
}

function Kpi({ icon: Icon, label, value, sub, tone, pulse }: {
  icon: typeof Eye; label: string; value: string; sub: string; tone: string; pulse?: boolean;
}) {
  return (
    <div className="rounded-xl border border-subtle bg-canvas/40 px-4 py-3">
      <div className="flex items-center gap-1.5 text-tertiary text-[11px] font-semibold uppercase tracking-[0.08em]">
        <Icon size={12} />
        {label}
        {pulse && <span className="w-1.5 h-1.5 rounded-full bg-success animate-pulse ml-auto" />}
      </div>
      <p className={`text-[20px] font-semibold tnum mt-1 ${tone}`}>{value}</p>
      <p className="text-[11.5px] text-secondary mt-0.5 truncate">{sub}</p>
    </div>
  );
}