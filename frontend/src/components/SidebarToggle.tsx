// SidebarToggle (Phase 6B) — the ONE crisp PanelLeft hide/show button that
// lives in the unified top header (AppHeader) on BOTH Files and Settings,
// aligned right above the sidebar seam. Pure white 1.75px stroke on the
// brand header shade with a subtle hover fill; drives the desktop collapse
// and the mobile slide-over drawer identically.
import { PanelLeftIcon } from "./HeaderIcons";

interface SidebarToggleProps {
  collapsed: boolean;
  onToggle: () => void;
}

export default function SidebarToggle({ collapsed, onToggle }: SidebarToggleProps) {
  const label = collapsed ? "Show sidebar" : "Hide sidebar";
  return (
    <button
      type="button"
      onClick={onToggle}
      aria-label={label}
      title={label}
      aria-pressed={!collapsed}
      data-panelleft-toggle="true"
      data-panelleft-in-header="true"
      className="micro h-8 w-8 shrink-0 grid place-items-center rounded-lg text-white hover:bg-white/15 transition-colors"
    >
      <PanelLeftIcon size={18} className="w-[18px] h-[18px]" />
    </button>
  );
}
