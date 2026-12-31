// Auth store: hydrates from /auth/status + /auth/me on boot and keeps the
// signed-in user, quota summary, and bootstrap flags in one tiny external
// store (useSyncExternalStore — zero dependencies).
import { useSyncExternalStore } from "react";
import * as authApi from "../api/auth";
import { ApiError } from "../api/client";
import type { AuthStatus, LoginResult, MePayload, QuotaSummary, User } from "../api/types";

export interface AuthState {
  status: AuthStatus | null; // public bootstrap probe
  user: User | null; // signed-in user (from /auth/me)
  quota: QuotaSummary | null;
  hasRecoveryCode: boolean; // Phase 8C-2: personal recovery code on file
  totpEnabled: boolean; // Phase 11C: TOTP 2FA active
  hydrated: boolean; // initial bootstrap finished (success or failure)
  bootError: string | null; // server unreachable etc.
}

let state: AuthState = {
  status: null,
  user: null,
  quota: null,
  hasRecoveryCode: false,
  totpEnabled: false,
  hydrated: false,
  bootError: null,
};

const listeners = new Set<() => void>();

function setState(patch: Partial<AuthState>) {
  state = { ...state, ...patch };
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function getState(): AuthState {
  return state;
}

/** Subscribe components to the auth state. */
export function useAuth(): AuthState {
  return useSyncExternalStore(subscribe, getState, getState);
}

export const authActions = {
  /** Full boot: status probe, then /auth/me when a session cookie exists. */
  async bootstrap(): Promise<void> {
    try {
      const status = await authApi.getStatus();
      setState({ status, bootError: null });
      if (status.needs_setup) {
        setState({ user: null, quota: null, hydrated: true });
        return;
      }
      await authActions.refreshMe();
      setState({ hydrated: true });
    } catch (e) {
      setState({ bootError: message(e), hydrated: true });
    }
  },

  /** Re-read the profile + quota (after login, password change, etc.). */
  async refreshMe(): Promise<void> {
    try {
      const me: MePayload = await authApi.getMe();
      setState({
        user: me.user, quota: me.quota,
        hasRecoveryCode: me.has_recovery_code ?? false,
        totpEnabled: me.totp_enabled ?? false,
      });
    } catch (e) {
      // 401 → no valid session; anything else is surfaced but keeps UI alive.
      if (e instanceof ApiError && e.status === 401) {
        setState({ user: null, quota: null, hasRecoveryCode: false, totpEnabled: false });
      }
    }
  },

  /** Sign in; throws ApiError (ACCOUNT_PENDING / ACCOUNT_DISABLED / …).
   *  When 2FA is on, returns { requires_2fa: true, challenge_token } with
   *  no session yet — callers then call complete2FA(). */
  async login(identity: string, password: string): Promise<LoginResult> {
    const result = await authApi.login({ identity, password });
    if (result.requires_2fa) return result;
    if (result.user) setState({ user: result.user });
    await authActions.refreshMe(); // pull the authoritative quota summary
    return result;
  },

  /** Finish a 2FA login challenge and hydrate the session. */
  async complete2FA(challengeToken: string, code: string): Promise<LoginResult> {
    const result = await authApi.login2FA({ challenge_token: challengeToken, code });
    if (result.user) setState({ user: result.user });
    await authActions.refreshMe();
    return result;
  },

  async logout(): Promise<void> {
    try {
      await authApi.logout();
    } finally {
      setState({ user: null, quota: null, hasRecoveryCode: false, totpEnabled: false });
    }
  },

  /** After setup or registration auto-approval: re-probe + reload profile. */
  async afterAuthChange(): Promise<void> {
    await authActions.bootstrap();
  },

  /** Re-probe public status (site name, tagline, custom logo) after admin edits. */
  async refreshStatus(): Promise<void> {
    try {
      const status = await authApi.getStatus();
      setState({ status });
    } catch { /* keep last known status */ }
  },
};

function message(e: unknown): string {
  return e instanceof Error ? e.message : "unknown error";
}
