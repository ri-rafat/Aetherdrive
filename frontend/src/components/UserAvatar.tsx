// Reusable user avatar (Phase 4B): renders the uploaded photo when present
// (crisp object-cover circle) and falls back to deterministic initials on a
// high-contrast solid tint. One component for header, menus, tables, chips.
import { useEffect, useState } from "react";
import { avatarTone } from "./controls";

export interface AvatarSource {
  display_name?: string;
  username?: string;
  avatar_url?: string;
  has_avatar?: boolean;
}

interface UserAvatarProps {
  user: AvatarSource;
  size?: number;
  /** Extra classes for the wrapper (ring, border, etc.). */
  className?: string;
  /** When true, the initials fallback uses a solid high-contrast fill. */
  solid?: boolean;
}

function initialsOf(user: AvatarSource): string {
  const name = (user.display_name || user.username || "?").trim();
  const letters = name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase())
    .join("");
  return letters || "?";
}

export default function UserAvatar({ user, size = 28, className = "", solid = false }: UserAvatarProps) {
  const url = user.has_avatar && user.avatar_url ? user.avatar_url : "";
  const [broken, setBroken] = useState(false);

  useEffect(() => {
    setBroken(false);
  }, [url]);

  const base = `shrink-0 select-none rounded-full overflow-hidden ${className}`;
  const style = { width: size, height: size };

  if (url && !broken) {
    return (
      <img
        src={url}
        alt={user.display_name || user.username || "user avatar"}
        width={size}
        height={size}
        onError={() => setBroken(true)}
        className={`${base} object-cover`}
        style={style}
        data-user-avatar="photo"
      />
    );
  }

  const name = user.display_name || user.username || "?";
  const tone = avatarTone(name);
  return (
    <span
      className={`${base} grid place-items-center font-semibold`}
      style={{
        ...style,
        fontSize: size * 0.38,
        background: solid ? "var(--accent, #0F766E)" : tone.bg,
        color: solid ? "var(--accent-fg, #fff)" : tone.fg,
        border: solid ? "1px solid rgba(255,255,255,0.22)" : undefined,
      }}
      data-user-avatar="initials"
    >
      {initialsOf(user)}
    </span>
  );
}
