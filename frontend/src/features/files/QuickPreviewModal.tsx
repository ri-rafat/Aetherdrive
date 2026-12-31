// Phase 9B — dark-theater Media Lightbox: gallery stepping between sibling
// images/videos, crystal-clear image viewer, and zero-load video player.
import { useEffect, useMemo, useState } from "react";
import { createPortal } from "react-dom";
import { ChevronLeft, ChevronRight, Download, X } from "lucide-react";
import { downloadUrl } from "../../api/files";
import type { File as FileModel } from "../../api/types";
import { previewKind } from "./fileIcons";
import MediaImageViewer from "./MediaImageViewer";
import MediaVideoPlayer from "./MediaVideoPlayer";

const ICON_BTN =
  "ad-press h-8 w-8 grid place-items-center rounded-full text-white/80 hover:bg-white/15 hover:text-white transition-colors shrink-0 disabled:opacity-30 disabled:pointer-events-none";

export default function QuickPreviewModal({
  file,
  files = [],
  onClose,
}: {
  file: FileModel;
  files?: FileModel[];
  onClose: () => void;
}) {
  const list = useMemo(() => {
    const usable = files.filter((f) => !f.is_folder && previewKind(f) !== "none");
    return usable.some((f) => f.id === file.id) ? usable : [file];
  }, [files, file]);
  const [idx, setIdx] = useState(() => {
    const i = list.findIndex((f) => f.id === file.id);
    return i >= 0 ? i : 0;
  });
  const current = list[Math.min(idx, list.length - 1)] ?? file;
  const kind = previewKind(current);
  const src = downloadUrl(current.id, true);

  const [text, setText] = useState<string | null>(null);
  const [textError, setTextError] = useState<string | null>(null);

  const step = (d: number) => setIdx((i) => (i + d + list.length) % list.length);
  const canStep = list.length > 1;

  // Reset text when switching files; load text previews on demand.
  useEffect(() => {
    if (kind !== "text") return;
    let alive = true;
    setText(null);
    setTextError(null);
    fetch(src, { credentials: "same-origin" })
      .then(async (res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const body = await res.text();
        if (alive) setText(body.length > 60000 ? body.slice(0, 60000) + "\n… (truncated)" : body);
      })
      .catch((e: Error) => alive && setTextError(e.message));
    return () => { alive = false; };
  }, [kind, src]);

  // Keyboard: Esc closes, ←/→ step gallery (video/audio keep their own seek).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") { onClose(); return; }
      const tag = (e.target as HTMLElement)?.tagName;
      if (tag === "VIDEO" || tag === "AUDIO" || tag === "INPUT") return;
      if (e.key === "ArrowLeft" && canStep) step(-1);
      else if (e.key === "ArrowRight" && canStep) step(1);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose, canStep, list.length]);

  return createPortal(
    <div
      className="fixed inset-0 z-50 flex flex-col bg-[#05070c]/95 backdrop-blur-sm ad-backdrop-in"
      role="dialog"
      aria-modal="true"
      aria-label={current.name}
      data-media-lightbox="true"
      onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}
    >
      {/* Top bar */}
      <header className="shrink-0 h-14 flex items-center gap-2 px-3 sm:px-4 border-b border-white/10">
        <div className="min-w-0 flex-1">
          <p className="text-[14px] font-semibold text-white truncate">{current.name}</p>
          <p className="text-[12px] text-white/55 tnum">
            {current.mime_type || "file"} · {current.size_bytes.toLocaleString()} bytes
            {canStep ? ` · ${idx + 1} / ${list.length}` : ""}
          </p>
        </div>
        {canStep && (
          <div className="flex items-center gap-1">
            <button type="button" aria-label="Previous file" title="Previous (←)" className={ICON_BTN} onClick={() => step(-1)}>
              <ChevronLeft size={18} strokeWidth={2} />
            </button>
            <button type="button" aria-label="Next file" title="Next (→)" className={ICON_BTN} onClick={() => step(1)}>
              <ChevronRight size={18} strokeWidth={2} />
            </button>
          </div>
        )}
        <a
          href={downloadUrl(current.id)}
          aria-label="Download file"
          title="Download"
          className={ICON_BTN}
        >
          <Download size={16} strokeWidth={1.9} />
        </a>
        <button type="button" aria-label="Close preview" title="Close (Esc)" className={ICON_BTN} onClick={onClose}>
          <X size={18} strokeWidth={2} />
        </button>
      </header>

      {/* Stage */}
      <div className="flex-1 min-h-0 flex flex-col">
        {kind === "image" && <MediaImageViewer file={current} />}
        {kind === "video" && <MediaVideoPlayer file={current} />}
        {kind === "audio" && <MediaVideoPlayer file={current} />}
        {kind === "pdf" && (
          <iframe
            key={current.id}
            src={src}
            title={current.name}
            className="flex-1 w-full min-h-0 bg-white"
          />
        )}
        {kind === "text" && (
          <div className="flex-1 min-h-0 overflow-auto px-5 py-4">
            {textError ? (
              <p className="text-[12.5px] text-rose-300">Preview failed — {textError}</p>
            ) : text === null ? (
              <p className="text-[12.5px] text-white/60 animate-pulse">Loading preview…</p>
            ) : (
              <pre className="text-[12px] leading-relaxed text-white/90 whitespace-pre-wrap break-words font-mono">
                {text}
              </pre>
            )}
          </div>
        )}
        {kind === "none" && (
          <div className="flex-1 grid place-items-center px-6 text-center">
            <p className="text-[13.5px] text-white/70 max-w-sm">
              Preview is not available for this file type. Download it to open locally.
            </p>
          </div>
        )}
      </div>
    </div>,
    document.body,
  );
}
