import { API_BASE, clientHeaders } from "@/lib/api";
import type { User } from "@/types";

export const TOKEN_KEY = "remotecn_token";
export const USER_CACHE_KEY = "remotecn_user_cache";
export const AUTH_CHANGE_EVENT = "remotecn-auth-change";

export function getAuthToken(): string | null {
  if (typeof window === "undefined") return null;
  try {
    return localStorage.getItem(TOKEN_KEY);
  } catch {
    return null;
  }
}

export function getCachedUser<T = User>(): T | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = localStorage.getItem(USER_CACHE_KEY);
    if (!raw) return null;
    return JSON.parse(raw) as T;
  } catch {
    return null;
  }
}

export function setAuthSession(token: string, user: User): void {
  if (typeof window === "undefined") return;
  try {
    localStorage.setItem(TOKEN_KEY, token);
    localStorage.setItem(USER_CACHE_KEY, JSON.stringify(user));
  } catch {
    // ignore storage quota errors
  }
  window.dispatchEvent(new Event(AUTH_CHANGE_EVENT));
}

export function updateCachedUser(user: User): void {
  if (typeof window === "undefined") return;
  try {
    localStorage.setItem(USER_CACHE_KEY, JSON.stringify(user));
  } catch {
    // ignore
  }
  window.dispatchEvent(new Event(AUTH_CHANGE_EVENT));
}

export function clearAuthSession(): void {
  if (typeof window === "undefined") return;
  try {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_CACHE_KEY);
  } catch {
    // ignore
  }
  window.dispatchEvent(new Event(AUTH_CHANGE_EVENT));
}

export type FetchUserResult<T = User> =
  | { status: "ok"; user: T }
  | { status: "unauthorized" }
  | { status: "error" };

export async function fetchCurrentUser<T = User>(token: string): Promise<FetchUserResult<T>> {
  try {
    const res = await fetch(`${API_BASE}/api/v1/auth/me`, {
      headers: clientHeaders(token),
      cache: "no-store",
    });
    if (res.status === 401) {
      clearAuthSession();
      return { status: "unauthorized" };
    }
    if (!res.ok) {
      return { status: "error" };
    }
    const body = await res.json().catch(() => null);
    if (body?.data) {
      try {
        localStorage.setItem(USER_CACHE_KEY, JSON.stringify(body.data));
      } catch {
        // ignore
      }
      return { status: "ok", user: body.data as T };
    }
    return { status: "error" };
  } catch {
    return { status: "error" };
  }
}
