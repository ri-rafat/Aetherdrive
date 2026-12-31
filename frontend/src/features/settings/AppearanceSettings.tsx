// Personal > Appearance & theme — 2-axis independent theming: ANY accent
// color (8 swatches + custom picker/hex) and Night Mode dark | light.
// When the administrator locks theming (allow_user_theming=false), personal
// controls are replaced by a clean administrator-lock info card.
import { Lock } from "lucide-react";
import type { ThemeController } from "../../stores/theme";
import { useAuth } from "../../stores/auth";
import ThemeControls from "../../components/ThemeControls";
import ThemePreviewCard from "../../components/ThemePreviewCard";
import { SettingsSection } from "../../components/SettingsLayout";

export default function AppearanceSettings({ theme }: { theme: ThemeController }) {
  const { status } = useAuth();
  const locked = status?.allow_user_theming === false || theme.themeLocked;

  return (
    <div className="grid grid-cols-1 xl:grid-cols-12 gap-4 w-full" data-settings-grid="appearance">
      {locked ? (
        <SettingsSection className="xl:col-span-7" title="Appearance controls">
          <div
            className="rounded-lg bg-[var(--accent-soft,rgba(20,184,166,0.12))] px-4 py-4 flex items-start gap-3.5"
            data-theme-locked-card="true"
          >
            <span className="w-10 h-10 rounded-xl bg-accent/10 text-accent grid place-items-center shrink-0">
              <Lock size={18} strokeWidth={1.8} />
            </span>
            <div className="min-w-0">
              <p className="text-[14px] font-semibold text-primary">
                Appearance is locked by your administrator
              </p>
              <p className="text-[13px] text-secondary mt-1 leading-relaxed">
                Your administrator has locked the instance appearance for everyone. The current
                Brand Color and Night Mode below come from the instance defaults and cannot be
                changed from your personal settings.
              </p>
            </div>
          </div>
        </SettingsSection>
      ) : (
        <SettingsSection className="xl:col-span-7" title="Appearance controls">
          <ThemeControls
            accentHex={theme.accentHex}
            nightMode={theme.nightMode}
            onAccent={theme.setAccentHex}
            onNightMode={theme.setNightMode}
            idPrefix="personal"
          />
        </SettingsSection>
      )}

      <SettingsSection className="xl:col-span-5" title="Live preview">
        {/* Phase 6C: p-4 wrapper keeps the preview card + footnote >= 16px
            clear of the parent card borders (zero edge-hugging content). */}
        <div className="p-4">
          <ThemePreviewCard accentHex={theme.accentHex} nightMode={theme.nightMode} />
          <p className="text-[13px] text-tertiary mt-3 leading-relaxed">
            {locked
              ? "Locked by your administrator under Administration → Theming."
              : "Saved for this browser. Administrators set instance defaults under Administration → Theming."}
          </p>
        </div>
      </SettingsSection>
    </div>
  );
}
