// Inviting empty folder state — centered pure-SVG cloud-upload focal
// illustration, clear headline, and two sleek inline actions.
import { FolderPlus, UploadCloud } from "lucide-react";

interface EmptyFolderStateProps {
  title?: string;
  subtitle?: string;
  onUpload: () => void;
  onNewFolder: () => void;
}

function CloudVaultArt() {
  return (
    <svg width="184" height="136" viewBox="0 0 184 136" fill="none" aria-hidden="true" className="mb-5">
      <defs>
        <radialGradient id="ad-empty-glow" cx="50%" cy="50%" r="50%">
          <stop offset="0" stopColor="var(--accent)" stopOpacity="0.22" />
          <stop offset="1" stopColor="var(--accent)" stopOpacity="0" />
        </radialGradient>
      </defs>
      {/* Ambient glow + orbit rings */}
      <circle cx="92" cy="68" r="64" fill="url(#ad-empty-glow)" />
      <circle cx="92" cy="68" r="52" stroke="var(--accent)" strokeOpacity="0.18" strokeWidth="1" strokeDasharray="4 5" />
      <circle cx="92" cy="68" r="38" fill="var(--accent)" fillOpacity="0.08" />
      {/* Floating file tiles */}
      <g>
        <rect x="18" y="34" width="30" height="36" rx="8" fill="var(--accent)" fillOpacity="0.14" stroke="var(--accent)" strokeOpacity="0.35" />
        <rect x="24" y="44" width="18" height="3" rx="1.5" fill="var(--accent)" fillOpacity="0.55" />
        <rect x="24" y="52" width="12" height="3" rx="1.5" fill="var(--accent)" fillOpacity="0.35" />
      </g>
      <g>
        <rect x="136" y="62" width="30" height="36" rx="8" fill="var(--accent)" fillOpacity="0.14" stroke="var(--accent)" strokeOpacity="0.35" />
        <rect x="142" y="72" width="18" height="3" rx="1.5" fill="var(--accent)" fillOpacity="0.55" />
        <rect x="142" y="80" width="12" height="3" rx="1.5" fill="var(--accent)" fillOpacity="0.35" />
      </g>
      {/* Central cloud vault */}
      <path
        d="M62 88a16 16 0 0 1-1.4-31.9A22 22 0 0 1 103 49a18 18 0 0 1 25.6 16.4A13 13 0 0 1 124 88H62Z"
        fill="var(--accent)"
        fillOpacity="0.22"
        stroke="var(--accent)"
        strokeOpacity="0.75"
        strokeWidth="1.6"
      />
      {/* Upload arrow */}
      <path d="M92 86V68m0 0-7.5 7.5M92 68l7.5 7.5" stroke="var(--accent)" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round" />
      <path d="M78 94h28" stroke="var(--accent)" strokeOpacity="0.45" strokeWidth="2.2" strokeLinecap="round" />
    </svg>
  );
}

export default function EmptyFolderState({
  title = "This folder is ready for your files",
  subtitle = "Drag and drop anywhere here, or start with a quick action",
  onUpload,
  onNewFolder,
}: EmptyFolderStateProps) {
  return (
    <div data-empty-folder="true" className="h-full min-h-[420px] grid place-items-center px-4 py-10">
      <div className="flex flex-col items-center text-center max-w-md">
        <CloudVaultArt />
        <h3 className="text-[16px] font-semibold tracking-[-0.01em] text-primary">{title}</h3>
        <p className="text-[13.5px] text-secondary mt-1.5 leading-relaxed">{subtitle}</p>
        <div className="flex flex-wrap items-center justify-center gap-2.5 mt-5">
          <button
            type="button"
            onClick={onUpload}
            className="micro h-10 px-4 rounded-xl bg-accent text-[var(--accent-fg)] text-[14px] font-semibold inline-flex items-center gap-2 hover:opacity-90 shadow-[0_2px_10px_rgba(0,0,0,0.18)]"
          >
            <UploadCloud size={16} strokeWidth={2} />
            Upload files
          </button>
          <button
            type="button"
            onClick={onNewFolder}
            className="micro h-10 px-4 rounded-xl hairline bg-surface text-primary text-[14px] font-medium inline-flex items-center gap-2 hover:bg-white/5"
          >
            <FolderPlus size={16} strokeWidth={1.9} />
            New folder
          </button>
        </div>
      </div>
    </div>
  );
}
