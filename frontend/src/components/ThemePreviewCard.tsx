// ThemePreviewCard (Phase 6C) — the shared zero-clipping mini live preview
// of the shell + canvas, used by BOTH Personal > Appearance & theme and
// Administration > Theming so the two pages stay pixel-identical. Pure
// CSS tokens, zero images: a mini top bar ("Shell" in crisp white on the
// brand header + search pill + avatar dot), a mini body (w-24 sidebar +
// flex-1 min-w-0 canvas with heading, skeleton rows, and a never-clipping
// "+ New" pill), and optional metadata rows that can never overflow.
interface ThemePreviewCardProps {
  /** Current accent hex (displayed in the metadata row when showMeta). */
  accentHex: string;
  /** Night Mode state (displayed in the metadata row when showMeta). */
  nightMode: boolean;
  /** Render the accent/night-mode metadata rows under the preview. */
  showMeta?: boolean;
  /** Optional data attribute hook for audits. */
  dataAttr?: string;
}

export default function ThemePreviewCard({
  accentHex, nightMode, showMeta = true, dataAttr = "true",
}: ThemePreviewCardProps) {
  return (
    <div className="w-full min-w-0">
      <div
        data-theme-live-preview={dataAttr}
        className="w-full min-w-0 rounded-xl border border-subtle overflow-hidden"
      >
        {/* Mini top bar — brand shell header, crisp white "Shell" label. */}
        <div className="flex items-center gap-2 min-w-0 bg-[color:var(--shell-header-bg)] px-3.5 py-2.5">
          <span className="text-[12.5px] font-semibold text-white shrink-0">Shell</span>
          <span className="flex-1 min-w-0 h-5 rounded-full bg-white/10 px-2 flex items-center">
            <span className="text-[10.5px] text-white/65 truncate">Search…</span>
          </span>
          <span
            aria-hidden="true"
            className="h-5 w-5 rounded-full shrink-0"
            style={{ background: "var(--accent)" }}
          />
        </div>

        {/* Mini body — fixed w-24 sidebar + flexible min-w-0 canvas. */}
        <div
          className="flex min-h-[116px] overflow-hidden"
          style={{ background: "var(--canvas-bg)" }}
        >
          <div
            className="w-24 shrink-0 space-y-2 p-2.5"
            style={{ background: "var(--shell-sidebar-bg)" }}
          >
            <div className="h-2 rounded-full" style={{ background: "var(--canvas-border)" }} />
            <div className="h-2 w-4/5 rounded-full" style={{ background: "var(--canvas-border)" }} />
            <div className="h-2 w-3/5 rounded-full" style={{ background: "var(--canvas-border)" }} />
          </div>
          <div className="flex-1 min-w-0 flex flex-col gap-2 p-3">
            <p className="text-[12px] font-semibold text-primary">Canvas</p>
            <div className="space-y-1.5">
              <div className="h-2 w-4/5 rounded-full" style={{ background: "var(--canvas-border)" }} />
              <div className="h-2 w-3/5 rounded-full" style={{ background: "var(--canvas-border)" }} />
            </div>
            <span
              className="mt-auto self-start whitespace-nowrap rounded-full px-2.5 py-1 text-[11px] font-semibold"
              style={{ background: "var(--accent)", color: "var(--accent-fg)" }}
            >
              + New
            </span>
          </div>
        </div>
      </div>

      {showMeta && (
        <dl className="mt-4 space-y-2 text-[13px]" data-theme-preview-meta="true">
          <div className="flex items-center justify-between gap-3 min-w-0">
            <dt className="text-secondary shrink-0">Accent color</dt>
            <dd className="text-primary font-medium tnum min-w-0 truncate">{accentHex}</dd>
          </div>
          <div className="flex items-center justify-between gap-3 min-w-0">
            <dt className="text-secondary shrink-0">Night Mode</dt>
            <dd className="text-primary font-medium min-w-0 truncate">
              {nightMode ? "On (dark canvas)" : "Off (light canvas)"}
            </dd>
          </div>
        </dl>
      )}
    </div>
  );
}