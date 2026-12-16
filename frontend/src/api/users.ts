import { apiClient } from "./client";
import type { ApiEnvelope, PageQuery, PageResult, User, UserRoleAssignment } from "./types";

export async function listUsers(q: PageQuery = {}): Promise<PageResult<User>> {
  const { data } = await apiClient.get<ApiEnvelope<User[]>>("/users", { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}

export async function getUser(id: string): Promise<User> {
  const { data } = await apiClient.get<ApiEnvelope<User>>(`/users/${id}`);
  return data.data;
}

export async function disableUser(id: string): Promise<User> {
  const { data } = await apiClient.post<ApiEnvelope<User>>(`/users/${id}/disable`);
  return data.data;
}

export async function enableUser(id: string): Promise<User> {
  const { data } = await apiClient.post<ApiEnvelope<User>>(`/users/${id}/enable`);
  return data.data;
}

export async function createUser(body: { username: string; display_name: string; password: string }): Promise<User> {
  const { data } = await apiClient.post<ApiEnvelope<User>>("/users", body);
  return data.data;
}

export async function resetPassword(id: string, password: string): Promise<void> {
  await apiClient.post(`/users/${id}/reset-password`, { password });
}

export async function listUserRoles(userId: string, q: PageQuery = {}): Promise<PageResult<UserRoleAssignment>> {
  const { data } = await apiClient.get<ApiEnvelope<UserRoleAssignment[]>>(`/users/${userId}/roles`, { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}

export async function assignUserRole(userId: string, roleId: string): Promise<UserRoleAssignment> {
  const { data } = await apiClient.post<ApiEnvelope<UserRoleAssignment>>(`/users/${userId}/roles`, { role_id: roleId });
  return data.data;
}

export async function revokeUserRole(userId: string, roleId: string): Promise<void> {
  await apiClient.delete(`/users/${userId}/roles/${roleId}`);
}
