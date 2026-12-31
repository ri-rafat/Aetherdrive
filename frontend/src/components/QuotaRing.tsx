// Sidebar storage quota card: smooth SVG ring meter with exact used-vs-limit
// readout in tabular numerals, or an "Unlimited" state when quota_bytes < 0
// (typical for admins). Collapses to a compact ring-only chip in the rail.
import { formatBytes, formatPercent } from "../lib/format";
import type { QuotaSummary } from "../api/types";

const R = 24; // ring radius
const CIRC = 2 * Math.PI * R;

function ringColor(percent: number | null): string {
  if (percent === null) return "var(--accent-sky)";
  if (percent >= 90) return "var(--accent-danger)";
  if (percent >= 70) return "var(--accent-warning)";
  return "var(--accent-primary)";
}

function Ring({
  fraction,
  color,
  dim,
  size = 56,
}: {
  fraction: number;
  color: string;
  dim?: boolean;
  size?: number;
}) {
  const c = size / 2;
  return (
    <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} className="-rotate-90">
      <circle cx={c} cy={c} r={R} fill="none" stroke="var(--border-subtle)" strokeWidth={4.5} />
      <circle
        cx={c}
        cy={c}
        r={R}
        fill="none"
        stroke={color}
        strokeWidth={4.5}
        strokeLinecap="round"
        strokeDasharray={`${CIRC * fraction} ${CIRC}`}
        className="transition-all duration-300 ease-out"
        opacity={dim ? 0.4 : 1}
      />
    </svg>
  );
}

export default function QuotaRing({
  quota,
  collapsed = false,
}: {
  quota: QuotaSummary | null;
  collapsed?: boolean;
}) {
  if (!quota) {
    return (
      <div className="card rounded-panel px-3.5 py-3">
        <p className="text-[12px] uppercase tracking-[0.14em] text-tertiary">Storage</p>
        <p className="text-[12px] text-secondary mt-1">Loading…</p>
      </div>
    );
  }

  const unlimited = quota.quota_bytes < 0;
  const percent = quota.percent;
  const fraction = percent === null ? 1 : Math.min(Math.max(percent / 100, 0), 1);
  const color = ringColor(percent);

  if (collapsed) {
    return (
      <div
        className="card rounded-panel grid place-items-center py-2.5"
        title={unlimited ? "Storage: unlimited" : `Storage: ${formatPercent(percent)} used`}
      >
        <div className="relative" style={{ width: 56, height: 56 }}>
          <Ring fraction={fraction} color={color} dim={unlimited} />
          <span className="absolute inset-0 grid place-items-center text-[12px] font-semibold tnum">
            {unlimited ? "∞" : formatPercent(percent)}
          </span>
        </div>
      </div>
    );
  }

  return (
    <div className="card rounded-panel px-3.5 py-3 flex items-center gap-3">
      <div className="relative shrink-0" style={{ width: 56, height: 56 }}>
        <Ring fraction={fraction} color={color} dim={unlimited} />
        <span className="absolute inset-0 grid place-items-center text-[11px] font-semibold tnum">
          {unlimited ? "∞" : formatPercent(percent)}
        </span>
      </div>
      <div className="min-w-0">
        <p className="text-[12px] uppercase tracking-[0.14em] text-tertiary">Storage</p>
        {unlimited ? (
          <p className="text-[13px] font-semibold text-accent mt-0.5">Unlimited</p>
        ) : (
          <>
            <p className="text-[13px] font-semibold tnum mt-0.5 truncate">
              {formatBytes(quota.used_bytes)}
              <span className="text-tertiary font-normal"> / {formatBytes(quota.quota_bytes)}</span>
            </p>
            <p className="text-[11px] text-secondary tnum mt-0.5">{formatPercent(percent)} used</p>
          </>
        )}
      </div>
    </div>
  );
}
