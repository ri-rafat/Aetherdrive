// Phase 5B versions tab inside the Details Drawer: a "Current" badge row
// plus the chronological archive (vN, size, relative date, source badge)
// with 1-click Download / Restore / Delete actions and a confirm step.
import { useCallback, useEffect, useState } from "react";
import { Download, History, RotateCcw, Trash2 } from "lucide-react";
import type { File as FileModel } from "../../api/types";
import {
  deleteVersion, listVersions, restoreVersion, versionDownloadUrl,
  type FileVersion, type VersionsPayload,
} from "../../api/files";
import { formatBytes } from "../../lib/format";
import { toast } from "../../components/Toast";
import { ConfirmModal } from "../../components/Modal";

function relTime(iso: string): string {
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) return "";
  const secs = Math.max(0, Math.round((Date.now() - then) / 1000));
  if (secs < 60) return "just now";
  const mins = Math.round(secs / 60);
  if (mins < 60) return `${mins}m ago`;
  const hrs = Math.round(mins / 60);
  if (hrs < 24) return `${hrs}h ago`;
  const days = Math.round(hrs / 24);
  if (days < 30) return `${days}d ago`;
  return new Date(iso).toLocaleDateString();
}

const SOURCE_LABEL: Record<string, string> = {
  owner: "You",
  webdav: "Sync client",
  share: "Shared",
  restore: "Restore",
};

export default function FileVersionsTab({ file }: { file: FileModel }) {
  const [payload, setPayload] = useState<VersionsPayload | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [confirm, setConfirm] = useState<{ kind: "restore" | "delete"; v: FileVersion } | null>(null);
  const [busy, setBusy] = useState(false);

  const reload = useCallback(() => {
    listVersions(file.id)
      .then((p) => { setPayload(p); setError(null); })
      .catch((e: Error) => setError(e.message));
  }, [file.id]);

  useEffect(() => { reload(); }, [reload]);

  async function runConfirm() {
    if (!confirm) return;
    setBusy(true);
    try {
      if (confirm.kind === "restore") {
        await restoreVersion(file.id, confirm.v.id);
        toast("Version restored — the current file now matches it");
      } else {
        await deleteVersion(file.id, confirm.v.id);
        toast("Version deleted");
      }
      setConfirm(null);
      reload();
      window.dispatchEvent(new Event("aetherdrive:files-changed"));
    } catch (e) {
      toast(e instanceof Error ? e.message : "Action failed", "error");
    } finally {
      setBusy(false);
    }
  }

  if (error) {
    return <p className="text-[12.5px] text-danger px-4 py-2">Versions failed to load — {error}</p>;
  }
  if (!payload) {
    return <p className="text-[12.5px] text-secondary animate-pulse px-4 py-2">Loading versions…</p>;
  }

  const current = payload.current ?? file;
  const max = payload.max_versions_per_file;

  return (
    <div data-file-versions="true" className="space-y-2">
      {/* Current row */}
      <div
        data-version-row="current"
        className="rounded-lg bg-[var(--canvas-bg)] px-3 py-2.5 flex items-center gap-2"
      >
        <History size={14} strokeWidth={1.75} className="text-accent shrink-0" />
        <div className="min-w-0 flex-1">
          <p className="text-[12.5px] font-semibold text-primary">Current version</p>
          <p className="text-[11.5px] text-secondary tnum">
            {formatBytes(current.size_bytes)} · updated {relTime(current.updated_at)}
          </p>
        </div>
        <span className="text-[10px] font-bold uppercase tracking-wider rounded-full bg-accent/15 text-accent px-2 py-0.5 shrink-0">
          Current
        </span>
      </div>

      <p className="text-[11.5px] text-tertiary px-0.5">
        {max === 0
          ? "Versioning is disabled — overwrites replace the file without history."
          : `Up to ${max} previous versions are kept automatically.`}
      </p>

      {payload.versions.length === 0 ? (
        <p className="text-[12px] text-tertiary px-0.5">No previous versions yet.</p>
      ) : (
        <ul className="space-y-1.5">
          {payload.versions.map((v) => (
            <li
              key={v.id}
              data-version-row={v.id}
              data-version-num={v.version_num}
              className="rounded-lg border border-subtle/60 px-3 py-2"
            >
              <div className="flex items-center gap-2">
                <span className="text-[12px] font-semibold text-primary tnum shrink-0">v{v.version_num}</span>
                <span className="text-[11px] text-secondary tnum truncate">
                  {formatBytes(v.size_bytes)} · {relTime(v.created_at)}
                </span>
                <span className="ml-auto text-[10px] font-semibold uppercase tracking-wider rounded-full bg-white/[0.06] text-tertiary px-1.5 py-0.5 shrink-0">
                  {SOURCE_LABEL[v.created_by] ?? v.created_by}
                </span>
              </div>
              <div className="flex items-center gap-1.5 mt-1.5">
                <a
                  href={versionDownloadUrl(file.id, v.id)}
                  download
                  className="micro inline-flex items-center gap-1 h-6 px-2 rounded-md hairline bg-surface text-[11px] text-primary hover:bg-white/5"
                >
                  <Download size={11} strokeWidth={1.8} /> Download
                </a>
                <button
                  onClick={() => setConfirm({ kind: "restore", v })}
                  className="micro inline-flex items-center gap-1 h-6 px-2 rounded-md hairline bg-surface text-[11px] text-primary hover:bg-white/5"
                >
                  <RotateCcw size={11} strokeWidth={1.8} /> Restore
                </button>
                <button
                  onClick={() => setConfirm({ kind: "delete", v })}
                  aria-label={`Delete version v${v.version_num}`}
                  className="micro inline-flex items-center gap-1 h-6 px-2 rounded-md hairline bg-surface text-[11px] text-danger hover:bg-white/5"
                >
                  <Trash2 size={11} strokeWidth={1.8} /> Delete
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}

      <ConfirmModal
        open={confirm !== null}
        title={confirm?.kind === "restore" ? `Restore version v${confirm?.v.version_num}?` : `Delete version v${confirm?.v.version_num}?`}
        message={
          confirm?.kind === "restore"
            ? "The current file content is snapshot into history first, then this version becomes the live file. Nothing is lost."
            : "This permanently deletes the archived version and frees its storage. This cannot be undone."
        }
        confirmLabel={confirm?.kind === "restore" ? "Restore" : "Delete"}
        danger={confirm?.kind === "delete"}
        busy={busy}
        onConfirm={() => void runConfirm()}
        onClose={() => setConfirm(null)}
      />
    </div>
  );
}