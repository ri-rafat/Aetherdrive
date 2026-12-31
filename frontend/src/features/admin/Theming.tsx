// Administration > Theming — prominent theme-lock governance card on top,
// then Brand Identity & Logo Uploader alongside the instance default Brand
// Color + Instance Default Night Mode with live instant preview. Saved as
// settings: allow_user_theming, default_accent_hex, default_night_mode.
import { useEffect, useState } from "react";
import { Lock, Save } from "lucide-react";
import { Button, Toggle } from "../../components/controls";
import { SettingsSection } from "../../components/SettingsLayout";
import ThemeControls from "../../components/ThemeControls";
import ThemePreviewCard from "../../components/ThemePreviewCard";
import BrandIdentityCard from "./BrandIdentityCard";
import * as adminApi from "../../api/admin";
import { toast } from "../../components/Toast";
import { authActions } from "../../stores/auth";
import { DEFAULT_ACCENT, normalizeHex } from "../../utils/colorTheme";
import type { ThemeController } from "../../stores/theme";

export default function Theming({ theme }: { theme: ThemeController }) {
  const [accentHex, setAccentHex] = useState(theme.accentHex ?? DEFAULT_ACCENT);
  const [nightMode, setNightMode] = useState(theme.nightMode);
  const [allowUserTheming, setAllowUserTheming] = useState(true);
  const [busy, setBusy] = useState(false);
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    adminApi
      .getSettings()
      .then((r) => {
        const s = r.settings;
        setAccentHex(normalizeHex(s.default_accent_hex ?? "") ?? theme.accentHex);
        setNightMode(s.default_night_mode ? s.default_night_mode !== "light" : theme.nightMode);
        setAllowUserTheming(s.allow_user_theming !== "false");
        setLoaded(true);
      })
      .catch(() => setLoaded(true));
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  // Changing a control previews instantly in the live workspace (preview
  // setters bypass the personal lock so the admin can always preview).
  const onChangeAccent = (hex: string) => {
    setAccentHex(hex);
    theme.previewAccentHex(hex);
  };
  const onChangeNight = (on: boolean) => {
    setNightMode(on);
    theme.previewNightMode(on);
  };

  const handleSave = async () => {
    setBusy(true);
    try {
      await adminApi.updateSettings({
        allow_user_theming: allowUserTheming,
        default_accent_hex: accentHex,
        default_night_mode: nightMode ? "dark" : "light",
      });
      // Re-probe status so the lock (or release) applies immediately everywhere.
      await authActions.refreshStatus();
      toast("Instance theme defaults saved");
    } catch (e) {
      toast("Failed to save: " + (e as Error).message, "error");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="space-y-5 w-full" data-settings-grid="theming">
      {/* Theme governance — prominent top card */}
      <section
        className="rounded-xl border border-accent/30 bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] px-4 sm:px-5 py-4"
        data-theme-lock-card="true"
      >
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div className="min-w-0">
            <h2 className="text-[14.5px] font-semibold tracking-tight flex items-center gap-2">
              <Lock size={16} strokeWidth={1.8} className="text-accent shrink-0" />
              Allow users to choose their own theme
            </h2>
            <p className="text-[13px] text-secondary mt-1.5 leading-relaxed max-w-2xl">
              {allowUserTheming
                ? "On — every user can pick their own custom color and Night Mode in Personal → Appearance & theme."
                : "Off — the instance Brand Color and Instance Default Night Mode below are locked for ALL users. Personal theme controls are disabled."}
            </p>
          </div>
          <div className="flex items-center gap-2.5 shrink-0">
            <span className="text-[12px] font-semibold text-secondary">{allowUserTheming ? "ON" : "OFF"}</span>
            <Toggle
              checked={allowUserTheming}
              onChange={setAllowUserTheming}
              label="Allow users to choose their own theme"
            />
          </div>
        </div>
      </section>

      <div className="grid grid-cols-1 xl:grid-cols-12 gap-4 w-full items-start">
        <div className="xl:col-span-5">
          <BrandIdentityCard />
        </div>

        <div className="xl:col-span-7 space-y-5">
          <SettingsSection
            title="Instance default appearance"
            description="Applied to first-time visitors and to every user while the theme lock above is OFF. Changes preview live right now."
          >
            <ThemeControls
              accentHex={accentHex}
              nightMode={nightMode}
              onAccent={onChangeAccent}
              onNightMode={onChangeNight}
              idPrefix="admin"
              nightLabel="Instance Default Night Mode"
            />
          </SettingsSection>

          {/* Phase 6C: identical zero-clipping live preview as Personal >
              Appearance & theme — same shared ThemePreviewCard component. */}
          <SettingsSection
            title="Live preview"
            description="Exactly how the shell and canvas look with these defaults — updates as you pick colors."
          >
            {/* Phase 6C: p-4 wrapper — identical zero-clipping geometry as
                Personal > Appearance & theme. */}
            <div className="p-4">
              <ThemePreviewCard
                accentHex={accentHex}
                nightMode={nightMode}
                dataAttr="theming"
              />
            </div>
          </SettingsSection>

          <div className="flex flex-wrap items-center gap-3">
            <Button onClick={handleSave} busy={busy} disabled={!loaded}>
              <Save size={14} strokeWidth={2} />
              Save Theme Settings
            </Button>
            <span className="text-[13px] text-tertiary">
              Current default: <span className="text-primary font-medium tnum">{accentHex}</span> ·{" "}
              {nightMode ? "Instance Default Night Mode on" : "Instance Default Night Mode off"}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
