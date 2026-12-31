// Small form/control primitives following the component grammar in
// 04_UI_DESIGN_SYSTEM.md: 6px radii, glass/secondary buttons, hairline
// inputs, uppercase 11px labels, pill badges at 15% alpha.
import { useState, type ButtonHTMLAttributes, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes } from "react";
import { Eye, EyeOff } from "lucide-react";

type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";

export function Button({
  variant = "primary",
  busy,
  className = "",
  children,
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: ButtonVariant;
  busy?: boolean;
}) {
  const styles: Record<ButtonVariant, string> = {
    primary: "bg-accent text-[var(--accent-fg)] hover:opacity-90",
    secondary: "hairline bg-surface text-primary hover:bg-white/5",
    ghost: "text-secondary hover:text-primary hover:bg-white/5",
    danger: "bg-danger text-white hover:opacity-90",
  };
  return (
    <button
      {...rest}
      disabled={rest.disabled || busy}
      className={`micro ad-press inline-flex items-center justify-center gap-1.5 h-9 px-4 rounded-lg text-[13.5px] font-semibold disabled:opacity-50 disabled:cursor-not-allowed ${styles[variant]} ${className}`}
    >
      {busy ? "Working…" : children}
    </button>
  );
}

export function Field({
  label,
  hint,
  error,
  className = "",
  children,
}: {
  label: string;
  hint?: string;
  error?: string | null;
  className?: string;
  children: ReactNode;
}) {
  return (
    <label className={`block ${className}`}>
      <span className="block text-[12px] font-semibold text-secondary mb-1.5">
        {label}
      </span>
      {children}
      {error ? (
        <span className="block text-[12.5px] text-danger mt-1">{error}</span>
      ) : hint ? (
        <span className="block text-[12.5px] text-tertiary mt-1">{hint}</span>
      ) : null}
    </label>
  );
}

const inputClass =
  "w-full h-10 sm:h-9 px-3 rounded-lg border border-[var(--border-strong)] bg-[var(--canvas-input)] text-[13.5px] text-primary placeholder:text-tertiary outline-none focus:bg-[var(--canvas-surface)] focus:border-accent focus:ring-2 focus:ring-accent/25 transition-colors";

export function TextInput({
  className = "",
  ...rest
}: InputHTMLAttributes<HTMLInputElement>) {
  return <input {...rest} className={`${inputClass} ${className}`} />;
}

/** Password input with a sleek show/hide toggle inside the field. */
export function PasswordInput({
  className = "",
  ...rest
}: InputHTMLAttributes<HTMLInputElement>) {
  const [visible, setVisible] = useState(false);
  return (
    <span className="relative block">
      <input
        {...rest}
        type={visible ? "text" : "password"}
        className={`${inputClass} pr-9 ${className}`}
      />
      <button
        type="button"
        onClick={() => setVisible((v) => !v)}
        aria-label={visible ? "Hide password" : "Show password"}
        tabIndex={-1}
        className="micro absolute right-1.5 top-1/2 -translate-y-1/2 w-7 h-7 grid place-items-center rounded-md text-tertiary hover:text-primary"
      >
        {visible ? <EyeOff size={14} strokeWidth={1.75} /> : <Eye size={14} strokeWidth={1.75} />}
      </button>
    </span>
  );
}

export function Select({
  className = "",
  children,
  ...rest
}: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select {...rest} className={`${inputClass} appearance-none pr-8 cursor-pointer ${className}`}>
      {children}
    </select>
  );
}

export function Toggle({
  checked,
  onChange,
  label,
}: {
  checked: boolean;
  onChange: (next: boolean) => void;
  label?: string;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      onClick={() => onChange(!checked)}
      data-on={checked ? "true" : "false"}
      className="ad-toggle micro relative w-11 h-6 rounded-full shrink-0"
    >
      <span
        className={`ad-toggle-thumb absolute top-[2px] left-[2px] w-[18px] h-[18px] rounded-full bg-white transition-transform duration-150 ease-out ${
          checked ? "translate-x-5" : "translate-x-0"
        }`}
      />
    </button>
  );
}

type BadgeTone = "accent" | "success" | "warning" | "danger" | "neutral";

export function Badge({
  tone = "neutral",
  children,
}: {
  tone?: BadgeTone;
  children: ReactNode;
}) {
  const tones: Record<BadgeTone, string> = {
    accent: "bg-accent/15 text-accent",
    success: "bg-success/15 text-success",
    warning: "bg-warning/15 text-warning",
    danger: "bg-danger/15 text-danger",
    neutral: "bg-white/10 text-secondary",
  };
  return (
    <span
      className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-semibold uppercase tracking-wider ${tones[tone]}`}
    >
      {children}
    </span>
  );
}

/** Deterministic muted avatar tone from the name — stable per user, calm
 *  in both themes (Linear-style identity chips, never loud). */
const AVATAR_TONES = [
  { bg: "rgba(94,106,210,0.16)", fg: "#7c86e0" },
  { bg: "rgba(56,189,248,0.14)", fg: "#4cc3f7" },
  { bg: "rgba(52,199,89,0.14)", fg: "#4ad06e" },
  { bg: "rgba(255,159,10,0.14)", fg: "#ffb340" },
  { bg: "rgba(236,72,153,0.13)", fg: "#f27ab1" },
  { bg: "rgba(168,85,247,0.14)", fg: "#b97ef5" },
  { bg: "rgba(20,184,166,0.14)", fg: "#3fcbb9" },
];

export function avatarTone(name: string) {
  let h = 0;
  for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) >>> 0;
  return AVATAR_TONES[h % AVATAR_TONES.length];
}

export function Avatar({ name, size = 28 }: { name: string; size?: number }) {
  const letters = name
    .trim()
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase())
    .join("");
  const tone = avatarTone(name || "?");
  return (
    <span
      className="grid place-items-center rounded-full font-semibold shrink-0 select-none"
      style={{
        width: size,
        height: size,
        fontSize: size * 0.38,
        background: tone.bg,
        color: tone.fg,
      }}
    >
      {letters || "?"}
    </span>
  );
}
