// 2-axis appearance store — independent Brand Accent color (ANY hex) and
// Night Mode (dark | light). Persisted per browser in localStorage and
// applied to :root as CSS custom properties on every change. Instance
// defaults come from GET /auth/status when no local choice exists.
import { useCallback, useEffect, useRef, useState } from "react";
import {
  DEFAULT_ACCENT,
  buildAppearanceVars,
  normalizeHex,
  syncThemeColorMeta,
  type Mode,
} from "../utils/colorTheme";

export interface Appearance {
  accentHex: string;
  nightMode: boolean;
}

export interface ThemeController extends Appearance {
  mode: Mode;
  /** True while the administrator has locked theming for every user. */
  themeLocked: boolean;
  setAccentHex: (hex: string) => void;
  setNightMode: (on: boolean) => void;
  toggleNightMode: () => void;
  /** Admin Theming live-preview setters (bypass the personal lock). */
  previewAccentHex: (hex: string) => void;
  previewNightMode: (on: boolean) => void;
  /** Enforce the server's instance defaults immediately (theme lock ON->OFF users). */
  applyThemeLock: (accentHex?: string | null, nightMode?: boolean | null) => void;
  /** Release the lock (admin re-allowed user theming); keeps current values. */
  releaseThemeLock: () => void;
  /** Apply admin instance defaults only when the browser has no saved choice. */
  hydrateInstanceDefaults: (accentHex?: string | null, nightMode?: boolean | null) => void;
}

export const APPEARANCE_KEY = "aetherdrive-appearance";
export const DEFAULT_APPEARANCE: Appearance = { accentHex: DEFAULT_ACCENT, nightMode: true };

export function readStoredAppearance(): Appearance {
  try {
    const raw = localStorage.getItem(APPEARANCE_KEY);
    if (!raw) return DEFAULT_APPEARANCE;
    const parsed = JSON.parse(raw) as Partial<Appearance>;
    return {
      accentHex: normalizeHex(parsed.accentHex ?? "") ?? DEFAULT_ACCENT,
      nightMode: typeof parsed.nightMode === "boolean" ? parsed.nightMode : true,
    };
  } catch {
    return DEFAULT_APPEARANCE;
  }
}

export function hasStoredAppearance(): boolean {
  try {
    return localStorage.getItem(APPEARANCE_KEY) !== null;
  } catch {
    return false;
  }
}

/** Write every theme variable onto :root and set data-mode on <html>. */
export function applyAppearance(a: Appearance): void {
  if (typeof document === "undefined") return;
  const root = document.documentElement;
  const mode: Mode = a.nightMode ? "dark" : "light";
  root.dataset.mode = mode;
  syncThemeColorMeta(a.accentHex);
  const vars = buildAppearanceVars(a.accentHex, mode);
  for (const [key, value] of Object.entries(vars)) {
    if (key === "color-scheme") root.style.colorScheme = value;
    else root.style.setProperty(key, value);
  }
}

// Apply immediately at module load so the first paint is already themed.
applyAppearance(readStoredAppearance());

export function useTheme(): ThemeController {
  const [state, setState] = useState<Appearance>(readStoredAppearance);
  const [themeLocked, setThemeLocked] = useState(false);
  const locked = useRef(false);

  useEffect(() => {
    applyAppearance(state);
    try {
      localStorage.setItem(APPEARANCE_KEY, JSON.stringify(state));
    } catch { /* storage unavailable */ }
  }, [state]);

  const setAccentHex = useCallback((hex: string) => {
    if (locked.current) return; // admin theme lock: personal overrides ignored
    const norm = normalizeHex(hex);
    if (!norm) return;
    setState((prev) => (prev.accentHex === norm ? prev : { ...prev, accentHex: norm }));
  }, []);

  const setNightMode = useCallback((on: boolean) => {
    if (locked.current) return;
    setState((prev) => (prev.nightMode === on ? prev : { ...prev, nightMode: on }));
  }, []);

  const toggleNightMode = useCallback(() => {
    if (locked.current) return;
    setState((prev) => ({ ...prev, nightMode: !prev.nightMode }));
  }, []);

  const previewAccentHex = useCallback((hex: string) => {
    const norm = normalizeHex(hex);
    if (!norm) return;
    setState((prev) => (prev.accentHex === norm ? prev : { ...prev, accentHex: norm }));
  }, []);

  const previewNightMode = useCallback((on: boolean) => {
    setState((prev) => (prev.nightMode === on ? prev : { ...prev, nightMode: on }));
  }, []);

  const applyThemeLock = useCallback(
    (accentHex?: string | null, nightMode?: boolean | null) => {
      locked.current = true;
      setThemeLocked(true);
      const lockedState: Appearance = {
        accentHex: normalizeHex(accentHex ?? "") ?? DEFAULT_ACCENT,
        nightMode: typeof nightMode === "boolean" ? nightMode : true,
      };
      setState((prev) =>
        prev.accentHex === lockedState.accentHex && prev.nightMode === lockedState.nightMode
          ? prev
          : lockedState,
      );
    },
    [],
  );

  const releaseThemeLock = useCallback(() => {
    locked.current = false;
    setThemeLocked(false);
  }, []);

  const hydrateInstanceDefaults = useCallback(
    (accentHex?: string | null, nightMode?: boolean | null) => {
      if (hasStoredAppearance()) return;
      const norm = normalizeHex(accentHex ?? "");
      setState({
        accentHex: norm ?? DEFAULT_ACCENT,
        nightMode: typeof nightMode === "boolean" ? nightMode : true,
      });
    },
    [],
  );

  return {
    ...state,
    mode: state.nightMode ? "dark" : "light",
    themeLocked,
    setAccentHex,
    setNightMode,
    toggleNightMode,
    previewAccentHex,
    previewNightMode,
    applyThemeLock,
    releaseThemeLock,
    hydrateInstanceDefaults,
  };
}
