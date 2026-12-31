// Personal > Privacy (Phase 5A/6C/9B): warm, trust-building human copy — no
// internal dev phrases. Every card is a pure solid --canvas-surface box with
// its own 12px gap (zero pinched rounded corners) and generous padding.
import { useEffect, useState } from "react";
import { Download, Lock, MapPin, ShieldCheck, Users } from "lucide-react";
import * as authApi from "../../api/auth";
import type { PrivacyPayload } from "../../api/types";
import UserAvatar from "../../components/UserAvatar";
import WorldMapSvg from "../../components/WorldMapSvg";

const PILLARS = [
  {
    icon: Users,
    title: "Only you control your files",
    body: "Your files stay private by default. Nobody can view or download them unless you choose to share them.",
  },
  {
    icon: Lock,
    title: "Automatic security built in",
    body: "Everything you upload is automatically locked with strong encryption before it is saved on this server.",
  },
  {
    icon: Download,
    title: "Always yours to take",
    body: "Download your files anytime in their original format with no lock-in.",
  },
];

const CARD =
  "rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-4 sm:p-5";

export default function PrivacyPage() {
  const [data, setData] = useState<PrivacyPayload | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    authApi.getPrivacy().then(setData).catch((e: Error) => setError(e.message));
  }, []);

  if (error) {
    return <p className="text-[13px] text-danger">Privacy info failed to load — {error}</p>;
  }
  if (!data) {
    return <p className="text-[13.5px] text-secondary animate-pulse">Loading your privacy summary…</p>;
  }

  const loc = data.data_location;
  const citySuffix = loc.city ? ` (${loc.city})` : "";
  const links = data.shared_links_count ?? 0;
  const people = data.shared_with_count ?? 0;

  return (
    <div className="w-full space-y-5" data-privacy-page="true">
      <p className="text-[13.5px] text-secondary leading-relaxed" data-privacy-subtitle="true">
        Simple, transparent protection for everything you store here.
      </p>

      {/* 3 trust pillars */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3" data-privacy-pillars="true">
        {PILLARS.map((p) => (
          <section key={p.title} className={CARD}>
            <div className="flex items-center gap-2 text-accent mb-2.5">
              <p.icon size={17} strokeWidth={1.75} />
              <h2 className="text-[13.5px] font-semibold text-primary">{p.title}</h2>
            </div>
            <p className="text-[12.5px] text-secondary leading-relaxed">{p.body}</p>
          </section>
        ))}
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-2 gap-5 items-start">
        {/* Protection & sharing — separate solid cards, 12px gaps */}
        <section data-settings-section="true" className="w-full">
          <h2 className="text-[14.5px] font-semibold text-primary tracking-[-0.01em] mb-2.5">
            Your protection
          </h2>
          <div className="space-y-3">
            <div
              className={CARD}
              data-settings-group="true"
              data-privacy-protection-card="true"
              data-privacy-encryption="true"
              data-privacy-encryption-active={data.encryption.enabled ? "true" : "false"}
            >
              <div className="flex flex-wrap items-center gap-2 mb-1.5">
                <ShieldCheck
                  size={15}
                  strokeWidth={1.75}
                  className={data.encryption.enabled ? "text-success" : "text-warning"}
                />
                <p className="text-[13px] font-semibold text-primary">
                  {data.encryption.enabled
                    ? "Automatic file protection: On"
                    : "Automatic file protection: Off"}
                </p>
                <span
                  data-privacy-encryption-badge="true"
                  className={`ml-auto text-[11px] font-semibold uppercase tracking-wider rounded-full px-2 py-0.5 ${
                    data.encryption.enabled
                      ? "bg-success/15 text-success"
                      : "bg-warning/15 text-warning"
                  }`}
                >
                  {data.encryption.enabled ? "Protected" : "Not protected"}
                </span>
              </div>
              <p className="text-[12.5px] text-secondary leading-relaxed">
                {data.encryption.enabled
                  ? "Every file you save here is automatically locked on this server so nobody outside can read it."
                  : "New files are not protected right now. Your existing protected files stay safe and readable."}
              </p>
              <p className="mt-2.5 text-[12px] text-tertiary tnum" data-privacy-encryption-coverage="true">
                {data.encryption.encrypted_files_count} of {data.encryption.total_files_count} files protected
              </p>
            </div>

            <div
              className={`${CARD} flex items-center gap-3`}
              data-settings-group="true"
              data-privacy-protection-card="true"
              data-privacy-sharing="true"
            >
              <Users size={15} strokeWidth={1.75} className="text-tertiary shrink-0" />
              <div className="min-w-0">
                <p className="text-[13px] font-semibold text-primary" data-privacy-sharing-count="true">
                  {links + people === 0
                    ? "Nothing is shared right now — all your files are private."
                    : `${links} active share ${links === 1 ? "link" : "links"} · shared with ${people} ${people === 1 ? "person" : "people"}`}
                </p>
                <p className="text-[12.5px] text-secondary mt-0.5">
                  You decide who sees what — manage everything from the Shares page.
                </p>
              </div>
            </div>

            <div className={CARD} data-settings-group="true" data-privacy-protection-card="true">
              <p className="text-[12px] font-semibold uppercase tracking-[0.1em] text-tertiary mb-2.5">
                Who runs this server ({data.administrators.length})
              </p>
              <div className="flex flex-wrap gap-2" data-privacy-admins="true">
                {data.administrators.map((a) => (
                  <span
                    key={a.id}
                    className="inline-flex items-center gap-2 rounded-full border border-[var(--border-subtle)] bg-[var(--canvas-surface)] pl-1 pr-3 py-1"
                  >
                    <UserAvatar user={a} size={24} />
                    <span className="text-[12.5px] font-medium text-primary">
                      {a.display_name || a.username}
                    </span>
                  </span>
                ))}
                {data.administrators.length === 0 && (
                  <span className="text-[12.5px] text-tertiary">No active administrators.</span>
                )}
              </div>
            </div>
          </div>
        </section>

        {/* Where your data lives — solid cards with 12px gaps */}
        <section data-settings-section="true" className="w-full">
          <h2 className="text-[14.5px] font-semibold text-primary tracking-[-0.01em] mb-2.5">
            Where your data lives
          </h2>
          <div className="space-y-3">
            <div className={`${CARD} flex items-center gap-2.5`} data-privacy-location="true">
              <MapPin size={17} strokeWidth={1.75} className="text-accent shrink-0" />
              <p className="text-[14.5px] font-medium text-primary">
                Your files stay in {loc.country_name}
                {citySuffix}
              </p>
              <span className="ml-auto text-[11px] font-bold tracking-widest rounded-md bg-accent/12 text-accent px-2 py-1">
                {loc.country_code}
              </span>
            </div>
            <div className="rounded-xl overflow-hidden border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)]">
              <WorldMapSvg countryCode={loc.country_code} city={loc.city} />
            </div>
            <div
              className={`${CARD} flex items-start gap-2.5`}
              data-settings-group="true"
              data-privacy-footer-card="true"
            >
              <ShieldCheck size={15} strokeWidth={1.75} className="text-success shrink-0 mt-0.5" />
              <p className="text-[12.5px] text-secondary leading-relaxed">
                Your files are stored on this server and never sent to other companies.
              </p>
            </div>
          </div>
        </section>
      </div>
    </div>
  );
}
