// FilesSettingsShortcuts (Phase 5C) — the "Keyboard shortcuts" panel: a
// clean grouped cheat-sheet (Actions / Selection / Navigation / View) with
// crisp <kbd> caps. Every listed shortcut is wired live in FilesPage via
// useFilesShortcuts and only fires when no input/modal has focus.
const GROUPS: { title: string; rows: { keys: string[]; label: string }[] }[] = [
  {
    title: "Actions",
    rows: [
      { keys: ["F2"], label: "Rename the selected item" },
      { keys: ["Delete"], label: "Move selected item(s) to Trash" },
      { keys: ["Space"], label: "Quick preview the selected file" },
    ],
  },
  {
    title: "Selection",
    rows: [
      { keys: ["Ctrl", "A"], label: "Select all items in this folder" },
      { keys: ["Esc"], label: "Deselect all / close the drawer" },
    ],
  },
  {
    title: "Navigation",
    rows: [
      { keys: ["Alt", "↑"], label: "Go to the parent folder" },
      { keys: ["?"], label: "Open this Keyboard shortcuts list" },
    ],
  },
  {
    title: "View",
    rows: [
      { keys: ["V"], label: "Toggle List / Grid view" },
      { keys: ["Ctrl", "K"], label: "Open the command palette (anywhere)" },
    ],
  },
];

export default function FilesSettingsShortcuts() {
  return (
    <div className="space-y-6" data-files-settings-shortcuts="true">
      <div className="mb-1">
        <h3 className="text-[15px] font-semibold text-[var(--text-primary)]">Keyboard shortcuts</h3>
        <p className="text-[13px] text-[var(--text-secondary)] mt-0.5">
          Shortcuts work in the Files explorer whenever no text field or dialog has focus.
        </p>
      </div>
      {GROUPS.map((g) => (
        <section key={g.title}>
          <div className="mb-3">
            <h4 className="text-[13px] font-semibold uppercase tracking-[0.08em] text-tertiary">{g.title}</h4>
          </div>
          <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] divide-y divide-[var(--border-subtle)] overflow-hidden">
            {g.rows.map((r) => (
              <div key={r.label} className="px-5 py-3 flex items-center justify-between gap-3" data-shortcut-row={r.label}>
                <span className="text-[13.5px] text-primary">{r.label}</span>
                <span className="flex items-center gap-1 shrink-0">
                  {r.keys.map((k) => (
                    <kbd
                      key={k}
                      className="min-w-[26px] text-center px-1.5 py-1 text-[11px] font-semibold rounded-md border border-[var(--border-subtle)] bg-[var(--canvas-surface)] text-secondary leading-none"
                    >
                      {k}
                    </kbd>
                  ))}
                </span>
              </div>
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}