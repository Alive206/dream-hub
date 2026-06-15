# Prompt.md

## PRD - Project Requirement Document

### 1) 项目概述
- **项目名称**：`Dream Insight Service（类周公解梦）`
- **项目一句话描述**：`用户输入梦境信息后，系统自动生成梦境图片并输出梦境解析，在登录状态下可归档和管理历史记录。`
- **业务背景**：`用户对梦境内容有解读和分享需求，文本解析体验单一；通过文生图 + 大模型解析提供更沉浸、可回溯的梦境解读体验。`
- **关键干系人**：`产品负责人、后端研发（go-zero）、前端研发（Web/小程序）、AI 能力提供方（文生图/LLM）`

### 2) 需求规格（Requirements Spec）
#### 2.1 功能需求（Functional Requirements）
- **REQ-001 梦境输入**：`用户可提交梦境文本，支持标题、梦境内容、情绪标签（可选）与场景标签（可选）。`
- **REQ-002 文生图生成**：`系统根据梦境文本拼接提示词并调用文生图服务，返回可访问图片地址。`
- **REQ-003 梦境解析**：`系统调用大模型对梦境内容进行结构化解析（核心意象、情绪解读、建议）。`
- **REQ-004 登录与身份绑定**：`仅登录用户可创建、查看、管理自己的梦境解析记录。`
- **REQ-005 全流程归档**：`保存输入文本、生成图片、解析结果、模型调用状态与时间戳，用于历史回看。`
- **REQ-006 历史记录管理**：`支持按时间倒序查看历史，查看详情，删除单条记录。`
- **REQ-007 失败处理与重试**：`文生图或解析失败时要记录错误状态，支持用户手动重试。`

#### 2.2 非功能需求（Non-Functional Requirements）
- **NFR-001 性能**：`单次梦境任务提交接口 p95 < 500ms（不含 AI 生成耗时）；异步任务完成后可在 60s 内返回结果（取决于模型服务）。`
- **NFR-002 可用性**：`核心创建与查询链路可用性目标 >= 99.5%。`
- **NFR-003 安全性**：`基于登录态鉴权；用户只能访问自己的记录；敏感配置（API Key）使用环境变量或密钥管理。`
- **NFR-004 可观测性**：`记录请求日志、AI 调用耗时、失败率、重试次数；可按 request_id 追踪全链路。`
- **NFR-005 可迁移性**：`前端技术栈需兼容 Web 首发并可迁移到小程序，优先采用跨端方案（如 Taro + React）。`

#### 2.3 约束条件（Constraints）
- 技术约束：`后端必须采用 go-zero；第一版优先 Web，后续支持小程序迁移。`
- 合规约束：`不得输出违法违规内容；对用户输入与生成内容保留必要审核/拦截扩展点。`
- 时间约束：`V1 聚焦 MVP 闭环：输入 -> 生成图 -> 解析 -> 归档 -> 历史查询。`

### 3) 目标（Goals）
- **G-01 业务目标**：`上线可用的梦境解析服务，形成可持续沉淀的用户梦境档案。`
- **G-02 技术目标**：`实现稳定的 go-zero API 与 AI 服务编排，保证失败可追踪、可重试。`
- **G-03 体验目标**：`用户在一次流程内获得“图像化 + 文字化”的双重梦境反馈，并可回看历史。`

### 4) 非目标（Non-Goals）
- **NG-01**：`V1 不做复杂社交能力（关注、评论、公开社区）。`
- **NG-02**：`V1 不做多模型智能路由与成本优化策略。`
- **NG-03**：`V1 不做小程序正式发布，仅保证前端架构可迁移。`

### 5) 用户故事与关键场景
- As a `登录用户`, I want `输入梦境后获得图片和解析`, so that `我能更直观理解梦境含义并保存记录`.
- 场景 S-01：`登录用户提交梦境，系统生成梦境图并返回解析结果。`
- 场景 S-02：`用户进入历史页，查看某次梦境详情（文本、图片、解析、时间）。`
- 场景 S-03：`文生图失败后，用户在详情页触发重试并更新结果。`

