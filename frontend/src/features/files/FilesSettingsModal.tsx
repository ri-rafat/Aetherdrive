// FilesSettingsModal (Phase 5C) — the rich 2-pane "Files settings" dialog
// opened from the Files sidebar (never a redirect to general Settings).
// Left: 196px nav (General / Appearance / Warnings / WebDAV & Drive /
// Keyboard shortcuts). Right: scrollable panel wired live into the
// persisted filePrefs store.
import { useEffect, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import {
  AlertTriangle, Eye, Keyboard, Server, SlidersHorizontal, X, Settings2,
} from "lucide-react";
import { Toggle } from "../../components/controls";
import { setFilePref, useFilePrefs, type FilePrefs } from "../../stores/filePrefs";
import FilesSettingsWebDAV from "./FilesSettingsWebDAV";
import FilesSettingsShortcuts from "./FilesSettingsShortcuts";

export type FilesSettingsTab =
  | "general" | "appearance" | "additional" | "warnings" | "webdav" | "shortcuts";

const TABS: { id: FilesSettingsTab; label: string; icon: React.ElementType }[] = [
  { id: "general", label: "General", icon: SlidersHorizontal },
  { id: "appearance", label: "Appearance", icon: Eye },
  { id: "additional", label: "Additional settings", icon: Settings2 },
  { id: "warnings", label: "Warnings", icon: AlertTriangle },
  { id: "webdav", label: "WebDAV & Drive", icon: Server },
  { id: "shortcuts", label: "Keyboard shortcuts", icon: Keyboard },
];

function SwitchRow({
  title, hint, prefKey,
}: { title: string; hint: string; prefKey: keyof FilePrefs }) {
  const prefs = useFilePrefs();
  const value = prefs[prefKey];
  return (
    <div className="px-5 py-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3" data-file-pref-row={prefKey}>
      <div className="min-w-0">
        <p className="text-[14px] font-medium text-primary leading-snug">{title}</p>
        <p className="text-[13px] text-secondary mt-0.5 leading-relaxed">{hint}</p>
      </div>
      <div className="shrink-0">
        <Toggle
          checked={value === true}
          onChange={(next) => setFilePref(prefKey, next as never)}
          label={title}
        />
      </div>
    </div>
  );
}

function Group({ children }: { children: ReactNode }) {
  return (
    <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] divide-y divide-[var(--border-subtle)] overflow-hidden">
      {children}
    </div>
  );
}

function SectionHeader({ title, subtitle }: { title: string; subtitle: string }) {
  return (
    <div className="mb-3">
      <h3 className="text-[15px] font-semibold text-[var(--text-primary)]">{title}</h3>
      <p className="text-[13px] text-[var(--text-secondary)] mt-0.5">{subtitle}</p>
    </div>
  );
}

function GeneralPanel() {
  const prefs = useFilePrefs();
  const views: { id: FilePrefs["defaultView"]; label: string }[] = [
    { id: "all", label: "All files" },
    { id: "recent", label: "Recent" },
    { id: "favorites", label: "Favorites" },
  ];
  return (
    <div className="space-y-6">
      <section>
        <SectionHeader title="Browsing" subtitle="How the Files explorer orders and reveals items." />
        <Group>
          <SwitchRow title="Sort favorites first" hint="Starred items always appear at the top." prefKey="sortFavoritesFirst" />
          <SwitchRow title="Sort folders before files" hint="Folders are listed above plain files." prefKey="sortFoldersFirst" />
          <SwitchRow title="Enable folder tree view" hint="Show the Folder tree section in the sidebar." prefKey="showFolderTree" />
        </Group>
      </section>
      <section>
        <SectionHeader title="Default view" subtitle="The view the Files workspace opens with." />
        <div className="inline-flex rounded-lg border border-[var(--border-subtle)] bg-[var(--canvas-bg)] p-1 gap-1" role="radiogroup" aria-label="Default view">
          {views.map((v) => (
            <button
              key={v.id}
              role="radio"
              aria-checked={prefs.defaultView === v.id}
              data-default-view={v.id}
              onClick={() => setFilePref("defaultView", v.id)}
              className={`micro h-8 px-3.5 rounded-md text-[13px] font-medium transition-colors ${
                prefs.defaultView === v.id
                  ? "bg-accent text-[var(--accent-fg)]"
                  : "text-secondary hover:text-primary"
              }`}
            >
              {v.label}
            </button>
          ))}
        </div>
      </section>
    </div>
  );
}

