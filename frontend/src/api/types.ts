export type ApiEnvelope<T> = {
  code: string;
  message: string;
  data: T;
  meta?: { total?: number };
};

export type PageResult<T> = { items: T[]; total: number };

export type PageQuery = {
  limit?: number;
  offset?: number;
  q?: string;
  status?: string;
};

export type User = {
  id: string;
  username: string;
  display_name: string;
  status: "active" | "disabled";
  last_login_at?: string | null;
  created_at: string;
  updated_at: string;
};

export type Application = {
  id: string;
  code: string;
  name: string;
  status: "active" | "disabled";
  created_at: string;
  updated_at: string;
};

export type Resource = {
  id: string;
  application_id: string;
  code: string;
  name: string;
  status: "active" | "disabled";
  created_at: string;
  updated_at: string;
};

export type Action = {
  id: string;
  code: string;
  name: string;
  status: "active" | "disabled";
  created_at: string;
  updated_at: string;
};

export type Permission = {
  id: string;
  application_id: string;
  resource_id: string;
  action_id: string;
  created_at: string;
};

export type Role = {
  id: string;
  application_id: string;
  code: string;
  name: string;
  status: "active" | "disabled";
  created_at: string;
  updated_at: string;
};

export type RolePermission = {
  id: string;
  role_id: string;
  permission_id: string;
  created_at: string;
};

export type UserRoleAssignment = {
  id: string;
  user_id: string;
  role_id: string;
  created_at: string;
};

export type AuditEvent = {
  id: string;
  action: string;
  outcome: string;
  subject_user_id?: string | null;
  target_user_id?: string | null;
  session_id?: string | null;
  detail: string;
  occurred_at: string;
};

export type AppCredential = {
  id: string;
  application_id: string;
  client_id: string;
  name?: string | null;
  description?: string | null;
  status: "active" | "disabled" | "revoked";
  created_at: string;
  updated_at: string;
  revoked_at?: string | null;
  last_used_at?: string | null;
};

export type AppCredentialWithSecret = {
  credential: AppCredential;
  client_secret: string;
};
