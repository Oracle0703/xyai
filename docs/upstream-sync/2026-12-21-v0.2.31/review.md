# v0.2.31 合并审核

2026-12-21 · `feature/hy/10250_merge_sub2api_231` · 第一父 `792b25eb991aaf0e23ce2505131b44452fc59d30` · 上游 `Wei-Shaw/sub2api main@eb78a3370021d777dba47b3c5774e8165c49eea3` · 2026-12-22 复核后已修正（见 §3），合并提交 `0a4540dfe42fbe31e07758ebca914d7d66b28371`。

## 1. 范围

本地 main 与跟踪的 github/main 一致，已含 v0.2.30。指定 SHA 对应 [v0.2.31](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.31)，版本文件一致。从共同基线 bbdd6de93 起上游变更 380 个文件，双方共同修改 73 个，Git 报告 13 个文件冲突。

## 2. 冲突与处理

以下 Go 文件除注明外均在 backend/internal/service。

| 文件 | 裁决 |
| --- | --- |
| backend/cmd/server/wire.go、wire_gen.go | 采用上游进程生命周期与定时任务锁，五个本地后台任务随旧 Worker 停止调度，Prompt Metrics 在请求清理阶段停止。同步兼容清理函数参数，重新生成 Wire。 |
| backend/internal/server/routes/gateway.go | 保留 models 动作校验与拦截，新增 interactions 挂接归档与拦截中间件。实际生效依赖 §3 的白名单、抽取与回复格式修正。 |
| content_moderation.go、content_moderation_redact.go | 采用上游新脱敏规则与安全事件日志，保留本地 contentModerationRedactSecrets=false 和 12000 字摘要。上游规则移入 applyContentModerationSecretRedaction 备用。 |
| model_protocol_catalog_test.go、ratelimit_service_ollama_429_test.go | 用上游逐例清缓存和按前值递增的方案替代本地时钟规避。 |
| openai_gateway_chat_completions_raw.go、openai_gateway_messages.go | 保留兼容 usage 和缓存明细解析，同时记录上游流式与非流式安全信号。 |
| openai_quota_service.go | 保留 GPT 展示专用只读查询与错误分类，采用上游普通查询、刷新和吊销处理。 |
| subscription_service.go | 采用上游归一化快照，空订阅返回未找到，保留部门权限与基础设施错误。 |
| frontend/src/components/layout/AppSidebar.vue | 采用上游渠道开关，保留独立 GPT 菜单。 |
| frontend/src/views/admin/RiskControlView.vue | 合并 Prompt Risk、Claude Safeguard 和 OpenAI 安全事件展示。 |

测试依赖冲突涉及三处。content_moderation_test.go、content_moderation_image_safety_test.go 的脱敏断言按本地开关分支，开关打开时仍执行上游断言。AppSidebar.channels.spec.ts 仅隔离本地 GPT 额度依赖，保留全部上游断言。

## 3. 本地能力

docs/features 下 31 份文档保留。归档与拦截、Token 分析、用户并发预设、组织与部门权限、GPT 额度和 IQ、Prompt Risk、Astra、图片工具、大请求压缩与空响应兜底继续沿用本地实现。没有迁回旧文档目录。

2026-12-22 复核发现初次合并有三处影响本地能力，已修正：

| 问题 | 影响 | 修正 |
| --- | --- | --- |
| 风控日志本地定制被上游覆盖 | 日志原文被脱敏，普通审核摘要从 12000 字缩到 240 / 4000 字 | 恢复开关与 12000 字，断言锁定在 `TestContentModerationLogKeepsLocalExcerptContract` |
| `/v1beta/interactions` 只挂了中间件 | 路径不在归档、拦截白名单内，Prompt Risk 只读 `contents`，三项都被绕过 | 加入两处白名单，新增 `gemini_interactions_input_local.go` 抽取 `input`，拦截按 Interactions JSON/SSE 格式回复，归档补 `interaction.usage` |
| Supervisor 模型下链路探针失效 | 探针只认 systemd MainPID，升级后采不到业务连接且不报错 | `tools/netprobe/collector.py` 改为同时识别同名 Worker 子进程，需重新部署才生效 |

