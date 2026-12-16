import { apiClient } from "./client";
import type { ApiEnvelope, AuditEvent, PageResult } from "./types";

export type AuditQuery = {
  action?: string;
  outcome?: string;
  subject_user_id?: string;
  target_user_id?: string;
  occurred_from?: string;
  occurred_to?: string;
  limit?: number;
  offset?: number;
};

export async function listAuditEvents(q: AuditQuery = {}): Promise<PageResult<AuditEvent>> {
  const { data } = await apiClient.get<ApiEnvelope<AuditEvent[]>>("/audit-events", { params: q });
  return { items: data.data ?? [], total: data.meta?.total ?? 0 };
}
