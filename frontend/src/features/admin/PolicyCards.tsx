// Phase 8C-1: 3-tab Registration & policies — Username & Email tab and
// Security & Uploads tab. Controlled components; RegistrationSettings owns
// the state and the Save action.
import { Toggle, TextInput, Select } from "../../components/controls";
import { SettingsSection, SettingRow } from "../../components/SettingsLayout";
import type { SignupState } from "./RegistrationSignupCard";

export interface PoliciesState {
  username_min_len: string;
  username_max_len: string;
  allowed_email_domains: string;
  password_min_len: string;
  password_require_upper: boolean;
  password_require_lower: boolean;
  password_require_number: boolean;
  password_require_special: boolean;
  login_max_attempts: string;
  login_lockout_minutes: string;
  session_ttl_days: string;
  max_file_size_mb: string;
  blocked_extensions: string;
}

type Patch = (patch: Partial<PoliciesState>) => void;

function NumberField({
  value,
  onChange,
  label,
  min,
  max,
  placeholder,
}: {
  value: string;
  onChange: (v: string) => void;
  label: string;
  min?: number;
  max?: number;
  placeholder?: string;
}) {
  return (
    <TextInput
      type="number"
      min={min}
      max={max}
      aria-label={label}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      placeholder={placeholder}
      className="w-36 tnum"
    />
  );
}

export function UsernameEmailTab({
  values, onPatch, signup, onPatchSignup,
}: {
  values: PoliciesState;
  onPatch: Patch;
  signup: SignupState;
  onPatchSignup: (patch: Partial<SignupState>) => void;
}) {
  return (
    <div className="space-y-5" data-reg-tab-panel="username-email">
      <SettingsSection
        title="Username rules"
        description="Length limits and an optional custom pattern for every new username."
      >
        <SettingRow title="Minimum username length" description="Between 2 and 32 characters.">
          <NumberField label="Minimum username length" min={2} max={32} placeholder="3"
            value={values.username_min_len} onChange={(v) => onPatch({ username_min_len: v })} />
        </SettingRow>
        <SettingRow title="Maximum username length" description="Between 8 and 64 characters, and never below the minimum.">
          <NumberField label="Maximum username length" min={8} max={64} placeholder="32"
            value={values.username_max_len} onChange={(v) => onPatch({ username_max_len: v })} />
        </SettingRow>
        <SettingRow
          title="Custom username regex"
          description="Optional Go regular expression validated against every new username (empty = use the built-in character rules). Invalid regex is rejected on save."
        >
          <TextInput
            aria-label="Username regex"
            value={signup.username_regex}
            onChange={(e) => onPatchSignup({ username_regex: e.target.value })}
            placeholder="^[a-z][a-z0-9._-]{2,31}$"
            spellCheck={false}
            className="w-full font-mono"
            data-username-regex="true"
          />
        </SettingRow>
      </SettingsSection>

      <SettingsSection
        title="Email domain rules"
        description="Control which email domains may register and whether the signup page shows a hint."
      >
        <SettingRow
          title="Email domain policy"
          description="Allow: only listed domains may register. Block: listed domains are rejected, everyone else may register."
        >
          <Select
            aria-label="Email domains mode"
            value={signup.email_domains_mode}
            onChange={(e) => onPatchSignup({ email_domains_mode: e.target.value as "allow" | "block" })}
            className="w-56"
            data-domains-mode="true"
          >
            <option value="allow">Allow listed domains only</option>
            <option value="block">Block listed domains</option>
          </Select>
        </SettingRow>
        <SettingRow
          title="Allowed email domains"
          description="Comma-separated list, e.g. company.com, isp.net. Leave empty to allow any email domain."
        >
          <TextInput
            aria-label="Allowed email domains"
            value={values.allowed_email_domains}
            onChange={(e) => onPatch({ allowed_email_domains: e.target.value })}
            placeholder="company.com, isp.net"
            className=""
          />
        </SettingRow>
        <SettingRow
          title="Show domain hint on signup"
          description="Display the allowed/blocked domain list under the email field on the registration page."
        >
          <Toggle
            checked={signup.show_allowed_domains_hint}
            onChange={(v) => onPatchSignup({ show_allowed_domains_hint: v })}
            label="Show domain hint"
          />
        </SettingRow>
      </SettingsSection>
    </div>
  );
}

