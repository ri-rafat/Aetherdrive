// Phase 5B: Files & Sync Settings modal — the destination of the sidebar's
// "Files settings" button. Shows the live WebDAV sync endpoint with a
// 1-click Copy URL, quick per-platform connection instructions, and a
// versioning summary. Pure presentation + clipboard; no new API surface.
import { useState } from "react";
import { Check, Copy, Monitor, Smartphone, Terminal } from "lucide-react";
import Modal from "../../components/Modal";
import { Button } from "../../components/controls";
import { toast } from "../../components/Toast";

type Platform = "windows" | "macos" | "linux" | "mobile";

const PLATFORMS: { id: Platform; label: string; icon: typeof Monitor; steps: string[] }[] = [
  {
    id: "windows",
    label: "Windows Explorer",
    icon: Monitor,
    steps: [
      "Open File Explorer → right-click 'Quick access' → Map network drive.",
      "Folder: the WebDAV URL below (e.g. \\\\server@SSL\\DavWWWRoot is not needed — paste the https URL directly).",
      "Enter your AetherDrive username + password when prompted.",
      "Tick 'Reconnect at sign-in' and finish — the drive appears under This PC.",
    ],
  },
  {
    id: "macos",
    label: "macOS Finder",
    icon: Monitor,
    steps: [
      "Finder menu → Go → Connect to Server… (⌘K).",
      "Paste the WebDAV URL below and click Connect.",
      "Choose Registered User, enter your username + password.",
      "The volume mounts on the desktop and in the Finder sidebar.",
    ],
  },
  {
    id: "linux",
    label: "Linux",
    icon: Terminal,
    steps: [
      "Install davfs2 (or any WebDAV client): sudo apt install davfs2.",
      "sudo mount -t davfs <WEBDAV_URL> /mnt/ad",
      "Or add the URL to /etc/fstab with the _netdev,user options.",
      "GNOME Files (Nautilus) also mounts it via Other Locations → Connect to Server.",
    ],
  },
  {
    id: "mobile",
    label: "Mobile App",
    icon: Smartphone,
    steps: [
      "Any WebDAV file manager works (e.g. Solid Explorer, FE File Explorer, CX File Explorer).",
      "Add a new WebDAV server with the URL below.",
      "Sign in with your AetherDrive username + password.",
      "Browse, upload, and download — changes sync both ways.",
    ],
  },
];

export default function FilesSyncModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [platform, setPlatform] = useState<Platform>("windows");
  const [copied, setCopied] = useState(false);
  const endpoint = `${window.location.origin}/webdav/`;
  const active = PLATFORMS.find((p) => p.id === platform) ?? PLATFORMS[0];

  async function copyUrl() {
    try {
      await navigator.clipboard.writeText(endpoint);
      setCopied(true);
      toast("WebDAV URL copied");
      setTimeout(() => setCopied(false), 1600);
    } catch {
      toast("Clipboard blocked — copy the URL manually", "error");
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      wide
      title="Files & Sync Settings"
      subtitle="Connect desktop and mobile sync clients over native WebDAV."
      footer={
        <Button type="button" variant="secondary" onClick={onClose}>
          Close
        </Button>
      }
    >
      <div data-files-sync-modal="true" className="space-y-4">
        {/* WebDAV endpoint */}
        <section>
          <p className="text-[12px] font-semibold uppercase tracking-[0.12em] text-tertiary mb-1.5">
            WebDAV sync endpoint
          </p>
          <div className="flex items-center gap-2 rounded-lg bg-[var(--canvas-bg)] px-3 py-2.5">
            <code data-webdav-url="true" className="flex-1 min-w-0 truncate text-[12.5px] text-primary tnum">
              {endpoint}
            </code>
            <button
              onClick={() => void copyUrl()}
              aria-label="Copy WebDAV URL"
              className="micro shrink-0 inline-flex items-center gap-1.5 h-7 px-2.5 rounded-md hairline bg-surface text-[11.5px] font-medium text-primary hover:bg-white/5"
            >
              {copied ? <Check size={12} strokeWidth={2} /> : <Copy size={12} strokeWidth={1.8} />}
              {copied ? "Copied" : "Copy URL"}
            </button>
          </div>
          <p className="text-[12px] text-secondary mt-1.5">
            Sign in with your AetherDrive <strong>username</strong> (or email) and password.
          </p>
        </section>

        {/* Platform tabs */}
        <section>
          <div className="flex flex-wrap items-center gap-1.5 mb-2" role="tablist" aria-label="Platform guide">
            {PLATFORMS.map((p) => (
              <button
                key={p.id}
                role="tab"
                aria-selected={platform === p.id}
                data-sync-platform={p.id}
                onClick={() => setPlatform(p.id)}
                className={`micro inline-flex items-center gap-1.5 h-7 px-2.5 rounded-lg text-[11.5px] font-medium ${
                  platform === p.id
                    ? "text-primary bg-white/[0.07]"
                    : "text-tertiary hover:text-primary"
                }`}
              >
                <p.icon size={12} strokeWidth={1.8} /> {p.label}
              </button>
            ))}
          </div>
          <ol className="space-y-1.5 rounded-lg border border-subtle/60 px-3.5 py-3">
            {active.steps.map((s, i) => (
              <li key={i} className="text-[12.5px] text-secondary leading-relaxed flex gap-2">
                <span className="text-tertiary tnum shrink-0">{i + 1}.</span>
                <span>{s.replaceAll("<WEBDAV_URL>", endpoint)}</span>
              </li>
            ))}
          </ol>
        </section>

        {/* Versioning summary */}
        <section className="rounded-lg bg-[var(--accent-soft,rgba(20,184,166,0.10))] px-3.5 py-2.5">
          <p className="text-[12.5px] text-primary leading-relaxed">
            <strong>File versioning is on.</strong> Files overwritten through WebDAV or the web
            app keep their previous versions — restore or download any of them from the
            file's <strong>Details → Versions</strong> tab. Retention is managed by the
            administrator under Administration → Basic settings.
          </p>
        </section>
      </div>
    </Modal>
  );
}