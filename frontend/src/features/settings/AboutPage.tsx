// About AetherDrive (Phase 9A sleek product showcase) — 4 compact blocks:
// 1. Hero showcase (gradient banner + solid feature strip)
// 2. Admin-only runtime telemetry
// 3. Creator & maintainer credits
// 4. Admin-only one-command Linux deploy terminal
import { useEffect, useState } from "react";
import {
  Building2, Check, Copy, Cpu, GitBranch, Globe, HardDrive, Mail,
  ShieldCheck, Terminal, User,
} from "lucide-react";
import BrandLogo from "../../components/BrandLogo";
import { getHealth } from "../../api/health";
import type { HealthPayload } from "../../api/types";
import { ABOUT_INFO } from "../../config/about";
import { useAuth } from "../../stores/auth";
import UpdateStatusCard from "./UpdateStatusCard";

const FEATURES = [
  { icon: ShieldCheck, label: "AES-256 Protected Storage" },
  { icon: HardDrive, label: "Adaptive HDD/SSD Engine" },
  { icon: Globe, label: "100% Self-Hosted & Open" },
];

const CREDITS = [
  { icon: User, label: "Creator", value: ABOUT_INFO.creator },
  { icon: Building2, label: "Organization", value: ABOUT_INFO.organization },
  { icon: ShieldCheck, label: "Role", value: ABOUT_INFO.role },
  { icon: Globe, label: "Website", href: ABOUT_INFO.website, value: ABOUT_INFO.website },
  { icon: GitBranch, label: "GitHub Repository", href: ABOUT_INFO.repoUrl, value: ABOUT_INFO.repoUrl },
  { icon: Mail, label: "Support Email", href: `mailto:${ABOUT_INFO.supportEmail}`, value: ABOUT_INFO.supportEmail },
];

