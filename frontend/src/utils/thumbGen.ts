// Zero-server-CPU thumbnails: decode, scale and encode WebP in the browser.
import { putThumb } from "../api/thumbs";

const MAX_SIDE = 320;
const MAX_SOURCE_BYTES = 25 * 1024 * 1024;
const SUPPORTED = new Set(["image/jpeg", "image/png", "image/webp", "image/gif"]);

type Job = { file: File; id: string };
const queue: Job[] = [];
let active = 0;

export function queueThumb(file: File, id: string): void {
  if (!SUPPORTED.has(file.type) || file.size > MAX_SOURCE_BYTES) return;
  queue.push({ file, id });
  void pump();
}

async function pump(): Promise<void> {
  while (active < 2 && queue.length > 0) {
    const job = queue.shift()!;
    active++;
    try {
      const blob = await generateThumb(job.file);
      if (blob) await putThumb(job.id, blob);
    } catch {
      /* thumbnails are best-effort and never fail the main upload */
    } finally {
      active--;
      void pump();
    }
  }
}

async function loadBitmap(file: File): Promise<{ source: CanvasImageSource; width: number; height: number; close: () => void }> {
  if ("createImageBitmap" in window) {
    const bmp = await createImageBitmap(file);
    return { source: bmp, width: bmp.width, height: bmp.height, close: () => bmp.close() };
  }
  const url = URL.createObjectURL(file);
  try {
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const el = new Image();
      el.onload = () => resolve(el);
      el.onerror = () => reject(new Error("image decode failed"));
      el.src = url;
    });
    return { source: img, width: img.naturalWidth, height: img.naturalHeight, close: () => URL.revokeObjectURL(url) };
  } catch (e) {
    URL.revokeObjectURL(url);
    throw e;
  }
}

async function encodeCanvas(canvas: HTMLCanvasElement | OffscreenCanvas, type: string): Promise<Blob | null> {
  if (canvas instanceof OffscreenCanvas) return canvas.convertToBlob({ type, quality: 0.78 });
  return new Promise((resolve) => canvas.toBlob(resolve, type, 0.78));
}

export async function generateThumb(file: File): Promise<Blob | null> {
  const img = await loadBitmap(file);
  try {
    const scale = Math.min(1, MAX_SIDE / Math.max(img.width, img.height));
    const w = Math.max(1, Math.round(img.width * scale));
    const h = Math.max(1, Math.round(img.height * scale));
    let canvas: HTMLCanvasElement | OffscreenCanvas;
    if ("OffscreenCanvas" in window) {
      canvas = new OffscreenCanvas(w, h);
    } else {
      const el = document.createElement("canvas");
      el.width = w;
      el.height = h;
      canvas = el;
    }
    const ctx = canvas.getContext("2d") as CanvasRenderingContext2D | OffscreenCanvasRenderingContext2D | null;
    if (!ctx) return null;
    ctx.drawImage(img.source, 0, 0, w, h);
    let blob = await encodeCanvas(canvas, "image/webp");
    if (!blob || blob.type !== "image/webp") blob = await encodeCanvas(canvas, "image/jpeg");
    return blob;
  } finally {
    img.close();
  }
}
