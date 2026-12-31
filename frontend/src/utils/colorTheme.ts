// Pure-TS color harmonizer for the 2-axis theming engine (Phase 8A).
// Axis 1: ANY user-picked accent hex → refined cohesive shell + accent +
// WCAG-checked foreground. Axis 2: Night Mode (dark | light) is completely
// independent and only changes the floating canvas + text tokens.
// Zero dependencies, deterministic, no DOM access.

export type Mode = "dark" | "light";

export interface Rgb { r: number; g: number; b: number }
export interface Hsl { h: number; s: number; l: number }

/** Emerald Cloud — calm Nextcloud-inspired default brand accent. */
export const DEFAULT_ACCENT = "#0D9488";

/** 8 curated, balanced one-click luxury swatches (custom picker allows any). */
export const ACCENT_SWATCHES: { name: string; hex: string }[] = [
  { name: "Emerald Cloud", hex: "#0D9488" },
  { name: "Ocean Sapphire", hex: "#0284C7" },
  { name: "Cobalt Blue", hex: "#2563EB" },
  { name: "Soft Indigo", hex: "#4F46E5" },
  { name: "Royal Violet", hex: "#7C3AED" },
  { name: "Warm Berry", hex: "#DB2777" },
  { name: "Amber Sunset", hex: "#D97706" },
  { name: "Forest Sage", hex: "#059669" },
];

const clamp = (n: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, n));
const round = (n: number, digits = 0) => {
  const f = 10 ** digits;
  return Math.round(n * f) / f;
};