export default function AboutPage({ isAdmin = false }: { isAdmin?: boolean }) {
  const { status } = useAuth();
  const siteName = status?.site_name || ABOUT_INFO.productName;
  const [health, setHealth] = useState<HealthPayload | null>(null);
  const [healthErr, setHealthErr] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    getHealth()
      .then((h) => { setHealth(h); setHealthErr(null); })
      .catch((e: Error) => setHealthErr(e.message));
  }, []);

  const copyInstall = async () => {
    try {
      await navigator.clipboard.writeText(ABOUT_INFO.installCommand);
    } catch {
      const ta = document.createElement("textarea");
      ta.value = ABOUT_INFO.installCommand;
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.appendChild(ta);
      ta.select();
      try { document.execCommand("copy"); } catch { /* noop */ }
      ta.remove();
    }
    setCopied(true);
    setTimeout(() => setCopied(false), 1800);
  };

  const formatBuildTime = (iso: string | undefined): string => {
    if (!iso) return "Loading…";
    try {
      const d = new Date(iso);
      const date = d.toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" });
      const time = d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
      return `${date} · ${time}`;
    } catch { return iso; }
  };

  return (
    <div className="w-full space-y-5" data-about-page="true">
      {/* ── Block 1: Hero Showcase ── */}
      <section
        className="rounded-2xl overflow-hidden bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)]"
        data-about-hero="true"
      >
        <div className="relative overflow-hidden bg-gradient-to-br from-[var(--shell-header-bg)] via-[var(--shell-header-bg)] to-[var(--accent)] text-white px-6 py-5">
          <span
            aria-hidden="true"
            className="pointer-events-none absolute -top-20 -right-16 w-64 h-64 rounded-full"
            style={{ background: "radial-gradient(circle, rgba(255,255,255,0.18), transparent 65%)" }}
          />
          <div className="relative flex flex-wrap items-start gap-3.5">
            <span className="w-11 h-11 rounded-xl grid place-items-center bg-white/15 border border-white/25 shrink-0">
              <BrandLogo size={28} />
            </span>
            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-2">
                <h2 className="text-[22px] font-bold tracking-[-0.02em] leading-tight text-white truncate">
                  {siteName}
                </h2>
                <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-white/15 text-white border border-white/20">
                  v{ABOUT_INFO.version}
                </span>
                <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-white/15 text-white border border-white/20">
                  MIT Open Source
                </span>
              </div>
              <p className="text-[13px] text-white/85 mt-1 max-w-xl leading-relaxed">
                {ABOUT_INFO.tagline}
              </p>
            </div>
          </div>
        </div>
        <div className="px-6 py-3.5 bg-[var(--canvas-surface)] space-y-3">
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            {FEATURES.map(({ icon: Icon, label }) => (
              <div key={label} className="flex items-center gap-2.5 min-w-0">
                <span className="w-8 h-8 rounded-full bg-[var(--accent-soft)] text-[var(--accent)] grid place-items-center shrink-0">
                  <Icon size={15} strokeWidth={2} />
                </span>
                <span className="text-[12.5px] font-semibold text-[var(--text-primary)] leading-snug">{label}</span>
              </div>
            ))}
          </div>
          <div
            className="flex flex-wrap gap-x-3 gap-y-1 pt-2.5 border-t border-[var(--border-subtle)] text-[11px] font-medium text-[var(--text-secondary)]"
            data-about-stack="true"
          >
            {["Single Go Binary", "Zero-RAM Streaming", "AES-256-GCM", "SQLite WAL"].map((s) => (
              <span key={s}>{s}</span>
            ))}
          </div>
        </div>
      </section>

      {/* ── Block 2: Live Runtime Telemetry (Admin only) ── */}
      {isAdmin && (
        <section className="space-y-2.5" data-about-runtime="true">
          <h3 className="text-[11.5px] font-bold uppercase tracking-[0.1em] text-[var(--text-secondary)] px-1">
            Live Runtime Telemetry
          </h3>
          {healthErr && (
            <p className="text-[12.5px] text-danger px-1" data-about-health-error="true">
              Health data unavailable: {healthErr}
            </p>
          )}
          <dl className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div className="p-4 rounded-xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)]">
              <dt className="flex items-center gap-1.5 text-[11.5px] font-semibold uppercase tracking-wide text-[var(--text-secondary)]">
                <Terminal size={13} strokeWidth={2} /> Build Version
              </dt>
              <dd className="mt-1.5">
                <p className="text-[16px] font-bold text-[var(--text-primary)] tnum leading-tight">
                  v{health?.version ?? ABOUT_INFO.version}
                </p>
                <p
                  className="text-[12.5px] font-medium text-[var(--text-secondary)] mt-0.5 tnum"
                  data-about-build-time="true"
                  title={health?.build_time ?? undefined}
                >
                  {formatBuildTime(health?.build_time)}
                </p>
              </dd>
            </div>
            <div className="p-4 rounded-xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)]">
              <dt className="flex items-center gap-1.5 text-[11.5px] font-semibold uppercase tracking-wide text-[var(--text-secondary)]">
                <Cpu size={13} strokeWidth={2} /> Engine Runtime
              </dt>
              <dd className="mt-1.5">
                <p className="text-[16px] font-bold text-[var(--text-primary)] tnum leading-tight">
                  {health?.go_version ?? "—"}
                </p>
                <p className="text-[12.5px] font-medium text-[var(--text-secondary)] mt-0.5">
                  Single static binary
                </p>
              </dd>
            </div>
            <div className="p-4 rounded-xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)]">
              <dt className="flex items-center gap-1.5 text-[11.5px] font-semibold uppercase tracking-wide text-[var(--text-secondary)]">
                <HardDrive size={13} strokeWidth={2} /> Storage Engine
              </dt>
              <dd className="mt-1.5">
                <p className="text-[16px] font-bold text-[var(--text-primary)] tnum leading-tight">
                  {health ? (health.wal_mode ? "SQLite WAL" : "SQLite") : "—"}
                </p>
                <p className="text-[12.5px] font-medium text-[var(--text-secondary)] mt-0.5">
                  Auto HDD/SSD profile
                </p>
              </dd>
            </div>
          </dl>
        </section>
      )}

      {/* ── Block 3: Crafted & Maintained By ── */}
      <section
        className="p-5 rounded-2xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)]"
        data-about-credits="true"
      >
        <h3 className="text-[14.5px] font-semibold tracking-[-0.01em] text-[var(--text-primary)] mb-3">
          Crafted &amp; Maintained By
        </h3>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
          {CREDITS.map(({ icon: Icon, label, href, value }) => (
            <div
              key={label}
              className="flex items-center gap-3 px-3.5 py-2.5 rounded-xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)]"
            >
              <span className="w-8 h-8 rounded-lg bg-[var(--accent-soft)] text-[var(--accent)] grid place-items-center shrink-0">
                <Icon size={15} strokeWidth={2} />
              </span>
              <div className="min-w-0 flex-1">
                <p className="text-[11px] font-semibold uppercase tracking-wide text-[var(--text-secondary)]">
                  {label}
                </p>
                {href ? (
                  <a
                    href={href}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-[13px] font-semibold text-[var(--accent)] hover:underline truncate block mt-0.5"
                  >
                    {value}
                  </a>
                ) : (
                  <p className="text-[13px] font-semibold text-[var(--text-primary)] truncate mt-0.5">
                    {value}
                  </p>
                )}
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* ── Block 3b: Software updates (everyone) ── */}
      <UpdateStatusCard isAdmin={isAdmin} />

      {/* ── Block 4: Server Deployment & Updates (Admin only) ── */}
      {isAdmin && (
        <section className="space-y-2.5" data-about-deploy="true">
          <h3 className="text-[11.5px] font-bold uppercase tracking-[0.1em] text-[var(--text-secondary)] px-1">
            Server Deployment &amp; Updates
          </h3>
          <div
            className="rounded-2xl bg-[#0D1317] text-slate-100 border border-white/10 overflow-hidden"
            data-about-terminal="true"
          >
            <div className="flex items-center gap-3 px-4 py-2.5 border-b border-white/10">
              <span className="flex items-center gap-1.5 shrink-0" aria-hidden="true">
                <span className="w-2.5 h-2.5 rounded-full bg-[#FF5F57]" />
                <span className="w-2.5 h-2.5 rounded-full bg-[#FEBC2E]" />
                <span className="w-2.5 h-2.5 rounded-full bg-[#28C840]" />
              </span>
              <span className="text-[12.5px] font-semibold text-slate-300 truncate flex-1">
                Linux One-Command Install
              </span>
              <button
                type="button"
                onClick={() => void copyInstall()}
                aria-label="Copy install command"
                className="micro inline-flex items-center gap-1.5 h-7 px-2.5 rounded-lg bg-white/10 text-slate-100 text-[12px] font-semibold shrink-0 hover:bg-white/20 transition-colors"
              >
                {copied ? <Check size={13} strokeWidth={2.2} /> : <Copy size={13} strokeWidth={2.2} />}
                {copied ? "Copied" : "Copy"}
              </button>
            </div>
            <div className="flex items-start gap-3 px-4 py-3">
              <Terminal size={16} strokeWidth={2} className="text-slate-400 shrink-0 mt-0.5" />
              <code
                className="flex-1 min-w-0 text-[12.5px] leading-relaxed text-slate-100 break-all select-all font-mono"
                data-about-install-command="true"
              >
                {ABOUT_INFO.installCommand}
              </code>
            </div>
          </div>
        </section>
      )}
    </div>
  );
}
