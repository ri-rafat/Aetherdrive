// ShareBrandingCard — the "Share page branding" tab in the Shares hub.
// Lets any logged-in user customize their public share page (logo, display
// name, bio, safe website link) and set a default after-download note.
import { useCallback, useEffect, useRef, useState } from "react";
import { ExternalLink, ImageUp, Info, Trash2 } from "lucide-react";
import * as sharesApi from "../../api/shares";
import type { ShareBranding } from "../../api/types";
import { Button, TextInput, Toggle } from "../../components/controls";
import { toast } from "../../components/Toast";

const MAX_LOGO = 1 << 20;
const OK_TYPES = ["image/png", "image/jpeg", "image/webp"];

export default function ShareBrandingCard() {
  const [b, setB] = useState<ShareBranding | null>(null);
  const [name, setName] = useState("");
  const [bio, setBio] = useState("");
  const [url, setUrl] = useState("");
  const [noteOn, setNoteOn] = useState(false);
  const [note, setNote] = useState("");
  const [saving, setSaving] = useState<"brand" | "note" | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);

  const load = useCallback(async () => {
    try {
      const data = await sharesApi.getBranding();
      setB(data);
      setName(data.brand_name);
      setBio(data.brand_bio);
      setUrl(data.brand_url);
      setNoteOn(data.after_download_enabled);
      setNote(data.after_download_note);
    } catch (e) {
      toast(e instanceof Error ? e.message : "Failed to load branding", "error");
    }
  }, []);

  useEffect(() => { void load(); }, [load]);

  async function saveBrand() {
    setSaving("brand");
    try {
      const next = await sharesApi.patchBranding({ brand_name: name, brand_bio: bio, brand_url: url });
      setB(next);
      toast("Share page branding saved");
    } catch (e) {
      toast(e instanceof Error ? e.message : "Save failed", "error");
    } finally { setSaving(null); }
  }

  async function saveNote() {
    setSaving("note");
    try {
      const next = await sharesApi.patchBranding({
        after_download_enabled: noteOn, after_download_note: note,
      });
      setB(next);
      toast("Default after-download note saved");
    } catch (e) {
      toast(e instanceof Error ? e.message : "Save failed", "error");
    } finally { setSaving(null); }
  }

  async function onLogoPick(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    if (!OK_TYPES.includes(file.type)) { toast("Logo must be a PNG, JPG, or WebP image", "error"); return; }
    if (file.size > MAX_LOGO) { toast("Logo must be 1 MB or smaller", "error"); return; }
    try {
      const res = await sharesApi.uploadBrandingLogo(file);
      setB((cur) => (cur ? { ...cur, has_logo: res.has_logo, logo_url: res.logo_url } : cur));
      toast("Logo uploaded");
    } catch (err) {
      toast(err instanceof Error ? err.message : "Upload failed", "error");
    }
  }

  async function removeLogo() {
    try {
      await sharesApi.deleteBrandingLogo();
      setB((cur) => (cur ? { ...cur, has_logo: false, logo_url: "" } : cur));
      toast("Logo removed");
    } catch (err) {
      toast(err instanceof Error ? err.message : "Remove failed", "error");
    }
  }

  if (!b) return <p className="text-[13px] text-secondary animate-pulse">Loading share branding…</p>;
  const brandDisabled = !b.allowed_by_admin;

  return (
    <div className="space-y-5 max-w-2xl" data-share-branding-card="true">
      <section className="space-y-3">
        <div>
          <h2 className="text-[14.5px] font-semibold text-primary">Custom Sharer Branding</h2>
          <p className="text-[12.5px] text-secondary mt-0.5">
            Add your own logo, short bio, and link to the top of your public download pages.
          </p>
        </div>

        {brandDisabled && (
          <div data-branding-disabled="true" className="rounded-xl border border-warning/30 bg-warning/[0.07] px-4 py-3 flex items-start gap-2.5">
            <Info size={15} className="text-warning shrink-0 mt-0.5" />
            <p className="text-[12.5px] text-secondary leading-relaxed">
              Disabled by administrator — an admin has turned off custom share branding for this instance.
            </p>
          </div>
        )}

        <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-4 space-y-3.5">
          <div className="flex items-center gap-3">
            {b.has_logo && b.logo_url ? (
              <img src={b.logo_url} alt="Your share logo" className="w-12 h-12 rounded-xl object-contain border border-[var(--border-subtle)] bg-canvas/40" />
            ) : (
              <span className="w-12 h-12 rounded-xl border border-dashed border-[var(--border-subtle)] grid place-items-center text-tertiary">
                <ImageUp size={18} />
              </span>
            )}
            <div className="flex flex-wrap gap-2">
              <Button
                type="button" variant="secondary" disabled={brandDisabled}
                onClick={() => fileRef.current?.click()}
                data-upload-share-logo="true"
              >
                <ImageUp size={14} /> {b.has_logo ? "Replace logo" : "Upload logo"}
              </Button>
              {b.has_logo && (
                <Button type="button" variant="secondary" onClick={() => void removeLogo()} data-remove-share-logo="true">
                  <Trash2 size={14} /> Remove
                </Button>
              )}
              <input ref={fileRef} type="file" accept="image/png,image/jpeg,image/webp" hidden onChange={(e) => void onLogoPick(e)} />
            </div>
          </div>
          <p className="text-[11.5px] text-tertiary">PNG, JPG, or WebP · max 1 MB · SVG not allowed for security.</p>

          <TextInput
            aria-label="Brand display name" placeholder="Display name (e.g. Demo Studio)"
            value={name} maxLength={80} disabled={brandDisabled}
            onChange={(e) => setName(e.target.value)} data-brand-name="true"
          />
          <TextInput
            aria-label="Short bio" placeholder="Short bio (max 180 characters)"
            value={bio} maxLength={180} disabled={brandDisabled}
            onChange={(e) => setBio(e.target.value)} data-brand-bio="true"
          />
          <TextInput
            aria-label="Website URL" placeholder="Website link (optional, https://…)"
            value={url} maxLength={200} disabled={brandDisabled}
            onChange={(e) => setUrl(e.target.value)} data-brand-url="true"
          />

          <MiniPreview name={name} bio={bio} url={url} logoUrl={b.logo_url} hasLogo={b.has_logo} />

          <Button type="button" busy={saving === "brand"} disabled={brandDisabled} onClick={() => void saveBrand()} data-save-branding="true">
            Save branding
          </Button>
        </div>
      </section>

      <section className="space-y-3">
        <div>
          <h2 className="text-[14.5px] font-semibold text-primary">Default After-Download Note</h2>
          <p className="text-[12.5px] text-secondary mt-0.5">
            Shown automatically to recipients after they start downloading a share you create.
          </p>
        </div>
        <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-4 space-y-3.5">
          <label className="flex items-center justify-between gap-3">
            <span className="text-[13px] text-primary">Show a note after download</span>
            <Toggle checked={noteOn} onChange={setNoteOn} label="Show a note after download" />
          </label>
          <textarea
            aria-label="After-download note" rows={3} maxLength={500} value={note}
            onChange={(e) => setNote(e.target.value)}
            placeholder="e.g. Thanks for downloading! Visit our site for more."
            data-after-download-input="true"
            className="w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-input)] px-3.5 py-2.5 text-[13px] text-primary placeholder:text-tertiary outline-none focus:border-accent focus:ring-2 focus:ring-accent/25"
          />
          <Button type="button" busy={saving === "note"} onClick={() => void saveNote()} data-save-after-download="true">
            Save note
          </Button>
        </div>
      </section>
    </div>
  );
}

