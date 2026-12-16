<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { ElMessage, ElMessageBox } from "element-plus";
import * as authApi from "../api/auth";
import type { SessionView } from "../api/auth";
import { useAuthStore } from "../stores/auth";

const auth = useAuthStore();
const router = useRouter();
const rows = ref<SessionView[]>([]);
const loading = ref(false);

async function load() {
  loading.value = true;
  try {
    rows.value = await authApi.listMySessions();
  } finally {
    loading.value = false;
  }
}

async function revokeOne(row: SessionView) {
  const label = row.is_current ? "当前会话（将退出登录）" : "该会话";
  await ElMessageBox.confirm(`确认踢下线${label}？`, "提示", { type: "warning" });
  await authApi.revokeMySession(row.id);
  ElMessage.success("会话已下线");
  if (row.is_current) {
    auth.clearSession();
    await router.replace("/login");
    return;
  }
  await load();
}

async function revokeOthers() {
  await ElMessageBox.confirm("确认踢掉除当前会话外的其他所有会话？", "提示", { type: "warning" });
  const n = await authApi.revokeOtherSessions();
  ElMessage.success(`已踢掉 ${n} 个会话`);
  await load();
}

onMounted(load);
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2>我的会话</h2>
        <p class="page-desc">查看并管理当前账号的登录会话</p>
      </div>
      <div style="display:flex; gap:8px;">
        <el-button @click="load">刷新</el-button>
        <el-button type="warning" plain @click="revokeOthers">踢掉其他会话</el-button>
      </div>
    </div>

    <el-table :data="rows" v-loading="loading" stripe>
      <el-table-column prop="id" label="会话ID" min-width="260" show-overflow-tooltip />
      <el-table-column label="当前" width="90">
        <template #default="{ row }">
          <el-tag v-if="row.is_current" type="success" size="small">当前</el-tag>
          <span v-else style="color:#909399;">-</span>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" min-width="180" />
      <el-table-column prop="last_used_at" label="最近使用" min-width="180" />
      <el-table-column label="操作" width="120">
        <template #default="{ row }">
          <el-button size="small" type="danger" plain @click="revokeOne(row)">下线</el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>
