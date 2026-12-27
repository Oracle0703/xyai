# 数据与领域基线

## 上游同步 0.2.33

- Gemini 分组配置正数千次搜索价时，Gemini 3+ 原生文本按返回的 webSearchQueries 叠加收费。gemini_native_grounding.go 在同一响应内跨候选和流帧去空、去重。价格目录支持 alias_of 链，离线价覆盖 helium、4-neon、3.5-flash-lite，见 gemini_offline_pricing_test.go。
- 254_allow_8k_image_usage.sql 放宽 usage_logs 图片尺寸约束，保留视频豁免。与本地 254_token_analysis_classification_indexes_notx.sql 并存，migrations_runner.go 以完整文件名为主键，不能只按数字前缀判重。

## 上游同步 0.2.32

`backend/internal/service/billing_service.go` 的兜底价按美元/百万 token 计算。Kimi K2.7 Code 输入/输出从家族价 0.56/2.24 改为 0.95/4.00，K3 缓存写入 5 分钟 3、1 小时 6，K2.6 缓存读取 0.16，GLM-4.6V-Flash 免费（不含 FlashX）。`kimi-for-coding-highspeed` 与 `kimi-k2.7-code-highspeed` 均为 1.90/8.00，`minimax-m4-highspeed` 首次有兜底价 1.60/6.20，GLM-4.5V/4.6V/4.6V-FlashX 下调，新旧价见[合并审核](../../docs/upstream-sync/2026-12-22-v0.2.32/review.md)。Claude Opus 5.6 Fast 倍率为 2。核账时先确认实际命中的价卡。

## 上游同步 0.2.31

- `backend/migrations/253_group_image_price_8k.sql` 增加可空 `groups.image_price_8k DECIMAL(20,8)`。Gemini Nano Banana 3 支持 8K 图片定价。按 token 结算且启用独立生图倍率时，仅图片 token 走该倍率，文本与缓存仍按基础倍率。GLM-5.4、GLM-5.3-FlashX 兜底价上调。
- `subscription_service.go` 按归一化订阅快照计算进度，部门范围拒绝与仓储异常仍透传。OpenAI 额度读取与重置兑换分离，本地 GPT 额度展示仍用独立的 `QueryUsageReadOnly`。

## OpenAI 视频多轮计费

`backend/internal/service/openai_gateway_usage.go` 中 `calculateOpenAIRecordUsageTokenCostForResult` 对 TurnUsages 按轮计算 token 成本并汇总，按轮处理服务等级和分组平价规则。非 token 模式按最大上下文轮次及其等级计算一次。无轮次时沿用单次计算。图片缺价与零成本模式继续走本地判定。

## OpenAI 中转计费与自动用卡

- `accounts.extra.openai_ignore_default_service_tier_downgrade` 仅在 OpenAI API Key 账号显式开启且生效地址为自定义 HTTP(S) 主机时生效。`api.openai.com`、空地址和无效地址均不生效。`ResolveOpenAIServiceTierBilling` 仍记录响应的 `default`，计费保留最终出站档位。明确的更低档位如 `flex` 仍按降档处理。OAuth 与 Setup Token 沿用原规则。
- `openAISubscriptionLongContextExempt` 按实际发送模型判断 GPT-6.3 的订阅长上下文豁免。API Key 继续走 API 价卡。`billing_service.go` 的 GPT-6.3 Astra 静态回退价复用 6.2 Astra。
- `auto_reset_credit_enabled` 仅适用于 OpenAI OAuth 母账号，默认关。已启用的旧账号缺省使用两个窗口。`auto_reset_credit_5h_disabled`、`auto_reset_credit_7d_disabled` 分别排除窗口，启用时至少保留一个。对应阈值是 0.001–1 的比例，默认 1。管理端不得写入 `codex_auto_reset_credit_state`，保存时会剥离该字段。以上均使用现有 JSON 字段。

## Ollama Cloud 账号与计费

- 正式平台 ID 为 `ollama_cloud`。Legacy 使用 5 小时和 7 天滚动窗口，可按有效快照和窗口重置时间自动停调。Credits 使用月度信用额度，余额告警独立于滚动窗口停调。兼容旧账号的官方用量资格与刷新方式见 backend。
- 新建或修改账号时检查可出站模型的全局基础价。空映射须有显式模型清单。请求转发前还会按实际分组、渠道与模型复核定价，支持 `:tag` 二级查价，并拦截无价模型。入口为 `account_ollama_cloud_pricing_gate.go` 与两条网关的 Ollama 定价预检。
- `243_ollama_cloud_channel_monitor_provider.sql` 在渠道监控和请求模板的 provider 约束中加入正式平台。仓储迁移按完整文件名记账，与既有 `243_gemini_cached_contents.sql`、`243_gpt_quota_display.sql` 共存。
- Chat Completions 转 Anthropic API Key 的 Claude 模型默认使用顶层 `cache_control: {"type":"ephemeral"}`。客户端可指定 ephemeral 对象（含 TTL）或用 `null` / `false` 关闭。缓存读、写 token 进入对应计费项。规则见 `chat_completions_cache_control.go`。
- 已过期订单收到验签通过的支付成功回调可补单入账，查单失败时保留待支付状态。同日充值回升后再次跌破告警阈值，可重新触发低余额通知。

## 用量中的响应模型与账号错误计数

- 渠道在已有 `FeaturesConfig` 中设置 `expose_response_model`，默认关闭。用户用量列表按记录的渠道读取开关，依次取 `upstream_response_model`、`upstream_model`、`model` 得到最终值；只有与用户看到的请求模型不同时才返回 `response_model`。本地账号摘要继续只含 ID 和名称。该开关无需 SQL 迁移。
- 账号今日统计和按日趋势读取 `ops_error_logs` 中 `error_owner = 'provider' AND NOT is_business_limited` 的记录。按请求归入最终账号，单次请求内的中途切换不会重复计数。查询入口见 `usage_log_repo_stats.go`。
- 0.2.26 起两处计费口径变化：原生 Anthropic 流中断时，`message_start` 已上报的 output_tokens 计入用量与扣费（`gateway_upstream_response.go`、`gateway_anthropic_passthrough.go`）；Kimi `k3.1-pro` / `k3.1-pro-highspeed` 裸模型 ID 按内置参考价计费，此前为 $0（`model_prices_and_context_window.json`）。

## 计费分组展示与账号同步

`GET /v1/sub2api/billing?include=group` 可返回分组展示名和描述，支持重复与逗号分隔的 include。账号以 `upstream_billing_group_sync_enabled` 显式启用自动同步，并同时启用计费探测；关闭探测时关闭自动同步。后台分别校验分组名和备注，名称上限 100 字节，缺失或无效字段保留本地值。账号设置与探测状态复用现有存储，本轮无 SQL migration 或 Ent schema 变更。

## 搜索计费与默认平台配额

- Grok 优先按 `usage.server_side_tool_usage_details` 中 web、X 和 document search 三类成功调用数之和计费；该对象缺省时回退到完成的输出项。Responses 推理强度支持按轮记录；本地 Grok 自动强度保留请求值与出站值两列。
- 管理员创建普通用户时与注册共用 `snapshotUserPlatformQuotaDefaults`。至少一档限额已配置才写入，显式 0 有效，快照写入失败记录日志。复用已有配额表；0.2.24 没有 SQL migration 或 Ent schema 变更。

## 渠道 Ultrafast 倍率与缓存计费

- `252_channel_pricing_ultrafast_multiplier.sql` 给 `channel_model_pricing` 增加 `ultrafast_multiplier NUMERIC(12,6)`：NULL 沿用模型默认，非 NULL 必须大于 0；不改变存量 Fast/Flex 倍率。与本地 `252_` 迁移按完整文件名共存，不重命名已应用文件；此字段走渠道 SQL repository，不新增 Ent schema。
- 倍率贯通渠道管理 API、定价 resolver、账单及账号统计价格。渠道显式 Ultrafast 倍率优先；GPT-6.2 默认在请求时点早于 `2027-03-01T08:00:00Z` 时为 3，否则为 6，延迟结算使用原请求时点（`openAIUltrafastMultiplier`）。该时点相当于北京时间 2027-03-01 16:00。
- Anthropic 缓存 aggregate 与原始 5m/1h 明细分别保留；计费通过上游 `normalizeCacheCreationBreakdown` / `allocateCacheCreationBillingTokens` 分配，未分类写入余量按 5m 价。原生 Anthropic 透传保留原始 usage，不为显示而改写；跨协议转换与内部计费使用规范化投影。OpenAI 30m/12h 桶继续独立处理。

## 0.2.22 分组字段与分组日汇总状态

- `251_group_force_openai_ultrafast.sql`：`groups.force_openai_ultrafast BOOLEAN NOT NULL DEFAULT FALSE`，Ent `group` schema 同步，只经管理 DTO 读写。
- `251_group_usage_rollup_nonblocking_build.sql`：`usage_group_rollup_state` 新增 `expired_before TIMESTAMPTZ NOT NULL DEFAULT epoch`（早于它的 usage 已出保留期，不计日桶、不触发失效）、`building_until`/`build_dirty_from DATE`（重建登记与期间脏日），并以 `apply_group_usage_rollup_invalidation`/`invalidate_group_usage_rollups_at` 重写失效函数与触发器。分组 `total_cost` 仍是保留范围内的 rollup + tail，不是永久账本。
- 本地组织用量日汇总（migration 246 的 `usage_user_*` 表与触发器）不受该迁移改动；按月 DROP 分区时仍由 Go 侧在同一事务里整月标脏（见 security-and-reliability）。两个 251 与本地 `251_token_analysis_prefix_fingerprint.sql` 按完整文件名共存，不重命名。

## OpenAI 缓存写入分项与 API Key 用量索引

- `250_openai_cache_write_ttl.sql` 为 `usage_logs` 增加 `cache_creation_30m_tokens`/`cache_creation_12h_tokens`（NOT NULL、默认 0），为渠道模型、区间及账号统计模型/区间四张定价表增加 nullable `cache_write_12h_price`。NULL 保留通用写入价，显式 0 是有效免费价；不混用 Anthropic 5m/1h 桶。Ent usage schema、插入/读取、DTO 和前端类型随之更新。
- `249_add_usage_logs_api_key_cost_index_notx.sql` 并发创建 `(api_key_id, created_at) INCLUDE (actual_cost)` 索引；`migrations_runner.go#prepareNonTransactionalMigration` 同时保留上游该索引与本地 Token Analysis 多类无效索引恢复分支。
- 249/250 与本地同数字前缀迁移按完整文件名/checksum 共存；不修改或重命名已应用迁移。数据库升级与缓存时长往返验证见本轮 review。
- EasyPay 每实例 `refundSuccessCode` 只接受 `1`（默认）或 `0`；充值倍率支持最多 6 位小数。沿上游支付实现，真实支付/退款未由本地测试替代。

## 0.2.20 MCP OAuth 与注册黑名单

- 新增 `249_mcp_oauth.sql`：`mcp_oauth_grants`（用户批准时才建行，记录 scope user/admin、read_only、token_version、到期/撤销）、`mcp_oauth_codes`、`mcp_oauth_credentials`（只存摘要，refresh 复用会吊销整组）。SQL repository（`repository/mcp_oauth.go`），无 Ent entity。与本地 `249_token_analysis_client_identity.sql` 按完整文件名共存，已上线库会补跑新文件；旧迁移不改、不重命名。
- 注册邮箱精确黑名单保存在设置里（按收件箱身份匹配，Gmail 折叠点号与 `+` 后缀），只拦截注册（含邮箱 OAuth 自动注册），不影响已有账号登录；批量禁用跳过管理员和已禁用用户，同事务吊销 MCP 授权并清理鉴权缓存。本地 `disabled_source` 由触发器补成 `other`。
- 账号 extra 新增 `openai_image_size_tiers`（缺省/空/三档齐全 = 不限）；生图测试连接按最低允许档位选尺寸。本地组织/部门、Token Analysis、订阅自助重置、GPT 额度数据结构不变。

