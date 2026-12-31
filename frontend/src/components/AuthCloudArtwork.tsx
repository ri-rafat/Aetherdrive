// Layered cloud-vault showcase (Phase 11A). Built with real CSS Grid and
// flex flow so the Photos/Videos and Documents/Backups tiles can never
// collide — the only absolute layers are non-text decorative connectors.
import { Archive, FileText, Image as ImageIcon, Play } from "lucide-react";
import type { LucideIcon } from "lucide-react";

function NodeTile({
  node, label, sub, icon: Icon, tone,
}: {
  node: string;
  label: string;
  sub: string;
  icon: LucideIcon;
  tone: string;
}) {
  return (
    <div
      data-art-node={node}
      className="flex items-center gap-2 rounded-xl bg-white/[0.09] border border-white/15 px-2.5 py-2 shadow-[0_6px_18px_rgba(0,0,0,0.12)] backdrop-blur-sm min-w-0"
    >
      <span className={`w-8 h-8 rounded-lg grid place-items-center shrink-0 ${tone}`}>
        <Icon size={16} strokeWidth={2} className="text-white" />
      </span>
      <span className="min-w-0 flex flex-col leading-tight">
        <span className="text-[12.5px] font-semibold text-white whitespace-nowrap">{label}</span>
        <span className="text-[9.5px] font-medium text-white/60 whitespace-nowrap">{sub}</span>
      </span>
    </div>
  );
}

// Phase 11B: four live-upload lanes (source tile -> central vault). Each
// packet is animated with transform/opacity only (pure GPU, zero JS timers).
const LANES = [
  { id: "photos", side: "left", top: "28%", dur: "2.4s", delay: "0s", tint: "bg-sky-200" },
  { id: "videos", side: "left", top: "72%", dur: "2.8s", delay: "0.7s", tint: "bg-fuchsia-200" },
  { id: "documents", side: "right", top: "28%", dur: "2.6s", delay: "0.35s", tint: "bg-emerald-200" },
  { id: "backups", side: "right", top: "72%", dur: "3.0s", delay: "1.05s", tint: "bg-amber-200" },
];

export default function AuthCloudArtwork() {
  return (
    <div data-auth-cloud-artwork="true" className="relative w-full max-w-[470px]">
      <div className="relative overflow-hidden rounded-2xl bg-gradient-to-br from-white/[0.10] to-white/[0.04] border border-white/15 backdrop-blur-md p-4 shadow-[0_12px_32px_rgba(0,0,0,0.18)]">
        {/* Decorative connectors: behind the grid, never behind text flow. */}
        <div aria-hidden="true" className="pointer-events-none absolute inset-y-0 left-1/2 -translate-x-1/2 w-[62%] opacity-70">
          <div className="absolute top-[28%] left-0 right-0 border-t border-dashed border-white/20" />
          <div className="absolute top-[72%] left-0 right-0 border-t border-dashed border-white/20" />
          {LANES.map((lane) => (
            <div
              key={lane.id}
              className={`absolute h-0 ${lane.side === "left" ? "left-0 w-1/2" : "left-1/2 w-1/2"}`}
              style={{ top: lane.top }}
            >
              <div
                data-live-lane={lane.id}
                data-auth-live-stream="true"
                className="ad-auth-packet-track absolute inset-0"
                style={{
                  animationName: lane.side === "left" ? "ad-packet-flow" : "ad-packet-flow-rev",
                  animationDuration: lane.dur,
                  animationDelay: lane.delay,
                }}
              >
                <span
                  data-live-packet={lane.id}
                  className={`ad-auth-packet absolute left-0 -top-[2.5px] w-[5px] h-[5px] rounded-full ${lane.tint}`}
                />
              </div>
            </div>
          ))}
        </div>

        <div className="relative grid grid-cols-[1fr_auto_1fr] items-center gap-3">
          <div className="flex flex-col gap-2.5">
            <NodeTile
              node="photos" label="Photos" sub="RAW · JPG"
              icon={ImageIcon} tone="bg-gradient-to-br from-sky-400/80 to-blue-500/80"
            />
            <NodeTile
              node="videos" label="Videos" sub="4K Stream"
              icon={Play} tone="bg-gradient-to-br from-fuchsia-400/80 to-purple-500/80"
            />
          </div>

          <div className="flex flex-col items-center justify-center gap-2 px-2">
            <div className="relative grid place-items-center w-[72px] h-[72px]">
              <span
                aria-hidden="true"
                data-auth-live-stream="true"
                className="ad-vault-halo absolute inset-0 rounded-full bg-[var(--accent)] opacity-35 blur-xl"
              />
              <span className="relative grid place-items-center w-14 h-14 rounded-2xl bg-white/[0.14] border border-white/25 shadow-[0_8px_24px_rgba(0,0,0,0.22)]">
                <svg width="56" height="56" viewBox="0 0 56 56" fill="none" aria-hidden="true">
                  <path
                    d="M14 34a8 8 0 0 1 1.7-15.8 11.5 11.5 0 0 1 22-2.7A9.5 9.5 0 0 1 42 34H14Z"
                    fill="rgba(255,255,255,0.20)"
                    stroke="rgba(255,255,255,0.72)"
                    strokeWidth="1.5"
                    strokeLinejoin="round"
                  />
                  <path
                    d="M28 25.5 35 28.6v5c0 4-2.7 7-7 8.4-4.3-1.4-7-4.4-7-8.4v-5l7-3.1Z"
                    fill="rgba(255,255,255,0.94)"
                  />
                  <rect x="25.2" y="31.4" width="5.6" height="4.4" rx="1.2" fill="var(--shell-header-bg)" />
                  <path d="M26.3 31.4v-1.3a1.7 1.7 0 0 1 3.4 0v1.3" stroke="var(--shell-header-bg)" strokeWidth="1" strokeLinecap="round" />
                </svg>
              </span>
            </div>
            <span className="inline-flex items-center rounded-full bg-emerald-400/15 border border-emerald-300/35 px-2.5 py-1 text-[10.5px] font-semibold text-emerald-100 whitespace-nowrap">
              AES-256 Vault
            </span>
          </div>

          <div className="flex flex-col gap-2.5">
            <NodeTile
              node="documents" label="Documents" sub="Encrypted"
              icon={FileText} tone="bg-gradient-to-br from-emerald-400/80 to-teal-500/80"
            />
            <NodeTile
              node="backups" label="Backups" sub="Auto-Sync"
              icon={Archive} tone="bg-gradient-to-br from-amber-400/80 to-orange-500/80"
            />
          </div>
        </div>
      </div>
    </div>
  );
}