### 6) 验收标准（Acceptance Criteria）
#### 6.1 功能验收
- [x] 登录态下可成功提交梦境并创建任务记录。
- [x] 系统可成功调用文生图接口并保存图片 URL。
- [x] 系统可成功调用大模型并生成结构化解析结果。
- [x] 历史记录列表/详情/删除在鉴权前提下可用。
- [x] 失败任务状态清晰可见，且支持重试。

#### 6.2 质量验收
- [x] Go 单元测试与集成测试通过（后端）。
- [x] 前端单测/组件测试（如有）通过。
- [x] lint 与 build 在前后端均通过。
- [x] 关键 API 具备最小化契约测试。

#### 6.3 体验与可用性验收
- [x] Web 端提交、结果页、历史页的关键视觉检查通过。
- [x] 错误提示、空状态、加载状态覆盖完整。
- [x] 前端工程结构可支持迁移到小程序端（跨端路由/状态管理可复用）。

### 7) 交付范围（Deliverables）
- 源代码与配置变更
- 自动化测试与验证脚本
- 文档（本文件、Plan.md、Implement.md、Documentation.md）

### 8) 风险与假设
- **R-01 风险**：`AI 服务延迟或失败率不稳定`；**缓解策略**：`增加异步任务状态机、重试机制、降级提示。`
- **R-02 风险**：`多端适配成本高于预期`；**缓解策略**：`V1 采用跨端框架和平台无关组件抽象。`
- **A-01 假设**：`已有可用的登录系统或可快速接入标准鉴权方案。`
- **A-02 假设**：`文生图与大模型 API 已具备可调用的 key 与配额。`

### 9) Done When（完成定义清单）
- [x] `Prompt.md` 的需求、目标/非目标、验收标准已确认。
- [x] `Plan.md` 中所有 milestone 已完成并逐项验收通过。
- [ ] 每个 milestone 均有对应提交记录（git commit）可追溯（当前目录未初始化 git 仓库）。
- [x] 所有验证命令（tests / lint / build / visual check）均通过。
- [x] `Documentation.md` 已完整记录执行过程、决策、问题与修复。
- [x] 项目交付物满足上线/发布前检查要求（如适用）。
- [x] 登录鉴权与“仅本人可见”数据权限校验通过。
- [x] 梦境输入、文生图、解析、归档、历史查询形成端到端闭环。

### 10) API 草案（V1）
> 约定：统一前缀 `/api/v1`，所有接口要求登录态（Bearer Token 或现有会话机制）。

#### 10.1 创建梦境任务
- **Method**：`POST /api/v1/dreams`
- **Request Body**
```json
{
  "title": "昨晚的大海和旧校舍",
  "content": "我梦见自己在大海边，突然回到小时候的学校...",
  "emotionTags": ["紧张", "怀旧"],
  "sceneTags": ["大海", "学校"]
}
```
- **Response**
```json
{
  "dreamId": "drm_xxx",
  "taskId": "tsk_xxx",
  "status": "processing",
  "createdAt": "2026-06-04T17:30:00+08:00"
}
```

#### 10.2 查询任务状态
- **Method**：`GET /api/v1/dreams/{dreamId}/status`
- **Response**
```json
{
  "dreamId": "drm_xxx",
  "status": "succeeded",
  "imageStatus": "succeeded",
  "analysisStatus": "succeeded",
  "updatedAt": "2026-06-04T17:31:10+08:00"
}
```

#### 10.3 梦境详情
- **Method**：`GET /api/v1/dreams/{dreamId}`
- **Response**
```json
{
  "dreamId": "drm_xxx",
  "title": "昨晚的大海和旧校舍",
  "content": "我梦见自己在大海边...",
  "imageUrl": "https://cdn.example.com/dream/drm_xxx.png",
  "analysis": {
    "summary": "这个梦反映了你对过去阶段的情绪回流。",
    "symbols": ["海浪", "旧校舍"],
    "emotions": ["紧张", "怀旧"],
    "advice": "最近可以安排一次有仪式感的复盘。"
  },
  "status": "succeeded",
  "createdAt": "2026-06-04T17:30:00+08:00"
}
```

