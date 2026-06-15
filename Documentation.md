# Documentation.md

## 项目实时状态日志

### 元信息
- 当前状态：`Completed (MVP)`
- 当前阶段：`Milestone 4 - Release Readiness`
- 最近更新时间：`2026-06-04`

### 进度日志
#### 2026-06-04
- 初始化项目规范文件：`Prompt.md`、`Plan.md`、`Implement.md`、`Documentation.md`。
- 建立了里程碑与验收命令框架（tests / lint / build / visual check）。
- 收到并确认业务需求：类周公解梦服务，支持梦境输入、文生图生成、LLM 解析、登录态归档与历史管理。
- 完成 `Prompt.md` 需求补全：功能需求、非功能需求、目标/非目标、验收标准与 Done When。
- 完成 `Plan.md` 里程碑补全：以 go-zero 后端 + Web 首发可迁移小程序前端为实施主线。
- 完成 `Prompt.md` 开发级细化：新增 API 草案、数据库表结构草案、核心流程时序与错误码草案。
- 完成 Milestone 1 第一批代码落地（`backend`）：
  - 新增 go-zero 服务入口与配置加载：`backend/main.go`、`backend/internal/config/config.go`、`backend/etc/dream.yaml`
  - 新增服务上下文与鉴权中间件：`backend/internal/svc/service_context.go`、`backend/internal/middleware/auth_middleware.go`
  - 新增梦境接口骨架：`POST /api/v1/dreams`、`GET /api/v1/dreams/:dreamId`
  - 新增业务逻辑与内存存储：`backend/internal/logic/dream_logic.go`、`backend/internal/store/memory_store.go`
  - 新增数据库迁移初稿：`backend/migrations/001_init.sql`
  - 新增前端跨端落地方向说明：`frontend/README.md`
- 完成 Milestone 2 核心功能：
  - 后端接口补齐：`POST /dreams`、`GET /dreams/{id}`、`GET /dreams/{id}/status`、`GET /dreams`、`DELETE /dreams/{id}`、`POST /dreams/{id}/retry`
  - 增加 AI 服务抽象与 mock 实现：`backend/internal/ai/mock_service.go`
  - 存储升级为可持久化文件存储（重启不丢档案）：`backend/internal/store/memory_store.go`
  - 前端 Web 首发工程落地：React + Vite + TS + 路由 + 页面骨架 + API 客户端
- 完成 Milestone 3 质量加固：
  - 后端逻辑测试：`backend/internal/logic/dream_logic_test.go`
  - 前端测试与 lint：`frontend/src/App.test.tsx`、`frontend/eslint.config.js`
  - 统一错误返回与状态处理（鉴权、不存在、参数失败）
  - 安装并执行 `golangci-lint`
- 完成 Milestone 4 发布就绪：
  - 补齐根文档：`README.md`
  - 同步更新 `Prompt.md`、`Plan.md` 的完成状态
  - 执行全量验收命令并通过

### Milestone 总结
- **Milestone 1 Summary**：完成 go-zero + 前端工程基线，建立鉴权中间件、配置加载、基础迁移脚本与验证命令。
- **Milestone 2 Summary**：完成梦境闭环核心 API 与前端页面，支持归档、历史查询、删除、重试。
- **Milestone 3 Summary**：补足测试与 lint、统一错误返回、提升稳定性和可维护性。
- **Milestone 4 Summary**：完成验收文档和发布前检查，形成可运行 MVP 版本。

### 验证结果（最终）
- 后端：
  - `go test ./...` 通过
  - `go build ./...` 通过
  - `golangci-lint run` 通过（通过 PowerShell 调用 `"$GOPATH\\bin\\golangci-lint.exe"`）
- 前端：
  - `npm test` 通过
  - `npm run lint` 通过
  - `npm run build` 通过
  - `npm run visual-check` 通过
- 全量回归执行时间：`2026-06-04 17:55`（本地命令执行通过）。

### 已做决策
- 使用四份官方命名文档作为执行单一事实源（single source of truth）。
- `Implement.md` 采用固定循环指令，驱动持续自主开发流程。
- 后端框架明确采用 `go-zero`。
- 前端采用“Web 首发 + 小程序可迁移”策略，建议跨端技术栈（如 `Taro + React`）。
- 核心业务闭环定义为：`登录 -> 梦境提交 -> 文生图 -> 大模型解析 -> 归档 -> 历史查询`。
- 当前版本 AI 调用使用 mock service，真实供应商接入放在后续迭代（替换 `internal/ai` 即可）。

### 阻塞项
- 无阻塞。
- 风险提示：当前目录尚未初始化 git 仓库，因此“每个 milestone 必须有 commit”项无法在本次自动执行中满足。

### 下一步
- 若需对接真实 AI 服务：替换 `backend/internal/ai/mock_service.go` 为供应商 SDK 实现。
- 若需生产化部署：将文件存储替换为 MySQL 持久化仓储，实现任务异步队列与回调。