## 0.2.19 数据与图片计费

- 新增 `247_scoped_admin_api_keys.sql`：独立密钥表只存摘要与前缀、策略/IP/有效期、创建者和最后使用信息；撤销和从列表移除分别为 `revoked_at` / `deleted_at`，不删除历史审计。此表使用 SQL repository，不新增 Ent entity。
- 新增 `248_group_image_count_billing.sql` 与 Ent group bool 字段，NOT NULL、默认 false；鉴权缓存/DTO/分组复制和前端类型同步。本地 `247_token_analysis_usage_link.sql` 与 `248_token_analysis_usage_link_keys_index_notx.sql` 原名保留，同号文件按完整文件名/checksum 共存，旧迁移不改写。
- 开启按张计费仅用于 OpenAI/Composite 图片端点，按响应实际图片数计费，无法解析时沿上游按 1 张兜底；关闭时保留既有回退行为。图片与 token 模式、渠道按请求价保留 token 的规则沿指定版本。Gemini `fileData` 图片输出纳入既有计费计数。
- Grok 目录快照保存于账号受管 extra 键，CAS 只更新目标键并保留普通更新；不新增表。本地组织/部门、Token Analysis、订阅自助重置和 GPT 额度数据结构保留。

## 0.2.18 迁移与账号配额

- 新增 `backend/migrations/246_enable_gemini_image_generation_groups.sql`：把既有 Gemini/Antigravity 分组的 `allow_image_generation=false` 改为 true，Composite 不在更新范围。升级会重新开启这些分组的生图权限，随后可由管理员显式关闭。
- 本地 `246_organization_usage_daily_rollups.sql` 原名和内容保留；执行器 `repository/migrations_runner.go` 按完整文件名排序、记录 filename/checksum，不按数字前缀去重；两个 246 共存，不重命名已应用迁移。无 Ent schema 或 Wire provider 变化。
- `usage_billing_repo.go` 按日/周额度配置选择四种 SQL 变体，WHERE 校验不匹配时回退全维度语句；额度跨限仍写 scheduler outbox。service_account 参与账号配额，账号不存在时跳过该配额计数，其他结算继续。Grok 4.7 Fast 价卡采用上游内置价格。

## 0.2.17 分组译文、缓存与支付

- 追加 `242_group_i18n.sql`（groups.i18n JSONB），与既有 `242_drop_platform_check_constraints.sql`、`242_subscription_self_reset_events.sql` 按完整文件名区分；243 缓存迁移与本地 `243_gpt_quota_display.sql` 同样保留原名；旧迁移不改写。Ent group schema 与生成物随之更新。
- 追加 `243_gemini_cached_contents.sql`、`244_gemini_cached_contents_channel_usage.sql`、`245_gemini_cached_contents_mutation_lease.sql`：保存 public ID、user/key/group/account 绑定、上游资源名/模型/有效期、创建时渠道计费快照与修改租约。该表使用 SQL repository，不新增对应 Ent entity。
- 缓存创建收取输入 token 与整个有效期存储费用；延长沿用创建时渠道口径，通过修改意图和租约串行化，失败/过期租约恢复负责回滚上游有效期。真实 PostgreSQL 与外部 provider 的覆盖边界以本轮审核报告为准。
- GPT-6.1 Sol 的 OAuth/Setup Token 订阅请求按最终出站模型豁免长上下文附加费；API Key 仍使用 API 价卡。Gemini 4 Argon 与缓存存储 fallback 定价采用目标上游。
- EasyPay 成功通知在入账前追加上游查询确认；订单类型校验、Alipay 退款查询 pending、待确认退款扣款保留和 Stripe 本地订单 client secret 读取均沿上游实现，不混入额外支付修补。

## 0.2.15 平台校验与 migration 242

- 新增 `backend/migrations/242_drop_platform_check_constraints.sql`，移除 `user_platform_quotas.platform` 与 `composite_model_routes.target_platform` 的数据库 CHECK；合法平台由 domain 清单、service/admin 输入、repository/Ent 校验负责。渠道监控 provider CHECK 保留；未知平台及 composite 不能作为具体平台写入这两类记录。
- `backend/ent/schema/user_platform_quota.go` 和 `backend/ent/schema/composite_model_route.go` 校验统一调用 `domain.IsConcretePlatform`；需运行 Ent 生成并核对生成物。既有迁移完整文件名和内容不改写，本地订阅自助重置迁移继续保留。
- Command Code/Cline 用量与钱包冷却采用上游 `command_code_usage.go` / `cline_usage.go` 合同；WS 分组定价按 turn 重取，不能将其描述为连接内全部授权/额度重新鉴权。
- EasyPay 通知只接受固定参数集合，拒绝订单创建字段和未知字段；支付恢复沿既有查询协调路径。不为上游问题加入本地补丁。

## 0.2.13 数据与计费合同

- `payment_orders` 新增 `bonus_amount`（migration `241_add_payment_order_bonus_amount.sql`），由充值优惠阶梯计算并写入订单快照。API 字段 `payment_recharge_bonus_tiers/mode/notice` 对应 settings 键 `RECHARGE_BONUS_TIERS/MODE/NOTICE`；余额订单 `amount` 含赠金、`bonus_amount` 为免费部分、`pay_amount` 为实付，邀请返利排除赠金，订阅订单不参与。迁移只能追加，不能修改已应用文件。
- TypeSafe 平台新增 `241_add_typesafe_platform.sql`，同步 user platform quota/check 约束、账号/分组平台枚举、System One usage 解析和 billing probe；解析不到合法 model/usage 时仍保留已完成上游响应，避免把审计字段当成响应成功条件。
- 邮箱验证码尝试计数使用 cache 原子递增，密码重置 token 只保存哈希并单次消费；订单公开校验限流与退款/履约审计沿既有合同。
- 异步计费结算前 API Key 被删除时，仅跳过 Key 自身额度/限速计数，其余用户/订阅/账号结算继续；见 `backend/internal/repository/usage_billing_repo.go`。两份新增 `241_add_*.sql` 与本地 `241_subscription_self_daily_reset.sql` 按完整文件名区分，保留原名。

## 0.2.11 数据与计费合同

- 无 Ent schema、SQL migration 或业务依赖变更。Claude 重置复用 `idempotency_records` 存储操作结果和 organization fence；不存 token/grant 明文。账号查询与服务端 grant 选择仍独立于本地订阅日限重置。
- 余额预留使用 Redis `billing:inflight:{uid}` ZSET 与 `billing:inflight_amt:{uid}` HASH；按用户合计估算额，清除过期预留后，无在途预留的首请求沿旧余额检查放行，后续请求要求余额减在途额足够。订阅模式跳过；不等价于账本冻结或严格防透支保证。
- 估算遵循渠道/分组/模型定价及倍率，未定价别名尝试账单 fallback 模型；异步计费完成余额缓存扣减后归还引用，过期预留不复活。GPT-6.1 Sol 与 Astra Ultrafast 定价/能力沿固定上游。
- API Key 创建上限按未删除 Key 计数；一小时创建计数独立于自定义 Key 错误计数，删除/状态变更不返还次数。计数在数据库 Create 之前增加，不能将其描述为仅统计成功创建。

## 0.2.10 数据与计费合同

- 本轮无 Ent schema、SQL migration 或 Go/frontend 依赖变更。风控白名单使用既有 settings 存储；Claude 重置次数查询不引入本地余额/次数扣减。
- Sonnet 5.5 fallback 价格：输入 2、输出 10、5m cache-write 2.5、1h cache-write 4、cache-read 0.2 USD/MTok；Bedrock 默认映射使用 global inference，均来自固定上游。
- 用户趋势同时返回 tokens/cost/actual_cost；metric 影响未筛选用户时的 Top 排名，选人查询继续返回指定用户、保持本地时区桶与范围合同。本地组织/部门统计及订阅自助重置保持独立。


## 0.2.9 计费与额度同步合同

- 渠道图片输入/输出价格为 nil 时继承目录价格，显式值（含 0）覆盖；显式图片输出 0 表示免费，不回退文本输出价。入口 `model_pricing_resolver.go`。
- 账号成本统计遵循长上下文定价 gate；OpenAI Free Fast 在标准价格重算缺价时继续记录零费用用量。本地图片缺价记录及 billing mode 仍保留。
- 上游自动 reset-credit 查询失败增加 1 分钟退避、调度通知按账号冷却 30 秒；有效无卡状态避免重复查询，未来 reset 时间未到继续暂停。独立本地 GPT 额度展示只读合同保持不变。
- 本轮无 Ent schema、migration 或依赖变更，无需生成 Ent/Wire 或执行新增数据库迁移。

## 组织下的独立部门

- migration `262_organization_leader.sql` 新增原生 SQL 管理的 `organization_access_grants(user_id, organization_key, created_by, created_at)`，复合主键 `(user_id, organization_key)`，组织仅 xunyou/wsdashi；组织与部门 grants 互斥由事务写入口及操作者重读守卫维护。262 覆盖 261 的停用来源 CHECK/函数，当前等级为 department_manager < organization_manager < other，禁止 disabled 状态下来源降级。已合入 main（2026-11-06 核对），设计见 `docs/features/organization-leader-design-cn.md`。
- migration `263_group_organization_scopes.sql`（D13）新增原生 SQL 表 `group_organization_scopes(group_id FK groups ON DELETE CASCADE, organization_key CHECK xunyou/wsdashi, created_at)`，主键 `(group_id, organization_key)`，反向索引 `(organization_key, group_id)`。不在上游 Ent `groups` schema 上加列；不回填，未设归属的分组只允许完整管理员与全站订阅子管理员分配；分组软删除后归属不生效，复制分组不复制归属。
- migration `264_group_organization_scope_subscription_only.sql`（K27）：`groups` 的 `AFTER UPDATE OF subscription_type` 触发器在分组离开 `subscription` 时删除其全部归属（改回不恢复），迁移时先清掉非订阅型分组的残留行；`ReplaceGroupOrganizationScopes` 对标准型分组只允许清空。归属只对订阅型分组生效。

- migration `261_department_member_management.sql` 新增 `users.disabled_source`（disabled 时只能为非 NULL 的 department_manager/other，其余状态为 NULL）和 `department_note TEXT NOT NULL DEFAULT ''`（`char_length<=1000`）。存量 disabled 回填 other；来源 trigger 拒绝 other 降为 department_manager，启用清来源。触发器无法识别省略来源的重复封禁意图，通用仓储/所有系统封禁必须显式写 other；普通资料/余额更新不改来源。
- `users_department_note_guard` 在 239 的 `users_department_guard` 之后执行，最终 department_id 变化即清空备注；旧备注非空时同事务记录 `department.note_cleared`、前后部门及旧值，审计失败回滚。涵盖负责人移出、管理员转岗和邮箱跨组织清归属；角色变化不清空，但只读行不披露备注。
- 两字段仅映射内部 User 和管理员 AdminUser，只读返回；不进入通用更新掩码、管理员创建/更新字段或普通/嵌套 User DTO。负责人仅写独立 department_note，不能读取或写管理员 notes；管理员只能查看负责人备注。用户名保持 Ent 的 100 UTF-8 字节限制，负责人备注按 Unicode 字符计数。

状态：2026-09-20 S1–S6/RV1–RV8 本机隔离验收完成。用户降级/软删除在同事务清其持有 grants 并审计，重新提权不复活；临时停用保留授权但拒绝访问，created_by 外键不变。报告 grant 可与显式全站订阅权限共存，部门/全站订阅权限仍互斥。

成员创建时间上界备选未启用：全部报表面按当前 active/未删除成员集合统计；全站新增 active 成员可使旧查询失效。目录、用户授权、实际查询三个版本分别为 catalog_version、admin_access_version、scope_version，均非新增持久化字段。

