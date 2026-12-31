// Admin Panel: tabbed container for Overview, Accounts, and Settings.
import { useState } from "react";
import AdminOverview from "./AdminOverview";
import AccountsHub from "./AccountsHub";
import SettingsPanel from "./SettingsPanel";

type AdminTab = "overview" | "users" | "settings";

const TABS: { id: AdminTab; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "users", label: "Accounts" },
  { id: "settings", label: "Settings" },
];

export default function AdminPanel() {
  const [tab, setTab] = useState<AdminTab>("overview");

  return (
    <div className="space-y-4">
      <div className="flex hairline rounded-lg bg-surface p-0.5 w-fit">
        {TABS.map(({ id, label }) => (
          <button
            key={id}
            onClick={() => setTab(id)}
            className={`micro px-4 py-1.5 rounded-md text-[12px] font-medium ${
              tab === id ? "bg-accent/15 text-accent" : "text-secondary hover:text-primary"
            }`}
          >
            {label}
          </button>
        ))}
      </div>

      {tab === "overview" && <AdminOverview />}
      {tab === "users" && <AccountsHub />}
      {tab === "settings" && <SettingsPanel />}
    </div>
  );
}
