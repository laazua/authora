# Authora — AI 开发入口

## 1. 项目定位

Authora 是一个通用的身份认证与访问授权平台，为多个应用提供统一的身份认证、访问上下文和权限决策能力。初始授权模型采用 RBAC，目标是让用户只能访问其被明确授权的应用、模块、菜单、资源和操作。

项目采用规范驱动开发（Specification-Driven Development，SDD），使用 OpenSpec 管理需求、业务规则和系统行为。

## 2. 唯一入口

本文件是 Authora 项目唯一的项目级 AI 开发入口。AI Agent 开始任何项目任务前，必须先读取本文件。

禁止新增承担同等职责的项目级指令文件，包括嵌套 `AGENTS.md`、`CLAUDE.md` 或其他重复入口。专业规范统一存放于 `docs/`，由本文件索引。

AI 不得仅凭本文件摘要实施任务；必须根据任务读取对应专业文档和生效中的 OpenSpec 规范。

## OpenSpec 目录约定

本项目将 OpenSpec 文件统一存放在 `docs/specs/openspec/`。

- OpenSpec 配置：`docs/specs/openspec/config.yaml`
- 规范目录：`docs/specs/openspec/specs/`
- 变更目录：`docs/specs/openspec/changes/`
- 归档目录：`docs/specs/openspec/changes/archive/`

禁止在项目根目录额外创建第二套 OpenSpec 目录。
执行 OpenSpec CLI 命令时，优先从 `docs/specs/openspec/` 目录运行。

## 3. 规范索引

| 文档 | 职责 |
|---|---|
| `docs/openspec.md` | OpenSpec 工作流、Change 管理和校验要求 |
| `docs/architecture.md` | 系统边界、架构、领域模型和技术选型 |
| `docs/development.md` | 开发流程、环境、工程协作和交付 |
| `docs/standards/backend.md` | Go 后端编码与分层规范 |
| `docs/standards/frontend.md` | Vue 3 前端编码规范 |
| `docs/standards/api.md` | HTTP API 契约规范 |
| `docs/standards/database.md` | PostgreSQL、数据建模和 Migration 规范 |
| `docs/security/security.md` | 身份认证、授权和安全要求 |
| `docs/testing/testing.md` | 测试策略与质量门禁 |
| `docs/specs/openspec/specs/` | 当前生效的业务与系统行为规范 |
| `docs/specs/openspec/changes/` | 提议中或实施中的变更 |
| `docs/specs/openspec/changes/archive/` | 已归档变更 |

## 4. 规范优先级与冲突处理

执行任务时按以下顺序判断：

1. 本文件中的项目级约束；
2. 已批准且生效的 OpenSpec 主规范；
3. 已批准、尚未归档的 OpenSpec Change；
4. `docs/` 中对应的技术、安全和开发规范；
5. 现有代码及测试所体现的实现事实；
6. AI 的推测。

上述顺序不是允许忽略高优先级规范的理由。若发现规范之间存在实质冲突、需求不明确或缺少必要决策，先说明冲突并请求确认，不得自行创造业务规则。若代码与规范不一致，应报告差异并按任务范围处理，不得默默以代码覆盖规范。

## 5. 技术栈基线

- 后端：Go、Gin、GORM
- 数据库：PostgreSQL
- 缓存：Redis
- 前端：Vue 3、TypeScript、Vite
- UI：Element Plus
- 状态管理：Pinia
- 路由：Vue Router
- HTTP 客户端：Axios
- API 契约：OpenAPI 3.x
- 测试：Go `testing`、Vitest、Playwright
- 部署：Docker、Docker Compose

未经项目负责人确认，不得擅自替换核心技术栈或引入会显著改变架构的基础设施。具体版本以仓库依赖文件和架构文档为准。

## 6. 任务执行流程

每项任务按以下步骤执行：

1. **理解任务**：确认目标、范围、验收条件和涉及领域。
2. **读取规范**：读取本文件，并按任务读取对应 `docs/` 文档和 OpenSpec 主规范。
3. **判断变更类型**：
   - 新增或修改业务能力、业务规则、权限行为、API 契约、数据模型：先创建或更新 OpenSpec Change。
   - 纯文档修正、拼写、格式、无业务影响的维护：可直接处理。
   - 纯技术重构若不改变外部行为，仍需评估是否影响架构、数据或安全规范；必要时先提出设计。
4. **方案确认**：存在未决业务决策、破坏性变更或安全影响时，先说明并取得确认。
5. **实施**：按已确认范围编码，补充或更新测试、迁移、API 文档。
6. **验证**：执行适用的测试、静态检查、构建和 OpenSpec 校验。
7. **同步**：确保实现、测试、OpenAPI、文档和 OpenSpec 状态一致。
8. **交付**：报告完成内容、修改文件、验证结果和遗留风险。