- migration `239_departments.sql` 新增 `departments`、`department_access_grants`、`users.department_id` (nullable FK) 和 `department_version`。部门固定属于 `xunyou / wsdashi / other` 之一；组织内名称 trim 后大小写不敏感唯一，跨组织可同名，组织不可变。
- 首版一级部门、一人一个当前部门；未分配为 NULL。停用保留成员和已有授权，可查询、移出和重置，不能新增成员或新授权。成员批量操作最多 200 个显式 ID，以原部门及版本 CAS，整批成功或回滚；不修改订阅与 API Key。
- 数据库 trigger 兜底组织一致性、跨组织邮箱变更清归属和部门版本递增；`240_department_email_change_audit.sql` 在同一事务记录清归属审计。已经应用的 migration 不可改写。调整 `audit_logs` 结构需复验 migration 240 的邮箱变更审计断言；审计失败不能吞掉。
- 报表按当前 active 且未删除成员、当前邮箱组织与部门归属；调岗会重分类历史，不能当作财务历史账本。平台只限制用量，不缩减成员总人数；跨平台活跃人数去重。
- 普通分组优先取分组平台、缺失时回退账号；Composite 按实际账号平台，软删除关联仍参与历史归因，未知归入 `unknown`。平台配置不是日志快照，修改后可改变历史分类。
- API 兼容保留 `active_users` 为成员数、`used_users` 为选区内有记录人数；`applied_filters.attribution=current_membership` 明示口径。`as_of` 固定用量时间上界，`scope_version` 检测当前范围变化，两者都不冻结数据库历史。

## 0.2.7 合并增量

- 新增 `backend/migrations/238b_content_moderation_engine_meta.sql`，为 `content_moderation_logs` 追加可空 `engine_meta JSONB`，保存 engine/model/rules_version/skipped_images；旧行与旧应用写入仍可为空。无 Ent schema 改动，既有迁移不改写。
- 内容审计引擎配置保存在既有 settings 合同中；OpenAI 保持旧配置兼容，TypeSafe 独立 profile，日志仍保留本地 Prompt Risk action 与筛选口径。
- Seedance 复用共享媒体任务绑定：同一用户/API Key/分组访问，固定原提交账号，Redis 绑定默认 24h；首次查询成功后按 `usage.completion_tokens` 计费并去重，不按视频秒数计价，无后台自动轮询。
- 插件 KV 使用 `plugin:kv:v1:<pluginKey>:<namespace>:`，运行时由宿主绑定 pluginKey；单值最大 256 KiB，TTL 最大 90 天。账号目录不序列化原始 `Credentials`，但 `Extra`/`Proxy` 按上游合同可见；出站身份是单独的敏感接口。
- Codex ticket 代码移除不执行数据库清理；旧 settings/extra 数据未做删除或迁移，本轮只对齐指定源码版本。0.2.6 下列 ticket 描述仅是历史记录，当前不再生效。

## 0.2.6 合并增量

- 本次没有新增 SQL migration 或 Ent schema。Codex 临时票据保存于 `accounts.extra` 的 `codex_turn_ticket:<model>`，包含账号、模型、state、长度、捕获/过期时间；有效期默认 3600 秒。`account_repo.go` 将这些键归为 scheduler-neutral 更新，仍刷新单账号快照；账号编辑加锁合并当前私有票据，禁止旧表单快照覆盖后台新票据。
- `custom_group_usage_rollup_repo.go#readGroupUsageRollupSnapshot` 先读取日汇总水位，再以参数传入尾段 `created_at >= $7`；无效水位退回 epoch 并重新扫描。代码目标是维持水位与今日/昨日统计语义，但 retained_from 日期从 SQL `AT TIME ZONE` 改为 Go `GroupUsageDate()` 的等价性尚缺真实 PostgreSQL/时区边界验证：repository integration 因 Docker 不可用整包跳过，复审 F3 保持未确认，不写成缺陷或通过。本地组织用量仓储与筛选未被替代。
- 用户兑换历史带 `page` 或 `page_size` 时返回分页信封，页码从 1 开始、默认 20 条、最多 100 条，并拒绝非法值与 offset 溢出；不带分页参数仍沿旧数组合同。仓储按 `used_at DESC, id DESC` 稳定排序，分页查询覆盖当前用户的全部兑换类型。

## 0.2.5 合并增量

- 新增同号但独立的 `238_opencode_go_platform.sql` 和 `238_purge_unlimited_user_platform_quotas.sql`：前者扩展平台/额度相关 CHECK，后者清理三档限额全空的 `user_platform_quotas` 行。三档均为 NULL 表示不限额、无需实体行；显式 0 是已配置限额，不能按 falsy 判断清理。Ent schema 的平台枚举、`AllowedQuotaPlatforms` 与前后端类型须同时包含 `opencode_go`；已应用迁移仍不可改写。
- OpenAI 图片用量新增 `ImageCacheReadTokens`，普通图片输入应减去缓存读取值后再计费；既有 usage log 的图片尺寸 breakdown JSONB 可记录该分项，`cloneImageSizeBreakdown` 避免污染共享的响应 map。OpenCode Go/Zen 按账号模式和模型协议选择上游，使用现有分组/渠道与用户平台配额边界，不把平台名当成无条件放行。
- 批量订阅管理返回每个订阅 ID 的成功/失败并维持输入顺序；每项的 extend/reset/revoke/restore 使用单项事务，失败不重放已提交成功项。按筛选一键重置日限的 UPDATE 与幂等结果仍必须原子提交，与新批量动作不是同一接口。

## 0.2.4 合并增量

- GPT Image 2.5 Flare/Sunburst 及 `-2026-09-08` 日期快照使用独立的文本输入、图片输入、图片输出 token 价格；缺少远程价格条目时由 `PricingService` 使用内置 fallback，显式模型价格优先，不能回退到 GPT Image 2 的旧费率。
- `UsageTokens.ImageInputTokens` 从 OpenAI Responses 图片工具 usage 的 `input_tokens_details.image_tokens` 读取并受总输入 token 有界约束；`CostBreakdown.ImageInputCost` 单独记录图片输入费用，`TotalCost` 保持各输入/输出/缓存分项合计。

## 0.2.3 合并增量

- 新增 `235_group_model_allowlist.sql`、`236_group_model_allowlist_repair.sql` 和 `237_add_minimax_platform.sql`。`groups.model_allowlist` 取代旧 `models_list_config` 字段；迁移 236 负责已有数据库列重命名/缺失重建，必须保留 checksum 与幂等边界，不能改写已应用迁移。
- MiniMax 纳入平台注册表、Composite route、配额/计费和账号能力矩阵；新增模型白名单 repair/minimax migration 测试覆盖重复执行与旧列形态。代理备份引用、重复过期回退、部分更新和 channel cache invalidation 的数据契约沿上游实现。
- Channel Monitor V2 的 `channel_monitor_hide_user_ranking` 作为 settings/public settings 字段保存；其余本地 Prompt Metrics、Token Analysis、组织用量、RequestArchive/RequestIntercept 和用户并发预设表/迁移继续保留，未与上游重叠替换。

## 0.2.0 合并增量

- 本轮新增三个独立 `232_*` migration 与一个 `233_*` migration：`232_channel_cache_write_1h_pricing.sql`、`232_group_force_openai_fast.sql`、`232_group_reasoning_effort_over_limit.sql`、`233_group_free_openai_fast.sql`。migration runner 仍按完整文件名排序/去重和记录 checksum；重复数字前缀的已发布文件不得合并、重命名或改写。
- `groups.force_openai_fast BOOLEAN NOT NULL DEFAULT FALSE` 会强制 OpenAI/Composite 分组的 OpenAI 请求先进入 priority 档；`groups.free_openai_fast BOOLEAN NOT NULL DEFAULT FALSE` 只把 Fast/priority 的用户收费按 Standard 价格重算。两字段必须经 Ent、group repository、API Key auth snapshot 和 scheduler cache 保真，但普通用户 Group DTO 不暴露。
- `groups.max_reasoning_effort_over_limit VARCHAR(20) NOT NULL DEFAULT 'downgrade'` 保持存量自动降档行为，可显式设为 `deny`。`reasoning_effort_mappings` 中的每项新增可选 `match_type` 与 `model`，与旧 `{from,to}` JSON 兼容；同一 source 只在相同模型范围内禁止重复，总项数仍最多 64。
- `cache_write_1h_price NUMERIC(20,12)` 同时加入 `channel_model_pricing`、`channel_pricing_intervals`、`channel_account_stats_model_pricing` 和 `channel_account_stats_pricing_intervals`。NULL 保持旧行为：`cache_write_price` 同时作为 5m/1h 价；显式 1h 值单独覆盖 1h 档，0 是合法免费价，不可用 falsy fallback 丢失。
- Claude Fable 5/5.1 fallback 定价均为 input 10、output 50、5m cache-write 12.5、1h cache-write 20 USD/MTok；Fable 5 cache-read 为 1 USD/MTok，Fable 5.1 为 0.25 USD/MTok。模型别名匹配必须先判 Fable 5.1，避免被更宽的 Fable 5 分支截获。

## 0.2.1 合并增量

- 新增 `232_add_usage_log_upstream_request_id.sql`、`233_add_usage_log_upstream_request_id_index_notx.sql`、`234_channel_max_reasoning_effort_multiplier.sql` 和 `234_group_codex_models_manifest_config.sql`。迁移 runner 按完整文件名和 checksum 处理，已发布的重复数字前缀文件不得重命名、合并或改写。
- `usage_logs.upstream_request_id` 只保存上游响应头声明的标识；账号级 header 配置为空或上游未返回时保持 NULL。索引迁移是 `_notx.sql`，必须沿用事务外执行约定。
- `groups.codex_models_manifest_config` 保存 manifest 账号投影配置，Codex catalog 由 API Key 绑定分组生成；`channels.max_reasoning_effort_multiplier` 参与 reasoning effort 能力/价格合同，不能在 DTO 层静默丢失。

## 0.1.185 合并增量

- 本轮新增三个独立的 `231_*` migration：`231_add_usage_log_native_compaction_v2.sql`、`231_add_usage_log_requested_reasoning_effort.sql` 和 `231_user_restrict_public_groups.sql`。migration runner 按完整文件名排序与记录 checksum；同序号文件不得合并、重命名或修改已应用内容。
- `usage_logs.native_compaction_v2 BOOLEAN NOT NULL DEFAULT FALSE` 只标记运行时确认的原生 OpenAI remote compaction v2，不替代 `request_type` 或 `stream`。列表、费用/模型聚合、trend 与 dashboard snapshot 都必须传递同一个可选布尔过滤。
- `usage_logs.requested_reasoning_effort VARCHAR(20)` 可空且无默认值。OpenAI 的 `coalesceRequestedReasoningEffort` 优先保存客户端请求值，未采到时回填实际转发值，历史行可为 NULL。`reasoning_effort` 保存有效转发值并参与计费。例如命中 [Astra 规则](../../docs/features/openai-astra-reasoning-effort-design-cn.md) 时，默认档位 medium 下，显式 max 通常记录为 max / medium，未传时通常记录为 medium / medium，缺省遇 low 上限记为 low / low。压缩换模不清空原始值（含 disabled、persistent），成功出站档位优先取本次有效配置更新，不从首发模型后缀推断回退档位。
- `users.restrict_public_groups BOOLEAN NOT NULL DEFAULT false` 保持存量用户可绑定任意公开分组。为 true 时，现有 `user_allowed_groups` 关系同时表示公开分组白名单和专属分组授权；只有管理侧 DTO 暴露该开关。
- 长上下文阶梯的数据源是模型价格目录或 `pricing.override_file`。override 在远程目录与 fallback 之上按字段浅合并，`null` 删除字段；条目显式 `long_context_*` 值优先于从 `*_above_<N>k_tokens` 折算的阶梯。

## 0.1.183 合并增量

