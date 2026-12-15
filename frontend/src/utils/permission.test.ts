import { describe, expect, it } from "vitest";
import { canAccessRoute, hasPermission } from "./permission";

const perms = [
  { resource_code: "user", action_code: "manage" },
  { resource_code: "rbac", action_code: "manage" },
];

describe("hasPermission", () => {
  it("returns true when permission exists", () => {
    expect(hasPermission(perms, "user", "manage")).toBe(true);
  });
  it("returns false when permission missing", () => {
    expect(hasPermission([{ resource_code: "user", action_code: "manage" }], "rbac", "manage")).toBe(false);
  });
});

describe("canAccessRoute", () => {
  it("allows public route", () => {
    expect(canAccessRoute({ isAuthenticated: false, permissions: [], requiresAuth: false })).toBe("ok");
  });
  it("redirects unauthenticated protected route to login", () => {
    expect(canAccessRoute({ isAuthenticated: false, permissions: [], requiresAuth: true })).toBe("login");
  });
  it("denies authenticated user without required permission", () => {
    expect(
      canAccessRoute({
        isAuthenticated: true,
        permissions: [{ resource_code: "user", action_code: "manage" }],
        requiresAuth: true,
        permission: { resource: "rbac", action: "manage" },
      }),
    ).toBe("denied");
  });
  it("allows authenticated user with required permission", () => {
    expect(
      canAccessRoute({
        isAuthenticated: true,
        permissions: perms,
        requiresAuth: true,
        permission: { resource: "rbac", action: "manage" },
      }),
    ).toBe("ok");
  });
});
