<script setup lang="ts">
import { useAuthStore } from "../stores/auth";

const auth = useAuthStore();
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2>概览</h2>
        <p class="page-desc">当前登录信息与在 Authora 系统内的权限</p>
      </div>
    </div>

    <el-row :gutter="16">
      <el-col :span="10">
        <el-card shadow="never" header="当前用户">
          <el-descriptions :column="1" size="default">
            <el-descriptions-item label="用户名">{{ auth.user?.username }}</el-descriptions-item>
            <el-descriptions-item label="显示名">{{ auth.user?.display_name }}</el-descriptions-item>
            <el-descriptions-item label="状态">
              <el-tag :type="auth.user?.status === 'active' ? 'success' : 'info'" size="small">{{ auth.user?.status }}</el-tag>
            </el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
      <el-col :span="14">
        <el-card shadow="never" header="Authora 权限">
          <el-table v-if="auth.permissions.length" :data="auth.permissions" stripe size="small">
            <el-table-column prop="resource_code" label="resource" />
            <el-table-column prop="action_code" label="action" />
          </el-table>
          <el-empty v-else description="当前无权限" :image-size="80" />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>
