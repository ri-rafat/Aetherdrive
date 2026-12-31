// Files engine API — /api/v1/files/* and /api/v1/uploads/*.
// Every call rides the HttpOnly session cookie (same-origin fetch).
import { getJson, postJson, patchJson, deleteJson, request } from "./client";
// Chunked upload calls live in ./uploads (XHR progress + status).
import type {
  File, ListPayload, TreePayload, Tag,
  CreateFolderInput, CreateNoteInput, PatchInput, CopyInput,
  BulkInput, BulkResult,
} from "./types";

/* ───────────── listing / tree ───────────── */

export interface ListFilesParams {
  parent_id?: string | null;
  view?: "all" | "recent" | "favorites" | "trash";
  type?: "folder" | "image" | "video" | "audio" | "document" | "archive";
  modified?: "today" | "7d" | "30d";
  tag_id?: string;
  q?: string;
  sort?: "name" | "size" | "updated_at";
  order?: "asc" | "desc";
  limit?: number;
  offset?: number;
}

export const listFiles = (params: ListFilesParams = {}) => {
  const qs = new URLSearchParams();
  if (params.parent_id != null) qs.set("parent_id", params.parent_id);
  if (params.view) qs.set("view", params.view);
  if (params.type) qs.set("type", params.type);
  if (params.modified) qs.set("modified", params.modified);
  if (params.tag_id) qs.set("tag_id", params.tag_id);
  if (params.q != null) qs.set("q", params.q);
  if (params.sort) qs.set("sort", params.sort);
  if (params.order) qs.set("order", params.order);
  qs.set("limit", String(params.limit ?? 500));
  qs.set("offset", String(params.offset ?? 0));
  return getJson<ListPayload>(`/files?${qs.toString()}`);
};

export const getTree = () => getJson<TreePayload>("/files/tree");

export const createFolder = (body: CreateFolderInput) =>
  postJson<File>("/files/folder", body);

export const createNote = (body: CreateNoteInput) =>
  postJson<File>("/files/note", body);

export const patchFile = (id: string, body: PatchInput) =>
  patchJson<File>(`/files/${encodeURIComponent(id)}`, body);

export const copyFiles = (body: CopyInput) =>
  postJson<{ copied: File[] }>("/files/copy", body);

export const bulkFiles = (body: BulkInput) =>
  postJson<BulkResult>("/files/bulk", body);

/* Phase 11B: owner-scoped mixed file/folder bulk action endpoints. */
export interface BulkSelectionInput { file_ids: string[]; folder_ids: string[]; }
export interface BulkMoveBody extends BulkSelectionInput { target_folder_id?: string | null; }
export interface BulkStarBody extends BulkSelectionInput { starred: boolean; }

export const bulkTrash = (body: BulkSelectionInput) =>
  postJson<BulkResult>("/files/bulk/trash", body);
export const bulkMove = (body: BulkMoveBody) =>
  postJson<BulkResult>("/files/bulk/move", body);
export const bulkStar = (body: BulkStarBody) =>
  postJson<BulkResult>("/files/bulk/star", body);

export const restoreFile = (id: string) =>
  postJson<File>(`/files/${encodeURIComponent(id)}/restore`, {});

export const deleteFile = (id: string, permanent = false) =>
  deleteJson<{ deleted?: boolean; trashed?: boolean; items?: number; reclaimed_bytes?: number }>(
    `/files/${encodeURIComponent(id)}${permanent ? "?permanent=true" : ""}`,
  );

export const emptyTrash = () =>
  deleteJson<{ emptied: boolean; reclaimed_bytes: number }>("/files/trash/empty");

/* ───────────── download / zip ───────────── */

export const downloadUrl = (id: string, inline = false) =>
  `/api/v1/files/${encodeURIComponent(id)}/download${inline ? "?inline=1" : ""}`;

export interface StreamToken {
  stream_path: string;
  expires_at: string;
  expires_in: number;
}

/** Phase 9B: mint a 15-minute single-file direct stream URL. */
export const createStreamToken = (id: string) =>
  postJson<StreamToken>(`/files/${encodeURIComponent(id)}/stream-token`, {});

export interface ZipBody { ids: string[]; }
export const downloadZip = (body: ZipBody) =>
  request<ReadableStream>(`/files/download-zip`, {
    method: "POST",
    body: JSON.stringify(body),
    headers: { "Content-Type": "application/json" },
  } as any);

/* ───────────── Phase 5B: file versions ───────────── */

export interface FileVersion {
  id: string;
  file_id: string;
  version_num: number;
  size_bytes: number;
  mime_type: string;
  sha256?: string;
  created_by: string;
  created_at: string;
}

export interface VersionsPayload {
  current: File;
  max_versions_per_file: number;
  versions: FileVersion[];
}

export const listVersions = (fileId: string) =>
  getJson<VersionsPayload>(`/files/${encodeURIComponent(fileId)}/versions`);

export const versionDownloadUrl = (fileId: string, versionId: string) =>
  `/api/v1/files/${encodeURIComponent(fileId)}/versions/${encodeURIComponent(versionId)}/download`;

export const restoreVersion = (fileId: string, versionId: string) =>
  postJson<{ file: File }>(
    `/files/${encodeURIComponent(fileId)}/versions/${encodeURIComponent(versionId)}/restore`,
    {},
  );

export const deleteVersion = (fileId: string, versionId: string) =>
  deleteJson<{ deleted: boolean }>(
    `/files/${encodeURIComponent(fileId)}/versions/${encodeURIComponent(versionId)}`,
  );

/* ───────────── tags ───────────── */

export const listTags = () => getJson<{ tags: Tag[] }>("/tags");

export const createTag = (name: string, color?: string) =>
  postJson<Tag>("/tags", { name, color });

export const deleteTag = (id: string) =>
  deleteJson<{ deleted: boolean }>(`/tags/${encodeURIComponent(id)}`);

export const attachTag = (fileId: string, tagId: string) =>
  postJson<{ tagged: boolean }>(`/files/${encodeURIComponent(fileId)}/tags`, { tag_id: tagId });

export const detachTag = (fileId: string, tagId: string) =>
  deleteJson<{ untagged: boolean }>(`/files/${encodeURIComponent(fileId)}/tags/${encodeURIComponent(tagId)}`);

