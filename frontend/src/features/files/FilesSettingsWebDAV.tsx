// FilesSettingsWebDAV (Phase 5C) — the "WebDAV & Drive" panel: live WebDAV
// URL with 1-click Copy, per-OS connect tabs, and the easy direct Windows
// Network Drive setup (Explorer path, UNC form, net use command, and a
// client-side generated .bat mapper). Zero backend surface — pure UI.
import { useMemo, useState } from "react";
import { Check, Copy, Download, Monitor, Smartphone, Terminal } from "lucide-react";
import { toast } from "../../components/Toast";
import { useAuth } from "../../stores/auth";

type OsTab = "windows" | "macos" | "linux" | "mobile";

const OS_TABS: { id: OsTab; label: string; icon: React.ElementType }[] = [
  { id: "windows", label: "Windows (Network Drive)", icon: Monitor },
  { id: "macos", label: "macOS Finder", icon: Monitor },
  { id: "linux", label: "Linux", icon: Terminal },
  { id: "mobile", label: "Mobile Apps", icon: Smartphone },
];

function CopyRow({ label, value, copyKey }: { label: string; value: string; copyKey: string }) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      toast(`${label} copied`);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      toast("Clipboard blocked — copy manually", "error");
    }
  };
  return (
    <div className="rounded-lg border border-[var(--border-subtle)] bg-[var(--canvas-surface)] px-3 py-2.5">
      <p className="text-[11.5px] font-semibold uppercase tracking-[0.08em] text-tertiary mb-1">{label}</p>
      <div className="flex items-center gap-2">
        <code data-webdav-copy={copyKey} className="flex-1 min-w-0 truncate text-[12.5px] text-primary tnum select-all">{value}</code>
        <button
          onClick={() => void copy()}
          aria-label={`Copy ${label}`}
          className="micro shrink-0 inline-flex items-center gap-1.5 h-7 px-2.5 rounded-md hairline bg-surface text-[11.5px] font-medium text-primary hover:bg-white/5"
        >
          {copied ? <Check size={12} strokeWidth={2} /> : <Copy size={12} strokeWidth={1.8} />}
          {copied ? "Copied" : "Copy"}
        </button>
      </div>
    </div>
  );
}

const STEPS: Record<Exclude<OsTab, "windows">, string[]> = {
  macos: [
    "Finder menu → Go → Connect to Server… (⌘K).",
    "Paste the WebDAV URL above and click Connect.",
    "Choose Registered User, enter your username + password.",
    "The volume mounts on the desktop and in the Finder sidebar.",
  ],
  linux: [
    "Install davfs2 (or any WebDAV client): sudo apt install davfs2.",
    "sudo mount -t davfs <WEBDAV_URL> /mnt/ad",
    "Or add the URL to /etc/fstab with the _netdev,user options.",
    "GNOME Files (Nautilus) also mounts it via Other Locations → Connect to Server.",
  ],
  mobile: [
    "Any WebDAV file manager works (Solid Explorer, FE File Explorer, CX Files…).",
    "Add a new WebDAV server with the URL above.",
    "Sign in with your AetherDrive username + password.",
    "Browse, upload, and download — changes sync both ways.",
  ],
};

