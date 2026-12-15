import type { PermissionCode } from "../api/auth";

export type RoutePermission = { resource: string; action: string };

export function hasPermission(
  permissions: PermissionCode[],
  resource: string,
  action: string,
): boolean {
  return permissions.some((p) => p.resource_code === resource && p.action_code === action);
}

export function canAccessRoute(opts: {
  isAuthenticated: boolean;
  permissions: PermissionCode[];
  requiresAuth: boolean;
  permission?: RoutePermission;
}): "ok" | "login" | "denied" {
  if (!opts.requiresAuth) return "ok";
  if (!opts.isAuthenticated) return "login";
  if (opts.permission && !hasPermission(opts.permissions, opts.permission.resource, opts.permission.action)) {
    return "denied";
  }
  return "ok";
}
