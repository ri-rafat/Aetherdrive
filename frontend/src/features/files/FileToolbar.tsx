// File explorer command bar (Phase 6B/6C) — ONE clean 52px horizontal axis
// on >= sm; on < sm it becomes two tidy rows (New + breadcrumbs on top,
// scrollable filter pills + view toggle below) with zero page overflow.
// LEFT: vibrant "+ New" pill · hairline divider · crisp breadcrumb trail.
// The sidebar toggle now lives ONCE in the unified top header (AppHeader).
// RIGHT: custom portaled filter pills (Type / Modified / Tags — zero native
// <select>) and the segmented List/Grid toggle.
// Hidden file inputs live at the stable root of FilesPage (never here).
import { useMemo } from "react";
import {
  CalendarClock, ChevronDown, ChevronRight, Clock, FileImage, FileText, FileVideo,
  Folder, FolderPlus, FolderUp, FilePlus2, LayoutGrid, List, Music,
  Tag as TagIcon, Trash2, Upload, Archive,
} from "lucide-react";
import type { BreadcrumbCrumb, Tag } from "../../api/types";
import DropdownMenu, { useDropdown, type MenuItem } from "../../components/DropdownMenu";

interface FileToolbarProps {
  title: string;
  isAllView: boolean;
  isTrash: boolean;
  breadcrumbs: BreadcrumbCrumb[];
  trashCount: number;
  canCreate: boolean;
  showFilters: boolean;
  typeFilter: string;
  modifiedFilter: string;
  tagFilter: string;
  tags: Tag[];
  layout: "list" | "grid";
  onNavigateFolder: (id: string | null) => void;
  onTypeFilter: (v: string) => void;
  onModifiedFilter: (v: string) => void;
  onTagFilter: (v: string) => void;
  onLayout: (v: "list" | "grid") => void;
  onPickFiles: () => void;
  onPickFolder: () => void;
  onNewFolder: () => void;
  onNewNote: (kind: "markdown" | "text") => void;
  onEmptyTrash: () => void;
}

