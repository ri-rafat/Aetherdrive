// SharePeopleTab — internal "People & Groups" sharing panel of the
// ShareModal: live recipient autocomplete (users + groups) with a
// Can view / Can edit switch, plus one-click revoke of existing grants.
import { useEffect, useState } from "react";
import { Trash2, Users } from "lucide-react";
import { TextInput, Toggle, Badge } from "../../components/controls";
import * as sharesApi from "../../api/shares";
import type { Share } from "../../api/types";

export interface RecipientRow {
  id: string;
  kind: "user" | "group";
  username?: string;
  display_name?: string;
  name?: string;
}

interface SharePeopleTabProps {
  shares: Share[]; // internal (user/group) shares of this file
  busy: boolean;
  onShare: (target: RecipientRow) => Promise<void>;
  onRevoke: (id: string) => Promise<void>;
}

export default function SharePeopleTab({ shares, busy, onShare, onRevoke }: SharePeopleTabProps) {
  const [query, setQuery] = useState("");
  const [recipients, setRecipients] = useState<RecipientRow[]>([]);
  const [perm, setPerm] = useState<"view" | "edit">("view");

  useEffect(() => {
    const t = setTimeout(async () => {
      try {
        const data = await sharesApi.getRecipients(query);
        const users: RecipientRow[] = data.users.map((u) => ({ ...u, kind: "user" as const }));
        const groups: RecipientRow[] = data.groups.map((g) => ({ ...g, kind: "group" as const }));
        setRecipients([...users, ...groups]);
      } catch {
        /* keep last results */
      }
    }, 160);
    return () => clearTimeout(t);
  }, [query]);

  return (
    <div className="space-y-4" data-share-tab-people="true">
      {shares.map((sh) => (
        <div key={sh.id} className="rounded-xl border border-subtle bg-canvas/40 px-4 py-3 flex items-center gap-3">
          <div className="min-w-0 flex-1">
            <p className="text-[13px] font-medium text-primary truncate flex items-center gap-2">
              {sh.share_type === "group" ? "Group" : "Person"} · {sh.target_name || "—"}
              {!sh.is_active && <Badge tone="neutral">Off</Badge>}
            </p>
            <p className="text-[12px] text-tertiary mt-0.5">{sh.permission === "edit" ? "Can edit" : "Can view"}</p>
          </div>
          <button
            onClick={() => void onRevoke(sh.id)}
            aria-label="Revoke access"
            className="micro w-8 h-8 grid place-items-center rounded-lg text-danger hover:bg-danger/10 shrink-0"
          >
            <Trash2 size={14} />
          </button>
        </div>
      ))}

      <div className="rounded-xl border border-subtle bg-canvas/40 px-4 py-4 space-y-3">
        <p className="text-[12px] font-semibold uppercase tracking-[0.1em] text-tertiary">
          Share with people or groups
        </p>
        <div className="flex items-center gap-2">
          <TextInput
            aria-label="Search people"
            placeholder="Search users or groups…"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            className="!h-9 text-[13px]"
          />
          <Toggle checked={perm === "edit"} onChange={(v) => setPerm(v ? "edit" : "view")} label="Can edit" />
          <span className="text-[12px] text-secondary shrink-0">{perm === "edit" ? "Can edit" : "Can view"}</span>
        </div>
        <div className="max-h-44 overflow-y-auto space-y-1" data-recipient-list="true">
          {recipients.length === 0 && (
            <p className="text-[12.5px] text-tertiary py-2">
              {query ? "No matches." : "Type a name to search people and groups."}
            </p>
          )}
          {recipients.map((r) => (
            <button
              key={r.kind + r.id}
              onClick={() => void onShare(r)}
              disabled={busy}
              className="micro w-full flex items-center gap-2.5 px-3 py-2 rounded-lg text-left text-[13px] text-secondary hover:text-primary hover:bg-white/5 disabled:opacity-50"
            >
              <Users size={14} className="text-tertiary shrink-0" />
              <span className="truncate flex-1">
                {(r.display_name || r.name) as string} · {r.kind === "group" ? "group" : "@" + r.username}
              </span>
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}