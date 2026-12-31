// ShareModal — the flagship 1-click sharing dialog for any file or folder.
// Two tabs: "Public Link" (create/manage links with password, expiry,
// download limit, label/note, and folder Allow Downloads vs Upload-Only
// File Drop) and "People & Groups" (internal autocomplete + revoke).
import { useCallback, useEffect, useState } from "react";
import { Check, Copy, Link2, Lock, Trash2, UploadCloud, Users } from "lucide-react";
import Modal from "../../components/Modal";
import { Button, TextInput, PasswordInput, Toggle, Badge } from "../../components/controls";
import { toast } from "../../components/Toast";
import * as sharesApi from "../../api/shares";
import type { CreateShareBody, File as FileModel, Share } from "../../api/types";
import SharePeopleTab, { type RecipientRow } from "./SharePeopleTab";

interface ShareModalProps {
  file: FileModel;
  onClose: () => void;
}

type Tab = "link" | "people";

export default function ShareModal({ file, onClose }: ShareModalProps) {
  const [tab, setTab] = useState<Tab>("link");
  const [shares, setShares] = useState<Share[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);

  // Public link create form.
  const [password, setPassword] = useState("");
  const [expiresAt, setExpiresAt] = useState("");
  const [maxDownloads, setMaxDownloads] = useState("");
  const [note, setNote] = useState("");
  const [afterDl, setAfterDl] = useState(false);
  const [afterNote, setAfterNote] = useState("");
  const [fileDrop, setFileDrop] = useState(false);
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const reload = useCallback(async () => {
    try {
      const data = await sharesApi.listShares("by_me", file.id);
      setShares(data.shares);
    } catch (e) {
      toast(e instanceof Error ? e.message : "Failed to load shares", "error");
    } finally {
      setLoading(false);
    }
  }, [file.id]);

  useEffect(() => { void reload(); }, [reload]);

  // Pre-fill the per-share after-download note from the user's saved default.
  useEffect(() => {
    sharesApi.getBranding()
      .then((b) => { setAfterDl(b.after_download_enabled); setAfterNote(b.after_download_note); })
      .catch(() => { /* defaults are optional */ });
  }, []);

  async function createLink() {
    setBusy(true);
    try {
      const body: CreateShareBody = {
        file_id: file.id,
        share_type: "public",
        permission: fileDrop ? "upload_only" : "download",
        note,
        after_download_enabled: afterDl,
        after_download_note: afterNote,
      };
      if (password) body.password = password;
      if (expiresAt) body.expires_at = new Date(expiresAt + "T23:59:59Z").toISOString();
      const n = Number(maxDownloads);
      if (Number.isFinite(n) && n > 0) body.max_downloads = Math.floor(n);
      await sharesApi.createShare(body);
      setPassword(""); setExpiresAt(""); setMaxDownloads(""); setNote("");
      toast(fileDrop ? "File Drop link created" : "Share link created");
      await reload();
    } catch (e) {
      toast(e instanceof Error ? e.message : "Could not create link", "error");
    } finally {
      setBusy(false);
    }
  }

  async function shareWith(target: RecipientRow) {
    setBusy(true);
    try {
      await sharesApi.createShare({
        file_id: file.id,
        share_type: target.kind,
        permission: "view",
        target_user_id: target.kind === "user" ? target.id : undefined,
        target_group_id: target.kind === "group" ? target.id : undefined,
      });
      toast(`Shared with ${(target.display_name || target.name) as string}`);
      await reload();
    } catch (e) {
      toast(e instanceof Error ? e.message : "Could not share", "error");
    } finally {
      setBusy(false);
    }
  }

  async function revoke(id: string) {
    try {
      await sharesApi.revokeShare(id);
      toast("Share revoked");
      await reload();
    } catch (e) {
      toast(e instanceof Error ? e.message : "Revoke failed", "error");
    }
  }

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
  }

  const publicLinks = shares.filter((s) => s.share_type === "public");
  const internal = shares.filter((s) => s.share_type !== "public");

  return (
    <Modal
      open
      title={file.is_folder ? `Share folder · ${file.name}` : `Share · ${file.name}`}
      onClose={onClose}
      size="lg"
      footer={
        <>
          <Button type="button" variant="secondary" onClick={onClose}>
            Close
          </Button>
          {tab === "link" && (
            <Button type="button" busy={busy} onClick={() => void createLink()}>
              {fileDrop ? "Create File Drop link" : "Create share link"}
            </Button>
          )}
        </>
      }
    >
      <div className="flex gap-1 mb-4" role="tablist" aria-label="Share mode">
        <TabButton active={tab === "link"} onClick={() => setTab("link")} icon={Link2} label="Public Link" />
        <TabButton active={tab === "people"} onClick={() => setTab("people")} icon={Users} label="People & Groups" />
      </div>

      {tab === "link" ? (
        <div className="space-y-4" data-share-tab-link="true">
          {publicLinks.map((sh) => (
            <div key={sh.id} className="rounded-xl border border-subtle bg-canvas/40 px-4 py-3 flex items-center gap-3">
              <div className="min-w-0 flex-1">
                <p className="text-[13px] font-medium text-primary truncate flex items-center gap-1.5">
                  {sh.permission === "upload_only" ? <UploadCloud size={13} className="text-accent" /> : <Link2 size={13} className="text-accent" />}
                  {sh.permission === "upload_only" ? "File drop" : "Download link"}
                  {!sh.is_active && <Badge tone="neutral">Off</Badge>}
                  {sh.has_password && <Lock size={12} className="text-warning" />}
                </p>
                <p className="text-[12px] text-tertiary mt-0.5 tnum">
                  {sh.download_count} downloads · {sh.view_count} views
                  {sh.expires_at ? ` · expires ${sh.expires_at.slice(0, 10)}` : ""}
                </p>
              </div>
              <button
                onClick={() => void copyLink(sh)}
                className="micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg bg-accent text-[var(--accent-fg)] text-[12px] font-semibold shrink-0"
              >
                {copiedId === sh.id ? <Check size={13} /> : <Copy size={13} />}
                {copiedId === sh.id ? "Copied" : "Copy link"}
              </button>
              <button
                onClick={() => void revoke(sh.id)}
                aria-label="Revoke link"
                className="micro w-8 h-8 grid place-items-center rounded-lg text-danger hover:bg-danger/10 shrink-0"
              >
                <Trash2 size={14} />
              </button>
            </div>
          ))}

          <div className="rounded-xl border border-subtle bg-canvas/40 px-4 py-4 space-y-3">
            <p className="text-[12px] font-semibold uppercase tracking-[0.1em] text-tertiary">New link</p>
            {file.is_folder && (
              <label className="flex items-center justify-between gap-3 text-[13px] text-primary">
                <span className="flex items-center gap-1.5">
                  <UploadCloud size={14} className="text-tertiary" /> Upload-Only File Drop (hides folder contents)
                </span>
                <Toggle checked={fileDrop} onChange={setFileDrop} label="Upload-only file drop" />
              </label>
            )}
            <PasswordInput
              aria-label="Link password"
              placeholder="Password (optional)"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="!h-9 text-[13px]"
            />
            <div className="flex gap-2">
              <TextInput
                aria-label="Expiry date"
                type="date"
                value={expiresAt}
                onChange={(e) => setExpiresAt(e.target.value)}
                className="!h-9 text-[13px]"
              />
              <TextInput
                aria-label="Download limit"
                type="number"
                min={0}
                placeholder="Download limit (0 = unlimited)"
                value={maxDownloads}
                onChange={(e) => setMaxDownloads(e.target.value)}
                className="!h-9 text-[13px]"
              />
            </div>
            <TextInput
              aria-label="Note"
              placeholder="Note for recipients (optional)"
              value={note}
              onChange={(e) => setNote(e.target.value)}
              className="!h-9 text-[13px]"
            />
            <div className="rounded-xl border border-subtle bg-canvas/40 px-3.5 py-3 space-y-2.5">
              <label className="flex items-center justify-between gap-3 text-[13px] text-primary">
                <span>Show note after download</span>
                <Toggle checked={afterDl} onChange={setAfterDl} label="Show note after download" />
              </label>
              {afterDl && (
                <textarea
                  aria-label="After-download note"
                  rows={2}
                  maxLength={500}
                  placeholder="Message shown after download (optional)"
                  value={afterNote}
                  onChange={(e) => setAfterNote(e.target.value)}
                  data-share-after-download-input="true"
                  className="w-full rounded-lg border border-subtle bg-input px-3 py-2 text-[13px] text-primary placeholder:text-tertiary outline-none focus:border-accent"
                />
              )}
            </div>
            <p className="text-[12px] text-tertiary">
              Use <strong className="text-secondary">Create share link</strong> below to generate
              the new link.
            </p>
          </div>
        </div>
      ) : (
        <SharePeopleTab
          shares={internal}
          busy={busy}
          onShare={(r) => shareWith(r)}
          onRevoke={(id) => revoke(id)}
        />
      )}

      {loading && <p className="text-[12.5px] text-tertiary mt-3 animate-pulse">Loading shares…</p>}
    </Modal>
  );
}

function TabButton({ active, onClick, icon: Icon, label }: {
  active: boolean; onClick: () => void; icon: typeof Link2; label: string;
}) {
  return (
    <button
      role="tab"
      aria-selected={active}
      onClick={onClick}
      className={`micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg text-[12.5px] font-semibold ${
        active ? "bg-accent/15 text-accent" : "text-secondary hover:text-primary hover:bg-white/5"
      }`}
    >
      <Icon size={13} strokeWidth={1.75} />
      {label}
    </button>
  );
}
