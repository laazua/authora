<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { ElMessage, ElMessageBox } from "element-plus";
import * as rbac from "../api/rbac";
import type { Action, AppCredential, Application, Permission, Resource, Role, RolePermission } from "../api/types";

const route = useRoute();
const appId = computed(() => String(route.params.appId || ""));
const app = ref<Application | null>(null);
const tab = ref(typeof route.query.tab === "string" ? route.query.tab : "resources");

const resources = ref<Resource[]>([]);
const roles = ref<Role[]>([]);
const permissions = ref<Permission[]>([]);
const resourceOptions = ref<Resource[]>([]);
const actionOptions = ref<Action[]>([]);
const permissionOptions = ref<Permission[]>([]);
const resPage = reactive({ limit: 20, offset: 0, total: 0 });
const rolePage = reactive({ limit: 20, offset: 0, total: 0 });
const permPage = reactive({ limit: 20, offset: 0, total: 0 });
const resKeyword = ref("");
const resStatus = ref("");
const roleKeyword = ref("");
const roleStatus = ref("");
const credentials = ref<AppCredential[]>([]);
const credPage = reactive({ limit: 20, offset: 0, total: 0 });
const credKeyword = ref("");
const credStatus = ref("");
const secretDialog = ref(false);
const secretValue = ref("");
const secretClientId = ref("");
const secretTitle = ref("服务凭证密钥");
const credDialog = ref(false);
const credForm = reactive({ name: "", description: "" });

async function listAll<T>(fetch: (q: { limit: number; offset: number }) => Promise<{ items: T[]; total: number }>): Promise<T[]> {
  const limit = 100; let offset = 0; const out: T[] = [];
  for (;;) {
    const batch = await fetch({ limit, offset });
    out.push(...batch.items);
    if (batch.items.length < limit) return out;
    offset += limit;
  }
}

async function loadApp() { app.value = await rbac.getApplication(appId.value); }
async function loadResourceOptions() { resourceOptions.value = await listAll<Resource>((q) => rbac.listResources(appId.value, q)); }
async function loadActionOptions() { actionOptions.value = await listAll<Action>((q) => rbac.listActions(q)); }
async function loadPermissionOptions() { permissionOptions.value = await listAll<Permission>((q) => rbac.listPermissions(appId.value, q)); }
async function loadResources() { const r = await rbac.listResources(appId.value, { limit: resPage.limit, offset: resPage.offset, q: resKeyword.value.trim() || undefined, status: resStatus.value || undefined }); resources.value = r.items; resPage.total = r.total; }
async function loadRoles() { const r = await rbac.listRoles(appId.value, { limit: rolePage.limit, offset: rolePage.offset, q: roleKeyword.value.trim() || undefined, status: roleStatus.value || undefined }); roles.value = r.items; rolePage.total = r.total; }
async function loadPermissions() { const r = await rbac.listPermissions(appId.value, { limit: permPage.limit, offset: permPage.offset }); permissions.value = r.items; permPage.total = r.total; }
async function loadCredentials() { const r = await rbac.listAppCredentials(appId.value, { limit: credPage.limit, offset: credPage.offset, q: credKeyword.value.trim() || undefined, status: credStatus.value || undefined }); credentials.value = r.items; credPage.total = r.total; }
function prevRes() { resPage.offset = Math.max(0, resPage.offset - resPage.limit); void loadResources(); }
function nextRes() { resPage.offset = resPage.offset + resPage.limit; void loadResources(); }
function onResLimitChange() { resPage.offset = 0; void loadResources(); }
function searchRes() { resPage.offset = 0; void loadResources(); }
function prevRole() { rolePage.offset = Math.max(0, rolePage.offset - rolePage.limit); void loadRoles(); }
function nextRole() { rolePage.offset = rolePage.offset + rolePage.limit; void loadRoles(); }
function onRoleLimitChange() { rolePage.offset = 0; void loadRoles(); }
function searchRoles() { rolePage.offset = 0; void loadRoles(); }
function prevPerm() { permPage.offset = Math.max(0, permPage.offset - permPage.limit); void loadPermissions(); }
function nextPerm() { permPage.offset = permPage.offset + permPage.limit; void loadPermissions(); }
function onPermLimitChange() { permPage.offset = 0; void loadPermissions(); }
function prevCreds() { credPage.offset = Math.max(0, credPage.offset - credPage.limit); void loadCredentials(); }
function nextCreds() { credPage.offset = credPage.offset + credPage.limit; void loadCredentials(); }
function onCredLimitChange() { credPage.offset = 0; void loadCredentials(); }
function searchCreds() { credPage.offset = 0; void loadCredentials(); }
async function loadAll() { await Promise.all([loadApp(), loadResourceOptions(), loadActionOptions(), loadPermissionOptions(), loadResources(), loadRoles(), loadPermissions(), loadCredentials()]); }

