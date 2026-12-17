<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import * as authApi from "../api/auth";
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
  if (route.path.startsWith("/roles")) return "/roles";
  if (route.path.startsWith("/audit-logs")) return "/audit-logs";
  if (route.path.startsWith("/sessions")) return "/sessions";
  return "/";
});
const pageTitle = computed(() => {
  if (route.path.startsWith("/applications/")) return "应用详情";
  const map: Record<string, string> = { "/": "概览", "/users": "用户管理", "/applications": "应用管理", "/actions": "动作管理", "/roles": "角色管理", "/audit-logs": "审计日志", "/sessions": "我的会话" };
  return map[route.path] || "Authora";
});

const showChangePassword = ref(false);
const changeForm = reactive({ current_password: "", new_password: "", confirm_password: "" });
const changing = ref(false);

function openChangePassword() {
  changeForm.current_password = "";
  changeForm.new_password = "";
  changeForm.confirm_password = "";
  showChangePassword.value = true;
}

async function submitChangePassword() {
  if (!changeForm.current_password || !changeForm.new_password) {
    ElMessage.error("请填写当前密码和新密码");
    return;
  }
  if (changeForm.new_password.length < 8) {
    ElMessage.error("新密码至少 8 位");
    return;
  }
  if (changeForm.new_password !== changeForm.confirm_password) {
    ElMessage.error("两次输入的新密码不一致");
    return;
  }
  changing.value = true;
  try {
    await authApi.changePassword(changeForm.current_password, changeForm.new_password);
    ElMessage.success("密码已修改，请重新登录");
    showChangePassword.value = false;
    auth.clearSession();
    await router.replace("/login");
  } catch (e: any) {
    const msg = e?.response?.data?.message || "修改密码失败";
    ElMessage.error(msg);
  } finally {
    changing.value = false;
  }
}

async function onLogout() {
  await auth.logout();
  await router.replace("/login");
}
</script>

<template>
  <el-container style="min-height: 100vh;">
    <el-aside width="220px" class="aside">
      <div class="brand">
        <div class="brand-title">Authora</div>
        <div class="brand-sub">统一身份与授权</div>
      </div>
      <el-menu :default-active="active" :default-openeds="canRBAC ? ['rbac'] : []" router class="menu">
        <el-menu-item index="/">概览</el-menu-item>
        <el-menu-item v-if="canUser" index="/users">用户管理</el-menu-item>
        <el-sub-menu v-if="canRBAC" index="rbac">
          <template #title>权限管理</template>
          <el-menu-item index="/applications">应用管理</el-menu-item>
          <el-menu-item index="/actions">动作管理</el-menu-item>
          <el-menu-item index="/roles">角色管理</el-menu-item>
        </el-sub-menu>
        <el-menu-item v-if="canAudit" index="/audit-logs">审计日志</el-menu-item>
        <el-menu-item index="/sessions">我的会话</el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div>
          <div class="header-title">{{ pageTitle }}</div>
          <div class="header-sub">Authora 管理控制台</div>
        </div>
        <div class="header-right">
          <span class="user-name">{{ auth.user?.display_name }} <span class="user-id">({{ auth.user?.username }})</span></span>
          <el-button size="small" @click="openChangePassword">修改密码</el-button>
          <el-button size="small" @click="onLogout">退出登录</el-button>
        </div>
      </el-header>
      <el-main class="main">
        <div class="content-card">
          <RouterView />
        </div>
      </el-main>
    </el-container>

    <el-dialog v-model="showChangePassword" title="修改密码" width="420px">
      <el-form label-width="90px">
        <el-form-item label="当前密码">
          <el-input v-model="changeForm.current_password" type="password" show-password autocomplete="current-password" />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="changeForm.new_password" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item label="确认新密码">
          <el-input v-model="changeForm.confirm_password" type="password" show-password autocomplete="new-password" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showChangePassword = false">取消</el-button>
        <el-button type="primary" :loading="changing" @click="submitChangePassword">确认修改</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<style scoped>
.aside { background: #1f2937; color: #e5e7eb; }
.brand { padding: 20px 16px; border-bottom: 1px solid rgba(255,255,255,0.08); }
.brand-title { font-size: 20px; font-weight: 700; color: #fff; }
.brand-sub { margin-top: 4px; font-size: 12px; color: #9ca3af; }
.menu { border-right: none; background: transparent; }
.menu :deep(.el-menu-item) { color: #cbd5e1; }
.menu :deep(.el-menu-item.is-active) { background: #111827; color: #fff; }
.menu :deep(.el-menu-item:hover) { background: #374151; }
.menu :deep(.el-sub-menu__title) { color: #cbd5e1; }
.menu :deep(.el-sub-menu__title:hover) { background: #374151; }
.menu :deep(.el-sub-menu .el-menu) { background: transparent; }
.header { display:flex; align-items:center; justify-content:space-between; background:#fff; border-bottom:1px solid #e5e7eb; height:64px; }
.header-title { font-size:16px; font-weight:600; color:#111827; }
.header-sub { font-size:12px; color:#6b7280; margin-top:2px; }
.header-right { display:flex; gap:10px; align-items:center; }
.user-name { color:#374151; font-size:14px; margin-right:8px; }
.user-id { color:#6b7280; }
.main { padding:20px; }
.content-card { background:#fff; border:1px solid #e5e7eb; border-radius:10px; padding:20px; min-height: calc(100vh - 140px); }
</style>
