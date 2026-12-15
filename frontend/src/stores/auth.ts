import { defineStore } from "pinia";
import { computed, ref } from "vue";
import * as authApi from "../api/auth";
import type { Me, PermissionCode } from "../api/auth";
import { configureAuthClient } from "../api/client";

const REFRESH_TOKEN_KEY = "authora.refresh_token";

export function getStoredRefreshToken(): string | null {
  return localStorage.getItem(REFRESH_TOKEN_KEY);
}

export function storeRefreshToken(token: string): void {
  localStorage.setItem(REFRESH_TOKEN_KEY, token);
}

export function clearStoredRefreshToken(): void {
  localStorage.removeItem(REFRESH_TOKEN_KEY);
}

export const useAuthStore = defineStore("auth", () => {
  const accessToken = ref<string | null>(null);
  const refreshToken = ref<string | null>(getStoredRefreshToken());
  const user = ref<Me | null>(null);
  const permissions = ref<PermissionCode[]>([]);
  const ready = ref(false);

  const isAuthenticated = computed(() => !!accessToken.value);

  function setSession(tokens: authApi.TokenPair) {
    accessToken.value = tokens.access_token;
    refreshToken.value = tokens.refresh_token;
    storeRefreshToken(tokens.refresh_token);
  }

  function clearSession() {
    accessToken.value = null;
    refreshToken.value = null;
    user.value = null;
    permissions.value = [];
    clearStoredRefreshToken();
  }

  async function loadContext() {
    const [me, perms] = await Promise.all([authApi.fetchMe(), authApi.fetchMyPermissions("authora")]);
    user.value = me;
    permissions.value = perms;
  }

  async function login(username: string, password: string) {
    const tokens = await authApi.login(username, password);
    setSession(tokens);
    await loadContext();
  }

  async function refreshSession(): Promise<string | null> {
    const rt = refreshToken.value ?? getStoredRefreshToken();
    if (!rt) {
      clearSession();
      return null;
    }
    try {
      const tokens = await authApi.refresh(rt);
      setSession(tokens);
      return tokens.access_token;
    } catch {
      clearSession();
      return null;
    }
  }

  let bootPromise: Promise<void> | null = null;
  async function doBootstrap() {
    try {
      const rt = refreshToken.value ?? getStoredRefreshToken();
      if (!rt) {
        clearSession();
        return;
      }
      const newToken = await refreshSession();
      if (!newToken) return;
      await loadContext();
    } catch {
      clearSession();
    } finally {
      ready.value = true;
    }
  }
  async function bootstrap() {
    if (ready.value) return;
    if (!bootPromise) bootPromise = doBootstrap().finally(() => { bootPromise = null; });
    return bootPromise;
  }

  async function logout() {
    try {
      if (accessToken.value) await authApi.logout();
    } catch {
      // local session is cleared regardless
    } finally {
      clearSession();
    }
  }

  configureAuthClient({
    getAccessToken: () => accessToken.value,
    refreshSession,
    onUnauthorized: () => {
      clearSession();
      if (window.location.pathname !== "/login") window.location.href = "/login";
    },
  });

  return {
    accessToken,
    refreshToken,
    user,
    permissions,
    ready,
    isAuthenticated,
    login,
    logout,
    refreshSession,
    bootstrap,
    clearSession,
    loadContext,
  };
});