详细流程遵循 `docs/development.md` 与 `docs/openspec.md`。

## 7. 分支、提交与 CI 门禁

采用 Trunk-Based + 短生命周期分支：

- `main` 为唯一长期分支，保持可构建/可集成；禁止直推，只通过 PR 合入（远端分支保护强制）。
- 分支从 `main` 拉出，生命周期尽量短（建议 < 2-3 天）；开发中定期 `git fetch && git rebase origin/main`。
- 命名：`feat/<change-id>-<slug>`（业务功能，对应 OpenSpec Change）、`fix/<slug>`、`chore/<slug>`、`hotfix/<slug>`；一个分支聚焦一个 Change/一个问题。
- 提交信息准确、原子；不提交密钥、构建产物或本地配置。
- 合并方式：Squash merge，保持 `main` 线性历史；合并后删除功能分支。
- CI 门禁（合入 `main` 前必须全绿，见 `.github/workflows/ci.yml`）：
  - `Backend (Go)`：`gofmt` 检查、`go vet`、`go test ./...`、`go build ./...`
  - `Frontend (Vue)`：`pnpm install --frozen-lockfile`、`pnpm run build`（含类型检查）
  - `OpenSpec Validate`：在 `docs/specs/openspec/` 下执行 `openspec validate --all --strict`
- 发布使用语义化 tag（`vX.Y.Z`）；热修复从对应 tag 拉出 `hotfix/*`，修复后 PR 回 `main` 并补打 patch tag。

## 8. 不可违反的核心约束

1. OpenSpec 是已确认业务需求和系统行为的事实来源。
2. 身份认证（Authentication）与访问授权（Authorization）必须分离。
3. User、Organization、Application、Module、Menu、Resource、Role、Permission 等概念必须明确区分，不得混用。
4. RBAC 是初始授权模型；不得未经设计确认就引入复杂的 ABAC、策略语言或其他授权模型。
5. 所有受保护 API 必须由服务端执行身份认证和权限校验。
6. 前端权限判断只用于界面展示和交互体验，不构成安全边界。
7. 未明确授权的访问默认拒绝（Default Deny）。
8. 不信任客户端提交的角色、权限、用户身份或授权上下文。
9. 数据库结构变化必须通过版本化 Migration 管理。
10. API 契约变化必须同步更新 OpenAPI 和相关测试。
11. 权限相关功能必须包含允许与拒绝场景的测试，尤其是越权访问测试。
12. 不得未经确认修改已生效的 OpenSpec 业务规范。
13. 密钥、密码、令牌和个人敏感数据不得写入日志、测试快照或仓库。
14. 不得声称执行过未实际执行的测试、命令或安全检查。

详细要求见 `docs/security/security.md`、`docs/standards/` 和 `docs/testing/testing.md`。

## 9. 按任务加载文档

| 任务类型 | 必须读取 |
|---|---|
| 新业务功能 | 本文件、`docs/openspec.md`、相关 OpenSpec 主规范、`docs/development.md` |
| Go 后端 | 本文件、`docs/architecture.md`、`docs/standards/backend.md`；涉及安全/API/数据库时追加对应文档 |
| Vue 前端 | 本文件、`docs/architecture.md`、`docs/standards/frontend.md`；涉及 API/权限时追加对应文档 |
| API 设计或修改 | 本文件、`docs/standards/api.md`、相关 OpenSpec 规范 |
| 数据库设计或修改 | 本文件、`docs/standards/database.md`、相关 OpenSpec 规范 |
| 登录、令牌、会话 | 本文件、`docs/openspec.md`、`docs/security/security.md`、相关 OpenSpec 规范 |
| RBAC、权限、菜单访问 | 本文件、`docs/openspec.md`、`docs/security/security.md`、相关 OpenSpec 规范 |
| 测试 | 本文件、`docs/testing/testing.md`、被测模块对应规范 |
| 架构调整 | 本文件、`docs/architecture.md`、`docs/development.md`；行为变化时追加 OpenSpec 流程 |
| 部署与配置 | 本文件、`docs/architecture.md`、`docs/development.md` 和相关安全规范 |

如果文档尚不存在、内容为空或无法读取，必须明确指出，不得假设其中已有规则。

## 10. 完成标准

任务完成前确认：

- 实现满足已确认需求和验收条件；
- 业务行为与 OpenSpec 一致；
- 适用测试、静态检查和构建已执行；
- 权限与安全边界得到验证；
- 数据库 Migration、OpenAPI 和文档已同步（如适用）；
- OpenSpec 任务状态准确；
- 未完成事项和风险已明确记录。

交付报告至少包含：

1. 实现内容；
2. 涉及的规范或 OpenSpec Change；
3. 修改文件；
4. 执行的测试与检查命令；
5. 实际执行结果；
6. 遗留问题、假设和风险。

不得虚报测试结果，也不得把未完成事项标记为完成。
