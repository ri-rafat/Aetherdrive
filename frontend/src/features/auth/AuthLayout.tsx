// Symmetrical zero-collision login stage (Phase 10B): one centered
// 2-column architectural stage. The left showcase holds all brand/trust
// content plus a dedicated in-flow cloud-vault diagram (never an absolute
// layer behind text); the right column floats the curved sign-in card.
import type { ReactNode } from "react";
import { Lock, ShieldCheck, Zap } from "lucide-react";
import BrandLogo from "../../components/BrandLogo";
import AuthCloudArtwork from "../../components/AuthCloudArtwork";
import { useAuth } from "../../stores/auth";

interface AuthLayoutProps {
  title: string;
  subtitle?: string;
  brand?: string;
  siteTagline?: string;
  children: ReactNode;
  footer?: ReactNode;
}

const HEADLINE = "Your personal cloud, protected like a vault.";
const SUBTITLE =
  "Private storage built for speed and peace of mind — automatic AES-256 encryption, effortless sharing, and total control.";

const TRUST = [
  { icon: ShieldCheck, label: "AES-256 Locked" },
  { icon: Lock, label: "Zero Tracking" },
  { icon: Zap, label: "Direct Streaming" },
];

export default function AuthLayout({ title, subtitle, brand, children, footer }: AuthLayoutProps) {
  const { status } = useAuth();
  const siteName = status?.site_name || brand || "AetherDrive";

  return (
    <div
      className="auth-shell relative box-border min-h-screen lg:h-screen lg:overflow-hidden flex items-center justify-center"
      data-auth-split="true"
    >
      {/* Phase 11B: soft atmospheric cloud silhouettes anchored to the corners
          (decorative only — low opacity, never behind text contrast). */}
      <div
        aria-hidden="true"
        data-auth-cloud-backdrop="true"
        className="pointer-events-none absolute inset-0 overflow-hidden select-none text-white"
      >
        <svg
          viewBox="0 0 600 300" fill="currentColor"
          className="absolute -top-14 -left-24 w-[620px] max-w-[88vw] opacity-[0.07]"
        >
          <path d="M104 248c-46 0-82-34-82-76 0-38 30-69 68-74 16-48 63-82 118-82 62 0 114 42 128 101 44 5 80 42 80 86 0 26-17 45-47 45H104Z" />
          <path d="M352 286c-32 0-56-23-56-52 0-26 20-47 46-50 11-33 43-56 80-56 42 0 77 29 86 69 30 4 52 29 52 59 0 18-12 30-32 30H352Z" opacity="0.7" />
        </svg>
        <svg
          viewBox="0 0 620 280" fill="currentColor"
          className="absolute -bottom-16 -right-28 w-[660px] max-w-[92vw] opacity-[0.06]"
        >
          <path d="M118 258c-42 0-76-31-76-70 0-35 28-64 63-68 15-45 59-76 110-76 58 0 106 39 119 94 40 5 73 39 73 79 0 24-15 41-43 41H118Z" />
          <path d="M372 278c-28 0-49-20-49-45 0-22 17-41 39-43 10-29 38-49 70-49 37 0 68 25 76 60 26 3 46 25 46 51 0 16-11 26-28 26H372Z" opacity="0.65" />
        </svg>
      </div>
      <div
        data-auth-viewport="true"
        data-auth-stage="true"
        className="relative z-10 w-full max-w-[1020px] mx-auto px-5 sm:px-8 py-6 lg:py-4"
      >
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-center">
          {/* Left showcase — brand, unobstructed copy, inline vault diagram, trust strip */}
          <section
            data-auth-hero="true"
            className="lg:col-span-7 flex flex-col gap-4 min-w-0"
          >
            <div className="flex items-center gap-2.5">
              <span className="w-9 h-9 rounded-xl grid place-items-center bg-white/[0.12] border border-white/20 shrink-0">
                <BrandLogo size={22} />
              </span>
              <span className="text-[19px] font-bold tracking-[-0.02em] text-white truncate">
                {siteName}
              </span>
              <span className="hidden sm:inline-flex items-center rounded-full bg-white/10 border border-white/15 px-2.5 py-1 text-[11px] font-semibold text-white/90 shrink-0">
                Private Cloud
              </span>
            </div>

            <div>
              <h1
                data-auth-headline="true"
                className="text-[28px] xl:text-[34px] font-bold leading-[1.14] tracking-[-0.02em] text-white"
              >
                {HEADLINE}
              </h1>
              <p
                data-auth-subtitle="true"
                className="mt-2.5 text-[14.5px] leading-relaxed text-white/85 max-w-[460px]"
              >
                {SUBTITLE}
              </p>
            </div>

            <div data-auth-artwork-frame="true" className="w-full max-w-[470px]">
              <AuthCloudArtwork />
            </div>

            <div
              data-auth-trust-strip="true"
              className="grid grid-cols-3 gap-2.5 w-full max-w-[470px]"
            >
              {TRUST.map(({ icon: Icon, label }) => (
                <div
                  key={label}
                  data-auth-trust-pill="true"
                  className="w-full min-w-0 inline-flex items-center justify-center gap-1 sm:gap-1.5 px-1.5 sm:px-2.5 py-2 rounded-xl bg-white/[0.09] border border-white/15 text-[10.5px] sm:text-[12px] font-medium text-white/95 whitespace-nowrap"
                >
                  <Icon size={13} strokeWidth={2.3} className="shrink-0 text-white/90" />
                  <span>{label}</span>
                </div>
              ))}
            </div>
          </section>

          {/* Right column — floating curved sign-in card */}
          <section
            data-auth-panel="true"
            className="lg:col-span-5 flex justify-center lg:justify-end w-full min-w-0"
          >
            <div
              data-auth-card="true"
              className="w-full max-w-[400px] rounded-[24px] bg-[var(--canvas-surface)] border border-white/20 shadow-[0_24px_64px_rgba(0,0,0,0.32)] p-6 sm:p-7"
            >
              <h1 className="text-[22px] font-bold tracking-[-0.02em] leading-tight text-[var(--text-primary)]">
                {title}
              </h1>
              {subtitle ? (
                <p className="text-[13.5px] text-[var(--text-secondary)] mt-1 mb-4 leading-snug">
                  {subtitle}
                </p>
              ) : (
                <div className="mb-4" />
              )}
              {children}
              {footer && <div className="auth-footer">{footer}</div>}
              <div
                data-auth-trust-badge="true"
                className="mt-2 flex items-center justify-center gap-2 text-[12px] font-medium text-[var(--text-secondary)]"
              >
                <Lock size={13} strokeWidth={2.2} className="text-[var(--accent)] shrink-0" />
                <span>Protected by automatic AES-256 encryption</span>
              </div>
            </div>
          </section>
        </div>
      </div>
    </div>
  );
}

export function FormError({ message }: { message: string | null }) {
  if (!message) return null;
  return (
    <div role="alert" className="auth-error" aria-live="polite">
      {message}
    </div>
  );
}
