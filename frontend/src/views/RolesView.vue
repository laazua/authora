<script setup lang="ts">
import { onMounted, reactive, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import * as rbac from "../api/rbac";
import type { Application, Role } from "../api/types";

const router = useRouter();
const apps = ref<Application[]>([]);
const appId = ref("");
const rows = ref<Role[]>([]);
const loading = ref(false);
const dialog = ref(false);
const editing = ref<Role | null>(null);
const form = reactive({ code: "", name: "" });
const page = reactive({ limit: 20, offset: 0, total: 0 });
const keyword = ref("");
const statusFilter = ref("");

async function listAll<T>(fetch: (q: { limit: number; offset: number }) => Promise<{ items: T[]; total: number }>): Promise<T[]> {
  const limit = 100;
  let offset = 0;
  const out: T[] = [];
  for (;;) {
    const batch = await fetch({ limit, offset });
    out.push(...batch.items);
    if (batch.items.length < limit) return out;
    offset += limit;
  }
}

async function loadApps() {
  apps.value = await listAll<Application>((q) => rbac.listApplications(q));
  if (!appId.value && apps.value[0]) appId.value = apps.value[0].id;
}

async function load() {
  if (!appId.value) { rows.value = []; page.total = 0; return; }
  loading.value = true;
  try {
    const r = await rbac.listRoles(appId.value, { limit: page.limit, offset: page.offset, q: keyword.value.trim() || undefined, status: statusFilter.value || undefined });
    rows.value = r.items;
    page.total = r.total;
  } finally {
    loading.value = false;
  }
}

function prev() { page.offset = Math.max(0, page.offset - page.limit); void load(); }
function next() { page.offset = page.offset + page.limit; void load(); }
function onLimitChange() { page.offset = 0; void load(); }
function search() { page.offset = 0; void load(); }

function openCreate() { editing.value = null; form.code = ""; form.name = ""; dialog.value = true; }
function openEdit(row: Role) { editing.value = row; form.code = row.code; form.name = row.name; dialog.value = true; }
async function submit() {
  if (!appId.value) return;
  if (editing.value) await rbac.updateRole(editing.value.id, { name: form.name });
  else await rbac.createRole(appId.value, { code: form.code, name: form.name });
  ElMessage.success("保存成功");
  dialog.value = false;
  await load();
}
async function toggle(row: Role) {
  if (row.status === "active") await rbac.disableRole(row.id); else await rbac.enableRole(row.id);
  ElMessage.success("状态已更新");
  await load();
}
function goBind() {
  if (!appId.value) return;
  void router.push({ name: "application-detail", params: { appId: appId.value }, query: { tab: "roles" } });
}

watch(appId, () => { page.offset = 0; void load(); });
onMounted(async () => { await loadApps(); await load(); });
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2>角色管理</h2>
        <p class="page-desc">按应用管理角色（权限绑定在应用详情中配置）</p>
      </div>
      <el-button type="primary" :disabled="!appId" @click="openCreate">新建角色</el-button>
    </div>

    <div class="toolbar">
      <el-select v-model="appId" filterable placeholder="选择应用" style="width:260px;">
        <el-option v-for="a in apps" :key="a.id" :label="`${a.name} (${a.code})`" :value="a.id" />
      </el-select>
      <el-input v-model="keyword" placeholder="搜索 code/名称" clearable style="width:220px;" @keyup.enter="search" @clear="search" />
      <el-select v-model="statusFilter" placeholder="状态" clearable style="width:120px;" @change="search" @clear="search">
        <el-option label="启用" value="active" />
        <el-option label="禁用" value="disabled" />
      </el-select>
      <el-button type="primary" @click="search">搜索</el-button>
      <el-button :disabled="!appId" @click="goBind">权限绑定</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="code" label="Code" min-width="160" />
      <el-table-column prop="name" label="名称" min-width="180" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">{{ row.status === "active" ? "启用" : "禁用" }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="updated_at" label="更新时间" min-width="180" />
      <el-table-column label="操作" width="220">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link :type="row.status === 'active' ? 'warning' : 'success'" @click="toggle(row)">{{ row.status === "active" ? "禁用" : "启用" }}</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-button :disabled="page.offset===0" @click="prev">上一页</el-button>
      <el-select v-model="page.limit" style="width:110px;" @change="onLimitChange">
        <el-option :value="20" label="20/页" /><el-option :value="50" label="50/页" /><el-option :value="100" label="100/页" />
      </el-select>
      <el-button :disabled="(page.offset + rows.length) >= page.total" @click="next">下一页</el-button>
      <span class="total">共 {{ page.total }} 条 / 本页 {{ rows.length }} 条</span>
    </div>

    <el-dialog v-model="dialog" :title="editing ? '编辑角色' : '新建角色'" width="520px">
      <el-form label-width="90px">
        <el-form-item label="应用"><el-input :model-value="apps.find(a=>a.id===appId)?.name || appId" disabled /></el-form-item>
        <el-form-item label="Code"><el-input v-model="form.code" :disabled="!!editing" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog=false">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.pager { display:flex; align-items:center; gap:8px; margin-top:12px; }
.total { color:#64748b; font-size:13px; }
</style>
