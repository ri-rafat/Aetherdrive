// Registration & policies (Phase 8C-1): calm 3-tab workspace —
// Onboarding & Access | Username & Email | Security & Uploads. Each tab
// shows only its focused groups, with a shared Save bar at the bottom.
// Every control is saved through PATCH /admin/settings (server-enforced).
import { useEffect, useState } from "react";
import { Toggle, TextInput, Select, Button } from "../../components/controls";
import { SettingsSection, SettingRow } from "../../components/SettingsLayout";
import {
  UsernameEmailTab, SecurityUploadsTab, type PoliciesState,
} from "./PolicyCards";
import RegistrationSignupCard, { type SignupState } from "./RegistrationSignupCard";
import * as adminApi from "../../api/admin";
import { toast } from "../../components/Toast";
import type { GroupRow, UpdateSettingsBody } from "../../api/types";

type RegTab = "onboarding" | "username-email" | "security-uploads";

const TABS: { id: RegTab; label: string }[] = [
  { id: "onboarding", label: "Onboarding & Access" },
  { id: "username-email", label: "Username & Email" },
  { id: "security-uploads", label: "Security & Uploads" },
];

const UNITS = [
  { label: "MB", factor: 1024 ** 2 },
  { label: "GB", factor: 1024 ** 3 },
  { label: "TB", factor: 1024 ** 4 },
  { label: "Unlimited", factor: 0 },
];

function splitQuota(bytes: number): { value: string; unit: string } {
  if (bytes < 0) return { value: "", unit: "Unlimited" };
  for (let i = UNITS.length - 2; i >= 0; i--) {
    const u = UNITS[i];
    if (bytes % u.factor === 0 && bytes >= u.factor) {
      return { value: String(bytes / u.factor), unit: u.label };
    }
  }
  return { value: String(Math.round((bytes / 1024 ** 3) * 100) / 100), unit: "GB" };
}

const DEFAULT_POLICIES: PoliciesState = {
  username_min_len: "3",
  username_max_len: "32",
  allowed_email_domains: "",
  password_min_len: "8",
  password_require_upper: false,
  password_require_lower: false,
  password_require_number: false,
  password_require_special: false,
  login_max_attempts: "5",
  login_lockout_minutes: "15",
  session_ttl_days: "7",
  max_file_size_mb: "0",
  blocked_extensions: "",
};

const DEFAULT_SIGNUP: SignupState = {
  email_domains_mode: "allow",
  show_allowed_domains_hint: false,
  username_regex: "",
  register_show_full_name: true,
  register_show_phone: false,
  registration_instructions: "",
  default_user_group: "Users",
};

