// Manage Tags modal: attach/detach real tags on one file, create new tags,
// and delete tags. Backed by /api/v1/tags and /api/v1/files/{id}/tags.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Plus, Tag as TagIcon, Trash2 } from "lucide-react";
import Modal from "../../components/Modal";
import { Button, TextInput } from "../../components/controls";
import * as filesApi from "../../api/files";
import type { File as FileModel, Tag } from "../../api/types";
import { errMessage } from "./fileIcons";

interface TagManagerModalProps {
  file: FileModel;
  onClose: () => void;
  onChanged: () => void;
}

export default function TagManagerModal({ file, onClose, onChanged }: TagManagerModalProps) {
  const [tags, setTags] = useState<Tag[]>([]);
  const [attached, setAttached] = useState<Set<string>>(
    () => new Set((file.tags ?? []).map((t) => t.id)),
  );
  const [name, setName] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const loadTags = useCallback(async () => {
    try {
      const data = await filesApi.listTags();
      setTags(data.tags);
    } catch (e) {
      setError(errMessage(e, "Failed to load tags"));
    }
  }, []);

  useEffect(() => { void loadTags(); }, [loadTags]);

  const toggle = async (tag: Tag) => {
    setBusy(true);
    setError(null);
    try {
      if (attached.has(tag.id)) {
        await filesApi.detachTag(file.id, tag.id);
        setAttached((prev) => { const n = new Set(prev); n.delete(tag.id); return n; });
      } else {
        await filesApi.attachTag(file.id, tag.id);
        setAttached((prev) => new Set(prev).add(tag.id));
      }
      onChanged();
    } catch (e) {
      setError(errMessage(e, "Tag update failed"));
    } finally {
      setBusy(false);
    }
  };

  const createNew = async (e: FormEvent) => {
    e.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) return;
    setBusy(true);
    setError(null);
    try {
      const tag = await filesApi.createTag(trimmed);
      await filesApi.attachTag(file.id, tag.id);
      setAttached((prev) => new Set(prev).add(tag.id));
      setName("");
      await loadTags();
      onChanged();
    } catch (e2) {
      setError(errMessage(e2, "Could not create tag"));
    } finally {
      setBusy(false);
    }
  };

  const removeTag = async (tag: Tag) => {
    setBusy(true);
    setError(null);
    try {
      await filesApi.deleteTag(tag.id);
      setAttached((prev) => { const n = new Set(prev); n.delete(tag.id); return n; });
      await loadTags();
      onChanged();
    } catch (e) {
      setError(errMessage(e, "Could not delete tag"));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      size="sm"
      title="Manage tags"
      subtitle={file.name}
      onClose={onClose}
      footer={
        <Button type="button" variant="secondary" onClick={onClose}>
          Done
        </Button>
      }
    >
      <div className="space-y-4">
        {error && (
          <div className="rounded-md bg-danger/10 border border-danger/20 px-3 py-2 text-[12px] text-danger">
            {error}
          </div>
        )}

        <div className="space-y-1.5 max-h-56 overflow-y-auto">
          {tags.length === 0 && (
            <p className="text-[12px] text-tertiary">No tags yet. Create one below.</p>
          )}
          {tags.map((tag) => {
            const on = attached.has(tag.id);
            return (
              <div key={tag.id} className="flex items-center gap-2 hairline rounded-lg px-3 py-2">
                <button
                  onClick={() => toggle(tag)}
                  disabled={busy}
                  aria-pressed={on}
                  className={`micro flex items-center gap-2 flex-1 min-w-0 text-left text-[13px] ${
                    on ? "text-primary" : "text-secondary hover:text-primary"
                  }`}
                >
                  <span
                    className="w-3 h-3 rounded-full shrink-0"
                    style={{ background: tag.color || "#14B8A6" }}
                  />
                  <span className="truncate flex-1">{tag.name}</span>
                  <span className={`text-[11px] ${on ? "text-accent" : "text-tertiary"}`}>
                    {on ? "Attached" : "Attach"}
                  </span>
                </button>
                <button
                  onClick={() => removeTag(tag)}
                  disabled={busy}
                  aria-label={`Delete tag ${tag.name}`}
                  className="micro w-7 h-7 grid place-items-center rounded-md text-tertiary hover:text-danger hover:bg-danger/10 shrink-0"
                >
                  <Trash2 size={13} strokeWidth={1.7} />
                </button>
              </div>
            );
          })}
        </div>

        <form onSubmit={createNew} className="flex items-center gap-2">
          <TagIcon size={14} strokeWidth={1.7} className="text-tertiary shrink-0" />
          <TextInput
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="New tag name"
            aria-label="New tag name"
            maxLength={64}
          />
          <Button type="submit" busy={busy} disabled={!name.trim()}>
            <Plus size={13} strokeWidth={2} />
            Add
          </Button>
        </form>

      </div>
    </Modal>
  );
}
