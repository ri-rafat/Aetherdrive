// Phase 13: Software updates panel on About AetherDrive — live pill,
// current/latest versions, release link, and copyable 1-command updates
// for both Linux (systemd) and Docker Compose. Admins get "Check now".
import { useEffect, useState } from "react";
import { Check, Copy, ExternalLink, RefreshCw, Terminal } from "lucide-react";
import { checkForUpdate, getUpdateStatus, type UpdateStatusPayload } from "../../api/system";
import { ABOUT_INFO } from "../../config/about";
import { formatRelativeTime } from "../../lib/format";

function withV(v: string): string {
  if (!v) return "—";
  return v.startsWith("v") || v.startsWith("V") ? v : `v${v}`;
}

async function copyText(text: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    try { document.execCommand("copy"); } catch { /* noop */ }
    ta.remove();
  }
}

function CommandRow({ label, command, id, copiedId, onCopy }: {
  label: string; command: string; id: string; copiedId: string | null;
  onCopy: (id: string, text: string) => void;
}) {
  return (
    <div>
      <p className="text-[11px] font-semibold uppercase tracking-wide text-[var(--text-secondary)] mb-1.5">{label}</p>
      <div className="flex items-center gap-2 rounded-xl bg-[#0D1317] text-slate-100 border border-white/10 px-3.5 py-2.5">
        <Terminal size={14} strokeWidth={2} className="text-slate-400 shrink-0" />
        <code className="flex-1 min-w-0 text-[12px] leading-relaxed break-all select-all font-mono" data-update-command={id}>{command}</code>
        <button
          type="button"
          onClick={() => onCopy(id, command)}
          aria-label={`Copy ${label} command`}
          className="micro inline-flex items-center gap-1 h-7 px-2 rounded-lg bg-white/10 text-[11.5px] font-semibold shrink-0 hover:bg-white/20 transition-colors"
        >
          {copiedId === id ? <Check size={12} strokeWidth={2.2} /> : <Copy size={12} strokeWidth={2.2} />}
          {copiedId === id ? "Copied" : "Copy"}
        </button>
      </div>
    </div>
  );
}

export default function UpdateStatusCard({ isAdmin = false }: { isAdmin?: boolean }) {
  const [status, setStatus] = useState<UpdateStatusPayload | null>(null);
  const [checking, setChecking] = useState(false);
  const [showHowTo, setShowHowTo] = useState(false);
  const [copiedId, setCopiedId] = useState<string | null>(null);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    getUpdateStatus()
      .then((s) => { setStatus(s); if (s.update_available) setShowHowTo(true); })
      .catch((e: Error) => setErr(e.message));
  }, []);

  const checkNow = async () => {
    setChecking(true); setErr(null);
    try {
      const s = await checkForUpdate();
      setStatus(s);
      if (s.update_available) setShowHowTo(true);
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Check failed");
    } finally { setChecking(false); }
  };

  const onCopy = async (id: string, text: string) => {
    await copyText(text);
    setCopiedId(id);
    setTimeout(() => setCopiedId(null), 1800);
  };

  const available = !!status?.update_available;
  const linuxCmd = status?.update_command_linux || ABOUT_INFO.updateCommand;
  const dockerCmd = status?.update_command_docker || ABOUT_INFO.dockerUpdateCommand;
  const releaseUrl = status?.release_url || `${ABOUT_INFO.repoUrl}/releases`;
  const checkedLabel = status?.checked_at ? formatRelativeTime(status.checked_at) : "not checked yet";

  return (
    <section
      className="p-5 rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)]"
      data-update-card="true"
    >
      <div className="flex flex-wrap items-center gap-2.5">
        <h3 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)]">Software updates</h3>
        {available ? (
          <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-accent/15 text-accent" data-update-pill="available">
            Update available: {withV(status?.latest_version ?? "")}
          </span>
        ) : (
          <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-success/15 text-success" data-update-pill="uptodate">
            Up to date
          </span>
        )}
        <span className="flex-1" />
        {isAdmin && (
          <button
            type="button"
            onClick={() => void checkNow()}
            disabled={checking}
            className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg bg-accent text-[var(--accent-fg)] text-[12.5px] font-semibold hover:opacity-90 disabled:opacity-50"
            data-check-now="true"
          >
            <RefreshCw size={13} strokeWidth={2.2} className={checking ? "animate-spin" : ""} />
            {checking ? "Checking…" : "Check now"}
          </button>
        )}
      </div>

      <dl className="mt-3 space-y-1 text-[13px]">
        <div className="flex flex-wrap gap-x-4 gap-y-1">
          <p className="text-[var(--text-secondary)]">Current: <span className="font-semibold text-[var(--text-primary)] tnum" data-current-version="true">{withV(status?.current_version ?? ABOUT_INFO.version)}</span></p>
          <p className="text-[var(--text-secondary)]">Latest: <span className="font-semibold text-[var(--text-primary)] tnum" data-latest-version="true">{withV(status?.latest_version ?? "")}</span></p>
        </div>
        <p className="text-[12px] text-[var(--text-secondary)]" data-checked-at="true">
          Last checked: {checkedLabel}
          {status?.disabled ? " · update checks disabled" : ""}
        </p>
        {err && <p className="text-[12.5px] text-danger" data-update-error="true">{err}</p>}
        {status?.check_error && !status.disabled && (
          <p className="text-[12px] text-[var(--text-secondary)]" data-update-check-error="true">Check unavailable — {status.check_error}</p>
        )}
      </dl>

      <div className="mt-3 flex flex-wrap items-center gap-3">
        <a
          href={releaseUrl}
          target="_blank" rel="noopener noreferrer"
          className="inline-flex items-center gap-1.5 text-[12.5px] font-semibold text-[var(--accent)] hover:underline"
          data-release-notes-link="true"
        >
          View release notes <ExternalLink size={12} strokeWidth={2} />
        </a>
        <button
          type="button"
          onClick={() => setShowHowTo((v) => !v)}
          aria-expanded={showHowTo}
          className="text-[12.5px] font-semibold text-[var(--accent)] hover:underline"
          data-how-to-toggle="true"
        >
          {showHowTo ? "Hide update commands" : "How to update"}
        </button>
      </div>

      {status?.release_notes && (
        <p className="mt-3 text-[12.5px] leading-relaxed text-[var(--text-secondary)] whitespace-pre-line" data-release-notes="true">{status.release_notes}</p>
      )}

      {(available || showHowTo) && (
        <div className="mt-4 space-y-3" data-how-to-update="true">
          <CommandRow label="Linux (systemd)" command={linuxCmd} id="linux" copiedId={copiedId} onCopy={(id, t) => void onCopy(id, t)} />
          <CommandRow label="Docker Compose" command={dockerCmd} id="docker" copiedId={copiedId} onCopy={(id, t) => void onCopy(id, t)} />
        </div>
      )}
    </section>
  );
}
