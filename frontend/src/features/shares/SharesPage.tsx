// SharesPage — the full sharing hub (Files > Shares). Three tabs:
// "Public links", "Shared with people", and "Shared with me" (with live
// browse + download). Public link rows show permission badges, password /
// expiry badges, live metrics (downloads, views, animated live pulse),
// copy link, analytics drawer, active toggle, and revoke.
import { useCallback, useEffect, useState } from "react";
import {
  BarChart3, Check, Copy, Download, Eye, Folder, FileText,
  Lock, Share2, Trash2, UploadCloud, Users, Clock,
} from "lucide-react";
import * as sharesApi from "../../api/shares";
import type { Share } from "../../api/types";
import { formatBytes, formatDateTime } from "../../lib/format";
import { toast } from "../../components/Toast";
import { Badge, Toggle } from "../../components/controls";
import ShareAnalyticsDrawer from "./ShareAnalyticsDrawer";
import ShareBrandingCard from "./ShareBrandingCard";

type Tab = "by_link" | "people" | "with_me" | "branding";

const TABS: { id: Tab; label: string }[] = [
  { id: "by_link", label: "Public links" },
  { id: "people", label: "Shared with people" },
  { id: "with_me", label: "Shared with me" },
  { id: "branding", label: "Share page branding" },
];

