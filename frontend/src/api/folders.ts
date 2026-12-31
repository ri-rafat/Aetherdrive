// Folders API — Phase 11A bulk idempotent tree creation.
import { postJson } from "./client";

export interface EnsureTreeResult {
  folders: Record<string, string>;
}

export const ensureFolderTree = (parentId: string | null, paths: string[]) =>
  postJson<EnsureTreeResult>("/folders/ensure-tree", {
    parent_id: parentId || null,
    paths,
  });
