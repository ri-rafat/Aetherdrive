// Health endpoint — /api/v1/health for server liveness and build info
import { getJson } from "./client";
import type { HealthPayload } from "./types";

export const getHealth = () => getJson<HealthPayload>("/health");