const resDialog = ref(false); const resEditing = ref<Resource | null>(null);
const resForm = reactive({ code: "", name: "" });
function openResCreate() { resEditing.value = null; resForm.code = ""; resForm.name = ""; resDialog.value = true; }
function openResEdit(r: Resource) { resEditing.value = r; resForm.code = r.code; resForm.name = r.name; resDialog.value = true; }
async function submitRes() {
  if (resEditing.value) await rbac.updateResource(resEditing.value.id, { name: resForm.name });
  else await rbac.createResource(appId.value, { code: resForm.code, name: resForm.name });
  ElMessage.success("保存成功"); resDialog.value = false; await Promise.all([loadResources(), loadResourceOptions()]);
}
async function toggleRes(r: Resource) {
  if (r.status === "active") await rbac.disableResource(r.id); else await rbac.enableResource(r.id);
  ElMessage.success("状态已更新"); await Promise.all([loadResources(), loadResourceOptions()]);
}

const roleDialog = ref(false); const roleEditing = ref<Role | null>(null);
const roleForm = reactive({ code: "", name: "" });
function openRoleCreate() { roleEditing.value = null; roleForm.code = ""; roleForm.name = ""; roleDialog.value = true; }
function openRoleEdit(r: Role) { roleEditing.value = r; roleForm.code = r.code; roleForm.name = r.name; roleDialog.value = true; }
async function submitRole() {
  if (roleEditing.value) await rbac.updateRole(roleEditing.value.id, { name: roleForm.name });
  else await rbac.createRole(appId.value, { code: roleForm.code, name: roleForm.name });
  ElMessage.success("保存成功"); roleDialog.value = false; await loadRoles();
}
async function toggleRole(r: Role) {
  if (r.status === "active") await rbac.disableRole(r.id); else await rbac.enableRole(r.id);
  ElMessage.success("状态已更新"); await loadRoles();
}

const permForm = reactive({ resource_id: "", action_id: "" });
async function createPerm() {
  if (!permForm.resource_id || !permForm.action_id) return;
  await rbac.createPermission(appId.value, { resource_id: permForm.resource_id, action_id: permForm.action_id });
  ElMessage.success("权限已创建"); permForm.resource_id = ""; permForm.action_id = ""; await Promise.all([loadPermissions(), loadPermissionOptions()]);
}
async function removePerm(id: string) {
  await ElMessageBox.confirm("确认删除该权限？", "确认");
  await rbac.deletePermission(id); ElMessage.success("已删除"); await Promise.all([loadPermissions(), loadPermissionOptions()]);
}

const bindDrawer = ref(false); const bindRole = ref<Role | null>(null);
const rolePerms = ref<RolePermission[]>([]); const bindPermId = ref("");
const bindPage = reactive({ limit: 20, offset: 0, total: 0 });
async function loadRolePerms() {
  if (!bindRole.value) return;
  const r = await rbac.listRolePermissions(bindRole.value.id, { limit: bindPage.limit, offset: bindPage.offset });
  rolePerms.value = r.items; bindPage.total = r.total;
}
async function openBindings(role: Role) {
  bindRole.value = role; bindDrawer.value = true; bindPermId.value = "";
  bindPage.offset = 0;
  await loadRolePerms();
}
function prevBind() { bindPage.offset = Math.max(0, bindPage.offset - bindPage.limit); void loadRolePerms(); }
function nextBind() { bindPage.offset = bindPage.offset + bindPage.limit; void loadRolePerms(); }
function onBindLimitChange() { bindPage.offset = 0; void loadRolePerms(); }
async function bindPerm() {
  if (!bindRole.value || !bindPermId.value) return;
  await rbac.bindRolePermission(bindRole.value.id, bindPermId.value);
  ElMessage.success("绑定成功"); bindPermId.value = "";
  await loadRolePerms();
}
async function unbindPerm(permissionId: string) {
  if (!bindRole.value) return;
  await rbac.revokeRolePermission(bindRole.value.id, permissionId);
  ElMessage.success("已撤销"); await loadRolePerms();
}

const resName = (id: string) => resourceOptions.value.find(r => r.id === id)?.code || id;
const actName = (id: string) => actionOptions.value.find(a => a.id === id)?.code || id;
const permLabel = (p: Permission) => `${resName(p.resource_id)}:${actName(p.action_id)}`;
const permLabelById = (id: string) => {
  const p = permissionOptions.value.find(x => x.id === id);
  return p ? permLabel(p) : id;
};

