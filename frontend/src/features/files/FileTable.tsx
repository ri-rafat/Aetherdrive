// Rich file table (List View): generous 50px desktop / 56px touch rows,
// 14px medium names, multi-select checkboxes, sortable Name/Size/Modified
// columns, per-row actions, theme-token row hover, and the footer summary
// with tabular nums. On < sm the Size/Modified columns fold into ONE
// subtle second metadata line ("12.4 MB · 2h ago") — zero h-scroll.
import type { MouseEvent } from "react";
import { ArrowDown, ArrowUp, Share2, Star } from "lucide-react";
import type { File as FileModel, Summary } from "../../api/types";
import { formatBytes, formatDateTime, formatRelativeTime } from "../../lib/format";
import { FileTypeIcon } from "./fileIcons";
import FileActions, { type FileActionHandlers } from "./FileActions";
import { useFilePrefs } from "../../stores/filePrefs";
import { displayFileName, fileTypeLabel } from "./applyFilePrefs";

interface FileTableProps {
  items: FileModel[];
  summary: Summary;
  selected: Set<string>;
  isTrash: boolean;
  sort: "name" | "size" | "updated_at";
  order: "asc" | "desc";
  onSort: (sort: "name" | "size" | "updated_at") => void;
  onToggleSelect: (id: string, checked: boolean) => void;
  onToggleAll: (checked: boolean) => void;
  onOpenFolder: (id: string) => void;
  onPreview: (f: FileModel) => void;
  onContextMenu: (f: FileModel, e: MouseEvent) => void;
  onModifierSelect: (f: FileModel, e: MouseEvent) => void;
  handlers: FileActionHandlers;
}

export default function FileTable({
  items, summary, selected, isTrash, sort, order,
  onSort, onToggleSelect, onToggleAll, onOpenFolder, onPreview,
  onContextMenu, onModifierSelect, handlers,
}: FileTableProps) {
  const prefs = useFilePrefs();
  const allChecked = items.length > 0 && items.every((i) => selected.has(i.id));
  const arrow = (field: typeof sort) =>
    sort === field ? (
      order === "asc" ? <ArrowUp size={12} /> : <ArrowDown size={12} />
    ) : null;

  return (
    <div>
      <div className="card rounded-panel overflow-hidden">
        <table className="w-full text-left border-collapse table-fixed">
          <thead>
            <tr className="text-[12px] font-semibold tracking-[0.04em] text-tertiary border-b border-subtle">
              <th className="w-11 px-3 py-3">
                <input
                  type="checkbox"
                  aria-label="Select all"
                  checked={allChecked}
                  onChange={(e) => onToggleAll(e.target.checked)}
                  className="ad-check"
                />
              </th>
              <th className="px-3 py-3 font-semibold">
                <button onClick={() => onSort("name")} className="micro inline-flex items-center gap-1 hover:text-primary">
                  Name {arrow("name")}
                </button>
              </th>
              {prefs.showTypeColumn && (
                <th data-file-type-col="true" className="hidden lg:table-cell w-24 px-3 py-3 font-semibold">
                  Type
                </th>
              )}
              <th className="hidden sm:table-cell w-24 px-3 py-3 font-semibold">
                <button onClick={() => onSort("size")} className="micro inline-flex items-center gap-1 hover:text-primary">
                  Size {arrow("size")}
                </button>
              </th>
              <th className="hidden md:table-cell w-40 px-3 py-3 font-semibold">
                <button onClick={() => onSort("updated_at")} className="micro inline-flex items-center gap-1 hover:text-primary">
                  Modified {arrow("updated_at")}
                </button>
              </th>
              <th className="w-12 px-2 py-3" />
            </tr>
          </thead>
          <tbody>
            {items.map((f) => {
              const checked = selected.has(f.id);
              return (
                <tr
                  key={f.id}
                  data-file-row="true"
                  onContextMenu={(e) => { e.preventDefault(); onContextMenu(f, e); }}
                  onClickCapture={(e) => {
                    if (e.ctrlKey || e.metaKey || e.shiftKey) {
                      e.preventDefault();
                      e.stopPropagation();
                      onModifierSelect(f, e);
                    }
                  }}
                  className={`h-[56px] sm:h-[50px] border-b border-subtle last:border-0 transition-colors ${
                    checked ? "bg-accent/[0.07]" : "hover:bg-[var(--canvas-surface)]/60"
                  }`}
                >
                  <td className="px-3 py-0 align-middle">
                    <input
                      type="checkbox"
                      aria-label={`Select ${f.name}`}
                      checked={checked}
                      onChange={(e) => onToggleSelect(f.id, e.target.checked)}
                      className="ad-check"
                    />
                  </td>
                  <td className="px-3 py-0 align-middle min-w-0">
                    <div className="flex items-center gap-2.5 min-w-0">
                      <FileTypeIcon file={f} size={18} />
                      <button
                        onClick={() => (f.is_folder ? onOpenFolder(f.id) : onPreview(f))}
                        title={f.name}
                        data-file-name-label="true"
                        className="micro text-[15px] font-medium text-primary hover:text-accent truncate text-left min-w-0 flex-1"
                      >
                        {displayFileName(f, prefs)}
                      </button>
                      {f.is_starred && (
                        <Star size={12} strokeWidth={2} className="text-warning fill-current shrink-0" />
                      )}
                    </div>
                    {/* < sm: the hidden Size/Modified columns fold into ONE
                        subtle second metadata line ("12.4 MB · 2h ago"). */}
                    <p
                      data-file-row-meta="true"
                      className="sm:hidden text-[12.5px] font-medium text-[var(--text-secondary)] tnum mt-0.5 truncate pl-7"
                    >
                      {f.is_folder
                        ? "Folder"
                        : `${formatBytes(f.size_bytes)} · ${formatRelativeTime(f.updated_at)}`}
                    </p>
                  </td>
                  {prefs.showTypeColumn && (
                    <td data-file-type-cell="true" className="hidden lg:table-cell px-3 py-0 align-middle text-[13.5px] font-medium text-[var(--text-secondary)] truncate">
                      {fileTypeLabel(f)}
                    </td>
                  )}
                  <td className="hidden sm:table-cell px-3 py-0 align-middle text-[13.5px] font-medium text-[var(--text-secondary)] tnum truncate">
                    {f.is_folder ? "—" : formatBytes(f.size_bytes)}
                  </td>
                  <td className="hidden md:table-cell px-3 py-0 align-middle text-[13.5px] font-medium text-[var(--text-secondary)] tnum truncate">
                    {formatDateTime(f.updated_at)}
                  </td>
                  <td className="px-1.5 py-0 align-middle text-right">
                    {!isTrash && (
                      <button
                        onClick={() => handlers.onShare(f)}
                        aria-label={`Share ${f.name}`}
                        title="Share"
                        className="micro w-7 h-7 grid place-items-center rounded-lg text-tertiary hover:text-accent hover:bg-white/5 shrink-0"
                      >
                        <Share2 size={14} strokeWidth={1.75} />
                      </button>
                    )}
                    <FileActions file={f} isTrash={isTrash} handlers={handlers} />
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-2 mt-3 px-1 text-[13px] font-medium text-[var(--text-secondary)] tnum">
        <span>
          {summary.folder_count} folder{summary.folder_count === 1 ? "" : "s"} · {summary.file_count} file
          {summary.file_count === 1 ? "" : "s"}
        </span>
        <span>{formatBytes(summary.total_bytes)}</span>
      </div>
    </div>
  );
}
