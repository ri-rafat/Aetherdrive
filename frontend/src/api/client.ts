// Thin typed API client. Every response uses the canonical envelope
// (architecture/03_API_CONTRACT.md): { ok, data, error }. Sessions ride on
// the HttpOnly aether_session cookie (same-origin fetch sends it by
// default); no token handling lives in the browser code.

export interface ApiErrorBody {
  code: string;
  message: string;
}

export interface ApiEnvelope<T> {
  ok: boolean;
  data: T | null;
  error: ApiErrorBody | null;
}

export class ApiError extends Error {
  code: string;
  status: number;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

const BASE = "/api/v1";

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    credentials: "same-origin",
    ...init,
    headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
  });

  let envelope: ApiEnvelope<T>;
  try {
    envelope = (await res.json()) as ApiEnvelope<T>;
  } catch {
    throw new ApiError(res.status, "internal", "invalid server response");
  }
  if (!envelope.ok || envelope.error) {
    throw new ApiError(
      res.status,
      envelope.error?.code ?? "internal",
      envelope.error?.message ?? "request failed",
    );
  }
  return envelope.data as T;
}

function body(init?: unknown): RequestInit | undefined {
  return init === undefined ? undefined : { body: JSON.stringify(init) };
}

export const getJson = <T,>(path: string) => request<T>(path);
export const postJson = <T,>(path: string, payload?: unknown) =>
  request<T>(path, { method: "POST", ...body(payload) });
export const patchJson = <T,>(path: string, payload?: unknown) =>
  request<T>(path, { method: "PATCH", ...body(payload) });
export const deleteJson = <T,>(path: string) =>
  request<T>(path, { method: "DELETE" });
