// Apple-macOS / Linear-grade settings geometry (Phase 5C): every section
// pairs a crisp header (15px semibold title + 13px muted subtitle) with ONE
// unified grouped list surface (rounded-xl hairline border, divide-y rows,
// translucent canvas surface). Editable groups can carry a subtle tinted
// footer bar for the save action. No boxed-card-in-box nesting.
import type { ReactNode } from "react";

interface SettingsSectionProps {
  title?: string;
  description?: string;
  actions?: ReactNode;
  className?: string;
  /** Tinted footer bar content (e.g. "Unsaved changes" + Save button). */
  footer?: ReactNode;
  children: ReactNode;
}

export function SettingsSection({
  title, description, actions, className = "", footer, children,
}: SettingsSectionProps) {
  return (
    <section data-settings-section="true" className={`w-full ${className}`}>
      {(title || actions) && (
        <div className="mb-2.5 flex flex-wrap items-start justify-between gap-3">
          <div className="min-w-0">
            {title && (
              <h2 className="text-[14.5px] font-semibold text-[var(--text-primary)] tracking-[-0.01em]">
                {title}
              </h2>
            )}
            {description && (
              <p className="text-[12.5px] text-[var(--text-secondary)] mt-0.5 max-w-2xl leading-relaxed">
                {description}
              </p>
            )}
          </div>
          {actions && <div className="shrink-0 flex items-center gap-2">{actions}</div>}
        </div>
      )}
      <div
        data-settings-group="true"
        className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] divide-y divide-[var(--border-subtle)] overflow-hidden"
      >
        {children}
        {footer && (
          <div
            data-settings-footer="true"
            className="px-4 sm:px-5 py-3 bg-[var(--canvas-surface)] flex items-center justify-between gap-3"
          >
            {footer}
          </div>
        )}
      </div>
    </section>
  );
}

interface SettingRowProps {
  title: string;
  description?: string;
  children: ReactNode;
}

/**
 * Grouped-list row: crisp 14px medium title + 13px muted helper on the
 * left, cleanly aligned h-10 control (sm:w-[300px]) on the right.
 */
export function SettingRow({ title, description, children }: SettingRowProps) {
  return (
    <div
      data-setting-row="true"
      className="px-4 sm:px-5 py-3.5 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3"
    >
      <div className="min-w-0 max-w-[560px]">
        <p className="text-[14px] font-semibold text-[var(--text-primary)] leading-snug">{title}</p>
        {description && (
          <p className="text-[13px] text-[var(--text-secondary)] mt-0.5 leading-relaxed">{description}</p>
        )}
      </div>
      <div
        data-setting-row-control="true"
        className="w-full sm:w-[300px] shrink-0 flex justify-start sm:justify-end items-center [&_input]:h-10 sm:[&_input]:h-9 [&_select]:h-10 sm:[&_select]:h-9"
      >
        {children}
      </div>
    </div>
  );
}

type CalloutTone = "accent" | "amber" | "emerald";

const CALLOUT_TONES: Record<CalloutTone, string> = {
  accent: "bg-[var(--accent-soft,rgba(20,184,166,0.10))] text-primary",
  amber: "bg-amber-400/10 text-primary",
  emerald: "bg-emerald-400/10 text-primary",
};

/** Subtle tinted callout strip for status notices — no heavy borders. */
export function SettingsCallout({
  tone = "accent",
  children,
  className = "",
}: {
  tone?: CalloutTone;
  children: ReactNode;
  className?: string;
}) {
  return (
    <div
      data-settings-callout={tone}
      className={`rounded-lg px-3 py-2 text-[12.5px] leading-relaxed ${CALLOUT_TONES[tone]} ${className}`}
    >
      {children}
    </div>
  );
}

/** Compact read-only key/value tile grid — sleek flat tint, no borders. */
export function InfoGrid({ items }: { items: { label: string; value: string }[] }) {
  return (
    <dl className="grid grid-cols-1 sm:grid-cols-2 gap-3 p-4">
      {items.map((it) => (
        <div key={it.label} className="rounded-lg bg-[var(--canvas-bg)] border border-[var(--border-subtle)] px-3.5 py-2.5">
          <dt className="text-[11.5px] font-semibold uppercase tracking-[0.08em] text-tertiary">{it.label}</dt>
          <dd className="text-[13px] font-medium text-primary mt-1 tnum break-words">{it.value}</dd>
        </div>
      ))}
    </dl>
  );
}