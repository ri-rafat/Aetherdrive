// Tactile 3D-dimensional file-type icons (Phase 8A). Pure lightweight SVG:
// layered <linearGradient> fills, folded dog-ear highlight, subtle bottom
// depth edge, and a soft grounding shadow. Folders use the dynamic --accent
// brand shade; zero external images and zero server load.
import { useId, type ReactNode } from "react";
import type { File as FileModel } from "../../api/types";

export type PreviewKind = "image" | "video" | "audio" | "pdf" | "text" | "none";

const TEXT_EXT = /\.(md|markdown|txt|log|json|csv|xml|yml|yaml|js|mjs|ts|tsx|jsx|css|html|go|py|sh|sql|ini|toml)$/i;
const CODE_EXT = /\.(md|markdown|json|xml|yml|yaml|js|mjs|ts|tsx|jsx|css|html|go|py|sh|sql|ini|toml)$/i;
const DOC_EXT = /\.(txt|log|rtf|doc|docx|odt|tex)$/i;
const SHEET_EXT = /\.(xls|xlsx|ods|csv|numbers|tsv)$/i;
const ARCHIVE_EXT = /\.(zip|tar|gz|tgz|rar|7z|bz2|xz)$/i;
const IMAGE_EXT = /\.(png|jpe?g|gif|webp|svg|bmp|avif|ico|heic)$/i;
const VIDEO_EXT = /\.(mp4|webm|mkv|mov|avi|m4v|mpeg|mpg)$/i;
const AUDIO_EXT = /\.(mp3|wav|flac|ogg|m4a|aac|opus|wma)$/i;

export function previewKind(f: FileModel): PreviewKind {
  if (f.is_folder) return "none";
  const mime = (f.mime_type || "").toLowerCase();
  if (mime.startsWith("image/")) return "image";
  if (mime.startsWith("video/")) return "video";
  if (mime.startsWith("audio/")) return "audio";
  if (VIDEO_EXT.test(f.name)) return "video";
  if (AUDIO_EXT.test(f.name)) return "audio";
  if (IMAGE_EXT.test(f.name)) return "image";
  if (mime === "application/pdf") return "pdf";
  if (mime.startsWith("text/") || mime.includes("json") || mime.includes("javascript") || TEXT_EXT.test(f.name)) {
    return "text";
  }
  return "none";
}

type FileKind = "image" | "video" | "audio" | "pdf" | "sheet" | "archive" | "code" | "doc" | "generic";

function fileKind(f: FileModel): FileKind {
  const mime = (f.mime_type || "").toLowerCase();
  const name = f.name.toLowerCase();
  const kind = previewKind(f);
  if (kind === "image" || mime.startsWith("image/") || IMAGE_EXT.test(name)) return "image";
  if (kind === "video" || mime.startsWith("video/") || VIDEO_EXT.test(name)) return "video";
  if (kind === "audio" || mime.startsWith("audio/") || AUDIO_EXT.test(name)) return "audio";
  if (mime === "application/pdf" || name.endsWith(".pdf")) return "pdf";
  if (SHEET_EXT.test(name) || mime.includes("spreadsheet") || mime.includes("excel")) return "sheet";
  if (ARCHIVE_EXT.test(name) || mime.includes("zip") || mime.includes("compressed") || mime.includes("tar")) return "archive";
  if (kind === "text" && CODE_EXT.test(name)) return "code";
  if (kind === "text" || DOC_EXT.test(name) || mime.includes("word") || mime.includes("opendocument.text")) return "doc";
  return "generic";
}

/** Stable, CSS-safe unique gradient id per mounted icon. */
function useGradientId(): string {
  return useId().replace(/[^a-zA-Z0-9]/g, "");
}

