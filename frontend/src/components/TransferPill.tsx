// Floating Bottom-Right Transfer Card — ONE unified expandable card
// (toggle header + queue body in the same rounded container, so nothing
// ever overlaps the toggle). Per-file progress: % / bytes / MB/s / ETA,
// Pause / Resume / Retry / Cancel. The compact header pill appears ONLY
// while a transfer is actively uploading/queued.
import { useState } from "react";
import { Upload, X, Pause, Play, ChevronUp, ChevronDown, RotateCcw } from "lucide-react";
import { useTransfers, pause, resume, retry, cancel } from "../stores/uploads";
import { useBatchJobs, cancelBatchJob } from "../stores/uploadsBatch";
import { toast } from "./Toast";
import { formatBytes } from "../lib/format";

interface TransferPillProps { compact?: boolean; }

function pct(loaded: number, total: number): number {
  if (total <= 0) return 0;
  return Math.min(100, Math.round((loaded / total) * 100));
}

function etaLabel(secs: number | null): string {
  if (secs === null || !Number.isFinite(secs)) return "";
  if (secs < 60) return ` · ${secs}s left`;
  const m = Math.floor(secs / 60);
  return ` · ${m}m ${secs % 60}s left`;
}

function Bar({ loaded, total }: { loaded: number; total: number }) {
  return (
    <div className="w-full h-1.5 rounded-full bg-white/[0.08] overflow-hidden">
      <div
        className="h-full w-full bg-accent rounded-full origin-left transition-transform duration-200 ease-out"
        style={{ transform: `scaleX(${pct(loaded, total) / 100})` }}
      />
    </div>
  );
}

