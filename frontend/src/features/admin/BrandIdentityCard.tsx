// Administration > Theming — Brand Identity & Logo Uploader card.
// Live dual-surface logo preview (dark shell + light surface), drag-and-drop
// or click upload (PNG / SVG / WebP / JPG, max 1 MB), reset to default, and
// editable Site Name + Site Tagline with instant save feedback.
import { useEffect, useRef, useState, type ChangeEvent, type DragEvent } from "react";
import { ImagePlus, Loader2, RotateCcw, Save, Upload } from "lucide-react";
import BrandLogo from "../../components/BrandLogo";
import { Button, TextInput } from "../../components/controls";
import { toast } from "../../components/Toast";
import * as adminApi from "../../api/admin";
import { authActions, useAuth } from "../../stores/auth";

const DEFAULT_TAGLINE =
  "Store, stream, and share your files with automatic AES-256 encryption — hosted privately under your own control.";
const MAX_LOGO_BYTES = 1024 * 1024;
const ACCEPT = ".png,.svg,.webp,.jpg,.jpeg,image/png,image/svg+xml,image/webp,image/jpeg";

export default function BrandIdentityCard() {
  const { status } = useAuth();
  const [siteName, setSiteName] = useState(status?.site_name ?? "AetherDrive");
  const [tagline, setTagline] = useState(status?.site_tagline ?? DEFAULT_TAGLINE);
  const [saving, setSaving] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [dragging, setDragging] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    adminApi
      .getSettings()
      .then(({ settings }) => {
        setSiteName(settings.site_name ?? "AetherDrive");
        setTagline(settings.site_tagline ?? DEFAULT_TAGLINE);
        setLoaded(true);
      })
      .catch(() => setLoaded(true));
  }, []);

  useEffect(() => {
    if (status?.site_name) setSiteName((v) => (v === "" ? status.site_name! : v));
  }, [status?.site_name]);

  const hasLogo = !!status?.has_custom_logo;

  const saveIdentity = async () => {
    if (!siteName.trim()) { toast("Site name cannot be empty.", "error"); return; }
    setSaving(true);
    try {
      await adminApi.updateSettings({ site_name: siteName.trim(), site_tagline: tagline.trim() });
      await authActions.refreshStatus();
      toast("Brand identity saved");
    } catch (e) {
      toast("Failed to save: " + (e as Error).message, "error");
    } finally {
      setSaving(false);
    }
  };

  const upload = async (file: File | null | undefined) => {
    if (!file) return;
    if (file.size > MAX_LOGO_BYTES) { toast("Logo must be 1 MB or smaller.", "error"); return; }
    setUploading(true);
    try {
      await adminApi.uploadBrandingLogo(file);
      await authActions.refreshStatus();
      toast("Custom logo uploaded");
    } catch (e) {
      toast("Logo upload failed: " + (e as Error).message, "error");
    } finally {
      setUploading(false);
      if (inputRef.current) inputRef.current.value = "";
    }
  };

  const resetLogo = async () => {
    setUploading(true);
    try {
      await adminApi.deleteBrandingLogo();
      await authActions.refreshStatus();
      toast("Logo reset to default emblem");
    } catch (e) {
      toast("Reset failed: " + (e as Error).message, "error");
    } finally {
      setUploading(false);
    }
  };

  const onPick = (e: ChangeEvent<HTMLInputElement>) => { void upload(e.target.files?.[0]); };
  const onDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setDragging(false);
    void upload(e.dataTransfer.files?.[0]);
  };

  return (
    <section className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] px-4 sm:px-5 py-4 space-y-4">
      <div>
        <h2 className="text-[12px] font-semibold uppercase tracking-[0.12em] text-tertiary">Brand identity</h2>
        <p className="text-[13px] text-secondary mt-1.5 leading-relaxed">
          Customize the wordmark, tagline, and logo shown on sign-in and across the workspace.
        </p>
      </div>

      {/* Live preview on both dark shell and light surface */}
      <div className="grid grid-cols-2 gap-3" data-brand-preview="true">
        <div
          className="rounded-xl border border-white/10 px-4 py-4 flex flex-col items-center justify-center gap-2 min-h-[112px]"
          style={{ background: "var(--shell-bg)" }}
        >
          <BrandLogo size={40} />
          <span className="text-[13.5px] font-semibold text-white truncate max-w-full" title={siteName || "AetherDrive"}>{siteName || "AetherDrive"}</span>
          <span className="text-[11.5px] text-white/55 text-center line-clamp-1" title={tagline || DEFAULT_TAGLINE}>{tagline || DEFAULT_TAGLINE}</span>
        </div>
        <div className="rounded-xl border border-subtle bg-white px-4 py-4 flex flex-col items-center justify-center gap-2 min-h-[112px]">
          <BrandLogo size={40} />
          <span className="text-[13.5px] font-semibold text-[#0F172A] truncate max-w-full" title={siteName || "AetherDrive"}>{siteName || "AetherDrive"}</span>
          <span className="text-[11.5px] text-[#64748B] text-center line-clamp-1" title={tagline || DEFAULT_TAGLINE}>{tagline || DEFAULT_TAGLINE}</span>
        </div>
      </div>

      {/* Drop zone: clean vertical stack so the description text is never
          squeezed beside the buttons (no word-splitting, no overlap). */}
      <div
        onDragOver={(e) => { e.preventDefault(); setDragging(true); }}
        onDragLeave={() => setDragging(false)}
        onDrop={onDrop}
        data-logo-dropzone="true"
        className={`rounded-xl border border-dashed p-4 flex flex-col gap-4 transition-colors ${
          dragging ? "border-accent bg-accent/10" : "border-[var(--border-subtle)] bg-[var(--canvas-surface)]"
        }`}
      >
        <div className="flex items-start gap-3">
          <span className="w-10 h-10 rounded-xl bg-accent/10 text-accent grid place-items-center shrink-0">
            {uploading ? <Loader2 size={18} className="animate-spin" /> : <ImagePlus size={18} strokeWidth={1.8} />}
          </span>
          <div className="min-w-0 flex-1">
            <p className="text-[13.5px] font-medium text-primary">
              {hasLogo ? "Custom logo active" : "Default emblem active"}
            </p>
            <p data-logo-subtitle="true" className="text-[12.5px] text-secondary mt-0.5 leading-snug">
              PNG, SVG, WebP or JPG · max 1 MB · square works best
            </p>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2.5">
          <input ref={inputRef} type="file" accept={ACCEPT} onChange={onPick} className="hidden" data-logo-input="true" />
          <Button variant="secondary" busy={uploading} onClick={() => inputRef.current?.click()}>
            <Upload size={14} strokeWidth={2} />
            Upload Custom Logo
          </Button>
          <Button variant="ghost" disabled={!hasLogo || uploading} onClick={() => void resetLogo()}>
            <RotateCcw size={14} strokeWidth={2} />
            Reset to Default
          </Button>
        </div>
      </div>

      {/* Site name + tagline */}
      <div className="space-y-3">
        <label className="block">
          <span className="block text-[12px] font-semibold text-secondary mb-1.5">Site Name</span>
          <TextInput
            aria-label="Brand site name"
            value={siteName}
            onChange={(e) => setSiteName(e.target.value)}
            maxLength={64}
            placeholder="AetherDrive"
          />
        </label>
        <label className="block">
          <span className="block text-[12px] font-semibold text-secondary mb-1.5">Site Tagline</span>
          <TextInput
            aria-label="Brand site tagline"
            value={tagline}
            onChange={(e) => setTagline(e.target.value)}
            maxLength={160}
            placeholder={DEFAULT_TAGLINE}
          />
        </label>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <Button onClick={() => void saveIdentity()} busy={saving} disabled={!loaded}>
          <Save size={14} strokeWidth={2} />
          Save Brand Identity
        </Button>
        <span className="text-[12.5px] text-tertiary">Applies to Login, header, and workspace immediately.</span>
      </div>
    </section>
  );
}