export function SecurityUploadsTab({ values, onPatch }: { values: PoliciesState; onPatch: Patch }) {
  const toggles: { key: "password_require_upper" | "password_require_lower" | "password_require_number" | "password_require_special"; title: string; description: string }[] = [
    { key: "password_require_upper", title: "Require uppercase letter", description: "Passwords must contain at least one A-Z letter." },
    { key: "password_require_lower", title: "Require lowercase letter", description: "Passwords must contain at least one a-z letter." },
    { key: "password_require_number", title: "Require a number", description: "Passwords must contain at least one digit." },
    { key: "password_require_special", title: "Require a special character", description: "Passwords must contain at least one symbol such as ! @ # $ %." },
  ];
  return (
    <div className="space-y-5" data-reg-tab-panel="security-uploads">
      <SettingsSection
        title="Password requirements"
        description="Complexity rules applied to every password, on signup and on change."
      >
        <SettingRow title="Minimum password length" description="Between 6 and 64 characters.">
          <NumberField label="Minimum password length" min={6} max={64} placeholder="8"
            value={values.password_min_len} onChange={(v) => onPatch({ password_min_len: v })} />
        </SettingRow>
        {toggles.map((t) => (
          <SettingRow key={t.key} title={t.title} description={t.description}>
            <Toggle checked={values[t.key]} onChange={(v) => onPatch({ [t.key]: v } as Partial<PoliciesState>)} label={t.title} />
          </SettingRow>
        ))}
      </SettingsSection>

      <SettingsSection
        title="Brute-force lockout & sessions"
        description="Per-account lockout after repeated failures, and how long new sessions last."
      >
        <SettingRow title="Max failed login attempts" description="Consecutive failures before lockout. 0 disables lockout. Range 0-20.">
          <NumberField label="Max failed login attempts" min={0} max={20} placeholder="5"
            value={values.login_max_attempts} onChange={(v) => onPatch({ login_max_attempts: v })} />
        </SettingRow>
        <SettingRow title="Lockout duration (minutes)" description="How long a locked account must wait. Range 1-120 minutes.">
          <NumberField label="Lockout duration in minutes" min={1} max={120} placeholder="15"
            value={values.login_lockout_minutes} onChange={(v) => onPatch({ login_lockout_minutes: v })} />
        </SettingRow>
        <SettingRow title="Session lifetime (days)" description="New sign-in sessions expire after this many days. Range 1-90.">
          <NumberField label="Session lifetime in days" min={1} max={90} placeholder="7"
            value={values.session_ttl_days} onChange={(v) => onPatch({ session_ttl_days: v })} />
        </SettingRow>
      </SettingsSection>

      <SettingsSection
        title="Upload guardrails"
        description="Hard limits enforced server-side on every upload init, before quota or disk checks."
      >
        <SettingRow title="Max single file size (MB)" description="0 means unlimited. Upper bound 102400 MB.">
          <NumberField label="Max single file size in MB" min={0} max={102400} placeholder="0"
            value={values.max_file_size_mb} onChange={(v) => onPatch({ max_file_size_mb: v })} />
        </SettingRow>
        <SettingRow
          title="Blocked file extensions"
          description="Comma-separated extensions (case-insensitive), e.g. .exe, .bat, .cmd, .sh, .msi. Leave empty to block none."
        >
          <TextInput
            aria-label="Blocked file extensions"
            value={values.blocked_extensions}
            onChange={(e) => onPatch({ blocked_extensions: e.target.value })}
            placeholder=".exe,.bat,.cmd,.sh,.msi"
            className=""
          />
        </SettingRow>
      </SettingsSection>
    </div>
  );
}