export default function RegistrationSettings({ initialTab = "", onTabChange }: {
  initialTab?: string;
  onTabChange?: (tab: string) => void;
}) {
  const validTab = (t: string): RegTab =>
    TABS.some((x) => x.id === t) ? (t as RegTab) : "onboarding";
  const [tab, setTabState] = useState<RegTab>(() => validTab(initialTab));
  useEffect(() => { setTabState(validTab(initialTab)); }, [initialTab]);
  const [allowRegistration, setAllowRegistration] = useState(true);
  const [requireApproval, setRequireApproval] = useState(true);
  const [quotaValue, setQuotaValue] = useState("5");
  const [quotaUnit, setQuotaUnit] = useState("GB");
  const [pol, setPol] = useState<PoliciesState>(DEFAULT_POLICIES);
  const [signup, setSignup] = useState<SignupState>(DEFAULT_SIGNUP);
  const [groups, setGroups] = useState<GroupRow[]>([]);
  const [saving, setSaving] = useState(false);
  const [loaded, setLoaded] = useState(false);

  const patchPol = (patch: Partial<PoliciesState>) => setPol((p) => ({ ...p, ...patch }));
  const patchSignup = (patch: Partial<SignupState>) => setSignup((p) => ({ ...p, ...patch }));

  function quotaBytes(): number {
    if (quotaUnit === "Unlimited") return -1;
    const unit = UNITS.find((u) => u.label === quotaUnit);
    if (!unit || unit.factor === 0) return -1;
    const n = Number(quotaValue);
    return Number.isFinite(n) && n > 0 ? Math.round(n * unit.factor) : -2;
  }

  useEffect(() => {
    adminApi.getSettings().then((r) => {
      const s = r.settings;
      setAllowRegistration(s.allow_registration === "true");
      setRequireApproval(s.require_admin_approval === "true");
      const q = splitQuota(Number(s.default_quota_bytes ?? 5368709120));
      setQuotaValue(q.value);
      setQuotaUnit(q.unit);
      setPol({
        username_min_len: s.username_min_len ?? "3",
        username_max_len: s.username_max_len ?? "32",
        allowed_email_domains: s.allowed_email_domains ?? "",
        password_min_len: s.password_min_len ?? "8",
        password_require_upper: s.password_require_upper === "true",
        password_require_lower: s.password_require_lower === "true",
        password_require_number: s.password_require_number === "true",
        password_require_special: s.password_require_special === "true",
        login_max_attempts: s.login_max_attempts ?? "5",
        login_lockout_minutes: s.login_lockout_minutes ?? "15",
        session_ttl_days: s.session_ttl_days ?? "7",
        max_file_size_mb: s.max_file_size_mb ?? "0",
        blocked_extensions: s.blocked_extensions ?? "",
      });
      setSignup({
        email_domains_mode: (s.email_domains_mode as "allow" | "block") ?? "allow",
        show_allowed_domains_hint: s.show_allowed_domains_hint === "true",
        username_regex: s.username_regex ?? "",
        register_show_full_name: s.register_show_full_name !== "false",
        register_show_phone: s.register_show_phone === "true",
        registration_instructions: s.registration_instructions ?? "",
        default_user_group: s.default_user_group ?? "Users",
      });
      setLoaded(true);
    }).catch((e: Error) => toast(e.message, "error"));
    adminApi.listGroups().then((r) => setGroups(r.groups)).catch(() => {});
  }, []);

  const handleSave = async () => {
    const bytes = quotaBytes();
    if (bytes === -2) {
      toast("Default quota must be a positive number, or Unlimited.", "error");
      return;
    }
    const num = (label: string, v: string) => {
      const n = Number(v);
      if (!Number.isInteger(n)) throw new Error(`${label} must be a whole number.`);
      return n;
    };
    let body: UpdateSettingsBody;
    try {
      body = {
        allow_registration: allowRegistration,
        require_admin_approval: requireApproval,
        default_quota_bytes: bytes,
        username_min_len: num("Minimum username length", pol.username_min_len),
        username_max_len: num("Maximum username length", pol.username_max_len),
        allowed_email_domains: pol.allowed_email_domains,
        password_min_len: num("Minimum password length", pol.password_min_len),
        password_require_upper: pol.password_require_upper,
        password_require_lower: pol.password_require_lower,
        password_require_number: pol.password_require_number,
        password_require_special: pol.password_require_special,
        login_max_attempts: num("Max failed login attempts", pol.login_max_attempts),
        login_lockout_minutes: num("Lockout duration", pol.login_lockout_minutes),
        session_ttl_days: num("Session lifetime", pol.session_ttl_days),
        max_file_size_mb: num("Max single file size", pol.max_file_size_mb),
        blocked_extensions: pol.blocked_extensions,
        email_domains_mode: signup.email_domains_mode,
        show_allowed_domains_hint: signup.show_allowed_domains_hint,
        username_regex: signup.username_regex,
        register_show_full_name: signup.register_show_full_name,
        register_show_phone: signup.register_show_phone,
        registration_instructions: signup.registration_instructions,
        default_user_group: signup.default_user_group,
      };
    } catch (e) {
      toast((e as Error).message, "error");
      return;
    }
    setSaving(true);
    try {
      await adminApi.updateSettings(body);
      toast("Registration & policies saved");
    } catch (e) {
      toast("Failed to save: " + (e as Error).message, "error");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="w-full space-y-5" data-settings-grid="registration">
      {/* Segmented tab bar — mirrors Basic settings for a calm, scannable page. */}
      <div
        data-reg-tab-bar="true"
        role="tablist"
        aria-label="Registration & policies sections"
        className="flex items-center gap-1 max-w-full overflow-x-auto rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] p-1 sm:w-fit"
      >
        {TABS.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            data-reg-tab={t.id}
            aria-selected={tab === t.id}
            onClick={() => { setTabState(t.id); onTabChange?.(t.id); }}
            className={`micro h-9 px-4 rounded-lg text-[13.5px] font-semibold whitespace-nowrap shrink-0 transition-all ${
              tab === t.id
                ? "bg-[var(--canvas-bg)] text-[var(--text-primary)] border border-[var(--border-subtle)] shadow-[0_1px_3px_rgba(15,23,42,0.12)]"
                : "border border-transparent text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === "onboarding" && (
        <div className="space-y-5" data-reg-tab-panel="onboarding">
          <SettingsSection
            title="Onboarding & access"
            description="Who can join this instance and what every new account starts with."
          >
            <SettingRow
              title="Public Registration"
              description="Allow anyone on the network to create an account from the sign-in page."
            >
              <Toggle checked={allowRegistration} onChange={setAllowRegistration} label="Public registration" />
            </SettingRow>
            <SettingRow
              title="Require Admin Approval"
              description="Newly registered accounts stay pending until an administrator approves them."
            >
              <Toggle checked={requireApproval} onChange={setRequireApproval} label="Require admin approval" />
            </SettingRow>
            <SettingRow
              title="Default New-User Quota"
              description="Storage limit applied to accounts created by registration or by admins without an explicit quota."
            >
              <div className="flex items-center gap-2.5">
                <TextInput
                  type="number"
                  min={0}
                  step="any"
                  aria-label="Default quota amount"
                  value={quotaUnit === "Unlimited" ? "" : quotaValue}
                  onChange={(e) => setQuotaValue(e.target.value)}
                  disabled={quotaUnit === "Unlimited"}
                  placeholder={quotaUnit === "Unlimited" ? "∞" : "5"}
                  className="w-32 disabled:opacity-50"
                />
                <Select
                  aria-label="Default quota unit"
                  value={quotaUnit}
                  onChange={(e) => setQuotaUnit(e.target.value)}
                  className="w-36"
                >
                  {UNITS.map((u) => (
                    <option key={u.label} value={u.label}>{u.label}</option>
                  ))}
                </Select>
              </div>
            </SettingRow>
          </SettingsSection>
          <RegistrationSignupCard values={signup} groups={groups} onPatch={patchSignup} />
        </div>
      )}

      {tab === "username-email" && (
        <UsernameEmailTab values={pol} onPatch={patchPol} signup={signup} onPatchSignup={patchSignup} />
      )}
      {tab === "security-uploads" && <SecurityUploadsTab values={pol} onPatch={patchPol} />}

      {/* Clean Save bar at the bottom of every tab */}
      <div
        data-reg-action-bar="true"
        className="flex flex-wrap items-center gap-3 rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] px-4 py-3"
      >
        <Button onClick={handleSave} busy={saving} disabled={!loaded}>
          Save Changes
        </Button>
        <span className="text-[13px] text-[var(--text-secondary)]">
          Applies to new accounts and new sign-ins from now on.
        </span>
      </div>
    </div>
  );
}
