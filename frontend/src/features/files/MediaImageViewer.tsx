// Phase 9B — crystal-clear full-resolution image viewer. Renders the exact
// original bytes (zero server re-encoding) with GPU transform zoom/pan/rotate.
import { useCallback, useEffect, useRef, useState } from "react";
import { Maximize, RotateCw, ZoomIn, ZoomOut } from "lucide-react";
import { downloadUrl } from "../../api/files";
import type { File as FileModel } from "../../api/types";

const MIN = 1;
const MAX = 4;

const TOOL =
  "ad-press h-8 w-8 grid place-items-center rounded-full text-white/90 hover:bg-white/15 transition-colors";

export default function MediaImageViewer({ file }: { file: FileModel }) {
  const [scale, setScale] = useState(1);
  const [rot, setRot] = useState(0);
  const [pos, setPos] = useState({ x: 0, y: 0 });
  const [natural, setNatural] = useState<{ w: number; h: number } | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const drag = useRef<{ x: number; y: number; px: number; py: number } | null>(null);
  const stageRef = useRef<HTMLDivElement>(null);

  const clamp = (n: number) => Math.min(MAX, Math.max(MIN, n));

  const reset = useCallback(() => {
    setScale(1);
    setRot(0);
    setPos({ x: 0, y: 0 });
  }, []);

  useEffect(() => {
    reset();
    setLoaded(false);
    setErr(null);
    setNatural(null);
  }, [file.id, reset]);

  // Wheel zoom (non-passive listener so the page never scrolls behind).
  useEffect(() => {
    const el = stageRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      setScale((s) => clamp(s + (e.deltaY < 0 ? 0.25 : -0.25)));
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, []);

  const zoomBy = (d: number) => setScale((s) => clamp(Number((s + d).toFixed(2))));
  const fit = () => { setScale(1); setPos({ x: 0, y: 0 }); };
  const rotate = () => setRot((r) => (r + 90) % 360);

  const onDown = (e: React.PointerEvent) => {
    if (scale <= 1) return;
    drag.current = { x: e.clientX, y: e.clientY, px: pos.x, py: pos.y };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };
  const onMove = (e: React.PointerEvent) => {
    const d = drag.current;
    if (!d) return;
    setPos({ x: d.px + (e.clientX - d.x), y: d.py + (e.clientY - d.y) });
  };
  const onUp = () => { drag.current = null; };

  return (
    <div
      className="flex-1 min-h-0 flex flex-col"
      data-media-image-viewer="true"
      data-zoom-level={Math.round(scale * 100)}
    >
      <div
        ref={stageRef}
        className="flex-1 min-h-0 relative overflow-hidden grid place-items-center select-none touch-none"
        onPointerDown={onDown}
        onPointerMove={onMove}
        onPointerUp={onUp}
        onPointerCancel={onUp}
        style={{ cursor: scale > 1 ? "grab" : "default" }}
      >
        {!loaded && !err && (
          <div className="absolute inset-0 grid place-items-center pointer-events-none">
            <span className="w-8 h-8 rounded-full border-2 border-white/25 border-t-white animate-spin" />
          </div>
        )}
        {err ? (
          <p className="text-[13px] text-rose-300 px-6 text-center">Preview failed — {err}</p>
        ) : (
          <img
            key={file.id}
            src={downloadUrl(file.id, true)}
            alt={file.name}
            draggable={false}
            onLoad={(e) => {
              const el = e.currentTarget;
              setNatural({ w: el.naturalWidth, h: el.naturalHeight });
              setLoaded(true);
            }}
            onError={() => { setErr("image could not be decoded"); setLoaded(false); }}
            className="max-w-full max-h-full object-contain transition-transform duration-150 ease-out"
            style={{ transform: `translate3d(${pos.x}px, ${pos.y}px, 0) scale(${scale}) rotate(${rot}deg)` }}
          />
        )}
      </div>

      {/* Toolbar: zoom + fit + rotate + live resolution readout */}
      <div className="shrink-0 flex items-center justify-center gap-1.5 px-4 py-2.5 border-t border-white/10">
        <button type="button" aria-label="Zoom out" title="Zoom out" className={TOOL} onClick={() => zoomBy(-0.25)}>
          <ZoomOut size={16} strokeWidth={1.9} />
        </button>
        <span
          data-image-zoom-readout="true"
          className="min-w-[52px] text-center text-[12.5px] font-semibold text-white/90 tnum"
        >
          {Math.round(scale * 100)}%
        </span>
        <button type="button" aria-label="Zoom in" title="Zoom in" className={TOOL} onClick={() => zoomBy(0.25)}>
          <ZoomIn size={16} strokeWidth={1.9} />
        </button>
        <button type="button" aria-label="Fit to screen" title="Fit" className={TOOL} onClick={fit}>
          <Maximize size={15} strokeWidth={1.9} />
        </button>
        <button type="button" aria-label="Rotate 90 degrees" title="Rotate 90°" className={TOOL} onClick={rotate}>
          <RotateCw size={15} strokeWidth={1.9} />
        </button>
        {natural && (
          <span data-image-resolution="true" className="ml-2 text-[12px] text-white/60 tnum">
            {natural.w} × {natural.h}
          </span>
        )}
      </div>
    </div>
  );
}
