# 安全与可靠性基线

## 上游同步 0.2.33

- 非生图 OpenAI 安全拒绝（包括模型 refusal）默认计入自动封号，和 cyber_policy、claude_safeguard 一样可通过“上游安全拒绝不计入封号次数”排除。image_safety 仅留证，本地 prompt_risk_* 不并入这组计数。核对 content_moderation_repo.go 和 RiskControlView.vue。
- 找回密码的 Origin 经 setting_public.go 按协议、主机、规范化端口精确匹配系统设置或 server.frontend_url_allowlist。使用命中的配置网址，未命中回退默认前端地址，不能拼接原始 Origin。
- 受限管理密钥新增 claude.resets.read，只读查询指定账号重置次数，见 docs/admin-api-keys.md。

## 上游同步 0.2.32

`backend/internal/handler/no_account_error.go` 仅对 Composite 组无可用账号的 503 应用关键词 `composite_no_available_accounts` 规则。跨平台池按候选平台匹配，按规则优先级选择；未命中保留原响应。要改状态码或文案需关闭对应透传。原始 404 模型不可用及 429 限流不走该分支。

## 上游同步 0.2.31

- 风控日志保留原文是本地定制：`content_moderation_redact.go` 的 `contentModerationRedactSecrets=false` 关闭脱敏，上游规则留在 `applyContentModerationSecretRedaction` 备用。普通审核（命中与否）和 Prompt Risk 的摘要都是 12000 字（`maxModerationInputExcerptRunes`），cyber、Claude Safeguard、OpenAI 与图片安全事件沿用上游 4000 字。日志里可能有用户贴入的密钥，查看权限和数据库备份按敏感数据管理。
- `POST /v1beta/interactions` 的本地归档、请求拦截和 Prompt Risk 均已接入，见 [backend](backend.md#上游同步-0231)。上游普通内容审核读不到 `type:"user_input"` 的 step 文本，这类请求只有 Prompt Risk 能检查，等上游修复。
- `openai_safety` 和 `image_safety` 用 error 保存上游拒绝信息，按安全命中展示。`claude_safeguard` 按 cyber_policy 同类处置。Prompt Risk 观察和阻断保留独立动作。核验 `content_moderation*.go` 与 `RiskControlView.vue`。

## 视频暂存边界

`backend/internal/pkg/openaivideo/files.go` 限制 MP4 单文件 32 MiB、单调用方 64 MiB / 64 个、实例 128 MiB / 1024 个，含在途上传。读取另有 128 MiB 工作内存及 8 路并发限制。抽帧后仍需安全审核。回归覆盖越权访问、到期、删除和额度释放。

## OpenAI 模型冷却与分组上限

- [Astra 紧急开关](ops.md#astra-紧急回退) 仅检查运维控制的本机绝对路径，不读取文件内容，不接受请求头或请求体指定路径。关闭只停用本地定制，原有分组拒绝与准入继续生效。部署和回退须校验 systemd 账号、运行与磁盘程序、可信候选和旧版备份的 SHA-256。健康检查不等同于真实网关验收。

- `gpt-6.3-astra` 的本地档位规则仅作用于原始公开名与实际模型均命中的 OpenAI 请求。Messages 在注入前检查原始与切组后的声明，其他协议字段不得掩盖拒绝。主名、等价名和强度后缀均受精确拒绝约束，WS 续轮按会话继承。未指定档位或 none、minimal 遇更低的分组上限时，即使策略为 deny 也取上限，全局档位上调不会造成新的拒绝。本地策略拒绝不计入所选账号的健康与调度错误率，避免被拒请求拖累正常账号。明确超限按原分组处理，minimal 上限无法满足模型最低档位时本地拒绝，不向上游发无效等级。管理员可设[全局档位与分组档位](../../docs/features/openai-astra-reasoning-effort-design-cn.md#全局档位与分组档位)，变更记入设置审计。映射不约束网关补的档位，要硬性限制 Astra 须把分组上限设到想要的档位（上限对组内全部型号生效）或配分组档位，调高全局档位前按[上线与调档前检查](../../docs/features/openai-astra-reasoning-effort-design-cn.md#上线与调档前检查)核对。分组设为不限制后，用档位字段或 low 至 max 模型后缀选的档位仍受上限和拒绝规则约束。详见 [Astra 强度规则](../../docs/features/openai-astra-reasoning-effort-design-cn.md)。

- `Account.modelRateLimitKeysForRequest` 在有模型限流记录时同时检查原映射键和实际转发模型的规范键，避免别名绕过冷却。图片生成仍有独立限流键。
- `openAIWSReasoningEffortPolicyForAccount` 在 Composite 池选中 OpenAI 账号后传入分组策略。WS 透传首帧和后续 `response.create` 都检查持久推理上限，拒绝时以策略错误关闭。HTTP 转发也按解析后的模型复核，避免仅检查客户端别名。
- 未选中的窗口不会触发自动用卡，但仍受普通自动暂停规则约束。该窗口达到暂停阈值且未设置相应的 `auto_pause_*_disabled` 时，即使有可用卡，调度也会暂停账号。见 `openai_gateway_scheduling.go` 与 `openai_quota_auto_reset.go`。

## Key 错误、续链与降载

- 自定义 API Key 格式不合法、太短或已占用均返回 HTTP 400、`API_KEY_UNAVAILABLE`。客户端按统一结果提示重选 Key。
- OpenAI WebSocket 和 HTTP 桥接遇到无法解析、已过期的 `previous_response_id` 或无法复原的上下文，显式报错或以 1008 关闭，客户端应携完整上下文重发。新轮次遇用户并发上限可有界排队，最长 60 秒。
- 上游容量降载返回超过单次 8 秒等待上限的 `Retry-After` 时，非号池账号立即切换；下发容量错误剥离长等待头，可重放的 WS 轮次保留同账号重试。OpenAI SSE 断流熔断按账号和代理共同隔离。
- OpenAI 账号绑定的代理无法解析时按出口配置故障处理: token 刷新、额度、隐私、探测和测试请求都不发出, 不改走直连。后台刷新只记 `token_refresh.account_proxy_unavailable` 并等下个周期, 不冷却账号, 也不计入平台熔断。WS 连接池的匹配键含代理凭据, 只能在内存比较, 不得写入日志。覆盖范围见 [backend](backend.md) 的“账号代理出口”。
- 内容安全审计扫描会剥离已校验的内联 Base64 图片载荷。OpenAI Responses 终态 output 有项目但只有思考内容时，即便带 usage 也按空回复处理；空数组带 usage 仍有兼容分支。非流式 JSON 即使错误标为 SSE 也提取用量。

## 风控结果与账号调度

- 内容审核排除账户（`content_moderation_config.excluded_account_ids`，上限 2000）：配置后且请求在内容审核范围内（启用、`mode≠off`、分组与模型命中，`ShouldDeferForAccountExclusion`）时，入口不在选号前执行内容审核，推迟到选号后由 `handler/content_moderation_account_gate.go#rejectSelectedAccountIfModerated` 执行。选中排除账户直接放行；切换到普通账户时补做，普通账户的结果在同一请求内复用。拦截发生在选号之后：选号取得的账号槽位由闸门释放，已计入的 RPM 与预占额度不回滚（上游发布说明）。WS 后续轮带绑定账户直接进 `Check`，故障切换重放由 `resetWSRetryAccountModeration` 重建待审上下文。独立 Prompt Audit（`securityaudit` 引擎）不受排除账户影响，仍在入口执行。
- 本地 Prompt Risk 跟随同一入口，排除账户同时豁免 Prompt Risk（本轮合并裁决）：`ContentModerationService.Check` 中排除账户判断先于 `evaluatePromptRiskStage`，HTTP 与 WS 后续轮一致。内容审核范围之外的请求不推迟，Prompt Risk 仍在选号前执行、不识别排除账户。给共享 OAuth 账号配排除等于关掉它的 Prompt Risk 保护。合同与依据见 `docs/features/codex-prompt-risk-filter-design-cn.md` §5.1、§11，回归入口 `handler/prompt_risk_excluded_account_test.go`、`service/content_moderation_merge_contract_test.go`。
- 新增网关入口若调用 `checkSecurityAudit`，必须在选号后调用账户闸门（service 内部选号的入口用 `service.WithAccountModerationHook`，如批量生图与 Live）；缺少闸门时被推迟的审核不会执行。当前调用点全部是上游文件，本地无独立入口。
- `GET /api/v1/admin/risk-control/accounts/search`（排除账户候选搜索）未加入 `admin_permission.go` 白名单，子管理员默认拒绝。
- 账号耗尽与 failover 后下发的 `Retry-After` 由上游 `service.SetUpstreamRateLimitRetryAfter` 重新生成：仅上游明确 429 且不是 capacity shed 时下发，向上取整为整数秒并以 `gateway.retry_after_max_seconds`（默认 300）封顶；5xx 不下发，原始头不转发（本地 `copyFailoverRetryAfter` 已由它取代）。无可用账号时的 `Retry-After` 来自调度器的最早恢复时间，同样封顶。passthrough 错误信封（`writeOpenAIPassthroughErrorHeaders`）仍用本地 `isSafeRetryAfterAt`。
- 上游图片安全拒绝由 `IsOpenAIImagesSafetyRefusal` 分类，符合条件时记录为 `image_safety`。后台将其展示为命中，查询审核错误时排除该动作。本地 Prompt Risk 的观察、阻断仍分桶，观察记录排除于放行统计之外。上游测试的脱敏断言已按 `contentModerationRedactSecrets` 分支。
- Antigravity 收到 `QUOTA_EXHAUSTED` 429 时立即冷却该账号并切换，不在同号退避重试；全池耗尽时客户端收到 503/502，原 429 响应体透传规则对该场景不再生效（`antigravity_gateway_retry.go`）。
- Chat→Responses 流因 length 截断时以 `response.incomplete` 收尾，不再发 `response.completed`（`apicompat/chatcompletions_responses_bridge.go`）。
- sticky 绑定在长请求结束时按原绑定值有条件写回，避免覆盖并发完成的重新绑定。管理员账号弹窗与受限操作员的目录权限分别见 frontend；用户用量按渠道授权展示最终响应模型，渠道映射链仍只在管理面可见。

## 请求头身份与账号操作权限

- API Key 账号可在请求头覆写模板使用 `{{user_id}}`、`{{api_key_id}}`、`{{group_id}}`、`{{request_id}}`。身份由 API Key 鉴权中间件建立，缺值时移除整条头。WebSocket 握手省略请求级 ID，连接池区分实际发送的身份。
- `POST /api/v1/admin/accounts/upstream-billing-probe/group-preview` 沿用管理端权限，受限账号操作员白名单未开放该接口。账号列表的同步写入、创建表单的预览入口受 `canManageAccounts` 控制。

## 网关字段检查与账号冷却

- `RegisterGatewayRoutes` 在模型白名单之后、合成路由改写之前挂载 `RejectConflictingRequestFields`，覆盖分组与根别名；文本入口在首次读取前应用对应大小限制。Responses 子路径守卫继续先于本地请求拦截器。WebSocket 入口及后续帧使用上游歧义检查。
- Antigravity 同一请求因无明确原因、无重置时间的 429 最多冷却一个账号。OpenAI OAuth 的 Alpha Search 工具级 403 单独分类。覆盖见 `antigravity_bare429_*test.go` 与 OpenAI Alpha Search 测试。

## 流式空闲超时与首输出切换预算

- OpenAI SSE 的 idle Timer 按最近一次上游读取重新计时，不依赖周期 ticker。超时且仅写过 keepalive 时，使用 `SafeToFailoverAfterWrite` 接入首输出切换预算，最多一次切换；已开始模型输出不能拼接其他账号的响应。
- GPT-6.2 的 OAuth 强制 Ultrafast 受 Pro 权益或账号 discovery metadata 约束；不把分组开关当成账号资格。渠道自定义倍率要求有限正数且数据库 CHECK 拒绝 0/负数。
- 此次没有新增 HTTP 路由或管理授权入口，RequestArchive/RequestIntercept、组织/部门范围、子管理员白名单与 Codex 额外独立上下文白名单保留。具体合并边界见 `docs/upstream-sync/2026-11-18-v0.2.23/review.md`。

## 刷新令牌与新转发边界

- 登录 refresh token 轮转先原子 `ConsumeRefreshToken`（Redis Lua），并发只有一个消费成功；已消费返回无效令牌，缓存故障返回服务不可用。本地刷新响应的 `AdminPermissions` 继续保留。
- OpenAI Responses 非法 UTF-8 在 JSON 转换前拒绝；自定义冷却匹配只读取错误字段，不扫描 response output/metadata。原生 WS 后续 turn 无完整迁移历史时关闭连接，避免重放第一条请求；搜索激活需要完整历史。
- 未配置 `gateway.request_body_memory_budget_bytes` 时预算取检测到的内存上限 1/4、最低 1 GiB；显式 0 禁用。此预算仍不涵盖本地归档/拦截的整体读取，不把新默认解释为完整内存上限。
- 本轮上游没有新增 HTTP 路由；子管理员、部门/组织、管理密钥与 MCP 的本地授权边界不扩展。仅冲突融合，未对上游自带问题另行修补。

## 0.2.20 MCP、全权密钥与新增管理路由边界

- 管理 MCP 只接受资源绑定的 OAuth access token（S256 PKCE 公共客户端，令牌/授权码只存摘要），`mcp.public_url` 为空时 MCP 与 OAuth 接口关闭。admin scope 授权和每次鉴权都要求 `user.IsAdmin()`（仅 `RoleAdmin`），本地 `sub_admin` 只能拿 user scope，不能通过 MCP 进入任何 `/admin` 工具；MCP 内部分发不经过本地 `CanAccessAdminRoute`，靠 admin scope 只给 RoleAdmin 守住。
- MCP admin 分发注入的 `DepartmentActor` 只是已认证管理员身份（与 JWT/受限密钥一致），不扩大工具集；工具集仍由 catalog 固定，本地部门/组织/Token Analysis 路由不在 catalog 内，MCP 不可达。
- 新增 `/admin/users/batch-disable`、`/admin/users/blacklist-matches`、`/admin/settings/registration-email-blacklist`：未加入 `admin_permission.go` 白名单，子管理员默认拒绝（扩权要单独做产品/安全决策）。批量禁用不写 `disabled_source`，由 migration 261/262 触发器补成 `other`，部门/组织负责人不能解除。
- 全权兼容管理密钥（`full_access`，创建需确认）等同旧版全权密钥，可访问全部 `/api/v1/admin/*`（不含密钥管理）；受限裁剪/响应投影统一判断 `RestrictedFromContext`，本地代码新增受限判断也必须用它，不能用 `FromContext`。
- 请求体：实例内存预算超出返回 503 + Retry-After（不是 429/413）；上传单次读取、下游单次写入/flush 超时默认各 120s（idle deadline，不限制长流总时长）。本地归档/拦截的整体读取不计入内存预算，是已知边界，未修补。

## 0.2.19 管理密钥权限边界

- `adm_sc_` 密钥每次查库，检查启用/撤销/有效期/IP 和创建者当前管理员状态；未登记路由默认拒绝。操作权限与账户/分组资源范围分别校验，全站权限需显式授予；不能凭创建者是管理员绕过 `adminaccess`。
- 密钥管理仅完整管理员 JWT 可用，创建/修改/轮换/撤销等写操作经 step-up；旧版全权密钥不再新建，已有密钥仍可用于旧业务接口但不能管理密钥。旧版 `admin_api_key` 的完整管理员级访问仅限遗留业务接口，不含密钥管理或 step-up grant。
- 本地 JWT `sub_admin`、部门授权、账号新增/测试/重新授权通知保持独立；受限 API 密钥的部门上下文仅用于识别已认证创建者，路由准入仍用上游策略。本地部门/Token Analysis 等未登记路由不会因此开放。
- 订阅列表同时保持部门分页信封与上游字段投影；幂等首次执行/重放均应用当前投影，订阅按筛选重置保留本地 AtomicSuccess。合并回归见 `admin_auth_scoped_department_test.go`、`subscription_scoped_department_test.go` 及现有幂等/权限测试。
- multipart 图片超限拒绝、国产 Coding Plan 频率型 429 秒级冷却、Grok 目录 CAS、分页防溢出和 malformed tool call 处理均沿固定上游；发现的上游或既有问题只记录，不另行修补。

## 0.2.18 安全与可靠性同步

- `service/image_storage.go` 的异步图片下载沿上游增加公网目的地限制：每跳重定向重新校验、直连 socket 实际 IP 校验、代理路径本地 DNS 检查；非图片响应拒绝。代理侧解析仍由代理负责，不能据此声称完全消除代理侧 DNS 风险。
- `ratelimit_service.go` 对 Cloudflare 1010 HTML/JSON 边缘拦截跳过账号惩罚；其他真实 403 沿平台策略。此规则来自指定上游，不改本地子管理员权限边界。
- Codex CLI 身份与空输出重试、兼容流断开计费、共享调度母本规则见 backend；本轮仅合并固定 0.2.18，不独立修复观察到的上游或既有缺陷。

## 0.2.17 路由与新增入口边界

- PR #8139 只扩大精确元数据事件允许集合（`response.queued`、`response.metadata`）；未知事件仍保守视为输出，已有文本、tool arguments 或 encrypted reasoning 的重放边界不放宽，原重试预算和调度规则不变。回归入口：`openai_capacity_shed_test.go`、`openai_ws_http_bridge_test.go`、`openai_first_output_timeout_test.go`，核对元数据后可重试与语义输出后禁止重放。

- Composite 含 OpenAI OAuth 且跨平台路由歧义时直接拒绝，避免凭据进入错误协议管线；Codex 导入按 workspace 隔离，账号临时不可调度规则支持 scope，均采用固定上游实现。
- `/v1beta/models/*modelAction` 保留本地 guard→requestIntercept→handler 顺序；Gemini 并发缓存故障继续返回脱敏 503，并接受上游 Ops 分类。
- 新增 `/v1beta/cachedContents` 沿上游 API Key/group gate、资源所有权和计费合同。创建调用既有 `checkSecurityAudit`；本地 request archive 和 Prompt Metrics 的路径白名单不包含 cachedContents，路由未额外挂 requestIntercept，因此不能宣称新增缓存 CRUD 已覆盖本地归档/Token Analysis/拦截/Prompt Metrics。本轮保持上游新入口，不扩展本地功能范围。
- 现有 TypeSafe/new-platform 本地覆盖缺口保持原状；0.2.17 部分只解决文本与必要兼容冲突，额外合入用户指定 PR #8139；其他上游/第一父既有问题不修复。验证及归属见 `docs/upstream-sync/2026-10-19-v0.2.17/review.md`。

## 0.2.15 安全与本地能力边界

- migration 242 移除两类平台 CHECK 后，以应用层平台清单校验为边界；渠道监控 provider CHECK 不变，不能把“登记平台”当成“所有专属能力均支持”。
- EasyPay 通知参数使用固定允许集合，未知字段拒绝；初始化仅在实际创建首个管理员时生成随机登录邮箱/密码，显式邮箱须合法、密码 8–72 bytes，不改变已有账号。
- WS 后续 turn 仅刷新满足同 Key/分组/平台/订阅类型条件的计费分组；获取失败或归属变化使用建连快照，不代表逐 turn 完整重新鉴权。本地 Prompt Risk、RequestArchive/Intercept 和权限链仍独立保留。
- 本地订阅管理和组织/部门用量的显式平台筛选未随上游清单自动扩展到 `typesafe`、`command_code`、`cline`；组织用量下拉也未显示这些新平台。TypeSafe `/v1/systemone` 的既有归档/拦截/Prompt Risk/Prompt Metrics 缺口继续保留。此轮只记录，不扩展适配或修复上游 bug；详细证据见 `docs/upstream-sync/2026-10-09-v0.2.15/review.md`。

## 0.2.13 安全与可靠性合同

- TypeSafe System One 只接受 JSON 文本并挂载 `text_max_body_size`；路由挂在 `/v1` 组上，经过 API Key、分组、端点归一化和上游内容审计。
- 已知缺口（TypeSafe 短期不启用，暂不修）：本地独有能力未覆盖 `/v1/systemone`。`prompt_risk_input.go` 无 `typesafe_systemone` 分支（Prompt Risk 静默放行）；`request_archive.go`、`request_intercept.go` 路径白名单不含该端点（不归档、Token Analysis 不可见、拦截规则不生效；拦截默认回写 Anthropic 格式，不能只加路径）；Prompt Metrics 抽不到文本即丢弃；`subscription_admin_filter.go`、`organization_usage_department.go` 及 `OrganizationUsageFilters.vue` 平台白名单不含 `typesafe`。启用 TypeSafe 账号/分组前必须先补齐。
- 邮箱验证码失败次数通过 Redis Lua 原子递增；密码重置 token 只存 SHA-256 哈希并原子单次消费。`POST /api/v1/payment/public/orders/verify` 每客户端 IP 每分钟 20 次，Redis 故障沿上游 fail-open；resume-token resolve 仍独立。Antigravity 上游错误响应先脱敏后返回。
- 本轮仅解决合并冲突并采用固定上游重叠实现；上游新增安全策略、依赖升级和潜在缺陷不在本轮修复范围，验证报告需单独记录环境边界。

## 0.2.11 限流、重置与兼容边界

- API Key 创建默认每用户最多 200 个未删除 Key、每小时 60 次；0 关闭对应限制。数据库计数错误拒绝，Redis 创建次数计数失败 fail-open；保持上游实现，本轮不额外加锁或修复其并发边界。
- 余额在途预留默认开启，Redis 故障默认 fail-open；未定价默认放行，`fail_closed_on_unpriced=true` 时拒绝。预留不是实际扣费；handler 与计费任务通过引用计数延后释放，handler 返回后不再续期，卡住的计费任务最多保留到 TTL。
- Claude 重置要求幂等键、账号和上游组织两级 90 秒租约及持久组织 fence；服务端重新查询并选择 grant，客户端不能指定。未知结果 fence 为 24 小时，明确 unavailable 为 15 分钟，操作记录 TTL 为 365 天；缺少幂等/锁依赖时拒绝。接口复用 admin 鉴权/审计/合规链，不扩大本地子管理员白名单。
- GPT-6.1 Sol 的工具/effort 拒绝按映射后模型执行；本地默认 effort 和第三方参数过滤保留，上游新增校验保持生效。

## 0.2.10 风控与网关边界

- 上游 `cyber_policy_user_allowlist` 保存平台用户 ID；上游内容审计和 cyber session 对命中用户保留日志但不执行本地惩罚，不能突破上游拒绝。`cyber_log_only` / `risk_control_log_only` 日志不计入后续自动封禁。
- 本地 Prompt Risk / LLM judge 仍是独立前置阶段，先于上游内容审计用户白名单（`cyber_policy_user_allowlist`）处理；其原有 `exemptions`/判断合同保留，不能将用户白名单解释为绕过本地全部风控。唯一的账户级例外是内容审核排除账户（见“风控结果与账号调度”）。独立 Prompt Audit coordinator、请求拦截和权限链也未被替换。
- 内容审计运行态同时保留 `allowlistedUsers` 与本地 `promptRiskConfig`/hash；本地热更新风险总开关或 Prompt Risk 配置时不得丢失白名单快照。违规 SQL 同时排除本地 `prompt_risk_%` 和上游 log-only 模式。
- Composite WS 仍先检查客户端模型白名单，再解析路由/映射，保留本地安全审计注入；重叠调度归属与协议处理采用固定上游实现。


## 0.2.9 网关边界

- 客户端取消采用上游 499 归类；已提交响应或已开始流式输出时不改写已提交 HTTP 状态，不向断开连接追加错误帧。取消不得触发账号故障隔离或多余 failover。
- Gemini 采用上游统一并发映射，继续保留本地缓存故障 503 脱敏响应及统一 model-action 路径校验。RequestArchive/RequestIntercept、Prompt Risk、子管理员和部门授权链保持第一父实现。
- 模型白名单放宽为任意位置 `*` 只改变模式匹配，不改变鉴权、归档/拦截及 Composite rewrite 的先后顺序；未知模型不因通配配置自动变成上游可用模型。

## 多站点用量与人员同步边界

设计与上线步骤：`docs/features/multi-node-usage-sync-design-cn.md`。118 是唯一注册与部门治理主站；外站（124）独立库、独立 Redis，两站数据库都只监听回环地址。

- 两个方向都只经外站上的 `SECURITY DEFINER` 函数（`backend/internal/repository/sql/`，手工安装，属主为应用表属主而非超级用户）：`export_external_usage_daily(DATE, DATE)` 给角色 `usage_exporter`，`apply_user_sync(JSONB, TEXT[], BOOLEAN)` 给角色 `user_syncer`。两个角色只有各自函数的 `EXECUTE`，对任何表没有权限；函数固定 `search_path = public, pg_temp`。不能改成直接授表权限：`users` 上的触发器（migration 184 等）不是 `SECURITY DEFINER`，会以调用角色读 `api_keys.key`、写 `auth_cache_invalidation_outbox`。
- `apply_user_sync` 整轮拒绝且不做任何变更的情况：快照为空或缺字段、白名单为空、白名单邮箱在本站没有账号、本轮要停用的人数超过 `GREATEST(1, FLOOR(启用非白名单账号数 × 10%))` 而未带 `p_force`（下限是 1 不是固定人数，否则只有几个账号的试跑站点全员停用也放行）。白名单与 `p_force` 只能来自外站本机配置或本机手工执行，主站只送快照；否则主站失陷即可用快照里的密码哈希覆盖外站管理员密码。
- 一次性 force 标志在 `remote/apply_user_sync.sh` 调用数据库之前删除，保证最多生效一次；此后函数拒绝或数据库失败都不恢复，失败输出带 `force_consumed=true`。不要改成“成功后再删”或“失败后恢复”。
- 同步失败原因（`external_usage_sync_runs.error_message`）不进组织用量接口：部门/组织负责人也能看报表，而失败文本来自 SSH 与远端报错，可能带内网地址、端口和脚本路径。`external_sites` 只给 `site_id`、`synced_through`、`last_sync_at`、`last_status`、`stale`。
- 只恢复同步自己停用的账号（`external_user_sync_state.disabled_by_sync`），外站管理员手工停用的不恢复；白名单账号不停用、不恢复、不改密码。停用经触发器使该用户全部 API Key 的认证缓存失效。
- 快照含 `password_hash`，两端都不落盘、不写日志。用量与人员各用一把受限 SSH 密钥（`authorized_keys` 里 `restrict` + `from=` + 强制命令）。两把密钥共用外站一个登录用户，隔离靠强制命令和两个数据库角色；该用户的主目录、`authorized_keys`、强制命令脚本与 `site.conf` 都归 root，登录用户和应用用户都改不了。安装目录在应用目录之外（见 ops“多站点用量与人员同步”），不要挪回应用用户可写的路径。

## 部门数据隔离

- **锁协议：** 锁序：需成员保护的重置为 `users` → `user_subscriptions`；计费仓储分支为 `user_subscriptions` → `users`。当前网关 command 二选一使一次计费只走一侧，该约束失效时可能形成 AB-BA 环；RV5 已覆盖费用互斥和真实 PG 并发，未来混合扣费需先统一锁序。

状态：2026-09-20 已补齐统一授权 CAS 与生命周期清理；RV1–RV8 本机隔离验收通过。通用用户权限修改要求 expected_admin_access_version，department-scope 沿用 expected_version，均在事务中锁用户、重读角色/权限/grants 后校验；缺版本 400、过期 409，无写入。审计显式记录 before_role/after_role；降级/软删除清 grants，提权不复活。

- 2026-09-21 锁范围精简：SetAccess 只给新增部门按 ID 加 FOR SHARE 并批量插入；保留授权依赖既有外键、用户行锁，不重复锁部门。操作者/成员行锁、订阅行锁、CAS、事务审计与幂等重放鉴权继续保留；真实 PG 验证保留授权不等待旧部门锁、新增停用部门仍拒绝。同日实现审核确认隔离 fail-closed；Admin API/裸 JSON 省略 `department_ids` 时 DELETE 绑 NULL，已有 grant 会留下，详见 `docs/features/organization-department-usage-design-cn.md` §11.2、§15（审核已并入）；2026-11-03 起服务层对省略或 null 返回 400。

- `admin.organization_usage`、`admin.department_subscriptions`、`admin.department_members` 分别控制报表、订阅、成员管理，三者共用 `department_access_grants`。成员权限不隐含另外两项；全站订阅权限不能扩大成员管理范围。撤权或空 grants 不回退全站，省略筛选或 `all` 仅代表授权范围内全部。
- 成员写入限未删除普通用户和当前授权部门，同组织未分配用户可加入，不能从其他部门拉人。写操作锁 actor/目标用户后重读授权，批量先完成全部鉴权再检查版本；当前越权 403，仍授权但部门 ID/版本变化 409。负责人本人及其它特权角色只读；管理员/API Key 保留独立完整身份，但负责人备注仍只读。
- 停用来源由可信写入路径和 migration 261 共同约束：负责人 active→disabled 写 department_manager；管理员/系统显式停用写 other（含重复封禁），内容审计不得跳过已负责人停用的账号。负责人只能恢复 department_manager。状态提交后主动失效 API Key 缓存并保留 migration 184 outbox；JWT 后续请求检查最新状态。这不永久撤销凭据、不终止在途请求，不把本机 L1 验证等同真实 Redis/多实例故障收敛。
- 查询使用同一只读一致性事务；重置在操作者/成员行锁下重新鉴权，转岗/撤权采用相容锁顺序。客户端不能提供可信授权集合；`scope_version` 只是变化检测，不代替鉴权，也不冻结日志写入。
- 部门、成员、授权变更与审计原子提交。跨组织邮箱更新由 migration 239 清归属，migration 240 以 `database_guard` 审计；任意数据库写入者无法识别时不伪造操作者。
- 负责人 compact 用户、分组选项和所有 Summary/Periods/Trend、详情、进度、用户/分组订阅入口都按范围收口；不能仅隐藏菜单。前端 403/范围变化清空受保护数据并作废迟到请求；已返回/下载的内容不承诺追回。

## 0.2.7 合并增量

- Codex ticket 功能随用户确认对齐目标上游移除；0.2.6 的 ticket fail-closed/harvester 风险为历史描述。普通 turn-state echo guard、租户 affinity、本地 RequestArchive/RequestIntercept 和子管理员默认拒绝边界继续保留。
- 上游关键词检测将客户端 reminder 块当作普通用户文本，语义内容审计保持原过滤规则。本地 Prompt Risk 的 newest/full 输入范围与 reminder 过滤保持第一父合同，通过适配上游 collector 完成合并。
- Seedance 别名共用 API Key/group/model allowlist 与归档/拦截链；查询/删除校验任务所有权并固定提交账号，创建失败不自动重试，首次成功查询触发实际 token 结算。
- 插件账号访问范围由宿主根据 manifest capability 推导，插件不得扩大范围；KV 按运行时 pluginKey 隔离。目录 metadata 按上游保留 Extra 和 Proxy，不能描述为完全脱敏的管理员 DTO；出站身份接口可以交付 token/headers/proxy，仅授予相应 capability。
- 内容审计 TypeSafe 作为独立引擎 profile 接入，日志注明 engine 来源和跳过图片计数；本地 Prompt Risk/LLM judge 的配置、密钥掩码、回环控制和本地 action 统计不被替换。

## 0.2.6 合并增量

- Codex ticket 总开关默认关闭；开启且 `fail_closed=true` 时，仅对目标 OAuth/Setup Token 账号和配置中的实际出站模型要求有效票据，影子凭据账号豁免。票据按账号和模型隔离，长度/前缀/过期时间必须有效；compact 使用最终出站模型，不能按原始请求模型误拦截。
- 打票使用单独的 HTTP(S)/SOCKS 出口及不复用连接的 transport，业务请求仍走账号代理；探测由后台任务执行，停止时取消并等待。账号展示/导出屏蔽票据 blob 和私有代理字段，settings 读取隐藏代理 URL、仅返回 configured，审计不记录完整代理凭据；管理导入/编辑不能注入或覆盖后台票据状态。
- HTTP response affinity 的 Redis 写入使用一个脱离下游取消的有界时间预算，保留原 user/API Key/group 所有权，不允许跨租户回放。现有 RequestArchive、Responses path guard、RequestIntercept、Prompt Risk/LLM judge 和子管理员默认拒绝白名单继续保留。
- 本轮只解决冲突并沿用目标上游实现；测试或审查识别出的上游/第一父问题记录在本轮交付报告，不在合并分支做额外业务或测试修复。
- 复审 F1/P2（上游固有）：调度后票据失效等情况可能使 `applyOpenAICodexTicket` 在构造请求阶段返回 `ErrOpenAICodexTicketUnavailable`，普通 Responses Forward 直接返回该错误，未包装为 `UpstreamFailoverError` 或增加此错误的专门换号处理。默认关闭时不触发此分支；未来启用前单独评估，不能将调度门控视为构造阶段失票的 failover 保证。本轮不修复、不调整 enabled/fail_closed。

## 0.2.5 合并增量

- `POST /admin/subscriptions/bulk-action` 仍经管理员认证；子管理员 `admin.subscriptions` 白名单不增加该写路由，未知路由默认拒绝。单项事务与有限执行的幂等 lease 减少客户端断开后重复写入；本地 `reset-daily-filtered` 的 `AtomicSuccess` fail-close、模糊提交只读恢复及 post-commit 缓存失效不因上游选中行批量能力改变。
- 根级和 `/v1` 的单模型查询遵循当前 gateway API Key、分组模型白名单、Composite target、`RequestArchive -> guardResponsesSubpath(RequestIntercept)` 链，新增别名不能绕过本地归档/拦截。OpenCode Go 的 Chat/Responses/Anthropic 上游由显式账号模式/模型协议决定，账号及分组准入仍先于转发。
- `subscription_enabled=false` 是用户端展示/轮询的软开关，不撤销既有订阅、服务端订阅计费或管理写路由；仅充值站点的余额充值与仅订阅站点的余额下单限制仍由支付服务的 `BALANCE_PAYMENT_DISABLED` 权威校验，不能把侧栏隐藏当作权限控制。
- 上游 0.2.5 的 Ollama Cloud 429 异步 probe 测试 `TestOllamaProbeCallback_StaleLongDoesNotOverrideNewShort` 存在时序波动：旧回调可能使 stale 7d reset 通过 CAS。0.2.5 合并记录修订后的三次复跑为 1 通过 / 2 失败，应按 flaky 跟踪；一次转绿不代表合同已修复。合并流程只记录，不改该上游实现。

## 0.2.4 合并增量

- Codex 出站身份必须在 trim/解析前校验原始 User-Agent header value。`PairCodexClientIdentity` 拒绝 HTTP header 非法字节及 CR/LF；canonical resolver 或请求 candidate 非法时统一回退内置官方 UA/版本，不得从非法值中保留 originator、版本或 suffix。HTTP 与 WebSocket 共享该 identity 边界。
- `SUB2API_IMAGES_MAIN_MODEL` 只改变 OAuth/Setup Token 生图的 Responses 文本主控，不改变图片模型准入；空值/空白回落 `gpt-5.6-luna`，已有合法文本主控的 `/v1/responses` 请求不应被图片桥接逻辑覆盖。
- GPT Image 2.5 的显式账号 mapping、分组模型白名单和服务端 `IsGPTImageGenerationModel` 仍是独立边界；前端候选列表扩展不得绕过服务端权限。本轮不修复上游其它图片/网络风险。

## 0.2.3 合并增量

- `GroupModelAllowlist` 必须在 API Key 鉴权之后、Composite model rewrite 之前执行，并覆盖 `/v1`、根级 alias、Codex、Gemini、Antigravity 和 WS upgrade；模型白名单只决定客户端模型准入，不把未知模型改写成可用模型。旧 models-list 配置与此能力重叠处使用上游实现。
- MiniMax 仅通过显式平台/Composite allowlist 进入 OpenAI-compatible 调度；Grok media eligibility、Ollama Cloud 输出上限、OpenAI mixed catalog/Astra Ultra 和模型不可用 failover 使用上游边界。Channel cache 失效经 Redis pub/sub 跨实例传播，HTTP/2 长流 keepalive 与 client disconnect 取消避免连接/槽位泄漏。
- 本地 RequestArchive/RequestIntercept 继续位于网关热路径；Responses subpath guard（含 `/input_tokens` 分流）必须先于 RequestIntercept，非法 path fail-closed。Prompt Risk/LLM judge、Token Analysis、组织用量、子管理员权限、并发预设和 quota flusher 的安全边界保持不变。本轮不修复上游新增测试/locale 或备份 `sh.exe` 环境问题。
- PR #6869 的 heartbeat bootstrap 规范化只接受严格闭集 XML envelope：根元素无属性、无 namespace，子字段仅允许唯一 `automation_id`、`current_time_iso`、`instructions`，时间必须 RFC3339 且 instructions 非空；带 `call_id`、`previous_response_id` 或错误 namespace 的请求保持原样。该校验仍是现有 Codex automation trust boundary 的一部分，当前已叠加但未提交。

## 0.2.0 合并增量

- 分组 `force_openai_fast` 不能绕过全局 OpenAI Fast Policy：网关先把信任的 group context 写为 `priority`，然后仍执行 user/account/model/tier 规则的 pass/filter/block/force_priority。`free_openai_fast` 只改用户 `actual_cost`，必须保留 priority 上游成本和 `service_tier` 审计；两者都只向管理 DTO 暴露，避免向用户泄露内部策略。
- reasoning effort 策略只使用已解析为 OpenAI 的分组上下文，模型范围匹配不做模糊 contains；超限 `deny` 是本地准入拒绝，HTTP/Anthropic 兼容出口返回 403 并标记 `local_policy_denied`，WS 终止当前 turn。默认 `downgrade` 保持存量行为，未识别或缺省 effort 不应因此被拒绝。
- OpenAI API Key Chat 兼容路径自动派生的 prompt-cache identity 会混入 API Key ID，使不同租户使用相同 model/system/first-user 前缀时也不共享上游 session。自动派生仅针对 GPT-5/Codex 族的 Chat 形状；Responses 形状不派生，并且不得在 Agent Identity recovery 重试中二次 hash 同一 identity。
- Anthropic body 中的 `fallbacks`、`fallback_credit_token` 与 `context_management` 必须按最终出站 `anthropic-beta` 能力对称保留，缺少对应 token 就在签名前删除，不依赖模型名或客户端类型猜测。Bedrock Claude Code 兼容链也使用等价过滤，不可让 body 字段与 beta header 失配。
- HTTP Responses 的 Codex 独立上下文：`agent` namespace 下不带 `call_id`（或空串）、output 为字符串的 `function_call_output` 一律由上游改写为 user 文本（0.2.27 起不再枚举名称）。已知名称（page snapshot、`browser_info`、`browser_tabs`、`terminal_info`、`goal_objective`、`untrusted_context`、`ide_context`、`proposed_plan`、`untrusted_content`）保留各自的 `<external_NAME>` 标签和形态检查，其他名称包成 `<external_NAME>`，名称不符合 `[A-Za-z0-9_]{1,128}` 时用 `<external_agent_context>`；automation/delegation helper 将合法 output 直接作为 user 正文。上游不识别的其他 namespace 生产者（3 个 `guardian/guardian_*`、`cloud_threads/send_message`）沿用本地 #8680 规则：名称与 namespace 精确匹配、不带 `call_id` 键且 output 形态合法时，只从 call/result 校验副本剔除并原样转发；它们与 automation/delegation bootstrap 并存时上游 normalizer 放弃改写，整条请求同样放行并原样转发。本地白名单项只要带 `call_id` 键（含空串、null、格式错误）就不豁免；非 `agent` namespace 的未知名称、带 `call_id` 的孤立工具结果仍走通用 call-id/item-reference 校验。Responses WS active turn 在终态事件前收到 close/EOF 必须按失败收敛，避免把不完整响应记为成功。

## 0.2.1 合并增量

- 生图 URL 回填只对显式启用的 OpenAI API Key 账号生效；下载器拒绝私网/保留地址和不可信 redirect，并以受限字节嗅探确认图片内容后才写入 `b64_json`。该边界是上游实现，本轮不扩展为通用 URL 下载器。
- 上游 request ID 是不可信响应头元数据：只按账号配置的 header 名读取、截断/规范化后落库，不把客户端可控的 request ID 当成上游凭据或鉴权依据。管理端展示必须遵守现有权限与脱敏合同。
- OpenAI encrypted content lineage、WS replay body 共享和 proxy attribution 随上游合入；跨账号回放、上游错误归因和请求槽释放仍必须在当前 attempt/session 作用域内完成。本轮仅处理冲突，不修复目标提交中的其它行为问题。

## 0.1.185 合并增量

- `restrict_public_groups` 默认 false 以保持存量权限；开启后，用户只能把 API Key 绑定到 `user_allowed_groups` 中的公开分组，专属分组仍沿用同一白名单。开关或关系变更后必须失效 API Key auth cache，避免 L1/L2 快照在 TTL 内继续放行旧权限。
- Codex catalog 入口必须先完成 API Key 鉴权并绑定具体 group。生成/增强后的 manifest 按分组 custom models、账号映射和能力交集过滤，最终 ETag 基于分组特定 body；不得跨 API Key/group 复用已过滤 manifest，也不将通配映射键或专用媒体生成模型当作可选 Codex 模型。
- 普通用户用量 DTO 对记录所有者公开上游账号的 `account{id,name}`（本地定制，2026-11-11，用户需求；上游禁止）。只能经 `AccountSummaryFromService` 输出这两个字段，不得换成完整 Account DTO；`account_rate_multiplier`、`account_stats_cost`、`upstream_model`、`channel_id`、`billing_tier` 仍仅管理端可见，回归见 `handler/usage_handler_request_type_test.go`、`handler/dto/mappers_usage_test.go`。
- 普通用户用量 DTO 只展示客户端请求的 reasoning effort，不暴露策略改写后的 `upstream_reasoning_effort`；管理侧仅在有效值与请求值不同时返回上游口径。在用量查询合同中，`native_compaction_v2` 是独立分类标记，不替代 `request_type`/`stream`，过滤参数也不得改变原有路由、鉴权或计费准入。
- 数据库初始化重试必须 fail-closed 区分短暂与永久错误：只重试 PostgreSQL SQLSTATE `57P03` 和 `08*`，最多额外 8 次、1 秒起并在 30 秒封顶；`28P01`、migration checksum mismatch、SQL/数据错误立即失败，不得用无界重试隐藏配置或数据损坏。

## 0.1.183 合并增量

- 插件默认拒绝未签名 `.s2plugin`；Ed25519 签名验证 publisher，manifest/file SHA-256 验证包内容，但不证明实现安全。插件是继承服务用户文件、环境和网络权限的独立子进程，不是 OS sandbox；OAuth transport 插件故障必须 fail-closed，不能静默改走另一条网络路径。
- 插件上传、启停、删除、配置和测试要求管理员 step-up。配置由宿主加密保存，日志和诊断不得包含 OAuth header、代理凭据、完整请求体或敏感响应；UI 只在 sandbox iframe 中通过短时 asset/bridge token 通信，并校验 `event.source`、来源标识、request ID。
- CN provider 的 quota/balance probe 从账号 base URL 派生只读端点，但发送 API Key 前仍必须经过统一出站 URL 安全策略；Kimi/智谱额度探测使用 singleflight 和有界 timeout/body。Composite 只允许已知 Kimi/智谱/DeepSeek 模型族解析到对应平台，未知或歧义模型继续 fail-closed。
- Responses Tool Schema 清洗受 body size、JSON depth、编辑次数和 union size/depth 上限约束，超限返回明确错误而不是无界分配；OpenAI-only regex lookaround 清洗与 CN/Anthropic 的根类型修复分开。`text.format.schema` 的 format 清理只删除非支持 format，不改变其他 schema 语义。
- `/v1/responses/input_tokens` 计数请求与普通生成请求分流，不应进入自定义 relay 或产生上游生成副作用；根级/alias Responses 路由继续先执行 subpath guard，再进入本地 `RequestIntercept`。

## 0.1.177 合并增量

- Codex 指纹收敛改为显式 opt-in：账号未配置 `codex_fingerprint_mode` 时原样透传客户端 device/session 标识。启用收敛后，请求体 `client_metadata` 与出站 header 必须共享同一组派生 ID；passthrough 只局部解析 `client_metadata`，不对大请求做全量 Unmarshal。
- `x-codex-turn-state` 是上游铸造、客户端同回合回带的不透明值。网关只在响应真正提交后记录 `(API Key, client session) -> account` 溯源；首输出超时后被丢弃的 attempt 不得写入溯源。出站只剥离已知跨账号回放，不注入或解析 blob，也不把它写入日志/wiki。
- 原生 remote compaction v2 与 legacy `/responses/compact` 必须分流：v2 继续走裸 `/responses` streaming，并在上游请求中保留/补齐 `remote_compaction_v2` capability；legacy compact 才应用 compact-only mapping 和 `ErrNoAvailableCompactAccounts` 客户端错误。该区分同时用于 handler、调度、账号 probe 与渠道模型限制。
- 分组日汇总的高频 INSERT 通过 statement transition-table trigger 每批只处理一次 state。0.2.22（上游 #8693，migration `251_group_usage_rollup_nonblocking_build.sql`）起源记录变更只对 state 行持 `FOR KEY SHARE`：重建登记 `building_until`，期间的变更记入 `build_dirty_from`，发布水位不越过该日，重建计算不再排斥 `usage_logs` 写入；保留期清理先把 `expired_before` 推进到 cutoff 所在自然日零点再删行，早于下界的删除不触发失效；分区删除在独立事务里 `SET LOCAL lock_timeout = 3s`，按分区内不早于下界的最早时刻失效，锁超时（55P03）跳过该分区改由按行删除。本地组织用量日汇总在同一分区删除事务、DROP 之前把整月标脏（`dashboard_aggregation_repo.go#dropUsageLogsPartition` 的 `monthStart` 参数为本地转接），不能在后续合并中丢掉；上游只装部分迁移的隔离 schema 用例需用 `installOrganizationUsageRollupDirtyMarks` 补装该函数。后台启动回填使用独立 leader lock，周期同步在 dashboard aggregation 单主任务内执行。

## 0.1.176 合并增量

- OpenAI pool mode 的可重试 401/403/5xx 先在同账号内按次数指数退避，达到 `pool_mode_retry_count` 后才切号；passthrough 错误信封转发上游 `Retry-After` 时只允许 1-604800 秒或未来 7 天内的 HTTP date，原始值含 CR/LF、超过 128 字符或超界时不转发；账号耗尽后的 `Retry-After` 规则见“风控结果与账号调度”。
- OpenAI WS 同一 turn 的安全审计以 `stage + turn + body SHA-256` 去重，只缓存 allow 决策；unavailable/flag/block 不缓存，下一 turn 必须重新审计。安全审计 request 仍必须保留本地 `X-Sub2API-Prompt-Risk-Judge` 回环标记。
- OpenAI OAuth 账号的 `codex_fingerprint_mode` 可将设备/会话/完整身份信号收敛为账号级 HMAC 稳定值，减少共享账号暴露的设备数；默认 off 原样透传。派生值不得写入日志/wiki，模式变更必须使旧 WS/session identity 自然失效。
- 响应模型计费把上游自报模型视为不可信输入：冲突声明、不可确定识别价格、媒体/搜索请求、价格更高、将非零基线归零或绕过渠道明示定价时一律回落原计费模型。
- 定时备份在多实例下使用 Redis leader lock 并以 PostgreSQL advisory lock 作 DB 层二次互斥；分卷恢复必须先校验 manifest、part hash/大小和整体 checksum，不接受缺卷、乱序或被篡改字节流。

## 认证与权限

后端中间件:

- JWT 用户认证: `backend/internal/server/middleware/jwt_auth.go`
- 管理员认证: `backend/internal/server/middleware/admin_auth.go`
- API Key 网关认证: `backend/internal/server/middleware/api_key_auth.go`
- Google/Gemini API Key 认证兼容: `api_key_auth_google.go`
- backend mode guard: `backend_mode_guard.go`
- 操作审计: `backend/internal/server/middleware/audit_log.go`
- 会话 IP/UA 绑定: `backend/internal/server/middleware/session_binding.go`
- 敏感操作 step-up: `backend/internal/server/middleware/step_up.go`

`APIKeyAuth` 对独占分组(exclusive group)做强制校验: 当 API Key 绑定的用户已不再被授权该独占分组时直接拒绝访问, 避免越权复用; 相关 middleware 单测在 `api_key_auth_test.go`。

API Key 认证缓存 miss 受 `api_key_auth_cache.lookup_concurrency` 约束, confirmed invalid/missing/malformed/deprecated-query 凭据还会进入进程内有界 abuse limiter；有效凭据和 Redis/DB 故障不消耗该预算。数据库侧 `auth_cache_invalidation_outbox` 只保存 key SHA-256, 通过两阶段 Redis invalidation 和本机 cache 清理让 API Key、用户、分组/授权变化在多实例收敛；健康端点不得回显明文凭据。

Google/Gemini 兼容认证必须复用 API Key 用户、分组与订阅校验, 不能只解析 `x-goog-api-key` 后跳过 group assignment; 相关边界集中在 `api_key_auth_google.go`。管理端修改用户角色时必须阻止删除/降级最后一名管理员。

Passkey / WebAuthn:

- `webauthn.enabled` 默认关闭；启用时 RP ID 必须是无 scheme/port/path 的域名, origins 必须是该 RP 域内的完整 HTTPS origin（仅 localhost 允许 HTTP）。这些值来自受信配置, 不从请求 Host/Origin 推断。
- 数据库 `passkey_enabled` 只可在有效 WebAuthn 配置基础上进一步关闭功能, 不能替代或放宽部署配置。公开设置与后台设置都使用 `configured AND setting-enabled` 口径, 防止移除配置后残留 true 值重新开放入口。
- discoverable login 强制 user verification, begin/finish ceremony session 短期存储且单次消费；登录入口有独立限流和 64 KiB finish body 上限。Passkey 注册与删除要求当前账号密码, 凭据列表/重命名/删除都校验 JWT subject 的 user ID。
- 模型广场的 `OptionalJWTAuth` 只在 Bearer token 存在时解析用户, 匿名请求继续执行公开策略；带无效 token 的请求不得静默降级为匿名。后端仍以 `model_plaza_enabled`、`model_plaza_require_auth`、backend mode 和分组可见性做最终授权。

动作验证码:

- Turnstile、腾讯验证码和阿里云验证码走同一类 action proof, 可保护登录、注册、OAuth start 和 Passkey begin。验证码失败必须 fail-closed；腾讯灾备 ticket、非 1 `CaptchaCode`、服务端配置不完整或 verifier error 都拒绝。
- 腾讯 secret 与阿里云 AccessKey Secret 不进入 public settings, 管理端读取只返回 configured 状态。前端只拿 AppID/scene/prefix/region 初始化 SDK, 提交 proof 后由后端调用 provider 校验。
- OAuth start 支持 POST 带 captcha proof；未启用腾讯验证码时仍保留 legacy GET start URL。修改认证入口时要同步 `auth_captcha_request_test.go`、OAuth captcha start 测试和 Passkey proof 测试。

管理端角色与细粒度权限:

- `AdminAuth` 支持 `admin` 和 `sub_admin`；完整管理员与传统全权 Admin API Key 绕过 JWT 子管理员细粒度检查。受限管理密钥走 `authenticateScopedAdminRequest` 与 `internal/pkg/adminaccess/catalog.go` 的独立方法/路径白名单，新接口默认拒绝；不能因审计主体为 admin 就视为全权。
- 子管理员权限以数据库最新用户为准, 不信任 JWT 内旧角色或前端菜单状态。检查键是 HTTP 方法 + Gin 路由模板, 白名单外默认拒绝并返回 `ADMIN_PERMISSION_DENIED`。
- 权限目录和白名单在 `backend/internal/service/admin_permission.go`；包含原订阅管理、使用记录、Token 分析，以及三个部门权限 `admin.organization_usage`、`admin.department_subscriptions`、`admin.department_members`。部门订阅权限与全站 `admin.subscriptions` 互斥，切换须显式确认，其他管理权限不自动追加。新增权限时必须同步后端 catalog/白名单、前端路由 meta/侧边栏/i18n 和允许/拒绝测试。组织负责人 `admin.organization_manage` 捆绑三项部门权限，只能经管理员的 `organization-scope` 配置，可访问 `/admin/departments*`、`/admin/organization/*`，以及订阅的 `assignable-groups`、assign、bulk-assign、`:id/extend`、`:id/revoke`、`DELETE :id`、`:id/restore`（服务层按组织范围在事务内鉴权；`bulk-action` 与 `/admin/users*` 不开放；规则见 `docs/features/organization-leader-design-cn.md`）；新增权限还须同步 `admin_permission_test.go`（unit 标签）的目录项数与写白名单。
- `admin.subscriptions` 子管理员允许 `POST /api/v1/admin/subscriptions/assign`、`bulk-assign`、`:id/reset-quota` 和 `reset-daily-filtered`；`admin.department_subscriptions` 负责人只允许后两个重置，且须通过仓储范围检查。使用记录清理、Token 立即索引、`bulk-action` 继续拒绝，订阅延期/撤销/恢复/删除只对组织负责人开放（全站订阅子管理员仍拒绝）；成员管理需另授 `admin.department_members`，仅放行专用五路由，不能访问完整 `/admin/users`、`/admin/departments`。无 `admin.subscriptions` 的子管理员中，只有组织负责人能分配或读取 `assignable-groups`。组织负责人的可分配分组、`can_manage` 和分配/批量分配/延期/撤销/恢复都要求分组归属其授权组织（D13，`subscriptionWriteGroupScope` 单一谓词）；只过滤前端下拉不算完成。归属替换 `GET/PUT /admin/groups/organization-scopes` 仅完整管理员（含管理密钥）；未设归属默认拒绝组织负责人（fail closed）。
- GPT 账号额度展示的 4 个 `/api/v1/admin/gpt-quota` 路由只给完整管理员，不进 `subAdminCommonRouteRules` 或任何权限白名单（`gpt_quota_display_test.go` 有拒绝测试）。用户侧 `/api/v1/gpt-quota` 只返回卡片白名单（不含账号 ID、原名、邮箱、尝试状态）。读取路径不得触发上游；主动采集只用 `QueryUsageReadOnly`，不得写 `accounts.extra`、调度键或触发 reset-credit/自动用卡，token 预检避免走到 `disableAccountMissingRefreshToken`。管理员豁免面板限流，刷新防重依赖 60 秒冷却 + singleflight，不依赖限流。详见 [[gpt-account-quota-display-design]]。
- GPT 降智测试：`GPTIQTestActor` 分开 `CanConfigure`（全站配置/题目写入/重评）与运行范围。`admin.gpt_iq_test` 放行全部 9 个 `/api/v1/admin/gpt-iq-test` 路由；`admin.organization_manage` 只放行查看、运行、批次详情、取消 4 个（`gptIQTestOrganizationRouteRules`），未改 I2 捆绑。`LoadActor` 每次重读：admin/完整 API Key → 可配置+全站；组织负责人 → `organization_access_grants` 范围，另持 `admin.gpt_iq_test` 只增加配置能力、不扩大范围；其他持新权限的子管理员 → 可配置+全站。负责人看到的账号列表、批次元数据、计数与退避都限其组织。用户读路径与配置页读取零上游调用；执行器不写账号状态；额度刷新失败、退避或未知时跳过不调模型。`POST/PUT .../cases` 审计按白名单重建请求体，题面只留 sha256 摘要（键名大小写不敏感），从不回退原文（`auditBodyPromptDigestRoutes`）。
- 依赖筛选数据必须使用 compact DTO。子管理员不得为筛选方便访问 `/admin/groups/all`、`/admin/proxies/all`（含代理密码）等完整管理接口；`/admin/accounts` 只对 `admin.accounts_operator` 开放。
- `admin.accounts_operator`（受限账号运维）只放行账号读取（列表/详情凭据按 DTO 脱敏）、`GET /admin/accounts/form-options`、新增类接口（`POST /admin/accounts`、`import/codex-session`、`openai/create-from-codex-pat`、`grok/sso-to-oauth`）、各平台 OAuth 链接/换码、`:id/test` 和 `:id/apply-oauth-credentials`。编辑 `PUT /:id`、删除、复制、调度开关、刷新 token、清错误/恢复状态、批量、CRS、导入导出、模型同步、计费探测、设置均拒绝。
- 账号表单依赖的 `GET /api/v1/admin/accounts/openai-request-timezones` 与 `GET /api/v1/admin/accounts/antigravity/default-model-mapping` 也属于 `admin.accounts_operator` 只读白名单：仅返回固定时区选项或默认模型映射，不读账号或设置，不触发上游。查询参数 `timezone` 不参与鉴权；其他子管理员权限不能访问。新增账号表单选项接口时须同步白名单和允许/拒绝回归；路由注册一致性测试只能发现白名单指向不存在的路由，不能发现新接口漏加入白名单。`GET /admin/accounts/upstream-billing-probe/settings` 仍只允许完整管理员，账号页首次加载和手动刷新都须跳过子管理员请求。
- 路由白名单不能证明接口无副作用。`AdminAuth` 给所有 `sub_admin` 请求打 `service.WithSubAdminAccountRestrictions`：Codex 导入命中已有账号时跳过（不改写、不建重复账号）；`AccountUsageService.tryClearRecoverableAccountError` 和 Grok 额度探测的限流恢复对子管理员不执行。Grok 探测在 singleflight 的独立 context 里运行，标记必须显式带入并单独作为 key；新增依赖请求 context 的限制时同样要检查 singleflight/`context.Background()` 断链。
- 受限账号运维的每个非 GET 白名单路由必须在 `accountOperatorActivityRoutes` 声明通知方式（`TestAccountOperatorWritesAreClassifiedForNotification` 强制）。新增类、重新授权和测试连接后的状态变化由 admin 路由组上的 `AccountOperator.ActivityTracker()` 异步发邮件给代码常量 `AccountOperatorNotifyRecipient`；邮件只含字段名/身份/状态，不含凭据值，发送失败只记日志，审计日志仍是操作留痕来源。
- 重新授权的 `extra` 合并不额外过滤 key；变更通过邮件里的"附加配置字段"列表暴露。测试连接沿用现有逻辑（可自定义 prompt/模式），测试成功会自动恢复限流/过载/临时不可调度。
- 受限账号运维两个 P1 已于 2026-10-25 本机复核：真实 JWT 导入链覆盖 update_existing 缺省/true/false，已有账号跳过且新账号照常新增；单条/批量/force 用量不清错误，Grok 双角色并发不混用限制。当前合同禁止查询直接清错误/清限流，仍保留快照缓存、真实 429 的保护性限流和 OpenAI 自动重置策略信号，不等于全部查询严格无副作用。证据见 `docs/features/sub-admin-accounts-operator-design-cn.md` §9–§10（审核已并入）。
- `admin_permissions` 只属于完整用户响应。`UserFromServiceShallow` 被 API Key、订阅、兑换码和用量日志等嵌套对象复用, 不得映射权限数组, 避免向无关响应扩散账号授权信息。
- 权限撤销后下一次管理请求立即失败。backend mode 下权限清空还必须结束前端会话, 避免“已登录但只能停在登录页”的脏状态。

OpenAI Agent Identity:

- `auth_mode=agentIdentity` 要求 PKCS#8 Ed25519 `agent_private_key` 和非空 `agent_runtime_id`; `task_id` 可缺省, 首次使用时按账号锁注册并持久化。私钥不得返回前端, runtime/task ID、AgentAssertion 和上游可能回显的凭据值在错误、日志与 ops 事件前也必须脱敏。
- task 被上游判定失效时每个调用链只允许恢复一次; 新 task 持久化后必须使该账号旧 WS 连接失效, 防止连接继续使用旧 assertion。account test、quota/usage query 及 HTTP/WS gateway 共用该认证边界。

管理面安全链:

- 管理端和用户管理面变更请求写入 `audit_logs`; action/path/request body/credential 必须先归一化、脱敏和截断。审计列表/详情受 admin auth, 全量清空不复用 sudo 窗口而要求现场 TOTP。
- `session_binding_enabled` 与 `step_up_enabled` 都默认关闭；管理设置请求使用可空字段, 旧客户端省略新字段时保持数据库现值。step-up 开启后, 账号/代理导出、S3 配置修改、备份创建/下载/恢复、管理员角色提升等敏感动作使用 15 分钟会话 grant；admin API key 不能取得该 grant, 未启用 TOTP 时明确返回 blocked error。开启前要求当前管理员已启用 TOTP, 关闭开关本身也必须二次验证。前端 `BackupView.vue` 的 S3 保存和 `SettingsView.vue` 的保存都必须经 `useStepUp`。
- 异步图片对象存储运行时设置位于 `/api/v1/admin/backups/image-storage`。修改存储目标会把生成内容导向外部账号, 因此 PUT 与备份 S3 一样必须通过 step-up；独立 `secret_access_key` 用 `SecretEncryptor` 加密入库, GET 清空 secret 只返回 configured 状态。选择复用备份 S3 时不再保存第二份凭据, 只保留图片 bucket/prefix 等覆盖项。
- Grok 视频生成成功后把 request ID 与原 user/API key 和实际上游账号绑定。status 与 `/videos/:request_id/content` 查找必须命中该绑定, 非所有者统一返回 not found；签名内容由原账号代理, 客户端只看到同源网关 URL。
- Composite group 不把客户端 public model 直接当作任意 provider 选择器：显式 route 的 target platform/endpoint 受 allowlist 与 group ownership 校验, 未命中时内置 detector 只识别已知模型族, 未知或歧义模型 fail-closed。resolved platform/model 放入请求 context 后再执行具体平台账号选择、配额和计费；根级 Responses/Chat/images/videos 入口仍在 composite 解析和 group gate 后执行本地 RequestArchive/RequestIntercept。
- Channel Monitor V2 的普通用户 API 必须在服务端脱敏, 前端隐藏只是 defense in depth。用户 snapshot/model/matrix 清零绝对请求数、token 数、延迟样本数和上游 attempt 计数, 并移除 group/model allow-list、忽略类别和 updater 等运营配置；`channel_monitor_hide_throughput=true` 时再清零 RPM/TPM, settings reader 缺失或不可用时按隐藏处理。用户排行只保留本人 ID、`is_self` 与 drilldown, 其他用户删除 ID/email/username 并改为匿名序号；管理员接口保留完整数据。
- 分组利润控制的开关、最低毛利率和安全缓冲属于内部经营信息, 只能通过 admin group DTO 返回；普通 `Group` 与浅层 DTO 不得暴露这些字段, 防止结合账号倍率反推成本上限。
- OpenAI Live 创建与 sideband 路由必须同时通过 API Key、OpenAI group、`allow_live` 和账号 endpoint capability 校验；call record 以哈希 key 存 Redis, sideband 接管还要逐项匹配 API key/user/group identity。attestation 明文只在 Apple Silicon macOS 本机生成, 存储前由服务端加密；Live controller、lease 续期、结束标记和最大时长共同防止跨请求并发绕过或重复写终态。
- `api_key_acl_trust_forwarded_ip` 是旧部署/升级兼容开关, 代码默认 `true`。开启时 API Key ACL、会话绑定和审计使用同一请求级快照（`Config.ForwardedClientIPSettings()`）, 原始转发头可绕过 Gin `server.trusted_proxies` 链；最多 16 个 `forwarded_client_ip_headers` 经规范化/去重后按配置顺序优先于 `CF-Connecting-IP`、`X-Real-IP`、`X-Forwarded-For`, 因此只应填写由可信边缘覆盖且外部不能伪造的 header。关闭后才由 Gin `server.trusted_proxies` / 直连 peer 作为统一权威来源, 此时自定义 header 不生效；trusted proxies 未配置或显式空时仅信任直连 peer。`deploy/config.example.yaml` 采用更安全的 false, 生产应按真实代理拓扑显式收紧。

Prompt Audit 安全与隐私边界:

- `backend/internal/securityaudit/` 叠加在既有内容审核链上, 默认关闭。已激活 blocking 模式对 Guard 不可用或非法响应 fail-closed 为 503；配置启动/reload 失败也只有在最近可解码的存储配置与全局 risk control 明确要求 blocking 时进入 degraded fail-closed。未观察到 blocking intent 时保持 off/已有非阻断模式, 让管理员仍能关闭或修复审计；async 入队失败不阻断当前请求, legacy moderation 仍照常执行。
- `blocking_latest_turn_only` 是 blocking 模式的可审计配置项；只有 Prompt Audit 与 blocking 都启用时管理端才允许修改, 配置变更摘要必须记录该值, 避免阻断扫描范围在无审计证据时漂移。
- Guard endpoint 只接受 HTTP(S) URL, 禁止 userinfo/query/fragment, HTTP client 不继承代理且 HTTPS 最低 TLS 1.2；当前标准 dialer 允许管理员配置私网、loopback 和保留地址, 因而 endpoint 是管理员信任边界, 不是面向不可信用户的 URL 输入。
- Guard token 通过现有 `SecretEncryptor` 加密后写入 `prompt_audit_config`, 管理 API 只返回 `has_token` / `token_status`, 不回显明文。Prompt Risk judge 的内部签名头必须从 handler 经 `securityaudit.Request` 继续传给 legacy moderation, 防止上游 Prompt Audit coordinator 接入后恢复 HTTP 回环递归。
- `ConfigManager.Public()` 只信任已成功加载的 snapshot。持久 setting 缺失会建立合法的默认关闭 snapshot；已有持久配置解密/激活失败且没有可信 snapshot 时, 管理端 GET 返回 503 `prompt_audit_config_unavailable`, 不能用默认值掩盖配置不可用。reload 失败但已有可信 snapshot 时继续返回旧 snapshot, load error 仍保持有界和脱敏。
- async 扫描原文在 Redis 最长保留 30 分钟；job 表不存原文, 但 migration 182 后 event 的 `full_prompt` 会持久化最多 65,536 rune 的未脱敏文本并在管理员详情返回。该字段属于高敏数据, 数据库访问、备份、保留周期和事件删除权限必须按原始提示词处理, 不能沿用 181 migration 的早期“原文不进 PostgreSQL”假设。

前端:

- `frontend/src/stores/auth.ts` 负责 token, refresh token, user, pending auth session。
- `frontend/src/api/client.ts` 自动附加 Authorization 和处理 refresh。
- `frontend/src/router/index.ts` 做 `requiresAuth`, `requiresAdmin`, backend mode, simple mode, payment/risk-control gate。

邮箱绑定:

- `AuthService.SendEmailIdentityBindCode` 和 `BindEmailIdentity` 会复用注册邮箱后缀白名单策略(`registration.email_suffix_whitelist` 对应 setting key `registration_email_suffix_whitelist`)。空白名单允许任意邮箱; `["@qq.com"]` 这类精确后缀和 `"*.edu.cn"` 这类通配后缀均按注册策略执行。
- OAuth/合成邮箱用户补绑真实邮箱时也会执行该策略, 防止绕过注册入口限制。
- 邮箱注册和验证码发送还会调用 `NormalizeEmailForAliasDedup` / `EmailAliasDedupProbes`, 对 Gmail 家族点号、`+suffix`、域名根点和大小写/空白做收件箱身份去重。公开入口的候选查询最多取 50 行并对 SQL LIKE 元字符转义；创建事务按字面量与收件箱 identity 双 key 加锁后复查, 防止并发别名绕过。普通管理端创建用户仍使用原 `Create` 合同, 不把注册策略扩散到所有写路径。

## 登录和 OAuth

认证路由集中在 `backend/internal/server/routes/auth.go`:

- 注册, 登录, 2FA 登录。
- refresh, logout。
- 忘记密码, 重置密码。
- LinuxDo, WeChat, OIDC, DingTalk, GitHub, Google OAuth。
- pending OAuth completion/bind/create account。

注册邮箱主域额度覆盖所有“创建新用户”入口: 邮箱注册、邮件验证完成、OAuth 自动注册和 pending OAuth 邮箱建号必须共用 `registration_email_suffix_whitelist` + `registration_email_domain_quota_enabled`。白名单非空且额度开关关闭时仍是严格白名单；开关开启后, 非白名单邮箱按 `publicsuffix.EffectiveTLDPlusOne` 归一的主域最多一个未删除账户。service 预查不能作为并发安全依据, repository 必须在同一 Ent 事务内取得邮箱字面量、收件箱 alias identity、主域三类 scoped lock 并复查后写入。邮箱“绑定”仍执行后缀白名单, 不把建号额度错误扩展为已有账户的通用绑定规则。

Grok OAuth session 与密码授权:

- PKCE session 优先存 Redis `oauth:session:xai:<session_id>`, TTL 30 分钟。只有 Redis `Set` 失败时才把该 session 标记为 process-local fallback；远端写成功后, Redis miss/error 必须返回 session not found, 不能用进程内旧副本复活已过期或已消费 session。
- code exchange 先校验 code、state（常量时间比较）、redirect URI、proxy 和 OAuth client 可用性, 再通过 Redis 原子 consume 或本地 `TryConsume` 单次消费, attempt 结束删除 session。校验失败不能提前烧掉 session, 已消费 session 不能重放。
- `gateway.grok.password_auth_enabled` 默认关闭, `/api/v1/admin/grok/oauth/capabilities` 是前端入口的权威；服务端 endpoint 在关闭时同样拒绝, 不能依赖 UI 隐藏。开启后 YesCaptcha 优先使用 `YESCAPTCHA_CLIENT_KEY`, 兼容 `YESCAPTCHA_API_KEY`, 缺失时 fail-closed 为 `GROK_OAUTH_CAPTCHA_KEY_REQUIRED`。密码和 raw SSO 只用于当次 password -> SSO -> Build OAuth 转换, 不持久化、不回显、不写日志。

高风险入口都通过 Redis rate limiter 做 fail-close 限流。

## 限流与并发

常见机制:

- 登录/注册/验证码等认证入口 Redis rate limit。
- Panel API 分层限流: 已认证 auth/user/payment/admin group 按 user ID 计数, user usage 重查询叠加 heavy bucket, public settings/退订仅对可公开路由客户端 IP 计数；默认完整管理员豁免。配置热路径使用 60 秒缓存, Redis 错误 fail-open；它用于保护数据库, 不替代认证、WAF 或 ingress invalid-auth limiter。
- API Key rate limit 和 subscription check。
- 订阅窗口维护属于鉴权正确性边界: 普通与 Google/Gemini API Key middleware 都必须在放行前同步完成 `EnsureWindowMaintenance` 并使用回读快照复核额度; 维护失败返回 500, 不允许用内存清零值 fail-open。
- User concurrency 和 account concurrency。
- 纯文本 embeddings/alpha search 使用 `gateway.text_max_body_size`（默认 32 MiB）, 多模态/media 继续使用 `gateway.max_body_size`（默认 256 MiB）；HTTP request header 另受 10 秒读取超时和 64 KiB 上限约束, 不设置全局 `WriteTimeout`。
- OpenAI WS ingress 生命周期使用独立于单 turn 槽位的 API Key 级 Redis lease。默认每 key 最多 64 条存活连接, lease TTL 60 秒、20 秒刷新; 容量满返回 WebSocket 1013, 缓存不可用或租约丢失时 fail-close。completed turn 之间默认 300 秒空闲超时, 两个限制都可用 0 显式关闭。
- RPM cache: 用户、用户 × 分组、上游账号维度。`groups.rpm_limit` 的计数键是 `rpm:ug:{userID}:{groupID}:{minute}`，不是全组共享 RPM；用户全局 `rpm_limit` 同时生效，user-group override 仅替代该用户在该组的默认值。实现见 `service/billing_cache_service.go#checkRPM`、`repository/user_rpm_cache.go`，回归见 `service/billing_cache_service_rpm_test.go`（上述路径均相对 `backend/internal/`）。
- Gateway scheduling: sticky session wait, fallback wait, snapshot/outbox, slot cleanup。
- 管理员配置的临时不可调度规则在已知请求模型时写入 model rate-limit, 只隔离 `(account, model)`；401 或无法确定模型时保留账号级语义。pool mode 仍应用显式规则, 但不能把模型级失败扩大为整账号阻断。
- OpenAI scheduler sticky escape: 当 sticky 账号 TTFT EWMA 或错误率劣化到阈值以上时可临时跳过 sticky, 配置位于 `gateway.openai_scheduler`。
- User message queue 可选串行/节流。
- 并发 slot 获取失败由 `backend/internal/handler/concurrency_error_response.go` 统一映射; `ConcurrencyCacheError` 必须返回 503 和明确的 service-unavailable 文案, 不应被归类为普通 429 限流。

相关路径:

- `backend/internal/middleware/rate_limiter.go`
- `backend/internal/service/concurrency_service.go`
- `backend/internal/repository/concurrency_cache.go`
- `backend/internal/service/rate_limit_service.go`
- `backend/internal/repository/rpm_cache.go`, `user_rpm_cache.go`

### 共享账号池的分组保底边界

- 分组 `daily_limit_usd/weekly_limit_usd/monthly_limit_usd` 是每个用户订阅的统一限额模板，准入按 `(user_id, group_id)` 的订阅用量校验，不是整组累计预算。用户平台配额也不共享，且 `BillingCacheService.CheckBillingEligibility` 只在余额模式检查该配额；订阅模式豁免。
- `account_groups` 支持同一上游账号绑定多个分组，额度仍属于同一个上游账号。现有配置可让普通组绑定共享账号和普通组专用账号，高用量组只绑定共享账号；保底账号必须拥有独立上游配额，并限制高用量用户使用普通组的权限/订阅。`is_exclusive` 控制用户授权，不会自动隔离上游账号。
- OpenAI 的 5h/7d 自动暂停阈值来自账号 `extra`（`auto_pause_{5h,7d}_threshold`、逐窗口 disabled 豁免）或全局默认，不区分分组且不修改 `schedulable`。拟议角色保护可复用候选过滤模式，但仅覆盖上下文默认值会被账号 override、disabled 或自动用卡提前放行绕过；需定义与原策略取交集的额外角色 gate。可保留评分算法，但候选集合、粘性命中和实际选号会变化；比例限制不等于绝对额度或并发保留。
- `resolveOpenAIQuotaUtilization` 在快照超过 2h 或预计 reset 已过时返回无暂停信号。该 fail-open 没有单次探测/累计消耗上界；响应头快照更新有 30 秒节流与异步写回，缺头或写失败可持续放行，不能称为“一批有界泄漏”。高用量保护若需保守拒绝，要有独立后台刷新；保留原 fail-open 则需另行设计并证明探测上界。
- 主动读取入口包括账号用量管理、OpenAI quota GET/refresh、自动用卡及重置工作流；普通账号 `getOpenAIUsage` 还会调用 `probeOpenAICodexSnapshot`，不全经 `QueryUsage`。未发现覆盖全部角色暂停账号的独立定时刷新。`OpenAIQuotaService.QueryUsage` 查询返回不等于额度与调度快照已持久更新，后台需闭合规范化、较新版本写回及缓存可见链路。
- OpenAI Codex 快照没有绝对额度字段；分组日桶仅按 group 累加 `actual_cost`。按账号/资源范围分析需读取 `usage_logs` 等合适明细；倍率前 `total_cost` 可减少用户倍率干扰，但仍是价格口径，不自动等于物理额度。费用增量与百分比增量拟合只提供需验证的估计，可能受池外消耗、模型结构和窗口重置影响。
- WS 后续轮次的 `BeforeTurn` 包含利润门复核、定价冻结及槽位重抢，`BeforeRequest` 包含模型白名单和审核，均不重跑 billing eligibility 或账号额度过滤，角色保护需单独接入。OpenAI 账号 gate 对非 OpenAI 直接返回不暂停；只有实际经过该 gate 的选号/复核才可能覆盖。Gemini、Grok 和 Anthropic 兜底不能因调用了公共 billing 入口就宣称自动覆盖；重试与兜底的角色身份须明确，不能随资源切换洗掉限制。
- `GroupCapacityService` 汇总关联账号的并发、会话和 RPM；`groups/usage-summary` 展示分组费用。两者都是观测接口，不提供按池余量或整组累计用量自动暂停高用量组的准入机制。手动停用分组可阻止后续鉴权请求，但不等于自动阈值控制或取消已发往上游的请求。
- 核对入口：`backend/internal/service/billing_cache_service.go`、`user_subscription.go`、`group_capacity_service.go`、`openai_gateway_scheduling.go`；`backend/internal/repository/account_repo.go#queryAccountsByGroup`；`backend/internal/server/middleware/api_key_auth.go#validateAPIKeyGroupAvailable`。
- 唯一文档 `docs/features/shared-compute-pool-design-cn.md`（需求、三方案对比、推荐路线、参数、两阶段实施与自动暂停/恢复；已并入独立设计说明、汇报稿与两次评审）；两阶段实施及自动暂停/恢复均为建议方案，不能视为已上线能力。共享池保底需求应扣除独立保底已覆盖部分，避免重复预留。
- 离线交互汇报版：`docs/presentations/shared-compute-pool-protection-report-cn.html`，内嵌三张 SVG、共享模式对比及暂停/恢复演示。1000 总量、200 暂停线、300 恢复线和两次有效观测均为示例，不是生产参数；演示与真实网关无连接。
- 方案决策对比演示：`docs/presentations/shared-compute-pool-three-options-comparison-cn.html`（2026-09-21 源码核对修订）：方案一按完整的“独立保底账号＋自动保护”比较，方案二为分组标识加“普通组近 7 天累计用量 × 1.05”的全共享触停，方案三在二上增加最低保底、数据过期保护和高用量组分级限速，方案四为在既有账号级自动暂停上按分组角色区分阈值的替代路线。页面先列前置门槛（快照仅百分比、日桶无资源维度、无后台刷新、过期 fail-open、WS `BeforeTurn` 不重跑准入），门槛未满足的二/三标记“暂不可实施”，评分不折算门槛；另含准入覆盖矩阵。演示改为按账号周重置事件恢复（离散归零，E 模型保留迟滞与两次观测，方案四无迟滞并沿用过期/预计重置放行语义）；总量 1000、普通组历史 200、动态线 210、方案一独立额度 300、方案四等价保留 200 及限速档位均为示例，非已实现能力或生产参数。三、四都不具备独立账号隔离，也不能保证覆盖突发需求；建议区改为先以方案四观察模式验证阈值与刷新，再决定是否升级二/三或选一。
- 现有 OpenAI 路由按分组/平台获取 scheduler snapshot，随后过滤模型、transport、健康、quota 等条件，并在选中账号路径按需回读 DB；不是每次请求查询全部上游额度。`openai_gateway_usage.go#updateCodexUsageSnapshot` 从响应头更新额度，`OpenAIQuotaService.QueryUsage` 提供主动查询；`setting_gateway_runtime.go#GetOpenAIQuotaAutoPauseSettings` 的配置读取使用本机缓存和异步 singleflight 刷新。复用这些模式不等于已有整组保底机制。
- 动态保底的拟议性能边界：后台汇总历史需求并按额度更新事件/有界定时任务更新保护快照，请求只读取有版本和有效期的状态；组级限速需共享原子计数。过期/缺失状态对受保护的高用量流量按明确的保守规则处理，禁止在网关请求中同步遍历上游或全表统计；需要独立刷新已暂停账号，避免无响应头更新导致无法恢复。
- 动态保护范围必须匹配现有路由实际可用且配额可互换的账号/模型集合，按真实配额主体去重；5h 与 7d 是并存约束，不能相加，未来 reset 也不能提前计入当前容量。普通组能使用的稀缺模型子池不能被其它模型余量掩盖。首期宜约束在明确且稳定的资源范围；重叠池、多个重置窗口和强一致额度预占会扩大原人日估算。
- 新准入逻辑应只影响受限组，不全局改账号 `schedulable` 或已有人为状态；放行仍需经过原调度器。若进一步增加按组保护特定账号的过滤，必须覆盖候选、sticky、fallback、选中复核和 WebSocket 逐轮路径，属于调度接入而非纯外围检查。缓存控制只能提供有延迟的保护，5% 不自动覆盖在途及尚未反映的消耗；严格额度保证需同单位预算与原子预占/结算机制。
- 2026-09-21 方案范围修订：用户计划把含 5h 限额的账号移出目标号池，当前汇报按周额度目标池设计，不把账号已移出写为事实。真实路由现有 5h 检查不因此删除；移出与路由可达范围核验是部署前置条件。周账号容量和 reset 时刻仍可不同，预计 reset 只触发后台刷新，实际确认的新余量才能计入；暂停期间仍需独立刷新。HTML 增加分批恢复第四场景、后台计算与请求缓存准入分工、边界及验收表。
- 周池拟议合同：方案二仍用同资源范围普通组滚动 168h 消耗 × 1.05；方案三再取人工最低保底。有效余量为可信当前周余量减去尚未反映的消耗修正，在途与已完成未反映消耗需要去重，不能对已被上游快照计入的部分重复扣减。没有可靠同单位计量/修正时属于近似控制，严格预占和跨池预算协调不在原轻量人日估算内。
- 方案复核补充：历史受限/新用户会低估需求；七天样本清理、角色和账号范围变动必须更新策略版本；一个账号失效先剔除其可信供给，整体状态过期才对高用量保守拒绝。保底超过可用容量时明示资源不足，不自动压低保底；恢复需独立的新鲜快照，重复读同版本不算多次观测。其它模型余量、共享凭证和池外消耗不能被漏计或重复承诺。
- 账号数、累计周额度和瞬时并发是不同维度。保底触停应使用同口径、去重且符合目标模型范围的有效周余量；配置并发/实际占用衡量瞬时服务压力，不能乘入周额度或代替真实吞吐。`ConcurrencyService.AcquireAccountSlot` 的 `maxConcurrency<=0` 表示不限制，不可把 0 当作零容量求和；`Account.EffectiveLoadFactor` 可能覆盖评分分母，实际抢槽/等待仍使用账号 `Concurrency`。`GroupCapacityService` 的容量汇总是观测值，共享账号跨组会重叠，不能把多个组的汇总再直接相加。
- 保底余额并不保证并发可用：高用量组可在未触额度线时占满共享槽位。最少源码改动的隔离方式是配置普通组专用账号，并同时验证其周额度与并发能力；方案二保留原路由，只新增动态额度准入，不能宣称已预留普通组并发。若要共享账号并硬预留普通组并发，需新增组/池级原子槽位与租约释放、超时、重试及 WS 逐轮合同，属于独立容量控制范围，工作量高于单纯触停。
- 独立设计需求与 2026-09-22 复评结论见 `docs/features/shared-compute-pool-design-cn.md`：角色百分比政策不等价于 `U7×1.05`，增大已用比例阈值 T 会减少名义保留。用户授权后已修订同路径 HTML 的文档与演示；这不代表后端角色 gate 已实现。
- 2026-09-22 HTML 当前版：四方案按 82/69/71/83 条件性规划分比较，第四为修正设计目标（旧稿复评 74），投入 3–5 人日。第四明确原账号规则与额外角色检查取交集，高用量未知/过期/待重置确认时不放行；后台查询必须经过较新快照写回并对调度可见，首期按已确认 OpenAI 周池及约定文本 HTTP/WS 范围。演示为四方案各自的三账号数组，容量 500/300/200，账号分别重置、数据时效独立，包含偏斜消耗第五场景和 T 调节；同一快照不重复增加恢复观测。原规则豁免或用卡不自动绕过角色门，未知单次输出仍可能越线。真实计量、并发保障和多平台覆盖仍未验收。
- `backend/internal/service/scheduler_snapshot_service.go`
- `backend/internal/repository/scheduler_cache.go`, `scheduler_outbox_repo.go`

## 幂等

- 用户自助日重置必须显式非空 Idempotency-Key，不能受 observe_only 放宽；scope 隔离认证用户，指纹含具体订阅 ID＋quota_date，TTL 显式 48 小时。缺少 coordinator/事务/提交后回调能力拒绝写入；扣次、日清零和成功结果原子提交，只有提交后执行本机/billing/跨实例缓存失效。
- 自助锁查询同时限定当前 user_id、subscription_id、未删除；其他用户与不存在订阅统一 404。策略 GET/PUT 不在任何子管理员白名单；管理员在用户入口仍受次数约束。BackendModeUserGuard 开启后仍拦截非完整管理员。
- 自助 rollout 三态由服务端策略控制：`off` fail-closed、`admin` 只允许完整 `admin` 角色、`all` 才允许普通用户；sub_admin 不因订阅管理权限获得自助入口。线上灰度先用 `admin`，验证完成再切 `all`。
- 自助次数的组织归属只看当前邮箱域名。注册邮箱验证 `IsEmailVerifyEnabled` 是可关闭的开关；关闭时任何人都能注册 `@xunyou.com` / `@wsdashi.com` 邮箱。给三类组织配置不同上限前，必须确认邮箱验证处于开启状态，或能用其他方式保证这些域名的账号受控。
- 未知网络结果及其重试遇到 401/408/429 时沿用原键原日期（按订阅存 sessionStorage，关闭弹窗、刷新页面后仍沿用），不能把前置鉴权/限流拒绝当成原操作失败；处理中/退避遵守 Retry-After。确定业务拒绝结束原操作，日期变化须刷新并重新确认。旧成功响应只作为回执，不覆盖当前查询结果；旧日期请求即使幂等记录过期也不能执行新日清零。

幂等服务:

- `backend/internal/service/idempotency.go`
- `backend/internal/repository/idempotency_repo.go`
- schema: `backend/ent/schema/idempotency_record.go`

配置:

- `idempotency.observe_only`
- `idempotency.default_ttl_seconds`
- `idempotency.system_operation_ttl_seconds`
- `idempotency.processing_timeout_seconds`
- `idempotency.failed_retry_backoff_seconds`
- `idempotency.cleanup_interval_seconds`

新增关键写接口, 尤其支付, 余额, 订阅, 系统操作, 应考虑 `Idempotency-Key` 和失败重试语义。

`POST /api/v1/admin/subscriptions/reset-daily-filtered` 无视全局 `idempotency.observe_only`, 始终强制非空 `Idempotency-Key`; coordinator 或事务能力不可用时 fail-close。scope 为 `admin.subscriptions.reset_daily_filtered`, 规范化后的五个筛选字段参与幂等 payload, 同键同 payload 重放既有 `reset_count`, 同键不同 payload 按通用幂等冲突处理。订阅批量 UPDATE 与幂等 `MarkSucceeded` 在同一 Ent/PostgreSQL 事务内提交, 标记失败会回滚 UPDATE；缓存只在提交成功后失效。执行失败后的 `MarkFailedRetryable` 使用保留 context values、但不继承请求取消信号的独立 2 秒有界 context, 不得复用已经取消的请求 context 而让记录滞留在 `processing`。`Commit` 返回错误且结果不确定时, coordinator 使用独立短超时 context 回读记录；只有 status、request fingerprint、HTTP status 和 stored response 全部与本次执行一致才恢复成功并执行 post-commit callback, 否则继续 fail-close。共享 billing cache 删除与跨实例发布使用固定 worker 和单个总时间预算、独立 context；预算耗尽会记录跳过任务数和有限 cache-key 样本, 未失效缓存依赖既有 TTL 最终收敛。缓存失败不回滚或伪报数据库更新失败。

`POST /api/v1/admin/accounts/:id/duplicate` 只允许复制静态凭据账号。账号、groups priority 和 scheduler outbox 必须原子落库, 新账号默认 `schedulable=false`, quota/probe/cache/临时调度状态不得复制; credential shadow 和 OAuth/Agent Identity 等旋转凭据账号拒绝。幂等恢复身份绑定 admin actor、source account 和 `Idempotency-Key`; ambiguous commit 只能查询已创建副本, 不能重放 create side effect。

幂等响应入库前会做脱敏和长度裁剪; `MaxStoredResponseLen` 截断必须使用 UTF-8 安全边界(`truncateUTF8`), 避免把多字节字符切坏后写入不可解析响应。

## URL, CSP 与响应头

配置位于 `security`:

- `security.url_allowlist.enabled`
- `upstream_hosts`, `pricing_hosts`, `crs_hosts`
- `allow_private_hosts`
- `allow_insecure_http`
- `response_headers.enabled`
- `security.csp`
- `proxy_probe.insecure_skip_verify`
- `proxy_fallback.allow_direct_on_error`

相关代码:

- URL 校验: `backend/internal/config/config.go`
- Security headers: `backend/internal/server/middleware/security_headers.go`
- CORS: `backend/internal/server/middleware/cors.go`

CSP 注意点:

- 默认策略是 `config.DefaultCSPPolicy`; 部署可用 `security.csp.policy` 覆盖。
- `security_headers.go` 的 `requiredCSPDirectiveValues` 是"旧自定义策略缺新指令"的运行时补丁列表(支付 SDK 域名、`img-src blob:` 等都走这里)。给 CSP 加新的必需指令时**必须同时改默认串和该列表**, 否则覆盖了 policy 的存量部署不会生效。
- 0.1.171 默认 CSP 已包含腾讯验证码 `https://turing.captcha.qcloud.com` / `https://*.captcha.gtimg.com` 与阿里云验证码 `https://*.alicdn.com`。新增或替换验证码 SDK 域名时同样要同步默认 CSP、运行时补丁列表、`deploy/config.example.yaml` 和安全头测试。
- `img-src` 必须含 `blob:`: 图片生成页原图预览用 `URL.createObjectURL`, 缺了会被浏览器静默拦截(dev 无 CSP 头, 只在生产复现)。
- 图片生成页可按用户显式勾选把网关 API Key 明文存入 localStorage `image-gen-key-v1`: 同源脚本(含 CSP 放行的第三方脚本)可读取, 不做前端"加密"; 默认不保存, 站内登出不清除, 页面提供清除入口。模型发现只向与两种生图端点同 origin 的地址发送 Key, 不跟随重定向, 且只在回车/加载按钮等显式操作时发送(防密码管理器自动填入的登录密码被发出, `autocomplete="off"` 不可依赖); 服务端错误回显的 Key 按请求快照脱敏后才展示。
- 前端渲染 public settings 时, `site_logo` 和 `doc_url` 必须经过 `sanitizeUrl`; 邮件模板中的 `site_name` 必须 HTML escape。不能依赖管理员输入天然可信, 对应回归测试在 layout URL sanitization 与 `email_html_escape_test.go`。
- `Server-Timing` 默认关闭。开启后只为 admin UI 或 allowlist 内的 authenticated user UI scope 收集; `X-Admin-UI-Request: 1` / `X-User-UI-Request: 1` 只是 scope signal, 不能替代认证。响应写出前必须再按 context role 与 user path allowlist gate: 管理员可读取已收集的 admin/user UI timing, 普通已认证用户只能读取 allowlisted user API; 未认证请求、公开 payment/webhook 和 AI gateway 不得返回 SQL/Redis/依赖耗时。CORS allow/expose headers 必须与两类 UI signal 和 `Server-Timing` 保持同步。
- embedded static cache 只信任 `assets/` 下文件名中的 8 字符 fingerprint; 只有这类资源可返回一年 immutable。unhashed assets、默认 `logo.svg`、favicon、HTML/SPA 和根级 API fallback 都不得长缓存; Caddy 不应覆盖后端的 fingerprint 判定。
- `UPDATE_GITHUB_TOKEN` 只允许发送到精确的 `https://api.github.com` release API, redirect 离开该 host 时必须剥离 Authorization；release asset/checksum 下载客户端保持匿名, 不能把 token 扩散到下载 URL 或日志。

生产环境要谨慎允许 HTTP, private hosts 和 proxy fallback direct, 避免 token 泄露和 SSRF 风险。

Grok endpoint 也属于 URL 信任边界:

- Grok OAuth 默认走 CLI subscription proxy; 空 `base_url` 或旧官方 `api.x.ai[/v1]` 值会归一到该 proxy。
- OAuth 自定义 `base_url` 必须通过 `xai.ValidateTrustedBaseURL`; 未允许 unsafe override 时, 普通第三方 host 回落默认 proxy。
- Grok API Key 无自定义值时走官方 `https://api.x.ai/v1`。上游模型同步只支持 API Key, OAuth 同步显式返回 unsupported; 同步路径在 `security.url_allowlist` 开启时通过 `AccountTestService.validateUpstreamBaseURL` 执行 upstream host/HTTPS 约束, 关闭时按 `allow_insecure_http` 只做格式校验。真实转发默认安全模式下, OAuth 自定义 `base_url` 经 `xai.ValidateTrustedBaseURL` 的可信 host allowlist, API Key 自定义 endpoint 由 `xai.Build*URL` / `ValidateBaseURL` 约束为公共 HTTPS 且路径为 `/v1`; `XAI_ALLOW_UNSAFE_URL_OVERRIDES` 开启后两者只做格式校验。不要把模型同步、OAuth 转发和 API Key 转发误认为同一 URL 校验路径。

客户端可控的 Responses 子路径或 Gemini 模型名在拼入上游 URL 前必须通过闭集 path allowlist。单段只允许 ASCII 字母、数字、`_`、`-`、`.`, 并拒绝空段、纯点段、超长段和过深后缀；校验发生在 URL 解码之后, 失败应返回明确错误, 不能依赖原始百分号编码或静默改写。Gateway route 的 guard 必须位于 `RequestIntercept` 前, 避免拦截器抢先返回成功而绕过路径校验。

## 网关可靠性

网关相关可靠性配置:

- `gateway.max_body_size`
- `gateway.upstream_response_read_max_bytes`
- `gateway.proxy_probe_response_read_max_bytes`
- `gateway.stream_data_interval_timeout`
- `gateway.stream_keepalive_interval`
- `gateway.image_stream_data_interval_timeout`
- `gateway.max_line_size`
- `gateway.request_archive`
- `gateway.request_intercept`
- `gateway.openai_compact_model`
- `gateway.openai_ws`
- `gateway.large_request`

请求链路会记录 request id, ops error, request archive, 并可使用 request intercept 动态改写/阻断。

Grok `/v1/*` media/voice/search 路由继承 gateway group 的审计链；根级兼容别名 `/videos*`、`/tts`、`/stt`、`/custom-voices*`、`/realtime`、`/web_search`、`/x_search` 不在该 group 内, 必须在每条 route 上显式保留 `RequestArchive` 后 `RequestIntercept` 的顺序。新增别名时要同时覆盖 API Key/group/composite gate、审计/拦截和 route coverage 测试, 不能只接 handler。

native OpenAI HTTP streaming Responses 的 first-output guard 默认关闭。启用后 deadline 从 attempt 开始并包含响应头等待; 首次语义输出前最多暂存 8 MiB, 只允许 keepalive 等非语义字节先行, 超时/溢出后清理 attempt 并最多换账号一次。该机制不覆盖 passthrough/WS, 也不能撤销已经发生的上游计算或用量, 因而 failover 重放可能造成重复上游计费; 开启前必须把该风险纳入成本与幂等评估。
OpenAI proxy stream circuit 默认启用, `gateway.openai_proxy_stream_circuit.disabled=true` 时完全不记录或隔离 proxy。启用时只把非取消/非 deadline 的 Responses SSE 中途断流计入 proxy-ID 本地观察, 同一断流 burst 在短时间内合并为一次；达阈值后临时跳过该代理, 成功流清除观察且 TTL 自动恢复。状态有界、仅进程内且重启清空；若隔离导致首轮无账号而仍有被隔离代理, 第二轮必须忽略 quarantine fail-open, 不能由熔断制造“无可用账号”。日志只记录 proxy/account/request ID 与经过 `sanitizeUpstreamErrorMessage` 的错误, 不输出上游凭据或原始响应。

OpenAI 官方 endpoint 的上游 payload 必须避免透传非官方 top-level thinking 字段:

- Responses API 使用 `reasoning` 表达推理控制, `thinking` 在发送上游前删除。
- Responses passthrough 路径也必须调用 `sanitizeOpenAIResponsesOfficialRequestBody`, 不只是在 native/bridge 路径过滤; OpenAI API Key 透传时要保留 `reasoning`、删除顶层 `thinking`。
- Chat Completions raw 直转保留 `reasoning_effort`, `thinking` 在发送上游前删除。
- 新增上游协议字段时优先放入对应 endpoint 的显式 allow/sanitize 逻辑, 不做跨平台全局删除。
- `/responses/compact` 上游不接受 `tool_choice`, Codex image-generation bridge 对 compact 请求必须整体跳过工具注入/压缩桥接注入; compact 使用独立默认模型/账号级 mapping, 不应影响普通 Responses。
- OpenAI credential failover 从 ChatGPT/Codex OAuth 切到 API Key 等跨模式账号时, 必须删除带 `encrypted_content` 的整个 reasoning input item, 不能只清字段后留下空 reasoning skeleton；没有 encrypted content 的历史 reasoning 保留。JSON 重建使用 `UseNumber`, 避免大整数精度漂移。
- `x-codex-routing-hint` 是 gateway-owned header。HTTP/passthrough/WS 构建器都必须先大小写不敏感地删除客户端输入和 account header override 中的同名值；仅 OpenAI OAuth 账号可从最终映射 model 与规范化后的 service tier 重新生成, API Key/provider credential 路径保持无该 header。model 含 `;`/`=` 或 header value 非法时不生成；诊断日志只记录最终派生值和 `routing_hint_generated` 布尔值, 不记录 header、token 或凭据。WS 中该 hint 只影响新连接的软 affinity, 不能变成 continuation 的硬兼容键。

Anthropic OAuth/SetupToken 请求体默认启用客户端 dateline 归一化(`enable_client_dateline_normalization=true`):

- 实现位于 `backend/internal/pkg/anthropicfp` 和 `GatewayService.normalizeClientDatelineIfEnabled`。仅对 Anthropic OAuth/SetupToken 账号生效, API Key 账号和非 Anthropic 平台跳过。
- 归一化只扫描顶层 `system` 文本或 `messages[].content` 文本里的 `<system-reminder>...</system-reminder>` 块, 将客户端可能注入的撇号/日期分隔符指纹还原为 `Today's date is YYYY-MM-DD.`; 不扫描用户自由正文、tool_use/tool_result 或代码块。

历史 thinking block 过滤是协议感知的(`internal/service/thinking_protocol.go`), 不能跨上游一刀切:

- `ResolveThinkingProtocol(model)` 按厂商前缀判定协议族: `anthropic-strict`(claude-/opus-/sonnet-/haiku-, 缺失/非法签名应剥离)、`passback-required`(deepseek-/kimi-/moonshot-/glm-/minimax-/qwen*-thinking, 历史 thinking block 必须原样回传, 预过滤会导致上游 400)、`unknown`(其他, 保守不剥离)。
- 传入的 model 语义随调用路径不同: Anthropic gateway 传 `mappedModel`(账号 model mapping 后的上游 model), Gemini messages compat 传 `originalModel`(客户端 Anthropic 请求 model)。改 `FilterThinkingBlocksForRetry` 调用时要传对路径对应的 model。
- 国产模型 `thinking.type=enabled` 走 fallback: `ApplyThinkingEnabledFallback`(`gateway_request.go`)在 billingModel 判定后按需补 `reasoning_effort` 默认值; MiniMax M 系列 `thinking.type=enabled` 改写为 adaptive。Responses->Chat fallback 路径必须在 `billingModel` 算出后再调用。
- `/v1/chat/completions` 缺省 effort 注入(`applyDefaultOpenAIReasoningEffort`, 开关 `gateway.openai_default_reasoning_effort` 默认空=关闭): 同样在 billingModel 算出后判定, **强制模型门控**只对 `SupportsOpenAIReasoningEffort`(GPT 主版本 ≥ 5 / o1、o3、o4)的推理模型注入——向 gpt-4o / 第三方模型注入 `reasoning_effort` 会被官方上游 400 拒绝, 故门控不可省。用 `gjson.Exists()` 判定"是否已指定"而非归一化值, 避免覆盖客户端显式的 `none`/`minimal`; 模型名后缀(`gpt-5-high`)也视为已指定; gate `messages` 存在排除 Responses-shape 透传。默认关闭。命中本地 Astra 规则时已写入档位，不再由全局配置补值。

Codex CLI only 客户端限制(`openai_client_restriction_detector.go` / `engine_fingerprint_signal.go`):

- 账号级 `codex_cli_only` 开启后才进入检测; `gateway.force_codex_cli` 是全局旁路放行, 仅用于兼容兜底。
- 检测顺序是黑名单 deny、官方 UA/originator、全局白名单、app-server 开闸、官方候选版本范围、engine fingerprint AND 硬门。黑名单为 OR deny; 白名单为 originator + UA 双因子 AND allow。
- `codex_cli_only_engine_fingerprint_signals` 是 JSON 数组, 每条 `required=true` 之间 AND, 同条 `match` 变体 OR; 默认种子只要求 `x-codex-` header prefix。旧 `codex_cli_only_allow_body_engine_fingerprint` 只作为迁移输入, 运行时看统一 signals。
- app-server 有全局开关 `codex_cli_only_allow_app_server_clients` 和账号级 `codex_cli_only_allow_app_server`; 任一开启会把未列名 app-server client 作为候选, 但仍需通过 engine fingerprint 门。
- 白名单条目可设置 skip engine fingerprint, 风险高于默认策略, 只应用于确实不发送 Codex 引擎指纹的可信第三方客户端。

Codex OAuth reasoning 续轮可靠性:

- `applyCodexOAuthTransform` 在请求带 `reasoning` 时补齐 `include:["reasoning.encrypted_content"]`; `filterCodexInput` 保留 reasoning item 的 `encrypted_content`/`content`/`summary`, 但剥离 `rs_*` id 并在缺失时补空 `summary`。不要恢复旧的"丢弃 reasoning item"策略, 否则多轮 Codex 推理上下文会丢失。
- Codex models manifest 的 401 只对 plain OpenAI OAuth 账号进入共享 token/rate-limit 状态机：普通无效 token 临时摘除并允许换号, `token_revoked` / `token_invalidated` 才永久禁用。Agent Identity 的 401 可能仅表示 task 失效, 必须保留独立 task recovery；自定义 API Key 上游的 `/models` 认证可能与 chat 不同, 401 不得禁用账号或自动 failover。

Prompt Risk 关键词规则与 LLM 语义复核(`content_moderation.go` / `prompt_risk_judge.go`):

- Prompt Risk 是内容审核前置阶段: 先从网关请求体抽取 prompt, 按独立 `prompt_risk_config` 做关键词/正则/等级评估; block 模式下命中拦截会短路请求, observe 只记录后继续既有内容审核。
- LLM 语义复核 judge 仅在关键词规则将要真正拦截、且命中等级在 `judge.trigger_levels` 内时触发; 调用 OpenAI 兼容 `/v1/chat/completions`, 失败、超时、非 2xx 或无法解析结果一律 fail-open, 降级为观察放行, 避免语义复核故障扩大为生产拦截。
- judge `base_url` 复用 `security.url_allowlist.upstream_hosts` 出站校验: 开启 `security.url_allowlist.enabled` 时必须命中 allowlist, 且私网/localhost 是否允许由 `allow_private_hosts` 决定; 关闭 allowlist 时只做 URL 格式和 scheme 校验。`fail_open` 不是配置项, judge 失败固定 fail-open。
- judge HTTP 调用有固定进程内并发闸门和成功响应体上限; 闸门满载、响应体超限、超时、非 2xx 或解析失败都按 judge error 记录并 fail-open。
- judge 走本网关或同域 base_url 时会形成真实 HTTP 回环。出站 judge 请求会携带 `X-Sub2API-Prompt-Risk-Judge`, 头值由 judge API key 和请求体派生; 入站内容审核只在 judge 当前启用且该头能用当前 judge key 与原始请求体校验通过时跳过整个 Prompt Risk stage, 防止二次 judge 或关键词规则反向拦截 judge 请求。不要把该头当作外部可配置开关暴露。
- 如果 judge 使用本网关 API Key, 仍建议使用专属 API Key / 分组, 便于计费、审计和故障定位; 不要复用普通用户 key。
- 管理端 Prompt Risk 在线测试器只调用 `TestPromptRisk` 评估关键词规则, 响应 `scope=keyword_rules_only` 且 `judge_evaluated=false`; 它不调用 LLM judge, 不能作为 judge 语义复核效果的验收入口。
- 内容审核关键词 block 会把命中的具体关键词写入 `content_moderation_logs.matched_keyword`, 管理端风险控制列表和详情展示该字段; 记录前仍需走既有输入摘要/脱敏边界。
- 内容审核配置可选择 `proxy_id`: 配置保存和 API Key 测试中省略/null 表示不覆盖或沿用, `0` 强制直连, 正 ID 使用指定代理。持久配置只返回 ID, 不回显 API Key；正 ID 保存时只校验代理记录存在, 不校验 active/未过期, inactive 或 expired 当前只记录 warning 后继续使用。保存内容审核配置会立即清空内容审核代理缓存；其他代理记录变更没有 invalidation hook, 最迟在固定 1 分钟缓存 TTL 后生效。解析代理或创建 HTTP client 失败仍必须使该审核调用失败, 不能静默直连绕过管理员出口边界。
- `risk_control_enabled`、`content_moderation_config` 和 `prompt_risk_config` 共用 stale-while-refresh runtime snapshot; blocked keywords 在 snapshot 构建时预编译 matcher。保存内容审核或 Prompt Risk 配置会立即替换对应 snapshot 部分, 通用 settings 成功保存总开关后也必须通过回调立即原子替换已有 snapshot 的 enabled 状态; 后台刷新失败继续使用最后一个有效快照并按 TTL 退避, 不得清空策略或把 settings 故障扩散到网关热路径。
- 内容审核可指定 `proxy_id` 访问审核上游。保存配置时会校验代理存在；运行时代理解析结果按 proxy ID 缓存, 配置刷新会清缓存。测试 API 中 `proxy_id=nil` 沿用保存配置, `proxy_id=0` 强制直连, `proxy_id>0` 使用指定代理。代理失效不能回退到未授权直连而掩盖运营配置错误。

分组利润控制:

- 利润控制是调度准入过滤, 不是账单扣费修正。候选账号倍率越过阈值时会从本次候选池排除；全池耗尽时仍走标准 no available accounts 语义, 不应暴露内部利润配置。
- 下游倍率 D 固定为请求/turn 的定价时刻, 与最终 `RecordUsage` 高峰因子口径一致；上游倍率 U 取账号 `rate_multiplier`, 可由运营手工维护或 upstream billing probe 写回。配置读取失败 fail-open 并采样告警, 避免配置抖动扩大成全站不可调度。

cyber 内容审计硬阻断(`openai_cyber_policy.go` / `openai_cyber_session_block.go`):

- 上游 `error.code=="cyber_policy"` 命中时由 gateway 层 `MarkOpsCyberPolicy` 在 gin context 写一次性标记(同 turn 只记一次, WS 多轮每 turn 结束 `ClearOpsCyberPolicy`); compat 出口(`ForwardAsChatCompletions`/`ForwardAsAnthropic`)返回哨兵 `errOpenAICyberPolicyForwarded`, handler 落 tokens=0 免费用量行(对齐 `/v1/responses`): 不计费、不 failover、不二次写响应。前端 usage 请求类型新增 `cyber` 维度(label/badge/export, 与 stream 正交, 不映射 legacy stream)。
- 会话级自动屏蔽默认关, 开关 `cyber_session_block_enabled` + `cyber_session_block_ttl_seconds`(默认 3600s), runtime 经 `SettingService.GetCyberSessionBlockRuntime` 进程内缓存(60s)避免热路径 DB 往返。屏蔽 key 仅由显式会话标识派生(header session_id/conversation_id 或 body `prompt_cache_key`, 混入 apiKeyID 后 sha256); 无显式标识返回空串必须放行, 不退化到 user/apikey/内容派生。store 由 repository `gatewayCache` 类型断言接入(`CyberSessionBlockStore`), 测试 stub 不实现时屏蔽能力静默降级关闭。

OpenAI-compatible cache usage 字段可能出现在官方 `input_tokens_details.cached_tokens` / `prompt_tokens_details.cached_tokens`, 也可能是兼容上游顶层 `cache_read_input_tokens`、`cached_tokens`、`prompt_cache_hit_tokens`、`cache_write_tokens` 和 `cache_creation_input_tokens`。cache write/cache creation 必须与普通 input、cache read 拆成互斥计费桶; compatible cache read 补入 Responses/Chat details 时必须原位更新, 不能替换整个 details 对象后丢失已有 cache-write 字段。修改 Chat Completions fallback、Responses fallback、SSE usage parser 或 billing usage 提取时, 必须同时验证 DTO 响应体和 `OpenAIUsage` 计费字段。

Responses -> Chat 工具降级属于安全边界: custom、namespace、tool_search 的代理名必须可逆且无歧义; namespace 摊平名撞顶层工具或其他 namespace 时显式拒绝。`tool_choice` 只能指向转换后真实存在的工具, 被丢弃的服务端工具和不存在的名字必须一并删除, 防止上游 400 或把调用还原到错误工具。Grok Responses 现在也复用 `apicompat.ResponsesClientToolMapping`, 将 Codex client-side tools 适配为 xAI function tools 后在 streaming、non-streaming 与 SSE-to-JSON 回程恢复；顶层 `tools` 和 `additional_tools` 必须经过同一套撞名与选择校验。
Responses -> Anthropic fallback 也必须先提升 `additional_tools`, 再复用可逆 custom/namespace/tool_search 映射并在流式 arguments delta/done 与非流式 output 中恢复；`function_call_output.output` 的 content-part 数组只接受可安全转换的 text 与 data-URI image。tool use/result 配对必须保持相邻, orphan/dangling 项显式丢弃, 不能向 Anthropic 发送结构失配的历史。
OpenAI API Key 的标准 HTTP Responses 转发在 transport 决策后清除 input item 顶层残留 `namespace`, 但不递归删除 content 内部业务字段；message/function-call item 的非法客户端 ID 由线性 sanitizer 删除, 只保留官方可接受前缀。OpenAI OAuth 非 compact HTTP 默认保留 namespace, 仅账号显式启用 `extra.openai_responses_flatten_namespaces` 时为不兼容上游摊平；compact 始终清理, WS v2 原生路径始终保留。不得把 API Key 清理扩大为所有 HTTP Responses 的全局规则。
OpenAI Responses `text.format.schema` 只允许官方 Structured Outputs 子集中的 `format`: `date-time`, `time`, `date`, `duration`, `email`, `hostname`, `ipv4`, `ipv6`, `uuid`。`OpenAIGatewayService.Forward` 会在首次上游请求前仅清理 `text.format.schema` 子树里的不支持格式（如 `uri`）, 不改动 `metadata.format` 等业务字段；相关测试入口为 `TestOpenAIGatewayService_StripsUnsupportedTextFormatSchemaFormatBeforeFirstForward`。
Codex `additional_tools` input item 与顶层 `tools` 具有相同信任级别, 必须经 `EffectiveResponsesTools` 合并后复用上述过滤、撞名和回程规则; 不得只转发新增工具而绕过本地 `ResponsesToChatCompletionsRequestWithOptions` 的第三方参数过滤。Read 工具流式 delta 实时原样透传; 一旦收到 delta, `.done` 只关闭 block, 不再二次发送或 sanitize。只有非流式, 或流式完全没有 delta 而由 `.done` 携带完整参数时, 才执行 `sanitizeAnthropicToolUseInput`。`max_tokens` / `content_filter` stop reason 要映射为目标协议的标准终态, 避免连接悬挂或错误重试。
修改流式响应时要同时验证:

- SSE flush。
- 非流式响应 body 上限。
- 上游错误体截断。
- client disconnect。
- OpenAI Responses WebSocket fallback。
- Windows WebSocket reset/abort 错误分类(`WSAECONNRESET` / `WSAECONNABORTED`)。
- Chat Completions -> Responses bridge 的 item 生命周期完整性, 包括动态 item id 一致性、reasoning item、content part 和 tool call done 事件。
- 非流式上游错误透传不能二次写响应: `GatewayService` 写完整 JSON 错误后应标记 response committed, handler 层通过 `gatewayForwardErrorAlreadyCommunicated` 跳过通用 fallback; 流式中途错误仍要补协议级终止帧。
- OpenAI endpoint capability 会按账号能力限制 chat completions / embeddings 等入口; 本地 feature gate 拒绝要标记 ops business-limited, 避免污染上游 SLA。
- 模型不可用诊断会在 no-account 错误路径返回 404 `model_not_found`, 仅当配置池里没有任何账号支持请求模型时触发; 查询失败或无法判断时保守回到 503, 避免把瞬时故障误判为模型不存在。
- OpenAI `response.failed` 及上游错误事件透传前必须使用现有 sanitize 逻辑剥离冗长/敏感细节, 并套用 error passthrough/failover 规则, 不能硬编码 502; 避免把 verbose upstream body 直接暴露给用户或前端错误视图。HTTP 200 SSE 内的失败也要记录 ops error context。
- OpenAI failover error 可在服务内部保留上游 response headers, 供账号耗尽后的 handler 恢复退避提示; 客户端只会收到由 `SetUpstreamRateLimitRetryAfter` 重新生成的整数秒 `Retry-After`（仅上游 429，封顶 `gateway.retry_after_max_seconds`），原始头不转发; Authorization、Cookie、proxy、upstream detail 等其他 header 不得随 failover 恢复。
- Grok quota readiness 与 auto-pause 依赖 xAI rate-limit/entitlement headers; 未观察到 headers 时前端显示 unknown, 不应把 unknown 当作 exhausted。Grok quota 主动 probe 会写账号 `extra` 快照, reset 当前显式不支持。
- Grok prompt cache identity 只能从显式 conversation/prompt cache 线索或稳定消息前缀派生并与 API Key/模型边界组合; raw Chat 上游不能收到 Responses-only `prompt_cache_key`。纯客户端工具的 mixed native-tool 缓存路由只对已确认 Free OAuth 默认开启, 账号布尔开关与请求头可显式退出；paid/API Key/unknown 或非法配置 fail-closed, 因为注入 native search tools 可能改变自动工具选择。健康 quota headers 可以解除此前的 exhausted/rate-limit snapshot, 避免账号永久被误停用。
- Grok media 路由复用 OpenAI-compatible API key auth 与 group gate, videos 仅 Grok platform 可用; 非 Grok 请求必须本地 404 并标记 business-limited, 不应落到上游错误或污染 SLA。`grok-imagine` 别名归一和 multipart image edit 上传转换属于上游 payload sanitize 的一部分。
- Grok Web SSO 导入只在管理员路由接收 SSO key, 服务端经 Device Flow 换成 Build OAuth 凭据后创建账号; key、device code、access/refresh token 不得写入日志、wiki 或前端持久化。批量导入允许部分成功, 失败项只返回索引和脱敏错误。
- Grok OAuth credential failure 必须按 scope 隔离: 缺失/吊销/entitlement/proxy 等账号级问题只对选中账号执行 next-account retry 和隔离; provider 配置、共享状态或上游整体不可用属于 provider 级问题, 停止本请求继续切号, 不批量污染账号状态。永久/临时账号 mutation 以请求选中时的 credentials/token version/proxy snapshot 做 CAS; CAS miss 要回读并接受并发 refresh 的新 token, 不得覆盖新凭据。
- `POST /api/v1/admin/grok/oauth/reconcile` 默认 dry-run, 用游标列出缺失或临期凭据; apply 必须显式 `apply=true,dry_run=false`, destructive block 同样要求凭据 CAS 未变化。reconcile 与后台 refresh 共用 provider QPS/并发 gate, 防止并行入口绕过限速; 两条路径各自的当前周期熔断仍保持 provider scope。
- OpenAI 上游传输层错误(持久网络/代理故障)经 `handleOpenAIUpstreamTransportError`(`openai_upstream_transport_error.go`)在 Responses fallback 与 raw/passthrough 路径触发 failover 换账号, 持久故障临时摘除账号(temp unscheduled), 详见 `backend.md`。context-window 错误不应走 runtime block, 防止超上下文请求误伤账号可用性。
- Bedrock Claude Code 兼容由 `ApplyBedrockCCCompat` 统一清理 body 专有字段并过滤 `anthropic-beta` header; `context-management-2025-06-27` 是 Bedrock 支持 token, 不能被通用 beta 过滤误删。
- Vertex Anthropic service account 路径会对 `anthropic-beta` 做白名单过滤: 保留 Vertex 支持 token(如 `interleaved-thinking-2025-05-14`, `context-management-2025-06-27`), 剥离 Claude Code/OAuth 身份 token 和 Vertex 不支持 token(如 `advisor-tool`, `prompt-caching-scope`, `redact-thinking`, `thinking-token-count`)。最终 beta 为空时不下发 header; body sanitize 以最终 beta 为准。管理员 BetaPolicy block 规则仍先执行并可直接拒绝请求。
- 默认 BetaPolicy 对 `context-1m-2025-08-07` 只放行 Claude Sonnet 5 及其直连/Vertex/Bedrock ID 变体, 其余模型 fallback filter; 修改 Sonnet 5/1M context 能力时要同步 `DefaultBetaPolicySettings` 和 `gateway_beta_test.go`。

后台任务可靠性:

- 多实例周期性后台任务应通过 `LeaderLock`/`leader_lock_cache` 取得单主执行权; 新增会写数据库或刷新全局缓存的 runner/flusher 时, 必须明确是否需要 leader lock。
- scheduler cache 写快照时若单个账号包含不可 JSON 编码字段, `writeAccounts` 跳过该账号而不阻断整批快照; `SetAccount` 遇到同类账号会删除其 full/meta cache。`UpdateLastUsed` 重编码失败时同样删除该账号缓存并继续处理其他账号。
- user platform quota flusher 默认关闭, 开启后按批聚合写库; shutdown cleanup 必须 flush/stop, Wire `provideCleanup` 测试要覆盖。
- Spark 影子账号的凭据不落库且不参与凭据型导出; 401/refresh/privacy 操作要先解析母账号, 不能把母账号 token 错误永久写到 shadow。global 429/overload 不应连坐 spark 影子, 但母账号凭据过期、临时摘除、非 OAuth 仍要阻断 shadow。

用户可见错误:

- 用户侧失败请求视图由配置开关控制并 fail-closed; 后端返回前必须脱敏, 前端隐藏不是唯一保护。
- API Key name 等用户可控展示字段要进行 HTML 转义, 未授权 key 访问应避免泄露存在性。
- 用户支付 API 不得暴露内部 AI 渠道配置; 旧 `/api/v1/payment/channels` 及前端 client 已删除。支付方式展示只能使用 payment config/checkout-info 等专用 DTO。

## 日志与监控

日志:

- `backend/internal/pkg/logger`
- `log` 配置支持 level, format, output, rotation, sampling。
- Warn 及以上日志消息首字母大写。

运维监控:

- Ops service, repository, dashboard, alert, cleanup, system logs。系统日志持久化 `api_key_id` 和有界 `host`, 后端 `ListSystemLogs` / cleanup 支持按 API Key 与 host 过滤, 前端系统日志表有 KEY ID / host 筛选。
- ingress rejection 先在进程内按分钟、有界 8192 维聚合, 每 5 秒批量 upsert 到 `ops_ingress_reject_aggregates`; pending batch 最多 4 个, overflow/drop/flush failure 都进入 health。它避免拒绝风暴逐请求写库, 但不是边缘 DDoS 防护。
- 入口: `backend/internal/server/routes/admin.go` 中 `/api/v1/admin/ops/*`。
- 前端页面: `frontend/src/views/admin/ops/OpsDashboard.vue`。
- 告警指标新增 `account_temp_unscheduled_count`(临时摘除账号数, 配合 OpenAI transport failover); 规则配置在前端 `ops/components/OpsAlertRulesCard.vue` 与 `ops_alert_evaluator_service.go`。

## 数据保护

- 不把 token, OAuth refresh token, payment secret, API key 明文写入文档。
- TOTP encryption key 生产必须固定, 空值会导致重启后 2FA 配置失效。
- JWT secret 生产必须随机且稳定。
- Token Analysis 指纹密钥存于 `security_secrets` 键 `token_analysis_fingerprint_secret`, 由 `ensureBootstrapSecrets` 与 JWT 密钥同一机制引导(不存在即生成 32 字节并持久化, 不接受配置注入), 写入 `cfg.TokenAnalysis.FingerprintSecret`(`mapstructure:"-"`)。用于缓存键/前缀指纹 HMAC, 指纹不经接口返回; 轮换会使新旧指纹不可比(按 unknown 降级)。同一密钥也用于分类结果的 `amount_inputs_hash`。
- Token Analysis 分类的正确性只靠版本条件写回: 子请求 `cls_input_version`/`cls_dep_version`/`cand_checked_version` 与所选父请求 `cls_input_version` 未变才写, 写回同时确认输入与依赖两对版本; 单实例锁(`tryAcquireSingletonLeaderLock`, TTL 10 分钟)只减少重复工作。源事务在传播前已持有源行, 排序不能统一锁顺序, 因此分类写回用 `FOR UPDATE ... SKIP LOCKED`(从不等锁, 被持有的行下一轮重算), 源写入事务经仓储 `inTx` 遇死锁(40P01)/序列化失败(40001)整体重试至多 3 次(索引出错会推进水位, 不能只记日志); 候选咨询锁是事务里的第一把锁。新增改变分类输入的写入点必须走 `inTx` 并在同一事务内调用 `markTokenAnalysisClassificationDirty`(自身加输入版本+登记失效; 子孙由作业在提交后传播, 不能改回事务内查边); 传播、规则版本扫描、候选变化标记只能改 `cls_dep_version`, 不能改子请求比较的 `cls_input_version`(否则过期或正常消费者都可能留下永久父版本失配); 账单被外键置空由触发器 `token_analysis_usage_detached` 登记失效, 不依赖应用代码。
- 支付 provider 凭证和 webhook secret 必须验签。当前实现（`backend/internal/service/payment_config_providers.go#encryptConfig`）把 `payment_provider_instances.config` **新写入为明文 JSON**, `decryptConfig` 只保留对历史 AES-256-GCM 密文的过渡读取; 读取 API 对 `providerSensitiveConfigFields` 掩码。数据库访问权限与备份必须按"含支付密钥明文"管理, 文档不得声称支付密钥在库中加密。
- 旧版 `admin_api_key` 以明文存于 `settings`，校验使用 `subtle.ConstantTimeCompare`，遗留业务接口具完整管理员权限，但不能管理密钥或取得 step-up grant；0.2.19 起停止新建，受限密钥另存摘要。
- 后台异步生图对象存储的 SecretAccessKey 使用现有固定 `SecretEncryptor` 加密；未配置持久加密 key 时拒绝保存新 secret, 防止自动生成临时 key 导致重启后无法解密。复用备份 S3 时不重复持久化凭据, 读取 API 只返回 `secret_configured` 状态而不回显明文。
- Ollama Cloud web session 最多 16 KiB, 拒绝 CR/LF、重复 cookie、Set-Cookie attributes 和非 allowlist session cookie；规范化后使用固定 `TOTP_ENCRYPTION_KEY` 对应的 `SecretEncryptor` 加密写入 `account.extra`, 未配置固定 key 时拒绝保存。DTO、usage snapshot 和 audit log 均不回显 session 或原始 settings HTML；刷新只访问固定 `https://ollama.com/settings`, 响应上限 512 KiB, 并以账号/代理/session identity CAS 防止并发刷新覆盖新凭据。
- API Key 删除只 tombstone 原 key 以释放唯一约束, 不再把明文 key 复制到 `deleted_api_key_audits`；Ops 入口拒绝只保留有界聚合维度。旧明文审计表/列的 finalizer 必须在滚动升级全部完成并确认恢复点后人工执行。
- 退款状态可能进入 `REFUND_PENDING`: 这表示 provider 已受理但尚未最终成功。再次扣减余额/订阅前必须通过 provider query 终态确认, 并依赖 `PaymentAuditLog` 的 `REFUND_PENDING` / `REFUND_SUCCESS` / `REFUND_FAILED` 审计避免重复扣减。

当前上游已知限制:

- 异步图片下载的旧 SSRF 缺口已由指定 0.2.18 上游增加目的地、重定向和直连 IP 防护，当前合同见本页 0.2.18 节；这不是本地额外修补。环境代理路径仍须考虑代理侧解析边界。
- async image 任务只由请求进程启动 goroutine, 没有持久 worker/recovery; 服务重启后 Redis 中的 `processing` 任务可能保留到默认 24h TTL。upstream 修复前要把滚动重启和任务可恢复性纳入运维预期。

## 相关页面

- [[README]]
- [[backend]]
- [[frontend]]
- [[ops]]
- [[data-and-domain]]
- [[security-and-reliability]]
- [[ai-workflow]]