export default function FileToolbar(props: FileToolbarProps) {
  const dd = useDropdown();
  const typeDd = useDropdown();
  const modDd = useDropdown();
  const tagDd = useDropdown();

  const newItems = useMemo<MenuItem[]>(
    () => [
      { id: "upload-files", label: "Upload files", icon: Upload, onSelect: props.onPickFiles },
      { id: "upload-folder", label: "Upload folder", icon: FolderUp, onSelect: props.onPickFolder },
      { id: "new-folder", label: "New folder", icon: FolderPlus, separatorBefore: true, onSelect: props.onNewFolder },
      { id: "new-markdown", label: "New markdown note", icon: FilePlus2, onSelect: () => props.onNewNote("markdown") },
      { id: "new-text", label: "New text note", icon: FileText, onSelect: () => props.onNewNote("text") },
    ],
    [props.onPickFiles, props.onPickFolder, props.onNewFolder, props.onNewNote], // eslint-disable-line react-hooks/exhaustive-deps
  );

  const typeItems = useMemo<MenuItem[]>(
    () => [
      { id: "type-all", label: "All types", icon: LayoutGrid, onSelect: () => props.onTypeFilter("") },
      { id: "type-folder", label: "Folders", icon: Folder, onSelect: () => props.onTypeFilter("folder") },
      { id: "type-image", label: "Images", icon: FileImage, onSelect: () => props.onTypeFilter("image") },
      { id: "type-video", label: "Videos", icon: FileVideo, onSelect: () => props.onTypeFilter("video") },
      { id: "type-audio", label: "Audio", icon: Music, onSelect: () => props.onTypeFilter("audio") },
      { id: "type-document", label: "Documents", icon: FileText, onSelect: () => props.onTypeFilter("document") },
      { id: "type-archive", label: "Archives", icon: Archive, onSelect: () => props.onTypeFilter("archive") },
    ],
    [props.onTypeFilter], // eslint-disable-line react-hooks/exhaustive-deps
  );

  const modItems = useMemo<MenuItem[]>(
    () => [
      { id: "mod-any", label: "Any time", icon: CalendarClock, onSelect: () => props.onModifiedFilter("") },
      { id: "mod-today", label: "Today", icon: Clock, onSelect: () => props.onModifiedFilter("today") },
      { id: "mod-7d", label: "Last 7 days", icon: Clock, onSelect: () => props.onModifiedFilter("7d") },
      { id: "mod-30d", label: "Last 30 days", icon: Clock, onSelect: () => props.onModifiedFilter("30d") },
    ],
    [props.onModifiedFilter], // eslint-disable-line react-hooks/exhaustive-deps
  );

  const tagItems = useMemo<MenuItem[]>(
    () => [
      { id: "tag-all", label: "All tags", icon: TagIcon, onSelect: () => props.onTagFilter("") },
      ...props.tags.map((t) => ({
        id: `tag-${t.id}`, label: t.name, icon: TagIcon, onSelect: () => props.onTagFilter(t.id),
      })),
    ],
    [props.tags, props.onTagFilter], // eslint-disable-line react-hooks/exhaustive-deps
  );

  const pillCls = (active: boolean) =>
    `micro h-8 px-3 rounded-lg border text-[13.5px] font-semibold inline-flex items-center gap-1.5 shrink-0 transition-colors ${
      active
        ? "border-accent/40 bg-accent/15 text-accent"
        : "border-transparent bg-transparent text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--canvas-surface)]"
    }`;
  const crumbLink = "micro px-1.5 py-1 rounded-lg truncate text-[14.5px] font-semibold text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-white/5";
  const crumbCurrent = "text-[15.5px] font-bold text-[var(--text-primary)] truncate px-1.5 py-1";

  return (
    <div
      data-file-toolbar="true"
      className="shrink-0 border-b border-[var(--border-subtle)] px-4 sm:px-5 py-2 sm:py-0 sm:h-[54px] flex flex-col sm:flex-row sm:items-center justify-between gap-2 sm:gap-4"
    >
      {/* Left cluster — flush-left + New, one horizontal axis */}
      <div className="flex items-center gap-3 min-w-0 flex-1">
        {props.canCreate && (
          <>
            <button
              ref={dd.triggerRef}
              type="button"
              onClick={dd.toggle}
              aria-haspopup="menu"
              aria-expanded={dd.open}
              className="micro h-9 px-4 rounded-xl bg-accent text-[var(--accent-fg)] font-semibold text-[14.5px] flex items-center gap-2 hover:opacity-90 shadow-sm shrink-0"
            >
              + New
              <ChevronDown size={15} strokeWidth={2.2} />
            </button>
            <DropdownMenu
              open={dd.open}
              anchorEl={dd.anchor}
              onClose={dd.close}
              items={newItems}
              label="Create new"
              width={228}
              align="left"
            />
          </>
        )}

        <span className="h-5 w-px bg-[var(--border-subtle)] shrink-0" aria-hidden="true" />

        <nav aria-label="Breadcrumbs" className="flex items-center gap-0.5 min-w-0 overflow-hidden text-[14.5px]">
          {props.isAllView ? (
            <>
              <button
                type="button"
                onClick={() => props.onNavigateFolder(null)}
                className={props.breadcrumbs.length === 0 ? crumbCurrent : crumbLink}
              >
                All files
              </button>
              {props.breadcrumbs.map((c, i) => {
                const last = i === props.breadcrumbs.length - 1;
                return (
                  <span key={c.id} className="flex items-center gap-0.5 min-w-0">
                    <ChevronRight size={15} strokeWidth={1.8} className="text-tertiary shrink-0" />
                    <button
                      type="button"
                      onClick={() => props.onNavigateFolder(c.id)}
                      title={c.name}
                      className={`${last ? crumbCurrent : crumbLink} max-w-[180px]`}
                    >
                      {c.name}
                    </button>
                  </span>
                );
              })}
            </>
          ) : (
            <span className={crumbCurrent}>{props.title}</span>
          )}
        </nav>
      </div>

      {/* Right cluster — on < sm this becomes a clean SECOND row that
          scrolls horizontally (zero page overflow); >= sm it stays flush
          right on the single 52px axis. */}
      <div className="flex items-center gap-2 shrink-0 w-full sm:w-auto overflow-x-auto sm:overflow-visible">
        {props.isTrash && props.trashCount > 0 && (
          <button
            type="button"
            onClick={props.onEmptyTrash}
            className="micro h-9 px-3.5 rounded-xl hairline bg-danger/10 text-[13.5px] font-medium text-danger hover:bg-danger/20 inline-flex items-center gap-1.5 shrink-0"
          >
            <Trash2 size={15} strokeWidth={1.8} />
            Empty trash
          </button>
        )}

        {props.showFilters && (
          <div className="flex items-center gap-2">
            <button
              ref={typeDd.triggerRef}
              type="button"
              onClick={typeDd.toggle}
              aria-label="Type filter"
              aria-haspopup="menu"
              aria-expanded={typeDd.open}
              data-filter-pill="type"
              className={pillCls(!!props.typeFilter)}
            >
              <FileText size={15} strokeWidth={1.8} />
              Type
              {props.typeFilter && <span className="w-1.5 h-1.5 rounded-full bg-accent" aria-hidden="true" />}
            </button>
            <DropdownMenu open={typeDd.open} anchorEl={typeDd.anchor} onClose={typeDd.close} items={typeItems} label="Type filter" width={200} />

            <button
              ref={modDd.triggerRef}
              type="button"
              onClick={modDd.toggle}
              aria-label="Modified filter"
              aria-haspopup="menu"
              aria-expanded={modDd.open}
              data-filter-pill="modified"
              className={pillCls(!!props.modifiedFilter)}
            >
              <CalendarClock size={15} strokeWidth={1.8} />
              Modified
              {props.modifiedFilter && <span className="w-1.5 h-1.5 rounded-full bg-accent" aria-hidden="true" />}
            </button>
            <DropdownMenu open={modDd.open} anchorEl={modDd.anchor} onClose={modDd.close} items={modItems} label="Modified filter" width={196} />

            <button
              ref={tagDd.triggerRef}
              type="button"
              onClick={tagDd.toggle}
              aria-label="Tags filter"
              aria-haspopup="menu"
              aria-expanded={tagDd.open}
              data-filter-pill="tags"
              className={pillCls(!!props.tagFilter)}
            >
              <TagIcon size={15} strokeWidth={1.8} />
              Tags
              {props.tagFilter && <span className="w-1.5 h-1.5 rounded-full bg-accent" aria-hidden="true" />}
            </button>
            <DropdownMenu open={tagDd.open} anchorEl={tagDd.anchor} onClose={tagDd.close} items={tagItems} label="Tags filter" width={200} />
          </div>
        )}

        {props.showFilters && (
          <div className="flex hairline rounded-xl bg-surface p-1 shrink-0">
            <button
              type="button"
              onClick={() => props.onLayout("list")}
              aria-label="List view"
              aria-pressed={props.layout === "list"}
              className={`micro w-8 h-7 grid place-items-center rounded-lg ${
                props.layout === "list" ? "bg-accent/15 text-accent" : "text-secondary hover:text-primary"
              }`}
            >
              <List size={16} strokeWidth={1.9} />
            </button>
            <button
              type="button"
              onClick={() => props.onLayout("grid")}
              aria-label="Grid view"
              aria-pressed={props.layout === "grid"}
              className={`micro w-8 h-7 grid place-items-center rounded-lg ${
                props.layout === "grid" ? "bg-accent/15 text-accent" : "text-secondary hover:text-primary"
              }`}
            >
              <LayoutGrid size={16} strokeWidth={1.9} />
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
