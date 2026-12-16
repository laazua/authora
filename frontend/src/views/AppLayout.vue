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
  if (route.path.startsWith("/audit-logs")) return "/audit-logs";
  if (route.path.startsWith("/sessions")) return "/sessions";
  return "/";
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
    <el-aside width="220px" style="border-right: 1px solid #eee;">
      <div style="padding: 16px; font-weight: 700;">Authora</div>
      <el-menu :default-active="active" router>
        <el-menu-item index="/">首页</el-menu-item>
        <el-menu-item v-if="canUser" index="/users">用户管理</el-menu-item>
        <el-menu-item v-if="canRBAC" index="/applications">应用管理</el-menu-item>
        <el-menu-item v-if="canRBAC" index="/actions">动作管理</el-menu-item>
        <el-menu-item v-if="canAudit" index="/audit-logs">审计日志</el-menu-item>
        <el-menu-item index="/sessions">我的会话</el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header style="display:flex; align-items:center; justify-content:space-between; border-bottom:1px solid #eee;">
        <div>{{ auth.user?.display_name }} ({{ auth.user?.username }})</div>
        <div style="display:flex; gap:8px;">
          <el-button size="small" @click="openChangePassword">修改密码</el-button>
          <el-button size="small" @click="onLogout">退出登录</el-button>
        </div>
      </el-header>
      <el-main>
        <RouterView />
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
