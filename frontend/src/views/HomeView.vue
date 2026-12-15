<script setup lang="ts">
import { useAuthStore } from "../stores/auth";

const auth = useAuthStore();
</script>

<template>
  <div>
    <h2 style="margin-top:0;">概览</h2>
    <el-descriptions title="当前用户" :column="1" border>
      <el-descriptions-item label="用户名">{{ auth.user?.username }}</el-descriptions-item>
      <el-descriptions-item label="显示名">{{ auth.user?.display_name }}</el-descriptions-item>
      <el-descriptions-item label="状态">{{ auth.user?.status }}</el-descriptions-item>
    </el-descriptions>

    <h3 style="margin-top:24px;">Authora 权限</h3>
    <el-table :data="auth.permissions" border size="small" style="max-width: 600px;">
      <el-table-column prop="resource_code" label="resource" />
      <el-table-column prop="action_code" label="action" />
    </el-table>
    <el-empty v-if="!auth.permissions.length" description="当前无权限" />
  </div>
</template>