`tools/astra_release.py` 同样只看 MainPID。用热重载换过程序后它会拒绝执行，完整重启后恢复，代码未改，写入[功能文档](../../features/openai-astra-reasoning-effort-design-cn.md#首次发布与备份)。

## 4. 上游行为

- Unix 默认切换 Supervisor + Worker。部署前确认服务单元、停止超时和重载方式，单进程回退用 SUB2API_NO_SUPERVISOR=1。
- 迁移 253 新增分组 8K 图片价格。独立生图倍率仅作用于图片 token，GLM-5.4、GLM-5.3-FlashX 兜底价上调。确定性 OpenAI 非流式 SSE 客户端错误从 502 变成 400。
- 接受 Gemini Interactions、Nano Banana 3、video_read 中继和预检、System One 模型范围、SearchApi 与异步图片结果有效期。没有另行修复上游缺陷。

## 5. 验证

初次合并（2026-12-21，修正前）：Go 1.27.5 在 backend 执行 `go test -p 1 -count=1 -timeout=60m -json ./...` 及 unit、integration 两个标签变体。按顶层测试计数，套件间有重叠。

| 套件 | 通过 | 跳过 |
| --- | ---: | ---: |
| default | 8817 | 14 |
| unit | 15258 | 41 |
| integration | 8289 | 18 |
| db/repository | 908 | 7 |
| db/securityaudit | 125 | 0 |
| img/repository | 1 | 0 |
| astra | 44 | 0 |

- pnpm 冻结安装、lint:check、typecheck、i18n、生产构建通过。Vitest 最终 465 文件、4014 项全过。首轮侧栏模拟缺项已处理，OAuth 超时复跑通过。第二轮 MCP 授权页下拉框断言波动，单文件连续三次和最终全量通过，未改断言或超时。
- Python Astra 回退 9 项、Go unit vet、embed 构建通过。隔离实例 /health、首页与入口 JS 均为 200。测试禁用外部价格下载，日志确认回退本地定价。
- Windows 直接生成 Ent 遇文件占用，恢复暂存版本后在仓库外对同一后端快照执行两轮 Ent、Wire 生成，第二轮无漂移。仅临时 go.sum 不同，未带回。Wire SHA256 为 493be249e09e23abc95f3e33abd1ce8396061dc25ba47fe1729cfd325c7a3b9e。
- 初次合并时，除上述依赖冲突涉及的单边测试文件及本轮文档，单边改动逐文件与对应父版本相同。复核修正另外改动 §3 所列文件及对应测试。无未解决索引项，空白检查通过。

复核修正后（2026-12-22）：

- Go unit 标签：internal/service 全包、cmd/server、internal/server、internal/handler、internal/config、internal/securityaudit 及子包通过，cmd 与 internal 的 unit vet 通过。默认标签：internal/service、internal/server、internal/handler 及子包通过。Linux amd64 构建通过。
- golangci-lint 2.14.0（Windows）对 internal/service、internal/server、internal/handler 只报 §6 所列 7 项上游 unused。
- 探针 42 项、Astra 发布工具 9 项 Python 测试通过。
- integration 标签、隔离仓储与前端套件未重跑，修正不涉及这些部分。

## 6. 遗留问题与验证边界

- golangci-lint 2.14.0 在 Windows 增量和全量均报告 7 项 unused，均在上游原样引入的 internal/server/graceful/protocol.go，调用方受 Unix 构建条件限制。Linux amd64 目标该包 lint 为 0。未实测 Unix 热重载，探针识别 Worker 只有模拟输出的单元测试。
- 上游普通内容审核的 `collectGeminiInteractionInput` 读不到 `type:"user_input"` 的 step，实测抽取结果为空，这类 Interactions 请求会漏过上游关键词与模型审核。字符串、content 数组和 `role` 轮次正常。按约定只登记，本地 Prompt Risk 已能读取。
- Token Analysis 对数组形态的 Interactions `input` 能统计用户文本，来源仍记 `unsupported_shape`。
- 124 升级到本版本前，先重新部署探针采集器或设 `SUB2API_NO_SUPERVISOR=1`。
- go mod tidy -diff 提示将已有的 testcontainers-go v0.40.0 调为直接依赖，保留原文件。未修改上游缺陷。
- 标准 integration 因 Docker 不可用跳过仓储整包。仓储和安全审计另用隔离 PostgreSQL 18.3、Redis 8.10.2 补跑。仓库外 overlay 注入测试连接，图片终态测试另用双客户端 TCP 替代 Unix socket 启动步骤，保留原断言。性能、执行计划、组织环境和并发缓存子项等存在跳过，未连接真实厂商、未发布。
