// Dedicated mobile drawer header (Phase 10B): keeps the mobile slide-over
// legible and gives the search input / nav a clean top anchor so nothing
// collides with the page header.
import { X } from "lucide-react";
import BrandLogo from "./BrandLogo";

interface MobileDrawerHeaderProps {
  title: string;
  onClose: () => void;
}

export default function MobileDrawerHeader({ title, onClose }: MobileDrawerHeaderProps) {
  return (
    <div
      data-mobile-drawer-header="true"
      className="md:hidden h-12 px-4 border-b border-[var(--border-subtle)] flex items-center justify-between shrink-0"
    >
      <div className="flex items-center gap-2.5 min-w-0">
        <span className="w-9 h-9 rounded-xl grid place-items-center bg-[var(--shell-hover)] shrink-0">
          <BrandLogo size={22} />
        </span>
        <span className="text-[15px] font-bold tracking-[-0.01em] truncate text-[var(--sidebar-text)]">
          {title}
        </span>
      </div>
      <button
        type="button"
        onClick={onClose}
        aria-label="Close sidebar"
        data-mobile-drawer-close="true"
        className="h-8 w-8 rounded-full grid place-items-center shrink-0 text-[var(--sidebar-text)] hover:bg-[var(--shell-hover)] transition-colors"
      >
        <X size={17} strokeWidth={2.2} />
      </button>
    </div>
  );
}