- `backend/migrations/224_user_platform_quotas_add_cn_providers.sql` 把 `kimi`、`zhipu`、`deepseek` 加入用户平台配额约束；缺失配额行会被解释为无限额，因此该约束必须与 `AllowedQuotaPlatforms` 同步。`225_backfill_codex_fingerprint_seed.sql` 为已启用 fingerprint mode 的 OpenAI OAuth 账号补合法 UUID seed，保留既有有效值。
- `225_channel_model_time_pricing.sql` 为 `channel_model_pricing` 增加 `time_pricing JSONB`；`228_channel_pricing_multipliers.sql` 增加模型 Fast/Flex multiplier 与时段 input/output/cache write/cache read multiplier，所有非空倍率必须大于 0。运行时先选择标准渠道价格，再叠加 service tier 或命中时段的覆盖/倍率。
- `226_channel_monitor_quota_mode.sql` 扩展 8 平台 provider 约束，新增 monitor `check_mode`、关联 `account_id`、history `quota JSONB` 和默认关闭的 `channel_monitor_show_quota`。`quota` 只查询账号用量，`quota_probe` 同时探活；账号删除时外键置空但监控记录保留。
- `226_add_usage_log_effective_model_indexes_notx.sql` 为 `COALESCE(NULLIF(BTRIM(requested_model), ''), model)` 和 upstream model 等效表达式增加 created/id 降序并发索引；该 `_notx.sql` 必须由 migration runner 在事务外执行。`227_composite_routes_add_cn_providers.sql` 允许 Composite route 指向三种 CN provider。
- `229_plugins.sql` 新增 `sub2api_plugin_installations` 与 `sub2api_plugin_bindings`，启用范围以 capability/platform/account type 唯一；账号表不保存插件字段。`230_plugin_artifacts.sql` 增加原始签名包 `artifact_data BYTEA`，供多实例节点重新复验和解包，旧记录允许为空。
- 新增领域对象 `PluginInstallation`/`PluginBinding` 由 SQL repository 管理而非 Ent schema；包清单、二进制、签名和配置状态与运行时健康分离。Channel Monitor history 的 `MonitorQuotaSnapshot` 与账号 `extra` 中的 provider quota snapshot 口径也必须分离。

## 0.1.177 合并增量

- `backend/migrations/222_group_usage_daily_rollups.sql` 新增 `usage_group_daily_rollups(bucket_date, group_id, actual_cost, computed_at)` 与单行 `usage_group_rollup_state`。INSERT transition-table trigger、UPDATE/DELETE row trigger 会在已发布范围内的源记录变化时后退 `closed_before`；迁移只建结构和失效链，历史回填由后台作业执行。
- `backend/migrations/223_group_usage_rollup_timezone.sql` 为 state 新增 `timezone_name`, 并让 trigger 以 PostgreSQL `current_setting('TimeZone')` 计算自然日。222 创建的既有日桶标记为 `Asia/Shanghai`; 若当前服务时区不同，首次同步会从当前保留范围重建日桶。
- 分组汇总的 `total_cost` 是当前仍保留在 `usage_logs` 范围内的 rollup + tail，并非永久全历史账本。`retained_from` 随最早保留 usage 更新；清理旧 usage 时会同步删除超出保留范围的 rollup，避免把已清理原始记录继续计入管理端累计值。
- Grok 长上下文只受分组 `long_context_pricing_enabled` 控制，不再与 OpenAI 账号级 `openai_long_context_billing_enabled` 取交集；未知 Grok 文本模型仍回落 4.5 价卡，但 image/video/audio 等媒体族必须排除该文本兜底。

## 0.1.176 合并增量

- `backend/migrations/221_group_model_pricing.sql` 向 `groups` 增加 `long_context_pricing_enabled BOOLEAN NOT NULL DEFAULT TRUE` 和 `model_pricing JSONB`，并把存量长上下文开关归一为 true 以保持升级前计费语义。Ent schema 与仓储/auth-cache snapshot 必须同时携带这两个字段。
- `model_pricing` 序列化 `[]ChannelModelPricing`, 保存时清除 channel 实体 ID，验证 model 非空、billing mode 与 tier 合同；运行时优先级为分组逐模型 -> 渠道 -> LiteLLM -> fallback。分组未命中时才继续下一层，不能把空配置解释成零价。
- Grok 4.6/4.5/4.3 和 Build 的内置 token 价卡使用 200k 包含边界的长上下文阶梯；未登记的 Grok 文本型号保守回落当前 Grok 4.5 价卡，不允许新文本模型默认零计费。`response_model` 计费仅接受确定识别的 token 价格，不使用模糊系列名猜价。
- `BackupService` 的分卷 manifest 记录 part key/size/hash；恢复程序按顺序流式拼接、验证各卷与整体 checksum，不把完整备份一次性读入内存。

## 核心领域

Sub2API 的核心对象:

- User: 用户, 角色, 余额, OAuth identity, 属性, TOTP 和 Passkey 凭据。普通资料/权限更新使用 `UserUpdateFields` 显式列掩码；余额不经通用 `Update`, 管理员 set/add/subtract 走原子 `SetBalance` / `AdjustBalance`。
- API Key: 用户侧调用凭证, 关联 group, rate limit, quota, last used。编辑使用 `APIKeyUpdateFields` 显式列掩码, 避免覆盖并发累计的 quota/rate-limit 字段。
- Group: 调度和计费分组, 控制 platform, model mapping, rate multiplier, 高峰时段倍率, Grok 图片/视频/Voice/Search 独立定价, Codex alpha search 按次价格, RPM, OpenAI reasoning effort 映射/上限, 支持模型范围和自定义 `/v1/models` 列表。`profit_control_enabled`、`profit_min_margin`、`profit_safety_buffer` 控制 token 分组的利润准入, 默认关闭/0/0；仅 `openai`、`anthropic`、`gemini`、`grok`、`antigravity` 可启用。字段只在管理端 DTO 暴露, 普通用户侧分组 DTO 必须隐藏；auth-cache snapshot 和调度准入会使用这些值。
- CompositeModelRoute: composite group 的 public model 路由表, 记录 exact/prefix、endpoint、具体 target platform、upstream model、priority 和 enabled；运行时仍以具体平台完成账号调度、配额、计费和 usage 归因。
- Account: 上游账号, 支持 OAuth/API Key/cookie/setup token 等类型, 可绑定 proxy, group, model whitelist 和 quota; OpenAI 账号支持 endpoint capability, pool retry status codes, quota threshold auto-pause, Codex CLI only、允许 Claude Code 客户端、Agent Identity 和 Spark 影子账号。管理员可安全复制拥有静态凭据的账号, 但新副本默认不可调度且不会继承运行态 quota/probe/cache 状态。
- Channel: 模型平台定价和渠道能力管理。
- UsageLog: 请求用量记录, billing, token, endpoint, service tier, image/video metadata 等; 视频行记录 `video_count`, `video_resolution`, `video_duration_seconds` 以支持按秒审计计费。
- BatchImageJob/Item/Event: 批量生图任务、单项结果与事件流, 配合用户 frozen balance / hold / settlement / download cleanup。
- SubscriptionPlan/UserSubscription: 套餐和用户订阅。
- PaymentOrder/PaymentProviderInstance/PaymentAuditLog: 内置支付系统。
- GrokOAuthClient/Grok quota snapshot: Grok/xAI OAuth 与订阅配额快照支撑, 运行态快照主要保存在账号 `extra`。
- RedeemCode/PromoCode/Affiliate: 兑换码, 优惠码, 邀请返利。
- Ops: error log, upstream error, metrics, alert, dashboard aggregation。
- ChannelMonitor: 渠道监控, 模板, 历史和 daily rollup。
- SecuritySecret/IdempotencyRecord/TLSFingerprintProfile/ErrorPassthroughRule/ContentModeration: 安全和可靠性支撑。

## Ent Schema

位置: `backend/ent/schema/`。

当前重要 schema 文件包括:

- `user.go`, `auth_identity.go`, `auth_identity_channel.go`
- `api_key.go`, `group.go`, `account.go`, `account_group.go`
- `composite_model_route.go`
- `usage_log.go`
- `batch_image_job.go`, `batch_image_item.go`, `batch_image_event.go`
- `subscription_plan.go`, `user_subscription.go`
- `payment_order.go`, `payment_provider_instance.go`, `payment_audit_log.go`
- `channel_monitor.go`, `channel_monitor_history.go`, `channel_monitor_daily_rollup.go`, `channel_monitor_request_template.go`
- `setting.go`, `security_secret.go`, `idempotency_record.go`

`users` 角色与管理权限:

- `role` 支持 `admin`、`sub_admin`、`user`。
- `admin_permissions` 是 `JSONB NOT NULL DEFAULT '[]'::jsonb`, 仅 `sub_admin` 保存权限码; 用户离开该角色时 service 必须清空数组, 避免 stale 权限复用。
- 权限按账号保存, 不自动给存量子管理员授予后续新增权限。创建/更新时未知权限码返回 400。

修改 schema 后:

```bash
cd backend
go generate ./ent
go generate ./cmd/server
```

生成代码在 `backend/ent/`, 必须随 schema 一起提交。

## SQL Migration

位置: `backend/migrations/`。

运行器: `backend/internal/repository/migrations_runner.go`。

关键规则:

- migration 启动时自动执行。
- `schema_migrations` 表记录 filename, checksum, applied_at。
- checksum 是 trimmed file content 的 SHA256。
- 已应用 migration 不可修改, 不可删除, 不可重命名, 不可重排。
- runner 使用 `sort.Strings` 按**完整文件名**排序, 并以完整 filename 去重；数字前缀不是唯一键, 同号 migration 会独立执行。已发布的重复前缀文件不得为了“补齐编号”而重命名。
- 普通 `*.sql` 在事务内执行。
- `*_notx.sql` 非事务执行, 仅用于 `CREATE INDEX CONCURRENTLY` / `DROP INDEX CONCURRENTLY` 等场景。
- `_notx.sql` 必须写幂等 SQL, 如 `CREATE INDEX CONCURRENTLY IF NOT EXISTS`。

新增 migration 时只新增下一个编号文件, 不修旧文件。

当前调度性能相关索引:

