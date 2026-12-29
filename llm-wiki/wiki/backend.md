# 后端知识基线

## 上游同步 0.2.33

- Chat 转 Anthropic 用 reasoning_details 往返携带签名 thinking 和 redacted_thinking，签名失效可剥离后重试。首字前的 SSE 心跳不算有效输出，排查切号时区分首字、连接开始和错误帧。
- composite_platform.go 先保存原始请求档位和本地 Astra 偏好。openai_reasoning_effort_policy.go 按客户端模型匹配映射，待定 Persistent 按实际目标识别。注意 GPT-6.3 的 disabled 与公开接口 reasoning.experimental.persistent，核对用量时分开看请求和实际转发。Astra 本地限档、热关闭与 WS 续轮仍需单独验收。
- `WithAppliedOpenAIReasoningEffortPolicy` 记录入口已执行映射的分组。选号回落到其他分组后，`openAIHTTPReasoningPolicy` 为 Astra 改读新分组的规则。新增读取入口策略的代码时，也要考虑分组可能已切换。

## 上游同步 0.2.32

- Claude Opus / Sonnet 5.6 支持 1M 上下文、adaptive thinking 和 `output_config.effort`。Bedrock 默认映射到 global 推理配置，见 `backend/internal/domain/constants.go` 与 `backend/internal/pkg/claude/`。
- `backend/internal/service/openai_gateway_passthrough.go` 在每次发送前从最终请求体取实际模型，缺失时用去空白的请求模型。压缩换模重试按本地 Astra 快照重算推理强度，再设置 UpstreamModel 并重新开始观察响应模型。不要在 Astra 去后缀时提前固定 UpstreamModel。
- OpenAI Responses 清理占位工具，Codex OAuth 剥离 `max_tool_calls`。组合分组选号失败可按平台配置错误透传，见 [组合分组说明](../../docs/COMPOSITE_GROUPS.md#custom-response-when-no-account-can-be-selected)。

## 上游同步 0.2.31

- `backend/internal/server/routes/gateway.go` 的 `POST /v1beta/interactions` 经过分组级归档与路由级拦截，模型从请求体读取。原 models 通配入口仍先验证 action。见 `gemini_interactions_handler.go`、`gemini_interactions_service.go`。
- 该入口的本地接入点：`request_archive.go` 与 `request_intercept.go` 的路径白名单（中间件挂上路由但不在白名单时不生效）、`gemini_interactions_input_local.go` 的用户文本抽取（Prompt Risk 与拦截共用）、拦截回复的 Interactions JSON/SSE 格式。归属 `gemini` 拦截范围。Token Analysis 能统计用户文本，但数组形态 `input` 的来源仍显示 `unsupported_shape`。
- OpenAI OAuth 增加 video_read 能力预检，API Key 另走 `codex_video_read_apikey_relay.go`。非流式 SSE 确定性客户端错误返回 400 invalid_request_error，不计账号错误率。Codex OAuth 保留 max_output_tokens。
- `backend/cmd/server/wire.go` 将并发预设、Token 自动索引、组织汇总、GPT 额度及 IQ 后台任务接入旧 Worker 排空阶段，Prompt Metrics 在请求结束后的清理阶段停止。

## Codex 视频读取与缓存前缀

- `backend/internal/server/routes/gateway.go` 同时注册 `POST /v1/files`、`DELETE /v1/files/:file_id` 和无版本别名。直连 OpenAI OAuth 的非流式 Responses 请求带暂存视频时，`OpenAIGatewayService.Forward` 提前进入 `codex_video_read_bridge.go`，逐轮处理工具结果。普通 Responses 的 Astra 预处理位于该分流之后。
- GPT-6.2/6.3 Codex OAuth 普通转发把 input 中的 system 就地改成 developer。需要合成默认提示时使用可缓存前缀，压缩请求单独判断。分组策略与转发用量均用 `latestResponsesInputEffort` 选择最后一个可识别更新，忽略尾部未知档位，保留历史前缀。WebSocket 上行保留 additional_tools 声明 ID，桥接回 HTTP 再压缩。

## GPT-6.3 Astra 与推理等级

- 本地规则启停由 `backend/internal/service/openai_astra_switch.go` 的 `astraEffortEnabled` 判断。`withAstraHTTPSwitch` 按 HTTP 请求固定决定，`beginAstraWSTurn` 在每轮读取并复用于本轮重试。关闭时不再执行 Astra 专属的注入、模型后缀、会话继承覆盖、回放同步和压缩重算。通用分组策略、模型校验、Chat 默认值和 Grok 逻辑仍生效。操作见 [ops](ops.md#astra-紧急回退)。
- 档位来源依次为分组档位、全局档位、medium。全局档位是系统设置 `openai_astra_reasoning_effort`（`SettingService.GetOpenAIAstraReasoningEffort`，60 秒缓存，保存后本实例立即生效），值为 `off` 时对所有没有分组档位的分组关闭规则，不等于 `max`（max 仍会补给未指定的请求）。分组档位来自模型为 `gpt-6.3-astra`、请求值为 `max` 的映射（`astraGroupLevel`），`max` 转 `max` 等同只对该分组关闭规则，但只用 low 至 max 后缀选档的请求（`astraSuffixOnly`）仍走本地规则，把后缀转成明确的出站档位，使发送与计费一致。HTTP 由 `beginAstraHTTPAttempt` 按次固定，WS 由 `beginAstraWSTurn` 按轮读取并返回，后续步骤沿用该值、不再读设置，切组后重新判断。Codex 会把目录默认档位当明确选择发出，所以 `openai_astra_codex_catalog.go` 在目录计算 ETag 前把 6.3 Astra 的 `default_reasoning_level` 改成同一档位，新增目录出口时须接入。内置目录原默认是 low，全局为默认 medium 时也会改成 medium。映射只检查用户明确写的档位，网关补的档位只受分组上限约束。紧急开关关闭后，分组档位映射退回普通映射，按请求里的模型名匹配，只改写明确的 max；Responses、Chat 的等价拼写和未带 model 的 WS 续轮不命中。见[全局档位与分组档位](../../docs/features/openai-astra-reasoning-effort-design-cn.md#全局档位与分组档位)。

- 本地 [Astra 强度规则](../../docs/features/openai-astra-reasoning-effort-design-cn.md) 入口为 `backend/internal/service/openai_gateway_astra_effort.go`。仅限 OpenAI 账号和 GPT-6.3 Astra 实际目标。`astraModelChoice` 识别标准名、等价分隔符、可选 `openai/` 与已知档位后缀。用户直接指定日期快照、业务别名、其他命名空间均不适用。先按原名映射，命中后消除出站模型上的档位后缀。
- `WithAstraOriginalEffort` 在 HTTP 分组改写前按协议保存原值。Chat 优先 `reasoning_effort`，Messages 优先 `thinking.type=disabled` 和 `output_config.effort`，Responses 与 WS 使用最后一条有效更新或 `reasoning.effort`。字段优先于模型后缀。明确档位取它与当前档位中较低者，缺省取当前档位，none、minimal 最高 medium。缺省及 none、minimal 遇更低的分组上限取上限，明确超限按组策略，minimal 上限明确拒绝。这些拒绝在选定账号后才发生，`ReportOpenAIAccountScheduleResult`（`openai_account_scheduler.go`）对 `IsReasoningEffortPolicyDenied` 直接返回，不计入账号健康与错误率。
- WS 逐轮经 `prepareOpenAIWSTurnEffort`，清理回放项后重新定位最后有效的 `configuration_update`。池化和 HTTP 桥重建历史后，`syncAstraReplayEffort` 用本轮档位同步出站副本，避免历史指令覆盖当前选择。动态档位按标准值提取，保留 disabled，缺少顶层值不清空更新。验证用 `go test -tags=unit -count=1 -run '^TestAstra' ./internal/service ./internal/handler`。
- `astraCompactEffort.forRetry` 只保留分组处理后的固定档位和有效更新。离开 Astra 时沿用目标协议的 none、minimal 和 OAuth mode 规则，不还原整块对象。按目标生效更新重算用量与首包超时，保留用户原始档位。
- `internal/pkg/openai/constants.go` 的 `GPT63ModelID` 识别 `gpt-6.3-astra`、日期快照与已知后缀。转发保留日期快照。工具调用要求 Responses，透传和转换路径清理不支持的采样参数。通用模型校验拒绝 `none`、`minimal`，支持 low 至 max 及 Fast，不支持 Ultrafast。模型能力与本地实际出站档位分开维护。
- `openai_reasoning_effort_policy.go` 先映射再限档。GPT-6.3 的 `disabled` 与公开 API 的 `reasoning.experimental.persistent` 对象表示持久推理。配置上限时按组策略拒绝或降到上限，降档移除该对象，保留其同级属性。`input[]` 每次检查最后一条可识别的 `configuration_update`。WS 使用别名时，映射前可能识别上一条固定等级，映射后才识别最新的 `disabled`，两个条目都可能被改写。
- Chat 默认等级注入只检查固定等级字段与模型后缀。账号别名映射到 GPT-6.3 时，带 `reasoning.experimental.persistent` 对象的请求仍可能被补入顶层默认等级，直转降档后与嵌套等级不一致。复核 `applyDefaultOpenAIReasoningEffort` 时需同时检查两个字段及用量记录，见[合并审核第 6 节](../../docs/upstream-sync/2026-12-14-v0.2.29/review.md)。
- HTTP 和 WebSocket 都要按最终模型复核持久推理。WS 池化及透传路径在模型映射后保留本地 `prepareGrokAutoWSEffort`，再调用 `enforceOpenAIWSGPT63PersistentCeiling`。本地 Grok 具体等级的求值仍由 `evaluateReasoningEffort` 处理。

## Composite 账号池与协议转发

- `composite_route_resolver.go` 可将同一模型的多平台账号解析为候选池。调度保留粘性、优先级与负载选择。依本次选中的实际平台执行渠道映射和计费。支持多种上游协议的账号优先使用入站协议，其他可兼容文本入口在 Chat Completions、Responses、Messages 之间转换。各端点的准入条件见 `server/routes/gateway.go` 和 `handler/composite_pool_attempt_policy.go`。
- Responses 子路径在本地请求归档后校验，合法普通请求继续进入 RequestIntercept 与上游分发。原生 `input_tokens` 执行后结束 Gin 链，不兼容平台返回 404。OpenAI 原生 HTTP 在插件未接手后执行 Codex zstd，Token Analysis 继续记录实际传输方式。
- Codex 入口保留本地 guardian、cloud_threads 等独立消息白名单。普通 Responses 转发由上游识别无 call_id 的 ExternalMessage，保留 namespace 和 item id；compact 或需扁平化的 OAuth 路径按目标协议去除 namespace，仍保留 id。入口放行和最终出站整形应分别验证。
- Gemini 账号可经 `/v1/responses` 回放 `previous_response_id`。缓存记录同时校验用户和 API Key，默认有效 24 小时。搜索选项可映射到 Gemini，`groundingMetadata` 转为三类入站协议各自的结构化搜索和引用。入口见 `gemini_responses_compat_service.go`、`gemini_responses_state.go` 和 `gemini_grounding.go`。
- GPT Image 2.6 的 generations 接受 `images`/`image`、`mask` 与 `markup`，输入图片纳入审核。edits 在上游 404/405 时可回退 generations。本地 `/image-gen` 页面继续使用既有历史和 Key 偏好。

## Responses 回退与内容审核队列

- 内容审核排除账户（0.2.27）：`service/content_moderation_accounts.go` 提供 `IsAccountExcluded`、`ShouldDeferForAccountExclusion`、`SearchAccounts` 与编译后的范围快照（`moderationCompiledScope`，随运行时快照按配置哈希复用）；`handler/content_moderation_account_gate.go` 在各网关入口选号后执行被推迟的审核。`securityaudit.Request` 增加 `AccountID`、`SkipLegacy`，与本地 `PromptRiskJudgeHeader` 并存。本地 `replaceRuntimePromptRiskConfig`/`replaceRuntimeRiskControlEnabled` 重建快照时必须带上 `compiled`、`evalDigest`。`ContentModerationService.Stop` 结束后台 worker 并等待运行时刷新，测试用 `t.Cleanup(svc.Stop)`。入口顺序与 Prompt Risk 的关系见 security-and-reliability。
- OpenAI 上游在首个客户端字节前遇到连接 reset/EOF 时，同账号换新连接重放一次（`openai_upstream_connection_reset.go`）；插件传输报告请求已发出（`PluginTransportError.RequestSent`）时不重放。本地 `doOpenAIUpstreamReportingTransport` 只多返回 `viaPlugin` 供 Token Analysis 标记，不参与重放判断。
- `forwardResponsesViaRawChatCompletions` 先按映射后的模型校验请求。模型工具调用要求 Responses、当前账号仅支持 Chat 时，有账号仓储的网关在转换或写响应前返回请求级切换信号；直连调用返回 400。通过校验后继续使用本地 compatible 账号选项和 reasoning 缓存转换请求。
- Codex 独立上下文：`agent` namespace 不带 `call_id` 的输出全部由上游 normalizer 转为 user 消息（0.2.27 起不枚举名称，含 `browser_tabs`、`terminal_info`）；`openai_standalone_context.go` 只处理其他 namespace 中未被上游接管的生产者。Antigravity 工具结果批次先于夹杂的文本和媒体输出。
- Antigravity 的无版本 Codex 开场白 `You are Codex, a coding agent.` 由上游正则改写为 `You are an AI agent.`。上游正则不认的近似句（缺句号、更长的句子等）继续由本地 `client_identity.go` 通用规则改写为 `You are an AI agent, ...`，与 Cline、OpenCode 等客户端一致；`attribution_test.go` 和 `antigravity_gateway_compat_test.go` 中上游“原样透传”的期望已改为本地结果，上游同步时保留。
- `NewContentModerationService` 按需分配异步审核队列，同时初始化本地 Prompt Risk 判定器的并发信号量。排查队列行为见 `content_moderation_queue_lazy_test.go`，风控结果分类见 security-and-reliability。

## 账号请求头与透传错误

- `Account.ApplyHeaderOverrides(ctx, headers)` 接收出站上下文。网关推理使用请求身份，跨用户共享的模型列表和本地 GPT 降智后台探测使用 `withoutHeaderOverrideRequestScope`。静态自定义头仍生效。
- OpenAI API Key passthrough 使用上游的错误透传规则，识别结构化 400 的 `invalid_encrypted_content` 并脱敏。compact SSE 的容量错误映射与上下文过长错误码由 `openai_compact_stream_bridge.go` 处理。测试见 `openai_passthrough_error_forwarding_test.go`。

## 搜索、模型调度与协议转换

- Web Search Emulation 的 provider 支持 `exa`，配置经 `websearch_config.go` 校验，实际请求由 `internal/pkg/websearch/exa.go` 发送。工具结果支持回传来源。Grok 服务端搜索的计费取值见 data-and-domain。
- Responses → Chat 传递 `stop`，保留 compatible 账号按需移除 temperature/max_completion_tokens 与流式 usage 的选项。Grok 自动强度仍按最终出站模型判断。OpenAI OAuth 调度识别外部厂商模型，包含 passthrough，System One 应用账号模型映射。
- Claude Code 在最后一条 user 消息命中压缩提示时，原 1h 注入路径将断点设为 5m。Codex HTTP 独立上下文中，上游接管计划和未命名来源，分别接受非空字符串（可全空白）及任意字符串（可空）；IDE 上下文须有非空白文本。

## 缓存快照、GPT-6.2 与流式超时

- Anthropic 5m/1h 写入分项在原生/Chat/Responses 桥接中保留缺省与显式值，累计快照不重复相加；`ClaudeUsage.billingUsageTokens`、`OpenAIUsage.billingUsageTokens` 和 `allocateCacheCreationBillingTokens` 统一计费投影，未分类写入量按上游 5m 回退规则处理。OpenAI 30m/12h 仍是独立桶，不与 Anthropic 桶混用。
- Responses 转 Anthropic 终态同时有顶层 `usage` 和 `response.usage` 时，后者优先。本地 `openai_gateway_messages.go#handleAnthropicStreamingResponse` 先补兼容缓存字段再复制；只有嵌套 usage 缺省时才复用顶层对象，兼容源路径必须随之选择。上游的优先级调整已由该本地顺序覆盖，不能因重复赋值覆盖最终结果。回归：`TestResponsesTerminalUsageMatchesAnthropicOutput`、`TestAnthropicConverterOutputCacheFields` 及本地 compatible cache 用例。
- GPT-6.2 Sol/Astra 模型目录与 Codex metadata、别名、effort、价格沿上游：工具调用要求 Responses；拒绝 `none`/`minimal`，支持 low/medium/high/xhigh/max，移除不支持的 temperature/top_p。OAuth 强制 Ultrafast 先看 Pro 权益（pro/chatgptpro：Sol；promax：两者），再看账号 manifest；API Key 沿上游策略。配置模型清单不授予实际账号资格。
- 原生 Chat 流在 Scanner 即将再次读取上游前统一 flush，并在结束时刷新余量；DeepSeek reasoning 占位与 Ollama reasoning 回填改为单遍编辑，定位失败沿上游逐条回退。
- OpenAI SSE 空闲超时使用 Timer 按最后读取时间重设。模型输出前（仅 keepalive）允许进入首输出切换预算，最多一次账号切换；已输出模型内容时保持报错终止。实现与边界见 `openai_gateway_response_handling.go`、`openai_stream_idle_timeout_test.go`，不扩大本地路由或权限。
- 本轮来源、冲突裁决与验证：`docs/upstream-sync/2026-11-18-v0.2.23/review.md`。

## 0.2.22 合并增量

- 分组 `force_openai_ultrafast`（migration `251_group_force_openai_ultrafast.sql`）：对支持 Ultrafast 的模型在全局 Fast/Flex 策略前强制 `service_tier=ultrafast`，优先于 `force_openai_fast`；只在管理 DTO（`dto.AdminGroup`）暴露。
- OpenAI passthrough 账号默认仍不按模型映射/白名单过滤；账号 extra `openai_passthrough_model_filter=true`（仅 passthrough 开启时有效，`Account.IsOpenAIPassthroughModelFilterEnabled`）才参与调度、默认模型补全与 allowlist 的模型筛选。
- 工具 schema 的 `pattern`/`patternProperties` 按 OpenAI 的 Python `re` 规则剔除（lookaround、`(?<name>`/`(?'name'`、未知字母转义），见 `openai_responses_tool_schema.go#hasUnsupportedOpenAIRegexPattern`；本地 `sanitizeOpenAIResponsesTextFormatSchemaFormats`（`text.format` JSON schema 不支持的 `format` 删除）与之并存，由 `openai_gateway_forward.go` 调用。
- 分组日汇总改为非阻塞重建与保留期下界（规则见 security-and-reliability）；`dropUsageLogsPartition` 多一个本地 `monthStart` 参数，用于同一事务里给组织用量日汇总整月标脏。
- 其余上游增量（Gemini 4 Carbon/Hydrogen、Vertex 多区域、调度快照合并、按用户通道合并扣费、上游 TCP keepalive、定价启动后台校验、SSE keepalive 后错误、Messages bridge 首内容前 failover 等）均原样采用，清单与验证见 `docs/upstream-sync/2026-11-17-v0.2.22/review.md`。

## 缓存写入时长与网关兼容

- OpenAI usage 新增 30m/12h 写入桶；`openai_gateway_response_handling.go#openAICacheCreationTTLTokensFromUsage` 仅在上游两个分项都是非负整数且合计等于 aggregate 时采纳，否则继续通用缓存写入价。`RecordUsage` → `UsageTokens`/`UsageLog` → repository/DTO 贯通；本地 compatible cache helper 仍只补正值，不清除上游分项。
- `openai_gateway_messages.go` 先校验显式原始 effort，再转换、应用分组策略，最后验证最终请求；默认 effort、thinking 清理、Prompt Metrics/Risk、Token Analysis 和请求时区接线保留。`encrypted_function_args` 在协议转换中保留显式 null/空数组，外部 reasoning envelope 按上游规则忽略。
- Codex Responses 入口拒绝非法 UTF-8。HTTP Responses 上 Codex 注入的独立上下文按上游 #8769（0.2.22）改写为 user message：`handler/openai_page_context.go#normalizeCodexUntrustedContext` 处理 `namespace=agent`、无 `call_id`（或空串）的全部 `function_call_output`（0.2.27 起不限名称）：page snapshot（`codex_apps_open_page`、`codex_apps_selected_page_part_N_of_M`）、`browser_info`、`browser_tabs`、`terminal_info`、`goal_objective`、`untrusted_context`、`ide_context`、`proposed_plan`、`untrusted_content` 保留形态检查，其余名称直接包成 `<external_NAME>`（名称不合规时为 `<external_agent_context>`）；automation/delegation bootstrap 由 `normalizeCodexAutomationBootstrap`/`normalizeCodexDelegationBootstrap` 改写为正文直接等于 output 的 user message。上游不识别的生产者保留本地 #8680 的原样转发：`handler/openai_standalone_context.go#codexStandaloneContextValidationBody` 在 `validateFunctionCallOutputRequest` 的校验副本里剔除精确白名单项（3 个 `guardian/guardian_*`、`cloud_threads/send_message`，以及 bootstrap normalizer 因并存而放弃改写的 automation/delegation），原始请求不改；service 侧 `filterCodexInputWithOptions` 与 `stripOpenAIResponsesInputNamespaces` 对带 `name`、无 `call_id` 键的 `function_call_output` 不合成 `call_id`、不删 `id`/`namespace`。上游文件 `openai_page_context.go` 保持等于上游，新增生产者时改本地文件；回归入口为 `openai_standalone_context_test.go#TestCodexStandaloneContextResponsesEntry`。上游同步时不要把 #8769 视为 #8680 的完整替代；`agent/browser_tabs` 已在 0.2.27 交给上游，本地分支与 `validCodexBrowserContext` 已删除。RequestArchive 在路由层保存改写前的原始请求体。`codex.rate_limits`/`codex.response.metadata` 不提前提交首输出。WS 复用连接启用搜索时仅在完整历史可重建时重连；后续 turn 失败不得回放首次消息，passthrough TTFT 使用当前 `openai_ttft_mode`。
- `securityaudit/prompt_worker.go` 在入队后唤醒本进程 worker；账号 hydration 失败归还已取得的并发槽位；Antigravity 手动额度查询传 force，跳过缓存但仍经过 singleflight。子管理员用量只读查询不因此清除账号错误。
- Claude Fable/Mythos 5.2 模型目录、effort、协议与 fallback 定价沿上游；配置模型名称不授予实际账号访问权限。源版本及验证统一见 `docs/upstream-sync/2026-11-11-v0.2.21/review.md`。

## 0.2.20 管理 MCP、全权密钥与网关资源边界

- `internal/managementmcp` + `routes/mcp.go`：`/api/v1/mcp`（POST/GET/DELETE）在私有 gin 路由里复用 `RegisterUserRoutes`/`RegisterAdminRoutes`，只开放 `managementmcp/catalog.go` 固定工具（`DispatchAuth` 要求 method+FullPath 与工具一致）。OAuth 发现/注册/令牌在 `RegisterMCPOAuthRoutes`，用户授权管理在 `/api/v1/user/mcp/*`，Wire 新增 `MCPOAuthRepository/Service/Handler`。
- 本地适配：`DispatchAuth(true)` 调用 `service.WithDepartmentActor(principal.UserID)`。本地订阅 handler/仓储缺 DepartmentActor 会 fail-closed，不注入时 MCP 的 5 个 `admin_*subscription*` 工具在生产接线下全部拒绝；admin scope 只发给 RoleAdmin，仓储仍按库内角色复核。回归：`managementmcp/department_actor_test.go`。上游改 MCP 认证链时要保留此注入。上游测试直接 `users.Update(Role: true)` 会撞本地角色 CAS，需按 `GetByIDWithAdminAccess` + `ExpectedAdminAccessVersion` 适配（本轮 `mcp_oauth_integration_test.go`、`user_repo_email_blacklist_integration_test.go`）。
- 管理密钥新增全权兼容模式 `Policy.FullAccess`：`adminaccess.RestrictedFromContext` 只返回需要裁剪的受限密钥，全权密钥仍带 Principal 供审计/限流/幂等。本地 `adminSubscriptionResponse` 的受限分支已改用 `RestrictedFromContext`，JWT 子管理员投影不变。全权密钥可访问全部 `/api/v1/admin/*`（不含 `settings/admin-api-key`），含本地部门/Token Analysis 等路由，和旧版全权密钥一致。
- 网关请求体：`RequestBodyLimit(max, budget)` 接入实例级 `BodyMemoryBudget`（超出返回 503 + Retry-After），`pkghttputil.WithBodyReadTimeout`/`WithWriteTimeout` 包在 HTTP server 外层。本地 RequestArchive/RequestIntercept 仍在 bodyLimit 后用 `io.ReadAll` 读取，受读超时约束但不计入内存预算。
- 其余采用上游：OpenAI 生图账号按 1K/2K/4K 档位分流（`openai_image_size_routing.go`，账号 extra `openai_image_size_tiers`）、GPT Image 2.6 原生链路、`disable_openai_transport_error_cooldown`、cyber transcript 按屏蔽前缀长度匹配、SSE 行/事件/队列上限、Antigravity 配额窗口、注册邮箱精确黑名单与批量禁用（`admin_user_email_blacklist.go`）。`validateGPT61SolCompatRequest` 已更名为 `validateGPT61CompatRequest`。

## 0.2.19 管理密钥、模型目录与计费

- `pkg/adminaccess`、`service/custom_admin_keys.go`、`repository/custom_admin_keys.go` 提供独立受限管理员 API 密钥。Wire 注入 `ScopedAdminKeyRepository`；`AdminAuth` 验证创建者仍为启用管理员，按 HTTP 方法 + 完整路由校验，再由账户/分组专用处理器限制资源及字段。JWT 子管理员权限和 `AccountOperator.ActivityTracker` 继续独立生效。
- 受限密钥通过 `WithDepartmentActor` 传入创建者身份，同时保留 `adminaccess.Principal`；不设置旧版全权密钥标记，部门仓储继续复核创建者当前角色/状态；本地订阅部门查询依赖此身份，授权仍受上游路由策略限制。订阅分页的 `scope_version` 保留，items 经上游 `adminSubscriptionResponse` 投影；幂等重放统一投影，本地 `AtomicSuccess`/fail-close 不变。
- Grok 模型目录的声明、观测、同步状态与诊断由 `grok_model_catalog*.go`、`grok_model_diagnostics.go` 管理，仓储按受管 JSON 键 CAS，保留并发更新与调用方事务边界。Responses 缓冲读取记录 Grok 前序模型冲突；本地 compatible cache usage 和 Token Analysis 接线保留。
- Gemini 同账号重试由 `gateway.max_same_account_retries_gemini` 控制；绑定显式缓存的池账号可在同号重试，仍不换号。全部账号显式配置模型映射时，原生模型列表/详情采用声明模型，保留本地 path parser/并发基础设施错误分类。
- 图片端点在分组开启 `image_count_billing` 时采用上游按张计费；混合 Responses/Chat/WS 不套用该强制分支。本地图片 token 定价缺失拒绝继续保留。DeepSeek `prompt_cache_hit_tokens` 重叠读取采用上游行，其他兼容字段仍保留；GPT-6.1 Terra 模型、价格及工具协议沿固定上游。

## 0.2.18 网关与调度合同

- `service/account.go#SupportsAccountQuota` 将 Vertex `service_account` 纳入账号配额、DTO、计费和超限调度；池模式仍使用 `IsAPIKeyOrBedrock`。本地 GPT 额度快照/圆环、用户平台额度和部门报表是不同能力，继续保留。
- `repository/scheduler_cache.go` 在进程内复用解码后的只读快照母本，`Account.PrepareSharedSnapshot` 预解析映射；调用方按值复制，模型限流更新采用复制后写入。不能原地修改共享 Credentials/model_mapping。单 Antigravity 账号判断改为按需探测。
- Gemini 原生及兼容入口遵守分组生图开关，检查请求与映射后的模型；countTokens 不执行生图拒绝。保留本地统一 path parser、安全审计与并发依赖错误分类。
- Anthropic→Chat/Responses 兼容流及 Gemini 客户端断开后，沿上游收尾/已收集 usage 计费；不正常流终态不伪装成功。Codex 默认出站身份为 `codex_cli_rs`，TUI 身份成对归一化；空字符串 delta/done 不提前视为输出，容量重试读取 Retry-After（最多 8 秒）。原 PR #8139 metadata 分类已在上游。
- 本地 `token_analysis_forward_facts_test.go` 的最终正文哈希回归须验证提升图片的 `image_url` 且无重复 `url`，再比较实际 transport 正文的 items/root 哈希；不能继续依赖 0.2.17 的双字段形态。
- DeepSeek 图片只保留官方 `image_url`；本地 thinking 清理、默认 effort、compatible cache usage、请求保护、归档/拦截、Prompt Metrics/Risk 和 Token Analysis 接线不变。以上沿指定 0.2.18 实现，不加入独立缺陷修补。

## 0.2.17 Gemini 缓存与网关合同

- 同轮叠加指定 PR #8139（`e068c3d02ff8664c1142d5f7c51a05a82f75ad3d`）。`service/openai_gateway_passthrough.go#openAIStreamEventIsMetadata` 将精确事件名 `response.queued`、`response.metadata` 与 created/in_progress/keepalive 一并归为输出前元数据；native SSE、passthrough、WS→HTTP bridge 共享分类，元数据后 overload 保留原重试/换号路径，不提前提交暂存输出或计入语义 TTFT。native 首输出 deadline 仍有效；不扩展 deadline 到其他 transport。

- 固定上游 `b0a02a3304a0a78cdd003ddda1dd23ba02c03084`；`handler/gemini_cached_contents_handler.go` 提供 `/v1beta/cachedContents` 的 POST/GET 与 `/:cacheID` GET/PATCH/DELETE。入口要求 Gemini 非 Composite 分组；list/get 读取本地绑定，引用缓存的生成请求固定账号，不使用会话粘性或换号。
- `service/gemini_cached_content.go`、`repository/gemini_cached_content_repo.go` 管理资源绑定与修改租约；`ProvideGeminiCachedContentService` 启动恢复循环，Wire cleanup 调用 Stop。本地 Prompt Metrics、Token Analysis、组织/部门、订阅自助重置、GPT 额度展示、并发预设及插件账号目录接线继续保留。
- Gemini model-action 继续统一用本地 `ParseGeminiModelActionPath` 和路由 guard；上游 `googleErrorWithType` 负责 Ops 错误分类，并发错误仍通过 `concurrencyErrorResponse` 保留本地缓存故障 503。Composite→Antigravity Gemini 路由、Vertex API Key/模型目录、Gemini 4 Argon 与 thinking 兼容沿目标上游实现。
- `domain/group_i18n.go` 定义分组展示译文；用户 DTO 按 Accept-Language 首选语言本地化，缺字段回退原值并去掉译文表；管理端保留原字段和译文供编辑，不改变分组唯一性、搜索和日志名称。
- Responses 对象补 created_at；Chat→Responses 的字符串 input 拒绝回退、API Key `/messages` web_search 模拟、Haiku 5.5、GPT-5.5 订阅退休判断采用上游实现。本地默认 effort、compatible cache usage、参数过滤、大请求保护与空响应检查独立保留。0.2.17 合并仅解决冲突，额外修复仅限上述用户指定 PR #8139。

## 0.2.15 平台与协议合同

- 固定上游 `3a6fd1c9db07203ca308aaba69e502bc1f35b307`；`backend/internal/domain/platforms.go` 统一具体平台、网关族和 Composite 回退顺序，新增 `command_code` / `cline`。分组、额度、路由目标和调度快照从清单派生；渠道监控等需要具体实现的能力仍显式登记。
- `backend/internal/service/provider_profile.go` 集中多协议供应商模式、默认端点、协议规则与 Responses 路径；账号 credentials 覆盖默认值。三个文本入口共享 `backend/internal/service/upstream_protocol_routing.go`：按模型路由时显式协议优先，规则/上游模型目录给出协议集合，支持入站协议则直通；adaptive 按供应商端点能力回退 Chat Completions。`backend/internal/service/model_protocol_catalog.go` 的缓存按账号隔离。
- `backend/internal/service/platform_catalog.go` 构建前端内置清单；`TestFrontendBuiltinPlatformCatalogInSync` 校验 `frontend/src/constants/platformCatalog.builtin.json`，随前后端共同发布，无运行时清单 API。
- WS 后续 turn 经认证缓存重取同 Key、同分组、同平台/订阅类型的分组定价，利润门和计费共用快照，失败回退建连快照；用户、Key 额度和订阅仍使用建连快照。
- OAuth 重放 `web_search_call` 时补声明 hosted tool；Responses Lite 使用 `additional_tools`，compact 不改写。协议桥保留 developer、旧 function_call 配对、refusal 和 thinking signature。保留本地归档/拦截、Prompt Metrics/Risk、Token Analysis、组织/部门、子管理员、并发预设和 quota flusher；只解决冲突，不额外修上游问题。

## 0.2.13 合并合同

- 固定上游 `b8dece9000c68815a5b867ca5a1e6f236e173905`；TypeSafe Jev System One 使用独立 `/v1/systemone` 端点、文本 body limit、模型/usage 宽松解析和 `typesafe` 平台路由，不能混入 OpenAI-compatible `/messages` 分流。平台常量、端点归一化、内容审计 profile、模型错误透传、配额/计费和前端账号能力需保持同步。
- 支付订单 Ent 增加 `bonus_amount` 字段并追加 migration 241；充值优惠阶梯支持 bonus/discount 模式，履约和退款继续沿现有订单/审计事务。已应用 migration 不改写。
- API Key 列表支持按 group 名称排序；邮箱验证码尝试次数改用 cache 原子递增，密码重置 token 使用哈希单次消费。公开订单校验增加限流，Antigravity 上游错误体继续先脱敏。以上采用固定上游实现，本轮不额外修复其余上游问题。
- 保留本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织/部门权限、子管理员、并发预设、quota flusher、OpenAI-compatible 适配等独有能力；冲突测试桩同时保留本地 `GetByIDWithAdminAccess` 与上游 EmailCache 原子方法。

## 0.2.11 合并合同

- 固定上游 `42bc7f6cffe24bcb471608e48e66b4a0afa1f882`；余额在途预留入口为 `backend/internal/handler/gateway_inflight_reservation.go`，估算/生命周期在 `service/billing_inflight_reservation.go`，Redis 原子预留在 `repository/billing_inflight_cache.go`。HTTP 请求 context 与 WS 会话 context 向异步计费任务传递预留引用，handler 结束停止续期，最后一个引用归还后释放。
- Claude 手动重置新增 `POST /api/v1/admin/accounts/:id/claude/reset-credits/redeem`；`ProvideClaudeResetCreditService` 注入既有幂等协调器和 Redis leader lock。保留本地订阅自助重置、GPT 额度展示、组织/部门、Prompt Metrics/Risk、Token Analysis、并发预设及插件目录接线。
- Claude Code-only 分组的 Chat/Responses 入口在配置 fallback group 时交给既有调度降级，不再直接 403；无 fallback 仍拒绝。
- GPT-6.1 Sol 使用上游模型元数据、别名、计划档位与定价。映射后的兼容入口拒绝显式 none/minimal/disabled thinking；Chat-only 回退拒绝该模型工具调用。本地 Responses→Chat 参数过滤、reasoning 缓存和默认 effort 继续保留。

## 0.2.10 合并合同

- 固定上游 `a60a29549f488a854966aaec9541abbe006cac22`；Wire 接入 `ClaudeResetCreditService` 和 OpenAI WS 的 `CompositeRouteResolver`，保留本地组织/部门、Prompt Metrics、Token Analysis、并发预设、归档/拦截及插件账号目录接线。
- 用户趋势查询贯穿 handler/cache/service/repository，同时接受本地 `user_ids` 与上游 `metric=tokens|actual_cost`。选中用户沿原范围/时区校验，忽略 limit；未选用户按上游指定指标选择 Top 用户。缓存键包含用户集合和 metric；snapshot-v2 仍请求 tokens。
- Claude 重置次数通过 `GET /api/v1/admin/accounts/:id/claude/reset-credits` 按需只读查询，返回脱敏状态，不消费重置次数；本地 GPT 额度快照展示是独立功能，继续保留。
- Composite WS 使用首帧客户端模型解析路由，并在映射阶段应用上游模型；组白名单仍先于路由映射。本地 security audit coordinator 和 RequestArchive/RequestIntercept 不被替换。
- Sonnet 5.5、Anthropic tool name 单次重写、流式 usage 和 Antigravity 首内容前 keepalive 直接采用目标上游代码，本轮不额外修复上游 bug。

## OpenAI 请求时区与语言

- 2026-09-30 二轮复核：在途旧读取覆盖与部分保存回读失败保留旧缓存已通过 CAS/失效机制修复。剩余边界：`getGatewayForwardingSettingsCached` 三次 CAS 冲突后、没有有效快照时仍返回被拒绝的 `loaded.result()`，可能让当前请求在保存关闭后继续改写；开启灰度前需对重试耗尽设置关闭降级。默认全关路径不受影响。

- 生效合同：全局 `enable_openai_request_timezone_rewrite`（settings 表，默认 `false`）与账号 `extra.openai_request_timezone_rewrite_enabled`（仅 JSON `true` 算开启）同时开启，且平台为 OpenAI。缺字段、null、非法值一律关闭；关闭时 `applyOpenAIRequestLocale` 直接返回原 body，不解析、不改写、不碰任何请求头。
- 默认关闭与默认目标时区是两件事：目标时区 `extra.openai_request_timezone` 缺省为 `America/Los_Angeles`（白名单校验，自动处理 PST/PDT），只在开关开启后使用；关闭账号开关时保留已选时区。
- 优先级：全局关 > 账号关 > 账号目标时区 > 默认美西。Spark 影子不读自身 extra，开关和时区都取 `prepareCodexAccountIdentitySource` 为本次 attempt 暂存的母账号（按 `ParentAccountID` 校验，未暂存则不改写）。
- 入口统一走 `OpenAIGatewayService.applyOpenAIRequestLocale`：`Forward`（普通/透传/compact，位于 `prepareCodexAccountIdentitySource` 之后）、WS ingress `parseClientPayload`（ctx_pool/shared/dedicated/http_bridge 每轮）、`openai_ws_v2_passthrough_adapter.go` 首帧与后续帧 filter（仅 `response.create`）。只改写用户输入中结构化 `environment_context` 的 `timezone` 与 Web Search `user_location.timezone`；`/v1/chat/completions`、`/v1/messages` 转换路径不改写。
- 全局开关与其它网关转发开关共用 `gatewayForwardingCache` 快照：保存的实例立即刷新，其它实例最迟 60 秒（`gatewayForwardingCacheTTL`，从读库开始计时，慢读不会延长）；读取失败 fail-closed（不改写）并缓存 5 秒后重试。快照用 `CompareAndSwap` 发布，读库期间若保存/失效替换了快照，旧读取结果丢弃并重读，`singleflight.Forget` 之前已在途的读取不能再覆盖刚保存的值；部分更新写库成功但回读失败时 `invalidateGatewayForwardingSettings` 使快照失效，下一请求重读（再失败即 fail-closed）。回归见 `setting_gateway_forwarding_cache_test.go`。账号开关为关时不读 settings。WS 每个 `response.create` 都重新判断全局开关，已有连接最迟 60 秒停止改写、不断开；账号开关/时区与影子的母账号在连接建立（或 failover 重选）时确定，改动对新连接生效。
- 写入校验 `ValidateOpenAIRequestTimezoneExtra(platform, shadow, extra)`：开关必须是布尔且只有 OpenAI 可为 `true`（`INVALID_OPENAI_REQUEST_TIMEZONE_REWRITE`），时区须在白名单（`INVALID_OPENAI_REQUEST_TIMEZONE`），影子写入任一非 null 值拒绝（`OPENAI_REQUEST_TIMEZONE_MANAGED_BY_PARENT`，null 用于清理）。覆盖 Create/Duplicate/Import/Update/UpdateAccountExtra；BulkUpdate 先校验值，再要求全部目标为 OpenAI 且影子不写非 null，任一失败整批 400 不写入（`OPENAI_BULK_TARGET_INVALID`）。
- 紧急关闭：管理端 系统设置 → 网关 → “OpenAI 请求时区改写（全局）”关闭并保存（等价 `PUT /api/v1/admin/settings` `{"enable_openai_request_timezone_rewrite": false}`），无需重启；单账号可在编辑弹窗关闭开关。
- 日志：Debug 级 `openai request timezone normalization`，只记账号 ID、transport、enabled、reason（`global_disabled`/`account_disabled`/`settings_unavailable`/`parent_unavailable`/`replaced`/`rewrite_failed` 等）和计数，不记客户端时区值或正文。任一写入失败整体回退原 body。
- `Accept-Language` 已由现有 OpenAI HTTP/WS header 白名单透传；API Key 账号的既有 `header_overrides` 可显式覆盖。本功能不注入或修改语言头。
- 验证：`go test ./internal/service -run 'Test(OpenAIRequest|RewriteOpenAIRequest|NormalizeOpenAIRequest|ApplyOpenAIRequestLocale|ForwardOpenAIRequestLocale|OpenAIWSPassthroughRequestLocale|OpenAIWSCtxPoolRequestLocale|BulkUpdateAccountsOpenAIRequestTimezone|UpdateAccountExtraOpenAIRequestTimezone)' -count=1`；设置 PUT 省略保留见 `go test -tags=unit ./internal/handler/admin -run TestOpenAIRequestTimezoneRewriteGlobalSetting`。真实上游（Codex CLI 当前格式、compact、web_search user_location、prompt cache）尚未验收。

## 0.2.9 网关同步合同

- Gemini 并发错误统一走 `concurrencyErrorResponse(err, slotType)`：沿用上游取消 499、真实并发/队列耗尽 429；本地 `ConcurrencyCacheError` 的脱敏 503 映射继续保留。`service.ParseGeminiModelActionPath` 仍为本地统一路径解析入口。
- `group_model_allowlist.go` 支持任意位置 `*`、忽略大小写、整串匹配；passthrough OpenAI 账号参与默认模型补全。列表仅枚举可确定的模式交集，不能把列表缺项直接判定为不可请求。
- Codex WebSocket `client_metadata.x-codex-window-id`（或 turn metadata 的 `window_id`）变化时删除旧 `previous_response_id` 并停止推断旧窗口续接锚点；仅在成功 turn 后记住新窗口 ID。
- HTTP OAuth Responses 仅剔除 legacy `responses=experimental` beta，保留 multi-agent 等独立 beta；Chat → Responses 的 role item 显式带 `type=message`，保留本地 cache key、previous response、流式生命周期字段及第三方参数过滤。
- OpenCode Zen/Go 的 DeepSeek 模型复用 reasoning placeholder 逻辑；Anthropic → Responses 支持 block-start 工具输入恢复与 thinking disabled 映射；Responses → Chat 补充空 final text 恢复。以上直接同步固定上游实现，本轮不做额外缺陷修补。


## 部门管理与用量范围

- K21（权限替换）已修复，并在固定提交 `2a26e3730` 独立复核通过（结果见设计 §15.3）：`CurrentSubscriptionWriter` 重读子管理员请求的当前身份并分三类（管理员 / 持 `admin.subscriptions` 的全站订阅子管理员 / 其余范围子管理员），`subscriptionWriteScope(ctx, action)` 对全站订阅子管理员只放行 assign/bulk-assign，延期、撤销、恢复与 `PrecheckSubscriptionWrite` 一律 403。中间件按请求入口时的权限放行，服务层必须按当前身份同时重验动作和范围，不能组合旧动作与新范围。改动时保留 PG 用例 `GrantSwapKeepsActionChecks`。

- D9–D12 的两个已复现边界已修复（设计 K19/K20）：`CurrentSubscriptionWriter` 对子管理员请求重读操作者，降为 `user`、删除或停用一律 403，不能当成无限制主体；`bulkAssignScopedSubscription` 在一个事务内先锁操作者与全部目标再逐人写入，逐人业务失败用 SAVEPOINT（`RunSubscriptionWriteStep`）隔离，范围类错误整批回滚。改动这两处时保留 `DemotedActorIsNeverUnrestricted`、`BulkAssignLocksWholeBatch` 两个 PG 用例。

- 组织负责人扩展（D9–D12，设计 §4.5、§4.8、§4.9）：订阅读取/重置用 `subscriptionResetTargets`，写入用更窄的 `subscriptionManageTargets`（本人 + active 普通用户 + active 可托管负责人），两者都在 `repository/department_scope_sql.go`，`can_manage`、`search-users?purpose=assign` 与写入鉴权共用后者。写入口在 `SubscriptionService` 的 Assign/BulkAssign/Extend/Revoke/Restore：只有 JWT 子管理员（`HasSubAdminAccountRestrictions`）且当前不持 `admin.subscriptions` 时走 `subscription_organization_write.go` 的范围写入（持有者只能分配，见上条 K21）（单独事务，`organization_subscription_write.go` 锁 users 行后鉴权、写审计，提交后再失效缓存）；管理员、管理密钥、全站订阅子管理员和兑换/支付路径不变。`Extend` 的幂等重放不进入 service，必须在 handler 先 `PrecheckSubscriptionWrite`。D13 起写入还要求分组归属操作者授权组织之一：谓词 `subscriptionWriteGroupScope`，`AuthorizeSubscriptionWriteGroup` 在锁 users 之后对 groups 行 `FOR SHARE`、再另起语句读 `group_organization_scopes`（不可合成一条 `SELECT ... FOR SHARE`，见设计 K22），`AuthorizeSubscriptionWriteByID` 同时校验订阅所属分组，错误 403 `SUBSCRIPTION_GROUP_SCOPE_DENIED`；`can_manage` 用 `ManageableSubscriptions` 返回的 `SubscriptionWriteAccess.Allows(user, group)`。组织删除/改密在 `organization_user_repo.go` 用 Ent 事务（`departmentRepository` 持有 client），与管理员删除共用 `deleteUserRecords`，管理员路径的 `prepareUserAdminAccessWrite`（只放行 admin）不得放宽。

- 组织负责人（设计 `docs/features/organization-leader-design-cn.md`）：`admin.organization_manage` + `organization_access_grants`（migration 262，仅 xunyou/wsdashi）。所有部门类范围 SQL 必须经 `repository/department_scope_sql.go` 生成，按操作者类型二选一（组织授权或部门授权），不取并集；`loadDepartmentActor` 对“有组织授权但缺组织管理码”或“组织授权与部门授权并存”直接拒绝。组织授权与组织管理码只能由 `organization-scope` 写入，通用编辑、新建用户、`department-scope` 均拒绝；角色离开 sub_admin 和软删除经 `clearUserDepartmentGrants` 一并清除。订阅可见/可重置与可写是两个谓词（见上一条），不要在单个入口另写过滤。`/admin/departments/members` 每行的 `manageable` 与 `Assign` 校验共用 `organizationTransferTargets`，新增转岗限制时只改这一处，不要在列表侧另写判断。

- 成员管理扩展：`admin.department_members` 独立于报表/订阅权限，仍使用同一 grants。`department.go` 的 `/admin/department-members` 提供 scope、列表、candidates、POST assign、PUT `/:id` 五个接口；完整管理员接口不加入子管理员白名单。`ManagedScope` 无 grants 返回 403，不能复用旧空目录作为全站回退。
- `department_query_scope.go` 的成员列表和候选查询在只读 repeatable-read 事务内检查权限并分页：成员保留 disabled 和只读特权角色；候选先鉴权 active 目标部门，再查同组织未分配普通用户，邮箱/用户名转义模糊匹配且 SQL LIMIT 20。只读行的 `department_note` 为空，始终不输出管理员 notes。
- `ManagedAssign`/`UpdateManagedMember` 复用用户升序锁、当前授权重读和 `departmentAudit`；整批先鉴权再 CAS，真正写入与审计原子提交。重复加入同一授权部门可无变化成功，移出后重试 403；PUT 用 `expected_department_id`/`expected_department_version` 防归属往返。用户名 trim 后最多 100 UTF-8 字节，备注最多 1000 Unicode 字符；未知字段（含 notes/source）由严格 JSON 拒绝。完整管理员/Admin API Key 不能写负责人备注。
- 订阅响应统一经 `adminSubscriptionResponse` 投影（含幂等重放）：受限管理密钥按读写权限裁剪；JWT 子管理员（全站或部门订阅权限）只保留订阅字段、`user{id,email,username,status}` 与 `group{id,name,platform,status,subscription_type,rate_multiplier,*_limit_usd}`，不返回 notes/assigned_by/assigned_at/assigned_by_user 及成员余额、通知设置；管理员与非受限密钥保持完整 DTO。允许子管理员给自己分配订阅（2026-11-03 用户裁定）。
- 管理端单人/批量分配在停用分组新建订阅返回 `GROUP_NOT_ACTIVE`；已有订阅的续期与幂等返回不受影响，兑换/支付履约/默认订阅走 `assignOrExtendSubscription` 不受此限。`GetSubscriptionProgress` 原样返回仓储错误（越范围 403、不存在 404）。组织用量 `page` 使 OFFSET 溢出时返回 400。
- `SetAccess` 要求显式 `department_ids`：省略或 null 返回 400（否则仓储 `ANY(NULL)` 既不删也不加），`[]` 才清空。撤销全部部门权限时保留 grants，重新授予任一部门权限即恢复原范围（2026-11-03 用户裁定）；降级/软删除仍清 grants。
- `DepartmentService` 注入既有 `APIKeyAuthCacheInvalidator`，仅实际状态变化且仓储提交成功后失效缓存。通用 `UserRepository.Update(fields.Status)` 显式 disabled 始终写 other，内容审计达到封禁条件时已 disabled 也写入，首次邮件判断独立；管理员/公开 DTO 字段隔离见 data/security。`SetAccess.manage_members` 省略保留、false 撤销，沿用授权 CAS，不隐式授予其它权限。

状态：2026-09-20 S1–S6 已实现，RV1–RV8 本机隔离验收通过。合同、验收与性能证据见 `docs/features/organization-department-usage-design-cn.md` §11、§14（原实施方案与验收目录已并入）。

- `DepartmentHandler / DepartmentService / DepartmentRepository` 提供组织下一级部门、成员和负责人管理；路由 `internal/server/routes/department.go`。部门独立于 API 分组、订阅和计费。
- 2026-09-21 复审精简：`UserRepository.GetByIDWithAdminAccess` 为必需接口，管理详情不回退普通读取；查询仓储统一完成规范化、范围鉴权及 ExpectedVersion 校验，SQL 成员集合直接用于报表，复用成员映射。授权只批量检查/锁定和插入新增部门，保留授权不重复锁部门。详见 `docs/features/organization-department-usage-design-cn.md` §14 K8–K12（审核已并入）。同日只读实现审核见 `docs/features/organization-department-usage-design-cn.md` §11.2、§15（审核已并入），无越权回退全站；剩余进度 404 改写、组织用量分页溢出、SetAccess 省略字段不清 grant。

- 管理用户详情经 `user_admin_access.go` 的 repeatable-read 事务返回角色/权限及 `admin_access_version`，不暴露在公开或嵌套浅层 DTO。通用权限修改与 department-scope 共用角色/权限/grant 摘要，在用户行锁下重读、校验并审计；降级/软删除原子清其持有 grants。
- `/admin/usage/organization-report/scope`、`/admin/subscriptions/scope` 只返回目录 `catalog_version`，不装载成员。`department_query_scope.go` 按实际筛选构造授权 SQL 与 `scope_version`；包含选中 ID/邮箱/组织/部门/成员版本及部门标签，排除 username、排序和无关范围。
- 部门列表在 SQL 过滤/count/分页，页内成员数与负责人批量查询，共 4 次 SQL；成员页 3 次。全站普通订阅 scope 仅读取 actor，管理员指定部门筛选仍有效。订阅列表版本直接取仓储结果，handler 不预先全量解析。
- 报表在同一 repeatable-read 快照内解析实际范围并查询 Summary/Periods/Trend；物化 selected_users/period_aggregates/peak CTE，复用个人峰值提取 champion。零用量成员保留；SQL 内摘要备选未启用。
- `department_subscription_read.go` 保证授权、分页与嵌套用户同快照；重置仅锁 actor 和实际候选成员，锁内重新鉴权，UPDATE 限定已锁集合，新候选触发范围变化。保留幂等 AtomicSuccess、重放鉴权和提交后缓存失效。
- Admin API Key 保留独立标记的完整管理员语义。负责人 compact 选项走专用受限接口；无 grant 可读空目录，数据/重置拒绝，不能回退全站。
- 订阅页 compact 选项：`/admin/subscriptions/search-users`、`search-groups` 固定走 `DepartmentHandler.SubscriptionUsers/SubscriptionGroups`；完整管理员与 `admin.subscriptions` 为全站，范围负责人按 `subscriptionResetTargets`，`purpose=assign` 改用 `subscriptionManageTargets`（部门负责人拒绝）。`/admin/subscriptions/assignable-groups` 走 `SubscriptionHandler.SubscriptionAssignmentGroups` → `SubscriptionService.AssignableSubscriptionGroups`，完整管理员、全站订阅子管理员看全部启用订阅分组，组织负责人只看归属其组织的分组（D13）。分组归属由完整管理员经 `GET/PUT /admin/groups/organization-scopes`（`SubscriptionHandler` 处理，`groupRepository` 的 `group_organization_scope_repo.go` 读写，替换时对 groups 行 `FOR UPDATE`）维护，不在任何子管理员白名单，服务层另拒绝子管理员上下文。`UserHandler.SearchSubscriptionAssignmentUsers` 未挂路由，不能替换 search-users，否则部门负责人可枚举全站用户。
- 组织负责人订阅分组归属（D13/K27–K29）：`SubscriptionWriteScopeRepository.SubscriptionWriteAccess(ctx, userIDs, groupIDs)` 一次读取操作者，只查本页分组，供 `can_manage`；`ScopedAssignableSubscriptionGroups` 一条 SQL 取可分配分组（按 `sort_order, id`，只填选择器字段），完整管理员仍走 `ListActive`。恢复已撤销订阅时分组已软删除返回 409 `SUBSCRIPTION_GROUP_DELETED`（所属用户鉴权之后）。

## 0.2.8 合并增量

- 固定上游提交 `a3eb7ef302961cba716dc78b39b93b60c467db0e` 引入 OpenCode Go 用量查询/管理端展示、OpenAI referral、Claude Code 版本同步、reasoning effort 计费与多项网关兼容测试；本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、并发预设、quota flusher 与插件账号目录接线继续保留。
- `backend/cmd/server/wire_gen.go` 合并后同时注入 `OpenCodeGoUsageService`、`ClaudeCodeVersionSyncService` 与本地 cleanup/provider；`ProvidePluginManager` 在 service provider source 仅保留一个定义并继续调用 `SetAccountDirectory`，避免 Wire 生成重复符号。
- 上游 `backup_pg_dumper` 测试依赖 shell 命令 `sh`；Windows 默认 PATH 缺失时失败，验证时应记录为环境边界，不修改生产代码或上游测试。

## 0.2.7 合并增量

- 固定合入 `fbb9006adef852c46f0c7f18b0a8a740722cfac7`。上游重写历史后不再包含 0.2.6 的 Codex ticket；经用户确认移除 harvester、票据注入/调度门控、相关设置/DTO/账号状态，保留原有 `x-codex-turn-state` affinity 与跨账号 echo guard。
- Seedance Ark 原生视频任务入口位于 `internal/handler/seedance.go` 和 `internal/service/seedance.go`；POST 创建、GET 查询、DELETE 删除支持 `/api/v3`、`/v3`、`/v1` 和根级别名。复用媒体任务所有权/计费链及本地归档、拦截中间件，账号需显式开启 `seedance` endpoint capability。
- 内容审计支持 OpenAI / TypeSafe 独立 engine profile，`content_moderation_engines.go` 统一处理选择、配置与阈值；本地 Prompt Risk / LLM judge 仍为独立前置阶段。上游将抽取 helpers 改为 `moderationTextCollector` 方法，本地 `prompt_risk_input.go` 以 `filterReminders=true` 适配旧合同；上游关键词检查使用不过滤 reminder 的独立路径。
- 插件 HostService 通过 broker 提供按插件隔离的 Redis KV、账号目录和出站身份解析；`NewPluginManager` 新增 KVStore，目录由 `OpenAIGatewayService` 提供；管理端新增 `GET /admin/plugins/:id/status`。目标上游仅在 `cmd/server/wire_gen.go` 调用 `SetAccountDirectory`，Wire 源图无等价注入，重生成会丢该行；本轮保留目标生成物的该接线，不修复上游源图问题。
- Responses/Chat 的响应 `model` 按公开模型名还原；DeepSeek thinking Chat 回退为空缺的 assistant `reasoning_content` 补空格；Gemini 裸模型名按 thinkingConfig 选择变体。用量查询不再清除 OpenAI refresh error；CN coding-plan quota 403 暂停和 HTTP/2 keepalive 容错均沿上游实现。

## 0.2.6 合并增量

- `backend/internal/service/openai_codex_ticket.go` 新增按账号/出站模型缓存的 Codex turn-state ticket 与后台 harvester。`OpenAIGatewayService` 负责启动，`backend/cmd/server/wire.go` 的 cleanup 负责停止；HTTP、passthrough、Anthropic bridge 与 WS 共用票据注入，调度和 `/responses/compact` 必须按实际出站模型判断。默认关闭，请求热路径只查票、不现场探测。
- `handler.ProvideAdminHandlers` 新增 `SettingService`，通过 `SetCodexTicketSettings` 给管理端提供脱敏状态；合并后的 Wire 同时保留 Prompt Metrics、Token Analysis、RequestArchive/RequestIntercept、组织用量和用户并发预设。`SettingService.onRiskControlUpdate` 仍驱动本地风控热更新，不能被新增 ticket cache 字段替换。
- Gemini 原生模型列表从 Antigravity 账号映射补充候选，保留原生 metadata、信封字段与分组白名单；本地 Gemini path parser 和并发依赖错误分类继续保留。DeepSeek 原生 Responses 将 tool output 媒体提取到可接受的输入项，保持并行工具结果连续；严格 Chat 上游的 developer role 规范化采用上游实现，本地 compatible usage、thinking 清理和 schema 清洗继续独立存在。
- `bindHTTPResponseAccount` 使用保留值但脱离客户端取消的有界 context 写入 response affinity；暂停调度的 active OAuth 账号仍参与 token refresh 候选，暂停调度不等于暂停凭据续期。以上行为沿固定上游实现，本轮不额外修复上游问题。
- ticket harvester 的上游启动是无条件的，周期完成后等待默认 6 秒；关闭时跳过账号全量查询和打票，但开关读取的 5 秒缓存过期后仍可能调用 settings repository。开启时每周期 `ListByPlatform(PlatformOpenAI)` 全量取号，规模成本未实测（复审 F2/P3）；不能将关闭状态描述为完全无 DB 访问。两个 scheduler 文件本轮确有上游 `requireCompact` 参数透传改动，候选均与固定上游一致。

## 0.2.5 合并增量

- `opencode_go` 平台区分 OpenCode Go 订阅与 Zen 按量账号；`backend/internal/service/opencode_go.go` 及 `backend/internal/service/openai_gateway_*` 按模型配置将 Chat/Responses/Messages 入站映射到 Chat Completions、Responses 或原生 Anthropic 上游。平台合同由 `backend/internal/domain/constants.go`、`backend/internal/service/domain_constants.go`、`backend/internal/service/composite_platform.go` 和网关路由共同维护，不能仅加一个平台名。`GET /v1/models/:model` 与根级 `/models/:model` 沿用 API Key/group gate，不进入 Codex manifest 分流。
- `POST /api/v1/admin/subscriptions/bulk-action` 使用最多 2 分钟的独立有限执行与幂等租约续期，服务层逐订阅事务处理并返回部分成功结果；本地 `reset-daily-filtered` 仍用 `AtomicSuccess` 把批量 UPDATE 与幂等成功记录放进同一事务。`handler/admin/subscription_handler.go` 的窄服务接口必须同时声明两种能力；`idempotency_helper.go` 保留各自的入口。
- OpenAI 生图增加直转路径和图片缓存读取 token 分项，`openai_gateway_usage.go` 在普通图片输入与缓存图片输入间互斥拆分；Responses->Chat 桥保留本地第三方参数过滤，同时接受上游 `agent_message` 与系统消息顺序处理。合并后的 Wire 从 `cmd/server/wire.go` 和 provider sets 生成，同时保留本地组织用量、Token Analysis、Prompt Metrics、并发预设及上游 Ollama Cloud 运行态。

## 0.2.4 合并增量

- PR #6924 将 `PairCodexClientIdentity` 的输入校验前移到 trim 之前：使用 `httpguts.ValidHeaderFieldValue` 并显式拒绝 CR/LF，防止 NUL、DEL、控制字节或换行在 identity 解析后进入出站 User-Agent。`resolveCodexOutboundIdentity` 对非法 canonical resolver 值回退 `codexCLIUserAgent`，candidate 与 canonical 仍共用同一配对逻辑。
- GPT Image 2.5 Flare/Sunburst 及 `-2026-09-08` 日期快照纳入 OpenAI 图片模型识别、账号模型候选、图片 endpoint 和内置价格；显式账号映射/分组白名单仍是最终准入边界。
- 前端图片生成页的候选模型判定 `frontend/src/utils/imageGenModels.ts` 镜像 `service/openai_images.go` 的 `validateCompatibleImagesModel`；修改后端图片模型名判定时须同步前端函数与其测试。
- OAuth/Setup Token 图片请求使用独立 Responses 文本主控模型，默认 `gpt-5.6-luna`；`SUB2API_IMAGES_MAIN_MODEL` trim 后非空时覆盖主控模型，但不替换 `image_generation` 工具中的图片模型。Compose 变体在 `deploy/docker-compose*.yml` 透传该变量。
- Responses 图片工具 usage 解析 `input_tokens_details.image_tokens` 并写入 `UsageTokens.ImageInputTokens`；计费保持文本输入、图片输入、图片输出分离，远程价格缺失时 GPT Image 2.5 使用服务端 fallback。

## 技术栈与入口

- Go module: `github.com/Wei-Shaw/sub2api`, 当前 `backend/go.mod` 声明 Go `1.27.3`。
- HTTP 框架: Gin。
- ORM: Ent, 生成代码位于 `backend/ent/`, schema 位于 `backend/ent/schema/`。
- 依赖注入: Google Wire, 入口在 `backend/cmd/server/wire.go`, 生成文件 `wire_gen.go`。
- 后端主入口: `backend/cmd/server/main.go`。
- 主要命令:
  - 启动: `cd backend && go run ./cmd/server`
  - 构建: `cd backend && make build`
- 生成: `cd backend && make generate`

## 0.2.3 合并增量

- 分组模型白名单从旧 `models_list_config` 收敛为 `model_allowlist`，由 Ent/schema、repository、admin DTO、模型列表/网关 middleware 和前端 GroupsView 共同维护；准入发生在 API Key 鉴权后、Composite 路由改写前，模型列表与所有 gateway/root alias/WS 入口保持同一策略。旧配置文件与该能力重叠处采用上游实现。
- 新增 MiniMax 平台及配额、计费、Composite 路由和账号测试接线；上游补齐 Grok media eligibility、Ollama Cloud/DeepSeek 输出上限、模型测试显示名、OpenAI mixed catalog、Astra Ultra、Grok external web access 与多项代理/备份边界修正。
- Channel Monitor V2 增加用户排行隐藏开关；Channel cache 使用 Redis pub/sub 做跨实例失效；长流 HTTP/2 PING keepalive、客户端断开取消、OpenAI WS pending turn/模型不可用 failover 和流式失败 ops 记录沿上游合入。Wire 冲突解决后重新生成 `backend/cmd/server/wire_gen.go`，并继续保留本地 Prompt Metrics、RequestArchive/RequestIntercept、Token Analysis、组织用量、用户并发预设及 quota flusher 生命周期。
- PR #6869（`a0babc93dd17becdb66507e92ede18f5bde38d9c`）补充 Codex automation heartbeat bootstrap envelope：允许严格闭集的 `automation_id`、RFC3339 时间和非空 `instructions` 三字段，拒绝重复/属性/嵌套/缺字段形态，并保持归一化幂等。该提交基于 `0.2.3`，当前已叠加到待审核索引但尚未创建独立 merge commit。

## 0.2.0 合并增量

- Group 新增 `force_openai_fast` 和 `free_openai_fast`，仅 OpenAI/Composite 分组有效且只通过管理 DTO 暴露。强制 Fast 会在 HTTP Responses/Chat/Messages/passthrough 与 WS `response.create` 上先写入 `service_tier=priority`，然后仍由全局 OpenAI Fast Policy 决定 pass/filter/block/force_priority；免费 Fast 只把用户 `actual_cost` 按 Standard 重算，上游 `total_cost`、`service_tier` 和账号成本审计仍保留 priority 口径。
- OpenAI/Composite 分组的 reasoning effort 映射可用 `exact|prefix|suffix + model` 限定模型范围；匹配优先级为精确名 > 前/后缀 > 全局，同级选更长 pattern，再按配置顺序。映射后再应用 `max_reasoning_effort`；`max_reasoning_effort_over_limit=downgrade` 保持旧的自动降档，`deny` 则在 HTTP/WS 各路径拒绝超限请求并标记 local-policy business limited。分组策略本身不补缺省等级。命中本地 GPT-6.3 Astra 规则时，另按本页首节处理。
- Kimi PayG 和 Coding Plan 现在与 DeepSeek 一样支持显式 `responses` 及 adaptive 的原生 Responses 路径；Kimi 目标为 `/v1/responses`，DeepSeek 仍为 `/responses`。这些 CN Responses 上游按无状态处理：强制 `store=false`、删除 `previous_response_id`，adaptive 账号连通性测试同时验证 Chat Completions、Anthropic 和 Responses 端点。
- OpenAI API Key 账号的 Chat Completions -> Responses 兼容路径会对 GPT-5/Codex 族、未显式给定 cache key 的 Chat 形状自动派生稳定 `prompt_cache_key`，并先混入 API Key ID 再生成上游 `session_id`；Responses 形状不自动派生，显式 key 仍走原有账号/租户隔离链。Agent Identity task recovery 必须保留已派生的 identity，不得在递归重试时二次隔离。
- Anthropic Messages 出站 body 的 `fallbacks` 只在最终 `anthropic-beta` 含 `server-side-fallback-2026-07-01` 时保留，`fallback_credit_token` 需 server-side-fallback 或 fallback-credit beta 之一；否则在 CCH 签名前删除。Responses WS 上游在 active turn 未收到终态协议事件就 close/EOF 时必须按 relay failure 处理，不得仅因 WebSocket 正常 close handshake 报成功。
- 渠道 token 价格新增可选 `cache_write_1h_price`，在模型平价、分时价、账号统计平价和统计分时价中保持同一合同。未配置 1h 价时，旧 `cache_write_price` 仍同时覆盖 5m/1h；显式 1h 价（包括 0）单独覆盖 1h 档。Claude Fable 5.1 加入默认模型与 fallback 价格，cache read 为 Fable 5 的四分之一，其他 token/cache-write 口径与 Fable 5 一致。

## 0.2.1 合并增量

- Codex 模型目录新增按分组配置的 pinned accounts/manifest 投影，OpenAI GPT-6 Astra 与 ultrafast 能力同步到模型元数据；`group_codex_models_manifest_config` 由 Ent/schema、repository、service 和管理 DTO 一起维护，不能只改前端展示。
- 用量链支持从账号配置的响应头读取 `upstream_request_id`，写入 usage log 并提供管理端筛选；请求标识缺失时保持空值，不用网关 request ID 冒充上游标识。对应迁移为 `232_add_usage_log_upstream_request_id.sql` 与事务外索引迁移 `233_add_usage_log_upstream_request_id_index_notx.sql`。
- OpenAI API Key 生图可选把上游 `data[].url` 下载回填为 `b64_json`；下载链保留上游 URL 安全校验和字节嗅探边界。自定义定价文件按内容哈希热重载，Anthropic reasoning effort pricing 与渠道 `max_reasoning_effort_multiplier` 由服务端统一解析。
- 网关并发错误响应现在携带 `gateway_queue_full` / `gateway_concurrency_limit` code；本地 `ConcurrencyCacheError` 仍单独返回 `server_error`，并使用空 code 适配上游四元组响应合同。会话槽释放、mapped-model 调度、Astra capability 同步和 OpenCode session 转发随上游实现合入。

## 0.1.185 合并增量

- Codex model catalog 由 API Key 绑定分组决定。`GET /models?client_version=...` 与 `GET /backend-api/codex/models` 共用分派入口：OpenAI 分组可在上游 manifest 上合并账号模型映射，Composite/CN 等路由分组从有效模型列表生成完整 catalog。分组 custom model list 继续过滤最终 picker，ETag 必须基于分组特定的最终 body，不能跨分组复用过滤结果。
- 价格目录可从 `*_above_<N>k_tokens` 绝对价格字段折算长上下文阈值与输入/输出倍率；条目显式携带 `long_context_*` 字段时以显式值为准。`pricing.override_file` 按精确模型名对目录/回退数据做 JSON 字段级浅合并，patch 值为 `null` 时删除对应字段，优先级最高。
- 用量链保留两个 reasoning 口径：`requested_reasoning_effort` 记录分组策略/模型族映射前的客户端请求值，原 `reasoning_effort` 记录最终转发值。`native_compaction_v2` 只在运行时确认原生 OpenAI remote compaction v2 时为 true，并作为用户/管理用量列表、聚合与看板的独立过滤维度。
- `users.restrict_public_groups=false` 保持公开分组默认可绑定；开启后，公开分组与专属分组都必须出现在该用户的 `user_allowed_groups` 关系中。管理端更新该开关或 allowed groups 后必须失效用户的 API Key auth cache。
- PostgreSQL migration 初始化只对 SQLSTATE `57P03` 和 connection exception class `08*` 做有界重试：最多额外重试 8 次，从 1 秒指数退避，30 秒封顶。认证失败、migration checksum/SQL 错误等永久错误立即返回，context 取消也必须停止等待。

## 0.1.183 合并增量

- 国产 provider 扩为 `kimi`、`zhipu`、`deepseek` 三个具体平台，复用 OpenAI-compatible 数据面但可按账号选择 `chat_completions`、`anthropic` 或 adaptive protocol。Adaptive 账号测试必须覆盖 Chat Completions、原生 `/v1/messages`，DeepSeek 还覆盖原生 `/v1/responses`；Composite route 可解析并路由这三类平台，但 Responses WebSocket 仍只允许 OpenAI/Grok。
- Channel Monitor 新增 `probe`、`quota`、`quota_probe` 三种 `check_mode`。配额模式通过 `account_id` 复用账号用量服务并把归一化 `MonitorQuotaSnapshot` 写入 history；Antigravity 只支持 quota，Kimi/智谱 Coding Plan 复用 CN quota fetcher。用户侧配额展示还受公开设置 `channel_monitor_show_quota` 控制，默认关闭。
- OpenAI OAuth transport 插件由 `PluginManager` 管理 `.s2plugin` 包、独立 gRPC 子进程、配置加密、能力 binding 和 rollout；当前宿主只消费 `openai.oauth.outbound_transport.v1`。管理 API 位于 `/api/v1/admin/plugins`，上传、启停、删除、配置和测试均要求 step-up；插件 UI 使用 `/api/v1/plugin-ui/:token/*path` 的短时会话。
- `/v1/responses/input_tokens` 成为正式 canonical endpoint，并可在兼容 provider 不支持该路径时回落本地 token count。Responses->Chat 采用上游 reasoning cache/tool-call identity 主实现，同时保留本地 `DropTemperature` / `DropMaxCompletionTokens` options；Tool Schema 采用上游有界 parser，并继续清理本地独有的 `text.format.schema` 非支持 `format`。
- 渠道定价支持模型级 Fast/Flex multiplier、IANA 时区重复时段和时段内 input/output/cache read/write multiplier。Model Plaza 后端从旧 `channel_plaza` 收敛到 `ModelPlazaService`，对外开关与可选 JWT 鉴权合同不变。
- Wire 源图同时注册本地 Prompt Metrics/Token Analysis/RequestIntercept 等 provider 与上游 CN provider、Channel Monitor quota、Plugin、Model Plaza 生命周期。修改 provider source 后必须重新生成 `backend/cmd/server/wire_gen.go`，不得手工拼接生成文件。

## 0.1.177 合并增量

- 管理端分组用量从全表实时累计改为 `usage_group_daily_rollups` + 未关闭尾部的组合查询，返回今日、昨日和当前保留记录累计 `actual_cost`。`DashboardAggregationService` 启动时用独立 leader lock 回填历史日桶，周期任务在原聚合 leader lock 内同步已关闭日期；清理、重算和分区删除会在同一事务内后退发布水位，避免读到 stale rollup。
- 分组自然日统一使用服务端配置时区。标准 `TZ` 环境变量优先于 `TIMEZONE` 和配置文件；PostgreSQL session `TimeZone`、应用 `pkg/timezone` 与 rollup state 的 `timezone_name` 必须一致。时区变化会让后台重建现存日桶，前端不再上传浏览器时区。
- OpenAI 原生 remote compaction v2 使用裸 `/responses`、`stream=true` 和 `compaction_trigger`，不再提升为 legacy `/responses/compact`。调度、渠道限制与账号模型映射通过 `WithOpenAIForwardModel` 对齐实际 forward model；原生 v2 要求 Responses capability，但不应用 compact-only model mapping。
- `x-codex-beta-features` 按会话级 Codex 语义补齐；OAuth 普通 Responses、WS 与 compact 共享默认 `remote_compaction_v2` 能力声明，客户端已有非空声明时保持原样。原生 v2 请求会确保该 token 存在，API Key 非压缩请求不注入 Codex 专属头。
- `x-codex-turn-state` 在流式、非流式、SSE-to-JSON 与 passthrough 路径显式回传；进程内按 API Key + 客户端 session 记录铸造账号，failover 换号时剥离已知由其他账号产生的回带值。没有会话标识或没有溯源记录时保持透传。
- `codex_fingerprint_mode` 缺失、空值或非法值统一为 `off`；只有 `device`、`session`、`full` 显式开启收敛。非 passthrough 与 passthrough 共用同一套 body/header ID，且每次 account attempt 包括 `nil` 都覆盖暂存值，避免 failover 把上一账号的指纹带到下一账号。

## 0.1.176 合并增量

- 分组定价解析链调整为 `Group -> Channel -> LiteLLM -> Fallback`。`groups.model_pricing` 使用与渠道一致的 `ChannelModelPricing` 结构按模型覆盖 token/per-request/image/video 定价；`long_context_pricing_enabled` 默认开启，关闭时组内 token 模型不进入官方/预设长上下文阶梯。分组 platform 变更后必须立即失效 Channel cache，避免在旧 platform 上命中模型映射、白名单或价格。
- OpenAI/Gateway 计费可由渠道显式选择 `billing_model_source=response_model`。只采纳单一、可确定识别、不比基线更贵且不绕过显式渠道定价的 token 响应模型；图片、视频、搜索、音频等按次/按量请求不采纳。实际切换会写 `billing.response_model_applied` 审计日志。
- 根级 `POST /x_search` 只允许 Grok 分组，复用 API Key、composite/group gate、`RequestArchive -> RequestIntercept` 和搜索计费链。Responses -> Chat 转换保留 `x_search` 工具字段与 `tool_choice`, Chat -> Responses 回程提取 sources。
- `BackupService` 的定时备份通过 `LeaderLockCache` + PostgreSQL advisory lock 取得单主；大备份可切成顺序分卷并在恢复前按 manifest 验证/重组。Wire 的 `ProvideBackupService` 必须注入 leader lock 和 `*sql.DB`, 同时继续保留本地 Prompt Metrics、Token Analysis、并发 preset 与 quota flusher 生命周期。
- OpenAI 链路新增 pool auth 失败同号指数退避后 failover、Cline `data.usage` / `data.response.usage` 包装解析、Grok compatible 缺 usage 计费阻断、empty `response.completed` failover 及 WS 同 turn 安全审计去重。本地 compatible cache usage 仍在所有 usage candidate 上执行互斥计费桶归一化；reasoning-only silent refusal 仍保持本地 failover 语义。

## 0.1.171 合并增量

- `AuthService` 通过 `ProvideAuthService` 注入 `TencentCaptchaService` 与 `AliyunCaptchaService`。登录、注册、Passkey begin 和 OAuth start 可携带统一动作验证码 proof；公开 settings 只暴露腾讯 AppID 与阿里云 scene/prefix/region, secret 仅管理端 masked 展示和保存。
- 内容审核配置新增 `proxy_id`。`ContentModerationService` 通过 `ProxyRepository` 校验与解析代理, 运行时按 proxy ID 缓存代理 URL；保存配置时 `proxy_id=nil` 表示保留、`<=0` 表示清除, 测试 API 中 `nil` 沿用已保存代理、`0` 强制直连、`>0` 指定代理。
- `OpenAICodexVersionSyncService` 由 Wire 启动并在 cleanup 中停止。默认每 6 小时查询 `openai/codex` release, 只接受 `rust-v*` 稳定 tag, 将最新版本写入设置供 `codex_cli_only` 版本策略使用；`openai_codex_version_auto_sync_enabled=false` 可关闭, 失败时保留旧值。
- 管理端分组新增 `GET /api/v1/admin/groups/live-capability`, 返回当前服务端是否具备 OpenAI Live attestation 运行环境。前端启用 `allow_live` 时先读取该能力, 不支持时要求管理员确认。
- Responses `*subpath` 入口继续使用 middleware 形态的 `guardResponsesSubpath`, 且必须位于本地 `RequestIntercept` 之前, 避免拦截规则短路 path allowlist。

## 0.1.170 合并增量

- 分组利润控制只对 `openai`、`anthropic`、`gemini`、`grok`、`antigravity` token 分组生效。启用后, 只有账号上游倍率 `U <= D * (1 - margin - buffer)` 的候选进入调度, `D` 是请求定价时刻的有效下游倍率；OpenAI/Grok 文本请求在请求开始冻结定价时刻, WS 在每个 turn 冻结。普通 Gateway token 路径同样过滤候选, 获取并发槽后还用最新账号快照终检。分组配置读取失败显式 fail-open, 不能把该能力描述为绝对利润保证。独立图片/视频、Grok media、count_tokens 和 Live 显式跳过利润门。
- upstream billing probe 扩展到所有 API Key 平台账号（OpenAI、Anthropic、Gemini、Antigravity、Grok）。非 OpenAI 且 base URL 为空或是官方根域时直接记录 `unsupported`, 不请求 `/v1/sub2api/billing`。账号可 opt-in `upstream_billing_rate_sync_enabled`, 由 probe 以 CAS 把 `resolved_rate_multiplier` 写回账号倍率；关闭 probe 会同时关闭 rate sync, 启用 rate sync 后管理端单个或批量人工修改倍率必须拒绝。OAuth、Bedrock 和旧 `type=upstream` relay 账号不在探测范围。
- OpenAI OAuth 的非 compact HTTP Responses 默认保留原生 namespace 工具和历史 tool-call item 的 `namespace`, 以支持 Codex round-trip；compact 始终摊平/清理, API Key 标准 Responses 继续清理。仅 OpenAI OAuth 账号显式开启 `extra.openai_responses_flatten_namespaces` 时才为不兼容上游恢复摊平, WS v2 原生路径始终不摊平。

## 0.1.168 合并增量

- Passkey 由 `config.WebAuthn` 提供固定 RP ID/origins, `repository.PasskeyRepository` 持久化凭据, `PasskeySessionStore` 保存短期 ceremony session, `service.PasskeyService` 执行 discoverable login 与凭据管理。公开登录入口为 `/api/v1/auth/passkey/login/{begin,finish}`, 已认证管理入口为 `/api/v1/user/passkeys`; 注册和删除凭据必须再次校验账号密码。
- 模型广场入口为 `GET /api/v1/model-plaza`。路由先执行 PublicIP Panel 限流、`OptionalJWTAuth` 和 backend-mode user guard；`model_plaza_enabled=false` 时返回 404, `model_plaza_require_auth=true` 时匿名访问被拒绝。服务只展示允许暴露的分组/模型价格, 登录用户可取得自己的有效倍率。
- `UserRepository.Update` 与 `APIKeyRepository.Update` 改为显式字段 mask, 未声明列不写回；管理员余额 set/add/subtract 分别走原子 `SetBalance` / `AdjustBalance`, 避免旧实体快照覆盖并发计费。合并本地子管理员链路时, `UserUpdateFields.AdminPermissions` 必须随权限变更显式置位。
- Wire 源图新增 Passkey repository/session/service/handler 与 optional JWT middleware；生成后的 `wire_gen.go` 必须同时保留本地 `promptmetrics.NewExtension`、RequestArchive/RequestIntercept 与上游新增 provider。

## 启动流程

`backend/cmd/server/main.go`:

1. 初始化 bootstrap logger。
2. 解析 `-setup` 和 `-version`。
3. 若首次运行需要 setup:
   - Docker/环境变量自动 setup 时调用 `setup.AutoSetupFromEnv()`。
   - 否则启动 setup wizard 路由。
4. 正常服务模式:
   - `config.LoadForBootstrap()` 读取配置。
   - 初始化 logger。
   - Wire 构建 `Application`。
   - 启动 HTTP server。
   - 监听 `SIGINT/SIGTERM`, 优雅关闭。

## 依赖注入结构

`backend/cmd/server/wire.go` 的 `initializeApplication` 汇总:

- `config.ProviderSet`
- `repository.ProviderSet`
- `service.ProviderSet`
- `promptmetrics.ProviderSet`
- `securityaudit.ProviderSet`
- `payment.ProviderSet`
- `middleware.ProviderSet`
- `handler.ProviderSet`
- `server.ProviderSet`

很多后台服务在 Provider 中自动 `Start()`, 例如 token refresh, dashboard aggregation, usage cleanup, ops collector, scheduled report, account/subscription expiry, proxy expiry(代理有效期清理与回退), token analysis 自动索引, channel monitor runner, user platform quota flusher、Ops ingress rejection aggregator 和 auth-cache invalidation worker。新增后台服务时要同时考虑 Wire 注入, 启动时机, multi-instance leader lock 和 `provideCleanup` 停止逻辑。

`TimingWheelService` 的周期任务按名称登记：`Cancel`、同名 `Schedule`/`ScheduleRecurring` 或 `Stop` 会标记旧任务取消，正在执行的回调结束后不再重新注册（go-zero 在触发时已移除定时器，单靠 `RemoveTimer` 拦不住回调里的重注册）。

0.1.171 之后 `provideCleanup` 还必须覆盖 `OpenAICodexVersionSyncService.Stop()`；合并 Wire 冲突时要同时保留本地 `TokenAnalysisService.StopAutoIndex()` 和上游新增后台服务停止步骤。

Prompt Audit 由 `backend/internal/securityaudit/` 提供。`Application.PromptAudit` 在 `main.go` 启动, `provideCleanup` 调用 `PromptService.Shutdown`; 配置默认关闭。`Coordinator` 始终保留既有内容审核：off 只执行 legacy moderation, async 先 best-effort 入队再执行 legacy, blocking 并行执行 Prompt Audit 与 legacy 并按阻断优先级合并结果。

API Key 鉴权缓存跨实例失效由 `backend/migrations/184_auth_cache_invalidation_outbox.sql`、`repository/auth_cache_invalidation_outbox_repo.go` 和 `service/auth_cache_invalidation_outbox.go` 组成。数据库 trigger 只把 API Key 的 SHA-256 写入 outbox；worker 使用 `FOR UPDATE SKIP LOCKED` 领取, 先清本机/L2 并发布 Redis 通知, 30 秒后再做安全二次失效, 失败按有界退避重试。`provideCleanup` 必须同时停止 worker、Redis subscriber 和 Ops runtime refresh；健康入口为 `GET /api/v1/admin/ops/auth-cache-invalidation/health`。

OAuth token refresh 使用按账号 ID 递增的游标分页, 每页默认 `candidate_page_size=200`; 每个平台独立并行处理, 并共享各自的进程内并发、QPS 和当前周期熔断闸门。默认 `provider_concurrency=4`、`provider_qps=2`、`provider_failure_threshold=3`、`attempt_timeout_seconds=15`、`cycle_timeout_seconds=240`; 单个平台连续失败只隔离该 provider, 不阻断其他 provider 的刷新页。周期中断时不会越过未完整处理的页, 后续从保存的游标恢复。

代理有效期与失败回退(`ProvideProxyExpiryService`, 每分钟扫描):

- `backend/internal/service/proxy_expiry_service.go` 定时 `SweepExpiredProxies`; `proxy_fallback.go` 的 `ResolveProxyFallbackTarget` 按 `fallback_mode`(`none` / `proxy` / `direct`)沿 `backup_proxy_id` 链解析过期代理应改投的目标, `RevertProxyFallback` 支持手动回切。
- 账号回切来源记录在 `accounts.proxy_fallback_origin_id`; 前端入口在 `ProxiesView.vue`(有效期/回退模式)与 `AccountsView.vue`(回切)。
- `provideCleanup` 的 `ProxyExpiryService` 步骤负责停止该后台任务。
- `none` 表示到期后不改绑、继续使用原代理，不是阻断。

账号代理出口:

- 需要按账号代理访问上游时用 `service/account_proxy_resolver.go` 的 `requireAccountProxyURL`。绑定了代理但查询失败或记录不存在时返回 `ErrAccountProxyUnavailable`（503, `ACCOUNT_PROXY_UNAVAILABLE`）, 不得以空地址改走直连。已接入 OpenAI token 刷新、额度查询/重置、三个隐私设置入口、用量探测、Codex 模型列表、IQ 测试、Agent Identity 注册、Live 控制连接、插件账号身份, 以及国内平台（含 Cline、Command Code）的余额/额度。账号刚从数据库完整加载时 `proxyRepo` 传 nil。
- `TestAccountConnection` 和 `doUpstreamModelsRequest` 用 `accountBoundProxyMissing` 统一拦截, 覆盖全部平台。后台 `POST /api/v1/admin/openai/refresh-token` 指定的 `proxy_id` 查不到时直接报错。
- `gateway_websearch_emulation.go` 的 `resolveAccountProxyURL` 名称相近但缺失时返回空地址, 不能用于上述场景。Claude、Gemini、Antigravity 和 Grok 的刷新、额度等入口仍会忽略代理查询错误, 尚未接入。
- 账号没有绑定代理（`proxy_id` 为空）时按设计直连, 系统没有“必须绑定代理”的开关; 新增 API Key 账号时的模型预览（`models/sync-upstream-preview`）不带代理。
- 选号的数据库复核（`recheckSelectedOpenAIAccountFromDBBeforeProfit`）和 `previous_response_id` 续链选号会跳过代理缺失的账号; 续链绑定保留, 代理恢复后可继续使用。
- 默认调度器最后仍从调度缓存取完整账号, 但 `hydrateSelectedOpenAIAccount` 以数据库复核得到的代理覆盖缓存中的代理, 缓存过期不会让 OpenAI 请求走旧出口。缓存未命中或缺代理而重新读库时, 以这次较新的读取为准, 不再覆盖。各平台共用的 `hydrateSelectedAccount` 遇到缓存账号缺少绑定代理时回源一次, 仍缺失则返回 `ErrAccountProxyUnavailable`, 不交给转发层。选号后若再用缓存里的账号替换转发账号（如 `openai_request_filtered_hosts` 的换主机重试）, 要经 `WithVerifiedAccountProxy` 保留选号时核对过的代理。
- 调度缓存的完整账号内嵌代理地址, 其他平台直接用它转发。`proxy_repo.go` 修改代理的协议、主机、端口、凭据或状态时, 在同一事务里向 `scheduler_outbox` 写入全部绑定账号, 不只是有探测快照的账号。
- `openai_ws_pool.go` 的连接匹配条件包含建连时的代理地址。更换代理或原地改地址后, 旧连接不再接新请求, 空闲旧连接等淘汰或到期后关闭。
- 已建立的客户端 WebSocket 会话（`ctx_pool` 和 HTTP Bridge）仍沿用建连时的账号与代理, 更换代理只影响新会话。
- 回归入口: `service/account_proxy_egress_test.go`、`handler/admin/openai_oauth_handler_proxy_test.go`、`repository/proxy_repo_upstream_billing_probe_test.go`（均为 `-tags=unit`）, 真实 PostgreSQL 用例 `TestProxyIdentityUpdateInvalidatesProbeAndRejectsInFlightSnapshot`（`-tags=integration`）。

## HTTP Server 与路由

入口:

- `backend/internal/server/http.go`: 提供 Gin engine 和 `http.Server`。
- `backend/internal/server/router.go`: 注册全局中间件和业务路由。
- `backend/internal/server/routes/*.go`: 分组注册路由。

全局中间件包含 recovery, request logger, session binding context, CORS, security headers, opt-in Server-Timing, Prompt Metrics 和 embedded frontend。`SessionBindingContext(cfg)` 把客户端 IP/UA 注入 context, 供 token 签发、会话绑定和审计统一读取; IP 口径与 API Key ACL 共用 `Config.ForwardedClientIPSettings()` 原子快照 / `api_key_acl_trust_forwarded_ip` 运行时设置。兼容开关默认 `true`, 可由管理端保存后即时更新；开启时按最多 16 个 `forwarded_client_ip_headers` 配置顺序优先读取自定义 CDN header, 再回落 `CF-Connecting-IP` / `X-Real-IP` / `X-Forwarded-For`, 关闭时统一使用 Gin `server.trusted_proxies` 链。trusted proxies 只有显式配置或通过 `SERVER_TRUSTED_PROXIES` 提供时才启用, 显式空或未配置均回到直连 peer。`SetupRouter` 还把 `OpsService` 注册为 ingress rejection recorder, 由鉴权/入口中间件记录有界拒绝维度, 不是逐请求写数据库。`server.enable_server_timing` 默认关闭; 开启后为 admin UI 和 allowlist 内的 authenticated user UI 请求创建 request-scoped collector, 汇总 SQL、Redis、外部 HTTP、cache 和总耗时。`X-Admin-UI-Request` / `X-User-UI-Request` 只提供 UI scope signal, 响应写出前仍由 context role 和 user path allowlist 做最终 gate; 公开 payment/webhook 路由和 AI gateway 不返回 `Server-Timing`。Prompt Metrics 的 `CaptureMiddleware` 继续在同一链路中挂载, 合并时不能二选一。嵌入前端只对 Vite `assets/` 下文件名含 8 字符 fingerprint 的资源设置 `public, max-age=31536000, immutable`; unhashed assets、`logo.svg`/`logo.png`、`favicon.ico`、HTML 和 SPA fallback 不使用静态长缓存。`deploy/Caddyfile` 不再重复强制静态 immutable 规则, 缓存判定由后端统一负责。embedded frontend 必须旁路根级 API `/alpha/search` 和 `/videos/*`, 避免未命中前端静态文件时错误回退到 SPA HTML。

`SetupRouter` 创建 `PanelRateLimiter`, 用 Redis 固定一分钟窗口保护 `/api/v1` 管理面：已认证 auth/user/payment/admin 路由按 user ID 叠加 `Global`, 用户 usage 聚合和 API Key daily usage 再叠加 `Heavy`, `/settings/public` 与邮件退订按可公开路由的客户端 IP 使用 `PublicIP`；回环、内网、链路本地地址不进入 public bucket。数据库 setting `panel_rate_limit_settings` 默认启用, `user_rpm=240`、`heavy_rpm=60`、`public_ip_rpm=300`、完整管理员豁免；任一 RPM 为 0 表示该档不限。配置使用 60 秒进程缓存, 当前节点保存后立即生效, 多节点最迟 60 秒；Redis 故障 fail-open。Prompt Metrics 的独立 admin router group 也必须挂 `Global`, 不能成为限流旁路。

路由主分组:

- `/api/v1/auth`: 注册, 登录, OAuth, refresh, logout, pending auth。
- `/api/v1/user`, `/api/v1/keys`, `/api/v1/usage`, `/api/v1/redeem`, `/api/v1/subscriptions`: 用户侧接口。
- `/api/v1/admin`: 管理端接口, 由 admin auth 保护。
- `/v1`, `/v1beta`, `/responses`, `/chat/completions`, `/images/*`: AI 网关兼容接口。
- `/antigravity/v1`, `/antigravity/v1beta`: Antigravity 专用兼容接口。
- 支付用户接口只暴露 config/checkout/plans/limits/orders/refund 等业务合同; 旧 `/api/v1/payment/channels` 已删除, 因其会泄露内部 AI 渠道配置。前端 `paymentAPI` 也不再包含对应 client 方法。
- 管理端 `GET /api/v1/admin/audit-logs[/:id]` 查询 append-only 操作审计, `POST .../clear` 必须现场 TOTP; `POST /api/v1/admin/users/batch-limits` 批量覆盖 concurrency/RPM, `concurrency=0` 仍表示不限。
- 管理端 `/api/v1/admin/prompt-audit` 提供 config 更新、节点 probe、runtime、事件列表/详情、单条/批量删除和带预览确认的筛选删除；路由受 admin auth 和全局 risk-control feature gate 约束。
- 管理端 `GET/PUT /api/v1/admin/settings/panel-rate-limit` 读写 Panel API 限流的总开关、用户/重查询/public IP RPM 和管理员豁免；它是数据库运行时设置, 不是 YAML 配置组。
- 管理端 `GET /api/v1/admin/subscriptions` 接受 `status,user_id,group_id,platform,organization,department_id,scope_version,sort_by,sort_order`；组织支持 `xunyou / wsdashi / other`，省略或 `all` 为授权范围内全部；精确邮箱域名口径不变。部门过滤先于分页；日剩余比例升序仍为主序，原排序字段为次序，订阅 ID 为最终稳定排序。
- 管理端 `POST /api/v1/admin/subscriptions/reset-daily-filtered` 只接受单个 JSON object 和 `status,user_id,group_id,platform,organization,department_id,scope_version`；未知字段、`null`、尾随 JSON 及非法值均返回 400。部门权限必须提供最近查询的范围版本，旧全站请求保持兼容。接口原子重置全部符合范围、active、未删除且未过期订阅的日用量并返回 `reset_count`；静态路由必须在 `/:id` 之前。
- 通用 `PUT /api/v1/admin/settings` 会先保留原始 JSON field set, value-typed 字段若未出现在 payload 中则从 `SetMultiple` 更新集中删除, 留下数据库现值；显式发送 `false`、`0`、空字符串/数组仍是有效更新。pointer-typed 字段继续使用各自的 omitted merge/fail-closed 归一化。partial write 后进程缓存从数据库重读, 不能用请求 struct 的零值覆盖未发送字段。
- 管理端 `/api/v1/admin/ops/ingress-rejections` 与 `/api/v1/admin/ops/ingress-rejections/health` 查询入口拒绝聚合与运行态, `/api/v1/admin/ops/auth-cache-invalidation/health` 汇总 outbox、Redis subscriber、DB lookup 和 invalid-auth limiter 健康信息。

管理端账号合同:

- OpenAI Agent Identity 账号使用 `auth_mode=agentIdentity`, 凭据包含 PKCS#8 Ed25519 `agent_private_key`、`agent_runtime_id` 和运行期 `task_id`。缺失 task 时按账号串行注册; 上游判定 task 失效时单次恢复并持久化新 task, 随后使旧 WS 连接失效。account test、quota 查询、usage 查询及 HTTP/WS gateway 都支持该认证模式; quota reset credit 明确不支持。私钥和其他 secret 在管理端 DTO 中剥离; 上游错误、日志与 ops 输出还会防御性脱敏 runtime/task ID、assertion 及可能回显的凭据值。
- `POST /api/v1/admin/accounts/:id/duplicate` 只复制 API Key、upstream、Bedrock、service account 等静态凭据账号。账号、精确 groups priority 和 scheduler outbox 在同一事务创建; 新账号固定 `schedulable=false`, 不复制 quota、capability probe、cache 或临时调度等运行态。提供 `Idempotency-Key` 时以 admin actor + source account + key 建立恢复身份, 模糊提交结果只做只读恢复、不重复创建; credential shadow 和 OAuth/Agent Identity 等旋转凭据账号直接拒绝。
- 所有 API Key 平台账号都可启用 upstream billing probe: 设置与单个/批量 probe 路由位于 `/api/v1/admin/accounts/upstream-billing-probe/*` 和 `/:id/upstream-billing-probe`; snapshot 存入账号 `extra.upstream_billing_probe`, 调度可按上游倍率参与成本评分。创建/批量编辑 DTO 的 `ProbeEnabled` 决定账号是否参加自动探测, 创建端可在成功后立即 probe。非 OpenAI 官方根域账号不发送 Sub2API billing 请求而记录 `unsupported`；`upstream_billing_rate_sync_enabled` 只能随 probe 使用, 以 CAS 同步上游 `resolved_rate_multiplier`, 并与人工倍率修改互斥。API Key 自省入口 `GET /v1/sub2api/billing` 只返回当前 key 的计费倍率合同。
- Ollama Cloud 官方用量要求 API Key 类型和官方 HTTPS 地址，接受正式 `ollama_cloud` 与六类 legacy 宿主（OpenAI、Anthropic、Kimi、Zhipu、DeepSeek、MiniMax）。管理路由位于 `/api/v1/admin/accounts/:id/ollama-cloud-usage` 及其 session/auto-refresh/refresh 子路由, 全局设置由 `/api/v1/admin/accounts/ollama-cloud-usage/settings` 管理。服务通过账号代理读取官方 settings HTML, 只把解析后的 plan、5 小时/7 天窗口、余额和模型用量 snapshot 写入 `account.extra`。正式平台的 Legacy 阈值另外按有效窗口快照计算停调。自动刷新默认全局关闭, 由模型请求记录 latest requested time 后触发: `debounce_minutes` 默认 1、限制 1-60, 连续请求最长等待 `interval_minutes` 默认 60、限制 15-1440；无新请求的账号不轮询。多实例使用 leader lock, 候选扫描按 due 时间推进并保留最低抓取量, 单周期最多 20 个账号、并发 4；手工刷新同账号 30 秒限一次。

管理端子管理员权限:

- 用户角色为 `admin`、`sub_admin`、`user`; 权限码与路由白名单集中在 `backend/internal/service/admin_permission.go`。
- `AdminAuth` 对 `admin` 和 Admin API Key 全量放行; `sub_admin` 每次请求从数据库加载最新角色、状态、TokenVersion 和 `admin_permissions`, 再按 HTTP 方法 + Gin `FullPath()` 精确匹配。未登记路由返回 `403 ADMIN_PERMISSION_DENIED`。
- 权限码见 `admin_permission.go` catalog（含 `admin.subscriptions`、`admin.usage`、`admin.token_analysis`、`admin.organization_usage`、`admin.department_subscriptions`、`admin.department_members`、`admin.accounts_operator`）; `GET /api/v1/admin/permissions/catalog` 仅完整管理员可访问, 前端用户配置弹窗以该接口为目录来源。
- 受限账号运维：`handler/admin/account_operator_handler.go` 提供 `GET /admin/accounts/form-options`（分组/代理精简字段，无代理用户名密码）和挂在整个 admin 路由组上的 `ActivityTracker()`；它只对 `sub_admin` 的已归类写路由生效，新增类捕获响应体提取账号 ID（账号 DTO 或 `account_id+action`），`:id` 类做前后快照比对。`service/account_operator_activity.go` 直接用 `EmailService.SendEmail`（不走通知模板事件），收件人为代码常量，测试连接仅在状态/错误/调度/凭据等显著字段变化时发信，重新授权始终发信。Wire 通过 `ProvideAdminHandlers` 注入 `AccountOperator`。
- `internal/server/routes/admin_permission_routes_test.go` 校验所有权限白名单路由都真实注册；改路由路径或上游改名时会失败。
- 子管理员副作用收口用 context 标记 `WithSubAdminAccountRestrictions` / `HasSubAdminAccountRestrictions`（定义在 `service/account_operator_activity.go`，由 `middleware/admin_auth.go` 设置）。当前守卫点：`account_codex_import.go` 命中已有账号、`account_usage_service.go` 的 `tryClearRecoverableAccountError` 和 `getUsageForAccount` 中的 Claude 账号限流恢复、`grok_quota_service.go` 的 `ProbeUsage`/限流恢复。合并上游改这些文件时保留守卫。
- `admin.subscriptions` 允许查看、单人/批量分配（`POST /admin/subscriptions/assign`、`bulk-assign`）、单项配额重置和筛选日限重置；分配继续调用现有 SubscriptionService，并以登录操作者记录 `assigned_by`。重新分配已过期订阅沿用服务的续期语义；独立延期、撤销、恢复、删除及 `bulk-action` 接口仍拒绝子管理员。
- 分配选项在 `handler/admin/subscription_assignment_options.go`：`GET /admin/subscriptions/search-users?q=` 按邮箱升序返回最多 30 个未删除用户的 `{id,email}`，空查询返回空数组；`GET /admin/subscriptions/assignable-groups` 从启用分组中过滤订阅类型，仅返回 `id,name,description,platform,rate_multiplier,subscription_type,status`。列表分组筛选仍走 `/admin/subscriptions/search-groups`；不得为弹窗放行完整 `/admin/users` 或 `/admin/groups/all`。
- 使用记录权限允许 usage、Dashboard 聚合/排行与 Ops 错误只读接口; 账号和分组筛选使用 `/admin/usage/search-accounts`、`search-groups` 的 `{id,name}` 响应。Token 分析权限只允许相关 GET 和选中用户趋势查询。
- 0.1.161 新增的 `/admin/ops/ingress-rejections`、`/admin/ops/ingress-rejections/health` 与 `/admin/ops/auth-cache-invalidation/health` 不在 `admin.usage` 白名单，当前仅完整管理员可访问。它们包含入口拒绝身份维度和鉴权缓存安全运行态；未知路由默认拒绝是既有 fail-closed 合同，后续若向子管理员开放必须先做显式产品与最小权限评审。
- backend mode 仅允许至少有一项权限的子管理员登录/刷新 token; 权限清空后不能继续保留 backend 会话。管理端合规查询/确认是所有已认证子管理员的公共白名单, 不代表业务管理权限。

用户侧用量接口:

- 用户自助日重置：`handler/subscription_self_reset_handler.go`、`service/subscription_self_reset.go`、`repository/subscription_self_reset_repo.go`。用户路由 `GET /api/v1/subscriptions/self-reset-status`、`POST /api/v1/subscriptions/:id/reset-daily`；完整管理员策略路由 `GET/PUT /api/v1/admin/subscriptions/self-reset-policy`。不扩展全局 UserSubscription DTO，状态批量读取。
- 策略 JSON 新增 `rollout=off|admin|all`，缺失字段按 `admin` 兼容；`admin` 仅 role=admin，sub_admin 不包含在灰度管理员范围。Status 和 Reset 都在后端检查，前端隐藏不能替代权限。
- POST 用认证 user_id 和 subscription_id 同时限定 FOR UPDATE；同事务先读完整策略、再锁订阅并复查关联用户/分组、扣次数和调用 ResetUsageWindows 仅清日用量，AtomicSuccess 同事务保存成功结果。提交后复用批量日重置三段式缓存失效；不调用 AdminResetQuota 代替用户鉴权/扣次。
- `service/wire.go#ProvidePluginManager` 保留原 SetAccountDirectory 接线，确保 Wire 重生成不丢插件账号目录能力。自助锁查询使用 Ent WithUser/WithGroup 在父行 FOR UPDATE 后单独加载关联，不手动拼装 Edges；WHERE 仍同时限制用户与订阅归属。

- `GET /api/v1/usage`, `/stats`, `/dashboard/trend`, `/dashboard/models` 共用 `parseUserUsageFilters`, 支持 user scope 下的 `api_key_id` 所有权校验、`group_id`、请求模型、`request_type`/legacy `stream`、`billing_type`、`billing_mode` 和用户时区日期范围。
- `GET /api/v1/usage/dashboard/snapshot-v2` 为用户用量页图表聚合接口, 按 include 参数返回 trend/model/group 分布, 只暴露当前用户数据; 用户侧 stats 会清空管理端专属的 account/upstream endpoint 明细。
- 本地定制（2026-11-11）：用户侧 `dto.UsageLog` 带 `account`（`AccountSummary`，仅 `id`/`name`），由 `usageLogFromServiceUser` 填充；`GET /api/v1/usage` 列表经 `hydrateUsageLogAssociations` 有值，`GET /api/v1/usage/:id` 不加载关联故省略。`AdminUsageLog.Account` 保留为外层同名字段（遮蔽内嵌字段，JSON 只输出一份）；受限密钥的 `scopedAdminUsageLogResponse` 是字段白名单，不受影响。上游合并时保留。
- 网关会把客户端显式会话 header 归一后写入 `usage_logs.session_id` 并通过管理端/用户侧 UsageLog DTO 返回；仅接受有效 UTF-8、去空白后不超过 255 rune 且不含控制字符的值。该字段只用于用量关联, 不参与 sticky routing、账号选择、request ID 或 prompt cache identity。
- 管理端 `GET /api/v1/admin/usage` 额外支持 `request_id` 去空白后的精确等值筛选；该维度只作用于列表 SQL, 不改变用户侧聚合接口合同。模型统计的 `upstream` 维度在 `upstream_model` 为空时回落实际 `model`, `mapping` 维度显示 requested 与该上游口径, 避免错误回落到 requested model。

管理端组织用量报表:

- 完整设计见 `docs/features/organization-usage-report-design-cn.md`；趋势图见 `docs/features/organization-usage-report-design-cn.md` §4.4、§5.4、§8.5（趋势图设计已并入）。
- `GET /api/v1/admin/usage/organization-report/summary` 返回当前授权及筛选内的概览、组织/部门/平台汇总、日/周/月 champions、分页成员及 `applied_filters/scope_version`；`GET .../periods` 返回带部门的 user-period 明细；`GET .../trend` 返回同范围补零且截止 `data_through` 的连续时间序列，每个点另带 `organizations`（按可见组织 `xunyou/wsdashi/other` 固定顺序补零、受组织筛选收窄的分组织指标，之和等于该点合计；SQL 按 bucket×organization 分组，仓储 `Trend` 合并）。三者沿用管理端认证与合规 guard，并支持 `admin.organization_usage` 的部门负责人。
- 三层边界独立为 `OrganizationUsageRepository`、`OrganizationUsageService` 和 `admin.OrganizationUsageHandler`; SQL 实现在 `internal/repository/organization_usage_repo.go`, 不扩张 `UsageLogRepository` 或 `DashboardHandler`。
- Summary `sort_by` 白名单在 service `validOrganizationUsageSortBy` 与仓储 `organizationUsageOrderBy` 两处，新增排序键两处都要加（部门负责人路径复用同一 `Summary`）。`output_input_ratio` = `ut.output_tokens::double precision / NULLIF(ut.input_tokens, 0)` 且固定 `NULLS LAST`；ORDER BY 表达式里的 token 列必须带 `ut.`，否则与 `dp/wp/mp` 峰值 join 的同名列歧义。
- 日期合同是固定 `Asia/Shanghai` 的 `YYYY-MM-DD` 闭区间, service 转成 UTC 半开区间后查询; 最多 366 个自然日。SQL 先用原始 `usage_logs.created_at >= start AND created_at < end` 收敛, 再按北京时间分日/周/月桶; 周为周一到周日, 跨选区周期会裁剪起止日期并标记 `partial=true`。
- 可选 `as_of` 必须是严格 RFC3339/RFC3339Nano; service 将其规范化为 UTC 并裁剪到不晚于服务端当前时间, 响应回显 canonical `as_of`。usage 查询上界再取 canonical `as_of` 与日期 end 的较早值, 早于范围起点时钳成空用量区间。该值不是密码学签名或服务端 snapshot id。
- summary 从 active 且未删除用户出发 LEFT JOIN 范围用量, 因此保留零用量用户; periods 只返回存在用量的 user-period。组织、粒度、排序字段和排序方向均为严格 allowlist, 非法值返回 400。
- PostgreSQL 正确性入口为 `organization_usage_repo_integration_test.go`、`organization_usage_department_integration_test.go`；当前性能入口为 `department_usage_performance_integration_test.go`。历史 90 天约 11 秒峰值慢计划已通过显式物化与复用聚合优化，新的 30/90/366 天实测见部门交付文档，不将测试机结果当作生产容量承诺。
- 生产实测（2026-10-23，PG15）：`usage_logs` 约 328 万行、堆 1.7GB，一个月约 80 万行（占 24%）。报表 SQL 均从原始日志实时聚合，规划器对整表 Seq Scan；Summary 依次跑组织汇总、成员/峰值、平台拆分三条，各扫一遍（约 5.2s），Trend 再扫一遍（约 1.8s）。所有请求都走 `beginScoped`，在其只读事务内用 `set_config(..., true)` 设 `jit=off`、`work_mem=64MB`（`organizationUsageReportSessionSQL`），实测成员/峰值查询从 3.6s 降到 2.75s。剩余瓶颈是原始日志扫描。已实施日汇总（`docs/features/organization-usage-report-design-cn.md` §6（日汇总设计已并入））：`usage_user_daily_rollups` 按北京日×用户×分组×账号镜像 `usage_logs`；`organization_usage_rollup_plan.go` 在报表同一 RR 事务内读水位和脏日期，生成“汇总日期 + 原始区间”读取计划，`organizationUsageDaysCTE` 用 `UNION ALL` 合并两部分后进入原 CTE（`{{...}}` 占位由 plan 绑定为参数，新增 SQL 必须经 `queryRows/queryRow` 或 `plan.bind`）。费用全程 numeric，仅最终输出转 double。`OrganizationUsageRollupService`（`organization_usage_rollup_repo.go`）每分钟 leader 执行：初始化、逐日关闭（午夜后 10 分钟）、重建脏日期、集群范围每小时对账 3 天（`reconciled_at` 抢占），发布 ≥7 天后 ANALYZE；每步一个短 READ COMMITTED 事务。脏标记只追加、不加锁：重建不等待写入方，未提交写入方的标记提交后留存并触发再次重建。时区统一取 `service.OrganizationUsageLocation()`；分区按月 DROP 时在同一事务调用 `markOrganizationUsageRollupRangeDirty`。
- 外站用量合并（migration 266，设计 `docs/features/multi-node-usage-sync-design-cn.md`）：独立部署的外站（如 124）的日汇总只在 `organizationUsageDaysCTE` 合并一次——第三个 `UNION ALL` 分支把 `external_usage_user_daily_rollups` 经 `external_email_owner`（启用用户按 `LOWER(BTRIM(email))` 取最小 id，防大小写重复邮箱双计）并入 `usage_days`，`usage_rows` 与 `breakdowns` 共用，不得在别处再写一遍。本地两个分支输出 `ext_platform=NULL`；平台筛选与平台拆分统一用 `organizationUsagePlatformExpr`（外站行取已存平台，本地行仍按分组/账号现算），不要对 `usage_days` 的行直接用 `usageLogEffectivePlatformExpr`。外站日期范围是计划槽 `{{ext_start}}`/`{{ext_end}}`（`organization_usage_rollup_plan.go`）：只含在查询上界之前已结束的北京自然日（`as_of` 当天不含外站），且与 `rollup_enabled`、发布水位、脏日期无关。Summary 另返回可选 `external_sites`：`queryExternalSiteStatuses` 在同一报表事务内读 `external_usage_sync_runs`，`stale` 由 service `organizationUsageExternalSiteStale` 按北京时间 01:30 宽限计算（最近一次失败、从未成功、或未覆盖应到日期；01:30 前应到日期是前天）；没有任何同步记录时不返回该字段也不读时钟；失败原因不随接口返回，只留在 `external_usage_sync_runs.error_message`（原因见 security-and-reliability“多站点用量与人员同步边界”）。外站行不写 `usage_logs` 与 `usage_user_daily_rollups`（后者会被每小时对账重建抹掉）。`backend/internal/repository/sql/` 下两份 SQL 不是迁移，只在外站手工安装；`external_usage_sync_sql_test.go` 锁定其中的平台表达式与本包常量一致，集成入口 `organization_usage_external_integration_test.go`。

管理端选中用户用量趋势:

- `GET /api/v1/admin/dashboard/users-trend` 保留兼容双模式: 未传 `user_ids` 时继续返回现有 Top N; 显式传入逗号分隔 `user_ids` 时精确查询所选集合。显式空值、空片段、非法/非正整数或超过 5 个唯一用户返回 400; ID 去重升序后进入 Service/Repository 和 30 秒缓存键, 选人模式忽略 `limit`。
- 精确选人模式要求 `start_date`/`end_date` 为严格 `YYYY-MM-DD` 北京时间闭区间, `granularity=day|hour`; day 最多 90 个自然日, hour 只允许同一天。Handler 转为 UTC 半开区间, Repository 用 `pq.Array` 绑定 ID, 先按 `(user_id, created_at)` 过滤, 再以 `created_at AT TIME ZONE 'Asia/Shanghai'` 分桶。
- Repository SQL 在 `internal/repository/usage_log_repo_trend.go`; 总 Token 固定为 input/output/cache creation/cache read 四类之和。已有 `idx_usage_logs_user_created` 对应用户等值 + 时间范围访问, 不新增 migration。PostgreSQL 合同和 opt-in 执行计划测试位于 `usage_log_repo_integration_test.go`、`user_usage_trend_explain_integration_test.go`。
- 响应沿用 `UserUsageTrendPoint`, 不新增 DTO。`dashboard/snapshot-v2` 显式传空用户集合, 继续保持旧 Top N 行为。

## Channel Monitor V2

- V1 主动 probe 与 V2 真实流量被动聚合由 `channel_monitor_mode=v1|v2` 互斥选择, 并同时受 `channel_monitor_enabled` 总开关约束。新库和设置缺失时默认 `v1`; 不得因 V2 代码存在就同时启动 V1 probe 与 V2 aggregator。
- V2 分层为 `internal/repository/channel_monitor_v2*.go`、`internal/service/channel_monitor_v2*.go`、`internal/handler/channel_monitor_v2_handler.go` 和 admin/user routes。管理端 `/api/v1/admin/channel-monitor-v2/config` 的 GET/PUT 只要功能总开关开启就可预配 V2; dimensions/snapshot/models/matrix/errors/users 读接口还必须满足 mode=v2。用户端 `/api/v1/channel-monitor-v2/*` 同时挂 `PanelRateLimiter.Heavy()` 和 mode=v2 guard。
- `ChannelMonitorV2Aggregator` 启动后订阅 SettingService 运行态变更并及时唤醒。每轮用 PostgreSQL session advisory lock 保证多实例单主, context 上限 55 秒; 首轮先填最近 2 小时, 之后每 tick 刷新最近 10 分钟并最多回填一个历史块。历史块初始 1 小时、最小 15 分钟, 按深度封顶 2/4/6 小时; 失败时减半并按 1/2/4... 分钟退避, 最高 10 分钟。回填最终到 90 天, UI 优先以 30 天为完整历史目标。
- V2 以1 分钟事实表为源, 预计算 5m/1h/12h/1d 固定 rollup。用户 1m 明细保留 3 天, 其他 1m 指标/错误/直方图保留 7 天, 5m/1h/12h/1d rollup 分别保留 7/30/45/90 天。水位表记录 coverage 和 backfill cursor, 进程重启后必须从持久水位续跑。
- 用户视图的脱敏发生在 service/handler 出口, 不依赖前端隐藏：绝对请求量、Token 量、延迟样本量和 upstream attempt 数清空; `channel_monitor_hide_throughput=true` 时再隐藏 RPM/TPM。用户排行只保留查看者本人 identity 和 drilldown, 其他人匿名; errors 不返回 count/details, config 不向用户暴露 group IDs、模型清单、ignored categories 和 updated_by。
- Wire 源图必须同时保留 `NewChannelMonitorV2Repository`、`ProvideChannelMonitorV2Service`、`ProvideChannelMonitorV2Aggregator` 与 `provideCleanup` 中的 `ChannelMonitorV2Aggregator.Stop()`; 只接入 provider 而不接 cleanup 会泄漏后台协程和 settings listener。

## GPT 账号额度展示

- 分层：`internal/repository/gpt_quota_display_repo.go`（原生 SQL）、`internal/service/gpt_quota_display.go`、`internal/handler/gpt_quota_display_handler.go`；用户路由 `/api/v1/gpt-quota[/status]` 挂在已认证组（JWT + BackendModeUserGuard + 面板限流 + 审计），管理路由 `/api/v1/admin/gpt-quota`（GET、GET candidates、PUT config、POST refresh）仅完整管理员，不进子管理员白名单。
- 后台任务：`ProvideGPTQuotaDisplayService` 构造时 `Start()`，每 30 秒按固定 Asia/Shanghai 时区检查计划槽位（不跟随全局 timezone）；`provideCleanup` 必须保留 `GPTQuotaDisplayService.Stop()`，它取消在途上游请求并等待批次退出。单主用 `tryAcquireSingletonLeaderLock`（key `jobs:gpt-quota-display`），槽位用 `gpt_quota_display_config.last_slot_at` 条件更新去重。
- 上游只能走 `OpenAIQuotaService.QueryUsageReadOnly`（只查 wham/usage、不写 extra、不查 reset-credit、拒绝 shadow/Agent Identity、token 预检防禁用）；不得改用 `QueryUsage`、`getOpenAIUsage` 或渠道监控链路。任何读取接口都不得触发采集。
- 细节与合同见 [[gpt-account-quota-display-design]]。

## GPT 降智测试

- 分层：`repository/gpt_iq_test_repo.go`、`service/gpt_iq_test_service.go`（排程/批次/管理）、`gpt_iq_test_views.go`（读视图与读时判定）、`gpt_iq_test_scoring.go`、`gpt_iq_test_runner.go`（上游执行器）、`handler/gpt_iq_test_handler.go`。服务文件不能叫 `gpt_iq_test.go`（`_test.go` 结尾）。
- 路由：用户 `/api/v1/gpt-quota/iq-tests`、`/iq-tests/entries/:entry_id`；`/api/v1/gpt-quota/status` 已改由 `GPTIQTestHandler.Status` 处理，返回 `{enabled, iq_test_enabled}`。管理 `/api/v1/admin/gpt-iq-test` 9 个路由。
- 账号集合直接读额度展示条目（`GPTQuotaDisplayService.repo.ListSelectedEntries` + 资格/排序/展示名），不另建选择表。
- 执行器只调用测试连接的辅助函数（身份头、`doOpenAIAccountTestUpstream`），不改 `account_test_service.go`；不写 `accounts.extra`、不 `SetError`、不同步 429 状态；token 经 `OpenAITokenProvider` 取（允许正常刷新），调用前做"过期且无 refresh token"预检。
- 后台：`ProvideGPTIQTestService` 构造即 `Start()`，每 30 秒回收心跳超时批次、每日清理、定时检查（Asia/Shanghai，`run_time` 至 +3h）；`provideCleanup` 调 `Stop()`。全站单运行批次（部分唯一索引）+ `lease_token` 栅栏 + `last_run_date` 条件领取；每次派发前原子预占当日预算。测试前经额度展示 `refreshAccount` 只读刷新额度。
- `wire_gen.go` 已用 wire 重新生成；`cmd/server/wire_gen_test.go` 对 `provideCleanup` 按位置传参，增减清理参数要同步。`ReserveDispatch(batchID, token, …)` 同事务校验执行权；写结果失败标 `aborted/persist_failed`；`UpdateCorrect` 版本单调；思考基线按（批次, 版本, 实际请求模型）分组；趋势只取定时批次。细节见 `docs/features/gpt-iq-test-design-cn.md`。

## 网关路径

`backend/internal/server/routes/gateway.go` 是网关路由入口。

关键行为:

- OpenAI Live 创建入口为 `POST /v1/live` 与 `POST /backend-api/codex/realtime/calls`, sideband 控制入口为 `GET /v1/live/:call_id` 与 `GET /backend-api/codex/:call_id`。只允许 `platform=openai` 且分组 `allow_live=true`, 账号还需具备 Live endpoint capability；本地 API Key/group gate 与 RequestArchive/RequestIntercept 均先于 handler。创建时把 call identity、加密 attestation 和 controller 状态存入 Redis, 用独立 Live lease 同时约束 account/user/API key 并发；会话结束、过期或租约丢失时关闭并写 `request_type=live` 用量行。服务端 attestation 仅 Apple Silicon macOS + 官方 ChatGPT App 可用, 客户端平台不受此限制。
- `platform=composite` 的 group 先由 `CompositeRouteResolver` 按显式 route registry 解析 public model、endpoint、目标平台和 upstream model；exact 优先 prefix、endpoint-specific 优先 any、更长 prefix/更低 priority/更低 id 依次胜出, 未命中再走内置模型检测, 仍不明确则 fail-closed。exact route 的空 `upstream_model` 保存时仍回填 `public_model`; prefix route 留空则透传本次具体请求模型, 不把同前缀的多个模型塌缩成 route prefix。解析结果写入 request context 并在 JSON/Gemini native 路径改写上游模型；后续账号选择、user-platform quota、计费、Ops/channel attribution 和 usage report 均使用具体目标平台。管理 API 为 `/api/v1/admin/groups/:id/composite-routes` 的 CRUD 与 preview。
- `/v1/messages` 根据 API Key 所属 group platform 分流到 OpenAI 或 Claude 兼容处理。
- `/v1/messages/count_tokens` 对 OpenAI group 走 Anthropic-compatible 到 OpenAI `/v1/responses/input_tokens` 的桥接; 不占并发槽、不写 usage。Grok group 因上游没有兼容计数端点, 在本地把 Anthropic 请求转换为 Responses 形状后用 tiktoken/tokenizer 估算；不选账号、不取凭据、不检查 billing、不请求上游、不占并发槽且不写 usage, 但仍经过 API Key 与分组中间件, 并同时支持 `/v1` 与根级路径。其他不支持的平台继续走既有 count-tokens 错误/handler。
- `/v1/responses` 和根级 `/responses` 支持 OpenAI Responses API。
- `/v1/chat/completions` 和根级 `/chat/completions` 支持 OpenAI Chat Completions。
- `/v1/embeddings` 和根级 `/embeddings` 仅 OpenAI platform 支持。
- `/v1/images/generations` 和 `/v1/images/edits` 对 OpenAI platform 走 OpenAI images handler, 对 Grok platform 走 Grok media handler; 根级别名 `/images/generations`、`/images/edits` 也保留 `RequestArchive` / `RequestIntercept` 中间件链。
- `/v1/images/generations/async`, `/v1/images/edits/async` 和 `GET /v1/images/tasks/:task_id`（含根级别名）先把任务状态写入 Redis, 再在进程内 goroutine 复用同步 image handler; `image_storage` 启用且 S3 凭据齐全时才开放, 结果会转存对象存储后以短 URL 回写。运行时配置由 `ImageStorageSettingService` 缓存解析：管理端 `/api/v1/admin/backups/image-storage` 保存的 `image_storage_config` 优先于 YAML/env, 可复用备份 S3 凭据；保存后立即失效 uploader/resolver 缓存, 下一次请求即时重建；尚未保存数据库设置时回落 `config.yaml`/环境变量。关闭功能后仍允许轮询已创建任务, 但不再新建任务。路由继续经过 API Key、group gate、RequestArchive 与 RequestIntercept。
- `/v1/images/batches` 是 batch image 用户侧任务接口族: submit/list/models/get/items/item content/download/cancel/delete/delete outputs。入口在 `backend/internal/handler/batch_image_handler.go`, service/repository 分别在 `backend/internal/service/batch_image*.go` 与 `backend/internal/repository/batch_image*.go`; 受 API Key 用户、分组 `allow_batch_image_generation` 与批量生图折扣/hold multiplier 约束。
- Grok/xAI 使用 OpenAI-compatible gateway 入口, platform 为 `grok`; OAuth 订阅账号走 CLI subscription proxy, API Key 账号走官方 credit-backed API, 两类账号均支持 Responses/Chat 兼容文本与推理流量。管理端还可通过 `POST /api/v1/admin/grok/sso-to-oauth` 批量提交 Web SSO key, 后端走 xAI Device Flow 转换为 Build OAuth 凭据; 导入后会做最小 probe, 但单个失败不能覆盖已成功创建的账号。上游模型同步当前只支持 Grok API Key, OAuth 账号会返回 `unsupported`; 模型同步通过 `AccountTestService.validateUpstreamBaseURL` 校验, `security.url_allowlist` 开启时执行 upstream host/HTTPS 约束, 关闭时按 `allow_insecure_http` 只做格式校验。真实转发先由 `Account.GetGrokBaseURL` 选择地址: 默认安全模式下 OAuth 自定义地址必须通过 `xai.ValidateTrustedBaseURL` 的可信 host 约束, API Key 自定义地址由 `xai.Build*URL` / `ValidateBaseURL` 限制为公共 HTTPS 且路径为 `/v1`; 开启 `XAI_ALLOW_UNSAFE_URL_OVERRIDES` 后两者退化为格式校验。模型同步与真实转发不能描述为同一校验链。
- Grok media 路由支持 `/v1/images/generations`, `/v1/images/edits`, `/v1/videos/generations`, `/v1/videos/edits`, `/v1/videos/extensions`, `/v1/videos/:request_id`, `/v1/videos/:request_id/content` 及根级 images/videos 别名; 非 Grok platform 访问 videos 返回本地 404 feature gate。generation 要求账号通过 `grok_media_generation` capability：显式禁用、Free tier 或负面 probe 不调度；billing 未观察账号只作为候选, 转发前必须现场 probe, probe 不可用或不能形成付费资格证据时 fail-closed。生成成功会把 request ID 按 user/API key 绑定到实际账号, status/content 只允许原请求所有者并强制复用该账号；content 由网关代理签名上游内容并保持同源 URL。scheduler cache 必须保留资格与 billing snapshot。`grok-imagine` 图片别名会归一到 `grok-imagine-image-quality`, Grok 4.5 正式模型别名由 `internal/pkg/xai/models.go` 维护, video model 透传到 xAI `/v1/videos/*` 并按分辨率和生成秒数计费；image/edit/reference payload 的 `image_url` 会规范为上游 `url` 字段。
- `/v1beta/models/*` 提供 Gemini SDK/CLI 兼容。
- Antigravity 原生 OAuth 账号可从 OpenAI Chat Completions 或 Responses 请求经 `ForwardAsChatCompletions` / `ForwardAsResponses` 转为 Anthropic shape, 再按映射模型族转 Antigravity `v1internal:streamGenerateContent`；Gemini 模型走 Gemini request clean/identity patch, 其他模型走 Claude transform。兼容层保留 token limit、reasoning effort、工具调用和 usage, 对 stream/non-stream 都拒绝只有 usage 而没有语义输出的响应并触发 failover；仅允许 native OAuth 账号, 认证拒绝与网络/空流按既有账号切换边界处理。
- Gemini 工具 schema 清洗在 `backend/internal/pkg/antigravity/schema_cleaner.go`（`cleanJSONSchemaRecursive`）：type 联合取首个非 null 类型后再对齐 `items`。只有 `type=array` 保留 `items`，缺失、非对象或空对象时补 `{"type":"string"}`；非 array 一律删除 `items`（否则 Gemini 拒绝 `string + items`）。属性名恰好为 `items` 的字段不受影响。来源为上游 PR #8759（本地 cherry-pick），回归测试 `TestAntigravityCompatToolSchemaItemsMatchSelectedType` 覆盖 Chat/Responses/Messages 三条转发链（`-tags=unit`）。
- Antigravity system 文本统一经 `antigravity.NeutralizeSystemIdentity`（Claude `/v1/messages`、Gemini native、Responses/Chat 兼容三条链路；映射到 gemini-* 或 claude-* 都生效，其他平台不调用）：先去掉 Claude attribution，再由 `StripUpstreamTriggerSentences`（`backend/internal/pkg/antigravity/upstream_trigger_filter.go`，上游 PR #8829）删除上游会以裸 429 `RESOURCE_EXHAUSTED`（无 `quotaResetDelay`/`RetryInfo`）拒绝的句子（默认只有 Claude Code 的 “Dual-use security tools (…) require clear authorization context: …”，扩展见 ops `SUB2API_ANTIGRAVITY_STRIP_PATTERNS`），最后把 system 块开头的客户端身份改写为 `You are an AI agent`。
  - 身份改写先匹配 `systemIdentityOpeners` 专用规则（Claude Agent SDK、Claude Code、Codex/GPT、Pi[上游 PR #8793]），未命中再走本地通用规则 `neutralizeClientIdentity`（`client_identity.go`）：开头 `You are <名字>` 的名字属于内置名单或 ops `SUB2API_ANTIGRAVITY_IDENTITY_NAMES`（不区分大小写），或是 ≤3 个大写开头单词且同一句含 agent/assistant/coding/CLI/software/AI 等描述词时，只替换名字、保留后半句。`Antigravity`/`Gemini` 开头不改（身份补丁注入靠 `You are Antigravity` 判断），人设（`You are Alice, a friendly tutor.`）、句中提及和 user 内容不改。
  - 依据：2026-11-15 生产 Cline 请求（`/v1/chat/completions`，Antigravity 上的 Claude 模型）稳定 429；同账号同模型下 `You are Cline, an AI coding agent.` 单独作 system 即 429，换成 `You are an AI agent.` 返回 200。上游按内容拦截的不只身份句，新触发句先用两个环境变量止血，再补规则。
  - 原生 Anthropic 与 `gateway_service.go` 的 Claude Code 伪装提示词不受影响。缺口：Claude 链路 `messages[]` 中 role=system 的消息并入 systemInstruction 时不经改写；裸 429 仍冷却整个 `antigravity:gemini` scope（上游 #8824/#8836，未合入）。
- `GET /v1/models` 与根级 `GET /models` 共用 platform-aware handler: OpenAI group 且带 `client_version` 时返回 Codex manifest, 其他客户端继续返回 OpenAI-style model list。`GET /backend-api/codex/models` 仍由 `openai_codex_models_handler.go` / `openai_codex_models_service.go` 代理 manifest; plain OAuth manifest 401 会进入共享账号错误状态机并允许 failover, 普通无效 token 临时摘除账号, `token_revoked` / `token_invalidated` 永久标错。Agent Identity 的 task-scoped 401 继续走独立恢复, 自定义 API Key manifest 401 不禁用账号。`/backend-api/codex/responses` 继续作为 Codex 直连别名, 所有入口都受 API Key 与 group 校验保护。
- Codex standalone search 同时注册 `/v1/alpha/search`、根级 `/alpha/search` 和 `/backend-api/codex/alpha/search`, 由 `openai_alpha_search.go` 按 OAuth/API Key 账号选择 ChatGPT Codex 或 OpenAI 官方 endpoint。三路入口都经过 API Key/group gate; 本地根级与 Codex direct 路由继续经过 RequestArchive/RequestIntercept。只有上游 2xx 成功响应产生 `WebSearchCalls=1` 并进入按次计费, 上游错误原样透传且不计费。
- alpha search 的账号选择必须包含 OpenAI API Key 账号, 不可只调度 OAuth/PAT; API Key 走官方 endpoint, OAuth/PAT 继续走 Codex/Responses fallback。

OpenAI 上游请求会按官方 endpoint 做字段过滤:

- `/v1/responses` / Responses 透传路径删除 top-level `thinking`, 保留官方 `reasoning`。
- `/v1/chat/completions` raw 直转路径删除 top-level `thinking`, 保留官方 `reasoning_effort`。
- `gateway.openai_default_reasoning_effort` 为空或 `none` 时关闭。`forwardAsChatCompletions` 在 raw 直转与转换分流前调用 `applyDefaultOpenAIReasoningEffort`，只处理含 `messages` 的请求。映射后模型须支持推理（GPT 主版本 ≥5 或 o1/o3/o4），客户端顶层、嵌套或模型后缀已有等级时保持原样。`normalizeOpenAIReasoningEffortForModel` 使用映射后的模型，仅旧型号名单把 `max` 转成 `xhigh`，GPT-6.3 保留 `max`。
- OpenAI、Composite 与 Anthropic 分组支持 `reasoning_effort_mappings`、`max_reasoning_effort` 及超限策略。模型匹配范围和平台值域见 `openai_reasoning_effort_policy.go`。普通请求未指定等级时不补上限，持久推理例外见本页 GPT-6.3 章节。分组 DTO、API Key 鉴权缓存和调度快照应保留策略。
- `/v1/chat/completions` raw 直转到 GLM(`glm-*`)上游前会归一化 reasoning effort: `reasoning.effort` 或 `reasoning_effort` 中的 `low`/`medium`/`high` 映射为 `high`, `xhigh`/`extrahigh`/`max`/`ultracode` 映射为 `max`; 其他上游不受影响。
- GPT-5.6 支持 `max` reasoning effort; effort 提取按 `upstreamModel -> billingModel -> originalModel` 候选顺序判断, 避免账号映射或模型后缀归一化后丢失 `max`/后缀语义。该候选顺序同时覆盖 WS passthrough usage metadata。修改模型映射时要同步 raw Chat、Responses fallback、WS ingress 和相关候选测试。
- Anthropic/Gemini 等非 OpenAI 协议的 thinking 映射不复用该过滤规则, 需按各自协议能力单独处理。
- Anthropic OAuth/SetupToken 转发默认启用客户端 dateline 归一化, 只改写 `system` 或 `<system-reminder>` 内的 `Today's date is YYYY-MM-DD.` 指纹变体, 还原 ASCII 撇号和 `-` 分隔符; API Key 账号和普通用户正文不扫描。
- OpenAI Responses SSE 终止事件的 usage 可能在顶层 `usage` 或 `response.usage`; Chat Completions 和 Messages 的 buffered/streaming 转换及计费解析必须按实际 JSON 路径保留 `input_tokens_details.cached_tokens`、`cache_read_input_tokens`、`prompt_cache_hit_tokens`(DeepSeek Context Cache 命中)以及 `cache_write_tokens` / `cache_creation_input_tokens` 等缓存 token 字段; `prompt_cache_miss_tokens` 仍按普通 prompt/input token 口径计费, 不映射为 cache creation。hosted image tool 的图片 token 可能位于 `tool_usage.image_gen` 或 `response.tool_usage.image_gen`; 只在标准 usage 对应图片字段为 0 时补入 `ImageInputTokens` / `ImageOutputTokens`, 防止重复计费。GPT-5.6 cache write 必须从普通 input 中拆出并按官方 cache-write 价格计费, 显式 0 价格也不能被 fallback 覆盖。
- Responses/Chat 双向桥接需保留 `parallel_tool_calls`; Responses `text.format` 与 Chat `response_format` 支持 `json_object` / `json_schema` 映射。OpenAI-compatible Responses -> Chat fallback 仍要经过本地 `ResponsesToChatCompletionsRequestWithOptions`, 以保留第三方上游的 temperature/max token 过滤策略。v0.1.151 起 custom/freeform 工具降级为 function 后必须在回程还原为 `custom_tool_call`; namespace 子工具使用稳定摊平名并在回程还原 namespace; `tool_search` 使用同名代理 function 并还原为 `tool_search_call(execution=client)`。工具名撞名或 tool_choice 指向被丢弃/不存在工具时必须拒绝或删除, 不能把无效选择发给 Chat 上游。
- v0.1.153 起 Codex 还可能把客户端工具放在 Responses input 的 `{"type":"additional_tools","tools":[...]}` item 中。`EffectiveResponsesTools` 必须把它与顶层 `tools` 合并后交给本地 options adapter, custom/namespace/tool_search 的可逆映射和 tool choice 校验对两种来源一视同仁。
- native Responses namespace 在不支持原生 namespace 的账号/传输上使用 `namespace__tool` 稳定摊平, 并在 streaming、non-streaming、SSE→JSON 和 passthrough 回程恢复原始 namespace/tool 结构。OpenAI OAuth 非 compact HTTP 默认保留原生 namespace, 只有账号显式开启 `extra.openai_responses_flatten_namespaces` 才摊平；compact 始终清理, WS v2 原生转发始终保持原文。该处理发生在本地 options adapter 和账号 transport 决策之后, 不能破坏第三方 Responses→Chat 过滤或把摊平名泄漏给客户端。
- OpenAI API Key 的标准 HTTP Responses 请求在转发前会删除 input item 顶层残留的 `namespace`, 但保留 content 内部同名业务字段；续链 input 的 message/function-call item ID 只有符合官方前缀合同才保留, 非法客户端回放 ID 由 `sanitizeOpenAIResponsesInputItemIDs` 线性扫描删除。该清理不能扩大到 OAuth 非 compact HTTP、WS v2 或本地 compatible bridge。
- Responses -> Anthropic 流式桥对 `Read` 工具的 `function_call_arguments.delta` 要实时原样转成 `input_json_delta`, 不再等待 `.done` 才一次性发送。已收到 delta 时 `.done` 只关闭 block, 不再二次发送或 sanitize 完整参数; 仅非流式转换, 或流式完全没有 delta 而由 `.done` 携带完整参数时, 才调用 `sanitizeAnthropicToolUseInput`。Anthropic `stop_reason=max_tokens` 映射为 Responses `response.incomplete` + `max_output_tokens`, Responses incomplete 的 `content_filter` 映射为 Chat `finish_reason=content_filter`。
- Responses -> Anthropic fallback 在解析请求前先把 Codex `additional_tools` 提升到顶层并把 custom/namespace/tool_search 降级为无歧义 function tools, 流式与非流式回程再恢复原工具名和 namespace；namespace 名称同时在 arguments delta/done 事件恢复。`function_call_output.output` 可为字符串或 content-part 数组, 数组中的 text 与 data-URI image 分别转为 Anthropic text/image blocks；tool use/result 邻接和孤儿清理合同仍由 `normalizeAnthropicToolPairing` 保证。

OpenAI/Codex 兼容桥:

- `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go` 负责 Chat Completions 与 Responses 双向桥接; streaming bridge 会按 Responses 生命周期发出 `response.created`, `response.output_item.added`, `response.content_part.added`, `response.output_text.delta/done`, `response.output_item.done`, `response.completed`。
- Responses/Anthropic 双向转换必须保留 `cache_creation_input_tokens`; 流式路径既要在增量状态累积, 也要在最终 usage 输出中回填, 不能只修非流式 DTO。
- Chat -> Responses 流式 message item id 是动态生成的, 但同一条消息在 added/done/completed output 中必须保持一致; 测试不应断言固定 `item_msg_0`。
- Reasoning-only Chat stream 会先输出 reasoning item, 必要时合成可见 message 文本; tool call stream 必须补齐 `function_call_arguments.done` 和 `output_item.done`, 否则 Codex 客户端不会执行工具。
- OpenAI-compatible API key 走 Chat Completions -> Responses 上游时, `prompt_cache_key` 要写入 Responses body, 并用 API key ID + cache key 派生稳定 `session_id`; 修正模型名时必须先完成上游模型映射再注入缓存 key。
- Codex OAuth path(`store=false`) 的 reasoning item 不能整项丢弃: 需要保留 `encrypted_content`/`content`/`summary` 等跨轮上下文字段, 但必须剥离 `rs_*` id 防止上游按旧 id 查找 404; 缺失 `summary` 时补 `[]`。请求带 `reasoning` 时要确保 include 包含 `reasoning.encrypted_content`。
- Codex 模型归一化保留 `gpt-5.5` 和 `gpt-5.5-pro` 原名, 包括 `gpt5.5*`、`openai/gpt5.5*` 和 `-high` 等 effort 后缀别名; 不应回退成旧 `gpt-5.4`/`gpt-5.3-codex`。
- `/v1/responses` 对 OpenAI-compatible API key 若账号不支持 Responses, 会 fallback 到 raw `/v1/chat/completions`; fallback 仍要输出 Responses SSE 给客户端并记录 Chat usage。
- `openai_gateway_cc_pipeline.go` 是 Chat Completions fallback 共享读写路径; 非流式 JSON 读取后必须同时补 `applyOpenAICompatibleChatUsageDetailsFromJSON` 和 `OpenAIUsage` cache 字段, 否则 Responses fallback 的 `usage.input_tokens_details.cached_tokens` 或计费中的 `cache_read_input_tokens` 会丢失。
- OpenAI WS 首包过大时可保持客户端 WebSocket, 改用 HTTP Responses 上游 bridge, 配置位于 `gateway.openai_ws.http_bridge_*`。
- OpenAI WS ingress、HTTP bridge 与 passthrough v2 每个 `response.create` turn 都重新解析客户端模型并执行当时的 channel mapping 与账号 mapping；usage 分别记录 turn requested/upstream/billing model, 回给客户端的事件恢复该 turn 的原始模型。后续 turn 切换到当前账号不支持且映射确实变化的模型时返回 policy-violation 并要求重连, 不能沿用首 turn 模型计费或静默绕过 whitelist。
- native OpenAI HTTP streaming Responses 可用 `gateway.openai_first_output_timeout_seconds` 启用首次语义输出 deadline, 默认 `0` 关闭, 非零合法范围 30-600 秒; `gateway.openai_high_effort_first_output_timeout_seconds` 默认 `0` 继承标准值, high/xhigh/max 的非零 override 合法范围 30-1800 秒。deadline 包含等待上游响应头, 不作用于 passthrough 或 WebSocket transport; 首次语义输出前单次 attempt 最多暂存 8 MiB, 超时或溢出时最多切换账号一次且不向客户端暴露不完整 SSE。原 attempt 可能已产生上游用量, 切号重放存在重复上游计费风险。
- `gateway.openai_ws.client_first_message_timeout_seconds` 默认 30 秒且必须为正数, 覆盖客户端首条 `response.create` 的完整读取与解压, 不是只限制首字节到达时间。
- OpenAI WS ingress 长连接与单 turn 并发槽分离: `max_ingress_connections_per_api_key` 使用 Redis 短租约限制每个 API Key 在多实例上的存活连接数, 默认 64, 0 关闭; lease TTL 60 秒、每 20 秒刷新, 丢失租约时连接 fail-close。`ingress_inter_turn_idle_timeout_seconds` 默认 300 秒, 只限制已完成 turn 之间的客户端空闲, 0 关闭。
- OpenAI WebSocket 传输层会把 Windows `WSAECONNRESET` / `WSAECONNABORTED` 等连接重置识别为可分类的网络错误; 不要把这类平台错误文本当作业务响应或未知失败。
- `/v1/responses/compact`、根级 `/responses/compact` 和 `/backend-api/codex/responses/compact` 会保留 compact 子路径; `gateway.openai_compact_model` 默认 `gpt-5.5`, 可在 compact endpoint 落后普通 Responses 时降级。账号级 compact model mapping 只影响 compact 请求, 不改普通 `/v1/responses`。body-signal 客户端请求 `stream=true` 时响应必须重新合成为 SSE; upstream SSE -> unary JSON 会保留 raw `output_item.done`, 等待期间可向下游发送不污染 failover/终态判定的 keepalive。
- Grok 账号与 OpenAI 兼容 API Key 的 Chat / Responses 文本请求按最终上游模型处理自动思考强度。只有两种请求会被改写为 `high`：显式 effort 为 `auto`，或没有任何 effort 字段且 WeKnora generic 的 `chat_template_kwargs.enable_thinking` 为 JSON `true`。其余请求逐字节不变，包括显式档位、关闭开关、顶层 `enable_thinking` 和 `reasoning.enabled`。模型须同时满足：标准版 `grok-4.N`（整数 N ≥ 7 且 ≠ 20，含 `-latest`）并已列入出站能力表 `grokSupportsReasoningEffort`，当前只有 4.7；新版本进入能力表后自动生效，本功能不改该表。转换时 Chat 写 `reasoning_effort`，Responses 写 `reasoning.effort`，只删除其余 effort 拼写和 `chat_template_kwargs.enable_thinking`。
- 仅绑定 `WithGrokAutoEffortPolicy` 后，推导出的 `high` 才会按客户端模型名匹配映射、上限和拒绝规则。普通 HTTP Responses 和 Chat 都绑定该策略，Composite 别名下与明确的 `high` 一样按客户端公开模型名匹配。Composite 池的 `applyCompositePoolReasoningEffortPolicyForSelectedAccount` 没有这一步，不能假定派生档位一定受限。用量分别记录请求意图 `auto` 和最终出站强度。原生 Grok 分组没有该策略。实现位于 `backend/internal/service/openai_gateway_grok_effort.go`，回归用例见同目录 `openai_gateway_grok_effort_test.go`。
- Grok 没有原生 `/responses/compact`; Grok 分组把 compact 请求转换为一次普通非流式 Responses 摘要 turn, 要求返回 `reasoning.encrypted_content`, 再映射成 OpenAI `compaction` item。后续 turn 会把该 item 还原为 Grok reasoning 与带 `<conversation_summary>` 的上下文；compact 路径不派生 prompt cache identity。
- OpenAI 上游传输层错误(连接/代理等持久网络故障)由 `backend/internal/service/openai_upstream_transport_error.go` 的 `handleOpenAIUpstreamTransportError` 统一处理: 在 Responses fallback 与 raw/passthrough 路径触发 failover 换账号, 持久故障会临时摘除该账号(temp unscheduled), 不污染上游 SLA。native Responses、raw/compatible pipeline、passthrough 和 Grok producer 都要把上游 response headers 留在内部 failover error, 但账号耗尽时只允许向客户端恢复安全的 `Retry-After`: 数字必须为 1-604800 秒, HTTP 日期必须晚于当前且不超过 7 天; CR/LF、超长或超界值一律丢弃, 其他上游 header 不恢复。
- OpenAI Responses SSE 经代理发生非 context-cancel/deadline 的中途断流时, `openai_proxy_stream_circuit.go` 按 proxy ID 在进程内计数；默认 60 秒内 2 次触发隔离 10 分钟, 成功流会清除该代理观察。被隔离代理在账号调度时跳过；状态有界为 4096 项、重启清空, 只隔离代理而不持久修改账号。
- 网关转发函数如果已经向客户端写入完整上游错误响应, 必须调用/依赖 `MarkResponseCommitted` 与 `gatewayForwardErrorAlreadyCommunicated` 防止 handler 再追加通用 SSE 错误帧; 仅 ping 或流式中途错误仍需协议级失败帧。
- OpenAI/Grok/Messages 流里的 `response.failed` 要复用 error passthrough 与 failover 规则, 不能硬编码为 502; 已向客户端写入的 in-band SSE 错误同时要落 ops error context, 避免 200 HTTP 流内失败从错误看板消失。
- OpenAI/ChatGPT/Codex 账号配额查询与重置由 `backend/internal/service/openai_quota_service.go` 提供(上游 v0.1.137): 调 `chatgpt.com/backend-api/wham/usage` 读 rate-limit 窗口、`/wham/rate-limit-reset-credits/consume` 重置 credits; 管理端入口 `GET /api/v1/admin/openai/accounts/:id/quota` 与 `POST .../reset-quota`。上游对未用窗口返回显式 `null`, 消费方按 nil 指针视作"无数据"。
- OpenAI Codex PAT 账号由 `backend/internal/service/openai_codex_pat_service.go` 校验 `at-*` token, 使用官方 whoami endpoint 读取 email/account/user/plan/FedRAMP 字段。PAT 账号会清理 OAuth-only credential 字段, refresh 时不走 OAuth refresh token。
- OpenAI 图片生成 Responses 路径会识别 `response.incomplete`: `content_filter`/moderation 视为 400 非重试, 其他 incomplete 视为 502 可 failover。若上游 `response.completed` 但无图片输出, 会记录 ops 诊断摘要并返回 `UpstreamFailoverError{RetryableOnSameAccount:true}`, 先同账号快速重试, 再按 handler 上限换账号。`/v1/responses` 文本请求若未产生图片输出, 不应误触发图片计费。
- OpenAI 非流式图片 JSON 可用 `gateway.image_nonstream_keepalive_interval` 定期发送空白心跳, 默认 0 关闭; 首个心跳会提交 HTTP 200, 因此后续上游错误只能走已提交响应的协议处理。图片 output item 已有 `result` 但 status 仍为 `generating/in_progress` 时, streaming 与 SSE→JSON 终态统一修正为 `completed`。
- OpenAI API Key 生图的流式和非流式转发统一使用 `detachUpstreamContext`: 客户端断连后不取消已发往上游的出图, 确保真实 `ImageCount` 仍能进入结算。该 helper 基于 `context.WithoutCancel` 且自身无 deadline, 必须保留 HTTP upstream 的 `ResponseHeaderTimeout` 等传输层上限。
- `GeminiMessagesCompatService` 的生图计数从解包后 `candidates[].content.parts[].inlineData|inline_data` 读取, 只计算图片 MIME 且 data 非空的 part。可观测时优先真实张数, 不可观测才回退请求/映射后模型启发式; 流式每个 payload 取最大图数而非累加, 避免累积式 SSE 重复计费。每次 Forward/failover 必须重置计数器, 不让失败账号的图片污染成功账号账单。Antigravity 的 `antigravity_gateway_gemini.go` 尚未接入该观察器, 仍仅以 `isImageGenerationModel(mappedModel)` 启发式判断并固定记 1 张, 不具备按响应实际张数计费能力。
- OpenAI context-window 类上游错误不能触发账号 runtime block, 避免模型上下文长度问题被误判为账号故障切号。
- OpenAI Fast/Flex policy 的规则支持 `user_ids` 范围。API Key 认证完成后 user ID 必须进入 gateway context, policy 才能只对选中用户执行 `pass/filter/block/force_priority`; 未选用户继续走 fallback/default 规则。设置持久化仍使用 `openai_fast_policy_settings`。
- OpenAI OAuth 上游请求可生成 `x-codex-routing-hint`: model 取最终上游 body, `service_tier=fast` 映射 `priority`, `flex` 保持 `flex`, default/auto/scale/未知 tier 只发 model。API Key 路径必须删除调用者伪造的任意大小写同名 header。WS pool 将 hint 用于普通拨号软亲和; 强制 continuation 时即使 hint 改变也要复用原连接, 不得把 hint 升级为 continuation 兼容键。

上游响应模型观测:

- `backend/internal/service/upstream_response_model.go` 在客户端模型回写或协议转换之前, 从成功上游的 OpenAI、Anthropic、Gemini/Antigravity 响应中提取声明模型。终态事件声明覆盖早期声明; 多个不同声明只记 `upstream_response_model_conflict` 审计, 不改变转发或计费。不可信模型名会 trim 并截断到 200 个 rune; 热路径先用 gjson 检测候选路径, 只在候选存在时验证整包 JSON。
- 每次 failover/转发 attempt 都重建 observer, 最终只持久化成功 attempt。`usage_logs.upstream_model_mismatch` 是三态: 未观测到模型为 `NULL`, 与实际发往上游的映射后模型大小写不敏感相等为 `false`, 不等为 `true`。不得用客户原始 requested model 替代映射后 sent model 比较。
- `/api/v1/admin/usage`、`/api/v1/admin/usage/stats` 和 dashboard trend/models/groups/snapshot 支持 `upstream_model_mismatch=true|false`; 非布尔值返回 400。SQL 必须使用 `IS TRUE` / `IS FALSE`, 所以 `false` 明确不包含未观测的 `NULL`。

Grok/xAI 兼容:

- Grok OAuth 管理路由在 `backend/internal/server/routes/admin.go` 的 `registerGrokOAuthRoutes`: `/api/v1/admin/grok/oauth/auth-url`, `/exchange-code`, `/refresh-token`, `/accounts/:id/refresh`, `/accounts/:id/quota`, `/accounts/:id/reset-quota`, `/runtime-sanity`。
- `POST /api/v1/admin/grok/oauth/reconcile` 默认 dry-run, 通过 `after_id` 游标扫描 Grok OAuth 缺失 refresh/access token、缺失或非法 expiry 及临期凭据; 只有显式 `apply=true,dry_run=false` 才执行 refresh/block。后台 token refresh 与 reconcile 共用 Grok provider 的进程内并发和 QPS gate, 防止两种入口叠加上游压力; 两条路径各自按 `provider_failure_threshold` 在当前周期隔离该 provider。
- OAuth/token/账号创建由 `backend/internal/service/grok_oauth_service.go`, `grok_token_provider.go`, `grok_token_refresher.go`, `backend/internal/repository/grok_oauth_client.go` 提供; token cache key 独立为 `GrokTokenCacheKey`。
- OpenAI-compatible 转发入口在 `backend/internal/service/openai_gateway_grok.go`: `forwardGrokResponses` 支持 OAuth/API Key 账号, 按账号模型映射替换 `model`, 删除 xAI 不支持的 `prompt_cache_retention` / `safety_identifier` / `external_web_access`, 过滤不支持的 `tools` 和失配 `tool_choice`, 发送到 `account.GetGrokBaseURL()` 下的 Responses endpoint。
- Grok Responses 会把 Codex client-side `custom`、`namespace`、`tool_search` 工具可逆适配为 xAI 接受的 function tool, 并在 streaming、non-streaming 与 SSE-to-JSON 回程恢复原协议事件；撞名或无效 `tool_choice` 继续由共享 `apicompat.ResponsesClientToolMapping` 拒绝。输入中的 `additional_tools` 与顶层 `tools` 使用同一映射合同。
- `Account.GetGrokBaseURL` 对 OAuth 空值或官方 `api.x.ai[/v1]` 旧值回落 `xai.DefaultCLIBaseURL`; 显式自定义 URL 只有通过 `xai.ValidateTrustedBaseURL` 才使用, 否则回落 CLI proxy。API Key 空值使用 `xai.DefaultBaseURL`; URL 校验规则或 `XAI_ALLOW_UNSAFE_URL_OVERRIDES` 变化必须同步 SSRF/信任边界测试。
- Grok Free OAuth cacheable Chat 请求会按稳定会话前缀派生 prompt cache identity, 转为 Responses 上游后再桥回 Chat; raw Chat 路径必须删除 Responses-only `prompt_cache_key`。quota headers 由账号级 snapshot 更新, exhausted 状态可在后续健康额度响应中恢复, 不能永久停留在 rate limited。
- 已确认的 Grok Free OAuth 账号对纯客户端 function tools 默认启用 cache-capable mixed-tools 路由, 账号 `extra.grok_client_tool_cache_enabled` 可显式关闭；请求头 `X-Sub2API-Grok-Client-Tool-Cache` 可逐请求开关且只在本地消费。付费、API Key、未知账号和非法非布尔配置保持 fail-closed, 不能因工具名碰巧叫 `web_search` / `x_search` 就自动进入缓存路由。
- Grok quota 由 `backend/internal/pkg/xai/quota.go` 解析 xAI rate-limit 和 entitlement headers, 快照写入账号 `extra`。管理端主动探测在 `backend/internal/service/grok_quota_service.go`, 使用最小 Responses 请求读取 headers; reset 当前返回不支持。账号连通性测试由 `AccountTestService.testGrokAccountConnection` 直连 xAI Responses API, 并同步 quota header 快照。
- Grok 上游错误由 `handleGrokAccountUpstreamError` 按响应正文优先分类；普通非 pool 账号的兜底冷却为 401 约 10 分钟、未识别的 403 约 30 分钟、429 优先按 `Retry-After`、5xx 约 2 分钟。`isGrokContentPolicyRejection` 已识别的内容拒绝不冷却、不切号；管理员匹配的 403 临时摘除规则优先于默认 30 分钟。已知缺口：`permission-denied` + `I'm sorry, I can't help with that request.` 不命中当前窄匹配，会落入账号权限异常冷却并切号；同一请求可耗尽整个分组，随后请求以 routing 503 / `pool=0` 失败。排障需联查首条 403 的 `upstream_errors`、账号分组、后续选号日志和 `recover-state` 审计，不能把这些本地 503 当成上游 503，也不能仅凭该拒绝文案断定具体内容触发原因。
- Grok group 现在可走 `/v1/messages`, `/v1/messages/count_tokens`（含根级别名）本地估算、`/v1/chat/completions`, 根级 `/chat/completions`、images/videos media 路由与 Responses WebSocket/HTTP/compact 兼容入口；本地 count-tokens 不触发上游账号错误状态。
- Grok audio/voice 路由同时提供 `/v1/tts`、`/v1/stt`、`/v1/custom-voices` CRUD/音频子资源、`/v1/realtime` WebSocket 及全部根级别名; 只允许 Grok group, HTTP 回应保留 JSON/音频原始格式。TTS 按百万输入字符、STT 按小时、Realtime 按分钟写 `AudioUsage`; custom voice 管理本身不生成该用量单位。币值事件使用服务端唯一 request ID, 不能因客户端重用 ID 被 usage dedup 误合并。
- Grok video 支持 `/videos`、generations/edits/extensions/status/content 的 `/v1` 与根级路由; 按模型族→分辨率的 `video_model_prices` 优先计价, 再回退 legacy `video_price_480p|720p|1080p` 和代码默认价。`POST /v1/web_search` 与根级别名使用 Grok native Responses `web_search` tool, 经内容审核、账号并发槽和最多 4 次账号尝试; 返回结果 URL 必须出现在上游 source 列表, 每次成功调用记一次 search usage。
- `/v1` Grok media/voice/realtime/web_search 路由继承 group 级的 `RequestArchive` 和 `RequestIntercept`; 每一条根级别名必须显式按 `RequestArchive` 后 `RequestIntercept` 的顺序挂载, 不能因 Gin group 不同而旁路本地审计/拦截。
- `gateway.grok.password_auth_enabled` 默认 false; `/api/v1/admin/grok/oauth/capabilities` 是前端展示邮箱密码入口的权威能力源。密码只用于 password→临时 SSO→Build OAuth 转换, 不持久化到账号; 开启后依赖 YesCaptcha, 缺 key 返回 `GROK_OAUTH_CAPTCHA_KEY_REQUIRED`。
- Grok OAuth 授权会话由 `internal/pkg/xai.SessionStore` 管理, Redis key 前缀 `oauth:session:xai`, TTL 30 分钟。Exchange 先校验 code/state/redirect/proxy/client 能力, 再通过 Redis `TryConsume` 原子单次消费; Redis 写失败时只对该次 session 使用本进程 fallback, remote miss 不得回生旧的 local session。
- Grok 全局映射 settings 默认 `grok_default_text_model=grok-4.5`、`grok_cross_client_model_map_enabled=true`、`grok_default_base_url_mode=cli`。管理 settings 的 GET DTO、前端 form 和 PUT payload 必须三端同步; PUT 的可选指针字段省略时保留旧值, 不得把后端读到的 true 因前端本地 false 初值静默覆盖。
- 旧 Grok group 会由 migration `158_enable_grok_media_generation_groups.sql` 回填 `allow_image_generation=true`, 因为 Grok media 路由复用图片生成能力 gate。
- `PlatformGrok` 已加入 `domain/constants.go`, `service/domain_constants.go`, scheduler snapshot 平台列表、token cache invalidator 和 user platform quota 允许列表。新增平台相关能力时要同步这些集中列表。
- 模型不可用诊断由 `gateway_model_availability.go` 和 `openai_gateway_model_availability.go` 提供; no-account 错误路径会区分"池中无支持该模型账号"并返回 404 `model_not_found`, 避免误报 503。

内容审核运行态:

- `risk_control_enabled`、`content_moderation_config` 和 `prompt_risk_config` 合并读取为同一个 stale-while-refresh runtime snapshot。snapshot 过期时热路径继续使用旧值并异步刷新, 避免每个网关请求查询 settings; 管理端通用 settings 成功保存 `risk_control_enabled` 后通过 SettingService callback 立即原子替换已有 snapshot 的总开关, 开启/关闭都不等待 TTL。
- `content_moderation_config.blocked_keywords` 在 snapshot 构建时预编译 matcher; 保存内容审核配置或 Prompt Risk 配置后会立即原子替换对应 snapshot 部分, 无需等待 TTL。
- 后台刷新失败时保留最后一个有效 snapshot, 并按 runtime TTL 退避后再尝试, 不能因 settings 短暂故障清空审核策略或阻塞请求热路径。
- Prompt Audit `ConfigManager` 独立保存最近一次可解码的 blocking intent。启动或 reload 失败只有在全局 risk control、audit enabled 和 blocking enabled 同时表明阻断意图时才强制 `ModeBlocking` fail-closed；未识别到阻断意图时不得仅因配置不可信把默认关闭/async 模式升级成全站 503, 成功保存 disabled 配置会清除 degraded 状态。
- Prompt Audit 管理端 `GET config` 只有在 `ConfigManager` 已成功加载 snapshot 时才返回配置；持久 setting 缺失会成功加载 version 1 的默认关闭配置, 但已有持久配置激活失败且没有可信 snapshot 时返回 `prompt_audit_config_unavailable`，不能伪装成默认关闭。后续 reload 失败会继续返回最后一次可信 snapshot。

OpenAI 账号调度:

- `gateway.openai_ws.scheduler_score_weights.reset` 是高级调度得分因子, 默认 `0` 关闭; 大于 0 时, 拥有未来 `SessionWindowEnd` 且剩余重置时间更短的账号得分更高。
- `gateway.openai_ws.scheduler_score_weights.quota_headroom` 默认 `0` 关闭；`openai_account_scheduler.go#openAIQuotaHeadroomFactor` 使用规范化的 7d 剩余比例（规范字段优先，历史 primary/secondary 按窗口长度归类），5h 信号存在且低于阈值时才额外折减；快照缺失、过期或周窗口已重置时用中性分。该项衡量相对剩余比例，不是不同套餐账号的绝对容量。候选打分将 Priority、Load、Queue、ErrorRate、TTFT、Reset、QuotaHeadroom 等加权相加，再做 TopK 与加权选择，不保证严格优先级分层或永远选余量最大；非加权粘性/不可迁移 continuation 可能提前选定账号。不得把调高此权重写成“不影响原优先级”。
- `gateway.scheduling.prefer_soonest_reset` 默认 `false`; 开启后负载感知选择会先过滤出会话窗口最早重置的账号, 用于 use-it-or-lose-it 策略。没有活跃窗口时返回原候选集合, 不改变旧行为。
- OpenAI Spark 影子账号使用 `parent_account_id + quota_dimension=spark`: 影子不持 OAuth 凭据, 运行时通过母账号 token 发起上游请求, 但独立读取 `codex_bengalfox`/spark 配额窗口。母账号 global 429 或过载不能连坐 spark 影子; 母账号凭据过期、临时摘除或非 OAuth 才会阻断影子调度。spark 模型当前只允许 `gpt-5.3-codex-spark` base, 默认 model_mapping 为恒等映射。

网关链路常见中间件:

- `RequestBodyLimit`
- `ClientRequestID`
- `OpsErrorLoggerMiddleware`
- `InboundEndpointMiddleware`
- `APIKeyAuth`
- `RequireGroupAssignment`
- `RequestArchive`
- `RequestIntercept`

`RequestArchive`(`backend/internal/server/middleware/request_archive.go`)把网关请求体和响应元信息写入本地 JSONL, 仅用于短期排障:

- 默认关闭: `gateway.request_archive.enabled=false`, `capture_response=false`(与 `backend/internal/config/config.go` 默认一致)。
- 开启后位于请求热路径, 会 `io.ReadAll` 完整请求体; `capture_response=true` 时只记录响应大小、hash、流式标记和 token `usage`, 不保存响应正文, 以降低归档体积。
- 响应 usage 支持从非流式 JSON 的 `usage` / `response.usage` / `usageMetadata`(Gemini)/ `interaction.usage`(Gemini Interactions SSE)/ `message.usage`(Anthropic `message_start` 兜底)读取, 也会从 SSE `data:` JSON 事件中提取最后一次非空 usage(含无尾换行的终止事件兜底; 单行超 256KB 被裁剪后碎片行降级 fragment 提取); 非流式只保留 256KB 尾部窗口, 提取在请求结束后执行一次。
- 写入为异步有界队列(`gateway.request_archive.queue_size`, 默认 1024): 热路径只入队, 后台单 goroutine 持有当日文件句柄并按日期轮转, 队列满时丢弃记录不阻塞请求。
- 管理后台 `/admin/settings` 的 Gateway 标签页可热切换 `enabled`、`capture_response` 和归档目录 `dir`(后端接口 `GET/PUT /api/v1/admin/settings/request-archive`)。自定义 dir 必须为绝对路径, 保存时校验磁盘存在/目录可创建/可写(`internal/service/request_archive_dir.go`), 响应附带磁盘容量(`internal/pkg/diskspace`); 写入端经 `writer.SetDir` 在下一条记录生效, token_analysis 索引器同源跟随; 历史文件不自动迁移。请求体截断上限 `max_request_body_bytes` 同样可在该设置页热改(MB 输入框; 代码默认 16MB, 持久化 0/等于默认=未自定义回退 config, 合法范围 64KB~512MB, 中间件每请求读运行态缓存即时生效); 响应截断上限 `max_response_body_bytes` 和 `queue_size` 仍由实际加载的 `config.yaml` 控制, 修改后需重启。
- Token Analysis 索引(`internal/service/token_analysis_indexer.go`)读取归档 request 行时会做项目归因(`internal/service/project_attribution.go`): 从 Claude Code system prompt / Codex `<cwd>` / Copilot 附件路径提取工作目录与项目名, 写入 `token_analysis_request_summaries.client_workdir/client_project/client_branch/attribution_source`; 已知仓库根持久化在 `token_analysis_project_roots`, 供 Copilot 路径前缀匹配跨天累积。聚合接口 `GET /api/v1/admin/token-analysis/projects` 按"项目 × 成员"汇总 token 消耗, 未归因请求显式归入 `unattributed`。设计与实测命中率见 `docs/features/token-analysis-project-attribution-design-cn.md`。
- 项目归因能力边界（2026-11-03 核对线上同版源码）：Codex/通用分支仅搜原始 body 前 300 KiB，Claude 完整 JSON 仅搜顶层 system；Copilot 尚无 `tagged_files` 专用解析，普通 POSIX 附件路径可能遗漏。项目名直接取 cwd basename，不能据命中率证明业务项目归一化正确。11-02 全部 2,690 条未归因请求的只读线索清单见 `docs/features/token-analysis-project-attribution-design-cn.md` §8（采集结论已并入）；Go `pkg/mod`、工具示例、正文提及、历史工作区不能直接当主项目。该采集不代表规则已实现或生产已回填。
- 项目分类口径（2026-11-03 用户说明，尚未实现）：后端截止 `服务/项目`，如 `micro-manager/activity-server`；明确项目根统一归 `WelcomeScreen`、`compass`、`xyai` 等，O19/worktree 别名归 `client-web-page`；`orig-web/xx` 取仓库名 xx 后应用已确认别名，不普遍删除 `orig.`。其他有效文件/目录保留完整路径并备注“文件”。规则、例子、同类推广与多线索选择建议唯一正文：`docs/features/token-analysis-project-attribution-design-cn.md` §7（分类规则已并入）；未实施 schema/UI/提取器或历史回填。
- 索引时还会留存用户净输入全文(最后一条含用户本人文本的用户消息: `tokenAnalysisUserInputText` 跳过 tool_result/functionResponse、assistant/agent 文本和文本开头完整闭合的 `<environment_context>`/`<in-app-browser-context …>`/`<system-reminder>`(剥离后去掉 Codex app 的 `## My request:` 标题; 正文中引用、未闭合或在正文之后的包装保留), 同一 agent 轮次的工具续执行请求共享发起该轮的输入; 预览同源; `UserChars` 只计用户角色的非工具文本(含注入包装), 工具输出(Responses `*_call_output`/`tool_search_output`、Anthropic `tool_result`、Gemini `functionResponse`、chat `tool`/`function` 角色)统一计入 `tool_message_count`/`tool_output_bytes`/`max_tool_output_bytes`(字节为输出值 JSON 编码长度, 判定与来源分类共用 `tokenAnalysisIsToolOutputItemType`/`tokenAnalysisIsToolResultBlock`); 该口径修正会改变旧风险分(已接受, 见风险分类设计 4.1); 脱敏保留排版, `token_analysis.input_store_max_chars` 截断, 默认 8000, 0=关闭)到 `token_analysis_user_inputs`(键 `archive_id`, 含 `content_sha256` 去重哈希与 `quality_*` 占位字段, `quality_*` 只在 `content_sha256` 不变时随重建索引保留、内容变化即清空；完整解析且确认无用户正文时删除旧净输入，采集关闭/截断/降级不删); 全文经 `GET /api/v1/admin/token-analysis/requests/input?archive_id=` 懒加载, 列表 LEFT JOIN 只带 `has_input/quality_score`。原始 JSONL 按保留期删除后输入分析仍可回溯。注意与在线采集的 `user_prompt_events`(prompt metrics)并存, 见 `docs/features/token-analysis-user-input-store-design-cn.md`。
- 索引触发: 服务启动即跑自动索引循环(`token_analysis_auto_index.go`, 间隔 `token_analysis.auto_index_interval_seconds` 默认 300 秒, 0=仅手动), 每轮对 [昨天, 今天] 增量索引(offset 续读, 跨天补拽昨日文件尾部); 与页面「索引当前范围」(`POST /api/v1/admin/token-analysis/index`)共用 running 互斥, 撞车时自动轮静默跳过, 手动触发保留用于补历史日期。手动触发为异步语义: handler 同步校验日期与互斥(非法范围 400 `TOKEN_ANALYSIS_INDEX_INVALID_RANGE`, 撞车 409 `TOKEN_ANALYSIS_INDEX_RUNNING`)后返回 202, 索引在服务生命周期 goroutine 内执行(`lifecycleCtx` + 共享 WaitGroup, 优雅停机时取消并等待); 前端每 3 秒轮询 `GET .../index/status` 至 `running=false` 后刷新页面。状态接口的 `running` 仅来自服务内存标志, 不再按 `started_at` 非空且 `finished_at` 为空推断(历史中断轮次会让该启发式永远为真, 轮询永不终止)。
- 请求来源 v2：`token_analysis_origin.go` 按客户端用途白名单和末有效事件分类，只写 `summary_json.request_origin={kind,reason,confidence,version:2}`；前端兼容 v1/v2。普通用户输入为 human/medium，明确机器事件为 ai/high，恢复摘要为 compaction_resume/medium；截断、旧行、未知结构和 count_tokens 不强制二分。纯注入包装可跳过，工具图片前驱同样适用；真实正文/通知仍阻断。预览和重复数不作为来源依据。完整规则及已接受风险见 `docs/features/token-analysis-request-origin-design-cn.md`。
- 来源证据边界：10-26 09:00 至 10-27 09:00 的 v1 审计检出人工标签内 478/3,591 条机器形态（13.31% 为保守检出比例，不是真实误判率）；AI 抽查 470 未见可确认反例，不代表全量为零。压缩补证仅为单日固定快照，manual 未覆盖、同块追加问题不可区分；无状态恢复规则是已接受取舍。报告见 `docs/features/token-analysis-request-origin-design-cn.md` §7（审计已并入），结构证据入口统一列在来源设计。
- 来源 v2 审核状态（2026-10-28）：已实现、独立复审通过，未部署/重索引。F1 概览邮箱遗漏、F2 项目键碰撞、F3 工具图片前驱遗漏均关闭；原用例不变，Go 140 项、PG18.3 集成 60 项、前端 50 项通过。结论见 `docs/features/token-analysis-request-origin-design-cn.md` §9、§11（复审已并入），证据见 `docs/features/token-analysis-request-origin-design-cn.md` §6.6（证据已并入）。hertz 标记、原文保留/回填、新窗口验收、生产性能与浏览器验收仍待完成。
- 人工计数：概览与用户/项目排行共用 `tokenAnalysisHumanInputSQL`，仅在当前全部筛选集合内按 Key/指纹版本/fp_state/prefix_end_hash 分区取 LAG，15 分钟内连续归并，计入链首桶；无有效指纹或 NULL Key 逐条计。概览含未关联，邮箱同时应用于风险/人工次数及计费分母；项目按原始 client_project 关联。只改变 human_input_count 估算，Token/费用/request_count 仍按请求。依赖已有 migration 251/252；历史须原文受控重索引，增量按钮不会回填。
- 请求来源/净输入实现审核（2026-10-24）的两项历史回填缺口已修复并独立复核：明确空输入按上述保护条件清除旧 user_inputs，同哈希保留评分、换哈希清空评分；相关单测及独立 PostgreSQL 18 空库集成测试通过。已随 main `98151012b` 于 2026-10-24 部署，受控历史重索引尚未执行；复现、验证与边界见 `docs/features/token-analysis-request-origin-design-cn.md` §9（审核已并入）。
- 计费关联（`token_analysis_usage_link.go` + 仓储 `FindUsageLink`/`SetUsageLink`，设计与存量恢复见 `docs/features/token-analysis-usage-link-design-cn.md`）：归档 request/response 行带 `client_request_id`（`ClientRequestID` 中间件先于归档执行，与 `usage_logs.request_id` 的 `client:` 键同源），response 行另记上游 `response_id`（WS 上游以它计费）；migration 247 加摘要列（含复核版本 `usage_link_version`/`usage_link_checked_version` 与 `usage_link_retry_until`）与 `token_analysis_pending_responses`，248（notx）给两个关联键与待复核行建部分索引。请求行入库不找账单，response 行写回完成事实（请求行未入库时暂存，关联前合并；完成事实变化或账单被夺回时版本加一，两版本不等的行下一轮不受日期范围限制地重关联/重算风险；结果只能确认查找前读到的版本；带关联键的成功请求查不到账单时 48 小时内持续重试，期满确认未关联）；每轮索引在文件扫描后做库内关联轮次（不重读 JSONL）：精确键优先并可夺回弱关联（原占用行置 `released` 后重关联/解除）；失败请求、已确认的时序关联行、带 response.id 或未完成的新请求只认精确证据（完成事实变化后的时序行按新事实完整复核）；时序兜底只用于存量行和无 response.id 的已完成新请求，须账单合理、未被占用、非附加计费、非他行精确账单且归属唯一（有其他未确认请求也能解释时保持未关联，不猜测）；认领在事务内按账单取 `pg_advisory_xact_lock`，所有写入按查找前读到的关联状态与复核版本条件更新（陈旧结果不覆盖较新关联、不吞掉新复核）。`usage_match_window_seconds` 现为兜底余量而非“开始时间 ±窗口”。列表返回 `usage_link_status`（linked/unlinked/failed/not_billable）与 `usage_match_method`，未关联行的 0 Token/费用只是占位；请求明细服务端强制含未关联行（`include_unmatched` 只影响用户/项目排行）。缺陷证据见 `docs/features/token-analysis-usage-link-design-cn.md` §1–§2（缺陷调查已并入）；2026-10-25 第四次独立复核通过：上轮 3 个原始失败场景及正式 PG 专项 17 项均通过，本轮未发现新的实质遗漏；证据与重试边界见 `docs/features/token-analysis-usage-link-design-cn.md` §10、§12（复核已并入）。2026-10-25 已随 main `777960134` 源码部署至 118，应用健康检查与新版页面资源校验通过，仅重启 sub2api；未手工 SQL、未执行受控历史回填；同日新测试首发请求已在线验证“人工”、正文包装清理及开关两态可见，当时计费仍待自动关联、原历史样本恢复未验收；最新只读结果见上述 2026-10-27 审计。部署记录见 `docs/features/token-analysis-usage-link-design-cn.md` §9。
- JSONL 生命周期: `GET /api/v1/admin/token-analysis/archive-files`(`token_analysis_archive_files.go`)列出当前归档目录文件并按索引水位打标签 — 今日写入中 / 待索引 / 可删除(水位追平且无失败行)/ 有失败行(谨慎)/ 已压缩(.gz 不参与索引); 页面 Token 分析「归档文件」卡片展示, 删除本身由运维在服务器手动执行(索引器对已删文件静默跳过)。失败行语义: 仅统计 `body_truncated=false` 却解析失败的真异常行; 归档端按 `max_request_body_bytes` 截断导致 body JSON 不完整的行降级为仅元数据入库(`summary_json` 标记 `degraded=body_truncated`, model/body_size/截断标记保留, 计入 processed 不计 failed)。multipart 归档体(`/v1/images/edits` 图改图等, body 以 `--boundary` 开头, 按 JSON 解析必报 `invalid character '-' in numeric literal`)由 `SummarizeTokenAnalysisMultipartRequest`(`token_analysis_summary.go`)按 form 字段解析出 prompt/model/n/size 与输入图数, 产出 image 形态摘要(`summary_json` 标记 `multipart=true`/`source_image_count`); boundary 优先取归档行 `headers.content_type`, 缺失时从 body 首行兜底; 因前端把文本域排在图片分片之前, 截断的 multipart 行同样能解出 prompt(优先于 body_truncated 降级); 是 multipart 但完全解不出时降级 `degraded=multipart_body`, 一律不计失败行。`token_analysis_index_state.last_error` 只被非空错误覆盖(COALESCE+NULLIF 粘性保留), 成功轮次不再清掉历史错误。失败行 offset 仍会前移不重试, 需重灌时删除对应 `token_analysis_index_state` 行后重新索引(`UpsertRequestSummary` 按 archive_id 幂等)。
- NUL 清洗: 归档 JSON 字符串里合法的 `\u0000` 转义解码后是真实 0x00 字节, Postgres text/jsonb 列拒收(`pq: invalid byte sequence for encoding "UTF8": 0x00`)。所有 body 衍生文本入库前必须过 `sanitizeTokenAnalysisText`(`token_analysis_summary.go`, 剥 NUL + 兜底替换非法 UTF-8): 已接入净输入留存(`RedactTokenAnalysisInputText`, 哈希对剥离后文本计算)、预览(`SanitizeTokenAnalysisPreview`)、`tokenAnalysisString`(model 等)、shape、endpoint、归档行 method/endpoint/path/model 字段、`last_error`(错误消息可内嵌归档原文); 项目归因侧含 NUL 的 cwd 直接拒绝(`validAttributionCwd`), branch 剥离后保留。典型来源是二进制内容被贴进对话; 修复前这类行在 user_inputs upsert 处失败且水位前移不重试(summary 已入库, 只丢净输入留存并污染 failed_rows), 重灌同样靠删水位重索引。(`tokenAnalysisIsCountTokensPath` 按原始 path 判断 -- endpoint 字段已被归一化折叠成 /v1/messages 看不出来), 否则它会与紧邻真实请求匹配到同一条 usage_logs, 概览/聚合把该条计费 token 累加两次; 入库 endpoint 还原为 `/v1/messages/count_tokens` 以便库内区分。历史误匹配行靠重置水位全量重索引原地修正(upsert 按 archive_id)。
- 概览口径: `GET /api/v1/admin/token-analysis/summary` 统计的是 `token_analysis_request_summaries`(已归档已索引的请求), 不是全量请求; service 层强制 include_unmatched(该参数只影响用户/项目排行; 请求明细同样强制包含), 未匹配数/未匹配率卡片才有意义。总 token/费用始终只含匹配上 usage_logs 的行(未匹配行贡献 0)。邮箱筛选同样作用于概览(v2 起)。响应附 `billed_requests`(同期 usage_logs 计费请求数, 只应用时间/用户/邮箱/密钥/账号/分组/模型过滤)与 `archive_coverage`(matched/billed), 页面以"已归档请求数/同期计费请求数/归档覆盖率"卡片呈现差距。
- 风险分类重设计已实施数据层与分类计算，读接口/新版页面尚未实施，唯一设计文档 `docs/features/token-analysis-risk-classification-design-cn.md`（2026-10-26 多轮审核结论已并入，第 13 节为不可改回的约束）：用成本观察与有证据的缓存复用机会取代固定风险分；金额首版仅 OpenAI 原生 Responses，且前缀/缓存资格/价格三证据同时成立。已核实的源码事实：网关会按账号作用域改写、在兼容桥删除或在 Grok 路径设置 `prompt_cache_key`，入口 body 相同不代表上游缓存键相同；OpenAI 入库 input 已扣除 cache_read 与 cache_creation（三个互斥桶）；OpenAI 发送模型口径为 `upstream_model` 否则 `usage_logs.model`（`upstreamSentModel(result.Model, result.UpstreamModel)`），`requested_model` 是映射前客户端名；`RecordResponse` 登记复核只增加 `usage_link_version` 不清旧 `usage_log_id`，有 usage 行不等于账单已确认。现有风险分合同保持。
- 风险分类设计已落地的数据层(分支 `feature/hy/10221_token_risk_classification`, 未上线): 摘要器工具输出口径修正(4.1); `tools_count` 统计顶层 `tools` 与 Responses `input` 中 `additional_tools` 条目里的叶子工具(namespace 递归), 因为 Codex 把工具定义放在 `additional_tools`、顶层常无 `tools`(2026-10-27 生产结构样本); 摘要行保存归档 `user_agent` 与 `client_family`/`client_family_version`(`token_analysis_client_family.go`, 内置有序规则可由 `token_analysis.client_family_rules` 整体替换, 版本为规则哈希, 规则变化后自动索引每轮按 id 游标补映射一批、扫完一遍隔 1 小时复查, 写回按读出的 UA 与版本快照条件提交, 版本 0 为列上线前的历史行等受控重索引); 转发侧记录(`token_analysis_forward_facts.go`: `OpenAIGatewayService.Forward` 入口每次尝试先清空并记入口缓存键, 只有 `Forward` 内两处原生构造调用点写入 `forward_path`/`cache_key_handling`/`upstream_cache_key_hash`/`usage_cache_source`, 发送时 `doOpenAIUpstreamReportingTransport` 若实际交给 OpenAI OAuth 插件则降级为 `openai_responses_plugin`(清空哈希与 usage 来源, 资格 unknown); 归档 response 行以 `token_analysis` 键写出, 索引器校验枚举与 32 位十六进制哈希后经 `RecordResponse`/暂存表合并入摘要)。`upstream_cache_key_hash` 是对最终 `prompt_cache_key` 与 `session_id`/`conversation_id` 头的 HMAC, 密钥见 security 页。前缀指纹与候选边(`token_analysis_fingerprint.go`、`token_analysis_candidates.go`): 请求体只用 `parseTokenAnalysisRequestBody`(UseNumber)解码一次, 摘要与指纹共用; 条目字段 Responses=`input`、Messages/Chat=`messages`, `h0` 排除生成参数/开关/元数据/`client_metadata`/`prompt_cache_key`; 持久化末端哈希、去尾 1 条哈希、关联链哈希与条目数, 索引时用内存链按同 Key 24 小时窗口查候选并以 `cand_input_version` 条件写边表 `token_analysis_prefix_edges`; 晚到父请求只标同版本且已有指纹的后续行, 父指纹变化经边表通知子请求, 自动索引每轮重新匹配最多 500 行(按 `source_line_start/length` 或行尾 `source_offset` 读回并校验)。分类(`token_analysis_classification.go` 纯函数分类器, `token_analysis_classification_job.go` 作业, 仓储 `token_analysis_classification_repo.go`): 冷暖按计费口径(small/hit/cold/no_usage/unsupported); hit/cold 行从前缀边逐层回溯找有资格父请求, 门槛顺序为账单确认→时序→模型/账号/续接→原生路径与最终缓存键→usage 来源→W(OpenAI 300 秒), 超出 W 的祖先不展开; 金额只对完整前缀、纯文本、子请求有缓存读且双方无缓存写入的行给出。分类输入变化(摘要 upsert、候选边提交、完成事实/暂存合并、SetUsageLink 含被夺回行、ClearUsageLinkPending)在源事务内经 `markTokenAnalysisClassificationDirty` 只给自身加 `cls_input_version` 并登记失效; 提交后由分类作业经 `propagateTokenAnalysisClassification` 沿前缀边通知子孙(D=64 层, 去重, 按 id 加锁); 作业每分钟取单实例锁(`ProvideTokenAnalysisService` 注入 `LeaderLockCache`/`*sql.DB`), 每批 2000 行最多 20 批, 结果按子请求 input/dep/cand_checked 与所选父请求 input 版本条件批量写回, 同时确认 input/dep 两对版本; 维护扫描分段登记规则版本过期与账单已删除的行。金额尚未经读接口发布(10.4 未实现)。
- 2026-10-26 数据层代码审核(`docs/features/token-analysis-risk-classification-design-cn.md` §17（审核已并入）)复现的 4 项已修正: 插件 transport 降级; `tool_search_output` 结果取 `tools`; 客户端族补映射改为游标分批 + 1 小时低频复查; 写回校验读出的 UA/规则版本快照。审核提供的临时复现中, F3 断言"新增旧版本行后立即处理"、F1 断言"插件路径记录为 nil", 与修正方案(到复查间隔后处理; 显式降级为 `openai_responses_plugin`)的选择不同, 正式测试覆盖修正后的行为。
- 风险分类分支针对 2026-10-27 严格审核(报告 `docs/features/token-analysis-risk-classification-design-cn.md` §17（审核已并入）)的 8 项及第二轮复核(`docs/features/token-analysis-risk-classification-design-cn.md` §17（复核已并入）)的 4 项已修正并有回归测试(`token_analysis_classification_concurrency_integration_test.go` 等), 未上线。合同: 资格要求最终请求体条目哈希 `upstream_items_hash` 等于入口 `items_end_hash` 且父子 `upstream_root_hash` 相同(Forward 会重排 compaction 触发器、剥离加密 reasoning, 原生路径不等于提示词未变), 哈希在归档读取记录时由 `tokenAnalysisUpstreamPromptHashes` 计算; 有 API Key 的摘要写入与候选查找+写边同取 `token_analysis_candidates:<api_key_id>` 事务咨询锁, 查找只在 `ReplacePrefixEdges` 的锁内进行(`TokenAnalysisPrefixEdgeWrite.Query/Select`), 每类候选最多取 K+1 行; 分类版本传播在源事务提交后进行: 源写入经 `markTokenAnalysisClassificationDirty` 只给自身加版本并登记到 `token_analysis_cls_invalidations`(seq 取全局序列, 第三轮复核 T1), 分类作业每轮先读取登记、沿边传播(`propagateTokenAnalysisClassification`)、按 seq 删除, 账单删除由摘要表触发器同样登记(第二轮复核 N3: 事务内查边看不到并发提交的新边); 最终提示词与缓存键证据取自构造器产出请求的 `GetBody`(N2); 缓存键按原值哈希(不 TrimSpace); 重读对正文重算 SHA-256 并要求重算指纹等于存储指纹; 图片计数只认图片字段/块类型并包含工具结果图片; 金额只在最后舍入一次; 归档行读回上限为 6×512 MiB+8 MiB。
- 风险分类第三轮复核（2026-10-27，`docs/features/token-analysis-risk-classification-design-cn.md` §17（复核已并入））的 T1 已修正：失效登记 `seq` 由 migration 258 改为每次登记取全局序列 `token_analysis_cls_invalidation_seq`（源写入与账单删除触发器同一合同），删除后重建不再复用旧值，旧消费者无法误删新通知；回归 `TestTokenAnalysisInvalidationSeqCannotReuseDeletedGeneration`。源提交到登记消费之间子孙可能仍显示对齐，旧结果在该窗口的可见性策略须在读接口上线前明确（`classified_through` 计入未处理登记）。
- 风险分类第四轮复核（2026-10-27，`docs/features/token-analysis-risk-classification-design-cn.md` §17（复核已并入））两项已修正：F1 分类版本拆为输入版本 `cls_input_version`(只随本行事实变化、总有失效登记、子请求比较它)与依赖版本 `cls_dep_version`(传播 `propagateTokenAnalysisClassification`、规则版本扫描、候选变化标记只改它), 过期或正常消费者都不会留下父版本失配, 回归 `TestTokenAnalysisStaleConsumerCannotStrandCleanChild`；F2 namespace 子工具按 apicompat `namespaceChildren` 口径(非空 `tools` 优先, 否则 `children`, 只对 namespace)计数, 顶层 `tools` 与 `additional_tools` 共用。
- 风险分类第五轮复核（2026-10-27，`docs/features/token-analysis-risk-classification-design-cn.md` §17（复核已并入））：第四轮 F1/F2 原独立复现及第三轮 ABA 重放通过；未发现新增 P1/P2。input/dep/cand_checked/父 input 四项 CAS 经独立正反验证均有效。正式 Lifecycle 的两条陈旧写回测试未填 ClsDepVersion，仍建议按完整快照隔离各项条件（P3，非业务缺陷）。专项 unit 180 项、仓储 52 项通过，0 跳过；当前结论限数据与计算阶段，读接口/生产/负载另行验收，未上线。
- 原文重读定位：`token_analysis_indexer.go` 持久化的 `source_offset` 是该 JSONL 行结束后的字节位置（与续读水位同口径），不是行首。按归档位置重新匹配父请求时，须正确定位上一行并校验 request 事件、archive_id 和实际 body 的哈希；只比较行内哈希字段与摘要哈希不能检测正文漂移。文件失效或无法验证时保守降级，不可直接 Seek 后把下一行当作本条。

- 索引错误诊断边界：`GetIndexStatus` 仅汇总最近更新的 50 个文件水位，不跟随页面日期过滤，也不等于当前目录文件集合；历史文件退出窗口会使失败合计下降，不代表错误已恢复。顶层 `last_error` 取其中首个非空历史错误，水位 `updated_at` 不是错误时间。`parse request body:` 表示 JSONL 内层 body 解析失败；未截断非法 JSON 跳过摘要且继续后续行，最新 `last_offset/last_archive_id` 会覆盖失败位置，不能用于定位该失败行。机制与合成复现见 `docs/features/token-analysis-design-cn.md` §12–§13（调查结论已并入）；2026-10-27 只读复核确认页面 8 行来自四个历史文件、全库累计 14 行、当前目录四文件均无失败，见 `docs/features/token-analysis-design-cn.md` §12–§13（调查结论已并入）。
- 持久化故障恢复缺口：`indexArchiveFile` 对数据库行写入错误同样推进 offset 并继续，且忽略水位写入错误；空间恢复后不会自动重放已经越过的失败行。`stash token analysis response` 指未找到请求摘要时向 `token_analysis_pending_responses` 暂存响应事实失败。普通增量索引不能修复这类历史缺口，须保留原始文件并受控重放。2026-11-02 生产只读定位见 `docs/features/token-analysis-design-cn.md` §12（调查结论已并入）；未实施修复。
- 归档短写恢复缺口：`middleware/request_archive.go#writeRecord` 部分写入失败后未修复尾部，writer 继续追加可将后续完整记录粘在截断 JSON 上。2026-11-02 经授权在生产旧文件中识别 5 处此类损坏，仅抢救完整后缀；补录 92 条摘要/净输入、86 条响应，剩余 5 条截断正文保留。源位置/哈希及全文件对账、私有前像和重跑预检见 `docs/features/token-analysis-design-cn.md` §13.2（补录验收已并入）。此次为一次性数据恢复，在线 writer/索引器未修复；长期重试、跨日任务、原子 checkpoint 与测试矩阵见 `docs/features/token-analysis-design-cn.md` §13–§14（恢复方案已并入）。

端点归一化集中在 `backend/internal/handler/endpoint.go`。当前会把根级 `/responses`、`/responses/*`、`/backend-api/codex/responses*` 归一到 `/v1/responses`, 并识别 `/v1/videos/generations` / `/v1/videos/*`。新增网关端点时要同步常量, `NormalizeInboundEndpoint`, `DeriveUpstreamEndpoint`, 路由注册和相关 OpenAI/Claude/Gemini/Grok 分流测试。

## 上游拆分约定

上游 v0.1.146 将多处大文件做纯移动拆分: `setting_service.go`、`setting_handler.go`、`admin_service.go`、`gateway_service.go`、`openai_gateway_service.go`、`openai_ws_forwarder.go`、`usage_log_repo.go` 等保留薄入口, 具体能力分散到同目录按领域命名的文件。后续修改时先按函数名 `rg`, 不要把拆分后的文件重新合并回大文件; Wire/provider 变更仍以 `wire.go`/`wire_gen.go` 为准。
## 分层约定

- `internal/handler`: HTTP 请求绑定, 参数校验, 调用 service, 返回响应。
- `internal/service`: 业务逻辑和跨 repository 编排。
- `internal/repository`: Ent/SQL/Redis/外部 HTTP 访问实现。
- `internal/server/middleware`: 服务端通用 HTTP 中间件。
- `internal/payment`: 支付抽象, provider 注册和负载均衡。
- `internal/pkg`: 可复用基础设施包, 如 logger, errors, openai, gemini, proxyutil。

新增能力时优先按现有层次放置, 不要让 handler 直接承载复杂业务逻辑。

## 配置加载

`backend/internal/config/config.go` 使用 Viper:

- 显式 `CONFIG_FILE` 非空时通过 `SetConfigFile` 读取该文件并停止目录搜索；路径缺失会让加载返回错误。未设置时按 `DATA_DIR`、`/app/data`、当前目录、`./config`、`/etc/sub2api` 搜索 `config.yaml`。`GetServerAddress()` 使用同一来源选择, 环境变量仍覆盖配置文件。
- 支持环境变量, `.` 会映射为 `_`。
- `LoadForBootstrap()` 用于启动前完整配置。
- `GetServerAddress()` 是 setup 前的轻量读取。

配置结构很大, 修改配置必须同步:

- `Config` 结构体。
- 默认值。
- 校验逻辑。
- `deploy/config.example.yaml`。
- 必要时更新前端 settings 类型和 UI。

## 数据访问

`backend/internal/repository/ent.go`:

- `InitEnt` 初始化 PostgreSQL Ent client。
- 启动时自动执行 embedded migrations。

`backend/internal/repository/wire.go`:

- 集中注册 repository, cache, encryptor, external clients。
- `ProvideSQLDB` 从 Ent driver 暴露 `*sql.DB`, 用于复杂 SQL。
- `ProvideRedis` 调用 `InitRedis`。
- 通用分页使用 `internal/pkg/pagination.PaginationParams`; `Offset()` 必须乘以 `Limit()` 的规范化结果, 使小于 1 的 page size 回落 20、超过 1000 的值封顶 1000, 避免 offset 与实际 limit 脱节。

## 生成代码

修改以下内容后通常要生成:

- `backend/ent/schema/*.go`: 运行 `cd backend && go generate ./ent`。
- Wire provider: 运行 `cd backend && go generate ./cmd/server` 或 `make generate`。

生成代码必须随源码提交, 否则 CI/编译可能失败。

## 相关页面

- [[README]]
- [[backend]]
- [[frontend]]
- [[ops]]
- [[data-and-domain]]
- [[security-and-reliability]]
- [[ai-workflow]]
