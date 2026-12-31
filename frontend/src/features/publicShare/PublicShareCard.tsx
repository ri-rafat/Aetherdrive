// PublicShareCard — Layer 2 of the 3-layer public share page: the elevated
// transfer card. Renders the optional Sharer Branding strip at the top, the
// file/folder preview + 1-click download, and the interactive after-download
// note panel that appears the moment a download is triggered.
import { useState } from "react";
import { CheckCircle2, Download, ExternalLink, FileText, Folder, ShieldCheck, X } from "lucide-react";
import BrandLogo from "../../components/BrandLogo";
import * as sharesApi from "../../api/shares";
import type { PublicShareMeta } from "../../api/types";
import { formatBytes } from "../../lib/format";
import PublicPreview from "./PublicPreview";

interface Props {
  token: string;
  meta: PublicShareMeta;
}

export default function PublicShareCard({ token, meta }: Props) {
  const isFolder = !!meta.is_folder;
  const children = meta.children ?? [];
  const after = meta.after_download;
  const [noteOpen, setNoteOpen] = useState(false);
  const [noteDismissed, setNoteDismissed] = useState(false);
  const showNote = noteOpen && !noteDismissed && !!after?.enabled && !!after.note.trim();

  const triggerDownload = () => {
    if (after?.enabled && after.note.trim()) {
      setNoteDismissed(false);
      setNoteOpen(true);
    }
  };

  const notePanel = showNote ? (
    <div
      data-after-download-note="true"
      className="ad-fade-in mt-3 rounded-xl border border-accent/25 bg-accent/[0.07] px-4 py-3.5"
    >
      <div className="flex items-start gap-2.5">
        <CheckCircle2 size={17} className="text-success shrink-0 mt-0.5" />
        <div className="min-w-0 flex-1">
          <p className="text-[12.5px] font-semibold text-primary">
            Download started
            {meta.sharer_branding?.brand_name || meta.shared_by_name
              ? ` · Note from ${meta.sharer_branding?.brand_name || meta.shared_by_name}`
              : ""}
          </p>
          <p className="mt-1.5 text-[13px] text-secondary leading-relaxed whitespace-pre-line break-words">
            {after?.note}
          </p>
          <button
            type="button"
            onClick={triggerDownload}
            className="micro mt-2 inline-flex items-center gap-1 text-[12px] font-semibold text-accent hover:underline"
          >
            Didn&apos;t start? Download again
          </button>
        </div>
        <button
          type="button"
          aria-label="Dismiss after-download note"
          onClick={() => setNoteDismissed(true)}
          className="micro w-6 h-6 grid place-items-center rounded-md text-tertiary hover:text-primary shrink-0"
        >
          <X size={13} />
        </button>
      </div>
    </div>
  ) : null;

  return (
    <div className="w-full max-w-[580px] rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[var(--card-shadow)] overflow-hidden">
      <SharerBrandingStrip meta={meta} />

      <div className="px-6 py-6">
        {!meta.sharer_branding && (
          <div className="flex items-center justify-between gap-2 mb-5">
            <span className="inline-flex items-center gap-2 text-[12px] font-semibold text-secondary">
              <BrandLogo size={18} /> {meta.site_name || "AetherDrive"}
            </span>
            <span className="text-[11.5px] font-medium rounded-full bg-accent/12 text-accent px-2.5 py-1">
              Shared by {meta.shared_by_name || "a member"}
            </span>
          </div>
        )}
        <div className="flex items-center gap-3.5">
          <span className="w-12 h-12 rounded-2xl bg-accent/10 border border-subtle grid place-items-center shrink-0">
            {isFolder ? <Folder size={24} className="text-accent" /> : <FileText size={24} className="text-accent" />}
          </span>
          <div className="min-w-0">
            <p className="text-[15px] font-semibold truncate" title={meta.file_name}>
              {meta.file_name || "Shared item"}
            </p>
            <p className="text-[12px] text-secondary mt-0.5 tnum">
              {isFolder ? `${children.length} file${children.length === 1 ? "" : "s"}` : formatBytes(meta.size_bytes ?? 0)}
              {typeof meta.downloads_remaining === "number" && meta.downloads_remaining >= 0
                ? ` · ${meta.downloads_remaining} download${meta.downloads_remaining === 1 ? "" : "s"} left`
                : ""}
              {meta.expires_at ? ` · expires ${meta.expires_at.slice(0, 10)}` : ""}
            </p>
          </div>
        </div>

        {meta.note && (
          <p className="mt-3 text-[12.5px] text-secondary rounded-xl border border-subtle bg-canvas/40 px-3.5 py-2.5 leading-relaxed whitespace-pre-line">
            {meta.note}
          </p>
        )}

        {!isFolder && meta.mime_type && <PublicPreview mime={meta.mime_type} token={token} name={meta.file_name ?? ""} />}

        <div className="mt-5 space-y-2">
          {isFolder ? (
            <>
              <a
                href={sharesApi.publicDownloadUrl(token)}
                onClick={triggerDownload}
                data-public-download="true"
                className="micro w-full h-11 rounded-xl bg-accent text-[var(--accent-fg)] text-[14px] font-semibold inline-flex items-center justify-center gap-2 hover:opacity-90"
              >
                <Download size={16} /> Download All as ZIP
              </a>
              {notePanel}
              <div className="max-h-56 overflow-y-auto space-y-1 pt-1" data-public-folder-list="true">
                {children.map((c) => (
                  <div key={c.id} className="flex items-center gap-2.5 rounded-lg border border-subtle bg-canvas/40 px-3 py-2">
                    <FileText size={14} className="text-tertiary shrink-0" />
                    <span className="text-[12.5px] text-primary truncate flex-1">{c.name}</span>
                    <span className="text-[11px] text-tertiary tnum shrink-0">{formatBytes(c.size_bytes)}</span>
                    <a
                      href={sharesApi.publicDownloadUrl(token, c.id)}
                      onClick={triggerDownload}
                      aria-label={`Download ${c.name}`}
                      className="micro w-7 h-7 grid place-items-center rounded-lg text-accent hover:bg-accent/10 shrink-0"
                    >
                      <Download size={14} />
                    </a>
                  </div>
                ))}
                {children.length === 0 && (
                  <p className="text-[12.5px] text-tertiary text-center py-2">This folder is empty.</p>
                )}
              </div>
            </>
          ) : (
            <>
              <a
                href={sharesApi.publicDownloadUrl(token)}
                onClick={triggerDownload}
                data-public-download="true"
                className="micro w-full h-11 rounded-xl bg-accent text-[var(--accent-fg)] text-[14px] font-semibold inline-flex items-center justify-center gap-2 hover:opacity-90"
              >
                <Download size={16} /> Download File
              </a>
              {notePanel}
            </>
          )}
        </div>

        <p className="mt-4 text-[11px] text-tertiary text-center inline-flex items-center gap-1.5 w-full justify-center">
          <ShieldCheck size={12} className="text-success" />
          Secured by {meta.site_name || "AetherDrive"} · encrypted at rest
        </p>
      </div>
    </div>
  );
}

