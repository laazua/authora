import { createRouter, createWebHistory } from "vue-router";
import { useAuthStore } from "../stores/auth";
import { canAccessRoute, type RoutePermission } from "../utils/permission";

declare module "vue-router" {
  interface RouteMeta {
    public?: boolean;
    requiresAuth?: boolean;
    permission?: RoutePermission;
  }
}

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/login",
      name: "login",
      component: () => import("../views/LoginView.vue"),
      meta: { public: true },
    },
    {
      path: "/",
      component: () => import("../views/AppLayout.vue"),
      meta: { requiresAuth: true },
      children: [
        { path: "", name: "home", component: () => import("../views/HomeView.vue") },
        {
          path: "users",
          name: "users",
          component: () => import("../views/UsersView.vue"),
          meta: { requiresAuth: true, permission: { resource: "user", action: "manage" } },
        },
        {
          path: "actions",
          name: "actions",
          component: () => import("../views/ActionsView.vue"),
          meta: { requiresAuth: true, permission: { resource: "rbac", action: "manage" } },
        },
        {
          path: "roles",
          name: "roles",
          component: () => import("../views/RolesView.vue"),
          meta: { requiresAuth: true, permission: { resource: "rbac", action: "manage" } },
        },
        {
          path: "applications",
          name: "applications",
          component: () => import("../views/ApplicationsView.vue"),
          meta: { requiresAuth: true, permission: { resource: "rbac", action: "manage" } },
        },
        {
          path: "applications/:appId",
          name: "application-detail",
          component: () => import("../views/ApplicationDetailView.vue"),
          meta: { requiresAuth: true, permission: { resource: "rbac", action: "manage" } },
        },
        {
          path: "audit-logs",
          name: "audit-logs",
          component: () => import("../views/AuditLogsView.vue"),
          meta: { requiresAuth: true, permission: { resource: "audit", action: "read" } },
        },
        {
          path: "sessions",
          name: "sessions",
          component: () => import("../views/SessionsView.vue"),
          meta: { requiresAuth: true },
        },
        {
          path: "forbidden",
          name: "forbidden",
          component: () => import("../views/AccessDeniedView.vue"),
          meta: { requiresAuth: true },
        },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});

router.beforeEach(async (to) => {
  const auth = useAuthStore();
  if (!auth.ready) await auth.bootstrap();

  if (to.name === "login" && auth.isAuthenticated) return { name: "home" };

  const requiresAuth = to.matched.some((r) => r.meta.requiresAuth);
  const perm = [...to.matched].reverse().find((r) => r.meta.permission)?.meta.permission;
  const decision = canAccessRoute({
    isAuthenticated: auth.isAuthenticated,
    permissions: auth.permissions,
    requiresAuth,
    permission: perm,
  });
  if (decision === "login") return { name: "login", query: { redirect: to.fullPath } };
  if (decision === "denied") return { name: "forbidden" };
});

export default router;