function showSecret(title: string, clientId: string, secret: string) {
  secretTitle.value = title;
  secretClientId.value = clientId;
  secretValue.value = secret;
  secretDialog.value = true;
}
async function copySecret() {
  await navigator.clipboard.writeText(secretValue.value);
  ElMessage.success("已复制 client_secret");
}
function openCredCreate() { credForm.name = ""; credForm.description = ""; credDialog.value = true; }
async function submitCredCreate() {
  const name = credForm.name.trim();
  if (!name) { ElMessage.error("名称不能为空"); return; }
  const res = await rbac.createAppCredential(appId.value, { name, description: credForm.description.trim() || undefined });
  credDialog.value = false;
  showSecret("创建成功 - 请保存 client_secret", res.credential.client_id, res.client_secret);
  await loadCredentials();
}
async function rotateCredential(row: AppCredential) {
  await ElMessageBox.confirm(`确认轮换凭证 ${row.client_id}？旧 secret 将立即失效。`, "确认轮换");
  const res = await rbac.rotateAppCredential(appId.value, row.id);
  showSecret("轮换成功 - 请保存新的 client_secret", res.credential.client_id, res.client_secret);
  await loadCredentials();
}
async function disableCredential(row: AppCredential) {
  await ElMessageBox.confirm(`确认禁用凭证 ${row.client_id}？`, "确认");
  await rbac.disableAppCredential(appId.value, row.id);
  ElMessage.success("已禁用");
  await loadCredentials();
}
async function revokeCredential(row: AppCredential) {
  await ElMessageBox.confirm(`确认吊销凭证 ${row.client_id}？吊销后不可恢复。`, "确认");
  await rbac.revokeAppCredential(appId.value, row.id);
  ElMessage.success("已吊销");
  await loadCredentials();
}

watch(appId, () => { if (appId.value) loadAll(); }, { immediate: true });
</script>

