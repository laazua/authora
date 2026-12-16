import { apiClient } from "./client";
import type {
  Action, ApiEnvelope, AppCredential, AppCredentialWithSecret, Application, PageQuery, PageResult, Permission, Resource, Role, RolePermission,
} from "./types";

export async function listApplications(q: PageQuery = {}): Promise<PageResult<Application>> {
  const { data } = await apiClient.get<ApiEnvelope<Application[]>>("/applications", { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}
export async function getApplication(id: string): Promise<Application> {
  const { data } = await apiClient.get<ApiEnvelope<Application>>(`/applications/${id}`);
  return data.data;
}
export async function createApplication(body: { code: string; name: string }): Promise<Application> {
  const { data } = await apiClient.post<ApiEnvelope<Application>>("/applications", body);
  return data.data;
}
export async function updateApplication(id: string, body: { name: string }): Promise<Application> {
  const { data } = await apiClient.patch<ApiEnvelope<Application>>(`/applications/${id}`, body);
  return data.data;
}
export async function disableApplication(id: string): Promise<Application> {
  const { data } = await apiClient.post<ApiEnvelope<Application>>(`/applications/${id}/disable`);
  return data.data;
}
export async function enableApplication(id: string): Promise<Application> {
  const { data } = await apiClient.post<ApiEnvelope<Application>>(`/applications/${id}/enable`);
  return data.data;
}

export async function listResources(appId: string, q: PageQuery = {}): Promise<PageResult<Resource>> {
  const { data } = await apiClient.get<ApiEnvelope<Resource[]>>(`/applications/${appId}/resources`, { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}
export async function createResource(appId: string, body: { code: string; name: string }): Promise<Resource> {
  const { data } = await apiClient.post<ApiEnvelope<Resource>>(`/applications/${appId}/resources`, body);
  return data.data;
}
export async function updateResource(id: string, body: { name: string }): Promise<Resource> {
  const { data } = await apiClient.patch<ApiEnvelope<Resource>>(`/resources/${id}`, body);
  return data.data;
}
export async function disableResource(id: string): Promise<Resource> {
  const { data } = await apiClient.post<ApiEnvelope<Resource>>(`/resources/${id}/disable`);
  return data.data;
}
export async function enableResource(id: string): Promise<Resource> {
  const { data } = await apiClient.post<ApiEnvelope<Resource>>(`/resources/${id}/enable`);
  return data.data;
}

export async function listActions(q: PageQuery = {}): Promise<PageResult<Action>> {
  const { data } = await apiClient.get<ApiEnvelope<Action[]>>("/actions", { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}
export async function createAction(body: { code: string; name: string }): Promise<Action> {
  const { data } = await apiClient.post<ApiEnvelope<Action>>("/actions", body);
  return data.data;
}
export async function updateAction(id: string, body: { name: string }): Promise<Action> {
  const { data } = await apiClient.patch<ApiEnvelope<Action>>(`/actions/${id}`, body);
  return data.data;
}
export async function disableAction(id: string): Promise<Action> {
  const { data } = await apiClient.post<ApiEnvelope<Action>>(`/actions/${id}/disable`);
  return data.data;
}
export async function enableAction(id: string): Promise<Action> {
  const { data } = await apiClient.post<ApiEnvelope<Action>>(`/actions/${id}/enable`);
  return data.data;
}

export async function listPermissions(appId: string, q: PageQuery = {}): Promise<PageResult<Permission>> {
  const { data } = await apiClient.get<ApiEnvelope<Permission[]>>(`/applications/${appId}/permissions`, { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}
export async function createPermission(appId: string, body: { resource_id: string; action_id: string }): Promise<Permission> {
  const { data } = await apiClient.post<ApiEnvelope<Permission>>(`/applications/${appId}/permissions`, body);
  return data.data;
}
export async function deletePermission(id: string): Promise<void> {
  await apiClient.delete(`/permissions/${id}`);
}

export async function listRoles(appId: string, q: PageQuery = {}): Promise<PageResult<Role>> {
  const { data } = await apiClient.get<ApiEnvelope<Role[]>>(`/applications/${appId}/roles`, { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}
export async function createRole(appId: string, body: { code: string; name: string }): Promise<Role> {
  const { data } = await apiClient.post<ApiEnvelope<Role>>(`/applications/${appId}/roles`, body);
  return data.data;
}
export async function updateRole(id: string, body: { name: string }): Promise<Role> {
  const { data } = await apiClient.patch<ApiEnvelope<Role>>(`/roles/${id}`, body);
  return data.data;
}
export async function disableRole(id: string): Promise<Role> {
  const { data } = await apiClient.post<ApiEnvelope<Role>>(`/roles/${id}/disable`);
  return data.data;
}
export async function enableRole(id: string): Promise<Role> {
  const { data } = await apiClient.post<ApiEnvelope<Role>>(`/roles/${id}/enable`);
  return data.data;
}

export async function listRolePermissions(roleId: string, q: PageQuery = {}): Promise<PageResult<RolePermission>> {
  const { data } = await apiClient.get<ApiEnvelope<RolePermission[]>>(`/roles/${roleId}/permissions`, { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}
export async function bindRolePermission(roleId: string, permissionId: string): Promise<RolePermission> {
  const { data } = await apiClient.post<ApiEnvelope<RolePermission>>(`/roles/${roleId}/permissions`, { permission_id: permissionId });
  return data.data;
}
export async function revokeRolePermission(roleId: string, permissionId: string): Promise<void> {
  await apiClient.delete(`/roles/${roleId}/permissions/${permissionId}`);
}

export async function listAppCredentials(appId: string, q: PageQuery = {}): Promise<PageResult<AppCredential>> {
  const { data } = await apiClient.get<ApiEnvelope<AppCredential[]>>(`/applications/${appId}/credentials`, { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}
export async function createAppCredential(appId: string, body: { name: string; description?: string }): Promise<AppCredentialWithSecret> {
  const { data } = await apiClient.post<ApiEnvelope<AppCredentialWithSecret>>(`/applications/${appId}/credentials`, body);
  return data.data;
}
export async function disableAppCredential(appId: string, credId: string): Promise<AppCredential> {
  const { data } = await apiClient.post<ApiEnvelope<AppCredential>>(`/applications/${appId}/credentials/${credId}/disable`);
  return data.data;
}
export async function revokeAppCredential(appId: string, credId: string): Promise<AppCredential> {
  const { data } = await apiClient.post<ApiEnvelope<AppCredential>>(`/applications/${appId}/credentials/${credId}/revoke`);
  return data.data;
}
export async function rotateAppCredential(appId: string, credId: string): Promise<AppCredentialWithSecret> {
  const { data } = await apiClient.post<ApiEnvelope<AppCredentialWithSecret>>(`/applications/${appId}/credentials/${credId}/rotate`);
  return data.data;
}
