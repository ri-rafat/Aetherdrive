// Phase 13: built-in software update checker API client.
import { getJson, postJson } from "./client";

export interface UpdateStatusPayload {
  current_version: string;
  latest_version: string;
  update_available: boolean;
  release_url: string;
  release_notes: string;
  release_summary: string;
  release_highlights: string[];
  published_at: string;
  checked_at: string;
  check_error: string;
  disabled: boolean;
  update_command_linux: string;
  update_command_docker: string;
}

/** Cached update status (any authenticated user). */
export const getUpdateStatus = () =>
  getJson<UpdateStatusPayload>("/system/update-status");

/** Force a fresh check (admin only, rate-limited server-side to 1×/30s). */
export const checkForUpdate = () =>
  postJson<UpdateStatusPayload>("/admin/system/check-update", {});
