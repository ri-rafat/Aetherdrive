// Right-side slide-over Details Drawer: Details | Versions tabs (Phase
// 5B) for files, plus type icon, size, MIME type, path, timestamps, tags,
// and quick actions.
import { useEffect, useState } from "react";
import { X, Download, Eye, Pencil, Share2, Tag as TagIcon, Star } from "lucide-react";
import type { File as FileModel } from "../../api/types";
import { formatBytes, formatDateTime } from "../../lib/format";
import { FileTypeIcon, previewKind } from "./fileIcons";
import FileVersionsTab from "./FileVersionsTab";

interface DetailsDrawerProps {
  file: FileModel;
  pathLabel: string;
  onClose: () => void;
  onPreview: (f: FileModel) => void;
  onDownload: (f: FileModel) => void;
  onShare: (f: FileModel) => void;
  onRename: (f: FileModel) => void;
  onTags: (f: FileModel) => void;
  onToggleStar: (f: FileModel) => void;
}

export default function DetailsDrawer({
  file, pathLabel, onClose, onPreview, onDownload, onShare, onRename, onTags, onToggleStar,
}: DetailsDrawerProps) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const canPreview = previewKind(file) !== "none";
  const [tab, setTab] = useState<"details" | "versions">("details");
  useEffect(() => { setTab("details"); }, [file.id]);
  const isFile = !file.is_folder;

  return (
    <aside
      className="ad-drawer-in fixed right-2 top-[64px] bottom-2 z-40 w-80 max-w-[calc(100vw-1rem)] rounded-2xl hairline bg-elevated shadow-pop flex flex-col overflow-hidden"
      aria-label="File details"
    >
      <div className="flex items-center justify-between px-4 py-3 border-b border-subtle">
        {isFile ? (
          <div className="flex items-center gap-1" role="tablist" aria-label="File panels">
            <button
              role="tab"
              aria-selected={tab === "details"}
              data-details-tab="details"
              onClick={() => setTab("details")}
              className={`micro h-7 px-2.5 rounded-lg text-[12px] font-semibold uppercase tracking-[0.1em] ${
                tab === "details"
                  ? "text-primary bg-white/[0.07]"
                  : "text-tertiary hover:text-primary"
              }`}
            >
              Details
            </button>
            <button
              role="tab"
              aria-selected={tab === "versions"}
              data-details-tab="versions"
              onClick={() => setTab("versions")}
              className={`micro h-7 px-2.5 rounded-lg text-[12px] font-semibold uppercase tracking-[0.1em] ${
                tab === "versions"
                  ? "text-primary bg-white/[0.07]"
                  : "text-tertiary hover:text-primary"
              }`}
            >
              Versions
            </button>
          </div>
        ) : (
          <span className="text-[12px] font-semibold uppercase tracking-[0.14em] text-tertiary">Details</span>
        )}
        <button
          onClick={onClose}
          aria-label="Close details"
          className="micro w-7 h-7 grid place-items-center rounded-lg text-tertiary hover:text-primary hover:bg-white/5"
        >
          <X size={14} strokeWidth={1.8} />
        </button>
      </div>

      {tab === "versions" && isFile ? (
        <div className="flex-1 overflow-y-auto p-4" data-details-panel="versions">
          <FileVersionsTab file={file} />
        </div>
      ) : (
      <div className="flex-1 overflow-y-auto p-4 space-y-4" data-details-panel="details">
        <div className="flex items-start gap-3">
          <div className="w-11 h-11 rounded-xl bg-accent/10 grid place-items-center shrink-0">
            <FileTypeIcon file={file} size={22} />
          </div>
          <div className="min-w-0 flex-1">
            <p className="text-[13px] font-semibold break-words">{file.name}</p>
            <p className="text-[11px] text-secondary mt-0.5">
              {file.is_folder ? "Folder" : file.mime_type || "Unknown type"}
            </p>
          </div>
        </div>

        <dl className="space-y-2 text-[12px]">
          <div className="flex justify-between gap-3">
            <dt className="text-tertiary">Size</dt>
            <dd className="text-primary tnum">{file.is_folder ? "—" : formatBytes(file.size_bytes)}</dd>
          </div>
          <div className="flex justify-between gap-3">
            <dt className="text-tertiary">Location</dt>
            <dd className="text-primary text-right break-words">{pathLabel}</dd>
          </div>
          <div className="flex justify-between gap-3">
            <dt className="text-tertiary">Modified</dt>
            <dd className="text-primary tnum">{formatDateTime(file.updated_at)}</dd>
          </div>
          <div className="flex justify-between gap-3">
            <dt className="text-tertiary">Created</dt>
            <dd className="text-primary tnum">{formatDateTime(file.created_at)}</dd>
          </div>
          {file.trashed_at && (
            <div className="flex justify-between gap-3">
              <dt className="text-tertiary">Trashed</dt>
              <dd className="text-warning tnum">{formatDateTime(file.trashed_at)}</dd>
            </div>
          )}
        </dl>

        <div>
          <p className="text-[12px] font-semibold uppercase tracking-[0.14em] text-tertiary mb-1.5">Tags</p>
          {(file.tags ?? []).length === 0 ? (
            <p className="text-[12px] text-tertiary">No tags attached.</p>
          ) : (
            <div className="flex flex-wrap gap-1.5">
              {(file.tags ?? []).map((t) => (
                <span
                  key={t.id}
                  className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] bg-white/[0.06] text-secondary"
                >
                  <span className="w-2 h-2 rounded-full" style={{ background: t.color || "#14B8A6" }} />
                  {t.name}
                </span>
              ))}
            </div>
          )}
        </div>

        <div className="grid grid-cols-2 gap-2 pt-1">
          {canPreview && (
            <button
              onClick={() => onPreview(file)}
              className="micro h-8 px-3 rounded-md hairline bg-surface text-[12px] text-primary hover:bg-white/5 inline-flex items-center justify-center gap-1.5"
            >
              <Eye size={13} strokeWidth={1.7} /> Preview
            </button>
          )}
          <button
            onClick={() => onDownload(file)}
            className="micro h-8 px-3 rounded-md hairline bg-surface text-[12px] text-primary hover:bg-white/5 inline-flex items-center justify-center gap-1.5"
          >
            <Download size={13} strokeWidth={1.7} /> Download
          </button>
          {!file.trashed_at && (
            <button
              onClick={() => onShare(file)}
              className="micro h-8 px-3 rounded-md hairline bg-surface text-[12px] text-primary hover:bg-white/5 inline-flex items-center justify-center gap-1.5"
            >
              <Share2 size={13} strokeWidth={1.7} /> Share
            </button>
          )}
          <button
            onClick={() => onRename(file)}
            className="micro h-8 px-3 rounded-md hairline bg-surface text-[12px] text-primary hover:bg-white/5 inline-flex items-center justify-center gap-1.5"
          >
            <Pencil size={13} strokeWidth={1.7} /> Rename
          </button>
          <button
            onClick={() => onTags(file)}
            className="micro h-8 px-3 rounded-md hairline bg-surface text-[12px] text-primary hover:bg-white/5 inline-flex items-center justify-center gap-1.5"
          >
            <TagIcon size={13} strokeWidth={1.7} /> Tags
          </button>
          <button
            onClick={() => onToggleStar(file)}
            className="micro h-8 px-3 rounded-md hairline bg-surface text-[12px] text-primary hover:bg-white/5 inline-flex items-center justify-center gap-1.5 col-span-2"
          >
            <Star
              size={13}
              strokeWidth={1.7}
              className={file.is_starred ? "text-warning fill-current" : ""}
            />
            {file.is_starred ? "Remove from favorites" : "Add to favorites"}
          </button>
        </div>
      </div>
      )}
    </aside>
  );
}
