// Live password requirement checklist driven by GET /auth/status policy.
// Shared by the Register page and Personal > Security & sessions so both
// render exactly the rules the server will enforce.
import { Check, Circle } from "lucide-react";
import type { PublicPolicy } from "../api/types";

export interface RequirementCheck {
  label: string;
  ok: boolean;
}

export function passwordChecks(policy: PublicPolicy | undefined, password: string): RequirementCheck[] {
  const checks: RequirementCheck[] = [];
  if (!policy) return checks;
  const min = policy.password_min_len || 8;
  checks.push({ label: `At least ${min} characters`, ok: password.length >= min });
  if (policy.password_require_upper) {
    checks.push({ label: "One uppercase letter", ok: /[A-Z]/.test(password) });
  }
  if (policy.password_require_lower) {
    checks.push({ label: "One lowercase letter", ok: /[a-z]/.test(password) });
  }
  if (policy.password_require_number) {
    checks.push({ label: "One number", ok: /[0-9]/.test(password) });
  }
  if (policy.password_require_special) {
    checks.push({ label: "One special character", ok: /[^A-Za-z0-9\s]/.test(password) });
  }
  return checks;
}

/** First failing requirement message, or null when the password complies. */
export function firstPasswordError(policy: PublicPolicy | undefined, password: string): string | null {
  const failed = passwordChecks(policy, password).find((c) => !c.ok);
  return failed ? `Password needs: ${failed.label.toLowerCase()}.` : null;
}

export default function PasswordRequirements({
  policy,
  password,
  username,
}: {
  policy?: PublicPolicy;
  password: string;
  username?: string;
}) {
  if (!policy) return null;
  const checks = passwordChecks(policy, password);
  const userChecks: RequirementCheck[] = [];
  if (username !== undefined) {
    const min = policy.username_min_len || 3;
    const max = policy.username_max_len || 32;
    userChecks.push({
      label: `Username is ${min}-${max} characters`,
      ok: username.length >= min && username.length <= max,
    });
    userChecks.push({
      label: "Lowercase letters, digits, . _ - only",
      ok: /^[a-z0-9._-]*$/.test(username),
    });
  }
  const all = [...userChecks, ...checks];
  if (all.length === 0) return null;
  return (
    <ul className="space-y-1 pt-1" data-password-requirements="true" aria-label="Password requirements">
      {all.map((c) => (
        <li
          key={c.label}
          className={`flex items-center gap-1.5 text-[12px] ${c.ok ? "text-success" : "text-tertiary"}`}
        >
          {c.ok ? <Check size={13} strokeWidth={2.4} className="shrink-0" /> : <Circle size={11} strokeWidth={2} className="shrink-0" />}
          <span>{c.label}</span>
        </li>
      ))}
    </ul>
  );
}