/** Tactile layered folder: darker back tab, gradient front flap, highlight. */
function FolderGlyph({ size }: { size: number }) {
  const gid = useGradientId();
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" aria-hidden="true" className="shrink-0">
      <defs>
        <linearGradient id={`${gid}-front`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="var(--accent, #0D9488)" />
          <stop offset="1" stopColor="var(--accent, #0D9488)" stopOpacity="0.72" />
        </linearGradient>
        <linearGradient id={`${gid}-shade`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="#000000" stopOpacity="0" />
          <stop offset="1" stopColor="#000000" stopOpacity="0.22" />
        </linearGradient>
      </defs>
      {/* Soft bottom grounding shadow */}
      <ellipse cx="12" cy="20.9" rx="7.6" ry="1.2" fill="#000000" fillOpacity="0.16" />
      {/* Back tab — darker layered shade */}
      <path
        d="M2.8 7.4A2.6 2.6 0 0 1 5.4 4.8h4.5c.72 0 1.4.28 1.9.79l.9.9c.34.34.8.53 1.28.53h4.62a2.6 2.6 0 0 1 2.6 2.6v1.1H2.8V7.4Z"
        fill="var(--accent, #0D9488)"
        fillOpacity="0.5"
      />
      {/* Front flap — vibrant accent gradient */}
      <path
        d="M2.8 9.1h18.4v8.3a2.6 2.6 0 0 1-2.6 2.6H5.4a2.6 2.6 0 0 1-2.6-2.6V9.1Z"
        fill={`url(#${gid}-front)`}
      />
      {/* Bottom depth edge */}
      <path
        d="M2.8 9.1h18.4v8.3a2.6 2.6 0 0 1-2.6 2.6H5.4a2.6 2.6 0 0 1-2.6-2.6V9.1Z"
        fill={`url(#${gid}-shade)`}
      />
      {/* Crisp top inner highlight + label line */}
      <path d="M5.6 10.35h12.8" stroke="#FFFFFF" strokeOpacity="0.55" strokeWidth="0.9" strokeLinecap="round" />
      <rect x="6.4" y="12.5" width="6" height="1.5" rx="0.75" fill="#FFFFFF" fillOpacity="0.45" />
    </svg>
  );
}

const KIND_COLORS: Record<FileKind, { top: string; base: string }> = {
  image: { top: "#7DD3FC", base: "#0284C7" },
  video: { top: "#C4B5FD", base: "#7C3AED" },
  audio: { top: "#FDA4AF", base: "#E11D48" },
  pdf: { top: "#FCA5A5", base: "#DC2626" },
  sheet: { top: "#86EFAC", base: "#16A34A" },
  archive: { top: "#FDBA74", base: "#EA580C" },
  code: { top: "#5EEAD4", base: "#0D9488" },
  doc: { top: "#FDE68A", base: "#D97706" },
  generic: { top: "#CBD5E1", base: "#64748B" },
};

const G = {
  stroke: "#FFFFFF", strokeWidth: 1.6, strokeLinecap: "round" as const,
  strokeLinejoin: "round" as const, fill: "none",
};

/** Layered document tile: gradient body, folded dog-ear, depth edge. */
function DocTile({
  size, top, base, children,
}: { size: number; top: string; base: string; children: ReactNode }) {
  const gid = useGradientId();
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" aria-hidden="true" className="shrink-0">
      <defs>
        <linearGradient id={`${gid}-body`} x1="0" y1="0" x2="0.35" y2="1">
          <stop offset="0" stopColor={top} />
          <stop offset="1" stopColor={base} />
        </linearGradient>
        <linearGradient id={`${gid}-ear`} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#FFFFFF" stopOpacity="0.98" />
          <stop offset="1" stopColor="#FFFFFF" stopOpacity="0.55" />
        </linearGradient>
      </defs>
      <ellipse cx="12" cy="20.8" rx="6.4" ry="1.1" fill="#000000" fillOpacity="0.16" />
      <path
        d="M5.2 3.4h8.9l5.2 5.1v11.1a2 2 0 0 1-2 2H5.2a2 2 0 0 1-2-2V5.4a2 2 0 0 1 2-2Z"
        fill={`url(#${gid}-body)`}
      />
      {/* Subtle bottom depth edge */}
      <path d="M3.2 17.4h17.1v2.2a2 2 0 0 1-2 2H5.2a2 2 0 0 1-2-2v-2.2Z" fill="#000000" fillOpacity="0.16" />
      {/* Soft top-edge specular highlight */}
      <path d="M5.4 4.4h7.6" stroke="#FFFFFF" strokeOpacity="0.6" strokeWidth="0.9" strokeLinecap="round" />
      {/* Folded dog-ear highlight */}
      <path d="M14.1 3.4 19.3 8.5h-3.7a1.5 1.5 0 0 1-1.5-1.5V3.4Z" fill={`url(#${gid}-ear)`} />
      <path d="M14.1 3.4 19.3 8.5" stroke="#FFFFFF" strokeOpacity="0.55" strokeWidth="0.7" strokeLinejoin="round" />
      {children}
    </svg>
  );
}