- `backend/migrations/150_account_group_scheduler_indexes_notx.sql` 为 `account_groups` 新增 `(group_id, priority, account_id)` 和 `(account_id, priority, group_id)` 并发索引, 用于账号分组调度查询; 这是 `_notx.sql`, 必须保持 `CREATE INDEX CONCURRENTLY IF NOT EXISTS`。
- `backend/migrations/151_account_autopause_expiry_index_notx.sql`(上游 v0.1.137)为 `accounts (expires_at)` 加部分索引(`deleted_at IS NULL AND schedulable AND auto_pause_on_expired`), 加速到期自动暂停扫描; `_notx.sql`。
- `backend/migrations/151_channel_monitor_jitter.sql`(上游 v0.1.137)为渠道监控加 `jitter_seconds`(每次调度在 `interval_seconds` 基础上 ± [0, jitter_seconds] 均匀随机偏移, 0=固定间隔与历史一致), 同步 Ent schema `channel_monitor`。
- `backend/migrations/152_scheduler_outbox_dedup_key.sql` + `153_scheduler_outbox_pending_dedup_key_index_notx.sql`(上游 v0.1.137)为 scheduler outbox 加 `dedup_key` 列与 pending 部分唯一索引, 配合 claim 时释放 / 消费后清理(10s grace)防止快照事件重复。
- `backend/migrations/154_add_ops_system_logs_api_key_id.sql` + `155_add_ops_system_logs_api_key_id_index_notx.sql`(上游 v0.1.140)为 `ops_system_logs` 新增 `api_key_id` 与 `(api_key_id, created_at DESC)` 并发索引, 支持系统日志按 API Key 精确筛选和清理。
- `backend/migrations/156_content_moderation_matched_keyword.sql`(上游 v0.1.140)为 `content_moderation_logs` 新增 `matched_keyword`, 用于风控关键词拦截审计。
- `backend/migrations/157_user_platform_quotas_add_grok.sql`(上游 v0.1.140)重建 `user_platform_quotas.platform` CHECK 约束, 将 `grok` 纳入允许平台; 这是旧约束的超集, 用于修复注册/补全平台 quota 快照时写入 Grok 默认配额失败。
- `backend/migrations/154_account_spark_shadow.sql` + `154a_account_spark_shadow_indexes_notx.sql`(上游 v0.1.142/v0.1.143)为 `accounts` 增加 `parent_account_id`、`quota_dimension(global|spark)`、父账号外键和 active spark 影子一父一影子部分唯一索引。影子账号不能自持凭据, 软删除后可重建同母账号 shadow。
- `backend/migrations/158_add_group_peak_rate_multiplier.sql` 为 `groups` 增加 `peak_rate_enabled`, `peak_start`, `peak_end`, `peak_rate_multiplier`; 仅订阅类型分组可启用, 窗口格式 `HH:MM`, 不支持跨天, 高峰因子只乘入 token 计费倍率, 图片按次倍率不受影响。
- `backend/migrations/158_enable_grok_media_generation_groups.sql` 回填既有 Grok group 的 `allow_image_generation=true`, 支撑 Grok images/videos media 路由复用图片能力 gate。
- `backend/migrations/159_batch_image_foundation.sql` 到 `169_batch_image_parent_batch.sql` 是 batch image 任务基础表、用户 frozen balance、provider refs、定价快照、分组 gate、默认折扣/hold、下载/删除、失败隐藏、任务名和 parent batch 的连续迁移; 这些 migration 已进入上游, 只能追加后续编号, 不要改旧文件。
- `backend/migrations/170_add_grok_video_pricing_controls.sql` 为 `groups` 增加视频独立倍率和 480p/720p/1080p 单价; `171_allow_video_usage_without_image_size.sql` 放宽旧 image size 约束; `172_video_per_second_billing_metadata.sql` 为 `usage_logs` 增加视频数量、分辨率、时长并把价格口径明确为 USD/s。视频总成本为分辨率每秒单价乘请求时长; token-mode 渠道的视频行也必须通过约束并完整落 usage。
- `backend/migrations/174_add_usage_logs_api_key_latest_ip_index_notx.sql` 为每个 API Key 查询最近非空 IP 增加 `(api_key_id, created_at DESC, id DESC) INCLUDE (ip_address)` 部分并发索引; API Key 列表查询还会限制每个 key 的 latest-IP 子查询, 避免扫描全部历史。
- `backend/migrations/174_group_web_search_price_per_call.sql` 为 `groups` 增加可空 `web_search_price_per_call DECIMAL(20,8)`。NULL 使用内置默认价 0.01 USD/次; 两个 `174_` 文件按完整文件名独立执行, 不得为数字前缀重复而重命名。
- `backend/migrations/174_add_usage_log_long_context_billing.sql` 为 `usage_logs` 增加 `long_context_billing_applied`; `175_default_openai_long_context_billing.sql` 将既有 OpenAI 账号的 `extra.openai_long_context_billing_enabled` 默认写为 `false`。是否应用长上下文费率由最终凭据账号控制, Spark shadow 必须先解析母账号。
- `backend/migrations/175_add_ops_system_logs_host.sql` + `175a_add_ops_system_logs_host_index_notx.sql` 为 `ops_system_logs` 增加有长度边界的 `host` 和 `(host, created_at DESC)` 并发索引, 支持多实例日志按主机筛选。
- `backend/migrations/176_channel_monitor_grok_provider.sql` 扩展 channel monitor provider CHECK 与请求模板, 允许 `grok`; 同步 Ent schema 和 fixture migration test。
- `backend/migrations/177_add_sub_admin_permissions.sql` 为 `users` 增加非空 JSONB `admin_permissions`, 默认空数组; Ent schema 与生成代码必须同步提交。
- `backend/migrations/177_add_subscription_plan_currency.sql` 为订阅套餐增加 display-only ISO 4217 `currency`; 空字符串保持旧套餐无币种标签。
- `backend/migrations/178_channel_image_input_price.sql` 与 `179_usage_log_image_input_tokens.sql` 分别增加渠道 `image_input_price` 和 usage log 的 `image_input_tokens` / `image_input_cost`; 图生图/图片编辑可把图片输入 token 与文本输入 token 分价, 但 `total_cost` 口径不变。
- `backend/migrations/180_audit_logs.sql` 新增 append-only `audit_logs` 及 created/actor/action/client IP 索引; request body 和 credential 只保存脱敏/截断值。
- `backend/migrations/181_group_duplicate_operation_id.sql` 为 group duplicate 增加 active partial unique operation identity, 用于模糊提交后的幂等恢复。
- `backend/migrations/181_prompt_audit.sql` 新增 `prompt_audit_jobs` 与 `prompt_audit_events` 及调度、request/user/API key/group/hash/时间查询索引。job 只存 hash、脱敏 preview、长度和状态等元数据；event 保存 scanner 决策、证据和策略版本。
- `backend/migrations/182_prompt_audit_full_prompt.sql` 为 `prompt_audit_events` 增加 `full_prompt TEXT NOT NULL DEFAULT ''`。当前源码会把未脱敏审计原文持久化到 event, 最多 65,536 rune, 仅详情查询加载；这条后续 migration 已改变 181 文件头部“raw prompts 不进 PostgreSQL”的早期说明, 数据保护判断必须以 182 和当前 repository 为准。
- `backend/migrations/183_ops_ingress_reject_aggregates.sql` 新增分钟桶入口拒绝聚合表, 唯一维度为 bucket/reason/route/protocol/client IP/user/API key；服务端在内存中有界聚合后批量 upsert, 不逐请求写库。
- `backend/migrations/184_auth_cache_invalidation_outbox.sql` 新增只保存 API Key SHA-256 的 durable outbox, 并在 API Key、用户、分组和独占分组授权关系变化时由 trigger 入队。worker 使用 lease/重试/二次安全失效保证多实例 L1/L2 收敛, 明文 API Key 不离开 `api_keys`。旧 `deleted_api_key_audits` 与 `ops_error_logs` 凭据归因列只允许在全量实例升级、dry-run 清理和恢复点确认后, 由 `backend/scripts/finalize-ingress-reject-cleanup.sql` 人工删除；该脚本不是自动 migration。
- `backend/migrations/185_group_reasoning_effort_policy.sql` 新增 `groups.max_reasoning_effort` 和 `reasoning_effort_mappings`，默认分别为空字符串和空数组。现行映射最多 64 条，按来源等级、匹配方式和模型范围判重。来源可为 `none`，目标可为 `deny`。OpenAI、Composite 支持 minimal 至 max，Anthropic 支持 low 至 max。见 `NormalizeReasoningEffortMappings`。
- `backend/migrations/172_composite_model_routes.sql` 新增 `composite_model_routes`: group 级软删除 route, `match_type=exact|prefix`, endpoint allowlist、具体 platform CHECK、active 唯一键 `(group_id, endpoint, match_type, public_model)` 与 enabled/priority 索引。它与既有 `172_video_per_second_billing_metadata.sql` 共享数字前缀, runner 按完整文件名独立执行, 不得重命名。
- `backend/migrations/186_group_auth_cache_image_generation.sql` 扩展 group auth-cache invalidation trigger, 将 `allow_image_generation` 变化纳入 API Key SHA-256 outbox 失效, 不改已发布 migration 184。
- `backend/migrations/186_alipay_mobile_precreate_deep_link.sql` 幂等写入默认关闭的 `ALIPAY_MOBILE_PRECREATE_DEEP_LINK=false` setting；只有管理员显式启用后, 官方 Alipay 的移动端订单才改走 precreate 深链路径。
- `backend/migrations/187_add_usage_log_session_id.sql` 为 `usage_logs` 增加可空 `VARCHAR(255) session_id` 及部分索引 `idx_usage_logs_session_id_created`; 只保存经过 UTF-8、控制字符和长度校验的客户端显式会话标识。
- `backend/migrations/188_allow_live_usage_request_type.sql` 把 `usage_logs.request_type` CHECK 上限扩到 5, 其中 5 对应 OpenAI Live；不得改写已发布的旧 request type 数值。
- `backend/migrations/189_add_group_allow_live.sql` 为 `groups` 增加默认关闭的 `allow_live BOOLEAN NOT NULL DEFAULT false`; 它是 Live 路由的分组级显式授权, 与账号 endpoint capability 共同生效。
- `backend/migrations/190_add_users_email_alias_dedup_index_notx.sql` 为去空白、转小写、去点后的 email 表达式增加并发索引, 支撑注册邮箱别名候选查询；注册事务仍需按归一化收件箱身份加锁并做最终应用层判定, 该索引本身不是唯一约束。
- `backend/migrations/191_passkey_credentials.sql` 新增 `passkey_credentials` 和用户级稳定 WebAuthn handle, credential ID 全局唯一且按 user/created_at 建索引。凭据内容、签名计数和 backup 状态由 Passkey repository 管理；已发布后只能追加后续 migration, 不得改写本文件。
- `backend/migrations/192_group_profit_control.sql` 为 `groups` 增加 `profit_control_enabled BOOLEAN NOT NULL DEFAULT FALSE`、`profit_min_margin DECIMAL(10,4) NOT NULL DEFAULT 0`、`profit_safety_buffer DECIMAL(10,4) NOT NULL DEFAULT 0`。两个比例各在 `[0,1)`, 和必须小于 1；非支持平台归一化为关闭和零值。运行时只允许账号倍率 `U <= D * (1 - margin - buffer)` 的候选参与调度, 其中 `D` 为请求定价时刻的有效下游倍率。
- `backend/migrations/193_group_profit_control_auth_cache_invalidation.sql` 重建 group auth-cache invalidation trigger, 将三项利润控制字段以及定价相关字段纳入 outbox 失效判断。鉴权快照必须投影这些字段；管理端常规保存主动失效缓存, 直接 SQL 修改也会让关联 API Key 的鉴权快照失效。

0.1.172-0.1.173 新增 migration 合同:

