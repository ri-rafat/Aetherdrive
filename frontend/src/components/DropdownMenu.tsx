// Reusable Portaled Dropdown Menu — renders in document.body with
// position: fixed and z-index: 60 so table/grid overflow containers can
// never clip it. Right-aligns to its trigger, flips upward when there is
// less than menuHeight + 16px space below, clamps inside the viewport, and
// closes on outside mousedown, Escape, scroll, resize, or item click.
import {
  useCallback, useEffect, useLayoutEffect, useRef, useState,
  type ElementType,
} from "react";
import { createPortal } from "react-dom";

export interface MenuItem {
  id: string;
  label: string;
  icon?: ElementType;
  tone?: "default" | "danger" | "success";
  separatorBefore?: boolean;
  onSelect: () => void;
}

interface DropdownMenuProps {
  open: boolean;
  anchorEl: HTMLElement | null;
  onClose: () => void;
  items: MenuItem[];
  label?: string;
  width?: number;
  align?: "right" | "left";
}

/** Trigger state helper: owns open + anchor element for one menu. */
export function useDropdown() {
  const [open, setOpen] = useState(false);
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const triggerRef = useRef<HTMLButtonElement | null>(null);

  const toggle = useCallback(() => {
    if (open) {
      setOpen(false);
    } else {
      setAnchor(triggerRef.current);
      setOpen(true);
    }
  }, [open]);

  const close = useCallback(() => setOpen(false), []);
  return { open, anchor, triggerRef, toggle, close };
}

export default function DropdownMenu({
  open,
  anchorEl,
  onClose,
  items,
  label = "Menu",
  width = 208,
  align = "right",
}: DropdownMenuProps) {
  const menuRef = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState<{ top: number; left: number } | null>(null);
  const itemCount = items.length;

  const place = useCallback(() => {
    if (!anchorEl || !menuRef.current) return;
    const a = anchorEl.getBoundingClientRect();
    const m = menuRef.current.getBoundingClientRect();
    const height = m.height || itemCount * 36 + 14;
    const spaceBelow = window.innerHeight - a.bottom;
    let top = a.bottom + 6;
    // Flip upward when the menu would not fit with breathing room below.
    if (spaceBelow < height + 16 && a.top - height - 6 >= 8) {
      top = a.top - height - 6;
    }
    top = Math.max(8, Math.min(top, Math.max(8, window.innerHeight - height - 8)));
    let left = align === "right" ? a.right - width : a.left;
    left = Math.max(8, Math.min(left, Math.max(8, window.innerWidth - width - 8)));
    setPos({ top: Math.round(top), left: Math.round(left) });
  }, [anchorEl, itemCount, width, align]);

  useLayoutEffect(() => {
    if (!open) {
      setPos(null);
      return;
    }
    place();
    // Second pass after fonts/layout settle.
    const raf = requestAnimationFrame(place);
    return () => cancelAnimationFrame(raf);
  }, [open, place, itemCount]);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node;
      if (menuRef.current?.contains(t) || anchorEl?.contains(t)) return;
      onClose();
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    const onScroll = (e: Event) => {
      if (menuRef.current && e.target instanceof Node && menuRef.current.contains(e.target)) return;
      onClose();
    };
    const onResize = () => onClose();
    document.addEventListener("mousedown", onDown);
    window.addEventListener("keydown", onKey);
    window.addEventListener("scroll", onScroll, true);
    window.addEventListener("resize", onResize);
    return () => {
      document.removeEventListener("mousedown", onDown);
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("scroll", onScroll, true);
      window.removeEventListener("resize", onResize);
    };
  }, [open, anchorEl, onClose]);

  if (!open) return null;

  return createPortal(
    <div
      ref={menuRef}
      role="menu"
      aria-label={label}
      data-dropdown-menu="true"
      className="menu-pop ad-pop-in fixed z-[60] rounded-xl bg-elevated shadow-pop border border-subtle py-1.5"
      style={{
        top: pos ? pos.top : -9999,
        left: pos ? pos.left : -9999,
        width,
        visibility: pos ? "visible" : "hidden",
      }}
    >
      {items.map((it) => {
        const Icon = it.icon;
        const toneClass =
          it.tone === "danger"
            ? "text-danger hover:bg-danger/10"
            : it.tone === "success"
              ? "text-success hover:bg-success/10"
              : "text-secondary hover:text-primary hover:bg-white/5";
        return (
          <div key={it.id}>
            {it.separatorBefore && <div className="my-1 border-t border-subtle" />}
            <button
              type="button"
              role="menuitem"
              data-menu-item={it.id}
              onClick={() => {
                onClose();
                it.onSelect();
              }}
              className={`micro w-full flex items-center gap-2.5 px-3 py-2 text-left text-[12px] ${toneClass}`}
            >
              {Icon && <Icon size={14} strokeWidth={1.7} className="shrink-0" />}
              <span className="truncate">{it.label}</span>
            </button>
          </div>
        );
      })}
    </div>,
    document.body,
  );
}
