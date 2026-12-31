// Signup form & guidance (Phase 8C-1, Tab 1 of Registration & policies):
// default new-user group, extra signup fields (Full name / Phone), and the
// custom registration instructions banner. Controlled by RegistrationSettings.
import { Toggle, Select } from "../../components/controls";
import { SettingsSection, SettingRow } from "../../components/SettingsLayout";
import type { GroupRow } from "../../api/types";

export interface SignupState {
  email_domains_mode: "allow" | "block";
  show_allowed_domains_hint: boolean;
  username_regex: string;
  register_show_full_name: boolean;
  register_show_phone: boolean;
  registration_instructions: string;
  default_user_group: string;
}

interface Props {
  values: SignupState;
  groups: GroupRow[];
  onPatch: (patch: Partial<SignupState>) => void;
}

export default function RegistrationSignupCard({ values, groups, onPatch }: Props) {
  return (
    <div className="space-y-5">
      <SettingsSection
        title="Default user group"
        description="Newly registered users are automatically assigned to this group."
      >
        <SettingRow title="Default group" description="Applied to every account created by public signup.">
          <Select
            aria-label="Default user group"
            value={values.default_user_group}
            onChange={(e) => onPatch({ default_user_group: e.target.value })}
            className="w-56"
            data-default-group="true"
          >
            {groups.map((g) => (
              <option key={g.id} value={g.name}>{g.name}</option>
            ))}
            {groups.length === 0 && <option value="Users">Users</option>}
          </Select>
        </SettingRow>
      </SettingsSection>

      <SettingsSection
        title="Signup fields"
        description="Optional extra fields shown on the registration form."
      >
        <SettingRow title="Full name" description="Show the full name (display name) field.">
          <Toggle
            checked={values.register_show_full_name}
            onChange={(v) => onPatch({ register_show_full_name: v })}
            label="Show full name field"
          />
        </SettingRow>
        <SettingRow title="Phone number" description="Show the phone number field.">
          <Toggle
            checked={values.register_show_phone}
            onChange={(v) => onPatch({ register_show_phone: v })}
            label="Show phone field"
          />
        </SettingRow>
      </SettingsSection>

      <SettingsSection
        title="Registration instructions"
        description="Custom notice displayed as a banner on the registration page (max 1000 characters)."
      >
        <div className="px-5 py-4">
          <textarea
            aria-label="Registration instructions"
            value={values.registration_instructions}
            onChange={(e) => onPatch({ registration_instructions: e.target.value })}
            maxLength={1000}
            rows={3}
            data-registration-instructions="true"
            className="w-full rounded-lg hairline bg-input px-3.5 py-2.5 text-[13.5px] text-primary placeholder:text-tertiary outline-none focus:border-accent focus:ring-2 focus:ring-accent/25 transition-colors resize-y"
            placeholder="Examples: Use your company email. Accounts are reviewed within 24 hours…"
          />
        </div>
      </SettingsSection>
    </div>
  );
}
