<script setup lang="ts">
import { onMounted, reactive, ref, watch } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import * as usersApi from "../api/users";
import * as rbac from "../api/rbac";
import type { Application, Role, User, UserRoleAssignment } from "../api/types";

const users = ref<User[]>([]);
const loading = ref(false);
const page = reactive({ limit: 20, offset: 0, total: 0 });
const keyword = ref("");
const statusFilter = ref("");

const drawer = ref(false);
const current = ref<User | null>(null);
const assignments = ref<UserRoleAssignment[]>([]);
const rolesLoading = ref(false);
const assignPage = reactive({ limit: 20, offset: 0, total: 0 });

const apps = ref<Application[]>([]);
const roles = ref<Role[]>([]);
const roleName = ref<Record<string, string>>({});
const selectedAppId = ref("");
const selectedRoleId = ref("");

const createDialog = ref(false);
const createForm = reactive({ username: "", display_name: "", password: "" });
const resetDialog = ref(false);
const resetTarget = ref<User | null>(null);
const resetPasswordValue = ref("");

async function loadUsers() {
  loading.value = true;
  try {
    const r = await usersApi.listUsers({ limit: page.limit, offset: page.offset, q: keyword.value.trim() || undefined, status: statusFilter.value || undefined });
    users.value = r.items; page.total = r.total;
  } finally {
    loading.value = false;
  }
}
function prevUsers() { page.offset = Math.max(0, page.offset - page.limit); void loadUsers(); }
function nextUsers() { page.offset = page.offset + page.limit; void loadUsers(); }
function onUsersLimitChange() { page.offset = 0; void loadUsers(); }
function searchUsers() { page.offset = 0; void loadUsers(); }

async function toggleStatus(row: User) {
  const action = row.status === "active" ? "禁用" : "启用";
  await ElMessageBox.confirm(`确认${action}用户 ${row.username}？`, "确认");
  if (row.status === "active") await usersApi.disableUser(row.id);
  else await usersApi.enableUser(row.id);
  ElMessage.success(`${action}成功`);
  await loadUsers();
  if (current.value?.id === row.id) current.value = await usersApi.getUser(row.id);
}

async function openRoles(row: User) {
  current.value = row;
  drawer.value = true;
  assignPage.offset = 0;
  await Promise.all([loadAssignments(), loadApps()]);
}

async function loadAssignments() {
  if (!current.value) return;
  rolesLoading.value = true;
  try {
    const r = await usersApi.listUserRoles(current.value.id, { limit: assignPage.limit, offset: assignPage.offset });
    assignments.value = r.items; assignPage.total = r.total;
  } finally {
    rolesLoading.value = false;
  }
}
function prevAssign() { assignPage.offset = Math.max(0, assignPage.offset - assignPage.limit); void loadAssignments(); }
function nextAssign() { assignPage.offset = assignPage.offset + assignPage.limit; void loadAssignments(); }
function onAssignLimitChange() { assignPage.offset = 0; void loadAssignments(); }

async function listAll<T>(fetch: (q: { limit: number; offset: number }) => Promise<{ items: T[]; total: number }>): Promise<T[]> {
  const limit = 100; let offset = 0; const out: T[] = [];
  for (;;) {
    const batch = await fetch({ limit, offset });
    out.push(...batch.items);
    if (batch.items.length < limit) return out;
    offset += limit;
  }
}

async function loadApps() {
  if (apps.value.length) return;
  apps.value = await listAll<Application>((q) => rbac.listApplications(q));
  const entries = await Promise.all(apps.value.map((a) => listAll<Role>((q) => rbac.listRoles(a.id, q))));
  const map: Record<string, string> = {};
  entries.flat().forEach((r) => { map[r.id] = `${r.name} (${r.code})`; });
  roleName.value = map;
}

watch(selectedAppId, async (appId) => {
  selectedRoleId.value = "";
  roles.value = appId ? await listAll<Role>((q) => rbac.listRoles(appId, q)) : [];
});

async function assignRole() {
  if (!current.value || !selectedRoleId.value) return;
  await usersApi.assignUserRole(current.value.id, selectedRoleId.value);
  ElMessage.success("分配成功");
  selectedRoleId.value = "";
  await loadAssignments();
}

async function revokeRole(roleId: string) {
  if (!current.value) return;
  await usersApi.revokeUserRole(current.value.id, roleId);
  ElMessage.success("已撤销");
  await loadAssignments();
}

function openCreate() {
  createForm.username = "";
  createForm.display_name = "";
  createForm.password = "";
  createDialog.value = true;
}

async function submitCreate() {
  await usersApi.createUser({ ...createForm });
  ElMessage.success("用户已创建");
  createDialog.value = false;
  await loadUsers();
}

function openReset(row: User) {
  resetTarget.value = row;
  resetPasswordValue.value = "";
  resetDialog.value = true;
}

async function submitReset() {
  if (!resetTarget.value) return;
  await usersApi.resetPassword(resetTarget.value.id, resetPasswordValue.value);
  ElMessage.success("密码已重置（该用户会话已撤销）");
  resetDialog.value = false;
}