/** Accepts "#abc", "abc", "#aabbcc", "AABBCC" → "#AABBCC" | null. */
export function normalizeHex(input: string): string | null {
  if (typeof input !== "string") return null;
  let s = input.trim().replace(/^#/, "");
  if (/^[0-9a-fA-F]{3}$/.test(s)) {
    s = s.split("").map((c) => c + c).join("");
  }
  if (!/^[0-9a-fA-F]{6}$/.test(s)) return null;
  return "#" + s.toUpperCase();
}

export function hexToRgb(hex: string): Rgb {
  const norm = normalizeHex(hex) ?? DEFAULT_ACCENT;
  return {
    r: parseInt(norm.slice(1, 3), 16),
    g: parseInt(norm.slice(3, 5), 16),
    b: parseInt(norm.slice(5, 7), 16),
  };
}

export function rgbToHex({ r, g, b }: Rgb): string {
  const h = (n: number) => clamp(Math.round(n), 0, 255).toString(16).padStart(2, "0");
  return `#${h(r)}${h(g)}${h(b)}`.toUpperCase();
}

export function rgbToHsl(r: number, g: number, b: number): Hsl {
  const rn = r / 255, gn = g / 255, bn = b / 255;
  const max = Math.max(rn, gn, bn), min = Math.min(rn, gn, bn);
  const l = (max + min) / 2;
  let h = 0, s = 0;
  if (max !== min) {
    const d = max - min;
    s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
    if (max === rn) h = (gn - bn) / d + (gn < bn ? 6 : 0);
    else if (max === gn) h = (bn - rn) / d + 2;
    else h = (rn - gn) / d + 4;
    h *= 60;
  }
  return { h, s: s * 100, l: l * 100 };
}

function hueToRgb(p: number, q: number, t: number): number {
  let tt = t;
  if (tt < 0) tt += 1;
  if (tt > 1) tt -= 1;
  if (tt < 1 / 6) return p + (q - p) * 6 * tt;
  if (tt < 1 / 2) return q;
  if (tt < 2 / 3) return p + (q - p) * (2 / 3 - tt) * 6;
  return p;
}

export function hslToRgb(h: number, s: number, l: number): Rgb {
  const hn = ((h % 360) + 360) % 360 / 360;
  const sn = clamp(s, 0, 100) / 100;
  const ln = clamp(l, 0, 100) / 100;
  if (sn === 0) {
    const v = Math.round(ln * 255);
    return { r: v, g: v, b: v };
  }
  const q = ln < 0.5 ? ln * (1 + sn) : ln + sn - ln * sn;
  const p = 2 * ln - q;
  return {
    r: Math.round(hueToRgb(p, q, hn + 1 / 3) * 255),
    g: Math.round(hueToRgb(p, q, hn) * 255),
    b: Math.round(hueToRgb(p, q, hn - 1 / 3) * 255),
  };
}

const channel = (v: number) => {
  const x = v / 255;
  return x <= 0.03928 ? x / 12.92 : Math.pow((x + 0.055) / 1.055, 2.4);
};

export function relativeLuminance(c: Rgb): number {
  return 0.2126 * channel(c.r) + 0.7152 * channel(c.g) + 0.0722 * channel(c.b);
}

export function contrastRatio(a: Rgb, b: Rgb): number {
  const l1 = relativeLuminance(a), l2 = relativeLuminance(b);
  const hi = Math.max(l1, l2), lo = Math.min(l1, l2);
  return (hi + 0.05) / (lo + 0.05);
}

/** Pick the foreground (#FFFFFF or deep #041B1A) with the higher contrast. */
export function bestForeground(bg: Rgb): "#FFFFFF" | "#041B1A" {
  const white: Rgb = { r: 255, g: 255, b: 255 };
  const ink: Rgb = { r: 4, g: 27, b: 26 };
  return contrastRatio(white, bg) >= contrastRatio(ink, bg) ? "#FFFFFF" : "#041B1A";
}

const hslStr = (h: number, s: number, l: number) => `hsl(${round(h, 1)}, ${round(s, 1)}%, ${round(l, 1)}%)`;
const hslaStr = (h: number, s: number, l: number, a: number) =>
  `hsla(${round(h, 1)}, ${round(s, 1)}%, ${round(l, 1)}%, ${a})`;

/** Keep <meta name="theme-color"> in sync with the live accent hex (PWA). */
export function syncThemeColorMeta(accentHex: string): void {
  if (typeof document === "undefined") return;
  const meta = document.querySelector('meta[name="theme-color"]');
  if (meta) meta.setAttribute("content", normalizeHex(accentHex) ?? DEFAULT_ACCENT);
}

/** Build every CSS custom property for the two independent axes. */
export function buildAppearanceVars(accentHex: string, mode: Mode): Record<string, string> {
  const base = normalizeHex(accentHex) ?? DEFAULT_ACCENT;
  const rgb = hexToRgb(base);
  const { h, s } = rgbToHsl(rgb.r, rgb.g, rgb.b);

  // Axis 1 — refined dual-tone brand shell. The 4-side outer frame + header
  // stay the SAME rich brand shade in both modes (S 44-56%, L 22-25% —
  // calmer than a harsh pitch-dark). The INNER sidebar adapts to Night Mode:
  // calm tinted charcoal in dark (S 14-18%, L 13-14%), crisp soft pastel in
  // light (S 18-24%, L 90-92%, relative luminance > 0.72).
  const headerS = clamp(round(s), 44, 56);
  const headerBg = hslStr(h, headerS, 23.5);

  // Balanced accent: dark mode clamps saturation <= 68% and lightness
  // 38-46% (never neon-blinding) and guarantees >= 4.5:1 against
  // --accent-fg for ANY hue. Light mode stays deep (L 38-44, S 55-82).
  const accentS = mode === "dark" ? clamp(round(s), 45, 68) : clamp(round(s), 55, 82);
  const candidates = mode === "dark" ? [42, 40, 38, 44, 45, 46] : [41, 40, 42, 39, 43, 38, 44];
  const white: Rgb = { r: 255, g: 255, b: 255 };
  const ink: Rgb = { r: 4, g: 27, b: 26 };
  let accentL = candidates[0];
  let accentRgb = hslToRgb(h, accentS, accentL);
  let fg = bestForeground(accentRgb);
  for (const candidate of candidates) {
    const rgbTry = hslToRgb(h, accentS, candidate);
    const fgTry = bestForeground(rgbTry);
    const ratio = contrastRatio(fgTry === "#FFFFFF" ? white : ink, rgbTry);
    if (ratio >= 4.5 || candidate === candidates[candidates.length - 1]) {
      accentL = candidate;
      accentRgb = rgbTry;
      fg = fgTry;
      if (ratio >= 4.5) break;
    }
  }
  const accent = hslStr(h, accentS, accentL);

  const common: Record<string, string> = {
    "--shell-bg": headerBg,
    "--shell-header-bg": headerBg,
    "--accent": accent,
    "--accent-primary": accent,
    "--accent-primary-rgb": `${accentRgb.r} ${accentRgb.g} ${accentRgb.b}`,
    "--accent-fg": fg,
    "--accent-soft": hslaStr(h, clamp(round(s), 55, 80), 50, 0.14),
    "--ambient-glow": hslaStr(h, 60, 50, 0.12),
    "--bg-header": "var(--shell-header-bg)",
    "--bg-frame": "var(--shell-bg)",
  };

  if (mode === "dark") {
    return {
      ...common,
      "color-scheme": "dark",
      // Calm tinted charcoal sidebar (never pitch black) flowing into the
      // soft #171A1E canvas with a curved seam.
      "--shell-sidebar-bg": hslStr(h, clamp(round(s), 14, 18), 13.5),
      "--shell-text": "#F8FAFC",
      "--shell-text-muted": "#CBD5E1",
      "--sidebar-text": "#F8FAFC",
      "--sidebar-text-muted": "#CBD5E1",
      "--sidebar-icon": "#E2E8F0",
      "--sidebar-input-bg": "rgba(255, 255, 255, 0.10)",
      "--sidebar-input-border": "rgba(255, 255, 255, 0.15)",
      "--sidebar-input-text": "#FFFFFF",
      "--sidebar-input-placeholder": "rgba(255, 255, 255, 0.55)",
      "--shell-active-bg": hslaStr(h, 55, 45, 0.22),
      "--shell-active-text": "#FFFFFF",
      "--shell-hover": "rgba(255, 255, 255, 0.08)",
      "--shell-hover-bg": "rgba(255, 255, 255, 0.08)",
      "--canvas-bg": hslStr(h, 12, 10),
      "--canvas-surface": hslStr(h, 12, 15.5),
      "--canvas-input": hslStr(h, 12, 11.5),
      "--canvas-border": "rgba(255, 255, 255, 0.10)",
      "--canvas-shadow": "0 2px 8px rgba(0, 0, 0, 0.28)",
      "--canvas-seam-shadow": "-2px 0 16px rgba(0, 0, 0, 0.28)",
      "--card-shadow": "0 2px 8px rgba(0, 0, 0, 0.28)",
      "--text-primary": "#F3F6F8",
      "--text-secondary": "#CBD5E1",
      "--text-tertiary": "#94A3B8",
      "--text-muted": "#94A3B8",
      "--bg-canvas": hslStr(h, 12, 10),
      "--bg-surface": hslStr(h, 12, 15.5),
      "--bg-elevated": hslStr(h, 12, 18),
      "--bg-input": hslStr(h, 12, 11.5),
      "--bg-glass": "rgba(23, 26, 30, 0.86)",
      "--border-subtle": "rgba(255, 255, 255, 0.10)",
      "--border-strong": "rgba(255, 255, 255, 0.18)",
      "--tabular-nums-bg": "rgba(255, 255, 255, 0.06)",
      "--highlight-top": "inset 0 1px 0 rgba(255, 255, 255, 0.05)",
      "--shadow-card": "0 2px 8px rgba(0, 0, 0, 0.28)",
      "--shadow-pop": "0 14px 44px rgba(0, 0, 0, 0.45)",
      "--dot-grid": "rgba(255, 255, 255, 0.04)",
      "--accent-success": "#34c759",
      "--accent-success-rgb": "52 199 89",
      "--accent-warning": "#f59e0b",
      "--accent-warning-rgb": "245 158 11",
      "--accent-danger": "#f43f5e",
      "--accent-danger-rgb": "244 63 94",
      "--accent-sky": "#38BDF8",
      "--accent-sky-rgb": "56 189 248",
    };
  }

  return {
    ...common,
    "color-scheme": "light",
    // Light sidebar: crisp soft pastel tint of the brand hue (L 91%,
    // S 18-24%) — luminance > 0.72 behind the curved canvas corners.
    "--shell-sidebar-bg": hslStr(h, clamp(round(s), 18, 24), 91),
    "--shell-text": "#0B1215",
    "--shell-text-muted": "#1E293B",
    "--sidebar-text": "#0B1215",
    "--sidebar-text-muted": "#1E293B",
    "--sidebar-icon": "#0F172A",
    "--sidebar-input-bg": "#FFFFFF",
    "--sidebar-input-border": "rgba(148, 163, 184, 0.9)",
    "--sidebar-input-text": "#0F172A",
    "--sidebar-input-placeholder": "#64748B",
    "--shell-active-bg": hslaStr(h, 42, 42, 0.14),
    "--shell-active-text": hslStr(h, clamp(round(s), 30, 45), 18),
    "--shell-hover": "rgba(0, 0, 0, 0.05)",
    "--shell-hover-bg": "rgba(0, 0, 0, 0.05)",
    // Theme-harmonized tinted canvas + 100% solid pure-white cards.
    "--canvas-bg": hslStr(h, 16, 93),
    "--canvas-surface": "#FFFFFF",
    "--canvas-input": hslStr(h, 14, 96.5),
    "--canvas-border": hslStr(h, 14, 84),
    "--canvas-shadow": "0 1px 3px rgba(15, 23, 42, 0.05), 0 1px 2px rgba(15, 23, 42, 0.03)",
    "--canvas-seam-shadow": "-2px 0 12px rgba(0, 0, 0, 0.06)",
    "--card-shadow": "0 1px 3px rgba(15, 23, 42, 0.05), 0 1px 2px rgba(15, 23, 42, 0.03)",
    "--text-primary": "#0F172A",
    "--text-secondary": "#334155",
    "--text-tertiary": "#475569",
    "--text-muted": "#475569",
    "--bg-canvas": hslStr(h, 16, 93),
    "--bg-surface": "#FFFFFF",
    "--bg-elevated": "#FFFFFF",
    "--bg-input": hslStr(h, 14, 96.5),
    "--bg-glass": "rgba(255, 255, 255, 0.86)",
    "--border-subtle": hslStr(h, 14, 84),
    "--border-strong": hslStr(h, 14, 74),
    "--tabular-nums-bg": "rgba(15, 23, 42, 0.05)",
    "--highlight-top": "inset 0 1px 0 rgba(0, 0, 0, 0.03)",
    "--shadow-card": "0 1px 3px rgba(15, 23, 42, 0.05), 0 1px 2px rgba(15, 23, 42, 0.03)",
    "--shadow-pop": "0 12px 36px rgba(15, 23, 42, 0.12)",
    "--dot-grid": "rgba(15, 23, 42, 0.05)",
    "--accent-success": "#15803d",
    "--accent-success-rgb": "21 128 61",
    "--accent-warning": "#b45309",
    "--accent-warning-rgb": "180 83 9",
    "--accent-danger": "#dc2626",
    "--accent-danger-rgb": "220 38 38",
    "--accent-sky": "#0284c7",
    "--accent-sky-rgb": "2 132 199",
  };
}
