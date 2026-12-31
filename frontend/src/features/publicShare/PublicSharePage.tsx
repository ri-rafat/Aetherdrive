// PublicSharePage — the 3-layer viral public share page at /s/{token}:
// Layer 1 = slim host bar (instance identity + Create account / Sign in),
// Layer 2 = elevated transfer card, Layer 3 = permanent non-removable
// "About AetherDrive" promotion bar (rendered in EVERY state, never gated
// by any admin setting).
import { useCallback, useEffect, useState } from "react";
import { AlertTriangle, Lock, Loader2 } from "lucide-react";
import BrandLogo from "../../components/BrandLogo";
import { ApiError } from "../../api/client";
import * as sharesApi from "../../api/shares";
import type { PublicShareMeta } from "../../api/types";
import PublicDropZone from "./PublicDropZone";
import PublicShareCard from "./PublicShareCard";
import PublicAboutModal from "./PublicAboutModal";

interface PublicSharePageProps {
  token: string;
}

export default function PublicSharePage({ token }: PublicSharePageProps) {
  const [meta, setMeta] = useState<PublicShareMeta | null>(null);
  const [error, setError] = useState<{ status: number; code: string; message: string } | null>(null);
  const [password, setPassword] = useState("");
  const [unlocking, setUnlocking] = useState(false);
  const [unlockError, setUnlockError] = useState<string | null>(null);
  const [aboutOpen, setAboutOpen] = useState(false);

  const load = useCallback(async () => {
    try {
      const data = await sharesApi.getPublicShare(token);
      setMeta(data);
      setError(null);
    } catch (e) {
      const ae = e instanceof ApiError ? e : null;
      setError({
        status: ae?.status ?? 0,
        code: ae?.code ?? "network",
        message: ae?.message ?? "This share link is not available.",
      });
    }
  }, [token]);

  useEffect(() => { void load(); }, [load]);

  // Instance branding: accent color + night mode + document title.
  useEffect(() => {
    if (!meta) return;
    const root = document.documentElement;
    if (meta.default_accent_hex) root.style.setProperty("--accent", meta.default_accent_hex);
    root.dataset.mode = meta.default_night_mode === false ? "light" : "dark";
    if (meta.site_name) document.title = `${meta.file_name ?? "Shared file"} · ${meta.site_name}`;
  }, [meta]);

  const allowRegistration = meta?.branding?.allow_registration === true;

  return (
    <div
      className="min-h-full flex flex-col dot-grid overflow-x-hidden"
      style={{ background: "var(--shell-header-bg)" }}
      data-public-share-page="true"
    >
      {/* Layer 1 — slim host bar */}
      <header
        data-public-host-bar="true"
        className="h-14 shrink-0 flex items-center justify-between gap-2 px-3 sm:px-6 border-b border-[var(--border-subtle)] bg-[var(--canvas-surface)]/70 backdrop-blur"
      >
        <span className="inline-flex items-center gap-2 min-w-0">
          <BrandLogo size={22} />
          <span className="text-[13.5px] font-semibold text-primary truncate">
            {meta?.site_name || "AetherDrive"}
          </span>
        </span>
        <nav className="flex items-center gap-1.5 shrink-0">
          {allowRegistration && (
            <a
              href="/register"
              data-create-account="true"
              className="micro inline-flex items-center h-8 px-2.5 sm:px-3 rounded-full bg-accent text-[var(--accent-fg)] text-[12px] font-semibold hover:opacity-90 whitespace-nowrap"
            >
              Create your account
            </a>
          )}
          <a
            href="/login"
            className="micro inline-flex items-center h-8 px-2.5 rounded-full hairline bg-canvas/50 text-[12px] font-medium text-secondary hover:text-primary whitespace-nowrap"
          >
            Sign in
          </a>
        </nav>
      </header>

      {/* Layer 2 — center elevated transfer card */}
      <main className="flex-1 grid place-items-center p-4">
        <div className="w-full max-w-[580px] flex justify-center">
          {error ? (
            <ErrorCard code={error.code} message={error.message} />
          ) : !meta ? (
            <LoadingCard />
          ) : meta.locked || meta.requires_password ? (
            <LockedCard
              meta={meta}
              password={password}
              onPassword={setPassword}
              unlocking={unlocking}
              unlockError={unlockError}
              onUnlock={() => {
                setUnlocking(true);
                setUnlockError(null);
                sharesApi.unlockPublicShare(token, password)
                  .then(() => { setPassword(""); return load(); })
                  .catch((e2: unknown) => setUnlockError(
                    e2 instanceof ApiError ? e2.message : "Unlock failed"))
                  .finally(() => setUnlocking(false));
              }}
            />
          ) : meta.permission === "upload_only" ? (
            <div className="w-full max-w-[580px] rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)] px-6 py-6">
              <PublicDropZone token={token} sharedByName={meta.shared_by_name ?? "the owner"} onDone={() => void load()} />
            </div>
          ) : (
            <PublicShareCard token={token} meta={meta} />
          )}
        </div>
      </main>

      {/* Layer 3 — permanent non-removable promotion bar */}
      <footer className="shrink-0 px-4 pb-4 pt-2">
        <div className="w-full max-w-[580px] mx-auto">
          <button
            type="button"
            data-public-about-bar="true"
            onClick={() => setAboutOpen(true)}
            className="micro w-full flex items-center justify-center gap-2 h-11 rounded-full bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)] px-4 text-[12.5px] text-secondary hover:text-primary"
          >
            <BrandLogo size={16} />
            <span className="min-w-0 truncate">Powered by AetherDrive · Private Open-Source Cloud</span>
            <span className="text-accent font-semibold whitespace-nowrap">About AetherDrive →</span>
          </button>
        </div>
      </footer>

      <PublicAboutModal
        open={aboutOpen}
        onClose={() => setAboutOpen(false)}
        allowRegistration={allowRegistration}
      />
    </div>
  );
}