| 文件 | 稳定规则 |
| --- | --- |
| `194_add_usage_log_upstream_response_model.sql`、`195_add_usage_log_upstream_model_mismatch_index_notx.sql` | `usage_logs` 新增可空 `upstream_response_model VARCHAR(200)` 与 `upstream_model_mismatch BOOLEAN`, 并为 `IS TRUE` 行建立按时间倒序的部分并发索引。195 是 `_notx.sql`; runner 会先删除同名 invalid index, 再逐语句非事务执行。 |
| `194_channel_monitor_v2.sql`、`195_channel_monitor_mode.sql` | 创建单行 V2 config/watermark、1 分钟平台/用户/错误/延迟直方图事实表；不在 migration 内回填历史。实现模式存于 setting `channel_monitor_mode`, 当前文件默认 `v1`, 与 V2 被动聚合互斥。 |
| `196_channel_monitor_v2_ignored_error_categories.sql` 至 `198_channel_monitor_v2_health_thresholds.sql` | 增加忽略错误类别、仅对精确 factory config 播种热门模型, 并加入可配置健康阈值。空模型列表表示展示全部真实模型；非空列表只影响展示归类, 聚合仍保存真实模型名。 |
| `199_channel_monitor_v2_fixed_rollups.sql` 至 `202_channel_monitor_v2_full_table_permissions.sql` | 增加 5 分钟/1 小时/12 小时/24 小时固定 rollup 缓存、按 `CURRENT_USER` 授予运行时读写权限, 并只把未修改的 factory config 刷新周期从 60 秒迁到 300 秒。 |
| `203_channel_monitor_v2_default_ignore_and_cache.sql` 至 `206_channel_monitor_v2_privacy_defaults.sql` | 设置 factory 忽略类别；203 曾写入缓存率 0.85/0.60, 205 只把未修改 factory pair 还原 0/0。204 创建吞吐隐藏 setting, 206 将 false-like 值迁为 `true`, 使最终隐私默认隐藏 RPM/TPM。 |
| `217_group_video_model_prices.sql` | `groups.video_model_prices` 保存 Grok 视频“规范模型族 × 分辨率”的 USD/s 覆盖；解析顺序为该 map、legacy `video_price_*`、代码内 model-aware 默认价。 |
| `218_group_audio_voice_pricing.sql`、`219_group_search_price_per_1k.sql` | 增加 Grok realtime(USD/min)、TTS(USD/百万字符)、STT(USD/hour)和搜索(USD/1000 calls)价格列。NULL 使用代码默认价, 0 明确免费, 正数为分组覆盖价。 |
| `220_clear_non_grok_video_generation_config.sql` | 首次执行先创建 `groups_video_price_backup_220`, 再清空非 Grok、非 composite 分组的 legacy 与 per-model 视频价；composite 可能路由 Grok, 当前版本保留其配置。备份表确认无需回滚后才能人工删除。 |
| `243_gpt_quota_display.sql` | GPT 账号额度展示：单例 `gpt_quota_display_config`（默认关闭、30/60 分钟、`version` 乐观锁、`last_slot_at` 槽位去重）、`gpt_quota_display_entries`（account_id 唯一、别名、selected）、每账号一行 `gpt_quota_display_snapshots`（窗口 JSONB，缺失为 SQL NULL；`sampled_at` 条件发布；`last_attempt_*`/`retry_after` 承载跨实例冷却与 429 退避）。与 `accounts.extra` 隔离；账号软删除不级联，读取按 `deleted_at` 排除。 |
| `265_gpt_iq_test.sql` | GPT 降智测试：单例 `gpt_iq_test_config`（开关、`run_time`、`last_run_date`、判定/额度阈值、每日预算、保留期）；`gpt_iq_test_cases`（可变属性 + `current_revision_id` 可延迟 FK）与不可变 `gpt_iq_test_case_revisions`；`gpt_iq_test_batches`（`((TRUE)) WHERE status='running'` 部分唯一索引、`lease_token`、心跳）；`gpt_iq_test_results`（`entry_id` FK 额度条目 CASCADE，`status`/`reason`/`correct` 分列，回答 ≤64 KB）；`gpt_iq_test_daily_usage`；`gpt_iq_test_backoff`。设计 `docs/features/gpt-iq-test-design-cn.md` §11。 |
| `266_external_usage_user_daily_rollups.sql` | 多站点组织用量：`external_usage_user_daily_rollups`（外站日汇总，主键 `site_id, bucket_date, user_email, platform`，另有 `(bucket_date, user_email)` 索引，CHECK 约束邮箱已规范化、请求数为正）与 `external_usage_sync_runs`（同步审计与水位；`(site_id, started_at DESC)` 索引和仅含成功记录的 `(site_id, window_end DESC)` 部分索引）。只建表，不改既有表，空表时报表与升级前一致。口径见下文“组织用量报表口径”。 |

> 已知双 `151_` 前缀(上游 v0.1.137 自带): `151_account_autopause_expiry_index_notx.sql` 与 `151_channel_monitor_jitter.sql` 来自上游不同分支。runner 按**完整文件名** `sort.Strings` 排序并以 `WHERE filename = $1` 去重, 不依赖数字前缀唯一, 故两文件独立执行互不覆盖, 运行无影响; 不要为"对齐编号"去重命名已发布 migration(违反不可重命名/重排规则)。

> 当前还存在双 `194_` 与双 `195_`: 响应模型审计和 Channel Monitor V2 文件都必须按完整文件名保留。`migrations_runner.go` 对 195、218、219、220 使用迁移名 + 已知 checksum 的窄兼容规则：旧 195 已写入 `v2` 的数据库会保留该 mode；218/219 的历史差异仅为注释/语义说明, schema 相同；旧 220 可能已经清空 composite 视频价, checksum 兼容只允许继续启动, 不会重跑或自动恢复数据。

> 上游已知风险（本地未修）: migration 206 会把已有 `false|0|off|disabled` 全部改为 `true`, 无法区分 factory 默认与管理员主动关闭吞吐隐藏, 升级后需复核 `channel_monitor_hide_throughput`。旧版 migration 220 可能在没有当前备份/排除条件时清过 composite 视频价；应按数据库实际 `schema_migrations` checksum 和备份表判断, 不得假设当前 SQL 会自动补偿。

## 注册邮箱主域额度

- `registration_email_suffix_whitelist` 为空时继续允许任意邮箱。白名单非空时, 精确后缀或通配后缀命中的邮箱正常放行；未命中时 `registration_email_domain_quota_enabled=false`（默认）保持严格白名单拒绝, 只有显式开启后才允许每个可注册主域最多创建一个账户。
- 主域通过 `publicsuffix.EffectiveTLDPlusOne` 归一化, 例如 `team.example.co.uk` 与 `example.co.uk` 共用 `example.co.uk` 额度；公共后缀库无法归一化时保守使用清理后的原域名。额度统计包含该主域及子域下的未删除用户。
- 注册验证码发送、邮箱注册、邮件验证完成、OAuth 自动注册和 pending OAuth 邮箱建号都必须经过同一策略。service 层 count 是早期提示, 最终约束在 `userRepository.CreateWithEmailAliasGuardAndDomainLimit`: 同一 Ent 事务内按邮箱字面量、归一化收件箱 identity、主域三个 repository-scoped key 串行化, 再复查域额度与别名冲突后写用户, 防止并发绕过。

## 支付领域

内置支付系统支持:

- EasyPay
- Alipay 官方
- WeChat Pay 官方
- Stripe
- Airwallex

主要路径:

- 后端支付抽象: `backend/internal/payment/`
- Provider: `backend/internal/payment/provider/`
- 支付服务: `backend/internal/service/payment_service.go`, `payment_config_service.go`, `payment_order_expiry_service.go`
- 前端用户支付页: `frontend/src/views/user/*Payment*`
- 前端管理支付页: `frontend/src/views/admin/orders/*`
- 文档: `docs/PAYMENT_CN.md`, `docs/ADMIN_PAYMENT_INTEGRATION_API.md`
- 移动端订单请求可显式传 `is_mobile`(缺失时回落 User-Agent)。当 `ALIPAY_MOBILE_PRECREATE_DEEP_LINK` 开启、可见支付方式确为官方 Alipay 且请求为移动端时, provider 使用 `alipay.trade.precreate` 并在有 QR code 时回传 `alipay_mobile_precreate_deep_link=true`; 其余场景保持既有 WAP/二维码合同。

支付订单状态包括:

- `PENDING`
- `PAID`
- `COMPLETED`
- `EXPIRED`
- `CANCELLED`
- `FAILED`
- `REFUND_REQUESTED`
- `REFUNDING`
- `REFUND_PENDING`
- `PARTIALLY_REFUNDED`
- `REFUNDED`
- `REFUND_FAILED`

支付回调必须验签, 成功后充值, 并支持支付成功但充值失败后的重试。

支付金额与订阅修复口径:

- 余额充值金额计算在 `backend/internal/service/payment_amounts.go`: `calculateCreditedBalance` 按充值倍率入账; 订阅套餐 price 是直付价, 不再用余额充值倍率反算支付金额; refund 金额按订单金额、实付金额和币种 fraction digits 计算。
- 余额扣费在 `usage_billing_repo.go` 先尝试 `balance >= amount` 的原子更新; 不足时仍写入负余额并返回 `BalanceOverdrafted`, 调用方必须据此处理防持续透支策略。
- 订阅订单履约需要应用兑换倍率并保持幂等审计; validity unit 支持单复数输入归一化。
- 余额/订阅履约使用 `payment_fulfillment.go` 的 5 分钟 lease: `PAID`/`FAILED` 或超时 `RECHARGING` 订单通过 status + `updated_at` 条件抢占, 完成/失败写回也按 lease version CAS, 防止旧 worker 覆盖新 worker; 通知和 audit action 仍需幂等去重。
- 管理端订单金额展示应优先读取订单自身 `currency` 字段决定币种符号, 不要只依赖当前 provider 默认币种。
- 管理端支付 Dashboard 的 today/total/average、daily series、payment method 和 top users 都按 `PaymentOrderCurrency` 分币种聚合；currency 来自订单 provider snapshot, 缺失/非法时回落默认币种。响应金额是 `map[currency]amount`, top users 是每币种独立排行, 任何层都不得跨币种求和或生成混合排行。
- 退款 provider 可实现 `payment.RefundQueryProvider`; 网关退款返回 pending 时订单进入 `REFUND_PENDING`, 后台 `POST /api/v1/admin/payment/orders/:id/refund/query` 查询并最终落 `REFUNDED`/`REFUND_FAILED`。匿名 public out_trade_no 查单只返回最小状态字段; resume token 查单才返回支付结果页所需完整合同。

## 外部支付 Admin API

`docs/ADMIN_PAYMENT_INTEGRATION_API.md` 记录外部支付系统对接:

- 推荐认证: `x-api-key: admin-<64hex>`。
- 幂等写接口额外传 `Idempotency-Key`。
- 创建并兑换: `POST /api/v1/admin/redeem-codes/create-and-redeem`。
- 用户查询: `GET /api/v1/admin/users/:id`。
- 余额调整: `POST /api/v1/admin/users/:id/balance`。
- 购买页和自定义 iframe 会追加 `user_id`, `token`, `theme`, `lang`, `ui_mode`。

## 计费与用量

主要路径:

- `backend/internal/service/billing_service.go`
- `backend/internal/service/pricing_service.go`
- `backend/internal/repository/usage_log_repo.go`
- `backend/resources/model-pricing/model_prices_and_context_window.json`
- `backend/resources/model-pricing/README.md`

订阅配额重置:

- `241_subscription_self_daily_reset.sql` 增加附属表 `subscription_self_daily_reset_usage(subscription_id PK/FK, quota_date DATE, used_count, updated_at)` 与 settings key `subscription_self_daily_reset_policy`。三类组织 xunyou/wsdashi/other 默认均为 1，配置范围 0–100，使用当前邮箱分类；不存冗余 user_id，不增加定时任务。239/240 为部门分支已使用编号，本功能使用 241。
- `242_subscription_self_reset_events.sql` 增加只追加的历史表 `subscription_self_reset_events`（subscription/user/group id、organization 快照、quota_date、当日第几次 used_count、daily_limit、重置前日用量 daily_usage_usd_before、created_at），无外键以便订阅删除后仍保留历史。`Reset` 在 `Consume` 之后同事务写入，只记录成功；幂等重放不重复执行业务函数故不产生重复记录。管理员页 `/admin/subscriptions/self-reset-events`（仅完整管理员）按邮箱/组织/额度日期分页查询。历史从 242 生产应用时间（2026-09-28 21:36 +08）起算、未补录；之前的自助重置只剩状态表“每订阅最后一天”计数，查询记录少于用户实际点击次数属预期。对账须按 `schema_migrations.applied_at` 过滤：`idempotency_records`（scope `subscriptions.self_reset.user:%`，status=succeeded，保留 48h）成功数应等于同期事件数；管理员 `reset-quota`/`reset-daily-filtered` 与失败请求均不入该表。
- 自助次数按每订阅、服务端配置时区自然日计算；DATE 绑定 YYYY-MM-DD 字符串，读回 to_char 后按日历值比较，禁止混入 organizationUsageLocation 固定上海报表时区。旧日期计数逻辑视为 0，当天首次成功才 UPSERT；同日续期、组织变化和管理员重置不清计数。上限升降立即按“上限减今日已用”计算，不能得到负剩余。
- 自助排除 HasOneTimeDailyQuota 为真的一次性日卡，不按剩余时间判断日卡。普通旧窗口日用量逻辑视为 0，不扣机会；自助不改变周/月用量、额度、余额、历史或到期时间。

