// Phase 13/15: Software updates centre on About AetherDrive — graphical
// status hero, version telemetry tiles, clean structured release
// highlights (never raw Markdown), and a tabbed Linux/Docker update
// command drawer. Admins get "Check for updates" (POST is admin-only).
import { useEffect, useState } from "react";
import { ArrowRight, Check, ChevronDown, Copy, ExternalLink, RefreshCw, ShieldCheck, Sparkles, Terminal } from "lucide-react";
import { checkForUpdate, getUpdateStatus, type UpdateStatusPayload } from "../../api/system";
import { ABOUT_INFO } from "../../config/about";
import { formatDate, formatRelativeTime } from "../../lib/format";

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

type TabId = "linux" | "docker";

export default function UpdateStatusCard({ isAdmin = false }: { isAdmin?: boolean }) {
  const [status, setStatus] = useState<UpdateStatusPayload | null>(null);
  const [checking, setChecking] = useState(false);
  const [showHowTo, setShowHowTo] = useState(false);
  const [showHighlights, setShowHighlights] = useState(false);
  const [tab, setTab] = useState<TabId>("linux");
  const [copied, setCopied] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const applyStatus = (s: UpdateStatusPayload) => {
    setStatus(s);
    if (s.update_available) { setShowHowTo(true); setShowHighlights(true); }
  };

  useEffect(() => {
    getUpdateStatus().then(applyStatus).catch((e: Error) => setErr(e.message));
  }, []);

  const checkNow = async () => {
    setChecking(true); setErr(null);
    try {
      applyStatus(await checkForUpdate());
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Check failed");
    } finally { setChecking(false); }
  };

  const onCopy = async (text: string) => {
    await copyText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 1800);
  };

  const available = !!status?.update_available;
  const loaded = status !== null;
  const current = withV(status?.current_version || ABOUT_INFO.version);
  const latest = withV(status?.latest_version ?? "");
  const linuxCmd = status?.update_command_linux || ABOUT_INFO.updateCommand;
  const dockerCmd = status?.update_command_docker || ABOUT_INFO.dockerUpdateCommand;
  const activeCmd = tab === "linux" ? linuxCmd : dockerCmd;
  const releaseUrl = status?.release_url || `${ABOUT_INFO.repoUrl}/releases`;
  const checkedLabel = status?.checked_at ? `Checked ${formatRelativeTime(status.checked_at)}` : "Not checked yet";
  const summary = status?.release_summary?.trim() ?? "";
  const highlights = (status?.release_highlights ?? []).filter(Boolean);
  const hasDetails = !!(summary || highlights.length);

  const checkButton = (label: string) => (
    <button type="button" onClick={() => void checkNow()} disabled={checking}
      className="micro ad-press inline-flex items-center gap-1.5 h-8 px-3 rounded-lg bg-accent text-[var(--accent-fg)] text-[12.5px] font-semibold hover:opacity-90 disabled:opacity-50 shrink-0" data-check-now="true">
      <RefreshCw size={13} strokeWidth={2.2} className={checking ? "animate-spin" : ""} />
      {checking ? "Checking…" : label}
    </button>
  );
  const githubLink = (
    <a
      href={releaseUrl}
      target="_blank" rel="noopener noreferrer"
      className="micro ad-press inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-[var(--border-subtle)] bg-[var(--canvas-surface)] text-[12.5px] font-semibold text-[var(--text-primary)] hover:bg-[var(--accent-soft)] shrink-0"
      data-release-notes-link="true"
    >
      GitHub Release <ExternalLink size={12} strokeWidth={2} />
    </a>
  );

  return (
    <section className="p-5 rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)]" data-update-card="true">
      <h3 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)]">Software updates</h3>

      {!loaded ? (
        <div className="mt-3 rounded-xl bg-[var(--accent-soft)] border border-[var(--border-subtle)] p-4 flex items-center gap-3" data-update-hero="loading">
          <span className="w-10 h-10 rounded-full grid place-items-center shrink-0 bg-[var(--accent-soft)] text-[var(--accent)] ring-4 ring-[var(--accent-soft)]">
            <RefreshCw size={18} className="animate-spin" />
          </span>
          <div className="min-w-0">
            <p className="text-[14px] font-bold text-[var(--text-primary)]">Checking for updates…</p>
            <p className="text-[12px] text-[var(--text-secondary)]">Contacting GitHub for the latest stable release</p>
          </div>
        </div>
      ) : available ? (
        <div className="mt-3 rounded-xl bg-[var(--accent-soft)] border border-[var(--accent)]/30 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3" data-update-hero="available">
          <div className="flex items-center gap-3 min-w-0">
            <span className="w-10 h-10 rounded-full grid place-items-center shrink-0 bg-[var(--accent)]/15 text-[var(--accent)] ring-4 ring-[var(--accent)]/10" data-update-pill="available">
              <Sparkles size={19} strokeWidth={2} />
            </span>
            <div className="min-w-0">
              <p className="text-[14px] font-bold tracking-[-0.01em] text-[var(--text-primary)]">New version available</p>
              <p className="mt-0.5 flex flex-wrap items-center gap-1.5 text-[12px] text-[var(--text-secondary)]">
                <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-[var(--canvas-surface)] border border-[var(--border-subtle)] font-semibold">
                  <span className="line-through opacity-60 tnum">{current}</span>
                  <ArrowRight size={11} strokeWidth={2.2} />
                  <span className="text-[var(--accent)] tnum" data-latest-version="true">{latest}</span>
                </span>
                {status?.published_at ? <span>Released {formatDate(status.published_at)}</span> : null}
                <span data-checked-at="true">{checkedLabel}</span>
              </p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2 shrink-0">
            {isAdmin ? checkButton("Check again") : null}
            {githubLink}
          </div>
        </div>
      ) : (
        <div className="mt-3 rounded-xl bg-emerald-500/[0.08] border border-emerald-500/20 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3" data-update-hero="uptodate">
          <div className="flex items-center gap-3 min-w-0">
            <span className="w-10 h-10 rounded-full grid place-items-center shrink-0 bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 ring-4 ring-emerald-500/10" data-update-pill="uptodate">
              <ShieldCheck size={19} strokeWidth={2} />
            </span>
            <div className="min-w-0">
              <p className="text-[14px] font-bold tracking-[-0.01em] text-[var(--text-primary)]">AetherDrive is up to date</p>
              <p className="text-[12px] text-[var(--text-secondary)] mt-0.5">
                Running <span className="font-semibold text-[var(--text-primary)] tnum">{current}</span>
                {" · "}<span data-checked-at="true">{checkedLabel}</span>
                {status?.disabled ? " · update checks disabled" : ""}
              </p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2 shrink-0">
            {isAdmin ? checkButton("Check for updates") : githubLink}
          </div>
        </div>
      )}

      <dl className="mt-3 grid grid-cols-1 sm:grid-cols-3 gap-2.5" data-version-tiles="true">
        {[
          ["Installed Version", <span data-current-version="true" key="i">{current}</span>],
          ["Latest Stable", <span data-latest-version-tile="true" key="l">{status?.latest_version ? latest : "—"}</span>],
          ["Release Channel", "GitHub Official"],
        ].map(([label, value]) => (
          <div key={label as string} className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] px-3.5 py-3 min-w-0">
            <dt className="text-[11px] font-semibold uppercase tracking-wide text-[var(--text-secondary)]">{label}</dt>
            <dd className="mt-1 text-[13.5px] font-semibold text-[var(--text-primary)] tnum truncate">{value}</dd>
          </div>
        ))}
      </dl>

      {err && <p className="mt-2 text-[12.5px] text-danger" data-update-error="true">{err}</p>}
      {status?.check_error && !status.disabled && (
        <p className="mt-2 text-[12px] text-[var(--text-secondary)]" data-update-check-error="true">Check unavailable — {status.check_error}</p>
      )}

      {hasDetails && (
        <div className="mt-3">
          <button
            type="button"
            onClick={() => setShowHighlights((v) => !v)}
            aria-expanded={showHighlights}
            className="micro ad-press inline-flex items-center gap-1.5 text-[12.5px] font-semibold text-[var(--accent)] hover:underline"
            data-highlights-toggle="true"
          >
            {`What's in ${latest !== "—" ? latest : current}`}
            <ChevronDown size={13} strokeWidth={2.2} className={`transition-transform ${showHighlights ? "rotate-180" : ""}`} />
          </button>
          {showHighlights && (
            <div className="mt-2.5 space-y-2.5" data-release-highlights="true" data-release-notes="true">
              {summary && (
                <p className="text-[13px] leading-relaxed text-[var(--text-primary)]" data-release-summary="true">{summary}</p>
              )}
              {highlights.length > 0 && (
                <ul className="space-y-1.5">
                  {highlights.map((h, i) => (
                    <li key={i} className="flex items-start gap-2 text-[12.5px] leading-relaxed text-[var(--text-secondary)]">
                      <Check size={14} strokeWidth={2.4} className="text-emerald-500 shrink-0 mt-px" />
                      <span className="min-w-0">{h}</span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </div>
      )}

      <div className="mt-3">
        <button
          type="button"
          onClick={() => setShowHowTo((v) => !v)}
          aria-expanded={showHowTo}
          className="micro ad-press inline-flex items-center gap-1.5 text-[12.5px] font-semibold text-[var(--accent)] hover:underline"
          data-how-to-toggle="true"
        >
          {showHowTo ? "Hide update commands" : "How to update"}
          <ChevronDown size={13} strokeWidth={2.2} className={`transition-transform ${showHowTo ? "rotate-180" : ""}`} />
        </button>
      </div>

      {showHowTo && (
        <div className="mt-3" data-how-to-update="true">
          <div className="inline-flex rounded-lg border border-[var(--border-subtle)] bg-[var(--canvas-bg)] p-1 gap-1" role="tablist" aria-label="Update method">
            {([["linux", "Linux (systemd)"], ["docker", "Docker Compose"]] as [TabId, string][]).map(([id, label]) => (
              <button key={id} type="button" role="tab" aria-selected={tab === id} onClick={() => { setTab(id); setCopied(false); }}
                className={`micro ad-press h-7 px-2.5 rounded-md text-[12px] font-semibold transition-colors ${tab === id ? "bg-accent text-[var(--accent-fg)]" : "text-[var(--text-secondary)] hover:text-[var(--text-primary)]"}`} data-update-tab={id}>
                {label}
              </button>
            ))}
          </div>
          <div className="mt-2.5 flex items-center gap-2 rounded-xl bg-[#0D1317] text-slate-100 border border-white/10 px-4 py-3">
            <Terminal size={14} strokeWidth={2} className="text-slate-400 shrink-0" />
            <code className="flex-1 min-w-0 text-[12px] leading-relaxed break-all select-all font-mono" data-update-command={tab}>{activeCmd}</code>
            <button type="button" onClick={() => void onCopy(activeCmd)} aria-label={`Copy ${tab === "linux" ? "Linux" : "Docker Compose"} command`}
              className="micro ad-press inline-flex items-center gap-1 h-7 px-2 rounded-lg bg-white/10 text-[11.5px] font-semibold shrink-0 hover:bg-white/20 transition-colors" data-copy-update="true">
              {copied ? <Check size={12} strokeWidth={2.2} /> : <Copy size={12} strokeWidth={2} />}
              {copied ? "Copied!" : "Copy"}
            </button>
          </div>
          <p className="mt-2 text-[11.5px] text-[var(--text-secondary)]">
            {tab === "linux" ? "Replaces only the binary — data, encryption key, and config are preserved." : "Pulls the latest image and recreates the container."}
          </p>
        </div>
      )}
    </section>
  );
}
