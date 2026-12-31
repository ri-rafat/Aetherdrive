// PublicAboutModal — the non-removable "About AetherDrive" explorer shown on
// every public share page footer. Purely presentational: showcases the
// product, its three core promises, project links, and (when the host allows
// registration) a direct "Create your free account" CTA.
import { useEffect } from "react";
import { ExternalLink, FolderOpen, Lock, Sparkles, Zap } from "lucide-react";
import BrandLogo from "../../components/BrandLogo";
import { ABOUT_INFO } from "../../config/about";

interface Props {
  open: boolean;
  onClose: () => void;
  allowRegistration: boolean;
}

const HIGHLIGHTS = [
  { icon: Lock, title: "AES-256 Protected Storage", body: "Every file is encrypted at rest with a unique per-file key." },
  { icon: Zap, title: "Fast Zero-Load Streaming", body: "Stream and download instantly — no full-file RAM buffering." },
  { icon: Sparkles, title: "100% Private & Open Source", body: "Self-hosted under your own control, licensed MIT." },
];

export default function PublicAboutModal({ open, onClose, allowRegistration }: Props) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") onClose(); };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  if (!open) return null;

  return (
    <div
      className="fixed inset-0 z-50 grid place-items-center p-4 modal-backdrop ad-backdrop-in"
      onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}
      data-public-about-modal="true"
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label="About AetherDrive"
        className="ad-modal-in w-full max-w-[440px] rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[0_24px_64px_rgba(0,0,0,0.28)] overflow-hidden max-h-[min(90dvh,760px)] flex flex-col"
      >
        <div
          className="relative px-5 pt-5 pb-4"
          style={{ background: "linear-gradient(135deg, color-mix(in srgb, var(--accent) 22%, var(--canvas-surface)), var(--canvas-surface))" }}
        >
          <button
            onClick={onClose}
            aria-label="Close About AetherDrive"
            className="micro absolute right-3 top-3 w-8 h-8 grid place-items-center rounded-lg text-secondary hover:text-primary hover:bg-white/10"
          >
            ×
          </button>
          <div className="flex items-center gap-3">
            <BrandLogo size={40} />
            <div className="min-w-0">
              <p className="text-[16px] font-semibold tracking-[-0.01em] text-primary flex items-center gap-2">
                {ABOUT_INFO.productName}
                <span className="text-[11px] font-semibold text-secondary">v{ABOUT_INFO.version}</span>
              </p>
              <span className="mt-1 inline-flex items-center rounded-full bg-accent/15 text-accent px-2.5 py-0.5 text-[11px] font-semibold">
                Open-Source Self-Hosted Cloud
              </span>
            </div>
          </div>
          <p className="mt-3 text-[12.5px] text-secondary leading-relaxed">{ABOUT_INFO.tagline}</p>
        </div>

        <div className="flex-1 min-h-0 px-5 py-4 space-y-2.5 overflow-y-auto">
          {HIGHLIGHTS.map((h) => (
            <div key={h.title} className="flex items-start gap-3">
              <span className="w-8 h-8 rounded-xl bg-accent/10 grid place-items-center shrink-0">
                <h.icon size={15} className="text-accent" />
              </span>
              <div className="min-w-0">
                <p className="text-[13px] font-semibold text-primary">{h.title}</p>
                <p className="text-[12px] text-secondary leading-relaxed">{h.body}</p>
              </div>
            </div>
          ))}

          <div className="flex flex-wrap items-center gap-2 pt-1.5">
            <a
              href={ABOUT_INFO.website}
              target="_blank" rel="noopener noreferrer"
              className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg hairline bg-canvas/50 text-[12px] font-medium text-secondary hover:text-primary"
            >
              <ExternalLink size={12} /> Website
            </a>
            <a
              href={ABOUT_INFO.repoUrl}
              target="_blank" rel="noopener noreferrer"
              className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg hairline bg-canvas/50 text-[12px] font-medium text-secondary hover:text-primary"
            >
              <FolderOpen size={12} /> GitHub Source
            </a>
            <span className="text-[11.5px] text-tertiary">License: {ABOUT_INFO.license.replace(" License", "")}</span>
          </div>
          <p className="text-[11.5px] text-tertiary">
            Created by {ABOUT_INFO.creator} · {ABOUT_INFO.organization} · {ABOUT_INFO.supportEmail}
          </p>

          {allowRegistration && (
            <a
              href="/register"
              data-public-about-cta="true"
              className="micro mt-1 w-full h-10 rounded-xl bg-accent text-[var(--accent-fg)] text-[13px] font-semibold inline-flex items-center justify-center gap-2 hover:opacity-90"
            >
              Create your free account
            </a>
          )}
        </div>
      </div>
    </div>
  );
}