function LoadingCard() {
  return (
    <div className="w-full max-w-[580px] rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)] px-6 py-6">
      <div className="grid place-items-center py-6">
        <BrandLogo size={38} className="animate-pulse" />
        <p className="text-[12.5px] text-secondary mt-3">Loading shared item…</p>
      </div>
    </div>
  );
}

function ErrorCard({ code, message }: { code: string; message: string }) {
  return (
    <div className="w-full max-w-[580px] rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)] px-6 py-8">
      <AlertTriangle size={30} className="mx-auto text-warning mb-3" />
      <h1 className="text-[16px] font-semibold text-center">
        {code === "share_expired" ? "This link has expired" : "Share not available"}
      </h1>
      <p className="text-[13px] text-secondary text-center mt-2">{message}</p>
    </div>
  );
}

interface LockedCardProps {
  meta: PublicShareMeta;
  password: string;
  onPassword: (v: string) => void;
  unlocking: boolean;
  unlockError: string | null;
  onUnlock: () => void;
}

function LockedCard({ meta, password, onPassword, unlocking, unlockError, onUnlock }: LockedCardProps) {
  return (
    <div className="w-full max-w-[580px] rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)] px-6 py-6">
      <div className="grid place-items-center mb-4">
        <span className="w-12 h-12 rounded-2xl bg-accent/10 border border-subtle grid place-items-center">
          <Lock size={22} className="text-accent" />
        </span>
      </div>
      <h1 className="text-[16px] font-semibold text-center">
        {meta.label || "This share is password protected"}
      </h1>
      <p className="text-[12.5px] text-secondary text-center mt-1.5">
        Enter the password to view and download this item.
      </p>
      <form
        className="mt-4 space-y-3"
        onSubmit={(e) => { e.preventDefault(); onUnlock(); }}
      >
        <input
          type="password"
          aria-label="Share password"
          placeholder="Password"
          value={password}
          onChange={(e) => onPassword(e.target.value)}
          autoFocus
          className="w-full h-10 px-3.5 rounded-lg hairline bg-input text-[14px] text-primary placeholder:text-tertiary outline-none focus:border-accent focus:ring-2 focus:ring-accent/25"
        />
        {unlockError && <p className="text-[12.5px] text-danger">{unlockError}</p>}
        <button
          type="submit"
          disabled={unlocking || !password}
          className="micro w-full h-10 rounded-lg bg-accent text-[var(--accent-fg)] text-[13px] font-semibold disabled:opacity-50 inline-flex items-center justify-center gap-2"
        >
          {unlocking && <Loader2 size={14} className="animate-spin" />}
          {unlocking ? "Unlocking…" : "Unlock"}
        </button>
      </form>
    </div>
  );
}