export default function TransferPill({ compact = false }: TransferPillProps) {
  const all = useTransfers();
  const batchJobs = useBatchJobs();
  const [collapsed, setCollapsed] = useState(true);
  const transfers = all.filter((t) => t.status !== "cancelled");
  const runningJobs = batchJobs.filter((j) => j.status === "running");
  const active = transfers.filter((t) => t.status === "uploading" || t.status === "queued").length + runningJobs.length;
  const done = transfers.filter((t) => t.status === "done");
  const errors = transfers.filter((t) => t.status === "error");

  if (transfers.length === 0 && batchJobs.length === 0) return null;
  if (compact && active === 0) return null;

  const totalSpeed = transfers.reduce((s, t) => s + t.speedMBps, 0);
  const totalLoaded = transfers.reduce((s, t) => s + (t.status === "done" ? t.size : t.loaded), 0)
    + batchJobs.reduce((s, j) => s + j.loadedBytes, 0);
  const totalSize = transfers.reduce((s, t) => s + t.size, 0)
    + batchJobs.reduce((s, j) => s + j.totalBytes, 0);
  const percent = pct(totalLoaded, totalSize);

  if (compact) {
    return (
      <div
        className="micro hidden sm:flex items-center gap-2 h-8 px-3 rounded-full border border-white/10 bg-white/[0.07] text-[11px] text-shell-text shrink-0"
        title="Uploads in progress"
      >
        <Upload size={13} strokeWidth={1.7} className="text-accent animate-pulse" />
        <span className="tnum">{active} active</span>
        <span className="text-shell-muted tnum">· {percent}%</span>
      </div>
    );
  }

  return (
    <div
      className="fixed bottom-4 right-4 z-[55] max-w-[calc(100vw-2rem)]"
      data-transfer-pill="true"
    >
      <div className="w-[340px] max-w-full rounded-2xl bg-elevated shadow-pop border border-subtle overflow-hidden">
        <button
          onClick={() => setCollapsed((c) => !c)}
          aria-label={collapsed ? "Show transfers" : "Hide transfers"}
          aria-expanded={!collapsed}
          className="micro w-full flex items-center gap-2.5 px-4 py-3 text-left hover:bg-white/[0.03]"
        >
          <Upload size={14} strokeWidth={1.7} className="text-accent shrink-0" />
          <span className="text-[12.5px] font-semibold text-primary tnum shrink-0">{active} active</span>
          {totalSpeed > 0 && (
            <span className="text-[11.5px] text-secondary tnum truncate">
              · {totalSpeed.toFixed(1)} MB/s
            </span>
          )}
          <span className="text-[11.5px] text-tertiary tnum ml-auto shrink-0">{percent}%</span>
          {collapsed
            ? <ChevronUp size={14} strokeWidth={1.7} className="text-tertiary shrink-0" />
            : <ChevronDown size={14} strokeWidth={1.7} className="text-tertiary shrink-0" />}
        </button>

        {!collapsed && (
          <div className="border-t border-subtle">
            <div className="px-4 py-2 border-b border-subtle flex items-center justify-between">
              <span className="text-[11px] uppercase tracking-wider text-secondary">Upload queue</span>
              <button
                onClick={() => {
                  transfers.forEach((t) => cancel(t.id));
                  batchJobs.filter((j) => j.status === "running").forEach((j) => cancelBatchJob(j.id));
                  toast("Queue cancelled");
                }}
                className="micro text-[11px] text-danger hover:text-primary"
              >
                Cancel all
              </button>
            </div>
            <div className="max-h-64 overflow-y-auto">
              {batchJobs.map((j) => (
                <div key={j.id} className="px-4 py-2.5 border-b border-subtle last:border-0">
                  <div className="flex justify-between items-start gap-2 mb-1">
                    <span className="text-[12px] truncate flex-1 text-primary" title={j.name}>{j.name}</span>
                    <span className="text-[11px] text-secondary tnum shrink-0">{pct(j.loadedBytes, j.totalBytes)}%</span>
                  </div>
                  <Bar loaded={j.loadedBytes} total={j.totalBytes} />
                  <div className="flex items-center gap-2 mt-1.5">
                    <span className="text-[12px] text-tertiary tnum flex-1 truncate">
                      {j.done} / {j.total} files · {j.failed} failed
                    </span>
                    {j.status === "running" && (
                      <button onClick={() => cancelBatchJob(j.id)} aria-label={`Cancel ${j.name}`} title="Cancel" className="micro w-6 h-6 rounded bg-white/5 text-tertiary hover:text-danger grid place-items-center">
                        <X size={12} strokeWidth={1.7} />
                      </button>
                    )}
                  </div>
                  {j.error && <div className="mt-1 text-[12px] text-danger break-words">{j.error}</div>}
                </div>
              ))}
              {transfers.filter((t) => t.status !== "done").map((t) => (
                <div key={t.id} className="px-4 py-2.5 border-b border-subtle last:border-0">
                  <div className="flex justify-between items-start gap-2 mb-1">
                    <span className="text-[12px] truncate flex-1 text-primary" title={t.name}>{t.name}</span>
                    <span className="text-[11px] text-secondary tnum shrink-0">{pct(t.loaded, t.size)}%</span>
                  </div>
                  <Bar loaded={t.loaded} total={t.size} />
                  <div className="flex items-center gap-2 mt-1.5">
                    <span className="text-[12px] text-tertiary tnum flex-1 truncate">
                      {formatBytes(t.loaded)} / {formatBytes(t.size)}
                      {t.status === "uploading" && ` · ${t.speedMBps.toFixed(1)} MB/s`}
                      {t.status === "uploading" && etaLabel(t.etaSecs)}
                    </span>
                    {t.status === "error" ? (
                      <button onClick={() => retry(t.id)} aria-label={`Retry ${t.name}`} title="Retry" className="micro w-6 h-6 rounded bg-white/5 text-secondary hover:text-primary grid place-items-center">
                        <RotateCcw size={12} strokeWidth={1.7} />
                      </button>
                    ) : t.status === "paused" ? (
                      <button onClick={() => resume(t.id)} aria-label={`Resume ${t.name}`} className="micro w-6 h-6 rounded bg-white/5 text-secondary hover:text-primary grid place-items-center">
                        <Play size={12} strokeWidth={1.7} />
                      </button>
                    ) : (
                      <button onClick={() => pause(t.id)} aria-label={`Pause ${t.name}`} className="micro w-6 h-6 rounded bg-white/5 text-secondary hover:text-primary grid place-items-center">
                        <Pause size={12} strokeWidth={1.7} />
                      </button>
                    )}
                    <button onClick={() => { cancel(t.id); toast("Cancelled " + t.name); }} aria-label={`Cancel ${t.name}`} className="micro w-6 h-6 rounded bg-white/5 text-tertiary hover:text-danger grid place-items-center">
                      <X size={12} strokeWidth={1.7} />
                    </button>
                  </div>
                  {t.error && <div className="mt-1 text-[12px] text-danger break-words">{t.error}</div>}
                </div>
              ))}
            </div>
            {done.length > 0 && (
              <div className="px-4 py-2 border-t border-subtle text-[12px] text-success font-medium">
                ✓ {done.length} uploaded
              </div>
            )}
            {errors.length > 0 && (
              <div className="px-4 py-2 border-t border-subtle text-[12px] text-danger font-medium">
                {errors.length} failed — use retry to try again
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
