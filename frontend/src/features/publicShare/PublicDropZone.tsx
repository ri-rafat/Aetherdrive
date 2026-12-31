// PublicDropZone — the File Drop (upload_only) public upload panel:
// sleek drag-and-drop zone with per-file progress bars and a success
// list. Uploads ride multipart FormData straight at the public share
// endpoint under the owner's quota; existing folder contents stay hidden.
import { useRef, useState, type DragEvent } from "react";
import { CheckCircle2, UploadCloud } from "lucide-react";
import BrandLogo from "../../components/BrandLogo";

interface PublicDropZoneProps {
  token: string;
  sharedByName: string;
  onDone: () => void;
}

interface DropItem {
  name: string;
  progress: number; // 0-100; 100 = done
  error?: string;
}

export default function PublicDropZone({ token, sharedByName, onDone }: PublicDropZoneProps) {
  const [items, setItems] = useState<DropItem[]>([]);
  const [dragOver, setDragOver] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  const upload = (file: File) => {
    setItems((prev) => [...prev, { name: file.name, progress: 0 }]);
    const form = new FormData();
    form.append("file", file);
    const xhr = new XMLHttpRequest();
    xhr.open("POST", `/api/v1/public/shares/${encodeURIComponent(token)}/upload`);
    xhr.upload.onprogress = (e) => {
      if (!e.lengthComputable) return;
      const pct = Math.round((e.loaded / e.total) * 99);
      setItems((prev) => prev.map((it) => (it.name === file.name && it.progress < 100 ? { ...it, progress: pct } : it)));
    };
    xhr.onload = () => {
      const ok = xhr.status >= 200 && xhr.status < 300;
      let message = ok ? "" : "Upload failed";
      try {
        const env = JSON.parse(xhr.responseText);
        if (!ok) message = env?.error?.message ?? message;
      } catch { /* keep default */ }
      setItems((prev) => prev.map((it) =>
        it.name === file.name ? { ...it, progress: ok ? 100 : it.progress, error: ok ? undefined : message } : it));
      if (ok) onDone();
    };
    xhr.onerror = () => {
      setItems((prev) => prev.map((it) =>
        it.name === file.name ? { ...it, error: "Network error" } : it));
    };
    xhr.send(form);
  };

  const onDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setDragOver(false);
    const files = e.dataTransfer.files;
    if (files?.length) Array.from(files).forEach(upload);
  };

  return (
    <div data-public-dropzone="true">
      <div className="flex items-center justify-between gap-2 mb-5">
        <span className="inline-flex items-center gap-2 text-[12px] font-semibold text-secondary">
          <BrandLogo size={18} /> File Drop
        </span>
        <span className="text-[11.5px] font-medium rounded-full bg-accent/12 text-accent px-2.5 py-1">
          Send to {sharedByName}
        </span>
      </div>

      <div
        onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
        onDragLeave={() => setDragOver(false)}
        onDrop={onDrop}
        onClick={() => inputRef.current?.click()}
        role="button"
        tabIndex={0}
        onKeyDown={(e) => { if (e.key === "Enter" || e.key === " ") inputRef.current?.click(); }}
        aria-label="Drop files to upload"
        className={`rounded-2xl border-2 border-dashed px-6 py-10 text-center cursor-pointer transition-colors ${
          dragOver ? "border-accent bg-accent/10" : "border-[var(--border-subtle)] bg-canvas/40 hover:border-accent/60"
        }`}
      >
        <UploadCloud size={30} className="mx-auto text-accent mb-3" />
        <p className="text-[14px] font-semibold">Drop files to send to {sharedByName}</p>
        <p className="text-[12px] text-secondary mt-1">or click to browse — files are encrypted on arrival</p>
        <input
          ref={inputRef}
          type="file"
          multiple
          className="hidden"
          onChange={(e) => {
            const files = e.target.files;
            if (files?.length) Array.from(files).forEach(upload);
            e.target.value = "";
          }}
        />
      </div>

      {items.length > 0 && (
        <div className="mt-4 space-y-1.5" data-drop-items="true">
          {items.map((it, i) => (
            <div key={i + it.name} className="rounded-lg border border-subtle bg-canvas/40 px-3 py-2">
              <div className="flex items-center gap-2">
                {it.progress >= 100 && !it.error
                  ? <CheckCircle2 size={14} className="text-success shrink-0" />
                  : <UploadCloud size={14} className={it.error ? "text-danger" : "text-tertiary"} />}
                <span className="text-[12.5px] text-primary truncate flex-1">{it.name}</span>
                <span className="text-[11px] text-tertiary tnum shrink-0">
                  {it.error ?? (it.progress >= 100 ? "Sent" : `${it.progress}%`)}
                </span>
              </div>
              {!it.error && it.progress < 100 && (
                <div className="mt-1.5 h-[3px] rounded-full bg-white/10 overflow-hidden">
                  <div
                    className="h-full bg-accent rounded-full origin-left transition-transform duration-200"
                    style={{ transform: `scaleX(${it.progress / 100})`, width: "100%" }}
                  />
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}