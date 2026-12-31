// Modern card grid (Grid View) with multi-select checkboxes, type icons,
// inline star marker, quick actions, and footer summary.
import { useState, type MouseEvent } from "react";
import { Share2, Star } from "lucide-react";
import type { File as FileModel, Summary } from "../../api/types";
import { formatBytes, formatDateTime } from "../../lib/format";
import { FileTypeIcon } from "./fileIcons";
import FileActions, { type FileActionHandlers } from "./FileActions";
import { useFilePrefs } from "../../stores/filePrefs";
import { displayFileName } from "./applyFilePrefs";
import { downloadUrl } from "../../api/files";
import { thumbUrl } from "../../api/thumbs";

function GridThumb({ id, className }: { id: string; className: string }) {
  const [failed, setFailed] = useState(false);
  return (
    <img
      src={failed ? downloadUrl(id, true) : thumbUrl(id)}
      alt=""
      loading="lazy"
      decoding="async"
      onError={() => setFailed(true)}
      className={className}
    />
  );
}

interface FileGridProps {
  items: FileModel[];
  summary: Summary;
  selected: Set<string>;
  isTrash: boolean;
  onToggleSelect: (id: string, checked: boolean) => void;
  onOpenFolder: (id: string) => void;
  onPreview: (f: FileModel) => void;
  onContextMenu: (f: FileModel, e: MouseEvent) => void;
  onModifierSelect: (f: FileModel, e: MouseEvent) => void;
  handlers: FileActionHandlers;
}

export default function FileGrid({
  items, summary, selected, isTrash, onToggleSelect, onOpenFolder, onPreview,
  onContextMenu, onModifierSelect, handlers,
}: FileGridProps) {
  const prefs = useFilePrefs();
  return (
    <div>
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
        {items.map((f) => {
          const checked = selected.has(f.id);
          return (
            <div
              key={f.id}
              data-file-card="true"
              onContextMenu={(e) => { e.preventDefault(); onContextMenu(f, e); }}
              onClickCapture={(e) => {
                if (e.ctrlKey || e.metaKey || e.shiftKey) {
                  e.preventDefault();
                  e.stopPropagation();
                  onModifierSelect(f, e);
                }
              }}
              className={`card rounded-panel p-3 flex flex-col gap-2 relative transition-colors ${
                checked ? "ring-1 ring-accent bg-accent/[0.06]" : ""
              }`}
            >
              <div className="flex items-start justify-between gap-1">
                <input
                  type="checkbox"
                  aria-label={`Select ${f.name}`}
                  checked={checked}
                  onChange={(e) => onToggleSelect(f.id, e.target.checked)}
                  className="ad-check mt-1"
                />
                <span className="flex items-center">
                  {!isTrash && (
                    <button
                      onClick={() => handlers.onShare(f)}
                      aria-label={`Share ${f.name}`}
                      title="Share"
                      className="micro w-7 h-7 grid place-items-center rounded-lg text-tertiary hover:text-accent hover:bg-white/5"
                    >
                      <Share2 size={14} strokeWidth={1.75} />
                    </button>
                  )}
                  <FileActions file={f} isTrash={isTrash} handlers={handlers} />
                </span>
              </div>
              <button
                onClick={() => (f.is_folder ? onOpenFolder(f.id) : onPreview(f))}
                className="flex flex-col items-center gap-2 py-2 min-w-0 w-full"
                title={f.name}
              >
                <span
                  data-grid-preview-crop={prefs.cropGridPreviews ? "cover" : "contain"}
                  className="w-12 h-12 rounded-2xl bg-white/[0.04] grid place-items-center overflow-hidden"
                >
                  {f.mime_type.startsWith("image/") ? (
                    <GridThumb
                      id={f.id}
                      className={`w-full h-full ${prefs.cropGridPreviews ? "object-cover" : "object-contain"}`}
                    />
                  ) : (
                    <FileTypeIcon file={f} size={36} />
                  )}
                </span>
                <span className="flex items-center gap-1 max-w-full">
                  <span data-file-name-label="true" className="text-[14.5px] font-medium text-primary truncate">{displayFileName(f, prefs)}</span>
                  {f.is_starred && (
                    <Star size={11} strokeWidth={2} className="text-warning fill-current shrink-0" />
                  )}
                </span>
              </button>
              <div className="flex items-center justify-between text-[12.5px] font-medium text-[var(--text-secondary)] tnum border-t border-subtle pt-2">
                <span>{f.is_folder ? "Folder" : formatBytes(f.size_bytes)}</span>
                <span className="truncate ml-2">{formatDateTime(f.updated_at)}</span>
              </div>
            </div>
          );
        })}
      </div>
      <div className="flex flex-wrap items-center justify-between gap-2 mt-3 px-1 text-[11px] text-tertiary tnum">
        <span>
          {summary.folder_count} folder{summary.folder_count === 1 ? "" : "s"} · {summary.file_count} file
          {summary.file_count === 1 ? "" : "s"}
        </span>
        <span>{formatBytes(summary.total_bytes)}</span>
      </div>
    </div>
  );
}
