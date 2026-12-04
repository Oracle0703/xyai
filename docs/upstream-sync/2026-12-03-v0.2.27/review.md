# 0.2.27 上游同步审核

2026-12-03 · `feature/hy/10243_merge_sub2api_227` · 提交前审核

## 1. 范围

| 项目 | 内容 |
| --- | --- |
| 第一父 | 本地 `main@e777ad2cb9c4d049a7b14b9f0cc2204df15ba775`，与跟踪分支 `github/main` 一致 |
| 第二父 | `Wei-Shaw/sub2api main@4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5`，即 tag `v0.2.27`，`VERSION=0.2.27` |
| 共同祖先 | 上一轮 0.2.26 上游提交 `f53641e53c8da5efd959595c1eac696bdc0a3a57` |
| 上游增量 | 85 个提交、179 个路径。134 个路径仅上游改动，865 个仅本地改动，45 个双方均改动，其中 8 个文本冲突 |
| 数据库 | 上游增量没有 migration 或 Ent schema 变更 |
| 工作位置 | 冲突解决、修复与验证在临时工作区 `E:/tmp/sub2api-merge-227-10244`（分支 `feature/hy/10244_merge_sub2api_227`）完成，随后把暂存树原样迁回主工作区 `E:/allsite/xyai` 的 `feature/hy/10243_merge_sub2api_227`，第一父与第二父相同 |

合并分两步完成：先解决 8 个文本冲突，随后独立复核发现冲突块之外的 6 项问题并修复。本文记录最终结果，复核结论见第 3 节。

## 2. 冲突与处理

| 文本冲突路径 | 裁决 |
| --- | --- |
| `backend/internal/handler/admin/content_moderation_handler.go` | 保留本地 Prompt Risk 的读取、保存、测试三个接口，加入上游排除账户候选搜索 `SearchAccounts` |
| `backend/internal/handler/openai_gateway_handler.go` | `Retry-After` 采用上游 `applyRateLimitRetryAfter`，删除本地 `copyFailoverRetryAfter`；保留本地独立上下文校验副本 `codexStandaloneContextValidationBody` |
| `backend/internal/securityaudit/coordinator_legacy.go` | 上游 `SkipLegacy` 短路与 `AccountID` 透传，加本地 `PromptRiskJudgeHeader` 透传 |
| `backend/internal/securityaudit/prompt_types.go` | `Request` 同时带上游 `AccountID`、`SkipLegacy` 与本地 `PromptRiskJudgeHeader` |
| `backend/internal/service/content_moderation.go` | 7 处快照构造全部合并双方字段：上游 `compiled`、`evalDigest`、`stopCh` 与本地 `promptRiskConfig`、配置注入、judge 并发信号量。本地独有的 `replaceRuntimePromptRiskConfig`、`replaceRuntimeRiskControlEnabled` 重建快照时补带上游新字段 |
| `backend/internal/service/content_moderation_runtime_cache_test.go` | 本地的确定性过期写法（TTL `time.Minute` 加手动改 `loadedAt`）加上游的 `t.Cleanup(svc.Stop)` |
| `backend/internal/service/openai_gateway_forward.go` | 上游连接重置同账号重放，叠加本地 `doOpenAIUpstreamReportingTransport`（Token Analysis 需要 `viaPlugin`）。重放条件与上游一致 |
| `frontend/src/views/admin/RiskControlView.vue` | 保留本地 Prompt Risk 面板与页签，加入上游排除账户选择器 |

## 3. 本地功能核对

第一父的 `docs/features/` 文件无删除。冲突块之外的交叉点如下，前四项来自独立复核。