function MiniPreview({ name, bio, url, logoUrl, hasLogo }: {
  name: string; bio: string; url: string; logoUrl: string; hasLogo: boolean;
}) {
  const safe = /^https?:\/\//i.test(url) ? url : "";
  return (
    <div className="rounded-xl border border-[var(--border-subtle)] bg-canvas/40 p-3" data-branding-preview="true">
      <p className="text-[10.5px] font-semibold uppercase tracking-[0.1em] text-tertiary mb-2">Live preview</p>
      <div className="flex items-center gap-3">
        {hasLogo && logoUrl ? (
          <img src={logoUrl} alt="" className="w-10 h-10 rounded-xl object-contain border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shrink-0" />
        ) : (
          <span className="w-10 h-10 rounded-xl bg-accent/10 grid place-items-center text-accent text-[14px] font-semibold shrink-0">
            {(name || "S").slice(0, 1).toUpperCase()}
          </span>
        )}
        <div className="min-w-0 flex-1">
          <p className="text-[10.5px] font-semibold uppercase tracking-[0.1em] text-tertiary">Shared by</p>
          <p className="text-[13.5px] font-semibold text-primary truncate">{name || "A member"}</p>
          {bio && <p className="text-[12px] text-secondary break-words">{bio}</p>}
        </div>
        {safe && (
          <span className="micro shrink-0 inline-flex items-center gap-1 h-8 px-2.5 rounded-lg hairline bg-canvas/60 text-[12px] font-medium text-accent">
            <ExternalLink size={12} /> Visit
          </span>
        )}
      </div>
    </div>
  );
}