function glyph(kind: FileKind): ReactNode {
  switch (kind) {
    case "image":
      return (
        <>
          <rect x="6.4" y="10.1" width="11.2" height="6.8" rx="1.7" {...G} />
          <circle cx="9.3" cy="12.4" r="1.1" fill="#FFFFFF" />
          <path d="m7.5 16.3 2.9-2.6 1.9 1.7 1.5-1.3 2.3 2" {...G} />
        </>
      );
    case "video":
      return (
        <>
          <rect x="6" y="10" width="12" height="7" rx="1.9" {...G} />
          <path d="M10.6 12.1v2.8l3.8-1.4-3.8-1.4Z" fill="#FFFFFF" />
        </>
      );
    case "audio":
      return (
        <>
          <path d="M10.4 15.4V10.2l4.8-1.1v5.1" {...G} />
          <circle cx="9" cy="15.6" r="1.5" fill="#FFFFFF" />
          <circle cx="13.8" cy="14.5" r="1.5" fill="#FFFFFF" fillOpacity="0.82" />
        </>
      );
    case "pdf":
      return (
        <>
          <path d="M8 10.8h5.6" stroke="#FFFFFF" strokeWidth="2.1" strokeLinecap="round" />
          <path d="M8 13.6h8M8 15.8h5.4" stroke="#FFFFFF" strokeOpacity="0.9" strokeWidth="1.4" strokeLinecap="round" />
          <rect x="13.6" y="14.7" width="2.4" height="2" rx="0.5" fill="#FFFFFF" fillOpacity="0.85" />
        </>
      );
    case "sheet":
      return (
        <>
          <rect x="6.6" y="10.1" width="10.8" height="6.6" rx="1.4" {...G} />
          <path d="M6.6 12.3h10.8M6.6 14.5h10.8M10.4 10.1v6.6" stroke="#FFFFFF" strokeOpacity="0.9" strokeWidth="1.15" />
        </>
      );
    case "archive":
      return (
        <>
          <rect x="6.4" y="10.8" width="11.2" height="6" rx="1.4" {...G} />
          <path d="M6.4 12.8h11.2" stroke="#FFFFFF" strokeOpacity="0.9" strokeWidth="1.2" />
          <rect x="11.1" y="11.9" width="1.8" height="2.4" rx="0.6" fill="#FFFFFF" />
        </>
      );
    case "code":
      return (
        <>
          <path d="m9.7 10.7-2.5 2.5 2.5 2.5M14.3 10.7l2.5 2.5-2.5 2.5" {...G} />
          <path d="m12.9 10.1-1.8 5.6" stroke="#FFFFFF" strokeOpacity="0.9" strokeWidth="1.5" strokeLinecap="round" />
        </>
      );
    case "doc":
      return (
        <>
          <path d="M8 10.8h8M8 13h8M8 15.2h5.2" stroke="#FFFFFF" strokeOpacity="0.95" strokeWidth="1.5" strokeLinecap="round" />
          <rect x="13.9" y="14.5" width="2.3" height="1.8" rx="0.5" fill="#FFFFFF" fillOpacity="0.85" />
        </>
      );
    default:
      return (
        <>
          <path d="M8 11.2h6.4M8 13.5h8M8 15.8h4.8" stroke="#FFFFFF" strokeOpacity="0.92" strokeWidth="1.4" strokeLinecap="round" />
        </>
      );
  }
}

function KindGlyph({ kind, size }: { kind: FileKind; size: number }) {
  const c = KIND_COLORS[kind];
  return <DocTile size={size} top={c.top} base={c.base}>{glyph(kind)}</DocTile>;
}

export function FileTypeIcon({ file, size = 16 }: { file: FileModel; size?: number }) {
  const box = size + 8;
  if (file.is_folder) return <FolderGlyph size={box} />;
  return <KindGlyph kind={fileKind(file)} size={box} />;
}

export function errMessage(e: unknown, fallback = "Action failed"): string {
  if (e instanceof Error && e.message) return e.message;
  return fallback;
}
