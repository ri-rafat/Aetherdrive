// Phase 11B: floating multi-select bulk action bar anchored bottom-center.
// The wrapper centers via flex (not translate) so .ad-pop-in's transform
// animation never fights the positioning. Inner row scrolls horizontally
// on narrow viewports so the page itself never gains horizontal overflow.
import { Download, FolderInput, RotateCcw, Star, Trash2, X } from "lucide-react";

interface BulkActionBarProps {
  count: number;
  isTrash: boolean;
  busy?: boolean;
  onDownloadZip: () => void;
  onMove: () => void;
  onStar: () => void;
  onRestore: () => void;
  onDelete: () => void;
  onClear: () => void;
}

const baseBtn =
  "inline-flex items-center gap-1.5 h-8 px-2.5 rounded-lg text-[12px] font-semibold whitespace-nowrap transition-colors";

export default function BulkActionBar({
  count, isTrash, busy, onDownloadZip, onMove, onStar, onRestore, onDelete, onClear,
}: BulkActionBarProps) {
  const neutral = `${baseBtn} text-white/90 hover:bg-white/10`;
  return (
    <div
      data-bulk-action-bar-host="true"
      className="pointer-events-none fixed inset-x-0 bottom-5 z-40 flex justify-center px-3"
    >
      <div
        data-bulk-action-bar="true"
        role="toolbar"
        aria-label="Bulk actions"
        className="ad-pop-in pointer-events-auto max-w-[94vw] rounded-2xl bg-[var(--shell-header-bg)] text-white shadow-[0_16px_44px_rgba(0,0,0,0.34)] border border-white/15 px-3 py-2 flex items-center gap-1.5 sm:gap-2"
      >
        <span className="inline-flex items-center h-8 px-2.5 rounded-lg bg-white/10 text-[12px] font-semibold tnum whitespace-nowrap shrink-0">
          {count} selected
        </span>
        <div className="flex items-center gap-1.5 sm:gap-2 overflow-x-auto overflow-y-hidden min-w-0">
          {!isTrash && (
            <>
              <button type="button" onClick={onDownloadZip} disabled={busy} className={`${neutral} disabled:opacity-60`}>
                <Download size={14} strokeWidth={2} />
                {busy ? "Zipping…" : "Download ZIP"}
              </button>
              <button type="button" onClick={onMove} className={neutral}>
                <FolderInput size={14} strokeWidth={2} />
                Move
              </button>
              <button type="button" onClick={onStar} className={neutral}>
                <Star size={14} strokeWidth={2} />
                Star
              </button>
              <button
                type="button"
                onClick={onDelete}
                className={`${baseBtn} text-rose-200 hover:bg-rose-500/25`}
              >
                <Trash2 size={14} strokeWidth={2} />
                Trash
              </button>
            </>
          )}
          {isTrash && (
            <>
              <button type="button" onClick={onRestore} className={neutral}>
                <RotateCcw size={14} strokeWidth={2} />
                Restore
              </button>
              <button
                type="button"
                onClick={onDelete}
                className={`${baseBtn} text-rose-200 hover:bg-rose-500/25`}
              >
                <Trash2 size={14} strokeWidth={2} />
                Delete permanently
              </button>
            </>
          )}
        </div>
        <button
          type="button"
          onClick={onClear}
          aria-label="Clear selection"
          className="shrink-0 w-8 h-8 grid place-items-center rounded-lg text-white/75 hover:text-white hover:bg-white/10"
        >
          <X size={15} strokeWidth={2} />
        </button>
      </div>
    </div>
  );
}