export default function SharesPage() {
  const [tab, setTab] = useState<Tab>("by_link");
  const [shares, setShares] = useState<Share[]>([]);
  const [withMe, setWithMe] = useState<Share[]>([]);
  const [loading, setLoading] = useState(true);
  const [analyticsId, setAnalyticsId] = useState<string | null>(null);
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const reload = useCallback(async () => {
    setLoading(true);
    try {
      const [mine, granted] = await Promise.all([
        sharesApi.listShares("by_me"),
        sharesApi.listShares("with_me"),
      ]);
      setShares(mine.shares);
      setWithMe(granted.shares);
    } catch (e) {
      toast(e instanceof Error ? e.message : "Failed to load shares", "error");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { void reload(); }, [reload]);

  // Live-metrics refresh every 5s so "N downloading now" stays honest.
  useEffect(() => {
    const t = setInterval(() => { void reload(); }, 5000);
    return () => clearInterval(t);
  }, [reload]);

  async function copyLink(sh: Share) {
    const url = `${window.location.origin}${sh.url_path || (sh.token ? `/s/${sh.token}` : "")}`;
    try {
      await navigator.clipboard.writeText(url);
    } catch {
      const ta = document.createElement("textarea");
      ta.value = url;
      document.body.appendChild(ta);
      ta.select();
      document.execCommand("copy");
      ta.remove();
    }
    setCopiedId(sh.id);
    setTimeout(() => setCopiedId((c) => (c === sh.id ? null : c)), 1600);
    toast("Link copied");
  }

  async function toggleActive(sh: Share) {
    try {
      await sharesApi.patchShare(sh.id, { is_active: !sh.is_active });
      toast(sh.is_active ? "Share paused" : "Share active");
      await reload();
    } catch (e) {
      toast(e instanceof Error ? e.message : "Update failed", "error");
    }
  }

  async function revoke(sh: Share) {
    try {
      await sharesApi.revokeShare(sh.id);
      toast("Share revoked");
      if (analyticsId === sh.id) setAnalyticsId(null);
      await reload();
    } catch (e) {
      toast(e instanceof Error ? e.message : "Revoke failed", "error");
    }
  }

  const publicLinks = shares.filter((s) => s.share_type === "public");
  const peopleShares = shares.filter((s) => s.share_type !== "public");
  const list = tab === "by_link" ? publicLinks : tab === "people" ? peopleShares : withMe;

  return (
    <div className="h-full flex flex-col min-w-0" data-shares-page="true">
      <div className="flex items-center gap-3 px-5 pt-4">
        <h1 className="text-[20px] font-semibold tracking-[-0.02em]">Shares</h1>
        <span className="text-[12.5px] text-tertiary">
          {publicLinks.length} link{publicLinks.length === 1 ? "" : "s"} · {peopleShares.length} with people
        </span>
      </div>

      <div className="flex gap-1 px-5 pt-3" role="tablist" aria-label="Share scopes">
        {TABS.map((t) => (
          <button
            key={t.id}
            role="tab"
            aria-selected={tab === t.id}
            onClick={() => setTab(t.id)}
            className={`micro h-8 px-3 rounded-lg text-[12.5px] font-semibold ${
              tab === t.id ? "bg-accent/15 text-accent" : "text-secondary hover:text-primary hover:bg-white/5"
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      <div className="flex-1 overflow-y-auto px-5 py-4 space-y-2">
        {tab === "branding" ? <ShareBrandingCard /> : null}
        {tab !== "branding" && loading && <p className="text-[13px] text-secondary animate-pulse">Loading shares…</p>}
        {tab !== "branding" && !loading && list.length === 0 && (
          <div className="card rounded-panel py-12 px-4 text-center max-w-lg mx-auto">
            <Share2 size={30} strokeWidth={1.4} className="mx-auto text-accent mb-3" />
            <h3 className="text-[15px] font-semibold">
              {tab === "with_me" ? "Nothing shared with you yet" : "No shares here yet"}
            </h3>
            <p className="text-[13px] text-secondary mt-1.5">
              {tab === "with_me"
                ? "Files people share with you will appear here."
                : "Use the Share icon on any file or folder to create a link or share with people."}
            </p>
          </div>
        )}
        {tab !== "branding" && list.map((sh) =>
          tab === "with_me" ? (
            <SharedWithMeRow key={sh.id} sh={sh} />
          ) : (
            <ShareRow
              key={sh.id}
              sh={sh}
              copied={copiedId === sh.id}
              onCopy={() => void copyLink(sh)}
              onToggle={() => void toggleActive(sh)}
              onRevoke={() => void revoke(sh)}
              onAnalytics={() => setAnalyticsId(sh.id)}
            />
          ),
        )}
      </div>

      {analyticsId && (
        <ShareAnalyticsDrawer shareId={analyticsId} onClose={() => setAnalyticsId(null)} />
      )}
    </div>
  );
}

function ShareRow({ sh, copied, onCopy, onToggle, onRevoke, onAnalytics }: {
  sh: Share; copied: boolean;
  onCopy: () => void; onToggle: () => void; onRevoke: () => void; onAnalytics: () => void;
}) {
  const Icon = sh.permission === "upload_only" ? UploadCloud : sh.is_folder ? Folder : FileText;
  const expired = sh.expires_at != null && new Date(sh.expires_at).getTime() < Date.now();
  return (
    <div
      data-share-row="true"
      className={`card rounded-panel px-4 py-3 flex flex-wrap items-center gap-3 ${sh.is_active ? "" : "opacity-60"}`}
    >
      <span className="w-9 h-9 rounded-xl bg-accent/10 grid place-items-center shrink-0">
        <Icon size={17} className="text-accent" />
      </span>
      <div className="min-w-0 flex-1">
        <p className="text-[13.5px] font-medium text-primary truncate flex items-center gap-1.5">
          {sh.file_name || "Shared item"}
          <Badge tone={sh.permission === "upload_only" ? "warning" : "accent"}>
            {sh.permission === "upload_only" ? "File drop" : sh.permission === "view" ? "View" : "Download"}
          </Badge>
          {sh.has_password && <Badge tone="neutral"><Lock size={9} /> Password</Badge>}
          {sh.expires_at && !expired && (
            <Badge tone="neutral"><Clock size={9} /> {sh.expires_at.slice(0, 10)}</Badge>
          )}
          {expired && <Badge tone="danger">Expired</Badge>}
        </p>
        <p className="text-[12px] text-tertiary mt-0.5 tnum flex flex-wrap items-center gap-x-2.5">
          <span className="inline-flex items-center gap-1"><Download size={11} /> {sh.download_count} downloads</span>
          <span className="inline-flex items-center gap-1"><Eye size={11} /> {sh.view_count} views</span>
          {sh.active_downloads > 0 && (
            <span
              data-live-pill="true"
              className="inline-flex items-center gap-1.5 text-success font-semibold"
            >
              <span className="w-1.5 h-1.5 rounded-full bg-success animate-pulse" />
              {sh.active_downloads} live
            </span>
          )}
          {sh.max_downloads > 0 && <span>limit {sh.max_downloads}</span>}
        </p>
      </div>
      <div className="flex items-center gap-1.5 shrink-0">
        <button
          onClick={onCopy}
          aria-label="Copy link"
          className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg bg-accent text-[var(--accent-fg)] text-[12px] font-semibold"
        >
          {copied ? <Check size={13} /> : <Copy size={13} />}
          {copied ? "Copied" : "Copy"}
        </button>
        <button
          onClick={onAnalytics}
          aria-label="Analytics"
          className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg hairline bg-surface text-[12px] font-medium text-secondary hover:text-primary"
        >
          <BarChart3 size={13} /> Analytics
        </button>
        <Toggle checked={sh.is_active} onChange={onToggle} label="Share active" />
        <button
          onClick={onRevoke}
          aria-label="Revoke share"
          className="micro w-8 h-8 grid place-items-center rounded-lg text-danger hover:bg-danger/10"
        >
          <Trash2 size={14} />
        </button>
      </div>
    </div>
  );
}

function SharedWithMeRow({ sh }: { sh: Share }) {
  // Zero-RAM browser download: navigate an anchor straight at the
  // authenticated stream endpoint (the session cookie rides along).
  const download = () => {
    const a = document.createElement("a");
    a.href = sharesApi.sharedDownloadUrl(sh.id);
    a.download = sh.file_name || "shared-item";
    document.body.appendChild(a);
    a.click();
    a.remove();
  };
  return (
    <div data-share-with-me-row="true" className="card rounded-panel px-4 py-3 flex flex-wrap items-center gap-3">
      <span className="w-9 h-9 rounded-xl bg-accent/10 grid place-items-center shrink-0">
        {sh.is_folder ? <Folder size={17} className="text-accent" /> : <FileText size={17} className="text-accent" />}
      </span>
      <div className="min-w-0 flex-1">
        <p className="text-[13.5px] font-medium text-primary truncate">{sh.file_name}</p>
        <p className="text-[12px] text-tertiary mt-0.5 tnum">
          from {sh.owner_name || "—"} · {formatBytes(sh.size_bytes)} · {formatDateTime(sh.created_at)}
        </p>
      </div>
      <div className="flex items-center gap-1.5 shrink-0">
        <span className="inline-flex items-center gap-1 text-[11.5px] text-tertiary">
          <Users size={11} /> {sh.share_type === "group" ? "via group" : "direct"}
        </span>
        <button
          onClick={download}
          className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg bg-accent text-[var(--accent-fg)] text-[12px] font-semibold"
        >
          <Download size={13} /> {sh.is_folder ? "Download ZIP" : "Download"}
        </button>
      </div>
    </div>
  );
}