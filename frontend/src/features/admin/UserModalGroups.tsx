// Group membership picker for the user modal (Phase 10): wrapped toggle
// pills with a check affordance inside a subtle bordered surface.
import { Check } from "lucide-react";
import type { GroupRow } from "../../api/types";

interface Props {
  groups: GroupRow[];
  selected: string[];
  onToggle: (id: string) => void;
}

export default function UserModalGroups({ groups, selected, onToggle }: Props) {
  return (
    <div className="space-y-2">
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-[12px] font-semibold text-secondary">Groups</span>
        <span className="text-[12px] text-tertiary">Membership applies immediately.</span>
      </div>
      <div
        className="p-3 rounded-xl bg-[var(--canvas-bg)]/50 border border-[var(--border-subtle)] flex flex-wrap gap-2"
        data-modal-groups="true"
      >
        {groups.map((g) => {
          const checked = selected.includes(g.id);
          return (
            <button
              key={g.id}
              type="button"
              onClick={() => onToggle(g.id)}
              aria-pressed={checked}
              aria-label={`Group ${g.name}`}
              className={`micro ad-press inline-flex items-center gap-1.5 px-3 h-8 rounded-lg text-[12.5px] font-medium border transition-colors ${
                checked
                  ? "bg-accent/15 text-accent border-accent/40"
                  : "bg-[var(--canvas-surface)] text-secondary border-[var(--border-subtle)] hover:text-primary"
              }`}
            >
              {checked && <Check size={13} strokeWidth={2.25} />}
              {g.name}
            </button>
          );
        })}
      </div>
    </div>
  );
}
