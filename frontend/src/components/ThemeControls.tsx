// ThemeControls — shared 2-axis appearance editor used by Personal >
// Appearance & theme and Admin > Theming (instance defaults). Swatches +
// ONE clean custom-color row (native picker button + editable hex input,
// no duplicate dot/hex readout) + independent Night Mode toggle.
import { useEffect, useState } from "react";
import { Check, Moon, Palette, Sun } from "lucide-react";
import { ACCENT_SWATCHES, normalizeHex } from "../utils/colorTheme";
import { Toggle } from "./controls";

interface ThemeControlsProps {
  accentHex: string;
  nightMode: boolean;
  onAccent: (hex: string) => void;
  onNightMode: (on: boolean) => void;
  idPrefix?: string;
  /** "Night Mode" personally, "Instance Default Night Mode" in Administration. */
  nightLabel?: string;
}

export default function ThemeControls({
  accentHex,
  nightMode,
  onAccent,
  onNightMode,
  idPrefix = "theme",
  nightLabel = "Night Mode",
}: ThemeControlsProps) {
  const [draft, setDraft] = useState(accentHex);

  useEffect(() => {
    setDraft(accentHex);
  }, [accentHex]);

  const onHexInput = (value: string) => {
    setDraft(value);
    const norm = normalizeHex(value);
    if (norm) onAccent(norm);
  };

  return (
    // Phase 6C: px-5/py-4 keeps swatches, picker rows and labels >= 16px
    // clear of the parent settings card borders (no content hugging edges).
    <div className="space-y-5 px-4 sm:px-5 py-4">
      {/* Axis 1 — Brand / Accent color */}
      <div className="space-y-3">
        <div>
            <p className="text-[13px] font-medium text-primary">Brand &amp; accent color</p>
            <p className="text-[12px] text-secondary mt-0.5">
              Eight curated cloud hues — or pick any custom color for the outer shell, active pill, and accent controls.
            </p>
          </div>

          <div className="flex flex-wrap gap-2.5" role="group" aria-label="Accent color swatches">
            {ACCENT_SWATCHES.map((s) => {
              const active = accentHex.toUpperCase() === s.hex;
              return (
                <button
                  key={s.hex}
                  type="button"
                  aria-label={`Accent ${s.name}`}
                  aria-pressed={active}
                  title={`${s.name} ${s.hex}`}
                  onClick={() => onAccent(s.hex)}
                  className={`micro relative w-8 h-8 rounded-full grid place-items-center ring-offset-2 ring-offset-canvas shadow-sm ${
                    active ? "ring-2 ring-accent" : "hover:scale-105"
                  }`}
                  style={{ background: s.hex }}
                >
                  {active && <Check size={15} strokeWidth={2.6} color="#FFFFFF" />}
                </button>
              );
            })}
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            <label
              htmlFor={`${idPrefix}-picker`}
              className="flex items-center gap-2 h-9 px-3 rounded-lg border border-[var(--border-strong)] bg-[var(--canvas-input)] text-[12px] text-secondary cursor-pointer"
            >
              <Palette size={14} strokeWidth={1.75} className="text-accent" />
              Custom color
            </label>
            <input
              id={`${idPrefix}-picker`}
              type="color"
              aria-label="Custom accent color"
              value={accentHex}
              onChange={(e) => onAccent(e.target.value)}
              className="sr-only"
            />
            <input
              id={`${idPrefix}-hex`}
              type="text"
              aria-label="Custom accent hex"
              value={draft}
              spellCheck={false}
              autoComplete="off"
              onChange={(e) => onHexInput(e.target.value)}
              onBlur={() => {
                const norm = normalizeHex(draft);
                setDraft(norm ?? accentHex);
                if (norm) onAccent(norm);
              }}
              placeholder="#0D9488"
              className="w-28 h-9 px-3 rounded-lg border border-[var(--border-strong)] bg-[var(--canvas-input)] text-[12px] text-primary placeholder:text-tertiary outline-none focus:bg-[var(--canvas-surface)] focus:border-accent focus:ring-2 focus:ring-accent/25"
            />
          </div>
      </div>

      {/* Axis 2 — Night Mode, completely independent */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 pt-4 border-t border-subtle">
        <div>
          <p className="text-[13px] font-medium text-primary flex items-center gap-2">
            {nightMode ? (
              <Moon size={14} strokeWidth={1.8} className="text-accent" />
            ) : (
              <Sun size={14} strokeWidth={1.8} className="text-accent" />
            )}
            {nightLabel}
          </p>
          <p className="text-[12px] text-secondary mt-0.5">
            {nightMode
              ? "Dark canvas layered inside your colored shell."
              : "Crisp white canvas inside your colored shell."}
          </p>
        </div>
        <div className="flex items-center gap-2.5 shrink-0">
          <span className="text-[11px] font-medium text-secondary">
            {nightMode ? "Night" : "Day"}
          </span>
          <Toggle checked={nightMode} onChange={onNightMode} label="Night mode" />
        </div>
      </div>
    </div>
  );
}
