// Quota picker for the user modal (Phase 10 redesign): segmented preset
// pills + a unified custom row that only exists when a finite quota is
// selected. Extracted from UserModal.tsx to keep every file within budget.
import { Select, TextInput } from "../../components/controls";

const UNITS = [
  { label: "MB", factor: 1024 ** 2 },
  { label: "GB", factor: 1024 ** 3 },
  { label: "TB", factor: 1024 ** 4 },
  { label: "Unlimited", factor: 0 }, // 0 → quota_bytes = -1
];

const PRESETS: { label: string; value: string; unit: string }[] = [
  { label: "5 GB", value: "5", unit: "GB" },
  { label: "20 GB", value: "20", unit: "GB" },
  { label: "100 GB", value: "100", unit: "GB" },
  { label: "500 GB", value: "500", unit: "GB" },
  { label: "Unlimited", value: "", unit: "Unlimited" },
];

const CUSTOM_UNITS = UNITS.filter((u) => u.label !== "Unlimited");

/** Best-effort decomposition of bytes into (value, unit) for the selector. */
export function splitQuota(bytes: number): { value: string; unit: string } {
  if (bytes < 0) return { value: "", unit: "Unlimited" };
  for (let i = UNITS.length - 2; i >= 0; i--) {
    const u = UNITS[i];
    if (bytes % u.factor === 0 && bytes >= u.factor) {
      return { value: String(bytes / u.factor), unit: u.label };
    }
  }
  const gb = bytes / 1024 ** 3;
  return { value: String(Math.round(gb * 100) / 100), unit: "GB" };
}

interface Props {
  quotaValue: string;
  quotaUnit: string;
  onValue: (v: string) => void;
  onUnit: (u: string) => void;
}

export default function UserModalQuota({ quotaValue, quotaUnit, onValue, onUnit }: Props) {
  const unlimited = quotaUnit === "Unlimited";

  function pickUnit(next: string) {
    onUnit(next);
    if (next !== "Unlimited" && !quotaValue) onValue("5");
  }

  return (
    <div className="space-y-2.5" data-quota-section="true">
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-[12px] font-semibold text-secondary">Storage Quota</span>
        <span className="text-[12px] text-tertiary">
          {unlimited ? "No limit" : `${quotaValue || "0"} ${quotaUnit}`}
        </span>
      </div>

      <div className="grid grid-cols-3 sm:grid-cols-5 gap-2" data-quota-presets="true">
        {PRESETS.map((p) => {
          const active = p.unit === "Unlimited"
            ? unlimited
            : quotaUnit === p.unit && quotaValue === p.value;
          return (
            <button
              key={p.label}
              type="button"
              data-quota-preset={p.label}
              data-active={active ? "true" : "false"}
              onClick={() => {
                onValue(p.value);
                onUnit(p.unit);
              }}
              className={`micro ad-press h-8 px-2 rounded-lg text-[12.5px] font-medium text-center transition-colors ${
                active
                  ? "bg-[var(--accent)] text-[var(--accent-fg)]"
                  : "bg-[var(--canvas-bg)] text-secondary hover:text-primary border border-[var(--border-subtle)]"
              }`}
            >
              {p.label}
            </button>
          );
        })}
      </div>

      {!unlimited && (
        <div className="flex gap-2" data-quota-custom="true">
          <TextInput
            type="number"
            min={0}
            step="any"
            value={quotaValue}
            onChange={(e) => onValue(e.target.value)}
            placeholder="5"
            aria-label="Custom quota amount"
            className="flex-1 min-w-0"
          />
          <Select
            value={quotaUnit}
            onChange={(e) => pickUnit(e.target.value)}
            aria-label="Quota unit"
            className="!w-24 shrink-0"
          >
            {CUSTOM_UNITS.map((u) => (
              <option key={u.label} value={u.label}>
                {u.label}
              </option>
            ))}
          </Select>
        </div>
      )}
    </div>
  );
}