export default function FilesSettingsModal({
  open, initialTab = "general", onClose,
}: { open: boolean; initialTab?: FilesSettingsTab; onClose: () => void }) {
  const [tab, setTab] = useState<FilesSettingsTab>(initialTab);

  useEffect(() => { if (open) setTab(initialTab); }, [open, initialTab]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") onClose(); };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  if (!open) return null;

  return createPortal(
    <div
      className="fixed inset-0 z-50 grid place-items-center p-3 sm:p-5 modal-backdrop ad-backdrop-in"
      onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Files settings"
        data-files-settings-modal="true"
        className="w-full max-w-[780px] h-[min(640px,88dvh)] rounded-2xl overflow-hidden flex flex-col md:flex-row modal-card ad-modal-in hairline bg-elevated"
      >
        {/* Left nav (>= md) — on < md it becomes a clean horizontal
            scrollable top tab strip so the 196px column never squeezes
            the panel on phones. */}
        <nav className="w-full md:w-[196px] shrink-0 bg-[var(--canvas-surface)] border-b md:border-b-0 md:border-r border-[var(--border-subtle)] p-2 md:p-3 flex flex-col min-w-0">
          <div className="flex items-center justify-between gap-2 px-2 pb-2 md:pb-3 shrink-0">
            <h2 className="text-[14px] font-semibold text-primary truncate">Files settings</h2>
            <button
              onClick={onClose}
              aria-label="Close files settings"
              className="micro w-6 h-6 grid place-items-center rounded-md text-tertiary hover:text-primary hover:bg-white/5 shrink-0"
            >
              <X size={14} strokeWidth={1.75} />
            </button>
          </div>
          <div className="flex md:flex-col gap-1 md:gap-0.5 overflow-x-auto md:overflow-x-visible md:overflow-y-auto pb-1 md:pb-0">
            {TABS.map((t) => (
              <button
                key={t.id}
                data-files-settings-tab={t.id}
                aria-current={tab === t.id ? "page" : undefined}
                onClick={() => setTab(t.id)}
                className={`micro flex items-center gap-2 md:gap-2.5 w-auto md:w-full h-9 px-2.5 rounded-lg text-[13px] font-medium whitespace-nowrap shrink-0 md:shrink transition-colors ${
                  tab === t.id
                    ? "bg-accent/15 text-accent"
                    : "text-secondary hover:text-primary hover:bg-white/5"
                }`}
              >
                <t.icon size={15} strokeWidth={1.75} className="shrink-0" />
                <span className="truncate text-left">{t.label}</span>
              </button>
            ))}
          </div>
        </nav>

        {/* Right scrollable content */}
        <div className="flex-1 min-w-0 overflow-y-auto p-4 md:p-6" data-files-settings-panel={tab}>
          {tab === "general" && <GeneralPanel />}
          {tab === "appearance" && (
            <section>
              <SectionHeader title="Appearance" subtitle="Columns, extensions, hidden files, and previews." />
              <Group>
                <SwitchRow title="Show hidden files" hint="Reveal dotfiles like .env and .htaccess." prefKey="showHiddenFiles" />
                <SwitchRow title="Show file type column" hint="Add a Type column to the list view." prefKey="showTypeColumn" />
                <SwitchRow title="Show file extensions" hint="Display .pdf / .zip suffixes on filenames." prefKey="showFileExtensions" />
                <SwitchRow title="Crop image previews" hint="Fill grid tiles with cropped image previews." prefKey="cropGridPreviews" />
              </Group>
            </section>
          )}
          {tab === "additional" && (
            <section>
              <SectionHeader title="Additional settings" subtitle="Extra browsing conveniences for the Files workspace." />
              <Group>
                <SwitchRow
                  title="Show quick-access recent strip"
                  hint="Show a horizontal strip of recent files at the top of All files."
                  prefKey="showQuickAccessStrip"
                />
              </Group>
            </section>
          )}
          {tab === "warnings" && (
            <section>
              <SectionHeader title="Warnings" subtitle="Confirmation dialogs before destructive actions." />
              <Group>
                <SwitchRow title="Warn before changing a file extension" hint="Confirm when a rename changes the file type." prefKey="warnExtensionChange" />
                <SwitchRow title="Warn before deleting a file" hint="Confirm before moving items to the Trash." prefKey="warnBeforeDelete" />
              </Group>
            </section>
          )}
          {tab === "webdav" && <FilesSettingsWebDAV />}
          {tab === "shortcuts" && <FilesSettingsShortcuts />}
        </div>
      </div>
    </div>,
    document.body,
  );
}