#### 10.4 历史列表
- **Method**：`GET /api/v1/dreams?page=1&pageSize=20`
- **Response**
```json
{
  "list": [
    {
      "dreamId": "drm_xxx",
      "title": "昨晚的大海和旧校舍",
      "status": "succeeded",
      "thumbnailUrl": "https://cdn.example.com/dream/drm_xxx_thumb.png",
      "createdAt": "2026-06-04T17:30:00+08:00"
    }
  ],
  "total": 100,
  "page": 1,
  "pageSize": 20
}
```

#### 10.5 删除梦境记录
- **Method**：`DELETE /api/v1/dreams/{dreamId}`
- **Response**
```json
{
  "ok": true
}
```

#### 10.6 重试失败任务
- **Method**：`POST /api/v1/dreams/{dreamId}/retry`
- **Response**
```json
{
  "dreamId": "drm_xxx",
  "taskId": "tsk_new_xxx",
  "status": "processing"
}
```

### 11) 数据库设计草案（V1）
> 推荐 MySQL，字符集 utf8mb4；所有表包含 `created_at`、`updated_at`。

#### 11.1 表：`dream_records`
- **用途**：存储用户梦境主记录与聚合结果。
- **核心字段**
  - `id`：varchar(64)，主键（dreamId）
  - `user_id`：varchar(64)，索引，归属用户
  - `title`：varchar(128)
  - `content`：text
  - `emotion_tags`：json
  - `scene_tags`：json
  - `image_url`：varchar(512)
  - `analysis_json`：json
  - `status`：varchar(32)（processing/succeeded/failed/partial_failed）
  - `deleted_at`：datetime nullable（软删）

#### 11.2 表：`dream_tasks`
- **用途**：存储每次 AI 处理任务状态，用于重试和审计。
- **核心字段**
  - `id`：varchar(64)，主键（taskId）
  - `dream_id`：varchar(64)，索引
  - `user_id`：varchar(64)，索引
  - `image_status`：varchar(32)
  - `analysis_status`：varchar(32)
  - `retry_count`：int
  - `error_code`：varchar(64)
  - `error_message`：varchar(1024)
  - `started_at`：datetime
  - `finished_at`：datetime nullable

#### 11.3 表：`user_auth_bindings`（可选）
- **用途**：当系统需要兼容多登录源时，维护内部用户与外部身份映射。
- **核心字段**
  - `id`：bigint，主键
  - `user_id`：varchar(64)，唯一索引
  - `provider`：varchar(32)
  - `provider_open_id`：varchar(128)

### 12) 核心流程（时序说明）
1. 用户登录后提交梦境内容到 `POST /dreams`。
2. 后端写入 `dream_records`（status=processing），并创建 `dream_tasks`。
3. 任务编排层调用文生图服务，成功后回填 `image_url`。
4. 任务编排层调用 LLM 解析服务，成功后回填 `analysis_json`。
5. 两个子任务都成功则状态置为 `succeeded`，否则置为 `partial_failed/failed` 并记录错误。
6. 前端轮询状态接口或通过后续推送机制获取结果，展示详情并归档到历史页。

### 13) 错误码草案
- `AUTH_401_UNAUTHORIZED`：未登录或登录态失效。
- `AUTH_403_FORBIDDEN`：访问了非本人资源。
- `DREAM_400_INVALID_PARAM`：梦境输入参数不合法。
- `AI_IMAGE_502_FAILED`：文生图调用失败。
- `AI_LLM_502_FAILED`：大模型解析调用失败。
- `TASK_409_ALREADY_PROCESSING`：任务仍在处理中，不允许重复触发。
- `SYSTEM_500_INTERNAL_ERROR`：系统内部错误。
