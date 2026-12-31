// Top-bar icons (Phase 11C) — genuine designer-authored @heroicons/react
// 24/solid components (Tailwind Labs) for every header glyph, rendered at
// 19px in pure crisp white with a soft shadow. The sidebar toggle uses the
// crisp Lucide PanelLeft (strokeWidth 2, 18px). Tree-shaken at build time.
import type { CSSProperties, ComponentType, SVGProps } from "react";
import {
  BellIcon as SolidBell,
  Cog6ToothIcon,
  FolderIcon,
  MagnifyingGlassIcon,
  MoonIcon as SolidMoon,
  Squares2X2Icon,
  SunIcon as SolidSun,
  UsersIcon as SolidUsers,
} from "@heroicons/react/24/solid";
import { PanelLeft } from "lucide-react";

interface IconProps {
  size?: number;
  className?: string;
  style?: CSSProperties;
}

/** Shared top-bar icon styling: 19px crisp white, soft depth shadow. */
const ICON_CLASS =
  "shrink-0 w-[19px] h-[19px] text-white opacity-95 group-hover:opacity-100 drop-shadow-[0_1px_1px_rgba(0,0,0,0.18)]";

function solidIcon(Icon: ComponentType<SVGProps<SVGSVGElement>>) {
  function HeaderSolid(_props: IconProps) {
    return <Icon aria-hidden="true" className={ICON_CLASS} />;
  }
  HeaderSolid.displayName = "HeaderSolidIcon";
  return HeaderSolid;
}

/** Settings cog — official Heroicons Cog6ToothIcon (solid). */
export const SettingsIcon = solidIcon(Cog6ToothIcon);
/** Files section folder — official Heroicons FolderIcon (solid). */
export const HeaderFolder = solidIcon(FolderIcon);
/** App launcher grid — official Heroicons Squares2X2Icon (solid). */
export const GridLauncherIcon = solidIcon(Squares2X2Icon);
/** Mobile search — official Heroicons MagnifyingGlassIcon (solid). */
export const HeaderSearchIcon = solidIcon(MagnifyingGlassIcon);
/** Dark-mode crescent — official Heroicons MoonIcon (solid). */
export const MoonIcon = solidIcon(SolidMoon);
/** Light-mode sun — official Heroicons SunIcon (solid). */
export const SunIcon = solidIcon(SolidSun);
/** Notification bell — official Heroicons BellIcon (solid). */
export const BellIcon = solidIcon(SolidBell);
/** Online users — official Heroicons UsersIcon (solid). */
export const UsersIcon = solidIcon(SolidUsers);

/** Sidebar toggle — crisp Lucide PanelLeft, 2px stroke, 18px. */
export function PanelLeftIcon({ size = 18, className = "", style }: IconProps) {
  return (
    <PanelLeft
      size={size}
      strokeWidth={2}
      aria-hidden="true"
      className={`shrink-0 ${className}`}
      style={style}
    />
  );
}

export const HeaderBell = BellIcon;
export const HeaderMoon = MoonIcon;
export const HeaderSun = SunIcon;
export const HeaderUsers = UsersIcon;
export const HeaderGrid = GridLauncherIcon;
