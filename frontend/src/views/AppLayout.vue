<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useAuthStore } from "../stores/auth";
import { hasPermission } from "../utils/permission";

const auth = useAuthStore();
const router = useRouter();
const route = useRoute();

const canUser = computed(() => hasPermission(auth.permissions, "user", "manage"));
const canRBAC = computed(() => hasPermission(auth.permissions, "rbac", "manage"));
const canAudit = computed(() => hasPermission(auth.permissions, "audit", "read"));
const active = computed(() => {
  if (route.path.startsWith("/applications")) return "/applications";
  if (route.path.startsWith("/users")) return "/users";
  if (route.path.startsWith("/actions")) return "/actions";
  if (route.path.startsWith("/audit-logs")) return "/audit-logs";
  return "/";
});

async function onLogout() {
  await auth.logout();
  await router.replace("/login");
}
</script>

<template>
  <el-container style="min-height: 100vh;">
    <el-aside width="220px" style="border-right: 1px solid #eee;">
      <div style="padding: 16px; font-weight: 700;">Authora</div>
      <el-menu :default-active="active" router>
        <el-menu-item index="/">首页</el-menu-item>
        <el-menu-item v-if="canUser" index="/users">用户管理</el-menu-item>
        <el-menu-item v-if="canRBAC" index="/applications">应用管理</el-menu-item>
        <el-menu-item v-if="canRBAC" index="/actions">动作管理</el-menu-item>
        <el-menu-item v-if="canAudit" index="/audit-logs">审计日志</el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header style="display:flex; align-items:center; justify-content:space-between; border-bottom:1px solid #eee;">
        <div>{{ auth.user?.display_name }} ({{ auth.user?.username }})</div>
        <el-button size="small" @click="onLogout">退出登录</el-button>
      </el-header>
      <el-main>
        <RouterView />
      </el-main>
    </el-container>
  </el-container>
</template>
