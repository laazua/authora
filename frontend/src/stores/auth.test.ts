import { beforeEach, describe, expect, it, vi } from "vitest";
import { createPinia, setActivePinia } from "pinia";

const api = {
  login: vi.fn(),
  refresh: vi.fn(),
  logout: vi.fn(),
  fetchMe: vi.fn(),
  fetchMyPermissions: vi.fn(),
};
vi.mock("../api/auth", () => api);
vi.mock("../api/client", () => ({ configureAuthClient: vi.fn(), apiClient: { interceptors: { request: { use: vi.fn() }, response: { use: vi.fn() } } } }));

function mockStorage() {
  const store = new Map<string, string>();
  return {
    getItem: (k: string) => store.get(k) ?? null,
    setItem: (k: string, v: string) => void store.set(k, v),
    removeItem: (k: string) => void store.delete(k),
    clear: () => void store.clear(),
  };
}

describe("auth store", () => {
  beforeEach(() => {
    vi.resetModules();
    vi.clearAllMocks();
    setActivePinia(createPinia());
    // @ts-expect-error test stub
    globalThis.localStorage = mockStorage();
    // @ts-expect-error test stub
    globalThis.window = { location: { pathname: "/", href: "" } };
  });

  it("login stores refresh token and loads context", async () => {
    api.login.mockResolvedValue({ access_token: "a1", refresh_token: "r1" });
    api.fetchMe.mockResolvedValue({ id: "u1", username: "admin", display_name: "Admin", status: "active" });
    api.fetchMyPermissions.mockResolvedValue([{ resource_code: "user", action_code: "manage" }]);
    const { useAuthStore } = await import("./auth");
    const store = useAuthStore();
    await store.login("admin", "pw");
    expect(store.accessToken).toBe("a1");
    expect(store.refreshToken).toBe("r1");
    expect(localStorage.getItem("authora.refresh_token")).toBe("r1");
    expect(store.user?.username).toBe("admin");
    expect(store.permissions).toHaveLength(1);
    expect(store.isAuthenticated).toBe(true);
  });

  it("refresh failure clears session", async () => {
    localStorage.setItem("authora.refresh_token", "stale");
    api.refresh.mockRejectedValue(new Error("401"));
    const { useAuthStore } = await import("./auth");
    const store = useAuthStore();
    const token = await store.refreshSession();
    expect(token).toBeNull();
    expect(store.accessToken).toBeNull();
    expect(store.refreshToken).toBeNull();
    expect(localStorage.getItem("authora.refresh_token")).toBeNull();
    expect(store.isAuthenticated).toBe(false);
  });

  it("bootstrap restores session when refresh succeeds", async () => {
    localStorage.setItem("authora.refresh_token", "r0");
    api.refresh.mockResolvedValue({ access_token: "a2", refresh_token: "r2" });
    api.fetchMe.mockResolvedValue({ id: "u1", username: "admin", display_name: "Admin", status: "active" });
    api.fetchMyPermissions.mockResolvedValue([]);
    const { useAuthStore } = await import("./auth");
    const store = useAuthStore();
    await store.bootstrap();
    expect(store.accessToken).toBe("a2");
    expect(store.user?.id).toBe("u1");
    expect(store.ready).toBe(true);
  });

  it("logout clears session even when api fails", async () => {
    api.login.mockResolvedValue({ access_token: "a1", refresh_token: "r1" });
    api.fetchMe.mockResolvedValue({ id: "u1", username: "admin", display_name: "Admin", status: "active" });
    api.fetchMyPermissions.mockResolvedValue([]);
    api.logout.mockRejectedValue(new Error("network"));
    const { useAuthStore } = await import("./auth");
    const store = useAuthStore();
    await store.login("admin", "pw");
    await store.logout();
    expect(store.accessToken).toBeNull();
    expect(localStorage.getItem("authora.refresh_token")).toBeNull();
  });
});
