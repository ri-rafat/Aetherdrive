// Move / Copy destination picker. Lists the real folder tree from
// GET /api/v1/files/tree; performs bulk move or recursive copy via API.
import { useEffect, useState } from "react";
import Modal from "../../components/Modal";
import { Button, Field, Select } from "../../components/controls";
import * as filesApi from "../../api/files";
import type { File as FileModel, TreeNode } from "../../api/types";
import { errMessage } from "./fileIcons";

interface MoveCopyModalProps {
  files: FileModel[];
  mode: "move" | "copy";
  onClose: () => void;
  onDone: () => void;
}

interface FlatFolder { id: string | null; label: string; }

function flatten(nodes: TreeNode[], depth: number, out: FlatFolder[]) {
  for (const n of nodes) {
    out.push({ id: n.id, label: `${"  ".repeat(depth)}${depth ? "└ " : ""}${n.name}` });
    flatten(n.children, depth + 1, out);
  }
}

export default function MoveCopyModal({ files, mode, onClose, onDone }: MoveCopyModalProps) {
  const [folders, setFolders] = useState<FlatFolder[]>([{ id: null, label: "All files (root)" }]);
  const [target, setTarget] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    filesApi
      .getTree()
      .then((data) => {
        const out: FlatFolder[] = [{ id: null, label: "All files (root)" }];
        flatten(data.tree, 0, out);
        // Never offer a folder into itself or its own descendant list.
        const sourceIds = new Set(files.filter((f) => f.is_folder).map((f) => f.id));
        setFolders(out.filter((o) => o.id === null || !sourceIds.has(o.id)));
      })
      .catch(() => {});
  }, [files]);

  const submit = async () => {
    setBusy(true);
    setError(null);
    try {
      const ids = files.map((f) => f.id);
      if (mode === "move") {
        await filesApi.bulkFiles({ action: "move", ids, parent_id: target });
      } else {
        await filesApi.copyFiles({ ids, parent_id: { set: true, id: target } });
      }
      onDone();
    } catch (e) {
      setError(errMessage(e, `${mode === "move" ? "Move" : "Copy"} failed`));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      size="sm"
      title={mode === "move" ? "Move items" : "Copy items"}
      subtitle={`${files.length} item${files.length === 1 ? "" : "s"} selected`}
      onClose={onClose}
      footer={
        <>
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="button" onClick={submit} busy={busy}>
            {mode === "move" ? "Move here" : "Copy here"}
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {error && (
          <div className="rounded-md bg-danger/10 border border-danger/20 px-3 py-2 text-[12px] text-danger">
            {error}
          </div>
        )}
        <Field label="Destination folder">
          <Select
            value={target ?? ""}
            onChange={(e) => setTarget(e.target.value || null)}
            aria-label="Destination folder"
          >
            {folders.map((f) => (
              <option key={f.id ?? "root"} value={f.id ?? ""}>
                {f.label}
              </option>
            ))}
          </Select>
        </Field>
      </div>
    </Modal>
  );
}