| 交叉点 | 证据与处理 |
| --- | --- |
| Prompt Risk 与排除账户 | 上游把审计推迟到选号后，选中排除账户时不调用 `Check`；本地 Prompt Risk 在 `Check` 内，随之被跳过。而 WS 后续轮带账户直接进 `Check`，原顺序下 Prompt Risk 先于排除判断，同一 prompt 走 HTTP 放行、走 WS 被拦。本轮合并裁决采用上游语义：排除账户同时豁免 Prompt Risk。`Check` 中排除账户判断移到 `evaluatePromptRiskStage` 之前，两条路径结果一致。上游文件未改。合同写入 `docs/features/codex-prompt-risk-filter-design-cn.md` §2、§5.1、§11；回归为 `TestPromptRiskFollowsExcludedAccountGate`、`TestExcludedAccountAlsoExemptsPromptRisk` |
| `Retry-After` | 上游完整覆盖本地 `copyFailoverRetryAfter`，按"上游完整覆盖则删除本地重复实现"处理：本地测试 `TestCopyFailoverRetryAfterRejectsUnsafeRawValues` 仍调用已删除函数，`-tags=unit` 下 handler 包无法编译。改写为 `TestApplyRateLimitRetryAfterNeverForwardsRawValues`，断言下游只收到重新生成的整数秒或无头；删除已无调用方的 `service.IsSafeRetryAfter`，passthrough 仍用 `isSafeRetryAfterAt` |
| Codex 独立上下文（本地 #8680 残留） | 按"被上游替代的本地 cherry-pick"逐项核对。上游 0.2.27 对 `agent` namespace 不再枚举名称，`browser_tabs` 及未知名称都改写为 user message。三方对照：`agent/browser_tabs` 第一父原样转发，上游与合并结果改写；`agent` 未知名称第一父 400，上游与合并结果改写；`guardian/*`、`cloud_threads/send_message` 上游 400，第一父与合并结果原样转发。本地 `openai_standalone_context.go` 删除 `agent` 分支与 `validCodexBrowserContext`，其余生产者保留；`openai_standalone_context_test.go` 期望随之更新，bootstrap 并存用例改用 `guardian` 生产者保持原覆盖 |
| 连接重置重放 | 首轮解决冲突时多加了 `!viaPlugin &&`，双方都没有这个条件，会让经插件传输的请求永不重放。已删除，条件与上游一致（依赖 `PluginTransportError.RequestSent`） |
| `buildSecurityAuditRequest` | 上游改为 `buildSecurityAuditRequestFromLegacy`；本地 `security_audit_helper_test.go` 仍用旧签名，保留一个转调包装，不改断言 |
| 防递归签名头 | `X-Sub2API-Prompt-Risk-Judge` 经 `buildContentModerationInput` 进入审核输入，推迟路径克隆同一输入，选号后的 `Check` 仍能识别 judge 回环 |
| 新管理路由 | `GET /api/v1/admin/risk-control/accounts/search` 未加入 `admin_permission.go` 白名单，子管理员默认拒绝 |
| 新网关入口 | 上游没有新增网关路由。调用 `checkSecurityAudit` 的入口都是上游文件，选号后均有账户闸门或 `WithAccountModerationHook`；本地没有独立的审计入口 |

Git 硬门：134 个仅上游路径逐 blob 等于第二父，生产与测试均无偏离。仅本地路径中有 5 个代码文件因上述适配改动：`openai_standalone_context.go` 及其测试、`openai_gateway_passthrough.go`、`content_moderation_merge_contract_test.go`，以及新增的 `prompt_risk_excluded_account_test.go`；另有 Prompt Risk 设计文档与 4 个 wiki 页。自动合并的双方修改路径中，只有 `security_audit_helper.go` 多出上述包装。

Token Analysis、请求归档与拦截、组织和部门权限、图片生成、并发预设、用户用量账户列、OpenAI 请求语言改写与 Grok 自动 effort 沿用第一父入口，对应的双方修改文件逐个三方比对无行为冲突。

## 4. 采用的上游行为

采用排除账户、`Retry-After` 下发、连接重置重放、Codex 独立上下文归一化、Codex 目录 ETag、WS 桥接历史上限、failed 事件的安全审查详情剥离、调度缓存跳过未变化账号、账号级自动停调阈值的平台扩展，以及发布说明列出的其余修复。新增配置 `gateway.retry_after_max_seconds`（默认 300）。

上线前需告知下游的行为变化：

| 变更 | 影响与入口 |
| --- | --- |
| 配置任一排除账户后，审计范围内的请求推迟到选号后审计 | 被拦截请求已计入的 RPM、预占额度不回滚（上游发布说明）。本地 Prompt Risk 跟随同一时机，judge 调用发生在选号之后。`content_moderation_account_gate.go` |
| 排除账户同时豁免 Prompt Risk | 给共享 OAuth 账号配排除等于关掉它的 Prompt Risk 保护；本轮合并裁决，见第 3 节 |
| 账号耗尽后的 `Retry-After` 只在上游明确 429 时下发，整数秒，上限 300 | 此前本地转发原始值（最长 7 天，含 5xx）。`service/retry_after.go` |
| 限流与号池冷却错误新增 `Retry-After` | 无可用账号的 429/503 带调度器给出的最早恢复时间。`no_account_error.go` |
| `agent` namespace 不带 `call_id` 的输出一律改写为 user message | 此前未知名称返回 400。`openai_page_context.go` |
| OpenAI 上游出字前连接重置时同账号重放一次 | 首次请求若已被上游接收，上游侧可能重复计费。`openai_upstream_connection_reset.go` |
| Gemini 4 Argon / Carbon 调整为正式价 | 输入、输出、缓存读取单价翻倍 |
| Responses 转 Anthropic 启用 thinking 且未指定 `max_output_tokens` 时抬高 `max_tokens` | 抬到 budget+1000。`apicompat` |
| Antigravity 会话中途的 system 消息保留原位 | 缓存读取 token 占比上升，计费构成变化。本地 `NeutralizeSystemIdentity` 只处理顶层 system，不受影响 |
| 生成的 Codex `config.toml` 沙箱联网项改为 `[sandbox_workspace_write] network_access = true` | 前端配置模板 |

## 5. 验证

Go 1.27.4，Windows。以下均在修复后的工作区执行。

