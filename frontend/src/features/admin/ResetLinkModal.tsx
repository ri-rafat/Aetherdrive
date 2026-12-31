// Admin 1-time reset link modal (Phase 8C-2): shows the copyable SPA URL
// (/reset/{token}) plus its 15-minute expiry. The admin never sees the new
// password; the link is single-use and the server revokes existing sessions.
import { useState } from "react";
import { Check, Copy, ShieldAlert } from "lucide-react";
import Modal from "../../components/Modal";
import { Button } from "../../components/controls";
import type { User } from "../../api/types";
import { formatDateTime } from "../../lib/format";

interface ResetLinkModalProps {
  user: User;
  url: string;
  expiresAt: string;
  onClose: () => void;
}

export default function ResetLinkModal({ user, url, expiresAt, onClose }: ResetLinkModalProps) {
  const [copied, setCopied] = useState(false);

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      const el = document.getElementById("reset-link-url") as HTMLInputElement | null;
      el?.select();
    }
  }

  return (
    <Modal
      title={`1-time reset link — ${user.username}`}
      subtitle="Send this link to the user through a trusted channel. It works once."
      onClose={onClose}
      footer={
        <Button type="button" variant="secondary" onClick={onClose}>
          Done
        </Button>
      }
    >
      <div className="space-y-3.5" data-reset-link-modal="true">
        <div className="flex items-center gap-2">
          <input
            id="reset-link-url"
            readOnly
            value={url}
            onFocus={(e) => e.currentTarget.select()}
            className="flex-1 min-w-0 h-9 px-3 rounded-lg hairline bg-input text-[12.5px] text-primary tnum"
          />
          <button
            type="button"
            onClick={() => void copy()}
            className="micro ad-press inline-flex items-center gap-1.5 h-9 px-3.5 rounded-lg bg-accent text-[var(--accent-fg)] text-[12.5px] font-semibold hover:opacity-90 shrink-0"
          >
            {copied ? <Check size={14} strokeWidth={2.2} /> : <Copy size={14} strokeWidth={2} />}
            {copied ? "Copied" : "Copy link"}
          </button>
        </div>
        <p className="flex items-start gap-2 text-[12.5px] text-secondary leading-relaxed">
          <ShieldAlert size={14} strokeWidth={2} className="text-warning shrink-0 mt-0.5" />
          <span>
            Expires {formatDateTime(expiresAt)}. The user sets their own new password; all of their
            active sessions are signed out after the reset.
          </span>
        </p>
      </div>
    </Modal>
  );
}
