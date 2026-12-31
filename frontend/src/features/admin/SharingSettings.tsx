// Administration > Sharing (Phase 5A): admin sharing policies in the
// centered 1040px layout — Public Link Controls (allow links, allow File
// Drop uploads, require password, default expiry days, default download
// limit) + Internal Sharing Controls (allow user/group sharing).
import { useEffect, useMemo, useState, type FormEvent } from "react";
import { Link2, Palette, Users } from "lucide-react";
import * as adminApi from "../../api/admin";
import { ApiError } from "../../api/client";
import type { SettingsMap } from "../../api/types";
import { Button, TextInput, Toggle } from "../../components/controls";
import { SettingsSection, SettingRow } from "../../components/SettingsLayout";
import { toast } from "../../components/Toast";

export default function SharingSettings() {
  const [settings, setSettings] = useState<SettingsMap | null>(null);
  const [draft, setDraft] = useState<SettingsMap>({});
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    adminApi.getSettings()
      .then(({ settings: s }) => { setSettings(s); setDraft({ ...s }); })
      .catch((e: Error) => toast(e.message, "error"));
  }, []);

  const patch = (p: Record<string, string>) =>
    setDraft((d) => ({ ...d, ...p }));

  const dirty = useMemo(() => {
    if (!settings) return false;
    return Object.keys(draft).some((k) => (draft[k] ?? "") !== (settings[k] ?? ""));
  }, [settings, draft]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!settings || !dirty) return;
    setBusy(true);
    try {
      const body: Record<string, unknown> = {};
      for (const k of Object.keys(draft)) {
        if ((draft[k] ?? "") !== (settings[k] ?? "")) body[k] = draft[k];
      }
      const { settings: s } = await adminApi.updateSettings(body);
      setSettings(s);
      setDraft({ ...s });
      toast("Sharing policies saved");
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Save failed", "error");
    } finally {
      setBusy(false);
    }
  }

  if (!settings) {
    return <p className="text-[13.5px] text-secondary animate-pulse">Loading sharing policies…</p>;
  }

  const bool = (key: string) => draft[key] === "true";

  return (
    <form onSubmit={onSubmit} className="w-full space-y-5" data-sharing-settings="true">
      <SettingsSection
        title="Public link controls"
        description="What any file owner can do with public share links and File Drop folders."
      >
        <SettingRow
          title="Allow public share links"
          description="When off, creating any new public link is rejected for every user."
        >
          <Toggle
            checked={bool("sharing_allow_public_links")}
            onChange={(v) => patch({ sharing_allow_public_links: String(v) })}
            label="Allow public share links"
          />
        </SettingRow>
        <SettingRow
          title="Allow public File Drop uploads"
          description="Let visitors upload files into upload-only shared folders (owner quota applies)."
        >
          <Toggle
            checked={bool("sharing_allow_public_upload")}
            onChange={(v) => patch({ sharing_allow_public_upload: String(v) })}
            label="Allow public File Drop uploads"
          />
        </SettingRow>
        <SettingRow
          title="Require a password on every link"
          description="New public links without a password are rejected until an owner sets one."
        >
          <Toggle
            checked={bool("sharing_require_password")}
            onChange={(v) => patch({ sharing_require_password: String(v) })}
            label="Require a password on every link"
          />
        </SettingRow>
        <SettingRow
          title="Default expiry (days)"
          description="Applied to new links when the owner leaves the expiry empty. 0 = never expires."
        >
          <TextInput
            aria-label="Default expiry days"
            type="number"
            min={0}
            max={3650}
            value={draft.sharing_default_expiry_days ?? "0"}
            onChange={(e) => patch({ sharing_default_expiry_days: e.target.value })}
            data-sharing-expiry="true"
          />
        </SettingRow>
        <SettingRow
          title="Default download limit"
          description="Applied to new links when the owner leaves the limit empty. 0 = unlimited."
        >
          <TextInput
            aria-label="Default download limit"
            type="number"
            min={0}
            max={1000000}
            value={draft.sharing_default_max_downloads ?? "0"}
            onChange={(e) => patch({ sharing_default_max_downloads: e.target.value })}
            data-sharing-maxdls="true"
          />
        </SettingRow>
      </SettingsSection>

      <SettingsSection
        title="Internal sharing controls"
        description="Sharing with specific people and groups inside this instance."
      >
        <SettingRow
          title="Allow sharing with people & groups"
          description="When off, internal user/group shares and the People & Groups picker are disabled."
        >
          <span className="inline-flex items-center gap-2 text-secondary">
            <Users size={14} strokeWidth={1.75} className="shrink-0" />
            <Toggle
              checked={bool("sharing_allow_internal")}
              onChange={(v) => patch({ sharing_allow_internal: String(v) })}
              label="Allow sharing with people and groups"
            />
          </span>
        </SettingRow>
        <SettingRow
          title="Allow users to customize public share pages"
          description="Lets users add their own logo, short bio, and link to their shared download pages while keeping your server branding in the header."
        >
          <span className="inline-flex items-center gap-2 text-secondary">
            <Palette size={14} strokeWidth={1.75} className="shrink-0" />
            <Toggle
              checked={bool("sharing_allow_user_branding")}
              onChange={(v) => patch({ sharing_allow_user_branding: String(v) })}
              label="Allow users to customize public share pages"
            />
          </span>
        </SettingRow>
        <SettingRow
          title="Link preview"
          description="Public links open the branded share page at /s/{token} with zero login required."
        >
          <span className="inline-flex items-center gap-2 text-tertiary text-[12.5px]">
            <Link2 size={14} strokeWidth={1.75} className="shrink-0" />
            /s/&lt;token&gt;
          </span>
        </SettingRow>
      </SettingsSection>

      <div className="flex items-center gap-3">
        <Button type="submit" busy={busy} disabled={!dirty}>
          Save Policies
        </Button>
        {!dirty && <span className="text-[13px] text-tertiary">No unsaved changes</span>}
      </div>
    </form>
  );
}