<template>
  <div>
    <div style="display:flex; align-items:center; gap:12px; margin-bottom:12px;">
      <el-button @click="$router.push('/applications')">返回</el-button>
      <h2 style="margin:0;">应用：{{ app?.name || appId }}</h2>
      <el-tag v-if="app" size="small">{{ app.code }}</el-tag>
    </div>

    <el-tabs v-model="tab">
      <el-tab-pane label="资源" name="resources">
        <div class="toolbar">
          <el-input v-model="resKeyword" placeholder="搜索 code/名称" clearable style="width:220px;" @keyup.enter="searchRes" @clear="searchRes" />
          <el-select v-model="resStatus" placeholder="状态" clearable style="width:120px;" @change="searchRes" @clear="searchRes">
            <el-option label="启用" value="active" /><el-option label="禁用" value="disabled" />
          </el-select>
          <el-button type="primary" @click="searchRes">搜索</el-button>
          <el-button type="success" @click="openResCreate">新建资源</el-button>
        </div>
        <el-table :data="resources" stripe size="small">
          <el-table-column prop="code" label="code" />
          <el-table-column prop="name" label="名称" />
          <el-table-column label="状态" width="100"><template #default="{ row }"><el-tag :type="row.status==='active'?'success':(row.status==='revoked'?'danger':'warning')" size="small">{{ row.status==='active'?'启用':(row.status==='revoked'?'已吊销':'禁用') }}</el-tag></template></el-table-column>
          <el-table-column label="操作" width="220">
            <template #default="{ row }">
              <el-button size="small" @click="openResEdit(row)">编辑</el-button>
              <el-button size="small" :type="row.status==='active'?'warning':'success'" @click="toggleRes(row)">
                {{ row.status==='active'?'禁用':'启用' }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="pager">
          <span>每页</span>
          <el-select v-model="resPage.limit" style="width:90px" @change="onResLimitChange">
            <el-option :value="20" label="20" /><el-option :value="50" label="50" /><el-option :value="100" label="100" />
          </el-select>
          <el-button :disabled="resPage.offset===0" @click="prevRes">上一页</el-button>
          <el-button :disabled="resources.length < resPage.limit" @click="nextRes">下一页</el-button>
          <span class="total">共 {{ resPage.total }} 条 / 本页 {{ resources.length }} 条</span>
        </div>
      </el-tab-pane>

      <el-tab-pane label="角色" name="roles">
        <div class="toolbar">
          <el-input v-model="roleKeyword" placeholder="搜索 code/名称" clearable style="width:220px;" @keyup.enter="searchRoles" @clear="searchRoles" />
          <el-select v-model="roleStatus" placeholder="状态" clearable style="width:120px;" @change="searchRoles" @clear="searchRoles">
            <el-option label="启用" value="active" /><el-option label="禁用" value="disabled" />
          </el-select>
          <el-button type="primary" @click="searchRoles">搜索</el-button>
          <el-button type="success" @click="openRoleCreate">新建角色</el-button>
        </div>
        <el-table :data="roles" stripe size="small">
          <el-table-column prop="code" label="code" />
          <el-table-column prop="name" label="名称" />
          <el-table-column label="状态" width="100"><template #default="{ row }"><el-tag :type="row.status==='active'?'success':'info'" size="small">{{ row.status==='active'?'启用':'禁用' }}</el-tag></template></el-table-column>
          <el-table-column label="操作" width="300">
            <template #default="{ row }">
              <el-button size="small" @click="openBindings(row)">权限绑定</el-button>
              <el-button size="small" @click="openRoleEdit(row)">编辑</el-button>
              <el-button size="small" :type="row.status==='active'?'warning':'success'" @click="toggleRole(row)">
                {{ row.status==='active'?'禁用':'启用' }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="pager">
          <span>每页</span>
          <el-select v-model="rolePage.limit" style="width:90px" @change="onRoleLimitChange">
            <el-option :value="20" label="20" /><el-option :value="50" label="50" /><el-option :value="100" label="100" />
          </el-select>
          <el-button :disabled="rolePage.offset===0" @click="prevRole">上一页</el-button>
          <el-button :disabled="roles.length < rolePage.limit" @click="nextRole">下一页</el-button>
          <span class="total">共 {{ rolePage.total }} 条 / 本页 {{ roles.length }} 条</span>
        </div>
      </el-tab-pane>

      <el-tab-pane label="权限" name="permissions">
        <div style="display:flex; gap:8px; margin-bottom:8px; flex-wrap:wrap;">
          <el-select v-model="permForm.resource_id" placeholder="资源" style="width:200px;" filterable>
            <el-option v-for="r in resourceOptions" :key="r.id" :label="`${r.name} (${r.code})`" :value="r.id" />
          </el-select>
          <el-select v-model="permForm.action_id" placeholder="动作" style="width:200px;" filterable>
            <el-option v-for="a in actionOptions" :key="a.id" :label="`${a.name} (${a.code})`" :value="a.id" />
          </el-select>
          <el-button type="primary" @click="createPerm">创建权限</el-button>
        </div>
        <el-table :data="permissions" stripe size="small">
          <el-table-column label="权限">
            <template #default="{ row }">{{ permLabel(row) }}</template>
          </el-table-column>
          <el-table-column prop="resource_id" label="resource_id" />
          <el-table-column prop="action_id" label="action_id" />
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button size="small" type="danger" @click="removePerm(row.id)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="pager">
          <span>每页</span>
          <el-select v-model="permPage.limit" style="width:90px" @change="onPermLimitChange">
            <el-option :value="20" label="20" /><el-option :value="50" label="50" /><el-option :value="100" label="100" />
          </el-select>
          <el-button :disabled="permPage.offset===0" @click="prevPerm">上一页</el-button>
          <el-button :disabled="permissions.length < permPage.limit" @click="nextPerm">下一页</el-button>
          <span class="total">共 {{ permPage.total }} 条 / 本页 {{ permissions.length }} 条</span>
        </div>
      </el-tab-pane>

      <el-tab-pane label="服务凭证" name="credentials">
        <div class="toolbar">
          <el-input v-model="credKeyword" placeholder="搜索 name/client_id" clearable style="width:240px;" @keyup.enter="searchCreds" @clear="searchCreds" />
          <el-select v-model="credStatus" placeholder="状态" clearable style="width:140px;" @change="searchCreds" @clear="searchCreds">
            <el-option label="启用" value="active" /><el-option label="禁用" value="disabled" /><el-option label="已吊销" value="revoked" />
          </el-select>
          <el-button type="primary" @click="searchCreds">搜索</el-button>
          <el-button type="success" @click="openCredCreate">新建凭证</el-button>
        </div>
        <el-alert type="warning" :closable="false" show-icon style="margin-bottom:8px;"
          title="client_secret 仅在创建/轮换时展示一次，请立即保存。" />
        <el-table :data="credentials" border size="small">
          <el-table-column label="名称" min-width="160">
            <template #default="{ row }">{{ row.name || row.client_id }}</template>
          </el-table-column>
          <el-table-column prop="description" label="描述" min-width="180" />
          <el-table-column prop="client_id" label="client_id" min-width="220" />
          <el-table-column label="状态" width="100"><template #default="{ row }"><el-tag :type="row.status==='active'?'success':'info'" size="small">{{ row.status==='active'?'启用':'禁用' }}</el-tag></template></el-table-column>
          <el-table-column label="最近使用" min-width="180">
            <template #default="{ row }">{{ row.last_used_at || '-' }}</template>
          </el-table-column>
          <el-table-column prop="created_at" label="创建时间" min-width="180" />
          <el-table-column label="操作" width="260">
            <template #default="{ row }">
              <el-button size="small" :disabled="row.status==='revoked'" @click="rotateCredential(row)">轮换</el-button>
              <el-button size="small" type="warning" :disabled="row.status!=='active'" @click="disableCredential(row)">禁用</el-button>
              <el-button size="small" type="danger" :disabled="row.status==='revoked'" @click="revokeCredential(row)">吊销</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="pager">
          <span>每页</span>
          <el-select v-model="credPage.limit" style="width:90px" @change="onCredLimitChange">
            <el-option :value="20" label="20" />
            <el-option :value="50" label="50" />
            <el-option :value="100" label="100" />
          </el-select>
          <el-button :disabled="credPage.offset===0" @click="prevCreds">上一页</el-button>
          <el-button :disabled="credentials.length < credPage.limit" @click="nextCreds">下一页</el-button>
          <span class="total">共 {{ credPage.total }} 条 / 本页 {{ credentials.length }} 条</span>
        </div>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="resDialog" :title="resEditing ? '编辑资源' : '新建资源'" width="420px">
      <el-form label-width="80px">
        <el-form-item label="code" v-if="!resEditing"><el-input v-model="resForm.code" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="resForm.name" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="resDialog=false">取消</el-button>
        <el-button type="primary" @click="submitRes">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="roleDialog" :title="roleEditing ? '编辑角色' : '新建角色'" width="420px">
      <el-form label-width="80px">
        <el-form-item label="code" v-if="!roleEditing"><el-input v-model="roleForm.code" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="roleForm.name" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="roleDialog=false">取消</el-button>
        <el-button type="primary" @click="submitRole">保存</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="bindDrawer" :title="bindRole ? `角色权限 - ${bindRole.name}` : '角色权限'" size="560px">
      <div style="display:flex; gap:8px; margin-bottom:12px;">
        <el-select v-model="bindPermId" placeholder="选择权限" style="flex:1;" filterable>
          <el-option v-for="p in permissionOptions" :key="p.id" :label="permLabel(p)" :value="p.id" />
        </el-select>
        <el-button type="primary" :disabled="!bindPermId" @click="bindPerm">绑定</el-button>
      </div>
      <el-table :data="rolePerms" stripe size="small">
        <el-table-column label="权限">
          <template #default="{ row }">{{ permLabelById(row.permission_id) }}</template>
        </el-table-column>
        <el-table-column prop="permission_id" label="permission_id" />
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button size="small" type="danger" @click="unbindPerm(row.permission_id)">撤销</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <span>每页</span>
        <el-select v-model="bindPage.limit" style="width:90px" @change="onBindLimitChange">
          <el-option :value="20" label="20" />
          <el-option :value="50" label="50" />
          <el-option :value="100" label="100" />
        </el-select>
        <el-button :disabled="bindPage.offset===0" @click="prevBind">上一页</el-button>
        <el-button :disabled="rolePerms.length < bindPage.limit" @click="nextBind">下一页</el-button>
        <span class="total">共 {{ bindPage.total }} 条 / 本页 {{ rolePerms.length }} 条</span>
      </div>
    </el-drawer>

    <el-dialog v-model="credDialog" title="新建服务凭证" width="520px">
      <el-form label-width="80px">
        <el-form-item label="名称" required>
          <el-input v-model="credForm.name" maxlength="128" placeholder="如：CI 部署" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="credForm.description" type="textarea" :rows="2" maxlength="500" placeholder="可选" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="credDialog=false">取消</el-button>
        <el-button type="primary" @click="submitCredCreate">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="secretDialog" :title="secretTitle" width="560px" :close-on-click-modal="false">
      <el-alert type="error" :closable="false" show-icon style="margin-bottom:12px;"
        title="请立即复制保存 client_secret。关闭后将无法再次查看。" />
      <el-form label-width="100px">
        <el-form-item label="client_id">
          <el-input :model-value="secretClientId" readonly />
        </el-form-item>
        <el-form-item label="client_secret">
          <el-input :model-value="secretValue" readonly type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="copySecret">复制 secret</el-button>
        <el-button type="primary" @click="secretDialog=false">我已保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
