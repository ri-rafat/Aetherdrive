// SMTP email server card (Phase 4B): enable toggle, host/port/encryption,
// from address/name, auth credentials, and a real Test Email action backed
// by POST /admin/smtp/test (10s dial timeout, exact error surfaced).
import { useState } from "react";
import { Mail, Send } from "lucide-react";
import * as adminApi from "../../api/admin";
import { ApiError } from "../../api/client";
import type { SettingsMap } from "../../api/types";
import { Button, PasswordInput, Select, TextInput, Toggle } from "../../components/controls";
import { SettingsSection, SettingRow } from "../../components/SettingsLayout";
import { toast } from "../../components/Toast";

interface Props {
  settings: SettingsMap;
  onPatch: (patch: Partial<Record<string, string | boolean>>) => void;
  smtpPassword: string;
  onSmtpPassword: (v: string) => void;
  smtpPasswordSet: boolean;
}

export default function SmtpCard({ settings, onPatch, smtpPassword, onSmtpPassword, smtpPasswordSet }: Props) {
  const [toEmail, setToEmail] = useState("");
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<{ ok: boolean; message: string } | null>(null);

  const enabled = settings.smtp_enabled === "true";

  const runTest = async () => {
    if (!toEmail.trim()) {
      setTestResult({ ok: false, message: "Enter a recipient email address first." });
      return;
    }
    setTesting(true);
    setTestResult(null);
    try {
      await adminApi.testSMTP(toEmail.trim());
      setTestResult({ ok: true, message: `Test email accepted by the server for delivery to ${toEmail.trim()}.` });
      toast("SMTP test sent");
    } catch (e) {
      setTestResult({ ok: false, message: e instanceof ApiError ? e.message : "SMTP test failed" });
    } finally {
      setTesting(false);
    }
  };

  return (
    <SettingsSection
      title="SMTP email server"
      description="Deliver account and system mail through your own provider. Pure Go net/smtp — no external dependencies."
    >
      <SettingRow title="Enable SMTP" description="When off, the instance does not attempt any outbound mail.">
        <Toggle
          checked={enabled}
          onChange={(v) => onPatch({ smtp_enabled: v })}
          label="Enable SMTP"
        />
      </SettingRow>

      {enabled && (
        <>
          <SettingRow title="SMTP host & port" description="Provider server hostname and TCP port (usually 587 or 465).">
            <div className="flex items-center gap-2">
              <TextInput
                aria-label="SMTP host"
                value={settings.smtp_host ?? ""}
                onChange={(e) => onPatch({ smtp_host: e.target.value })}
                placeholder="smtp.example.com"
                className="flex-1"
              />
              <TextInput
                aria-label="SMTP port"
                type="number"
                min={1}
                max={65535}
                value={settings.smtp_port ?? "587"}
                onChange={(e) => onPatch({ smtp_port: String(Number(e.target.value) || 0) })}
                className="w-24 tnum"
              />
            </div>
          </SettingRow>

          <SettingRow title="Encryption" description="STARTTLS upgrades a plain connection; TLS (implicit) expects port 465.">
            <Select
              aria-label="SMTP encryption"
              value={settings.smtp_encryption ?? "starttls"}
              onChange={(e) => onPatch({ smtp_encryption: e.target.value })}
              className="w-44"
            >
              <option value="starttls">STARTTLS (587)</option>
              <option value="tls">Implicit TLS (465)</option>
              <option value="none">None (local relay)</option>
            </Select>
          </SettingRow>

          <SettingRow title="From address & name" description="Envelope sender shown to recipients.">
            <div className="flex items-center gap-2">
              <TextInput
                aria-label="SMTP from address"
                value={settings.smtp_from_address ?? ""}
                onChange={(e) => onPatch({ smtp_from_address: e.target.value })}
                placeholder="noreply@yourdomain.com"
                className="flex-1"
              />
              <TextInput
                aria-label="SMTP from name"
                value={settings.smtp_from_name ?? ""}
                onChange={(e) => onPatch({ smtp_from_name: e.target.value })}
                placeholder="AetherDrive"
                className="w-44"
              />
            </div>
          </SettingRow>

          <SettingRow title="Authentication" description="Credentials your provider requires. The password is stored server-side and never echoed back.">
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <TextInput
                  aria-label="SMTP username"
                  value={settings.smtp_username ?? ""}
                  onChange={(e) => onPatch({ smtp_username: e.target.value })}
                  placeholder="username"
                  autoComplete="off"
                  className="flex-1"
                />
                <PasswordInput
                  aria-label="SMTP password"
                  value={smtpPassword}
                  onChange={(e) => onSmtpPassword(e.target.value)}
                  placeholder={smtpPasswordSet ? "•••••••• (saved)" : "app password"}
                  autoComplete="new-password"
                  className="flex-1"
                />
              </div>
              <div className="flex items-center gap-2.5">
                <Toggle
                  checked={settings.smtp_auth_required === "true"}
                  onChange={(v) => onPatch({ smtp_auth_required: v })}
                  label="SMTP auth required"
                />
                <span className="text-[12.5px] text-secondary">Require SMTP AUTH login</span>
                {smtpPasswordSet && (
                  <span className="text-[11px] font-semibold uppercase tracking-wider rounded-full bg-success/15 text-success px-2 py-0.5">
                    password saved
                  </span>
                )}
              </div>
            </div>
          </SettingRow>

          <SettingRow title="Send test email" description="Attempts a real dial, handshake, and send with the saved configuration (10s timeout).">
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <TextInput
                  aria-label="Test email recipient"
                  type="email"
                  value={toEmail}
                  onChange={(e) => setToEmail(e.target.value)}
                  placeholder="recipient@example.com"
                  className="flex-1"
                />
                <Button type="button" busy={testing} onClick={() => void runTest()} data-smtp-test="true">
                  <Send size={14} strokeWidth={1.75} />
                  Test Email
                </Button>
              </div>
              {testResult && (
                <p
                  data-smtp-test-result="true"
                  className={`flex items-start gap-1.5 text-[12.5px] leading-relaxed ${
                    testResult.ok ? "text-success" : "text-danger"
                  }`}
                >
                  <Mail size={13} strokeWidth={1.75} className="shrink-0 mt-0.5" />
                  {testResult.message}
                </p>
              )}
            </div>
          </SettingRow>
        </>
      )}
    </SettingsSection>
  );
}
