// Per-row "•••" action menu for the Accounts hub — portaled DropdownMenu
// (document.body, fixed, z-60) so it is never clipped by the table.
import { useMemo } from "react";
import {
  CheckCircle2, KeyRound, Link2, MoreHorizontal, Pencil, PlugZap, Trash2, UserCheck, UserX,
} from "lucide-react";
import type { User } from "../../api/types";
import DropdownMenu, { useDropdown, type MenuItem } from "../../components/DropdownMenu";

interface UserRowMenuProps {
  user: User;
  onApprove: () => void;
  onEdit: () => void;
  onResetPassword: () => void;
  onResetLink: () => void;
  onDisconnect: () => void;
  onToggleActive: () => void;
  onDelete: () => void;
}

export default function UserRowMenu(props: UserRowMenuProps) {
  const { user } = props;
  const dd = useDropdown();

  const items = useMemo<MenuItem[]>(() => {
    const list: MenuItem[] = [];
    list.push({ id: "edit", label: "Edit account", icon: Pencil, onSelect: props.onEdit });
    if (!user.is_approved && user.is_active) {
      list.push({
        id: "approve",
        label: "Approve",
        icon: CheckCircle2,
        tone: "success",
        onSelect: props.onApprove,
      });
    }
    list.push(
      { id: "reset", label: "Reset password", icon: KeyRound, onSelect: props.onResetPassword },
      { id: "reset-link", label: "Create 1-time reset link", icon: Link2, onSelect: props.onResetLink },
      { id: "disconnect", label: "Disconnect all devices", icon: PlugZap, onSelect: props.onDisconnect },
      {
        id: "toggle-active",
        label: user.is_active ? "Disable account" : "Enable account",
        icon: user.is_active ? UserX : UserCheck,
        onSelect: props.onToggleActive,
      },
      {
        id: "delete",
        label: "Delete account",
        icon: Trash2,
        tone: "danger",
        separatorBefore: true,
        onSelect: props.onDelete,
      },
    );
    return list;
  }, [user.is_approved, user.is_active, props]);

  return (
    <>
      <button
        ref={dd.triggerRef}
        type="button"
        onClick={dd.toggle}
        aria-label={`Actions for ${user.username}`}
        aria-haspopup="menu"
        aria-expanded={dd.open}
        data-row-menu={user.id}
        className="micro w-7 h-7 grid place-items-center rounded-lg text-tertiary hover:text-primary hover:bg-white/5"
      >
        <MoreHorizontal size={15} strokeWidth={1.75} />
      </button>
      <DropdownMenu
        open={dd.open}
        anchorEl={dd.anchor}
        onClose={dd.close}
        items={items}
        label={`Actions for ${user.username}`}
        width={236}
        align="right"
      />
    </>
  );
}
