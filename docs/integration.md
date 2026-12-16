# 业务应用接入指南

本指南定义业务应用如何使用 Authora 现有 API 完成身份识别与服务端授权。规范性约束见 `docs/specs/openspec/specs/app-integration/spec.md` 与 `docs/specs/openspec/specs/service-credentials/spec.md`（归档后）；接口字段以 `docs/api/openapi.yaml` 为准。

## 集成面（支持）

| 用途 | 方法 | 路径 | 认证 |
|---|---|---|---|
| 登录获取令牌 | POST | `/api/v1/auth/login` | 无 |
| 刷新令牌（轮换） | POST | `/api/v1/auth/refresh` | 无 |
| 登出当前会话 | POST | `/api/v1/auth/logout` | 用户 Bearer |
| 解析当前主体 | GET | `/api/v1/auth/me` | 用户 Bearer |
| 内省用户 access token | POST | `/api/v1/auth/introspect` | 服务凭证 Basic |
| 单次权限判定（默认） | POST | `/api/v1/authz/check` | 用户 Bearer |
| 获取有效权限快照 | GET | `/api/v1/authz/me/permissions?app_code={appCode}` | 用户 Bearer |

说明：
- 用户令牌为 Authora 签发的 **opaque Bearer access token**。
- 管理端 API（用户/RBAC/审计/凭证管理）不属于业务应用运行时判权面。
- 不提供 OIDC/SSO 全协议、SDK 或本地验签 JWT（超出当前契约范围）。

## 规范调用时序（推荐）

```text
[用户] -> [业务前端] -> POST /api/v1/auth/login -> access_token / refresh_token
[业务前端] -> [业务后端] (携带 Bearer access_token)

模式 A（用户 token 在线校验）:
  [Biz Backend] -> GET  /api/v1/auth/me
  [Biz Backend] -> POST /api/v1/authz/check

模式 B（服务凭证内省，I1）:
  [Biz Backend] --Basic(client_id,client_secret)--> POST /api/v1/auth/introspect {token}
  [Biz Backend] -> POST /api/v1/authz/check (或按需判权)

[Biz Backend] -> 有明确 allow/active 才放行；否则默认拒绝
```

## 端点用法

### 1) 登录 / 刷新 / 登出

- `POST /api/v1/auth/login`：请求 `{ "username": "...", "password": "..." }`，成功返回 token 对（含过期时间）。
- `POST /api/v1/auth/refresh`：请求 `{ "refresh_token": "..." }`，成功返回新 token 对；旧 refresh token 失效（轮换）。
- `POST /api/v1/auth/logout`：需用户 Bearer access token，撤销当前会话。

### 2) 解析当前主体（用户 token）

```http
GET /api/v1/auth/me
Authorization: Bearer <access_token>
```

成功（200）返回当前主体信息（`id/username/display_name/status`）。401 表示未认证/令牌无效/过期/已撤销。

### 3) 服务凭证内省（服务端）

```http
POST /api/v1/auth/introspect
Authorization: Basic base64(client_id:client_secret)
Content-Type: application/json

{ "token": "<access_token>" }
```

- 有效 token：200 `{ "code":"OK","message":"success","data":{ "active":true,"user_id":"...","username":"...","session_id":"..." } }`
- 无效/过期/撤销/未知 token：200 `{ "active": false }`（不泄露失败细节）
- 服务凭证缺失/无效/禁用/已撤销：401
- 请求缺少 token：400
- 超过限流：429 `too_many_requests`（按 IP 限流，默认 60/min）

### 4) 单次判权（默认，推荐用于敏感操作）

```http
POST /api/v1/authz/check
Authorization: Bearer <access_token>
Content-Type: application/json

{ "app_code": "my-app", "resource_code": "order", "action_code": "read" }
```

成功（200）返回判定结果（含 `allowed`）。**仅当 `allowed=true` 时放行**；`allowed=false` 必须拒绝。

### 5) 有效权限快照（P1）

```http
GET /api/v1/authz/me/permissions?app_code=my-app
Authorization: Bearer <access_token>
```

成功（200）返回该主体在应用下的有效权限列表（`resource_code/action_code`）。当应用不存在/禁用/无授权时返回空列表（不泄露应用存在性）。

用途边界：
- 可用于前端菜单/按钮显隐，或业务后端短时缓存。
- **快照不是服务端放行依据的最终替代**：敏感/状态变更操作前应使用 `/authz/check` 获取权威决策。
- Authora 不承诺权限变更推送；使用缓存时需设置短 TTL，并在鉴权失败/权限变更风险场景回源 Authora。

## 服务凭证管理（管理员）

管理端点（需 `authora/rbac/manage`）：
- `POST /api/v1/applications/{appId}/credentials`：创建凭证（请求 `{name, description?}`，`name` 必填），响应**仅一次**返回 `client_secret`。
- `GET /api/v1/applications/{appId}/credentials`：列出凭证元数据（含 name/description/last_used_at，不含 secret）。
- `POST /api/v1/applications/{appId}/credentials/{credId}/disable`：禁用。
- `POST /api/v1/applications/{appId}/credentials/{credId}/revoke`：吊销。
- `POST /api/v1/applications/{appId}/credentials/{credId}/rotate`：轮换并**仅一次**返回新 `client_secret`，旧 secret 立即失效。

注意：`client_secret` 仅在创建/轮换响应中返回一次；服务端只存储哈希，不可再次读取。

## 错误处理与信任边界

| 情况 | 含义 | 业务应用处理 |
|---|---|---|
| 401 Unauthorized | 用户/服务凭证缺失/无效/过期/撤销 | 重新认证；不要把客户端声明当作身份 |
| 403 Forbidden | 已认证但无权限 | 拒绝访问 |
| 400 Bad Request | 参数缺失或非法 | 修正请求；不要重试同样的坏请求 |
| 429 Too Many Requests | 超过限流 | 退避后重试；检查调用频率/凭证泄露 |
| 200 + `active=false` | token 无效/过期/撤销/未知 | 拒绝访问（默认拒绝） |
| 200 + `allowed=false` | 已认证但无该操作授权 | 拒绝访问（默认拒绝） |

强制规则：
- 业务后端必须在服务端执行鉴权/判权；前端权限仅用于展示。
- 默认拒绝：没有明确 allow/active 不放行。
- 不信任客户端提交的用户身份、角色、权限或应用上下文。
- 不记录/回显 access token、refresh token、client_secret、密码或密钥。

## 与 OpenAPI 的关系

- 字段与响应结构以 `docs/api/openapi.yaml` 为准。
- 本指南描述集成时序与责任边界；若与 OpenAPI 字段冲突，以 OpenAPI/实际服务契约为准并提交修正。
