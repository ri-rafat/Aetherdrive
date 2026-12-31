// Display formatting helpers — byte sizes and percentages with tabular
// numerals rendered client-side (03_API_CONTRACT.md conventions).

const UNITS = ["B", "KB", "MB", "GB", "TB", "PB"];

/** 1536 → "1.5 KB"; -1 → "Unlimited"; binary units, one decimal max. */
export function formatBytes(bytes: number): string {
  if (bytes < 0) return "Unlimited";
  if (bytes === 0) return "0 B";
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < UNITS.length - 1) {
    value /= 1024;
    unit++;
  }
  const decimals = value >= 100 || unit === 0 ? 0 : 1;
  return `${trimZeros(value.toFixed(decimals))} ${UNITS[unit]}`;
}

/** Quota label for rings and tables: "3.2 GB of 10 GB" / "Unlimited". */
export function formatQuota(used: number, quota: number): string {
  if (quota < 0) return "Unlimited";
  return `${formatBytes(used)} of ${formatBytes(quota)}`;
}

export function formatPercent(percent: number | null): string {
  if (percent === null) return "∞";
  if (percent >= 100) return "100%";
  const rounded = percent >= 10 || percent === 0 ? Math.round(percent) : Math.round(percent * 10) / 10;
  return `${trimZeros(String(rounded))}%`;
}

/** ISO timestamp → "Dec 27, 2026" (local time). */
export function formatDate(iso: string | null): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "—";
  return d.toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" });
}

/** ISO timestamp → "Dec 27, 14:03" (local time). */
export function formatDateTime(iso: string | null): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "—";
  return d.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

/** Uptime seconds → "3h 12m" / "45s". */
export function formatUptime(secs: number): string {
  if (secs < 60) return `${Math.floor(secs)}s`;
  const mins = Math.floor(secs / 60);
  if (mins < 60) return `${mins}m`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours}h ${mins % 60}m`;
  return `${Math.floor(hours / 24)}d ${hours % 24}h`;
}

/** "Carol Danvers" → "CD"; single word → first two letters. */
export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

/** ISO timestamp → compact relative label ("now", "14m", "3h", "5d", date). */
export function formatRelativeTime(iso: string | null): string {
  if (!iso) return "—";
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return "—";
  const secs = Math.max(0, Math.floor((Date.now() - t) / 1000));
  if (secs < 60) return "now";
  if (secs < 3600) return `${Math.floor(secs / 60)}m ago`;
  if (secs < 86400) return `${Math.floor(secs / 3600)}h ago`;
  if (secs < 7 * 86400) return `${Math.floor(secs / 86400)}d ago`;
  return formatDate(iso);
}

function trimZeros(s: string): string {
  return s.includes(".") ? s.replace(/\.0+$|(\.[0-9]*[1-9])0+$/, "$1") : s;
}