/** Optional sharer-branding header strip — visually distinct from the host bar. */
function SharerBrandingStrip({ meta }: { meta: PublicShareMeta }) {
  const b = meta.sharer_branding;
  if (!b) return null;
  const safeUrl = /^https?:\/\//i.test(b.brand_url || "") ? b.brand_url : "";
  return (
    <div
      data-sharer-branding="true"
      className="flex items-center gap-3 px-6 py-4 border-b border-[var(--border-subtle)] bg-canvas/30"
    >
      {b.has_logo && b.logo_url ? (
        <img
          src={b.logo_url}
          alt={b.brand_name || "Sharer logo"}
          className="w-10 h-10 rounded-xl object-contain bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shrink-0"
        />
      ) : (
        <span className="w-10 h-10 rounded-xl bg-accent/10 grid place-items-center text-accent text-[14px] font-semibold shrink-0">
          {(b.brand_name || "S").slice(0, 1).toUpperCase()}
        </span>
      )}
      <div className="min-w-0 flex-1">
        <p className="text-[10.5px] font-semibold uppercase tracking-[0.1em] text-tertiary">Shared by</p>
        <p className="text-[13.5px] font-semibold text-primary truncate">{b.brand_name || "A member"}</p>
        {b.brand_bio && <p className="text-[12px] text-secondary leading-relaxed break-words">{b.brand_bio}</p>}
      </div>
      {safeUrl && (
        <a
          href={safeUrl}
          target="_blank"
          rel="noopener noreferrer"
          className="micro shrink-0 inline-flex items-center gap-1 h-8 px-2.5 rounded-lg hairline bg-canvas/60 text-[12px] font-medium text-accent hover:bg-accent/10"
        >
          <ExternalLink size={12} /> Visit
        </a>
      )}
    </div>
  );
}