onMounted(loadUsers);
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2>用户管理</h2>
        <p class="page-desc">管理平台用户、状态与角色分配</p>
      </div>
      <div style="display:flex; gap:8px;">
        <el-button @click="loadUsers">刷新</el-button>
        <el-button type="primary" @click="openCreate">新建用户</el-button>
      </div>
    </div>

    <div class="toolbar">
      <el-input v-model="keyword" placeholder="搜索用户名/显示名" clearable style="width:260px;" @keyup.enter="searchUsers" @clear="searchUsers" />
      <el-select v-model="statusFilter" placeholder="状态" clearable style="width:140px;" @change="searchUsers" @clear="searchUsers">
        <el-option label="启用" value="active" />
        <el-option label="禁用" value="disabled" />
      </el-select>
      <el-button type="primary" @click="searchUsers">搜索</el-button>
    </div>

    <el-table :data="users" v-loading="loading" stripe>
      <el-table-column prop="username" label="用户名" min-width="140" />
      <el-table-column prop="display_name" label="显示名" min-width="140" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">{{ row.status === 'active' ? '启用' : '禁用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="340">
        <template #default="{ row }">
          <el-button size="small" @click="openRoles(row)">角色</el-button>
          <el-button size="small" @click="openReset(row)">重置密码</el-button>
          <el-button size="small" :type="row.status === 'active' ? 'warning' : 'success'" plain @click="toggleStatus(row)">
            {{ row.status === "active" ? "禁用" : "启用" }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    <div class="pager">
      <span>每页</span>
      <el-select v-model="page.limit" style="width:90px" @change="onUsersLimitChange">
        <el-option :value="20" label="20" />
        <el-option :value="50" label="50" />
        <el-option :value="100" label="100" />
      </el-select>
      <el-button :disabled="page.offset===0 || loading" @click="prevUsers">上一页</el-button>
      <el-button :disabled="users.length < page.limit || loading" @click="nextUsers">下一页</el-button>
      <span class="total">共 {{ page.total }} 条 / 本页 {{ users.length }} 条</span>
    </div>

    <el-dialog v-model="createDialog" title="新建用户" width="420px">
      <el-form label-width="80px">
        <el-form-item label="用户名"><el-input v-model="createForm.username" /></el-form-item>
        <el-form-item label="显示名"><el-input v-model="createForm.display_name" /></el-form-item>
        <el-form-item label="初始密码"><el-input v-model="createForm.password" type="password" show-password /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialog=false">取消</el-button>
        <el-button type="primary" @click="submitCreate">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="resetDialog" :title="resetTarget ? `重置密码 - ${resetTarget.username}` : '重置密码'" width="420px">
      <el-form label-width="80px">
        <el-form-item label="新密码"><el-input v-model="resetPasswordValue" type="password" show-password /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="resetDialog=false">取消</el-button>
        <el-button type="primary" @click="submitReset">确认重置</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="drawer" :title="current ? `用户角色 - ${current.username}` : '用户角色'" size="520px">
      <div v-if="current">
        <p>状态：<el-tag :type="current.status === 'active' ? 'success' : 'info'" size="small">{{ current.status === 'active' ? '启用' : '禁用' }}</el-tag></p>
        <h4>分配角色</h4>
        <div style="display:flex; gap:8px; margin-bottom:12px; flex-wrap:wrap;">
          <el-select v-model="selectedAppId" placeholder="选择应用" style="width:180px;" filterable>
            <el-option v-for="a in apps" :key="a.id" :label="`${a.name} (${a.code})`" :value="a.id" />
          </el-select>
          <el-select v-model="selectedRoleId" placeholder="选择角色" style="width:180px;" :disabled="!selectedAppId" filterable>
            <el-option v-for="r in roles" :key="r.id" :label="`${r.name} (${r.code})`" :value="r.id" />
          </el-select>
          <el-button type="primary" :disabled="!selectedRoleId" @click="assignRole">分配</el-button>
        </div>

        <h4>已分配角色</h4>
        <el-table :data="assignments" v-loading="rolesLoading" size="small" stripe>
          <el-table-column label="角色" min-width="260">
            <template #default="{ row }">{{ roleName[row.role_id] || row.role_id }}</template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button size="small" type="danger" plain @click="revokeRole(row.role_id)">撤销</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="pager">
          <span>每页</span>
          <el-select v-model="assignPage.limit" style="width:90px" @change="onAssignLimitChange">
            <el-option :value="20" label="20" />
            <el-option :value="50" label="50" />
            <el-option :value="100" label="100" />
          </el-select>
          <el-button :disabled="assignPage.offset===0 || rolesLoading" @click="prevAssign">上一页</el-button>
          <el-button :disabled="assignments.length < assignPage.limit || rolesLoading" @click="nextAssign">下一页</el-button>
          <span class="total">共 {{ assignPage.total }} 条 / 本页 {{ assignments.length }} 条</span>
        </div>
      </div>
    </el-drawer>
  </div>
</template>
