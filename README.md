# Authora

Authora 是一个通用的身份认证与访问授权平台，提供统一的认证入口和授权上下文，使用户只能访问被授予权限的应用、模块、菜单、资源和操作。

## 项目目标

- 提供统一身份认证入口；
- 支持多个应用接入；
- 以 RBAC 作为初始授权模型；
- 管理用户、组织、应用、模块、角色和权限之间的关系；
- 向应用提供可信的身份与授权上下文；
- 在服务端强制执行访问控制并记录必要审计事件。

## 技术栈基线

- 后端：Go、Gin、GORM
- 数据库：PostgreSQL
- 缓存：Redis
- 前端：Vue 3、TypeScript、Vite、Element Plus、Pinia、Vue Router、Axios
- API：OpenAPI 3.x
- 测试：Go testing、Vitest、Playwright
- 部署：Docker、Docker Compose

具体版本、目录结构和运行方式以仓库实际实现及 `docs/` 文档为准。

## 规范入口

- `AGENTS.md`：唯一 AI 开发入口及规范索引。
- `docs/architecture.md`：系统架构与领域边界。
- `docs/development.md`：开发环境、流程和交付约定。
- `docs/openspec.md`：OpenSpec 使用规范。
- `docs/standards/`：后端、前端、API、数据库规范。
- `docs/security/security.md`：安全规范。
- `docs/testing/testing.md`：测试规范。
- `docs/specs/openspec/`：OpenSpec 配置、主规范和变更记录。

## 规范驱动开发

业务需求和系统行为通过 OpenSpec 管理。新增或修改业务能力、权限规则、API 契约和数据模型前，应先创建 Change，完成评审后再实施。

## 当前项目状态

本仓库文档定义的是项目初始基线。尚未在 OpenSpec 中明确的业务细节，不应被视为已经确定的产品规则。具体功能状态以代码、测试和 OpenSpec 记录为准。

## 本地全栈启动（Docker Compose）

```bash
# 1) 启动 postgres/redis/backend/frontend
make dev-up-full

# 2) 应用数据库迁移（首次/升级时）
make db-migrate

# 3) 创建首个管理员并授予 RBAC 管理权限
make bootstrap BOOTSTRAP_ARGS='-username admin -password "YourStrongPass123" -display-name Admin -seed-rbac-admin'
```

- 前端：http://localhost:3000 （/api 代理到 backend）
- 后端：http://localhost:8080
- 仅启动依赖（本地开发后端/前端）：`make dev-up`

## 运行配置（环境变量）

- `DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME/DB_SSLMODE`：数据库连接（`DB_PASSWORD` 必填）
- `REDIS_ADDR/REDIS_PASSWORD`：Redis
- `APP_ENV`/`APP_PORT`：运行环境与端口
- `RATE_LIMIT_LOGIN_PER_MIN`（默认 10）、`RATE_LIMIT_REFRESH_PER_MIN`（默认 30）、`RATE_LIMIT_INTROSPECT_PER_MIN`（默认 60）：按 IP 限流阈值（每分钟，非法/<=0 回退默认）

## Bootstrap 首个管理员

在数据库已完成 migration 且环境变量已配置后执行：

```bash
cd backend
DB_HOST=localhost DB_PORT=5432 DB_USER=authora DB_PASSWORD=change_me DB_NAME=authora DB_SSLMODE=disable \
  go run ./cmd/bootstrap -username admin -password '<strong-password>' -display-name Admin
```

该命令仅用于运维引导创建首个用户，不暴露公开注册 API。

也可为已有用户初始化系统 RBAC 管理权限（幂等）：

```bash
cd backend
DB_HOST=localhost DB_PORT=5432 DB_USER=authora DB_PASSWORD=change_me DB_NAME=authora DB_SSLMODE=disable \
  go run ./cmd/bootstrap -username admin -seed-rbac-admin
```

系统管理权限约定：`app=authora resource=rbac action=manage`（RBAC 管理），`app=authora resource=user action=manage`（用户管理）。

> 若 admin 登录后左侧只有“概览/我的会话”，说明当前账号缺少管理权限。执行上面的 `-seed-rbac-admin`（幂等，不改密码）后，**退出登录再登录**刷新权限即可。
