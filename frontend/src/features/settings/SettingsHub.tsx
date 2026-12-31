// Unified Settings Hub (Phase 5C/6B): a dedicated sticky 48px top bar inside
// #settings-canvas carries a crisp breadcrumb on the left and an optional
// page-action slot on the right. The ONE PanelLeft sidebar toggle lives in
// the unified top header (AppHeader). BELOW the bar sits the independent
// scrollable area with a centered 960px column, so page headings never clip.
import type { ReactNode } from "react";
import type { ThemeController } from "../../stores/theme";
import AdminOverview from "../admin/AdminOverview";
import HealthChecks from "../admin/HealthChecks";
import AccountsHub from "../admin/AccountsHub";
import BackupsPage from "../admin/BackupsPage";
import SharingSettings from "../admin/SharingSettings";
import SettingsPanel from "../admin/SettingsPanel";
import RegistrationSettings from "../admin/RegistrationSettings";
import Theming from "../admin/Theming";
import ActivityLogs from "../admin/ActivityLogs";
import SystemMetrics from "../admin/SystemMetrics";
import ProfileSettings from "./ProfileSettings";
import SecuritySettings from "./SecuritySettings";
import PrivacyPage from "./PrivacyPage";
import AppearanceSettings from "./AppearanceSettings";
import AboutPage from "./AboutPage";

type Section = "personal" | "administration" | "about";

interface SettingsHubProps {
  isAdmin: boolean;
  section: Section;
  item: string;
  tab?: string;
  onTabChange?: (tab: string) => void;
  theme: ThemeController;
}

const TITLES: Record<string, { title: string; crumb: string; description: string }> = {
  profile: { title: "Profile settings", crumb: "Profile", description: "Your account identity on this AetherDrive instance." },
  security: { title: "Security & sessions", crumb: "Security", description: "Change your password and manage signed-in devices." },
  privacy: { title: "Privacy", crumb: "Privacy", description: "Your data rights, who administers this instance, and where your bytes physically live." },
  appearance: { title: "Appearance & theme", crumb: "Appearance", description: "Pick any brand accent color and toggle Night Mode independently. Saved for this browser." },
  overview: { title: "Administration overview", crumb: "Overview", description: "Live server telemetry and structured health checks for this instance." },
  basic: { title: "Basic settings", crumb: "Basic settings", description: "Instance identity, information, and system limits." },
  registration: { title: "Registration & policies", crumb: "Registration & policies", description: "Onboarding, username/email rules, password & login security, and upload guardrails." },
  theming: { title: "Theming", crumb: "Theming", description: "Set the instance default brand color and Night Mode with live preview." },
  sharing: { title: "Sharing", crumb: "Sharing", description: "Admin policies for public share links, File Drop uploads, and internal sharing." },
  accounts: { title: "Accounts", crumb: "Accounts", description: "Create, edit, approve, group, disconnect, disable, and delete accounts — with live filters and groups." },
  logs: { title: "Activity logs", crumb: "Activity logs", description: "Audit trail of sign-ins, file activity, and admin changes." },
  metrics: { title: "System metrics", crumb: "System metrics", description: "Live runtime telemetry from the server (10s refresh)." },
  backups: { title: "Backups & maintenance", crumb: "Backups", description: "Database snapshots, encryption-key safety, and storage hygiene — one-click, zero duplication of user files." },
  about: { title: "About AetherDrive", crumb: "About AetherDrive", description: "Product identity, open-source credits, and server build info." },
};

const SECTION_LABEL: Record<Section, string> = {
  personal: "Personal",
  administration: "Administration",
  about: "System",
};

export default function SettingsHub({
  isAdmin, section, item, tab = "", onTabChange, theme,
}: SettingsHubProps) {
  const key = section === "personal" ? item : isAdmin ? item : "denied";
  const meta = TITLES[key] ?? { title: "Settings", crumb: "Settings", description: "" };

  let body: ReactNode;
  if (section === "about") {
    body = <AboutPage isAdmin={isAdmin} />;
  } else if (section === "personal") {
    if (item === "security") body = <SecuritySettings />;
    else if (item === "privacy") body = <PrivacyPage />;
    else if (item === "appearance") body = <AppearanceSettings theme={theme} />;
    else body = <ProfileSettings />;
  } else if (!isAdmin) {
    body = (
      <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] p-5">
        <p className="text-[14px] font-semibold tracking-tight">Administrator access required</p>
        <p className="text-[13px] text-secondary mt-1.5">
          Your account does not have permission to view this section.
        </p>
      </div>
    );
  } else {
    switch (item) {
      case "basic": body = <SettingsPanel initialTab={tab} onTabChange={onTabChange} />; break;
      case "registration":
        body = <RegistrationSettings initialTab={tab} onTabChange={onTabChange} />;
        break;
      case "theming": body = <Theming theme={theme} />; break;
      case "sharing": body = <SharingSettings />; break;
      case "accounts": body = <AccountsHub />; break;
      case "backups": body = <BackupsPage />; break;
      case "logs": body = <ActivityLogs />; break;
      case "metrics": body = <SystemMetrics />; break;
      default:
        body = (
          <div className="space-y-5">
            <AdminOverview />
            <HealthChecks />
          </div>
        );
    }
  }

  return (
    <div
      id="settings-canvas"
      data-settings-page="true"
      className="h-full min-h-0 flex flex-col bg-[var(--canvas-bg)]"
    >
      {/* Sticky full-width top strip: breadcrumb (left), optional action
          slot (right). The sidebar toggle lives once in the top header. */}
      <div
        data-settings-topbar="true"
        className="h-10 px-5 border-b border-[var(--border-subtle)] bg-[var(--canvas-bg)] flex items-center justify-between gap-3 shrink-0"
      >
        <div className="flex items-center gap-2 min-w-0">
          <nav aria-label="Breadcrumb" data-settings-breadcrumb="true" className="flex items-center gap-1.5 min-w-0 text-[13px] font-medium">
            <span className="text-[var(--text-secondary)] truncate">{SECTION_LABEL[section]}</span>
            <span className="text-[var(--text-tertiary)]" aria-hidden="true">›</span>
            <span className="text-[var(--text-primary)] font-medium truncate">{meta.crumb}</span>
          </nav>
        </div>
        <div data-settings-topbar-actions="true" className="flex items-center gap-2 shrink-0">
          {section === "personal" && item === "privacy" && (
            <span className="text-[11.5px] font-semibold uppercase tracking-wider rounded-full px-2 py-0.5 bg-success/15 text-success">
              Protected
            </span>
          )}
        </div>
      </div>

      {/* Independent scrollable page area — calibrated 100% desktop scale. */}
      <div className="flex-1 min-h-0 overflow-y-auto pt-5 pb-8">
        <div
          data-settings-centered="true"
          className={`w-full ${
            item === "accounts" || item === "logs" ? "max-w-[1160px]" : "max-w-[1040px]"
          } mx-auto px-5 sm:px-7 space-y-5`}
        >
          <header className="min-w-0 mb-4">
            <h1 className="text-[20px] font-bold tracking-[-0.015em] truncate" data-settings-page-title="true">{meta.title}</h1>
            {meta.description && (
              <p className="text-[13px] text-[var(--text-secondary)] mt-0.5 max-w-3xl leading-relaxed">{meta.description}</p>
            )}
          </header>
          <div key={`${section}:${item}`} className="w-full ad-fade-in">{body}</div>
        </div>
      </div>
    </div>
  );
}