- 管理端接口 `POST /api/v1/admin/subscriptions/:id/reset-quota` 接收 `daily`, `weekly`, `monthly` 三个布尔字段, 至少一个为 true。
- `SubscriptionService.AdminResetQuota` 只重置被选中的用量窗口, 并在成功后失效订阅缓存和 billing cache。
- 管理端订阅列表的主序是每日剩余比例 `max(daily_limit_usd - effective_daily_usage, 0) / daily_limit_usd` 升序。日限为空或非正数的无限额订阅排最后；比例相同时沿用请求的 `sort_by` / `sort_order`, 再按订阅 ID 升序。普通订阅的日窗口早于当天零点时 `effective_daily_usage=0`, 未过期的一日订阅仍使用已存日用量, 超限用量钳制为 0% 剩余。PostgreSQL 的参数化排序表达式必须通过随外层 selector 累计参数的 `entsql.ExprFunc` 构造；不要在 `OrderExprFunc` 内调用 `Arg`, 该包装会提前固化 SQL 并丢失参数列表, 使排序占位符错误复用筛选参数。
- `POST /api/v1/admin/subscriptions/reset-daily-filtered` 在单条 PostgreSQL 语句内选择并更新匹配订阅；无论请求是否带 status, 写入时都只处理 active、未删除、未过期且用户/分组未删除的订阅。组织按当前用户邮箱域名精确筛选 `xunyou.com` / `wsdashi.com`, 忽略大小写但不包含子域名。Ent 的 PostgreSQL 组织筛选谓词必须用 `entsql.P` 配合 `Builder.Arg` 延迟生成占位符, 不能把带 `?` 的 `ExprP` 原始表达式直接嵌入 EXISTS 子查询。
- 批量重置只把 `daily_usage_usd` 清零并把 `daily_window_start` 设为当天零点, 不改变 weekly/monthly usage 或窗口。返回值 `reset_count` 是实际更新订阅数；该 UPDATE 与幂等成功结果在同一数据库事务提交。提交后才失效每个 user/group 的本机订阅缓存、共享 billing cache 并发布跨实例失效通知；共享动作使用固定并发和单个总时间预算, 缓存失败只告警且不把已提交写入伪装成失败。
- API Key `GET /v1/usage` 的 unrestricted subscription 响应在 `subscription.weekly_window_start` 返回周窗口起点, 与 daily/weekly/monthly usage 和 limit 一起供客户端展示当前周口径。
- API Key 鉴权发现订阅窗口过期时必须同步调用 `EnsureWindowMaintenance`, 用 expected window start 做条件重置并回读数据库快照后再校验限额; 不再异步清零后直接放行。管理员 `ResetUsageWindows` 是显式重置, 会原子更新所选窗口并返回刷新后的订阅。
- 日/周/月自动配额窗口的下一个边界不得越过订阅 `expires_at`。若订阅到期早于通常的 24 小时、7 天或 30 天周期, 当前窗口在到期时结束；鉴权维护、展示归一化和进度计算必须使用同一边界, 不能在订阅期外展示或复用新的完整窗口。
- 前端全量“重置配额”会同时传 `daily/weekly/monthly=true`; “重置日限”只传 `daily=true`, 周/月窗口保持不变。
- 支付订单履约时, 余额充值和订阅购买都会尝试邀请返利。订阅履约先写 `SUBSCRIPTION_ASSIGNED` 审计再执行返利, 最后 `SUBSCRIPTION_SUCCESS`; 历史已有 `SUBSCRIPTION_SUCCESS` 或新审计时不会重复延长订阅。返利幂等通过 `payment_audit_logs` 的 `AFFILIATE_REBATE_APPLIED` / `AFFILIATE_REBATE_SKIPPED` 动作占位和 `order_id, action` 唯一约束防重, SQL 会按 PostgreSQL 与 SQLite 方言分别生成占位符和时间函数。

配置:

- `pricing.remote_url`
- `pricing.hash_url`
- `pricing.fallback_file`
- `billing.circuit_breaker`
- `dashboard_aggregation`
- `usage_cleanup`

计费相关修改要同时检查用量写入, dashboard aggregation, subscription progress, billing cache 和前端展示。

Codex alpha search 按次计费:

- `OpenAIGatewayService.ForwardAlphaSearch` 只有上游 2xx 时返回 `WebSearchCalls=1`; 上游错误已直接透传时返回空结果, 不计费。
- `BillingService` 对成功调用使用分组 `web_search_price_per_call`; NULL 回落 0.01 USD/次, 显式 0 必须保留为免费, 不能被默认价覆盖。
- 计费结果仍写 usage log, 需要保持用户余额、订阅和 user x platform quota 的原子扣减/回滚语义。

上游倍率探测:

- Upstream billing probe 适用于 OpenAI、Anthropic、Gemini、Antigravity、Grok 的 API Key 账号；解析到合法声明倍率后可同步写回 `accounts.rate_multiplier`, 作为利润控制的上游成本倍率来源。官方 provider 域名通常返回 unsupported, 第三方 sub2api relay 可实现 `/v1/sub2api/billing` 合同。
- Snapshot 存在账号 `extra.upstream_billing_probe`, opt-in 开关为 `extra.upstream_billing_probe_enabled`；手工和后台探测都要防止账号 identity/proxy 在飞行中变化后覆盖新状态。

用量缓存 token 拆分: `UsageLogStats` 与 repository 聚合把缓存 token 拆为 `cache_creation_tokens`(cache write/缓存创建)与 `cache_read_tokens`(缓存命中), 管理端和用户侧用量统计 DTO/卡片都展示 `total_cache_creation_tokens` / `total_cache_read_tokens` 明细。OpenAI usage 的总 input 要扣除 cache read 和 cache write 后再计算普通输入; GPT-5.6 的 cache-write 单价来自模型价格或渠道显式覆盖, 显式 0 必须保留。hosted image Responses 的图片 token 可来自 `tool_usage.image_gen` / `response.tool_usage.image_gen`; 解析器仅在标准 usage 图片字段为 0 时补入 image input/output token, 避免与已有字段重复计费。修改用量聚合或展示时要保持各类 token 互斥统计。

缓存统计证据边界：`gateway_usage_billing.go` 的 `ForceCacheBilling` 可将普通 input 转为 cache_read 计费；Cache TTL Override 可重分配 5m/1h 创建桶并记录 `usage_logs.cache_ttl_overridden`。`gateway_upstream_response.go#resolveCacheTTLUsageOverrideTarget` 还支持上游注入 1h、计费归回 5m。因此账单缓存比例/TTL 分类不必然是上游真实缓存行为；Token Analysis 复用数量和窗口须验证来源，不能只依据缓存键未改写或当前账号配置。原生 Messages 也可改写 cache_control、断点及 TTL（`gateway_forward.go`），支持路径清单须覆盖这些策略。设计见 `docs/features/token-analysis-risk-classification-design-cn.md` 第 13 节。

上游响应模型审计把三层模型名分开保存: `requested_model` 是客户端请求, `upstream_model` 是 mapping 后实际发送值, `upstream_response_model` 是成功上游响应在本地重写前声明的值。OpenAI、Anthropic、Gemini 的流式/非流式 parser 都可采集；每次 account attempt 开始必须重置观察值, 同一 attempt 的终态声明覆盖较早声明, 冲突只记审计而不改变客户端响应。采集值按 rune 截到 200；`upstream_model_mismatch` 为三态：NULL=未观察到/历史数据, false=与实际发送模型一致, true=不同。repository 筛选必须使用 `IS TRUE` / `IS FALSE`, 不能把 NULL 合并进 false。

Grok 多模态定价必须保留 NULL/0/正数三态。视频优先读取 `video_model_prices` 后回退 legacy 分辨率列和 model-aware 默认价；Voice 分别按 realtime 分钟、TTS 百万字符、STT 小时计费；`search_price_per_1k` 默认 10 USD/1000 calls, 与 Codex alpha search 的 `web_search_price_per_call` 是不同字段和单位。

Gemini 3.6 Flash 及 Antigravity `-high/-low/-medium/-tiered` thinking-tier aliases 归一到 `gemini-3.6-flash` 价格卡；内置/远程缺失时 fallback 为 input 1.50 USD/MTok、output 7.50 USD/MTok、cache read 0.15 USD/MTok。lookup 先保留 exact tier 候选, 再回落 base, 便于未来 tier 独立定价。

Gemini 原生生图按响应中实际 `inlineData` / `inline_data` 图片 part（`image/*` 且 data 非空）计数, 因而自定义模型名也能按真实张数计费。累计式 SSE 取单个 payload 观察到的最大图片数, 不把后续重复整包累加；每次 failover/Forward attempt 先清零, 防止失败账号的图片叠加到成功账号账单。没有有效响应观察值时才回落请求/映射模型名的旧启发式。

OpenAI 长上下文计费须按实际路径判断（`openai_gateway_usage.go#calculateOpenAIRecordUsageTokenCost`、`billing_service.go#calculateTokenCost`）：统一定价路径以分组 `long_context_pricing_enabled` 为入口，账号 `openai_long_context_billing_enabled=true` 可额外开启，账号 false 不否决分组；无 resolver/group 的旧路径仍读取账号 gate。shadow 先解析母账号；GPT-6.1 Sol 的 OAuth/SetupToken 订阅路径豁免模型长上下文阶梯，自定义区间定价仍保留（`openai_subscription_long_context_test.go`）。`usage_logs.long_context_billing_applied` 表示模型阶梯实际增加费用，不涵盖所有自定义区间涨价；仅凭该 bool 与当前价卡不能还原历史正常档费用，Token Analysis 估算须另有历史基准。设计见 `docs/features/token-analysis-risk-classification-design-cn.md`。

用户侧用量统计已与管理端过滤口径对齐: `UsageLogFilters` 支持 `group_id`、请求模型源(`requested`)、`request_type`/legacy `stream`、`billing_type`、`billing_mode` 和日期范围; 管理端 list 还支持 `request_id` 精确筛选。`/api/v1/usage/dashboard/snapshot-v2` 可以一次返回 trend、model、group 分布。模型统计的 upstream 口径为空时回落 `usage_logs.model`, 不能回落 requested model 后把 mapping 误写成自映射。新增 usage 聚合字段时要同时检查 `usage_handler.go`、`usage_service.go`、`usage_log_repo.go`、前端 `frontend/src/api/usage.ts` 和 `UsageView.vue`。

`usage_logs.session_id` 是客户端显式关联字段, 可空且不参与计费、调度或 prompt cache；所有网关 handler 在离开 Gin 请求上下文前提取标量并传入异步 usage writer。OpenAI Live 结束时写 `request_type=live`, duration 记录会话持续时间；Live 租约释放与 usage 终态使用 Redis close marker 保证只完成一次。

