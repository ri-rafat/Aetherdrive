// Basic settings > General tab (Phase 6B/7): Instance Identity, Server
// Location with searchable CountryPicker, and File Safeguards.
import type { HealthPayload, SettingsMap } from "../../../api/types";
import { Select, TextInput, Toggle } from "../../../components/controls";
import { SettingsSection, SettingRow } from "../../../components/SettingsLayout";
import CountryPicker, { COUNTRIES } from "../../../components/CountryPicker";

interface Props {
  draft: SettingsMap;
  health: HealthPayload | null;
  onPatch: (p: Partial<Record<string, string | boolean>>) => void;
}

export default function GeneralTab({ draft, health, onPatch }: Props) {
  return (
    <div className="space-y-5" data-basic-tab-panel="general">
      <SettingsSection
        title="Instance identity & server location"
        description="What this server is called and where your data is physically stored — shown on the Privacy page map."
      >
        <SettingRow title="Site name" description="Displayed as the workspace title and in the browser tab.">
          <TextInput
            aria-label="Site Name"
            value={draft.site_name ?? ""}
            onChange={(e) => onPatch({ site_name: e.target.value })}
            maxLength={64}
            className="w-full max-w-xl"
          />
        </SettingRow>
        <SettingRow title="Server country" description="The country where your data lives — shown on the Privacy page map.">
          <CountryPicker
            value={draft.server_country_code ?? "BD"}
            onChange={(code) => {
              // Update both code and name when country is selected.
              const country = COUNTRIES.find((c) => c.code === code);
              onPatch({
                server_country_code: code,
                server_country_name: country?.name ?? "",
              });
            }}
            ariaLabel="Server country"
            data-country-picker="true"
          />
        </SettingRow>
        <SettingRow title="Server city" description="Optional city label shown under the country on the Privacy page.">
          <TextInput
            aria-label="Server city"
            value={draft.server_city ?? ""}
            onChange={(e) => onPatch({ server_city: e.target.value })}
            maxLength={64}
            placeholder="Dhaka"
            className="w-full max-w-xs"
          />
        </SettingRow>
      </SettingsSection>

      <SettingsSection
        title="File safeguards"
        description="Protection rules applied to every upload — safe filenames and automatic old-version keeping."
      >
        <SettingRow
          title="Enforce Windows-compatible filenames"
          description="Rejects forbidden Windows characters, trailing dots or spaces, and reserved device names (CON, PRN, AUX, NUL, COM1-9, LPT1-9)."
        >
          <Toggle
            checked={draft.enforce_windows_filenames === "true"}
            onChange={(v) => onPatch({ enforce_windows_filenames: v })}
            label="Enforce Windows-compatible filenames"
          />
        </SettingRow>
        <SettingRow
          title="Max versions per file"
          description="How many older versions of a file to keep (0–50). When a file is replaced, the old one is saved here. 0 turns this off."
        >
          <TextInput
            aria-label="Max versions per file"
            type="number"
            min={0}
            max={50}
            value={draft.max_versions_per_file ?? "5"}
            onChange={(e) => onPatch({ max_versions_per_file: e.target.value })}
            className="w-28 tnum"
            data-versions-input="true"
          />
        </SettingRow>
        <SettingRow
          title="Trash auto-delete"
          description="Deleted files are permanently removed after this many days. Choose Never to keep them until emptied manually."
        >
          <Select
            aria-label="Trash retention"
            data-trash-retention-select="true"
            value={draft.trash_retention_days ?? "30"}
            onChange={(e) => onPatch({ trash_retention_days: e.target.value })}
            className="w-48"
          >
            <option value="7">7 days</option>
            <option value="14">14 days</option>
            <option value="30">30 days (Default)</option>
            <option value="60">60 days</option>
            <option value="90">90 days</option>
            <option value="0">Never</option>
          </Select>
        </SettingRow>
        <SettingRow title="Instance info" description="Build and runtime identifiers reported by the server.">
          <div className="text-[13px] text-secondary tnum leading-relaxed">
            <p>Version {health?.version ?? "—"}</p>
            <p>{health?.build_time ? `Build ${health.build_time}` : "Build time unavailable"}</p>
          </div>
        </SettingRow>
      </SettingsSection>
    </div>
  );
}
