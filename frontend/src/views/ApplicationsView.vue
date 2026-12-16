<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import * as rbac from "../api/rbac";
import type { Application } from "../api/types";

const rows = ref<Application[]>([]);
const loading = ref(false);
const page = reactive({ limit: 20, offset: 0, total: 0 });
const keyword = ref("");
const statusFilter = ref("");
const dialog = ref(false);
const editing = ref<Application | null>(null);
const form = reactive({ code: "", name: "" });

async function load() {
  loading.value = true;
  try {
    const r = await rbac.listApplications({ limit: page.limit, offset: page.offset, q: keyword.value.trim() || undefined, status: statusFilter.value || undefined });
    rows.value = r.items; page.total = r.total;
  } finally { loading.value = false; }
}
function prev() { page.offset = Math.max(0, page.offset - page.limit); void load(); }
function next() { page.offset = page.offset + page.limit; void load(); }
function onLimitChange() { page.offset = 0; void load(); }
function search() { page.offset = 0; void load(); }
function openCreate() { editing.value = null; form.code = ""; form.name = ""; dialog.value = true; }
function openEdit(row: Application) { editing.value = row; form.code = row.code; form.name = row.name; dialog.value = true; }
async function submit() {
  if (editing.value) await rbac.updateApplication(editing.value.id, { name: form.name });
  else await rbac.createApplication({ code: form.code, name: form.name });
  ElMessage.success("保存成功"); dialog.value = false; await load();
}
async function toggle(row: Application) {
  if (row.status === "active") await rbac.disableApplication(row.id); else await rbac.enableApplication(row.id);
  ElMessage.success("状态已更新"); await load();
}
onMounted(load);
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2>应用管理</h2>
        <p class="page-desc">管理接入 Authora 的应用与其授权模型</p>
      </div>
      <el-button type="primary" @click="openCreate">新建应用</el-button>
    </div>
    <div class="toolbar">
      <el-input v-model="keyword" placeholder="搜索 code/名称" clearable style="width:260px;" @keyup.enter="search" @clear="search" />
      <el-select v-model="statusFilter" placeholder="状态" clearable style="width:140px;" @change="search" @clear="search">
        <el-option label="启用" value="active" />
        <el-option label="禁用" value="disabled" />
      </el-select>
      <el-button type="primary" @click="search">搜索</el-button>
    </div>
    <el-table :data="rows" v-loading="loading" stripe>
      <el-table-column prop="code" label="Code" min-width="140" />
      <el-table-column prop="name" label="名称" min-width="160" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">{{ row.status === 'active' ? '启用' : '禁用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="320">
        <template #default="{ row }">
          <el-button size="small" @click="$router.push(`/applications/${row.id}`)">详情</el-button>
          <el-button size="small" @click="openEdit(row)">编辑</el-button>
          <el-button size="small" :type="row.status==='active'?'warning':'success'" plain @click="toggle(row)">
            {{ row.status === 'active' ? '禁用' : '启用' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    <div class="pager">
      <span>每页</span>
      <el-select v-model="page.limit" style="width:90px" @change="onLimitChange">
        <el-option :value="20" label="20" />
        <el-option :value="50" label="50" />
        <el-option :value="100" label="100" />
      </el-select>
      <el-button :disabled="page.offset===0 || loading" @click="prev">上一页</el-button>
      <el-button :disabled="rows.length < page.limit || loading" @click="next">下一页</el-button>
      <span class="total">共 {{ page.total }} 条 / 本页 {{ rows.length }} 条</span>
    </div>

    <el-dialog v-model="dialog" :title="editing ? '编辑应用' : '新建应用'" width="420px">
      <el-form label-width="80px">
        <el-form-item label="code" v-if="!editing"><el-input v-model="form.code" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog=false">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
