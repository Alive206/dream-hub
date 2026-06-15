# Plan.md

## 项目里程碑（Milestones）

> 说明：每个 milestone 完成后必须执行对应验收命令并记录结果到 `Documentation.md`。
> 项目技术路线：后端 `go-zero`，前端 `Web 首发 + 小程序可迁移`（建议 `Taro + React`）。

## Milestone 状态
- [x] Milestone 1 - Foundations
- [x] Milestone 2 - Core Features
- [x] Milestone 3 - Hardening
- [x] Milestone 4 - Release Readiness

### Milestone 1 - Foundations / 项目基线建立
**目标**
- 初始化 go-zero 后端服务骨架与前端跨端骨架（Web 可运行）。
- 完成登录鉴权中间件、基础数据模型与配置管理。
- 搭建 tests/lint/build/visual check 的可执行命令。

**交付物**
- `backend/` go-zero 服务基础模块（api、service、model、middleware）。
- `frontend/` 可跨端迁移的 Web 工程骨架（页面路由、请求层、状态管理）。
- 基础数据库表（用户映射、dream_records、task_logs）及迁移脚本。

**验收命令**
- `go test ./...`
- `golangci-lint run`
- `go build ./...`
- `cd frontend && npm test`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `cd frontend && npm run visual-check`

---

### Milestone 2 - Core Features / 核心功能实现
**目标**
- 实现梦境提交、文生图调用、大模型解析调用与结果聚合。
- 实现登录用户的归档落库、历史列表和详情查询。
- 实现失败状态记录与手动重试能力。

**交付物**
- 后端 API：创建梦境任务、查询任务状态、历史列表、详情、删除、重试。
- 前端页面：提交页、结果页、历史页、详情页。
- AI 适配层：文生图 client、LLM client、统一错误码与超时控制。

**验收命令**
- `go test ./...`
- `golangci-lint run`
- `go build ./...`
- `cd frontend && npm test`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `cd frontend && npm run visual-check`

---

### Milestone 3 - Hardening / 质量与鲁棒性加固
**目标**
- 完善异常处理（超时、限流、模型返回异常、空结果）。
- 增加可观测性（request_id、调用耗时、失败率、重试计数）。
- 补齐边界场景测试与契约测试。

**交付物**
- 稳定性修复与重试策略。
- API 契约测试与关键链路集成测试。
- 可观测性日志字段与监控指标输出。

**验收命令**
- `go test ./...`
- `golangci-lint run`
- `go build ./...`
- `cd frontend && npm test`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `cd frontend && npm run visual-check`

---

### Milestone 4 - Release Readiness / 发布就绪
**目标**
- 完成端到端回归（登录 -> 提交 -> 生成图 -> 解析 -> 归档 -> 历史）。
- 输出上线前文档与运行手册确认版。
- 确认 Done When 全部满足。

**交付物**
- 发布候选版本（RC）与回归报告。
- 最终版 `Prompt.md`、`Plan.md`、`Implement.md`、`Documentation.md`。
- 上线检查清单（配置、密钥、监控、告警）。

**验收命令**
- `go test ./...`
- `golangci-lint run`
- `go build ./...`
- `cd frontend && npm test`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `cd frontend && npm run visual-check`

---

## 里程碑完成判定（每个里程碑都必须满足）
- [x] 当前 milestone 任务全部完成。
- [x] 验收命令全部通过（tests / lint / build / visual check）。
- [x] 结果和决策已更新到 `Documentation.md`。
- [ ] 已创建可追溯的 git commit（当前目录不是 git 仓库）。
- [x] 登录鉴权 + 数据归档权限已验证（仅用户本人可访问）。
