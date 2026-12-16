<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import * as auditApi from "../api/audit";
import type { AuditEvent } from "../api/types";

const rows = ref<AuditEvent[]>([]);
const loading = ref(false);
const q = reactive<{ action: string; outcome: string; subject_user_id: string; target_user_id: string; limit: number; offset: number; range: [Date, Date] | null; total: number }>({ action: "", outcome: "", subject_user_id: "", target_user_id: "", limit: 20, offset: 0, range: null, total: 0 });

async function load() {
  loading.value = true;
  try {
    const params: Record<string, string | number> = { limit: q.limit, offset: q.offset };
    if (q.action) params.action = q.action;
    if (q.outcome) params.outcome = q.outcome;
    if (q.subject_user_id) params.subject_user_id = q.subject_user_id;
    if (q.target_user_id) params.target_user_id = q.target_user_id;
    if (q.range?.[0]) params.occurred_from = q.range[0].toISOString();
    if (q.range?.[1]) params.occurred_to = q.range[1].toISOString();
    const r = await auditApi.listAuditEvents(params);
    rows.value = r.items; q.total = r.total;
  } finally {
    loading.value = false;
  }
}

function search() { q.offset = 0; void load(); }
function reset() { q.action = ""; q.outcome = ""; q.subject_user_id = ""; q.target_user_id = ""; q.range = null; q.offset = 0; void load(); }
function prev() { q.offset = Math.max(0, q.offset - q.limit); void load(); }
function next() { q.offset = q.offset + q.limit; void load(); }
function onLimitChange() { q.offset = 0; void load(); }

onMounted(load);
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2>审计日志</h2>
        <p class="page-desc">查看关键操作的审计记录</p>
      </div>
      <el-button @click="load">刷新</el-button>
    </div>

    <el-form :inline="true" label-width="70px" class="toolbar" style="margin-bottom:8px;">
      <el-form-item label="action"><el-input v-model="q.action" clearable style="width:180px" /></el-form-item>
      <el-form-item label="outcome"><el-input v-model="q.outcome" clearable style="width:140px" /></el-form-item>
      <el-form-item label="subject"><el-input v-model="q.subject_user_id" clearable style="width:220px" /></el-form-item>
      <el-form-item label="target"><el-input v-model="q.target_user_id" clearable style="width:220px" /></el-form-item>
      <el-form-item label="时间">
        <el-date-picker v-model="q.range" type="datetimerange" range-separator="-" start-placeholder="开始时间" end-placeholder="结束时间" style="width:360px" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
      </el-form-item>
    </el-form>

    <el-table :data="rows" v-loading="loading" stripe size="small">
      <el-table-column prop="occurred_at" label="时间" min-width="180" />
      <el-table-column prop="action" label="action" min-width="140" />
      <el-table-column label="outcome" width="100">
        <template #default="{ row }">
          <el-tag :type="row.outcome === 'success' ? 'success' : (row.outcome === 'failure' ? 'danger' : 'info')" size="small">{{ row.outcome }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="subject_user_id" label="subject_user_id" min-width="220" />
      <el-table-column prop="target_user_id" label="target_user_id" min-width="220" />
      <el-table-column prop="detail" label="detail" min-width="220" show-overflow-tooltip />
    </el-table>

    <div class="pager">
      <span>每页</span>
      <el-select v-model="q.limit" style="width:90px" @change="onLimitChange">
        <el-option :value="20" label="20" />
        <el-option :value="50" label="50" />
        <el-option :value="100" label="100" />
      </el-select>
      <el-button :disabled="q.offset===0 || loading" @click="prev">上一页</el-button>
      <el-button :disabled="rows.length < q.limit || loading" @click="next">下一页</el-button>
      <span class="total">共 {{ q.total }} 条 / 本页 {{ rows.length }} 条</span>
    </div>
  </div>
</template>