| 验证项 | 结果 |
| --- | --- |
| 构建 | `go build ./...` 通过；`go vet -tags=unit ./internal/handler/ ./internal/service/` 通过（修复前 handler 报 `undefined: copyFailoverRetryAfter`） |
| Go unit 全量 | `go test -tags=unit -p 1 -count=1 ./...`：63 个包通过，0 失败 |
| Go 默认全量 | `go test -p 1 -count=1 ./...`：57 个包通过，0 失败 |
| Go integration | `go test -tags=integration -p 1 -count=1 ./...`：57 个包通过，0 失败。本机没有 Docker，仓储 `TestMain` 跳过整包，数据库用例不计入通过；本轮没有另起独立 PostgreSQL / Redis |
| Go lint | golangci-lint 2.14.0（Go 1.27.4 构建）：`--new-from-rev=HEAD` 增量与全量（`--max-same-issues=0 --max-issues-per-linter=0`）均为 0 issues |
| 前端 | `vue-tsc --noEmit`、ESLint 通过；Vitest 全量 455 个文件、3855 个用例全部通过；生产构建（含 i18n 键完整性检查）通过。首轮 Vitest 有 11 个文件报 `ERR_MODULE_NOT_FOUND`，原因是依赖安装进程尚未结束，属环境问题，安装完成后重跑全过。本机内网 npm 源下 `pnpm install` 在 `Already up to date` 后不退出，依赖树本身完整 |
| 嵌入式构建 | 前端构建后 `go build -tags embed -trimpath ./cmd/server` 通过，二进制报告 0.2.27 |
| 探针复现 | 修复前在暂存树副本上运行探针：未配置排除账户时选号前拦截；配置后选中排除账户放行、选中普通账户拦截、WS 后续轮绑定排除账户仍拦截。修复后同一场景固化为 `TestPromptRiskFollowsExcludedAccountGate`，WS 后续轮与 HTTP 一致 |
| 时序用例 | `TestContentModerationRuntimeSnapshotRefreshFailureKeepsStaleConfig` 修复前 `-count=20` 通过，修复后随 unit 与默认全量通过 |
| 迁回主工作区 | 迁回后 `git write-tree` 与临时工作区的暂存树同为 `cf971f0d7e70f305dfd9b0558f8040cd2b8a7734`，之后只改了本文件、台账和 Prompt Risk 设计文档里的分支名。主工作区复跑 `go build ./...`、`go vet -tags=unit`（handler、service、securityaudit）及本轮新增与改写的定向用例，均通过 |
| Git 硬门 | `git ls-files -u` 为空，无冲突标记，`git diff HEAD --check` 通过；134 个仅上游路径逐 blob 等于第二父；`docs/features/` 删除为 0 |
| 文档 | 本轮只有本文件一份审核记录；`merge-log.md` 追加一条；wiki 更新 README、backend、ops、security-and-reliability 四页，未新增页面，wiki 图谱未刷新；`playbook.md` 增加两条跨版本规则（内容审核调用时机、unit tag 编译） |

## 6. 遗留问题

| 项目 | 证据与判断 |
| --- | --- |
| Prompt Risk 单独生效时排除账户不起作用 | 推迟条件 `ShouldDeferForAccountExclusion` 只看内容审核范围，是上游函数，本轮不改。内容审核关闭或分组不在其范围时，Prompt Risk 仍在选号前执行。需要时另开分支把推迟条件扩到 Prompt Risk 范围 |
| passthrough 错误信封的 `Retry-After` | 仍按本地规则转发原始值（1–604800 秒或 7 天内日期），与上游新的 300 秒上限口径不同。仅本地路径，本轮保持第一父行为，是否对齐另行决定 |
| 是否精简本地 Prompt Risk | 上游关键词拦截是子串硬拦并计入封禁，没有分级、词边界、observe、豁免；上游 Prompt Audit 的 guard 模型只与本地 judge 重叠。整体下线需先看生产 observe 期命中数据，不在合并分支处理 |
| 数据库与启动验证 | 独立 PostgreSQL / Redis 仓储包、隔离启动后的健康检查未在本轮执行。上游新增的排除账户查询（`repository/content_moderation_accounts.go`）没有 SQL/仓储集成测试，现有 `content_moderation_accounts_unit_test.go` 只覆盖 UTF-8 截断 helper；本轮只读了 SQL：使用 `accounts`、`account_groups` 既有列，参数化查询。Ent/Wire 生成未重跑：上游增量与合并结果都没有改动 `ent/`、`wire.go`、`wire_gen.go`，生成代码沿用第一父 |
| 临时工作区 | `E:/tmp/sub2api-merge-227-10244` 与分支 10244 仍保留同一份未提交的合并，本分支提交后可中止并移除。主工作区第二次解决冲突的中间结果未采用（4 处标记未解决、丢失上游 `AccountID` 透传与共享 HTTP client、一处语法错误），原文件备份在仓库外 |