Token Analysis 风险分类数据列(未上线): migration 249 给 `token_analysis_request_summaries` 加 `user_agent`、`client_family`、`client_family_version`(0=未识别历史行); migration 250 给摘要表与 `token_analysis_pending_responses` 加 `forward_path`、`cache_key_handling`、`upstream_cache_key_hash`、`usage_cache_source`(空串=未知, 只有原生 OpenAI Responses 写入)。migration 251 加指纹列(`fp_version`/`fp_state`/`prefix_end_hash`/`prefix_tail1_hash`/`items_end_hash`/`client_cache_key_hash`/`prefix_items`/`has_continuation_ref`)、行位置(`source_line_start`/`source_line_length`)、候选快照版本对(`cand_input_version`/`cand_checked_version`/`cand_state`/`cand_overflow`)与边表 `token_analysis_prefix_edges`; migration 252(_notx)建三个哈希部分索引与待重新匹配部分索引, 已登记到迁移执行器的无效索引重试清理。migration 253 加分类列(`cls_input_version`/`cls_checked_version`/`cls_rule_version`/`cls_state`/`cache_obs_state`/`cause`/`prefix_evidence`/`cache_eligibility`/`price_evidence`/`parent_archive_id`/`parent_cls_version_used`/`reusable_tokens`/`recoverable_tokens`/`amount`/`cold_input_cost`/`amount_inputs_hash`/`classified_at`), 254(_notx)建待分类部分索引 `idx_token_analysis_cls_pending`(同样登记重试清理)。migration 255 给摘要表与暂存表加 `upstream_items_hash`/`upstream_root_hash`(最终请求体提示词哈希, 空串=未记录); 256 建失效登记表 `token_analysis_cls_invalidations(archive_id, created_at)`(257 加 `seq`, 258 改为每次登记取全局序列 `token_analysis_cls_invalidation_seq` 的新值, 避免删除重建后复用旧值; 作业按读取时的 seq 删除)。259 加依赖版本 `cls_dep_version`/`cls_dep_checked_version`: `cls_input_version` 只随本行事实变化(总有登记, 子请求比较它), 传播/规则扫描/候选标记只加依赖版本, 两对任一不等即待分类; 260(_notx)建 `idx_token_analysis_cls_due` 覆盖两对并删除 254 的旧索引。256 建立的 `BEFORE UPDATE` 触发器 `token_analysis_usage_detached` 继续保留(`usage_log_id` 由非空变空时加 cls 版本并登记, 覆盖 usage_logs 删除触发的外键置空)。口径: ctx=input+cache_read+cache_creation, <50k 为 small, cache_read/ctx≥0.2 为 hit; 可复用量=floor(父三桶和/128)×128(≥1024), R=clamp(可复用量−子 cache_read, 0, 子 input), 金额=R×(本行输入价−本行读价), 不读价卡; `cold_input_cost`=input_cost+image_input_cost+cache_creation_cost。`_notx` 迁移按分号拆分语句, 注释里不能出现分号。设计见 `docs/features/token-analysis-risk-classification-design-cn.md`。

Token Analysis 选中用户趋势口径:

- 图表权威来源是 `usage_logs`, 不使用 `token_analysis_request_summaries`; 用户排行仍是归档样本, 因而排行值与“计费用量趋势”可能不同。
- 首版指标只有总 Token, 计算为 `input_tokens + output_tokens + cache_creation_tokens + cache_read_tokens`; 费用字段虽然沿用现有趋势 DTO 聚合, 前端不提供指标切换。
- 日/小时桶固定按 `Asia/Shanghai`; 日范围最多 90 个自然日, 小时仅单日。原始 `usage_logs` 的默认保留边界决定该能力不承诺查询 90 天以前的数据, 不新增日/小时预聚合表。
- 精确选人 SQL 使用已有 `idx_usage_logs_user_created (user_id, created_at)`; 该列序符合 user ID 等值过滤 + created_at 范围过滤。本功能没有 schema/migration 变更, 是否需要新索引只能由真实 `EXPLAIN ANALYZE` 证据决定。

组织用量报表口径:

- 完整设计见 `docs/features/organization-usage-report-design-cn.md`。
- 活跃用户是 `users.deleted_at IS NULL AND status='active'`, 角色包含 user/admin/sub_admin。组织按当前 `users.email` 的 `@` 后域名做大小写不敏感精确匹配: `xunyou.com -> xunyou`, `wsdashi.com -> wsdashi`, 其他域名及其子域名都归 `other`。
- 报表指标固定为 requests、input/output/cache creation/cache read tokens、total tokens 和 actual cost; total tokens 是四类 token 之和。`used_users` 表示选区内至少存在一条 usage log 的活跃用户。
- 个人 peak 与团队 champion 都按 `total_tokens DESC, actual_cost DESC, requests DESC, user_id ASC` 选择; 个人同用户同指标周期再按 period start 保持确定性。没有 usage log 的用户 peak 为 null。
- `as_of` 由 service 规范化为 UTC 并裁剪到不晚于服务器当前时间, 防止客户端时钟超前; 日期 end 只进一步限制 usage log 查询, 不改变响应中的 canonical `as_of`。它不是密码学签名, 也不回溯用户状态或邮箱; active user 和组织分类始终按查询时的当前 `users` 数据计算。
- 日汇总（migration 246）：`usage_user_daily_rollups(bucket_date, user_id, group_id(0=NULL), account_id)` 存请求数、四类 Token、`DECIMAL(24,10)` 费用；`usage_user_rollup_state.closed_before`（NULL=未初始化）是已发布日期的排他上界；`usage_user_rollup_dirty_days` 只追加（`id` 主键、`bucket_date` 非唯一索引）登记发布后原始日志变化的日期。`usage_logs` 触发器经 `mark_user_usage_rollup_dirty_day` 登记：INSERT 语句级只登记早于 `(clock_timestamp()+10min)` 北京日期的数据，DELETE/UPDATE 行级登记新旧日期，语句级 UPDATE 覆盖跨分区移动，TRUNCATE 重置汇总，按月 DROP 分区由 Go 侧补登整月。每个事务每天插入一行自己的标记（事务级 `set_config` 去重），不加锁、跨日事务不死锁；作业认领只删已提交标记，未提交写入方的标记提交后仍在，该天再次重建。初始化不清空标记。当天普通写入不写标记。汇总严格镜像原始日志（保留期清理后同样不可查）；组织/部门/平台仍在查询时按当前值计算。
- 费用改为全程 numeric 求和后输出：与改造前逐行 double 求和相比，个别值的 6 位小数舍入可能变化（生产本月样本 1,343 组中 2 组），新值为精确值。
- 外站日汇总（migration 266，设计 `docs/features/multi-node-usage-sync-design-cn.md`）：`external_usage_user_daily_rollups` 主键 `(site_id, bucket_date, user_email, platform)`，存请求数、四类 Token、`DECIMAL(24,10)` 费用；`user_email` 是外站导出时已规范化的 `LOWER(BTRIM(email))`，`platform` 由外站按同一平台表达式预先算好。跨站身份键只有邮箱（公司邮箱一人一个），没有跨站用户 ID 映射；邮箱对不上本站启用用户的行不计入报表、不报错，由同步脚本告警。`external_usage_sync_runs` 每次同步一行（窗口、状态、行数与合计、错误摘要、未匹配邮箱数），成功记录的最大 `window_end` 即该站水位。口径固定 T+1：报表上界所在自然日不含外站用量。两张表只由 `tools/multi-site-sync/sync_external_usage.py` 写入，应用进程只读。

User x platform quota:

- 读取路径使用 billing cache 和 sentinel entry 缓存无 limit 场景; sentinel TTL 由 `billing.user_platform_quota_sentinel_ttl_seconds` 控制, 默认短于正常 quota cache TTL。
- 写入路径可启用 `UserPlatformQuotaUsageFlusher`, 将 user x platform quota usage 聚合后批量刷入数据库; 配置在 `database.user_platform_quota_flusher_enabled`, `database.user_platform_quota_flush_interval_ms`, `database.user_platform_quota_flush_batch_size`。
- 多实例部署时 quota flusher 属于后台写任务, 必须结合 leader lock 或等价单主约束, 避免重复刷写。

失败请求与删除审计:

- `OpsErrorLog` 可向用户侧和管理侧展示失败请求, 用户侧视图必须走脱敏 DTO 和可见性开关。
- 删除用户/API Key 后仍需要支持错误日志归因和审计查询; 相关 migration 包含 deleted API key audit、ops error log api key prefix、user time index 等。
- 图片生成计费包含 image token/metadata 路径; 修改图片用量展示或计费时同时检查 `imageUsage` 前端工具、usage log 写入和 rate-limit cooldown/failover 逻辑。
- OpenAI 图片请求写 usage 时, 若渠道 token 模式没有任何有效 token/image token 定价并触发缺价兜底, 仍写入零费用但 `billing_mode=image`, 避免 Token Analysis 和用量筛选把图片请求误归为 token 计费。

## 账号复制与凭据所有权

- `POST /api/v1/admin/accounts/:id/duplicate` 只接受 API Key、upstream、Bedrock 和 service account 等自持静态凭据类型；OAuth/cookie 等旋转凭据及 Spark/其他 credential shadow 必须拒绝，shadow 应从母账号重新创建。
- 副本深拷贝静态 credentials、业务配置、proxy 和有序 account-group priority；若源账号处于 proxy fallback，复制配置 origin 而不是暂态 fallback 目标。账号与 group 关系通过 `AccountDuplicateRepository.CreateWithAccountGroups` 在同一事务创建，并写 scheduler outbox。
- 副本名称追加 ` (Copy)`、`schedulable=false`，需要管理员检查后再启用。外部同步 identity、配额窗口、provider probe、quota snapshot、调度暂态和旧 duplicate operation id 不得继承。
- 幂等 identity 由 admin actor scope、源账号 ID 和 `Idempotency-Key` 派生后存入副本 `extra.duplicate_operation_id`; coordinator 不确定响应是否持久化时只做只读恢复，不重复创建副本。

## 模型与平台

网关支持多平台调度, 常见 platform 包括 Claude/Anthropic, OpenAI, Gemini, Antigravity, Grok/xAI。Group 的 platform 决定部分路由行为和协议兼容分流。

- `PlatformGrok = "grok"` 已加入后端 domain/service 常量和前端 `GroupPlatform` / `AccountPlatform`; user x platform quota 的允许平台和数据库 CHECK 约束都包含 `grok`。新增 quota 维度时要同步 Ent schema validate、service `AllowedQuotaPlatforms`、SQL CHECK 约束、前端 Settings/UserPlatformQuota UI。
- Grok OAuth 账号的 quota 由 xAI 响应头快照和本地 usage 聚合共同展示: `grok_request_quota`, `grok_token_quota`, `grok_retry_after_seconds`, `grok_entitlement_status`, `grok_local_usage` 等字段属于账号 usage DTO 扩展。
- OpenAI Spark 影子账号是 OpenAI 账号的 `quota_dimension=spark` 子账号, 凭据透传母账号, 调度/分组/并发可独立配置, 但导出备份会排除 shadow 并返回 `skipped_shadows`。spark 请求按 `gpt-5.3-codex-spark` 模型路由, 计价固定映射到 `gpt-5.1-codex`。

模型映射和白名单相关改动要检查:

- group 默认映射。
- account 可用模型和 whitelist。
- channel pricing 和 model default pricing。
- OpenAI/Codex responses, chat completions, embeddings, images 路径。
- Gemini v1beta 路径。

## 代理有效期与失败回退

数据模型(migration `149_proxy_expiry_fallback.sql`, 自上游 v0.1.135):

- `proxies` 新增 `expires_at`(有效期)、`fallback_mode`(`none` / `proxy` / `direct`)、`backup_proxy_id`(自引用备用代理, `ON DELETE SET NULL`)、`expiry_warn_days`(默认 7, 临期提醒天数)。
- `accounts` 新增 `proxy_fallback_origin_id`, 记录手动回切来源。
- 后台逻辑见 `backend.md` 的"代理有效期与失败回退"。

> 备用代理约束（2026-11-04 核对源码）：0.1.135 合并时 `backup_proxy` edge 只有 `.Unique()`、生成的 Ent schema 把 `backup_proxy_id` 标成唯一列，与 migration 149 的普通外键 + 非唯一索引不一致；上游 `e835f7981`（随 0.2.4 合入）已补反向边 `primary_proxies`，现在 `proxy_backup_proxy_id` 为非唯一索引，多个代理可共用同一备用代理，与回退链逻辑一致。修改该 edge 或新增相关 migration 时仍需保持 Ent 与 SQL 一致。历史见 `docs/upstream-sync/2026-06-09-v0.1.135/review.md`。

## 相关页面

- [[README]]
- [[backend]]
- [[frontend]]
- [[ops]]
- [[data-and-domain]]
- [[security-and-reliability]]
- [[ai-workflow]]