export default function FilesSettingsWebDAV() {
  const { user } = useAuth();
  const [os, setOs] = useState<OsTab>("windows");

  const info = useMemo(() => {
    const origin = window.location.origin;
    const host = window.location.hostname;
    const port = window.location.port ? `:${window.location.port}` : "";
    const url = `${origin}/webdav/`;
    const unc = port
      ? `\\\\${host}@${port.replace(":", "")}\\DavWWWRoot\\webdav`
      : `\\\\${host}\\DavWWWRoot\\webdav`;
    const uname = user?.username ?? "your-username";
    const netUse = `net use Z: "${url}" /user:${uname} * /persistent:yes`;
    return { url, unc, netUse, uname };
  }, [user?.username]);

  const downloadBat = () => {
    const bat = [
      "@echo off",
      "rem AetherDrive — map your Files workspace as network drive Z:",
      `rem ${info.url}`,
      `net use Z: "${info.url}" /user:${info.uname} * /persistent:yes`,
      "if %errorlevel% neq 0 (",
      "  echo.",
      "  echo Map failed. On plain HTTP, Windows WebClient requires",
      "  echo HTTPS or the server registry BasicAuthLevel=2 for LAN use.",
      ")",
      "pause",
      "",
    ].join("\r\n");
    const blob = new Blob([bat], { type: "application/octet-stream" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "aetherdrive-connect.bat";
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    toast("aetherdrive-connect.bat downloaded");
  };

  return (
    <div className="space-y-6" data-files-settings-webdav="true">
      <section>
        <div className="mb-3">
          <h3 className="text-[15px] font-semibold text-[var(--text-primary)]">WebDAV URL</h3>
          <p className="text-[13px] text-[var(--text-secondary)] mt-0.5">
            Every native client connects here with your AetherDrive username + password.
          </p>
          <p data-webdav-2fa-tip="true" className="text-[12.5px] text-[var(--text-secondary)] mt-1.5">
            Using 2FA? Create a dedicated App Password under Security &amp; sessions.
          </p>
        </div>
        <div data-webdav-url="true">
          <CopyRow label="WebDAV URL" value={info.url} copyKey="url" />
        </div>
      </section>

      <section>
        <div className="mb-3">
          <h3 className="text-[15px] font-semibold text-[var(--text-primary)]">Connect your device</h3>
          <p className="text-[13px] text-[var(--text-secondary)] mt-0.5">Pick your operating system for exact steps.</p>
        </div>
        <div className="flex flex-wrap items-center gap-1.5 mb-3" role="tablist" aria-label="Operating system">
          {OS_TABS.map((t) => (
            <button
              key={t.id}
              role="tab"
              aria-selected={os === t.id}
              data-webdav-os={t.id}
              onClick={() => setOs(t.id)}
              className={`micro inline-flex items-center gap-1.5 h-8 px-3 rounded-lg text-[12.5px] font-medium ${
                os === t.id ? "text-accent bg-accent/12" : "text-tertiary hover:text-primary"
              }`}
            >
              <t.icon size={13} strokeWidth={1.8} /> {t.label}
            </button>
          ))}
        </div>

        {os === "windows" ? (
          <div className="space-y-3">
            <CopyRow label="Windows Explorer network folder path" value={info.url} copyKey="explorer" />
            <CopyRow label="UNC (WebClient) form" value={info.unc} copyKey="unc" />
            <CopyRow label="PowerShell / CMD mount command" value={info.netUse} copyKey="netuse" />
            <button
              onClick={downloadBat}
              data-webdav-bat="true"
              className="micro inline-flex items-center gap-2 h-9 px-4 rounded-lg bg-accent text-[var(--accent-fg)] text-[13px] font-semibold hover:opacity-90"
            >
              <Download size={14} strokeWidth={1.9} />
              Download Windows Connect (.bat)
            </button>
            <p className="text-[12px] text-secondary leading-relaxed">
              The .bat maps drive <strong>Z:</strong> in Windows Explorer and prompts for your
              password safely. Note: Windows WebClient requires HTTPS — or{" "}
              <code className="text-[11.5px]">BasicAuthLevel=2</code> in the registry — for plain
              HTTP on a LAN.
            </p>
            <ol className="rounded-lg border border-[var(--border-subtle)] px-3.5 py-3 space-y-1.5">
              {[
                "Open File Explorer → This PC.",
                "Click “Map network drive” and paste the URL above as the folder.",
                "Tick “Connect using different credentials”, then sign in with your AetherDrive username + password.",
              ].map((s, i) => (
                <li key={i} className="text-[12.5px] text-secondary leading-relaxed flex gap-2">
                  <span className="text-tertiary tnum shrink-0">{i + 1}.</span>
                  <span>{s}</span>
                </li>
              ))}
            </ol>
          </div>
        ) : (
          <ol className="rounded-lg border border-[var(--border-subtle)] px-3.5 py-3 space-y-1.5">
            {STEPS[os].map((s, i) => (
              <li key={i} className="text-[12.5px] text-secondary leading-relaxed flex gap-2">
                <span className="text-tertiary tnum shrink-0">{i + 1}.</span>
                <span>{s.replaceAll("<WEBDAV_URL>", info.url)}</span>
              </li>
            ))}
          </ol>
        )}
      </section>
    </div>
  );
}