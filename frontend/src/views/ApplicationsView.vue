<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import * as rbac from "../api/rbac";
import type { Application } from "../api/types";

const rows = ref<Application[]>([]);
const loading = ref(false);
const dialog = ref(false);
const editing = ref<Application | null>(null);
const form = reactive({ code: "", name: "" });

async function load() {
  loading.value = true;
  try { rows.value = await rbac.listApplications({ limit: 100 }); } finally { loading.value = false; }
}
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
    <div style="display:flex; justify-content:space-between; margin-bottom:12px;">
      <h2 style="margin:0;">应用管理</h2>
      <el-button type="primary" @click="openCreate">新建应用</el-button>
    </div>
    <el-table :data="rows" v-loading="loading" border>
      <el-table-column prop="code" label="code" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="status" label="状态" width="100" />
      <el-table-column label="操作" width="320">
        <template #default="{ row }">
          <el-button size="small" @click="$router.push(`/applications/${row.id}`)">详情</el-button>
          <el-button size="small" @click="openEdit(row)">编辑</el-button>
          <el-button size="small" :type="row.status==='active'?'warning':'success'" @click="toggle(row)">
            {{ row.status === 'active' ? '禁用' : '启用' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>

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
