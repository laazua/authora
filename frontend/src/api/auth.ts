import { apiClient } from "./client";

export type TokenPair = {
  access_token: string;
  refresh_token: string;
  access_token_expires_at: string;
  refresh_token_expires_at: string;
  token_type: string;
};

export type Me = {
  id: string;
  username: string;
  display_name: string;
  status: string;
};

export type PermissionCode = {
  resource_code: string;
  action_code: string;
};

type ApiEnvelope<T> = {
  code: string;
  message: string;
  data: T;
};

export async function login(username: string, password: string): Promise<TokenPair> {
  const { data } = await apiClient.post<ApiEnvelope<TokenPair>>("/auth/login", { username, password });
  return data.data;
}

export async function refresh(refreshToken: string): Promise<TokenPair> {
  const { data } = await apiClient.post<ApiEnvelope<TokenPair>>("/auth/refresh", { refresh_token: refreshToken });
  return data.data;
}

export async function logout(): Promise<void> {
  await apiClient.post("/auth/logout");
}

export async function fetchMe(): Promise<Me> {
  const { data } = await apiClient.get<ApiEnvelope<Me>>("/auth/me");
  return data.data;
}

export async function fetchMyPermissions(appCode: string): Promise<PermissionCode[]> {
  const { data } = await apiClient.get<ApiEnvelope<{ app_code: string; permissions: PermissionCode[] }>>(
    "/authz/me/permissions",
    { params: { app_code: appCode } },
  );
  return data.data.permissions ?? [];
}

export async function changePassword(currentPassword: string, newPassword: string): Promise<void> {
  await apiClient.post("/auth/change-password", { current_password: currentPassword, new_password: newPassword });
}

export type SessionView = {
  id: string;
  created_at: string;
  last_used_at?: string | null;
  is_current: boolean;
};

export async function listMySessions(): Promise<SessionView[]> {
  const { data } = await apiClient.get<ApiEnvelope<SessionView[]>>("/auth/sessions");
  return data.data ?? [];
}

export async function revokeMySession(sessionId: string): Promise<void> {
  await apiClient.delete(`/auth/sessions/${sessionId}`);
}

export async function revokeOtherSessions(): Promise<number> {
  const { data } = await apiClient.post<ApiEnvelope<{ revoked: number }>>("/auth/sessions/revoke-others");
  return data.data?.revoked ?? 0;
}
