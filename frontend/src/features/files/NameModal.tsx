// Small name-entry modal used for New folder, New note, and Rename.
import { useState, type FormEvent } from "react";
import Modal from "../../components/Modal";
import { Button, Field, TextInput } from "../../components/controls";

interface NameModalProps {
  title: string;
  subtitle?: string;
  label: string;
  initialValue?: string;
  submitLabel: string;
  busy?: boolean;
  error?: string | null;
  onSubmit: (value: string) => void;
  onClose: () => void;
}

export default function NameModal({
  title,
  subtitle,
  label,
  initialValue = "",
  submitLabel,
  busy,
  error,
  onSubmit,
  onClose,
}: NameModalProps) {
  const [value, setValue] = useState(initialValue);
  const [localError, setLocalError] = useState<string | null>(null);

  const handle = (e: FormEvent) => {
    e.preventDefault();
    const name = value.trim();
    if (!name) {
      setLocalError("Name is required.");
      return;
    }
    if (/[\\/]/.test(name) || name === "." || name === "..") {
      setLocalError("Name cannot contain slashes.");
      return;
    }
    setLocalError(null);
    onSubmit(name);
  };

  return (
    <Modal
      size="sm"
      title={title}
      subtitle={subtitle}
      onClose={onClose}
      footer={
        <>
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="name-modal-form" busy={busy}>
            {submitLabel}
          </Button>
        </>
      }
    >
      <form id="name-modal-form" onSubmit={handle} className="space-y-4">
        {(error || localError) && (
          <div className="rounded-md bg-danger/10 border border-danger/20 px-3 py-2 text-[12px] text-danger">
            {localError || error}
          </div>
        )}
        <Field label={label}>
          <TextInput
            value={value}
            onChange={(e) => setValue(e.target.value)}
            placeholder={label}
            aria-label={label}
            autoFocus
            maxLength={255}
          />
        </Field>
      </form>
    </Modal>
  );
}
