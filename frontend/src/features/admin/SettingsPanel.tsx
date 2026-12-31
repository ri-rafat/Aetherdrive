// Administration > Basic settings (Phase 6B): a calm, cognitive-load-free
// 4-Tab Workspace — General | Storage & Speed | Encryption | Email (SMTP).
// Each tab shows only 2-3 generously spaced sections. The draft state and
// the single Save action live HERE (the shell); Encryption saves instantly
// via its own card, SMTP/General/Storage draft into this form.
import { useEffect, useMemo, useState, type FormEvent } from "react";
import * as adminApi from "../../api/admin";
import * as healthApi from "../../api/health";
import { ApiError } from "../../api/client";
import type { HealthPayload, SettingsMap } from "../../api/types";
import { Button } from "../../components/controls";
import { toast } from "../../components/Toast";
import SmtpCard from "./SmtpCard";
import EncryptionCard from "./EncryptionCard";
import GeneralTab from "./basic/GeneralTab";
import StorageSpeedTab from "./basic/StorageSpeedTab";

type BasicTab = "general" | "storage" | "encryption" | "email";

const TABS: { id: BasicTab; label: string }[] = [
  { id: "general", label: "General" },
  { id: "storage", label: "Storage & Speed" },
  { id: "encryption", label: "Encryption" },
  { id: "email", label: "Email (SMTP)" },
];

// Settings whose Go DTO fields are *bool — sent as real JSON booleans.
const BOOL_SETTING_KEYS = new Set([
  "allow_registration", "require_admin_approval", "enforce_windows_filenames",
  "compression_enabled", "encryption_at_rest", "smtp_enabled", "smtp_auth_required",
]);

export default function SettingsPanel({ initialTab = "", onTabChange }: {
  initialTab?: string;
  onTabChange?: (tab: string) => void;
}) {
  const [settings, setSettings] = useState<SettingsMap | null>(null);
  const [health, setHealth] = useState<HealthPayload | null>(null);
  const [draft, setDraft] = useState<SettingsMap>({});
  const [smtpPassword, setSmtpPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const validTab = (t: string): BasicTab =>
    TABS.some((x) => x.id === t) ? (t as BasicTab) : "general";
  const [tab, setTabState] = useState<BasicTab>(() => validTab(initialTab));
  useEffect(() => { setTabState(validTab(initialTab)); }, [initialTab]);

  useEffect(() => {
    adminApi.getSettings().then(({ settings: s }) => {
      setSettings(s);
      setDraft({ ...s });
    }).catch((e: Error) => toast(e.message, "error"));
    healthApi.getHealth().then(setHealth).catch(() => {});
  }, []);

  const patch = (p: Partial<Record<string, string | boolean>>) =>
    setDraft((d) => {
      const next = { ...d };
      for (const [k, v] of Object.entries(p)) next[k] = String(v);
      return next;
    });

  const dirty = useMemo(() => {
    if (!settings) return false;
    return Object.keys(draft).some((k) => (draft[k] ?? "") !== (settings[k] ?? "")) || smtpPassword !== "";
  }, [settings, draft, smtpPassword]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!settings || !dirty) return;
    setBusy(true);
    try {
      const body: Record<string, unknown> = {};
      for (const k of Object.keys(draft)) {
        if ((draft[k] ?? "") !== (settings[k] ?? "")) {
          // Typed wire format — numbers as numbers, booleans as booleans.
          if (k === "max_versions_per_file" || k === "trash_retention_days") body[k] = Number(draft[k]);
          else if (BOOL_SETTING_KEYS.has(k)) body[k] = draft[k] === "true";
          else body[k] = draft[k];
        }
      }
      if (smtpPassword !== "") body.smtp_password = smtpPassword;
      const { settings: s } = await adminApi.updateSettings(body);
      setSettings(s);
      setDraft({ ...s });
      setSmtpPassword("");
      toast("Settings saved");
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Save failed", "error");
    } finally {
      setBusy(false);
    }
  }

  if (!settings) {
    return <p className="text-[13.5px] text-secondary animate-pulse">Loading settings…</p>;
  }

  return (
    <form onSubmit={onSubmit} className="w-full space-y-5" data-basic-settings="true">
      {/* Segmented tab bar — the calm entry point into Basic settings.
          On phones it becomes a clean horizontally scrollable strip so the
          4 tabs never overflow the 375px page. */}
      <div
        data-basic-tab-bar="true"
        role="tablist"
        aria-label="Basic settings sections"
        className="flex items-center gap-1 max-w-full overflow-x-auto rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] p-1 sm:w-fit"
      >
        {TABS.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            data-basic-tab={t.id}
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

      {tab === "general" && <GeneralTab draft={draft} health={health} onPatch={patch} />}
      {tab === "storage" && <StorageSpeedTab draft={draft} health={health} onPatch={patch} />}
      {tab === "encryption" && <EncryptionCard />}
      {tab === "email" && (
        <SmtpCard
          settings={draft}
          onPatch={patch}
          smtpPassword={smtpPassword}
          onSmtpPassword={setSmtpPassword}
          smtpPasswordSet={settings.smtp_password_set === "true"}
        />
      )}

      {tab !== "encryption" && (
        <div
          data-basic-action-bar="true"
          className="flex items-center gap-3 rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-[var(--card-shadow)] px-4 py-3"
        >
          <Button type="submit" busy={busy} disabled={!dirty}>
            Save Changes
          </Button>
          {!dirty && (
            <span className="text-[13.5px] font-medium text-[var(--text-secondary)]">
              No unsaved changes
            </span>
          )}
        </div>
      )}
    </form>
  );
}
