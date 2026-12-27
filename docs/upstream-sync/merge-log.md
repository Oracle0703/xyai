# sub2api -merage-list

本文件用于记录本项目与远程仓库 `Wei-Shaw/sub2api` 的合并历史。

维护规则:

- 每次合并远程仓库 `https://github.com/Wei-Shaw/sub2api.git` 后, 必须在本文件追加一条记录。
- 只能追加新记录, 不可以直接覆盖或删除已有记录。
- 记录应包含合并分支、上游提交、合并提交、冲突文件、处理方式和验证结果。

## 2026-05-26

| Item | Value |
|---|---|
| Integration branch | `codex/upstream-sync` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `upstream/main` |
| Base before merge | `4dfcbf79` |
| Upstream head merged | `9ef14487` |
| Merge commit | `0a7baaf9` |
| Files changed | 166 |
| Conflict files | `backend/cmd/server/wire_gen.go`, `frontend/src/views/admin/UsersView.vue` |

### Summary

Merged Wei-Shaw/sub2api updates through `v0.1.131` into the dedicated integration branch.

Major upstream changes included:

| Area | Notes |
|---|---|
| User platform quota | Added user x platform quota schema, repository, service, admin APIs, settings defaults, frontend modal/cell, and tests. |
| Gateway / upstream handling | Included upstream HTTP profile changes, response failed SSE handling, and OpenAI/WS continuation fixes. |
| Content moderation | Added configurable content moderation risk threshold support. |
| Docs / assets | Updated README files and partner logos. |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/cmd/server/wire_gen.go` | Kept local user concurrency preset wiring and also used upstream `admin.NewUserHandler(adminService, concurrencyService, serviceUserPlatformQuotaRepository, billingCache)` signature. |
| `frontend/src/views/admin/UsersView.vue` | Kept local `showConcurrencyPresetsModal` state and added upstream `showPlatformQuotaModal` state so both user concurrency presets and platform quota modal remain available. |

### Verification

| Command | Result |
|---|---|
| `go test ./cmd/server -run Wire` | Passed |
| `pnpm --dir frontend test:run src/views/admin/__tests__/UsersView.spec.ts src/components/admin/user/__tests__/UserPlatformQuotaModal.spec.ts src/components/admin/user/__tests__/UserConcurrencyPresetsDialog.spec.ts` | Passed, 16 tests |

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 0a7baaf9
git show --cc 0a7baaf9 -- backend/cmd/server/wire_gen.go frontend/src/views/admin/UsersView.vue
git diff --stat 4dfcbf79..0a7baaf9
git diff --name-only 4dfcbf79..0a7baaf9
git diff 4dfcbf79..0a7baaf9 -- backend/cmd/server/wire_gen.go frontend/src/views/admin/UsersView.vue
```

## 2026-05-29

| Item | Value |
|---|---|
| Integration branch | `codex/upstream-sync` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `upstream/main` |
| Base before merge | `b3ff58955c7e` |
| Merge base | `9ef144874adc` |
| Upstream head merged | `7321e4dea807` |
| Merge commit | `1687bd6a6b75` |
| Conflict files | `backend/internal/handler/endpoint.go`, `backend/internal/handler/gateway_handler.go`, `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/pkg/apicompat/chatcompletions_responses_test.go`, `backend/internal/server/routes/gateway.go`, `backend/internal/service/openai_gateway_chat_completions.go`, `frontend/src/components/account/CreateAccountModal.vue`, `frontend/src/components/keys/UseKeyModal.vue` |

### Summary

Merged Wei-Shaw/sub2api updates through upstream `v0.1.133`.

Major upstream changes included:

| Area | Notes |
|---|---|
| OpenAI gateway | Added embeddings gateway support, endpoint capability gating, usage context preservation, WS usage fixes, and Codex/Claude Code client allowlist support. |
| Gateway compatibility | Added count_tokens filtering, Anthropic/Responses token detail passthrough, context_management sanitization, and model-not-found cooldown behavior. |
| Account and ops | Added account created-at list field, configurable pool retry status codes, quota threshold auto-pause, ops business-limit classification, and already-up-to-date update handling. |
| Groups and pricing | Added group custom `/v1/models` list config and updated model pricing metadata. |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/internal/handler/endpoint.go` | Combined local alias normalization for `/chat/completions`, `/responses`, and `/backend-api/codex/responses` with upstream `/v1/embeddings` normalization. |
| `backend/internal/server/routes/gateway.go` | Kept local request archive/intercept middleware on image generation aliases and added upstream `/embeddings` OpenAI-only route. |
| `backend/internal/handler/gateway_handler.go`, `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/handler/concurrency_error_response.go` | Used upstream shared `concurrencyErrorResponse` helper, then preserved local `ConcurrencyCacheError` service-unavailable message and `server_error` classification. |
| `backend/internal/service/openai_gateway_chat_completions.go` | Combined upstream terminal `event.usage` handling with local detail/cache usage extraction from JSON for both `usage` and `response.usage`. |
| `backend/internal/pkg/apicompat/chatcompletions_responses_test.go` | Kept local Responses-to-Chat request conversion tests and upstream reasoning/token-detail passthrough tests. |
| `frontend/src/components/account/CreateAccountModal.vue` | Kept local OpenAI-compatible provider preset reset/application and upstream endpoint capability plus Claude Code allowlist fields. |
| `frontend/src/components/keys/UseKeyModal.vue` | Kept local `xunyou` Codex provider template and adopted upstream `model_reasoning_effort = "xhigh"`. |

### Verification

| Command | Result |
|---|---|
| `pnpm --dir frontend exec vue-tsc --noEmit` | Passed |
| `go test ./internal/handler -run "Test(ConcurrencyErrorResponse\|GatewayHandleConcurrencyError\|OpenAIHandleConcurrencyError\|OpenAIRecoverResponsesPanic\|OpenAIEnsureResponsesDependencies\|OpenAIResponses_MissingDependencies)"` | Passed |
| `go test ./internal/pkg/apicompat -run "TestResponsesToChatCompletions\|TestResponsesToChatCompletionsRequest\|TestResponsesEventToChatChunks"` | Passed |
| `go test ./internal/server/routes -run Test` | Passed |
| `go test ./internal/handler ./internal/pkg/apicompat ./internal/server/routes ./internal/service` | Failed before conflict follow-up; exposed concurrency cache error classification mismatch, then fixed and covered with focused tests. |

## 2026-06-07

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0706_合并1.134版本` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `upstream/main` |
| Base before merge | `dff279f267eb` |
| Merge base | `7321e4dea807` |
| Upstream head merged | `635ad81cdcad` |
| Upstream version | `0.1.134` |
| Merge commit | `8d34a467` |
| Conflict files | `backend/cmd/server/wire.go`, `backend/cmd/server/wire_gen.go`, `backend/cmd/server/wire_gen_test.go`, `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`, `backend/internal/service/openai_gateway_service.go`, `frontend/src/components/account/CreateAccountModal.vue` |

### Summary

Merged Wei-Shaw/sub2api updates through upstream `v0.1.134`.

Major upstream changes included:

| Area | Notes |
|---|---|
| OpenAI / Codex gateway | Added a redesigned Responses <-> Chat Completions bridge, stricter stream lifecycle validation, Responses sticky account binding, OpenAI WS HTTP bridge for large initial payloads, and Codex / Claude Code behavior alignment. |
| Gateway reliability | Added multi-instance background-job leader lock, scheduler sticky escape, stream field validation, upstream `response.failed` passthrough, missing terminal event failover, image rate-limit cooldown failover, and real image upstream error passthrough. |
| Usage, ops, and audit | Added failed request recording and user/admin error views, TTFT sample weighting, deleted API key audit lookup, deleted user lookup support, and usage search/cache improvements. |
| Billing and quota | Added image token billing, user x platform quota flusher, shorter quota sentinel TTL, and quota window normalization fixes. |
| Security and auth | Added Linux DO pending-flow fixes, admin moderation auto-ban exemption, API key name XSS escaping, and unauthorized key lookup 404 behavior to reduce key-oracle leakage. |
| Build and docs | Bumped Go patch version to `1.26.4`, updated CI/deploy Docker images, README files, and partner assets. |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/cmd/server/wire.go` | Kept local `promptMetrics *promptmetrics.Extension` cleanup and added upstream `quotaFlusher *service.UserPlatformQuotaUsageFlusher` cleanup. |
| `backend/cmd/server/wire_gen.go` | Regenerated with `go generate ./cmd/server` after resolving provider and cleanup signatures. |
| `backend/cmd/server/wire_gen_test.go` | Updated `provideCleanup` tests to pass both `nil // promptMetrics` and `nil // quotaFlusher`. |
| `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go` | Adopted upstream stream lifecycle bridge and removed duplicate request conversion helpers already kept in `responses_to_chatcompletions_request.go`. |
| `backend/internal/pkg/apicompat/responses_to_chatcompletions_request.go` | Kept local `ResponsesToChatCompletionsRequestWithOptions`, but routed it through the upstream `responsesInputToChatMessages` pipeline and `responsesToolsToChatTools`. |
| `backend/internal/pkg/apicompat/types.go` | Removed duplicate old `ResponsesStreamEvent.MarshalJSON` / stream item definitions and used upstream `responses_stream_event_wire.go`. |
| `backend/internal/service/openai_gateway_service.go` | Kept local OpenAI official endpoint `thinking` filtering, changed it to patch request-view bodies, and only materialized maps with `ensureReqBody()` when needed to avoid nil map writes. |
| `frontend/src/components/account/CreateAccountModal.vue` | Kept local `openAICompatibleProvider` preset behavior and added upstream `syncPreviewCredentials` flow. |
| `backend/internal/service/openai_gateway_responses_compat_test.go` | Updated local fallback stream test to assert dynamic Responses item IDs are consistent across SSE events instead of the old hard-coded `item_msg_0` contract. |

### Verification

| Command | Result |
|---|---|
| `go generate ./cmd/server` | Passed |
| `pnpm --dir frontend run typecheck` | Passed |
| `go test ./cmd/server -run Wire` | Passed |
| `go test ./internal/pkg/apicompat -run "TestResponsesToChatCompletions\|TestResponsesToChatCompletionsRequest\|TestChatCompletionsToResponses\|Test.*ResponsesStream"` | Passed |
| `go test ./internal/service -run "TestOpenAIGatewayService_Forward_FailoverReparsesCachedBodyForNextAccount\|TestGetOpenAIRequestBodyMap_IgnoresLegacyContextCache"` | Passed |
| `go test ./internal/service -run TestOpenAIGatewayService_ResponsesStreamFallsBackToRawChatCompletionsForOpenAICompatibleAPIKey -v` | Passed after updating the local test assertion to the new dynamic item-id stream contract |
| `go test ./internal/service -run "Test(OpenAI\|Responses\|ChatCompletions\|Codex\|GetOpenAIRequestBodyMap\|Sanitize\|Gateway\|UserConcurrencyPreset).*"` | Passed |

### Useful Diff Commands

```bash
git show --stat --summary --find-renames <merge-commit>
git show --cc <merge-commit> -- backend/cmd/server/wire.go backend/cmd/server/wire_gen.go backend/cmd/server/wire_gen_test.go backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go backend/internal/service/openai_gateway_service.go frontend/src/components/account/CreateAccountModal.vue
git diff --stat dff279f267eb..<merge-commit>
git diff --name-only dff279f267eb..<merge-commit>
```

### Post-merge Review (2026-06-07)

合并提交 `8d34a467` 完成后做了一次完整三方审查(merge-base 三分类 + `git merge-tree` 自动合并树对比 + 全量测试)。

发现并修复的遗漏:

| Item | Value |
|---|---|
| 问题 | 上游为 `service.UserRepository` 接口新增 `GetByIDIncludeDeleted` 方法后, `backend/internal/handler/admin/user_concurrency_preset_handler_test.go` 中的 `handlerPresetUserRepoStub` 未补该方法, 导致 `go test ./internal/handler/admin/` 编译失败(合并时只修了 service 侧同类 stub, 验证命令未覆盖该包) |
| 修复 | 为 `handlerPresetUserRepoStub` 补 `GetByIDIncludeDeleted`, 委托 `GetByID`, 与 service 侧 `userConcurrencyPresetUserRepoStub` 的修法一致 |
| 修复提交 | 见本备注所在提交 |

已确认无问题的事项:

- 6 个冲突文件的解决方案均同时保留本地与上游修改(wire 注入链/cleanup 顺序、apicompat 桥接取舍、thinking 过滤全路径、前端双边功能)。
- 35 个双边修改的自动合并文件语义正确(设置项前后端贯通、路由/配置/i18n 无缺漏)。
- 合并期间的额外编辑均为必要适配(上游接口/签名变更引起的本地测试调整、llm-wiki 文档同步)。

遗留小瑕疵(不影响正确性, 可后续清理):

- `backend/internal/pkg/apicompat/responses_to_chatcompletions_request.go` 中旧的 `convertResponsesToolsToChat` / `convertResponsesInputToChatMessages` 已无调用方, 为死代码。
- 上游 `responsesToolsToChatTools` 较本地旧实现少 `strings.TrimSpace` 防御, 边界场景极低风险。

补充验证:

| Command | Result |
|---|---|
| `go build ./...` | Passed |
| `go test ./...`(全量) | Passed(修复 stub 后; 首轮 6 个包因 Windows 文件锁误报, `-p 1` 串行重跑全部通过) |
| `pnpm --dir frontend run typecheck` | Passed |

经验教训: 合并后应执行全量 `go test ./...` 验证, 而非仅运行冲突相关包, 否则接口扩展引起的测试桩编译错误会漏检。

## 2026-06-09

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0609_合并1.135版本` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch/tag | `v0.1.135` |
| Base before merge | `125296de` |
| Merge base | `635ad81c` |
| Upstream head merged | `8c782bcc` |
| Upstream version | `0.1.135` |
| Merge commit | `d187587c` |
| Files changed | 96 |
| Conflict files | `backend/cmd/server/wire.go`, `backend/cmd/server/wire_gen.go`, `backend/cmd/server/wire_gen_test.go`, `backend/internal/service/wire.go` |

### Summary

Merged Wei-Shaw/sub2api updates through upstream `v0.1.135`(基于 `v0.1.134` 的 26 个增量提交)。

Major upstream changes included:

| Area | Notes |
|---|---|
| 代理有效期与失败回退 | 新增 `ProxyExpiryService`(`ProvideProxyExpiryService`, 每分钟 `SweepExpiredProxies`)、`ResolveProxyFallbackTarget` / `RevertProxyFallback`; `proxies` 新增 `expires_at` / `fallback_mode` / `backup_proxy_id` / `expiry_warn_days`, `accounts` 新增 `proxy_fallback_origin_id`(手动回切来源); 前端 `ProxiesView.vue` 有效期/回退模式 UI 与 `AccountsView.vue` 回切入口。 |
| OpenAI transport failover | 新增 `handleOpenAIUpstreamTransportError`(`openai_upstream_transport_error.go`); `/responses` 传输层错误转 failover, 持久网络/代理故障临时摘除账号。 |
| API Key exclusive group | `APIKeyAuth` 在用户不再被授权独占分组时拒绝访问并补 middleware 单测。 |
| usage cache token split | `UsageLogStats` 与聚合拆分 `cache_creation_tokens` / `cache_read_tokens`, 前端 i18n 增加缓存创建/命中/命中率文案。 |
| ops 告警 | 新增 `account_temp_unscheduled_count` 告警指标(`OpsAlertRulesCard.vue` + evaluator)。 |
| 其它修复 | 5h reset stale 同步 `SessionWindowEnd`; 非流式响应强制 `application/json`; 切组后剥离失配 `previous_response_id`; `Select.vue` 下拉高度修复; 新增 `skills/sub2api-admin` 管理 skill。 |

### Conflict Resolution Notes

四个冲突文件均为本地与上游各自新增独立 provider 而相邻冲突, 一律**双边保留**(本地 `TokenAnalysisService` + 上游 `ProxyExpiryService`):

| File | Resolution |
|---|---|
| `backend/internal/service/wire.go` | 同时保留 `ProvideTokenAnalysisService`(启动自动索引)与 `ProvideProxyExpiryService`(启动代理过期服务), ProviderSet 两者均注册。 |
| `backend/cmd/server/wire.go` | `provideCleanup` 参数与 cleanup steps 同时包含 `tokenAnalysis` / `TokenAnalysisAutoIndex` 与 `proxyExpiry` / `ProxyExpiryService`。 |
| `backend/cmd/server/wire_gen.go` | 解决源 `wire.go` 后用 `go run -mod=mod github.com/google/wire/cmd/wire ./cmd/server` 重新生成(`go generate ./cmd/server` 的 `main.go` 指令缺 `-mod=mod`, 会因 `google/subcommands` 缺 go.sum 条目失败)。 |
| `backend/cmd/server/wire_gen_test.go` | `provideCleanup` 最小依赖测试同时构造 `tokenAnalysisSvc` 与 `proxyExpirySvc` 并按签名顺序传入。 |

ent schema(`proxy.go` / `account.go`)、生成的 ent 代码、i18n 文案均自动合并成功; 按 llm-wiki 规则另跑 `go generate ./ent` 重新生成 ent(输出与自动合并一致)。`-mod=mod` 对 `go.sum` 引入的 wire/entc CLI 工具传递依赖已还原, 保持合并聚焦。

### Verification

| Command | Result |
|---|---|
| `go build ./...` | Passed |
| `go generate ./ent` / wire 重生成 | Passed |
| `go test ./cmd/server -run Wire` | Passed |
| `go test -tags=unit ./...` | Passed(`internal/pkg/ip` 首轮 Windows `.test.exe` 文件锁误报, 单独重跑通过) |
| `go test -tags=integration ./...` | 编译通过; 运行期无 Docker, testcontainers 优雅跳过(`CI` 未设置) |
| `pnpm --dir frontend run typecheck` | Passed |
| `pnpm --dir frontend exec vitest run` | 733 passed / 4 failed; 4 个失败为 `UsageTable.spec.ts` / `UsageView.spec.ts` 图片用量行用例, 经合并前 main(`125296de`)对比验证为**预存问题, 非本次合并引入** |

### Known Risks / 待办

- **`proxies.backup_proxy_id` 唯一约束不一致(上游 v0.1.135 自带, 非本次合并引入)**: `backend/ent/schema/proxy.go` 的 `backup_proxy` edge 用 `.Unique()`(无反向 `.From()` 边), 生成的 `ent/migrate/schema.go:1111` 把列标记为 `Unique: true`; 但 SQL migration `149_proxy_expiry_fallback.sql` 是普通外键 + 普通索引(非唯一)。本项目**不使用 Ent auto-migrate**(建表仅走 SQL migration), 真实库/集成测试拿到的是非唯一列, 多个代理可共用同一备用代理、回退链 `ResolveProxyFallbackTarget` 正常, 故**当前运行无影响**。按团队决定**仅记录不改代码**, 后续可向上游反馈。详见 `docs/features/sub2api-v0.1.135-merge-review-cn.md` P2。
- 前端 4 个图片用量用例为 main 预存红(`billing_mode=null` 历史行未走 `image_count`/模型名兜底, 被显示成 "Token"), 与本次合并无关, 团队决定暂不修复。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames d187587c
git show --cc d187587c -- backend/cmd/server/wire.go backend/cmd/server/wire_gen.go backend/cmd/server/wire_gen_test.go backend/internal/service/wire.go
git diff --stat 635ad81c..8c782bcc
git diff --name-only 635ad81c..8c782bcc
```

## 2026-06-10

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0609_合并1.135版本` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `e30ccd8d` |
| Upstream head merged | `c32e29ba` |
| Merge commit | `97266dbd` |
| Files changed | 56 |
| Conflict files | `README_CN.md`, `backend/internal/handler/gateway_handler_error_fallback_test.go`, `backend/internal/service/openai_gateway_chat_completions_test.go` |

### Summary

Merged Wei-Shaw/sub2api `main` into the current integration branch after the previous `v0.1.135` merge.

Major upstream changes included:

| Area | Notes |
|---|---|
| Admin users filter | `GET /api/v1/admin/users` adds `api_key_group_id` to filter users by the exact group bound to their non-soft-deleted API keys; frontend `/admin/users` adds an API Key group filter, including disabled groups for investigation. |
| Account group scheduler indexes | Added `backend/migrations/150_account_group_scheduler_indexes_notx.sql` with concurrent indexes on `account_groups` for group/account priority scheduler lookups. |
| Gateway error writes | Added `MarkResponseCommitted` coverage and `gatewayForwardErrorAlreadyCommunicated` handling to prevent non-stream upstream JSON error passthrough from being polluted by an extra fallback SSE error frame. |
| OpenAI compatibility | Chat Completions -> Responses API key path now propagates `prompt_cache_key` into the Responses body and derives stable session headers from API key/cache key context. |
| Bedrock compatibility | `ApplyBedrockCCCompat` centralizes body cleanup and `anthropic-beta` filtering while preserving supported Bedrock beta tokens such as `context-management-2025-06-27`. |
| Idempotency | Stored idempotency responses now truncate on UTF-8-safe boundaries. |
| Misc | Added `claude-fable-5`, sponsor/README updates, Bedrock CC reload fix, gateway debug log loop optimization, and precomputed model body replacement fix. |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `README_CN.md` | Upstream deleted the Chinese README while this branch still keeps and modifies it; preserved the local branch version to avoid dropping project-local documentation. |
| `backend/internal/handler/gateway_handler_error_fallback_test.go` | Both sides added adjacent regression tests. Kept the local `ConcurrencyCacheError` -> 503 test and the upstream `gatewayForwardErrorAlreadyCommunicated` double-write prevention tests. |
| `backend/internal/service/openai_gateway_chat_completions_test.go` | Both sides added adjacent regression tests. Kept local large request compaction tests and appended upstream `prompt_cache_key` propagation coverage as a separate test. |

### Verification

| Command | Result |
|---|---|
| `go test -p 1 ./internal/handler ./internal/service -count=1` with repo-local `GOCACHE/GOTMPDIR` | Passed before merge commit after conflict resolution. The first attempt without local `GOCACHE` failed with Windows `go-build` access denied cache lock. |
| `go test -p 1 ./internal/handler -run 'TestGateway(HandleConcurrencyError|ForwardErrorAlreadyCommunicated|EnsureForwardErrorResponse)' -count=1` with repo-local `GOCACHE/GOTMPDIR` | Passed. |
| `go test -p 1 ./internal/service -run 'TestForwardAsChatCompletions(CompactsLargeToolOutputForEnabledAPIKey|WarnModeDoesNotMutateLargeRequest|CompactionUsesAPIKeyFromContext|_APIKeyPropagatesPromptCacheKeyInResponsesBody)' -count=1` with repo-local `GOCACHE/GOTMPDIR` | Passed. |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed. Direct PowerShell `pnpm` was blocked by local execution policy, so `cmd.exe /c` was used. |
| `go test -p 1 ./internal/handler ./internal/service -count=1` after wiki update | Timed out in this Codex tool run before emitting a code failure; narrower final regression runs above passed. |

### Wiki Updates

Updated `llm-wiki/wiki/backend.md`, `frontend.md`, `data-and-domain.md`, and `security-and-reliability.md` for the stable knowledge introduced by this upstream merge: API key group filtering, scheduler indexes, UTF-8-safe idempotency truncation, OpenAI prompt cache key propagation, gateway double-write prevention, and Bedrock CC compatibility filtering.

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 97266dbd
git show --cc 97266dbd -- README_CN.md backend/internal/handler/gateway_handler_error_fallback_test.go backend/internal/service/openai_gateway_chat_completions_test.go
git diff --stat e30ccd8d..97266dbd
git log --oneline e30ccd8d..c32e29ba
```

## 2026-06-17

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0617_合并上游1.137版本` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` (tag `v0.1.137`) |
| Base before merge | `dd1700fc` |
| Upstream head merged | `4a5665da` |
| Merge commit | `0e86a67c` |
| Upstream commits | 80 |
| Files changed | 176 (`+11023 / -661`) |
| Conflict files | `backend/internal/service/domain_constants.go`, `backend/internal/service/openai_gateway_responses_chat_fallback.go`, `backend/internal/service/openai_gateway_chat_completions_test.go` |

### Summary

将 Wei-Shaw/sub2api `main`（`v0.1.137`，本地上次合并基线 `dd1700fc` 之后的 80 个上游提交）合入专用集成分支。VERSION `0.1.136 -> 0.1.137`。

主要上游内容:

| Area | Notes |
|---|---|
| cyber 内容审计 | 新增 `openai_cyber_policy.go` / `openai_cyber_session_block.go`：cyber 策略命中后可按会话级自动屏蔽（默认关，`cyber_session_block_enabled` / `cyber_session_block_ttl_seconds` 两个设置键，默认 TTL 3600s）；usage 请求类型新增 `cyber` 维度（前端 badge/label/export）。 |
| thinking 协议过滤 | 新增 `thinking_protocol.go`：按 Anthropic-compatible 上游协议对 thinking-block 做协议感知过滤；区分 `mappedModel` 与 `originalModel`；MiniMax M 系列 `thinking.type=enabled` 改写为 adaptive。 |
| 国产 LLM 计费/推理 | GLM / Kimi / MiniMax / DeepSeek V4 Pro·Flash / doubao-embedding-vision / kimi-for-coding 兜底定价；`thinking-enabled` 自动填充 `reasoning_effort` 默认值；DeepSeek `reasoning_effort` `max` 归一化为 `xhigh`。 |
| OpenAI 配额/探测 | 新增 `openai_quota_service.go`：查询并重置 OpenAI 账号 rate-limit credits；`/responses` 能力探测增加工具调用校验。 |
| 调度 outbox | scheduler outbox dedup 修复（claim 时释放、非法 dedup index 恢复、snapshot coalesce、消费后清理 + 10s grace）；迁移重排 151/152 -> 152/153。 |
| 账号/监控 | `accounts` autopause/expiry 部分索引（`151_account_autopause_expiry_index_notx.sql`）；渠道监控正负随机抖动 `jitter_seconds`（Ent schema + `151_channel_monitor_jitter.sql`）；账号列表展示 account id；refresh candidates SQL 修复（不再排除健康账号）。 |
| 网关健壮性 | Anthropic 429 窗口重置；上游 zstd 响应解压；非 JSON 200 响应 failover；SSE `event:error` body 保留以反映真实上游错误；haiku 探测流式拦截；OpenAI images server error failover。 |
| 安全/认证 | sub2api 注入修复；ACL 拒绝信息包含 client IP；OAuth 注册应用优惠码；antigravity system-role message 处理；OpenAI cyber policy passthrough。 |
| 杂项 | `form-data` 升级到 `>=4.0.6`（pnpm override）；token refresh 重试退避降幅；用户等待队列计数移出热路径；Dockerfile 复制 docs/legal。 |

### Conflict Resolution Notes

三处冲突均为语义融合，未做无脑 ours/theirs，全部保留本地能力并吸收上游新增逻辑:

| File | Resolution |
|---|---|
| `backend/internal/service/domain_constants.go` | 设置键常量块的加性冲突：保留本地 `SettingKeyRequestInterceptRules`（本地请求拦截能力）+ 吸收上游 `SettingKeyCyberSessionBlockEnabled` / `SettingKeyCyberSessionBlockTTLSeconds`，二者并存。 |
| `backend/internal/service/openai_gateway_responses_chat_fallback.go` | 语义冲突：本地已将 `billingModel` / `upstreamModel` 计算上移到转换调用之前（因 `ResponsesToChatCompletionsRequestWithOptions` 需要 `upstreamModel`）。上游在原位置重复声明这两个变量并新增 `ApplyThinkingEnabledFallback` 调用。解决方式：保留本地上移声明，去掉上游重复 `:=` 声明，仅吸收上游 `reasoningEffort = ApplyThinkingEnabledFallback(reasoningEffort, body, billingModel)` 一行（复用已算出的 `billingModel`）。 |
| `backend/internal/service/openai_gateway_chat_completions_test.go` | 测试辅助/用例的加性冲突：保留本地 `largeOpenAIChatCompletionsBody` / `openAIChatCompletionsOAuthTestAccount`（被本文件多处大请求与 OAuth 用例引用）+ 吸收上游新增 `TestBuildChatStreamErrorSSE`，并补齐 HEAD 函数自身的闭合花括号，三者并存。`gjson` import 与 `buildChatStreamErrorSSE` 实现均已存在。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| token 分析（索引/API/前端页面/邮箱搜索/项目归因） | 未被覆盖，保留。 |
| request archive / intercept 管理（含 `request_intercept_rules` 设置键） | 保留，冲突中显式保住。 |
| 生图工具 `/image-gen`、图片生成网关 | 未受影响。 |
| 用户并发方案（migration/repo/service/admin API/runner） | 未受影响。 |
| Redis 7+ 要求、并发错误分类 | 未引入 Redis 3 workaround。 |
| OpenAI Responses/Chat 兼容、大请求 role=tool 压缩、空响应兜底 | 保留；fallback 文件冲突中保住本地 model 上移逻辑。 |

### Verification

`GOCACHE` 指向仓库内 `backend/.gocache`（已被 `.gitignore` 忽略），`GOTMPDIR` 指向仓库外 `e:\tmp`，规避 Windows `.test.exe` 文件锁。

| Command | Result |
|---|---|
| `go build ./internal/service/...` | Passed |
| `go vet -tags=unit ./internal/service/`（含测试编译） | Passed |
| `go test -tags=unit -p 1 -count=1 ./internal/service/` | Passed (88.8s) |
| `go test -tags=unit -p 1 -count=1 ./internal/pkg/apicompat/` | Passed |
| `go test -tags=unit -p 1 -count=1 ./cmd/server ./internal/handler ./internal/handler/admin` | Passed |
| `pnpm --dir frontend run typecheck`（`vue-tsc --noEmit`） | Passed |
| `pnpm --dir frontend run test:run`（vitest） | 750 passed / 4 failed（124 files，2 failed） |

### Known Risks / 待办

- **前端 4 个图片用量 tooltip 用例为 main 预存红，非本次合并引入**: 失败用例为 `src/views/user/__tests__/UsageView.spec.ts`（image billing metadata tooltip）与 `src/components/admin/usage/__tests__/UsageTable.spec.ts`（historical image rows without 2K fallback），断言 `Image count` / `Billing size` / `Per-image price` 等文案。本次合并对 `UsageTable.vue` / `UsageView.vue` / `usageRequestType.ts` 的改动**仅为加性 `cyber` 请求类型 label/badge/validity-set**，与图片计费 tooltip 渲染正交；两个失败 spec 文件本次合并未改动。与既有记录 `known-red-image-usage-vitest` 一致，团队决定暂不修复。
- **`backend/migrations/` 出现两个 `151_` 前缀**（`151_account_autopause_expiry_index_notx.sql` 与 `151_channel_monitor_jitter.sql`）: 均来自上游（本地合并前仅到 `150`），是上游各自分支独立编号所致。迁移 runner（`backend/internal/repository/migrations_runner.go`）按**完整文件名** `sort.Strings` 排序并以 `WHERE filename = $1` 去重，不依赖数字前缀唯一，故两文件独立执行、互不覆盖，**当前运行无影响**；仅记录，待后续上游或本地决定是否重排。
- **`proxies.backup_proxy_id` 唯一约束不一致**: 上游 v0.1.135 自带的历史问题，详见 `docs/features/sub2api-v0.1.135-merge-review-cn.md` P2，本次合并未触及，状态不变。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 0e86a67c
git show --cc 0e86a67c -- backend/internal/service/domain_constants.go backend/internal/service/openai_gateway_responses_chat_fallback.go backend/internal/service/openai_gateway_chat_completions_test.go
git diff --stat dd1700fc..0e86a67c
git log --oneline dd1700fc..4a5665da
```

## 2026-06-22

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `5965ef7f` |
| Upstream head merged | `85a3b122` |
| Merge base | `4a5665da` |
| Merge commit | `5e115ac6` |
| Upstream commits | 38 |
| Files changed from merge base | 58 |
| Conflict files | `backend/internal/service/openai_gateway_chat_completions_raw_test.go` |

### Summary

将 Wei-Shaw/sub2api `main`（上游 `85a3b122`，本地上次上游基线 `4a5665da` 之后的 38 个提交）合入当前敏感词过滤分支。VERSION 更新到 `0.1.138`。

主要上游内容:

| Area | Notes |
|---|---|
| OpenAI / GLM 兼容 | `glm-*` OpenAI Chat Completions raw 路径把 `reasoning.effort` / `reasoning_effort` 归一化为 GLM 上游接受的 `high` / `max`。 |
| OpenAI images | `response.incomplete` 被显式识别; 非 content filter 类 incomplete 视为 502 可 failover。上游 completed 但无图时记录诊断摘要并优先同账号快速重试。 |
| Vertex Anthropic | service account 路径按 Vertex 支持范围过滤 `anthropic-beta`, 并以最终 beta 决定 body sanitize; BetaPolicy block 仍生效。 |
| OpenAI 调度 | 新增 `gateway.openai_ws.scheduler_score_weights.reset` 与 `gateway.scheduling.prefer_soonest_reset`, 支持 use-it-or-lose-it 优先使用最早重置窗口账号; 默认关闭。 |
| 认证安全 | OAuth/合成邮箱用户绑定真实邮箱时复用注册邮箱后缀白名单策略。 |
| 订阅/返利 | 订阅支付履约也会触发邀请返利; 通过 `SUBSCRIPTION_ASSIGNED` 与返利审计占位保证重试幂等。 |
| 前端 | 自定义页面标题随公开/管理员自定义菜单、站点名和语言切换重新解析; 管理端用量卡片展示 cache creation/read token 明细。 |
| 杂项 | sponsor 资源更新, CI Node/Go action 更新, promo 过期时间可清空, usage cache tooltip 修复, ccswitch 默认模型与 Claude Code CLI 检测更新。 |

### Conflict Resolution Notes

冲突只出现在测试文件, 但处理时仍按语义合并, 未整文件取一边:

| File | Resolution |
|---|---|
| `backend/internal/service/openai_gateway_chat_completions_raw_test.go` | 本分支新增 `TestForwardAsRawChatCompletions_StripsTopLevelThinkingAndKeepsReasoningEffort`, 用于锁定 Chat Completions raw 上游请求删除 top-level `thinking` 且保留 `reasoning_effort`; 上游新增 `TestForwardAsRawChatCompletions_NormalizesGLMReasoningEffortForUpstream`, 用于锁定 GLM `xhigh -> max` 归一化。两者是独立回归覆盖, 不互斥, 因此拆成两个独立测试函数全部保留。 |
| `backend/internal/service/prompt_risk_test.go` | 合并后 `internal/service` 包测试编译暴露本分支 helper `ptrInt64` 与上游既有 `payment_config_plans_validation_test.go` 中同名 helper 冲突。仅将本分支测试 helper 改名为 `promptRiskPtrInt64` 并更新三处调用, 不改变业务逻辑。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| prompt risk / 敏感词过滤实现与测试 | 保留; 仅测试 helper 为避免上游同名 helper 改名。 |
| content moderation 与 cyber policy 审计口径 | 保留; 本次合并未覆盖此前 `prompt_risk_%` 与 `cyber_policy` 的过滤/展示处理。 |
| token 分析、request archive/intercept、生图工具、用户并发方案等本地扩展 | 无冲突覆盖; 合并后仍在工作树中。 |
| 上游 v0.1.138 新增配置 | 已同步 `deploy/config.example.yaml`, `llm-wiki/wiki/ops.md` 与相关后端基线。 |

### Verification

| Command | Result |
|---|---|
| `rg -n "^(<<<<<<< .+|=======$|>>>>>>> .+)" backend frontend docs llm-wiki` | Passed, no conflict markers. |
| `git diff --check` | Passed. |
| `git diff --cached --check` | Passed before merge commit. |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |
| `go test -tags=unit -p 1 -count=1 ./internal/service -run 'TestForwardAsRawChatCompletions_(StripsTopLevelThinkingAndKeepsReasoningEffort|NormalizesGLMReasoningEffortForUpstream)|TestFilterBySoonestReset|TestExtractImagesUpstreamError|TestImagesOAuthNonStreaming_CompletedNoImageTriggersSameAccountRetry|TestEvaluatePromptRisk'` with repo-local `GOCACHE/GOTMPDIR` | Passed. First attempt with `GOTMPDIR=E:\tmp` failed before tests with `Access is denied`; rerun with `.gotmp-test` succeeded. |

### Wiki Updates

更新 `llm-wiki/wiki/backend.md`, `frontend.md`, `data-and-domain.md`, `ops.md`, `security-and-reliability.md`, 记录本次上游合并带来的稳定知识: GLM reasoning effort 归一化、OpenAI images incomplete/无图软失败、OpenAI 最早重置调度、邮箱绑定白名单、Vertex beta 过滤、订阅返利幂等、前端标题和缓存 token 明细。

### Known Risks / 待办

- Git 在合并提交后提示 loose objects 较多: `There are too many unreachable loose objects; run 'git prune' to remove them.` 这是仓库维护提示, 非本次代码冲突, 未主动执行 destructive/cleanup 操作。
- 全量 `go test ./...` 未执行; 本次选择冲突与上游新增服务逻辑的定向单测 + 前端 typecheck。若要发布, 建议在 CI 或干净环境跑完整后端/前端矩阵。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 5e115ac6
git show --cc 5e115ac6 -- backend/internal/service/openai_gateway_chat_completions_raw_test.go backend/internal/service/prompt_risk_test.go
git diff --stat 4a5665da..85a3b122
git log --oneline 4a5665da..85a3b122
```

## 2026-06-27

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `57dbdc9f2cfb` |
| Upstream head merged | `c275422251e72` |
| Merge base | `85a3b122545a` |
| Merge commit | `pending` |
| Upstream version | `0.1.139` |
| Upstream commits | 72 |
| Files changed from merge base | 236 (`+13272 / -1004`) |
| Conflict files | `README_CN.md`, `backend/cmd/server/wire_gen.go`, `backend/internal/server/routes/gateway.go`, `backend/internal/server/routes/gateway_test.go`, `backend/internal/service/openai_gateway_chat_completions.go`, `frontend/src/components/account/AccountUsageCell.vue`, `frontend/src/components/account/CreateAccountModal.vue`, `frontend/src/components/charts/GroupDistributionChart.vue`, `frontend/src/components/charts/ModelDistributionChart.vue`, `frontend/src/views/admin/DashboardView.vue`, `frontend/src/views/auth/EmailVerifyView.vue` |

### Summary

将 Wei-Shaw/sub2api `main`（上游 `c27542225`, 本地上次合并基线 `85a3b122` 之后的 72 个提交）合入当前敏感词过滤分支。VERSION 更新到 `0.1.139`。

主要上游内容:

| Area | Notes |
|---|---|
| Grok/xAI 订阅支持 | 新增 `PlatformGrok`, Grok OAuth 授权/刷新/账号创建、xAI Responses 转发、Grok token provider/refresher、xAI quota header 解析与管理端主动 probe。 |
| Codex 客户端限制加固 | `codex_cli_only` 增加全局黑/白名单、最低/最高 Codex 版本、engine fingerprint signals、全局/账号级 app-server 放行与检测测试。 |
| OpenAI 账号认证 | 新增 Codex personal access token(`at-*`)导入与 whoami 校验, PAT 账号清理 OAuth-only credential 字段。 |
| 网关可靠性 | 上游 `response.failed` verbose sanitize、OpenAI chat 传输错误 failover、模型不支持时返回 404 `model_not_found`、GLM/Codex tool args duplicate 修复、Responses passthrough duplicate function args 修复。 |
| 支付与计费 | 修复余额扣费持续透支、订阅订单充值倍率、订单币种符号、subscription validity unit 单复数、支付 provider supported_types 空数组展示。 |
| 管理端与前端 | 管理端用量 cache creation/read token 明细、Grok quota probe cell、Grok platform UI、Codex fingerprint settings、Dashboard/图表 `toFiniteNumber` 防 NaN。 |
| 文档与资产 | 更新 sponsors/README、sub2api-admin JWT fallback、GPT-5.5 Codex instructions。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `README_CN.md` | 以上游版本为骨架, 补回本分支官方域名提示、在线体验、PinCC/PackyCode/APIKEY.FUN/YLSCode/RunAPI 赞助商和 Windows 本机手动重启记录。 |
| `backend/cmd/server/wire_gen.go` | 解决 provider 注入后, 用 repo-local `GOCACHE`/`GOTMPDIR` 执行 `go run -mod=mod github.com/google/wire/cmd/wire ./cmd/server` 重新生成。 |
| `backend/internal/server/routes/gateway.go` | 保留本分支 `RequestArchive`/`RequestIntercept` 中间件, 同时吸收上游 Grok 路由限制; 根级 `/responses` 与 `/chat/completions` 继续带 archive/intercept, Grok 不支持路径返回 404。 |
| `backend/internal/server/routes/gateway_test.go` | 合并测试 helper 为 `withGatewayRoutesTestConfig` / `withGatewayRoutesTestPlatform`, 同时保留 archive/intercept 路由测试与 Grok route 测试。 |
| `backend/internal/service/openai_gateway_chat_completions.go` | 先基于原始 body 执行上游新增 `codex_cli_only` 检测, 再保留本分支默认 `reasoning_effort` 注入, 最后进入 Grok raw/APIKey raw 分流。 |
| `frontend/src/components/account/AccountUsageCell.vue` | `openAIUsageRefreshKey` 变化时采用上游 `requestAutoLoad()`, 同时保留本地用量展示逻辑。 |
| `frontend/src/components/account/CreateAccountModal.vue` | 同时保留本地 OpenAI-compatible provider presets、Antigravity project/warmup 逻辑与上游 Grok OAuth/Codex app-server 字段; 移除不存在的 `codexCLIOnlyAllowClaudeCodeEnabled`。 |
| `frontend/src/components/charts/GroupDistributionChart.vue`, `ModelDistributionChart.vue`, `DashboardView.vue` | 采用上游 `toFiniteNumber` 兜底, 避免 null/字符串/NaN 进入图表排序和格式化。 |
| `frontend/src/views/auth/EmailVerifyView.vue` | 采用上游 payload 细粒度 undefined 判断, 修复合并后的调用换行语法。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; 合并未覆盖 `prompt_risk.go`, `prompt_risk_judge.go` 与对应安全说明。 |
| RequestArchive / RequestIntercept | 保留; 冲突路由中显式保留 archive/intercept 中间件。 |
| token 分析、图片生成、用户并发方案 | 保留; 上游合并未删除本地核心入口。 |
| 默认 OpenAI `reasoning_effort` 注入 | 保留; 在 `codex_cli_only` 检测之后、raw 分流之前执行。 |

### Verification

| Command | Result |
|---|---|
| `go run -mod=mod github.com/google/wire/cmd/wire ./cmd/server` with repo-local `.gocache-wire/.gotmp-wire` | Passed |
| `gofmt -w backend/internal/server/routes/gateway.go backend/internal/server/routes/gateway_test.go backend/internal/service/openai_gateway_chat_completions.go backend/cmd/server/wire_gen.go` | Passed |
| `rg -n "^(<<<<<<<|>>>>>>>)"` on conflict files | Passed, no conflict markers |
| `git diff --check -- <conflict files>` | Passed |
| `rg -n "^(<<<<<<<|>>>>>>>)" backend frontend docs llm-wiki README.md README_CN.md README_JA.md skills deploy` | Passed, no conflict markers (rg exit 1 with no matches) |
| `git diff --check` | Passed |
| `git diff --cached --check` | Passed |
| `go test -tags=unit -p 1 -count=1 ./cmd/server ./internal/server/routes ./internal/handler ./internal/handler/admin` with repo-local `GOCACHE/GOTMPDIR` | Passed |
| `go test -tags=unit -p 1 -count=1 ./internal/service` with repo-local `GOCACHE/GOTMPDIR` | Passed |
| `go test -tags=unit -p 1 -count=1 ./internal/pkg/xai ./internal/pkg/openai ./internal/pkg/apicompat` with repo-local `GOCACHE/GOTMPDIR` | Passed |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed |

### Wiki Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `security-and-reliability.md`, `data-and-domain.md`, 记录本次上游合并带来的稳定知识: Grok/xAI OAuth 与 quota, Codex client restriction signals/app-server/PAT, model_not_found 404, payment/billing 修复, frontend Grok/Codex UI 与 Windows Go cache 验证方式。

### Useful Diff Commands

```bash
git diff --stat 85a3b122545a6c914704f716a612aea00c3d7ecd..c275422251e72750bebe53e41fcf59db7f83fe6b
git log --oneline 85a3b122545a6c914704f716a612aea00c3d7ecd..c275422251e72750bebe53e41fcf59db7f83fe6b
git diff --name-only --diff-filter=U
```

## 2026-06-30

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `revert-114-feature/atomic-scheduling` |
| Base before merge | `33e9233d5640` |
| Upstream head merged | `30326cf2671a` |
| Merge commit | `1db79dfc5afcf` |
| Upstream commit date | `2026-01-01` |
| Conflict files | `backend/cmd/server/wire_gen.go`, `backend/internal/config/config.go`, `backend/internal/config/config_test.go`, `backend/internal/handler/gateway_handler.go`, `backend/internal/handler/gateway_helper.go`, `backend/internal/handler/gemini_v1beta_handler.go`, `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/pkg/antigravity/request_transformer.go`, `backend/internal/pkg/antigravity/request_transformer_test.go`, `backend/internal/pkg/claude/constants.go`, `backend/internal/repository/concurrency_cache.go`, `backend/internal/repository/concurrency_cache_integration_test.go`, `backend/internal/service/antigravity_gateway_service.go`, `backend/internal/service/concurrency_service.go`, `backend/internal/service/gateway_multiplatform_test.go`, `backend/internal/service/gateway_service.go`, `backend/internal/service/gemini_messages_compat_service.go`, `backend/internal/service/gemini_messages_compat_service_test.go`, `backend/internal/service/gemini_oauth_service.go`, `backend/internal/service/gemini_token_provider.go`, `backend/internal/service/openai_gateway_service.go`, `backend/internal/service/wire.go`, `deploy/config.example.yaml`, `frontend/package-lock.json`, `frontend/src/components/account/AccountStatusIndicator.vue` |

### Summary

将 Wei-Shaw/sub2api 元旦分支 `revert-114-feature/atomic-scheduling` 合入当前敏感词过滤分支。该分支只有一个提交 `30326cf26`, 内容是撤销 `8d252303` 的 "feat(gateway): 实现负载感知的账号调度优化 (#114)"。

合并前核对历史发现: 当前分支已包含后续主线提交 `c5c12d4c8`(同内容 revert) 和 `7568dc850`(Reapply #114), 之后负载感知调度、快照调度、OpenAI/Gemini/Grok 网关选择逻辑已继续演进。因此本次冲突处理以保留当前分支实现为准, 只补齐该元旦分支在当前分支历史中的 merge 拓扑, 不回退当前调度代码。

### Conflict Resolution Notes

| File / Area | Resolution |
|---|---|
| `backend/internal/config/config.go`, `deploy/config.example.yaml` | 保留当前 `gateway.scheduling` 配置, 包括 `load_batch_enabled`, wait timeout, snapshot/outbox 和后续调度参数; 不按元旦 revert 删除。 |
| `backend/internal/service/gateway_service.go`, `openai_gateway_service.go`, gateway handlers | 保留当前 `SelectAccountWithLoadAwareness`、sticky session、wait plan、scheduler snapshot 与后续网关能力; 不回退到旧随机/优先级选择路径。 |
| `backend/internal/repository/concurrency_cache.go`, `concurrency_service.go`, `wire.go` | 保留当前 account load batch、fresh load、wait count TTL 和 slot cleanup 支撑; 不删除当前并发缓存接口。 |
| `backend/internal/pkg/antigravity/*`, `gemini_*` | 保留当前 Antigravity/Gemini thinking signature、custom tool、tier_id 与 quota 相关演进; 不按元旦 revert 删除后来稳定功能。 |
| `frontend/package-lock.json` | 维持当前分支删除状态; 本项目使用 pnpm, 不恢复 npm lockfile。 |

### Verification

| Command | Result |
|---|---|
| `git show --stat --summary --find-renames 1db79dfc5` | Passed, merge commit relative to first parent has no file changes. |
| `git diff --name-only --diff-filter=U` | Passed, no unresolved merge files. |
| `Select-String -Path backend/**/*.go,deploy/config.example.yaml,frontend/src/**/*.vue -Pattern '<<<<<<<|>>>>>>>'` | Passed, no conflict markers. |

### Wiki Updates

更新 `llm-wiki/wiki/ops.md`, 记录 `revert-114-feature/atomic-scheduling` 是 2026-01-01 的旧 revert 分支, 当前分支已包含后续主线同内容 revert 和 reapply, 后续合并时不应据此回退当前负载感知调度实现。

## 2026-06-30 main sync

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `7bd0a8502684` |
| Merge base | `c275422251e72` |
| Upstream head merged | `930326116ed6` |
| Merge commit | `d49b486893830` |
| Upstream version | `0.1.140` |
| Upstream commits | 53 |
| Files changed | 136 (`+4870 / -461`) |
| Conflict files | `backend/internal/server/routes/gateway.go`, `backend/internal/server/routes/gateway_test.go` |

### Summary

将 Wei-Shaw/sub2api 最新 `main` 合入当前敏感词过滤分支。上游 head 为 `930326116ed6`, VERSION 更新到 `0.1.140`。

主要上游内容:

| Area | Notes |
|---|---|
| Grok/xAI 兼容 | Grok group 支持 Messages/Chat/Responses CLI 兼容入口; Grok Responses payload 删除/过滤 xAI 不支持字段和工具; 账号测试走 xAI Responses 并写 quota 快照。 |
| OpenAI 网关 | 新增 `/v1/messages/count_tokens` 到 OpenAI `/v1/responses/input_tokens` 的桥接; context-window 错误不再误触发账号 runtime block; Codex image bridge tool_choice auto 与 GPT-5.5 instructions 修复。 |
| 调度与 quota | 新增 `gateway.openai_ws.scheduler_score_weights.quota_headroom`, 可按 OpenAI/Codex 7d 剩余额度健康度给账号加分; 默认关闭。 |
| 支付与退款 | 订阅订单按套餐 price 直付, 不再被余额充值倍率反算; 新增 `REFUND_PENDING` 与 provider refund query/finalize 流; 匿名 out_trade_no 查单收敛为最小状态字段。 |
| 数据与审计 | 新增 ops system logs `api_key_id` 字段/索引; content moderation 日志记录 `matched_keyword`; user platform quota CHECK 约束加入 `grok`。 |
| 前端 | 新增统一 API URL builder, 修复自定义 API base 下 fetch/WebSocket/setup 直连; API Key 列设置; DataTable 排序可访问性; 管理端退款 pending 查询与风险控制命中关键词展示。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/internal/server/routes/gateway.go` | 保留本分支 `RequestArchive` / `RequestIntercept` 中间件链, 同时采用上游 Grok OpenAI-compatible CLI 入口判断: Grok 可走 `/v1/messages`, `/v1/chat/completions`, 根级 `/chat/completions` 与 Responses WebSocket/HTTP; `/v1/messages/count_tokens` 仅 OpenAI group 走新桥接, Grok 仍返回不支持。 |
| `backend/internal/server/routes/gateway_test.go` | 保留本分支 request archive/intercept 路由回归测试和 helper, 吸收上游 Grok CLI compatibility 与 OpenAI count_tokens 路由测试; test router 继续使用 option 形式支持自定义 config/platform。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; 合并未覆盖本地 prompt risk 配置、judge 与审计边界。 |
| RequestArchive / RequestIntercept | 保留; 冲突路由中显式保留所有相关中间件, 并有路由测试覆盖。 |
| token 分析、图片生成、用户并发方案 | 保留; 本次上游合并没有删除本地核心入口。 |
| 默认 OpenAI reasoning_effort 注入与 DeepSeek cache-hit usage 兼容 | 保留; 上游改动自动合并, 未覆盖本地相关逻辑。 |

### Verification

| Command | Result |
|---|---|
| `git diff --name-only --diff-filter=U` | Passed, no unresolved merge files. |
| `rg -n "^(<<<<<<< .+|=======$|>>>>>>> .+)$" backend frontend deploy llm-wiki docs README.md README_CN.md README_JA.md AGENTS.md Makefile Dockerfile` | Passed, no conflict markers. |
| `git diff --check` | Passed. |
| `git diff --cached --check` | Passed before merge commit. |
| `go test -tags=unit -p 1 -count=1 ./internal/server/routes ./internal/handler ./internal/handler/admin ./internal/service` | Timed out at 240s after `internal/server/routes`, `internal/handler`, `internal/handler/admin` passed; `internal/service` was rerun separately and passed. |
| `go test -tags=unit -p 1 -count=1 ./internal/service` with repo-local `GOCACHE/GOTMPDIR` | Passed (`90.165s`). |
| `go test -tags=unit -p 1 -count=1 ./internal/repository ./internal/config` with repo-local `GOCACHE/GOTMPDIR` | Passed. |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |

### Wiki Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`, 记录本次上游合并带来的稳定知识: v0.1.140、OpenAI count_tokens bridge、Grok CLI 兼容、quota headroom 调度、ops/risk-control migrations、退款 pending/finalize、前端 API base builder 与相关 UI 约束。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames d49b486893830
git show --cc d49b486893830 -- backend/internal/server/routes/gateway.go backend/internal/server/routes/gateway_test.go
git diff --stat c275422251e72750bebe53e41fcf59db7f83fe6b..930326116ed6bbc68c64e9536f8ed5778f078aaf
git log --oneline c275422251e72750bebe53e41fcf59db7f83fe6b..930326116ed6bbc68c64e9536f8ed5778f078aaf
```

## 2026-07-01 main sync

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `f96bab3d1be9` |
| Merge base | `930326116ed6` |
| Upstream head merged | `db0414233ce3` |
| Merge commit | `9c2717951d59` |
| Upstream version | `0.1.141` |
| Upstream commits | 9 |
| Files changed | 49 (`+3022 / -1622`) |
| Conflict files | 无冲突 |

### Summary

将 Wei-Shaw/sub2api 最新 `main` 合入当前敏感词过滤分支。上游 head 为 `db0414233ce3`, VERSION 更新到 `0.1.141`。

主要上游内容:

| Area | Notes |
|---|---|
| 用户用量统计 | 用户侧 `/usage`、stats、trend、models、snapshot-v2 共用过滤口径, 支持 API Key、分组、请求模型、request_type、billing_type、billing_mode 和日期范围; 用户使用量页对齐管理端 token/cache 统计与图表能力。 |
| Anthropic OAuth 转发 | 新增 `anthropicfp` dateline 归一化, 默认开启 `enable_client_dateline_normalization`, 仅清理 Anthropic OAuth/SetupToken 请求体中 system/system-reminder 的 dateline 隐写指纹。 |
| Codex/OpenAI 兼容 | Codex OAuth reasoning item 保留 `encrypted_content`/summary/content, 剥离 `rs_*` id 并补空 summary; 请求带 reasoning 时自动 include `reasoning.encrypted_content`; `gpt-5.5`/`gpt-5.5-pro` 模型名保持原样。 |
| Claude/Sonnet | 默认模型列表加入 `claude-sonnet-5`; `context-1m-2025-08-07` beta 默认只对 Sonnet 5 直连/Vertex/Bedrock ID 变体放行, 其他模型过滤。 |
| 前端 | 用户侧 UsageView 重构为筛选驱动的统计/图表/日志视图, 列显隐持久化为 `user-usage-hidden-columns`, group/model 图表支持用户侧隐藏 account cost 与禁用下钻。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| 无 | 本次 `git merge --no-ff upstream/main` 自动合并完成, 未产生冲突文件。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; 本次上游增量未覆盖本地 prompt risk 配置、judge 与审计边界。 |
| RequestArchive / RequestIntercept | 保留; 本次上游增量未触碰路由中间件冲突面。 |
| token 分析、图片生成、用户并发方案 | 保留; 本次合并没有删除本地核心入口。 |
| 默认 OpenAI reasoning_effort 注入与 DeepSeek cache-hit usage 兼容 | 保留; 上游 Codex reasoning 兼容与本地 usage parser 兼容并存。 |

### Verification

| Command | Result |
|---|---|
| `git diff --name-only --diff-filter=U` | Passed, no unresolved merge files. |
| `rg -n "^(<<<<<<< .+|=======$|>>>>>>> .+)$" backend frontend deploy llm-wiki docs README.md README_CN.md README_JA.md AGENTS.md Makefile Dockerfile` | Passed, no conflict markers; `rg` exit 1 because no matches. |
| `git diff --check` | Passed. |
| `git diff --cached --check` | Passed. |
| `go test -tags=unit -p 1 -count=1 ./internal/pkg/anthropicfp ./internal/service ./internal/handler ./internal/repository` with repo-local `GOCACHE/GOTMPDIR` | `anthropicfp`, `service`, `handler` passed; `repository` hit Windows file-lock on `repository.test.exe`, then rerun separately with fresh cache/tmp. |
| `go test -tags=unit -p 1 -count=1 ./internal/repository` with fresh repo-local `GOCACHE/GOTMPDIR` | Passed (`3.596s`). |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |

### Wiki Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`, 记录本次上游合并带来的稳定知识: v0.1.141、用户侧用量统计过滤/snapshot-v2、Anthropic dateline 归一化、Codex encrypted reasoning 续轮、`gpt-5.5-pro` 模型保真、Sonnet 5 与 1M context beta 默认策略、前端 UsageView 新约束。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 9c2717951d59
git diff --stat 930326116ed6bbc68c64e9536f8ed5778f078aaf..db0414233ce324903adc72e858374086da158b4b
git log --oneline 930326116ed6bbc68c64e9536f8ed5778f078aaf..db0414233ce324903adc72e858374086da158b4b
```
## 2026-07-03 main sync

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `43c2c369d604` |
| Merge base | `db0414233ce3` |
| Upstream head merged | `a5638a4e5408` |
| Merge commit | `91d67e816` |
| Upstream version | `0.1.143` |
| Upstream commits | 83 |
| Files changed | 470 (`+16053 / -42421`) |
| Conflict files | `backend/internal/config/config.go`; `backend/internal/handler/endpoint.go`; `backend/internal/server/routes/gateway.go`; `backend/internal/server/routes/gateway_test.go`; `deploy/config.example.yaml` |

### Summary

将 Wei-Shaw/sub2api 最新 `main` 合入当前敏感词过滤分支。上游 head 为 `a5638a4e5408`, VERSION 更新到 `0.1.143`, 同步 v0.1.142 / v0.1.143 变更。

主要上游内容:

| Area | Notes |
|---|---|
| OpenAI/Codex | 新增 `/responses/compact` 默认模型 `gateway.openai_compact_model`, compact 路径保留子路径并可账号级 model mapping; compact 跳过 Codex image bridge 注入。 |
| Grok/xAI media | Grok group 接入 images generations/edits 与 videos generations/status, `grok-imagine` 图片别名归一, 旧 Grok group 回填 `allow_image_generation`。 |
| Spark shadow | OpenAI OAuth 母账号可创建 `quota_dimension=spark` 影子账号, 凭据透传母账号但独立调度/分组/spark 配额窗口; 导出备份排除 shadow。 |
| Group billing | 订阅分组新增高峰时段倍率, 按服务器全局时区判定, 仅叠加 token 倍率, 图片按次倍率不受影响。 |
| Usage/Admin UI | 用户/管理用量表新增 IP geolocation 单查/批量获取和 24h localStorage cache; 管理端 group column settings; 用户模型统计按 requested model 聚合。 |
| Subscription/Payment | 订阅支持撤销与恢复; OpenAI subscription expiration / plan type 持久化; reset credit expiration 展示; refund pending 继续沿用终态查询语义。 |
| OpenAI WS/OAuth | WS ingress 增加 http_bridge 模式和账号选择, setup-token 账号支持 ws mode 编辑; count_tokens 对 OpenAI OAuth scope error 做兼容处理。 |
| Anthropic/Ollama/Claude | Ollama Anthropic Bearer API Key 认证兼容; Claude Code stream keepalive stall 修复; Claude OAuth 删除 expires_in 依赖。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/internal/config/config.go` | 同时保留本分支 `openai_default_reasoning_effort`、`request_archive`、`request_intercept` 默认值, 并吸收上游 `openai_compact_model` 默认值。 |
| `backend/internal/handler/endpoint.go` | 同时保留根级 `/responses` 与 `/backend-api/codex/responses` 归一化, 并新增 videos endpoint 归一化。 |
| `backend/internal/server/routes/gateway.go` | 根级 images/videos 路由使用上游 `imagesHandler` / Grok video handler, 同时显式保留本分支 `RequestArchive` / `RequestIntercept` 中间件链。 |
| `backend/internal/server/routes/gateway_test.go` | 保留本分支 request archive/intercept 路由回归测试, 吸收上游 Grok images/videos 与非 Grok videos gate 测试, 并适配本地 option-style test router。 |
| `deploy/config.example.yaml` | 同时保留本分支 reasoning effort / request archive 示例配置, 并追加上游 `openai_compact_model` 示例配置。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; 本次上游合并未覆盖本地 prompt risk 配置、judge fail-open 与审计边界。 |
| RequestArchive / RequestIntercept | 保留; 冲突路由中根级 images/videos 也显式带上 archive/intercept 中间件, 并保留路由测试。 |
| token 分析、图片生成、用户并发方案 | 保留; 本地归档/分析/并发入口未被删除, Grok media 新增能力与现有图片 gate 并存。 |
| 默认 OpenAI reasoning_effort 注入与 DeepSeek cache-hit usage 兼容 | 保留; config 冲突中保留默认 effort 注入配置, usage parser 相关逻辑未被覆盖。 |

### Verification

| Command | Result |
|---|---|
| `git diff --name-only --diff-filter=U` | Passed, no unresolved merge files. |
| `rg -n "^(<<<<<<< .+|=======$|>>>>>>> .+)$" backend/internal/config/config.go backend/internal/handler/endpoint.go backend/internal/server/routes/gateway.go backend/internal/server/routes/gateway_test.go deploy/config.example.yaml` | Passed, no conflict markers; `rg` exit 1 because no matches. |
| `gofmt -w backend/internal/config/config.go backend/internal/handler/endpoint.go backend/internal/server/routes/gateway.go backend/internal/server/routes/gateway_test.go` | Passed. |
| `git diff --cached --check` | Passed before merge commit. |
| `go test -tags=unit -p 1 -count=1 ./internal/config` with repo-local `GOCACHE/GOTMPDIR/GOPATH/GOMODCACHE` | Passed (`ok .../internal/config 1.243s`). |
| `go test -tags=unit -p 1 -count=1 ./internal/handler` with repo-local `GOCACHE/GOTMPDIR/GOPATH/GOMODCACHE` | Passed (`ok .../internal/handler 55.178s`). |
| `go test -tags=unit -p 1 -count=1 ./internal/server/routes` with repo-local `GOCACHE/GOTMPDIR/GOPATH/GOMODCACHE` | Passed (`ok .../internal/server/routes 3.439s`). |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |

### Wiki Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`, 记录本次上游合并带来的稳定知识: v0.1.143、`/responses/compact` 模型配置、Grok images/videos media、OpenAI Spark shadow、高峰时段倍率、IP geolocation、订阅撤销/恢复、OpenAI WS http_bridge ingress。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 91d67e816
git show --cc 91d67e816 -- backend/internal/config/config.go backend/internal/handler/endpoint.go backend/internal/server/routes/gateway.go backend/internal/server/routes/gateway_test.go deploy/config.example.yaml
git diff --stat db0414233ce324903adc72e858374086da158b4b..a5638a4e5408b14f05a63d7d3b118d6359489b32
git log --oneline db0414233ce324903adc72e858374086da158b4b..a5638a4e5408b14f05a63d7d3b118d6359489b32
```

## 2026-07-08 main sync

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `62e6a2e99` |
| Merge base | `a5638a4e5` |
| Upstream head merged | `6f43986c3` |
| Merge commit | `未提交（按用户要求不提交）` |
| Upstream version | `0.1.146` |
| Upstream commits | 180 |
| Files changed | 656 (`+118779 / -100144`) |
| Conflict files | `backend/cmd/server/wire_gen.go`; `backend/go.mod`; `backend/internal/handler/admin/setting_handler.go`; `backend/internal/handler/endpoint.go`; `backend/internal/service/concurrency_service_test.go`; `backend/internal/service/openai_gateway_responses_chat_fallback.go`; `backend/internal/service/openai_gateway_service.go`; `backend/internal/service/setting_service.go`; `frontend/src/components/layout/AppSidebar.vue`; `frontend/src/i18n/locales/en.ts`; `frontend/src/i18n/locales/zh.ts` |

### Summary

将 Wei-Shaw/sub2api 最新 `main` 合入当前敏感词过滤分支。上游 head 为 `6f43986c3`, VERSION 更新到 `0.1.146`。

主要上游内容:

| Area | Notes |
|---|---|
| Batch image | 新增 batch image 任务/事件/下载/结算/清理/worker runtime 体系, 路由为 `/v1/images/batches*`, 并新增用户侧 `/batch-image` 指引页。 |
| Backend split | `setting_service.go`, `setting_handler.go`, `admin_service.go`, `gateway_service.go`, `openai_gateway_service.go`, `openai_ws_forwarder.go`, `usage_log_repo.go` 等大文件拆分为领域文件。 |
| Gateway/OpenAI | 新增 shared CC pipeline 拆分、compact body-signal 路由修复、OpenAI official payload sanitizer 继续删除顶层 `thinking` 并保留 `reasoning`。 |
| Scheduling/Admin | 账号 scheduler score 改为前端列可见时 opt-in 请求, 避免默认列表触发高成本计算。 |
| Frontend/i18n | `locales/en.ts`、`zh.ts` 拆为域模块并增加 key collision 测试; 侧栏同时保留本地 `/image-gen` 与上游 `/batch-image`。 |
| Dependencies | `github.com/aws/aws-sdk-go-v2/service/s3` 升级到 `v1.97.3`。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/cmd/server/wire_gen.go` | 保留本地 `tokenAnalysisService`、`userConcurrencyPresetRunner`、`extension`, 同时加入上游 `batchImageCleanupService`、`batchImageWorkerRuntime`。 |
| `backend/go.mod` | 采用上游 AWS S3 SDK `v1.97.3` 并保留本地依赖约束。 |
| `backend/internal/handler/admin/setting_handler.go` | 接受上游 settings handler 拆分结构, 并补回 RequestArchive settings DTO/handler 到 runtime 文件。 |
| `backend/internal/handler/endpoint.go` | 保留根级 Responses alias, 同时采用上游 `/responses/compact` 独立归一化。 |
| `backend/internal/service/concurrency_service_test.go` | 同时保留本地 cache error 测试与上游 API key slot 测试。 |
| `backend/internal/service/openai_gateway_responses_chat_fallback.go` / `openai_gateway_service.go` | 接受上游 OpenAI gateway 拆分, 补回 compatible cache usage parser、request body sanitizer 和 Responses fallback usage 写回。 |
| `backend/internal/service/setting_service.go` | 接受上游 service 拆分, 补回 RequestArchive runtime cache/singleflight 和独立 `setting_request_archive.go`。 |
| `frontend/src/components/layout/AppSidebar.vue` | 同时保留本地 `/image-gen` 菜单和上游 `/batch-image` 菜单。 |
| `frontend/src/i18n/locales/en.ts` / `zh.ts` | 接受上游 i18n 域模块拆分, 删除旧单文件, 并把本地 `nav.imageGeneration` 迁入 `common.ts`。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; 本次同步未删除本地风险控制入口。 |
| RequestArchive / RequestIntercept | 保留; setting runtime、service cache 与路由中间件语义继续存在。 |
| Token Analysis | 保留; 用户排行按用户聚合、隐藏 key 的局部改动继续存在。 |
| 图片生成 | 保留; 用户侧 `/image-gen` 与上游 `/batch-image` 并存。 |
| 用户并发方案 | 保留; 并发 preset runner 与 cache-error 语义测试保留。 |
| OpenAI compatible cache usage | 保留并修复; Chat/Responses fallback 继续识别 `cache_read_input_tokens` / `cached_tokens` / `prompt_cache_hit_tokens`。 |

### Verification

| Command | Result |
|---|---|
| `go test -tags=unit -p 1 -count=1 -run TestOpenAIGatewayService_ResponsesCompatPreservesCompatibleCacheUsage ./internal/service` | Passed (`ok .../internal/service 2.152s`). |
| `go test -tags=unit -p 1 -count=1 -run 'Test(ParseSSEUsage_CompatibleCacheFieldsFallback|ExtractOpenAIUsageFromJSONBytes_CompatibleCacheFieldsFallback|OpenAIGatewayService_APIKeyPassthrough_StripsTopLevelThinkingAndKeepsReasoning)$' ./internal/service` | Passed (`ok .../internal/service 2.228s`). |
| `go test -tags=unit -p 1 -count=1 ./internal/service` with repo-local `GOCACHE/GOTMPDIR/GOPATH/GOMODCACHE` | Passed (`ok .../internal/service 95.102s`). |
| `go test -tags=unit -p 1 -count=1 ./cmd/server ./internal/handler ./internal/server/routes` with repo-local Go cache | Passed (`cmd/server 1.828s`, `handler 26.818s`, `routes 3.358s`). |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |
| `git diff --name-only --diff-filter=U` | Passed, no unresolved merge files. |
| `rg -n "^(<<<<<<< .+|=======$|>>>>>>> .+)$" backend frontend deploy docs llm-wiki README.md README_CN.md README_JA.md AGENTS.md Dockerfile .github` | Passed, no conflict markers; `rg` exit 1 because no matches. |
| `git diff --check` | Passed. |

### Wiki Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`, 记录本次上游合并带来的稳定知识: v0.1.146、batch image、i18n 拆分、大文件拆分、Responses/Chat fallback compatible cache usage、OpenAI passthrough sanitizer 和 Windows 验证命令。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames <merge-commit-after-user-approval>
git show --cc <merge-commit-after-user-approval> -- backend/cmd/server/wire_gen.go backend/internal/handler/endpoint.go backend/internal/service/openai_gateway_response_handling.go backend/internal/service/openai_gateway_passthrough.go frontend/src/components/layout/AppSidebar.vue
git diff --stat a5638a4e5408..6f43986c3
git log --oneline a5638a4e5408..6f43986c3
```

## 2026-07-10 main sync

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `346aca880a13` |
| Merge base | `6f43986c376d` |
| Upstream head merged | `ddb1a210ce67` |
| Merge commits | `c0b00fb1227e` (to `301c99a26c53`); `a1745d11d6a1` (final to `ddb1a210ce67`) |
| Upstream version | `0.1.149` |
| Upstream commits | 93 |
| Files changed | 244 (`+13924 / -754`) |
| Conflict files | `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`; `backend/internal/pkg/apicompat/types.go`; `backend/internal/service/openai_gateway_chat_completions_raw_test.go`; `backend/internal/service/openai_gateway_responses_chat_fallback.go` |

### Summary

将 Wei-Shaw/sub2api 最新 `main` 合入当前敏感词过滤分支。首次验证期间上游从 `301c99a26c53` 前进到 `ddb1a210ce67`, 因此继续完成第二个增量 merge; 最终 VERSION 为 `0.1.149`, Go 工具链为 `1.26.5`。

主要上游内容:

| Area | Notes |
|---|---|
| OpenAI/Codex | GPT-5.6 `max` effort、Codex 0.144.1、model manifest、Responses/Chat `parallel_tool_calls` 与 `response_format` 兼容映射。 |
| Compact / gateway | body-signal stream 响应恢复 SSE、SSE→JSON raw output preservation、keepalive 与并发写加固; `response.failed` 对齐错误透传/failover。 |
| Grok/xAI | 官方 Grok 4.5 支持, 图片/视频价格拆分, 视频按分辨率和秒数计费, quota/media flow 加固。 |
| Admin / usage | 用户角色创建编辑、用户 Token 排行、用量页延迟健康列、Group 已用额度、API Key 当前并发排序和 last used IP。 |
| Frontend / ops | 最近 3 个历史版本在线回退, site logo/doc URL sanitization, logout/payment/session 可靠性修复, public settings 请求去重与 feature-access fail-safe, i18n 缺失 key 补齐。 |
| Data / security | migrations 170-172 增加视频定价/usage metadata; Gemini API Key 鉴权、支付履约 lease、订阅窗口同步 CAS/回读、lenient JSON 上限、HTML escape 与渠道共享定价污染修复。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go` | 上游新增的 `ResponsesToChatCompletionsRequest` 与本地已拆出的 options 版本重复; 保留本地独立转换文件, 将上游 `parallel_tool_calls` / `response_format` 映射补入 `ResponsesToChatCompletionsRequestWithOptions`, 避免重复符号并保留第三方上游过滤策略。 |
| `backend/internal/pkg/apicompat/types.go` | 同时保留本地 `PromptCacheKey` / `PreviousResponseID` 与上游 `ResponseFormat`, 并保留自动合入的 `ParallelToolCalls`。 |
| `backend/internal/service/openai_gateway_chat_completions_raw_test.go` | 两侧测试均保留: 本地 compatible cache usage streaming 回归和上游 mapped GPT-5.6 max effort 回归。 |
| `backend/internal/service/openai_gateway_responses_chat_fallback.go` | 保留本地 `ResponsesToChatCompletionsRequestWithOptions` 与兼容过滤, 同时采用上游 `upstreamModel/billingModel/originalModel` 候选 effort 提取顺序。 |
| `frontend/src/views/auth/__tests__/EmailVerifyView.spec.ts` | 全量测试发现本地历史 affiliate fixture 已带 `AFF123` 但期望遗漏 `aff_code`; 仅补测试期望, 不改业务逻辑。 |
| `301c99a26c53..ddb1a210ce67` latest increment | 无冲突; `frontend/src/router/index.ts` 自动合并后同时保留本地 `/image-gen`、Token Analysis、Request Intercept、Prompt Metrics 路由与上游 feature-access guard。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; 路由、service、judge fail-open、i18n 和定向回归测试均存在。 |
| RequestArchive / RequestIntercept | 保留; `/v1`、Gemini、Responses/Codex、根级 Chat/images/videos 中间件链和路由回归均通过。 |
| Token Analysis | 保留; admin route、handler/service/repository 与归档索引入口未被覆盖。 |
| 图片生成 | 保留; 用户侧 `/image-gen` 与上游 `/batch-image` 并存, AppSidebar/Router 全量测试通过。 |
| 用户并发方案 | 保留; preset route、service/runner 和 cache invalidation 定向测试通过。 |
| OpenAI compatible cache usage | 保留; Responses→Chat fallback 继续识别 `cache_read_input_tokens` / `cached_tokens` / `prompt_cache_hit_tokens`, 与上游 GPT-5.6/response format 兼容共存。 |

### Verification

| Command | Result |
|---|---|
| `git diff --name-only --diff-filter=U` | Passed, no unresolved merge files. |
| `rg -n "^(<<<<<<< .+|=======$|>>>>>>> .+)$" backend frontend deploy docs llm-wiki README.md README_CN.md README_JA.md AGENTS.md Dockerfile .github` | Passed, no conflict markers; `rg` exit 1 because no matches. |
| `git diff --cached --check` | Passed before merge commit. |
| `go test -tags=unit -p 1 -count=1 ./internal/pkg/apicompat` with repo-local caches and fresh `GOTMPDIR` | Passed (`0.837s`). |
| Focused local-feature tests in `./internal/server/routes ./internal/service ./internal/handler/admin` | Passed (RequestArchive/Intercept, Prompt Risk, concurrency preset, request intercept admin, Token Analysis). |
| `go test -tags=unit -p 1 -count=1 ./...` on final `ddb1a210ce67` merge with repo-local caches and fresh `GOTMPDIR` | Passed in one complete run; `internal/service` passed in `109.696s`. |
| `go test -tags=integration -p 1 -count=1 ./...` on final `ddb1a210ce67` merge with repo-local caches and fresh `GOTMPDIR` | Passed; `internal/service` passed in `57.309s`. |
| `cmd.exe /c pnpm --dir frontend run lint:check` | Passed. |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |
| `cmd.exe /c pnpm --dir frontend exec vitest run` | Passed: 151 test files, 955 tests. |

### Wiki Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`, 记录 v0.1.149、Go 1.26.5、GPT-5.6/Codex/compact 兼容、Grok 视频按秒计费、支付/订阅并发恢复、角色/Token 排行/版本回退、feature-access、migrations 170-172 和安全加固。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames c0b00fb1227e
git show --cc c0b00fb1227e -- backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go backend/internal/pkg/apicompat/types.go backend/internal/service/openai_gateway_chat_completions_raw_test.go backend/internal/service/openai_gateway_responses_chat_fallback.go
git show --stat --summary --find-renames a1745d11d6a1
git diff --stat 6f43986c376d..ddb1a210ce67
git log --oneline 6f43986c376d..ddb1a210ce67
```

## 2026-07-10 main sync follow-up (v0.1.150)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/0621_敏感词过滤` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `4b1bb6cb0960` |
| Merge base | `ddb1a210ce67` |
| Upstream head merged | `9a2f11b4e217` |
| Merge commit | `61fec21ade8c` |
| Upstream version | `0.1.150` |
| Upstream commits | 13 |
| Files changed | 32 (`+703 / -172`) |
| Conflict files | `backend/internal/pkg/apicompat/chatcompletions_responses_test.go`; `backend/internal/service/openai_gateway_chat_completions_raw.go` |

### Summary

在 v0.1.149 全量验证期间, 上游 `main` 从 `ddb1a210ce67` 继续前进到 `9a2f11b4e217`, 因此完成第三个增量 merge。最终 VERSION 为 `0.1.150`, Go 工具链保持 `1.26.5`。

本次增量上游内容:

| Area | Notes |
|---|---|
| GPT-5.6 billing | 增加 cache-write token 解析、官方 cache-write 价格、渠道显式价格保留和用量统计, 普通 input/cache read/cache write 改为互斥计费桶。 |
| OpenAI WS | WS passthrough reasoning effort 使用 `upstreamModel -> billingModel -> originalModel` 候选; Windows connection reset/abort 被识别为网络错误。 |
| Admin usage | `GetUserBreakdown` 使用 `ParseUsageRequestType`, 前端 `UserBreakdownParams.request_type` 改为 `UsageRequestType`, 修复请求类型筛选口径。 |
| Reliability | 稳定 expired lock reconciliation integration test, 并统一 `isOpenAIGPT56Model` 到 `openai_model_alias.go`。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/internal/pkg/apicompat/chatcompletions_responses_test.go` | 同时保留本地 `PromptCacheKey` 转换回归和上游 cache-write usage round-trip 回归。 |
| `backend/internal/service/openai_gateway_chat_completions_raw.go` | 采用上游 `openAIUsageFromGJSON` 统一解析 input/output/cache-write, 再调用本地 compatible cache helper 补 `prompt_cache_hit_tokens` 等第三方字段。 |
| `backend/internal/service/openai_gateway_response_handling.go` | 全量测试发现兼容 helper 会用 0 覆盖上游已解析的嵌套 `cache_write_tokens`; 改为复用统一 cache 字段解析且只在识别到兼容值时覆盖, 同时保留 DeepSeek `prompt_cache_hit_tokens`。补 compatible cache read 时改为原位更新 Responses/Chat details, 避免替换对象后丢失已有 cache-write 字段。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; 路由、service、judge fail-open、i18n 与测试未被本次增量覆盖。 |
| RequestArchive / RequestIntercept | 保留; 网关中间件、运行时设置和管理路由继续存在。 |
| Token Analysis | 保留; admin route、handler/service/repository 与索引入口继续存在。 |
| 图片生成 | 保留; `/image-gen` 与上游 `/batch-image` 继续并存。 |
| 用户并发方案 | 保留; preset route/service/runner 与缓存失效逻辑继续存在。 |
| OpenAI compatible cache usage | 保留并与上游 cache-write 合并; `cache_read_input_tokens` / `cached_tokens` / `prompt_cache_hit_tokens` 与 `cache_write_tokens` / `cache_creation_input_tokens` 同时解析。 |

### Verification

| Command | Result |
|---|---|
| `git -c http.sslBackend=schannel -c http.curloptResolve=github.com:443:140.82.114.3 ls-remote upstream refs/heads/main` | Passed; final upstream `main` is `9a2f11b4e21763cb7003ea29921d9a672ab50b1f`. |
| `go test -tags=unit -p 1 -count=1 ./internal/pkg/apicompat` | Passed (`0.554s`). |
| Conflict-focused cache/GPT-5.6/WS tests in `./internal/service` | Passed (`2.986s`). |
| `go test -tags=unit -p 1 -count=1 -run '^TestExtractOpenAIUsageFromJSONBytes_AcceptsResponseAndChatUsageShapes$' ./internal/service` | Passed after the merge-crossing cache-write fix (`4.072s`). |
| Cache-details preservation regression tests (`Responses` / `Chat`) plus compatible cache focused tests | Passed (`2.986s`); existing cache-write details remain while compatible cache-read is supplemented. |
| `go test -tags=unit -p 1 -count=1 ./...` with repo-local caches and fresh `GOTMPDIR` | Passed on final code in a complete attempt; `internal/service` passed in `95.832s`. |
| `go test -tags=integration -p 1 -count=1 ./...` with repo-local caches and fresh `GOTMPDIR` | Passed on final code in a complete attempt; `internal/service` passed in `56.085s`. |
| `cmd.exe /c pnpm --dir frontend run lint:check` | Passed. |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |
| `cmd.exe /c pnpm --dir frontend exec vitest run` | Passed: 151 test files, 955 tests. |
| Conflict-marker scan, unresolved-file scan and `git diff --check` | Passed. |

Windows 首轮 unit/integration 曾随机遇到 `.test.exe` `Access is denied` / file-in-use, 按 `llm-wiki/wiki/ops.md` 使用全新 `GOTMPDIR` 串行重跑后完整通过; 未为环境锁修改业务代码。

### Wiki Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`, 记录 v0.1.150、GPT-5.6 cache-write 计费、WS effort 候选与 Windows reset 分类、用户 breakdown request-type 口径, 以及 compatible cache usage 与上游 cache-write 的合并约束。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 61fec21ade8c
git show --cc 61fec21ade8c -- backend/internal/pkg/apicompat/chatcompletions_responses_test.go backend/internal/service/openai_gateway_chat_completions_raw.go
git diff --stat ddb1a210ce67..9a2f11b4e217
git log --oneline ddb1a210ce67..9a2f11b4e217
```

## 2026-07-13 main sync (v0.1.151)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10151_同步sub2api主线` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `89711be2324d` |
| Merge base | `6dd3274aafbc` |
| Upstream head merged | `42f3c22830b8` |
| Merge commit | `5655815f283e` |
| Upstream version | `0.1.151` |
| Upstream commits | 47 |
| Upstream files changed | 87 (`+7043 / -361`) |
| Merge result vs first parent | 88 files (`+7056 / -379`) |
| Conflict files | `backend/internal/handler/endpoint.go`; `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`; `backend/internal/pkg/apicompat/types.go`; `backend/internal/server/routes/gateway.go`; `backend/internal/service/openai_gateway_chat_completions_raw.go` |

### Summary

将 Wei-Shaw/sub2api 最新 `main` 合入新分支, VERSION 从 `0.1.150` 更新到 `0.1.151`。主要上游内容如下。

| Area | Notes |
|---|---|
| Responses/Chat tools | custom/freeform、namespace 和 tool_search 支持 Chat fallback 与 streaming/non-streaming 回程还原, 并拒绝工具名歧义和无效 tool_choice。 |
| Codex | 新增三路 alpha search, 修复 OAuth Messages identity、originator/User-Agent 配对和续链 `item_*` ID。 |
| Fast/Flex policy | 规则新增 `user_ids`, 设置页增加可搜索用户选择器及中英文 key coverage。 |
| Grok | Free OAuth prompt cache identity、cacheable Chat -> Responses bridge、quota exhausted 恢复与 usage snapshot 加固。 |
| Reliability | compact keepalive nil/lifecycle 守卫, `remote_compaction_v2` 原生 Responses 保留, ops capture writer 释放后 nil 安全。 |
| Usage compatibility | Responses/Anthropic streaming 与非流式路径补齐 `cache_creation_input_tokens`。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/internal/handler/endpoint.go` | 同时保留本地裸 `/chat/completions` 归一化和上游 alpha search 归一化/直达 endpoint。 |
| `backend/internal/server/routes/gateway.go` | 保留 RequestArchive/RequestIntercept 中间件链, 同时加入 `/v1/alpha/search`、`/alpha/search` 与 Codex direct alpha search。 |
| `backend/internal/service/openai_gateway_chat_completions_raw.go` | 先执行本地 official Chat sanitizer, 再执行上游 Grok Responses-only prompt cache key 清理; 上游 cache identity/endpoint tracking 保留。 |
| `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go` | 删除与本地 options adapter 重复的上游入口, 保留上游 custom/namespace/tool_search 全套 helper 和回程生命周期。 |
| `backend/internal/pkg/apicompat/types.go` | 同时保留本地 streaming output DTO 与上游 `tool_search_call` 自定义 JSON 语义。 |
| Auto-merge follow-up | 将上游 tool conversion/declared-tool choice 接入 `ResponsesToChatCompletionsRequestWithOptions`; 修复 alpha route test helper 参数和 legacy tool-choice fixture。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; 管理路由、service 与前端 risk-control 入口存在。 |
| RequestArchive / RequestIntercept | 保留; `/v1`、Gemini、root Responses/Chat/images/videos、Codex direct 和新 bare alpha search 均保留中间件语义。 |
| Token Analysis | 保留; admin route、handler/service/repository、前端路由/API 未被删除。 |
| 图片生成 | 保留; `/image-gen` 与上游 `/batch-image` 在 router/sidebar 并存。 |
| 用户并发方案 | 保留; preset route/service/runner 和前端 dialog 未被删除。 |
| OpenAI compatible cache usage | 保留; raw/buffered/streaming normalization 与 cache-write additive/fill-missing 约束继续存在。 |

### Verification

| Command | Result |
|---|---|
| Pre-merge focused backend baseline | Passed: config/routes/handler/service. |
| Pre-merge frontend typecheck and Vitest | Passed: 151 files, 956 tests. |
| `go test -tags=unit -p 1 -count=1 ./internal/pkg/apicompat` | Passed (`0.771s`). |
| `go test -tags=unit -p 1 -count=1 ./internal/handler ./internal/server/routes` | Passed (`33.188s`, `3.361s`). |
| `go test -tags=unit -p 1 -count=1 ./internal/service` | Passed (`97.563s`). |
| Focused frontend local/upstream feature set | Passed: 9 files, 46 tests. |
| Unresolved-file scan, conflict-marker scan and `git diff --cached --check` | Passed before merge commit. |

Windows 定向测试曾遇到 `.test.exe` `Access is denied` / file-in-use, 按 `llm-wiki/wiki/ops.md` 更换全新 repo-local `GOTMPDIR` 后通过; 未为环境锁修改业务代码。

### Wiki Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `security-and-reliability.md`, 记录 v0.1.151、alpha search、tool bridge、用户级 Fast/Flex、Grok prompt cache/quota recovery 与合并保留约束。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 5655815f283e
git show --cc 5655815f283e -- backend/internal/handler/endpoint.go backend/internal/server/routes/gateway.go backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go backend/internal/pkg/apicompat/types.go backend/internal/service/openai_gateway_chat_completions_raw.go
git diff --stat 6dd3274aafbc..42f3c22830b8
git log --oneline 6dd3274aafbc..42f3c22830b8
```

## 2026-07-13 main sync (v0.1.153, pinned)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10153_同步sub2api主线` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main`（合并时固定到目标提交） |
| Base before merge | `5e6e85568792`（0.1.151 分支基线） |
| Merge base | `42f3c22830b8` |
| Upstream head merged | `55ed0ab0da367183d97c15659e33ae9e83f6ff90` |
| Merge commit | `0d65f65a20df72aa1ec81966898e3be8699270a0` |
| Upstream version | `0.1.153` |
| Upstream commits | 58 |
| Upstream files changed | 157 (`+6184 / -318`) |
| Merge result vs first parent | 158 files (`+6182 / -319`) |
| Conflict files | `README_CN.md`; `backend/go.mod`; `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`; `backend/internal/server/routes/gateway.go`; `backend/internal/service/concurrency_service.go`; `frontend/src/components/account/CreateAccountModal.vue` |

### Boundary

本次按用户要求只同步到 `55ed0ab0d`。验证时远端 `upstream/main` 已前进到 `7d239d62e`; 后续 4 个提交 `5aeb03018`、`bb7341673`、`adb5106c1`、`7d239d62e` 均未合入。`git merge-base --is-ancestor 7d239d62e HEAD` 返回 1。

### Summary

| Area | Notes |
|---|---|
| OpenAI WS | 新增 completed turn 间空闲超时和 API Key 级分布式 ingress 连接 lease; 默认 300 秒 / 64 连接, 0 可关闭。 |
| Grok/xAI | 支持 API Key 账号、OAuth CLI proxy 与可信自定义 base URL、视频 edits/extensions、API Key 上游模型同步和 Grok CLI/OpenCode 配置；OAuth 模型同步仍显式不支持。 |
| Billing / data | alpha search 仅成功 2xx 按次计费, group 新增 `web_search_price_per_call`; 增加 API Key latest-IP 并发索引。 |
| API compatibility | 合并 Responses `additional_tools`; Read 参数 delta 实时原样透传; 补 Anthropic/Responses/Chat 的 max token/content filter stop reason 映射。 |
| Security / web | 删除泄露内部 AI 渠道配置的 payment channels endpoint; 嵌入静态资源设置一年 immutable 缓存。 |
| Frontend / deploy | DataTable 小列表关闭虚拟化并按 row key 缓存高度, 日期范围使用本地日期, OpenAI OAuth 支持 `plan_type`, pool retry 覆盖更多转发路径, 新增 Apple container。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `README_CN.md` | 同时保留本地 Windows 手动重启记录和上游 Apple container; 源码编译顺延为方式四。 |
| `backend/go.mod` | 保留上游直接依赖 `x/mod`, 同时保留本地直接使用的 `x/sys`、`x/text`; `go mod tidy` 后三者仍为 direct。 |
| `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go` | 保留本地 `ResponsesToChatCompletionsRequestWithOptions` 唯一入口, 加入上游 `EffectiveResponsesTools`; options adapter 继续执行第三方 temperature/max token 过滤。 |
| `backend/internal/server/routes/gateway.go` | 保留 RequestArchive/RequestIntercept 中间件链, 加入 Grok videos edits/extensions 的 `/v1` 与根级别名; 非 Grok 仍本地 404 + business-limited。 |
| `backend/internal/service/concurrency_service.go` | 保留本地 `ConcurrencyCacheError` 与 503 语义, 加入上游 WS ingress lease/refresh/lost-close 生命周期。 |
| `frontend/src/components/account/CreateAccountModal.vue` | 保留本地 OpenAI-compatible provider preset、动态 placeholder 和 credentials metadata, 同时加入 Grok API Key base URL、`xai-...` 与提交 fallback。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 敏感词过滤和 LLM judge | 保留; route/service/UI 与 fail-open 约束未被覆盖。 |
| RequestArchive / RequestIntercept | 保留; `/v1`、root、Codex、Gemini 与新增 Grok videos 路由维持中间件链。 |
| Token Analysis | 保留; admin route、handler/service/repository 与前端入口存在。 |
| 图片生成 | 保留; `/image-gen`、batch image 与 OpenAI/Grok image 路由并存。 |
| 用户并发方案 | 保留; preset/runner、普通 slot 与 `ConcurrencyCacheError` 均存在。 |
| OpenAI-compatible preset / options adapter | 保留并接入上游 Grok API Key、`additional_tools`。 |
| compatible cache usage | 保留; raw/buffered/streaming 和 billing cache 字段未被覆盖。 |

### Verification

| Command | Result |
|---|---|
| `git rev-list --parents -n 1 0d65f65a` | Passed; parents are `5e6e85568` and `55ed0ab0d`. |
| Target/later ancestor checks | Passed; target is included, `7d239d62e` is excluded. |
| Unresolved-file scan, exact conflict-marker scan, `git diff --check` | Passed. |
| `cd backend; go mod tidy -diff` | Passed; no module diff. |
| Focused conflict review/tests | Passed; backend apicompat/routes/concurrency and 5 frontend files / 53 tests. |
| `go test -tags=unit -p 1 -count=1 ./...` | Passed in a complete retry; `internal/service` `101.002s`. First attempt was interrupted by Windows security software holding `web.test.exe`, not by a test assertion. |
| `go test -tags=integration -p 1 -count=1 ./...` | Passed; `internal/service` `57.799s`. |
| `cmd.exe /c pnpm --dir frontend run lint:check` | Passed. |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |
| `cmd.exe /c pnpm --dir frontend exec vitest run` | Passed: 156 files, 997 tests. |
| `cmd.exe /c pnpm --dir frontend run build` | Passed: 926 modules, `15.56s`; only existing import/chunk warnings. |
| Frontend build followed by `go build -tags embed -trimpath ./cmd/server` | Passed; Windows artifact 145,468,416 bytes. |
| `golangci-lint run --new-from-rev HEAD^1 ./...` | Passed: 0 issues introduced by the merge. |
| Full `golangci-lint run ./...` | 29 existing issues; all affected lines already exist in 0.1.151 first parent, so this is recorded baseline debt rather than a merge regression. |

Windows unit 首轮遇到 `go: unlinkat ... web.test.exe: Access is denied`; 改用仓库外全新 `E:\tmp\xyai-unit-final-*` 作为 `GOTMPDIR` 后完整通过。Apple container shell test 未在无 bash 的 Windows 本机运行; 新增 macOS CI job 负责 `/bin/bash -n` 和 fixture test。

### Documentation Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`; 新增 account/keys 组件 README, 更新 common/DataTable README, 并新增 `docs/reviews/2026-07-13-upstream-55ed0ab-merge-review.md`。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames 0d65f65a20df
git show --cc 0d65f65a20df -- README_CN.md backend/go.mod backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go backend/internal/server/routes/gateway.go backend/internal/service/concurrency_service.go frontend/src/components/account/CreateAccountModal.vue
git diff --stat 42f3c22830b8..55ed0ab0da36
git log --oneline 55ed0ab0da36..upstream/main
```

## 2026-07-14 main sync (v0.1.155)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10155_同步sub2api主线` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main` |
| Base before merge | `20e6379f9243f00aaf84b562af40c7b80793d4fc` |
| Merge base | `55ed0ab0da367183d97c15659e33ae9e83f6ff90` |
| Upstream head merged | `7c717365ef728e53cdcf6d639a4dd68226db03b2` |
| Merge commit | `d294d493705a252a5038287a96643a43a38b330e` |
| Upstream version | `0.1.155` |
| Upstream commits | 71 |
| Upstream files changed | 238 (`+15089 / -880`) |
| Merge result vs first parent | 238 (`+15087 / -879`) |
| 双方同时修改文件 | 23 个, 均完成自动合并结果审查 |
| Conflict files | `backend/internal/repository/redis.go`; `backend/internal/server/router.go`; `backend/internal/service/content_moderation.go` |

### Summary

| Area | Notes |
|---|---|
| Observability | 增加 opt-in Admin UI Server-Timing, 汇总 SQL、Redis、外部 HTTP、cache 与总耗时; Ops system logs 增加 host 筛选。 |
| OpenAI compatibility | 增加 native Responses namespace 可逆摊平/回程恢复, Responses Lite 保留客户端 image tools, 图片非流式 keepalive 和图片终态修正, Codex manifest API Key failover。 |
| Billing / data | OpenAI 长上下文费率改为账号级 opt-in, 默认关闭并把应用结果写入 usage log; 增加 migrations 174-176 及 Ent 生成代码。 |
| Grok | 增加 Web SSO -> Build OAuth 批量导入、导入后 probe、Channel Monitor provider、滚动 24h Free 配额估算、OAuth media 官方 API 路由和 reasoning null 清理。 |
| Reliability | 修复 scheduler 全量重建并发合并/事件延迟、代理到期和账号自动暂停触发重建、HTTP/2 keep-alive PING 与 quota reset credit 检测。 |
| Frontend | 账号页增加 Grok SSO 和 OpenAI 长上下文计费开关, 监控页展示 Grok/Free 状态, Ops 日志增加 host 条件, 管理请求统一标记 `X-Admin-UI-Request`。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/internal/repository/redis.go` | 保留本地 `InitRedis(...)(*redis.Client,error)`、启动时 Redis 7+/Memurai 校验和失败关闭客户端; 同时在 `server.enable_server_timing` 开启时注册上游 `serverTimingRedisHook`。 |
| `backend/internal/server/router.go` | 同时挂载上游 `ServerTiming` 和本地 Prompt Metrics `CaptureMiddleware`; 保留 Prompt Metrics 管理路由与合规确认门。 |
| `backend/internal/service/content_moderation.go` | 保留本地可选 `config.Config`、Prompt Risk judge semaphore 和 LLM 语义审核; 将共享 HTTP client 改为上游 `servertiming.InstrumentClient(nil)`。 |
| Auto-merge review | 对 23 个双方修改文件逐项检查相对本地 `main` 的删除行和合并结果, 确认 Wire/config/admin routes/OpenAI gateway/usage/frontend account locale 均为上游增量叠加, 未发现本地合同被静默删除。 |

### 本地能力保留确认

| 能力 | 状态 |
|---|---|
| Prompt Risk / 内容审核 / LLM judge | 保留; 配置注入、judge fail-open、管理路由、Prompt Metrics 和全量 service tests 均存在。 |
| RequestArchive / RequestIntercept | 保留; 网关路由、中间件链、运行时设置与管理端入口未被上游覆盖。 |
| Token Analysis / 图片生成 | 保留; admin service/repository、`/image-gen`、batch image 和 OpenAI/Grok images 路径并存。 |
| 用户并发与缓存错误 | 保留; preset/runner、普通 slot、`ConcurrencyCacheError` 与 503 语义仍存在。 |
| OpenAI-compatible options/cache usage | 保留; 本地 Responses→Chat options adapter、provider preset、DeepSeek `prompt_cache_hit_tokens` 和 cache write/read 互不覆盖。 |
| Redis 启动约束 | 保留; Redis 7+ / Memurai 检查与上游 Server-Timing hook 组合生效。 |

### Verification

| Command | Result |
|---|---|
| `git rev-list --parents -n 1 d294d4937` | Passed; parents are local `20e6379f9` and upstream `7c717365e`. |
| Unresolved-file scan, conflict-marker review and `git diff --check` | Passed; 0 unresolved files, 3 conflict files resolved semantically. |
| `go generate ./ent` and `go generate ./cmd/server` | Passed after aligning Wire directive to `go run -mod=mod`; Ent output stable, Wire output regenerated. |
| `go test -tags=unit -p 1 -count=1 ./...` | Passed. First full attempt hit Windows locks in `cmd/server`, `ent/schema`, `internal/service`; all three passed with fresh `GOTMPDIR`, `internal/service` in `100.293s`. |
| `go test -tags=integration -p 1 -count=1 ./...` | Passed. Packages interrupted by Windows `Access is denied` were rerun individually with fresh `GOTMPDIR`; all passed, `responseheaders` passed on retry 2. |
| Upstream frontend focused Vitest | Passed: 12 files, 129 tests. |
| `cmd.exe /c pnpm --dir frontend exec vitest run` | Passed: 163 files, 1055 tests. |
| `cmd.exe /c pnpm --dir frontend run typecheck` | Passed (`vue-tsc --noEmit`). |
| `cmd.exe /c pnpm --dir frontend run lint:check` | Passed when run alone; the parallel first attempt only raced a transient Vite timestamp file. |
| Full `golangci-lint run ./...` | Non-gating: reported 29 existing repository issues; user set this phase acceptance to passing test cases, so no unrelated lint-debt cleanup was included. |

### Documentation Updates

更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`, 记录 v0.1.155、Server-Timing、Responses namespace、Grok SSO/监控、账号级长上下文计费、migrations 174-176 和 Wire 生成命令。

### Useful Diff Commands

```bash
git show --stat --summary --find-renames d294d493705a
git show --cc d294d493705a -- backend/internal/repository/redis.go backend/internal/server/router.go backend/internal/service/content_moderation.go
git diff --stat 55ed0ab0da36..7c717365ef72
git log --oneline 55ed0ab0da36..7c717365ef72
```

## 2026-07-16 main sync (v0.1.156, pinned; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10157_同步sub2api主线` |
| Upstream remote | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git` |
| Upstream branch | `main`（按提交固定边界） |
| Base before merge / first parent | `4c456aad32c086bb32c650d0e8c659450cc6de3f`（本地 `main`、`HEAD`、`ORIG_HEAD`） |
| Merge base | `7c717365ef728e53cdcf6d639a4dd68226db03b2` |
| Release tag target | `v0.1.156` -> `12f991dde8a58e183d4bd16a87ef6fd0df714757` |
| Upstream head merged / second parent | `d515c3045ce838976ebedab87846aaaf893dbbf6` |
| Merge commit | **尚未创建；`MERGE_HEAD=d515c3045ce838976ebedab87846aaaf893dbbf6`，等待用户审核** |
| Upstream version | `0.1.156` |
| Upstream commits | 132 |
| Upstream files changed | 253 (`+31408 / -1710`) |
| 双方同时修改文件 | 29 个，已完成逐文件语义审查 |
| Conflict files | `backend/internal/config/config.go`; `backend/internal/config/config_test.go`; `backend/internal/service/content_moderation.go` |

### Boundary

本次从本地 `main@4c456aad32c0` 创建新分支，只合并上游 `main` 历史中的固定提交 `d515c3045ce8`。该边界包含 `v0.1.156@12f991dde8a5` 及其后的版本同步提交，不包含验证时已前进到 `eb2b8632ded614bf991d7d36abfa38b513ad8c2d` 的后续上游代码，也不包含本地 `feature/hy/10156_新增子管理员角色` 的提交。

### Summary

| Area | Notes |
|---|---|
| OpenAI reliability | 增加 native Responses 首次语义输出超时保护、attempt 级切号、响应头退避信息保留，以及 WS 首消息超时等配置边界。 |
| Grok / token refresh | 增加凭据失败 scope 隔离、OAuth reconcile、候选游标分页、provider QPS/并发 gate 与周期熔断。 |
| Accounts / scheduler | 增加静态凭据账号安全复制、幂等恢复、默认不可调度副本，以及 scheduler projection/batch 查询与生命周期加固。 |
| API compatibility | 增加 Chat Completions <-> Anthropic bridge、Responses Lite/custom tools 处理、Agent Identity 与更多 failover/cancellation 保护。 |
| Frontend / deploy | Codex 模板区分本地 `xunyou` 与 WS v2 `OpenAI` provider，DataTable identity cache 加固，embedded 静态缓存改为只信任 fingerprint 资源。 |
| Local extensions | 本地归档/拦截、Prompt Metrics/Risk、Token Analysis、组织用量、ImageGen/支付、并发 preset、compatible 适配、默认 reasoning effort 与 quota flusher 均保留或与上游组合。 |

### Conflict Resolution Notes

| File | Resolution |
|---|---|
| `backend/internal/config/config.go` | 保留本地 `gateway.openai_default_reasoning_effort` 的字段、默认值与校验，同时合入上游 first-output timeout、WS client-first-message timeout、token refresh 等配置；没有用任一侧整文件覆盖。 |
| `backend/internal/config/config_test.go` | 合并双方配置默认值、环境变量和非法值测试，保留本地 reasoning effort 回归并加入上游新配置边界。 |
| `backend/internal/service/content_moderation.go` | 采用上游 stale-while-refresh runtime snapshot 与预编译 keyword matcher，保留本地 Prompt Risk / LLM judge、semaphore 和 fail-open 语义；补 `risk_control_enabled` 持久化成功后的即时回调，使总开关与 config/prompt-risk snapshot 更新一致。 |

### 本地能力保留确认

| 能力 | 处理 | 代码锚点 | 测试锚点 |
|---|---|---|---|
| RequestArchive / RequestIntercept | **组合**：保留本地 middleware、运行时设置和管理端入口，并覆盖上游新增/调整后的 gateway 路由。 | `backend/internal/server/middleware/request_archive.go`; `backend/internal/server/middleware/request_intercept.go`; `backend/internal/server/routes/gateway.go` | `backend/internal/server/middleware/request_archive_test.go`; `backend/internal/server/middleware/request_intercept_test.go`; `backend/internal/server/routes/gateway_test.go` |
| Prompt Metrics | **保留**：采集 middleware、extension 和管理端页面未被替代。 | `backend/internal/service/promptmetrics/middleware.go`; `backend/internal/server/router.go`; `frontend/src/views/admin/PromptMetricsView.vue` | `backend/internal/service/promptmetrics/middleware_test.go` |
| Prompt Risk / LLM judge | **组合**：上游 runtime snapshot/matcher 与本地规则、judge、并发限制及 fail-open 合并为单条审核链。 | `backend/internal/service/content_moderation.go`; `backend/internal/service/prompt_risk.go`; `backend/internal/service/prompt_risk_judge.go` | `backend/internal/service/content_moderation_runtime_cache_test.go`; `backend/internal/service/prompt_risk_test.go`; `backend/internal/service/prompt_risk_judge_test.go` |
| Token Analysis | **保留**：handler/service/repository、归档索引和前端入口完整。 | `backend/internal/handler/admin/token_analysis_handler.go`; `backend/internal/service/token_analysis_service.go`; `backend/internal/repository/token_analysis_repo.go`; `frontend/src/views/admin/TokenAnalysisView.vue` | `backend/internal/handler/admin/token_analysis_handler_test.go`; `backend/internal/service/token_analysis_summary_test.go`; `backend/internal/repository/token_analysis_repo_test.go` |
| 组织用量 | **保留**：独立报表 API、服务、仓储与导出 UI 继续存在。 | `backend/internal/handler/admin/organization_usage_handler.go`; `backend/internal/service/organization_usage_service.go`; `backend/internal/repository/organization_usage_repo.go`; `frontend/src/views/admin/OrganizationUsageView.vue` | `backend/internal/handler/admin/organization_usage_handler_test.go`; `backend/internal/service/organization_usage_service_test.go`; `frontend/src/views/admin/__tests__/OrganizationUsageView.spec.ts` |
| ImageGen / 支付 | **组合**：保留本地 ImageGen 状态/UI 和完整支付域；与上游图片 intent、OpenAI/Grok image 路径组合。 | `frontend/src/views/ImageGenView.vue`; `backend/internal/service/image_generation_intent.go`; `backend/internal/server/routes/payment.go`; `backend/internal/service/payment_service.go` | `frontend/src/views/__tests__/ImageGenView.spec.ts`; `backend/internal/service/image_generation_intent_test.go`; `backend/internal/handler/admin/payment_handler_test.go` |
| 用户并发 presets / `ConcurrencyCacheError` | **保留**：preset runner、缓存错误类型和 503 映射未被上游调度改动覆盖。 | `backend/internal/service/user_concurrency_preset_service.go`; `backend/internal/service/user_concurrency_preset_runner.go`; `backend/internal/service/concurrency_service.go` | `backend/internal/service/user_concurrency_preset_service_test.go`; `backend/internal/service/concurrency_service_test.go`; `backend/internal/handler/concurrency_error_response_test.go` |
| OpenAI-compatible preset / options / cache usage | **组合**：本地 provider preset、Responses -> Chat options 和 cache read/write 补缺逻辑，与上游 bridge/failover 增量共同生效。 | `frontend/src/components/account/openaiCompatibleProviderPresets.ts`; `backend/internal/pkg/apicompat/responses_to_chatcompletions_request.go`; `backend/internal/service/openai_gateway_response_handling.go` | `frontend/src/components/account/__tests__/openaiCompatibleProviderPresets.spec.ts`; `backend/internal/pkg/apicompat/chatcompletions_responses_test.go`; `backend/internal/service/openai_gateway_service_test.go` |
| 默认 reasoning effort | **组合**：本地默认注入能力与上游 first-output/WS 配置在同一 config 冲突中共同保留。 | `backend/internal/config/config.go`; `backend/internal/service/openai_gateway_chat_completions.go` | `backend/internal/config/config_test.go`; `backend/internal/service/openai_gateway_chat_completions_test.go` |
| user-platform quota flusher | **保留**：Redis 脏集快照批量落库、TimingWheel 注册和 shutdown 清理仍在 Wire 图中。 | `backend/internal/service/user_platform_quota_flusher.go`; `backend/internal/service/wire.go`; `backend/cmd/server/wire_gen.go` | `backend/internal/service/user_platform_quota_flusher_test.go`; `backend/internal/repository/user_platform_quota_upsert_test.go` |

本轮没有发现可由上游完整等价替代并安全删除的上述本地功能；因此没有把“上游互补”误写成“上游替代”。`docs/features/` 下 tracked 文件删除数为 0。

### Review Findings Fixed Before Commit

| Finding | Resolution | Regression evidence |
|---|---|---|
| Wire 缺少 `GrokOAuthTokenService -> *GrokOAuthService` binding，`go generate ./cmd/server` 失败 | 在 `backend/internal/service/wire.go` 增加接口绑定并重新生成 `wire_gen.go`。 | Wire 连续生成成功且输出稳定。 |
| `UseKeyModal.spec.ts` 把普通本地 Codex 模板误判为上游 `OpenAI` provider | 普通模板继续断言 `xunyou`，仅 WS v2 模板使用 `OpenAI`。 | 修复前 1/9 失败，修复后 9/9 通过；合并相关 19 个前端测试文件 131/131 通过。 |
| native Responses failover 未保留上游响应头 | 构造 failover error 时克隆 `ResponseHeaders`，只由统一安全过滤恢复允许的 `Retry-After`。 | `backend/internal/service/openai_gateway_forward_sanitize_test.go`; `backend/internal/handler/openai_gateway_credential_failover_test.go` 定向通过。 |
| `risk_control_enabled` 保存后 moderation snapshot 不即时生效 | SettingService 在持久化成功后触发回调，原子替换 snapshot 的 enabled 状态，覆盖 false -> true 与 true -> false。 | `TestContentModerationRuntimeSnapshotRiskControlSettingUpdateIsImmediate` 等 runtime cache 定向测试通过。 |
| passthrough/failover 可接受无上限 `Retry-After` | 统一校验原始值：拒绝 CR/LF 和超过 128 字节；数字只允许 `1..604800` 秒；HTTP date 必须在未来且不超过 7 天。 | service 与 handler 的数字、日期、注入和超界定向用例通过。 |

最终代码审查没有开放的 P0-P3；提交仍受下方完整验证门约束。

### Verification Status

| Check | Current result |
|---|---|
| 3 个文本冲突逐项语义审查、29 个双方修改交集审查 | 已完成；没有待解决文本冲突。 |
| `git ls-files -u` / conflict-marker / scoped `git diff --check` | 已完成定向检查；未发现 unmerged index、残留标记或 whitespace error。 |
| Wire generation | 修复 binding 后连续生成成功，第二次无漂移。 |
| 审查问题定向 RED -> GREEN | 已完成；Wire、UseKeyModal、native header、runtime switch、Retry-After 相关回归通过。 |
| 合并相关前端定向回归 | 19 files / 131 tests passed。 |
| Frontend full Vitest | 176 files / 1214 tests passed。 |
| Backend full unit | 完整重跑退出 0：50 个测试包通过、53 个无测试包、失败 0。首轮 `internal/repository` 的 Windows 启动锁已独立和全量双重重跑通过。 |
| Backend full integration | 完整运行到结尾：44 个测试包通过、57 个无测试包；仅 `internal/pkg/openai_compat` 的测试二进制被本机 360 安全软件持续拒绝执行。该包在 unit/integration tag 下文件集合完全相同，完整 unit 已通过；本条目不把环境拦截写成 integration 退出 0。 |
| Backend lint / module | `golangci-lint run ./...` 报 29 条本地 `main` 既有债务；`--new-from-rev main` 为 0 issues。`go mod tidy -diff` 只建议删除本地 `main` 已存在的 Wire CLI 校验和，模块文件未改。 |
| Frontend / embed | Vitest 176 files / 1214 tests；lint、typecheck、build 均退出 0；build 944 modules / 13.57s。随后 embed build 退出 0，产物 147,534,336 bytes。 |
| Wire / formatting | Wire 连续两次生成退出 0 且 SHA-256 稳定为 `233A9D6C...601E`；gofmt 与 worktree/cached/HEAD 三种 `diff --check` 均通过。 |
| Final staged snapshot | 274 files / `+32475 -1728`；无 unstaged/untracked/unmerged、精确冲突标记、whitespace error、CRLF/BOM、敏感模式或 `docs/features` 删除。 |

### Wiki Updates

已按实际源码边界更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`，覆盖 0.1.156 固定提交、账号复制、Agent Identity、first-output guard、token refresh/reconcile、moderation snapshot、failover `Retry-After` 与静态缓存边界。测试与环境限制记录在 merge review 和交付报告，不混入稳定架构结论。

### Commit Gate

当前仍处于 `git merge --no-commit --no-ff` 状态。验证已形成真实终态，并明确披露 360 integration 二进制拦截、全量 lint 既有债务和前端 warning；仍必须由用户审核本条目、merge review 与 diff 后，才能创建 merge commit。

### Useful Review Commands

```bash
git rev-parse HEAD
git rev-parse MERGE_HEAD
git diff --stat HEAD
git diff HEAD -- backend/internal/config/config.go backend/internal/config/config_test.go backend/internal/service/content_moderation.go
git diff --name-only 7c717365ef72..4c456aad32c0
git diff --name-only 7c717365ef72..d515c3045ce8
git log --oneline d515c3045ce8..eb2b8632ded6
```

## 2026-07-16 v0.1.156 merge commit 回填

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10157_同步sub2api主线` |
| Upstream branch / pinned commit | `Wei-Shaw/sub2api main@d515c3045ce838976ebedab87846aaaf893dbbf6` |
| Merge commit | `b5b54af2129bd5c7cc3d3b54e941deb8a35f31d9` |
| Parent order | `4c456aad32c086bb32c650d0e8c659450cc6de3f`（本地 `main`）; `d515c3045ce838976ebedab87846aaaf893dbbf6`（上游固定边界） |
| Conflict files | `backend/internal/config/config.go`; `backend/internal/config/config_test.go`; `backend/internal/service/content_moderation.go` |
| Conflict handling | 配置与测试保留本地默认 reasoning effort 并合入上游 timeout/token-refresh 边界；moderation 采用上游 runtime snapshot/matcher，同时保留本地 Prompt Risk/LLM judge 与 fail-open，并补总开关即时更新。 |
| Local features | 10 类 `docs/features` 本地能力均保留或与上游组合；tracked feature 文件删除数为 0。 |
| Verification | Unit 50 个测试包通过；integration 44 个测试包通过，唯一 `openai_compat.test.exe` 被本机 360 阻断且已如实披露；合并差异 lint 0 issues；前端 176 files / 1214 tests、lint、typecheck、build 与 embed build 通过。提交前 staged 硬门为 274 files / `+32475 -1728`，无 unstaged/untracked/unmerged、精确冲突标记、whitespace、CRLF/BOM、敏感模式或 `docs/features` 删除。 |
| Approval / delivery | 用户在知悉环境限制后明确回复“允许”；仅创建本地提交，未 push、未创建 PR、未部署。 |

## 2026-07-17 main sync (v0.1.159; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10157_同步sub2api主线` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `b5c9726262ca65bddc8ca4bc5a35ed26e1208cb3` |
| Merge base | `d515c3045ce838976ebedab87846aaaf893dbbf6` |
| Upstream head / second parent | `c2c19a7cbe8486ebb5b56834d1a6e07b3f12cffc` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=c2c19a7cbe8486ebb5b56834d1a6e07b3f12cffc`** |
| Upstream version / delta | `0.1.159`; 114 commits、399 files、`+28829/-1666` |
| Conflict files | `backend/cmd/server/wire_gen.go`; `backend/internal/server/http.go`; `backend/internal/server/router.go`; `backend/internal/server/routes/gateway.go`; `backend/internal/server/routes/gateway_test.go`; `backend/internal/service/openai_gateway_forward.go`; `frontend/src/api/admin/index.ts`; `frontend/src/components/layout/AppSidebar.vue`; `frontend/src/i18n/locales/en/admin/index.ts`; `frontend/src/i18n/locales/zh/admin/index.ts` |
| Conflict handling | Wire 从双方 provider 源图重新生成；server/router/gateway 组合上游 Audit、StepUp、SessionBinding、async image、billing 与本地 Prompt Metrics、RequestArchive/Intercept；OpenAI failover 采用上游 helper 并保留本地 413/header/thinking 语义；前端 API、侧栏和 locale key 做并集。 |
| Local features | RequestArchive/Intercept、Prompt Metrics/Risk、Token Analysis、组织用量、用户并发 preset/`ConcurrencyCacheError`、OpenAI-compatible options/cache usage、quota flusher 均保留；`docs/features/` tracked 删除数为 0。只有两个本地并发 preset 测试桩适配上游新增 `BatchUpdateLimits` 接口。 |
| Upstream issues | 异步图片 URL 下载缺 SSRF 防护、进程内任务无重启恢复、批量限额 cache/参数上限风险，以及 locale compile 测试未声明直接依赖。按用户要求仅记录，不修改对应生产代码或依赖清单，等待 upstream 修复。 |
| Verification | Wire 连续两次生成稳定，SHA-256 `92D6F616...12A61`；backend unit、增量 lint、embed build 通过；integration 的 5 个 360 启动拦截包均经 fresh 目录或系统临时目录独立执行通过；frontend lint/typecheck/build 通过，Vitest 188 files / 1300 tests passed、1 个上游清单 suite 无法收集；`go mod tidy -diff` 只报告 12 行继承旧校验项。收尾 fetch 确认 `upstream/main=MERGE_HEAD=c2c19a7cb`。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`、组件 README、merge review 与 delivery 文档。 |
| Approval / delivery | staged 门禁为 416 files / `+29294 -1677`，无 unmerged/unstaged/untracked/marker/features 删除/未解析敏感模式。保持 `git merge --no-commit --no-ff` 并等待用户审核；不 commit、不 push、不创建 PR、不部署。 |

## 2026-07-17 main sync (v0.1.160; committed)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10160_合并1.160版本` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `5d5f157854b9a88cc57da1600095bb404b78ed45`（本地 `main`） |
| Merge base | `c2c19a7cbe8486ebb5b56834d1a6e07b3f12cffc` |
| Upstream head / second parent | `57914967cbb127ff715719c3879d881c10d75274` |
| Merge commit | `8a022e9756d9dab36a3963b1e023d77d6fce0c75`（第一父 `5d5f157854b9a88cc57da1600095bb404b78ed45`；第二父 `57914967cbb127ff715719c3879d881c10d75274`） |
| Upstream version / delta | `0.1.160`; 20 commits、133 files、`+19766/-113`。`v0.1.160` tag target 的 `VERSION` 仍为 `0.1.159`, 因此固定采用后续 version-sync commit。 |
| Conflict files | `backend/cmd/server/wire.go`; `backend/cmd/server/wire_gen.go`; `frontend/src/components/layout/AppSidebar.vue`; `frontend/src/router/index.ts` |
| Conflict handling | Wire 同时保留本地 Prompt Metrics、Token Analysis、用户并发 preset、quota flusher 与上游 Prompt Audit；前端采用上游 Security Audit 分组, 同时保留本地 Request Intercept 和全部本地 admin 路由。 |
| Local features | RequestArchive/Intercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、图片生成/支付、用户并发、compatible preset/options/cache usage、默认 reasoning effort、quota flusher 均保留或组合；`docs/features/` tracked 删除数为 0。为保留 judge 防递归合同, 安全审计 request 继续向 legacy moderation 传递内部签名头。 |
| Upstream issues | Prompt Audit Wire ProviderSet 缺少 admin service binding；source-freeze patch 自带 whitespace；migration 182 将完整 prompt 持久化到 event, 改变 migration 181 的早期隐私说明。按用户要求只记录, 不修改上游实现。 |
| Verification | Backend targeted、完整 unit、完整 integration 通过；全量 lint 28 条本地 main 既有债务, 增量 lint 0 issues；frontend lint/typecheck、194 files / 1330 tests、979-module build 通过；embed build 通过（149,248,512 bytes）；`go mod tidy -diff` 仅提示既有 Wire CLI 传递校验和。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`；新增本次 merge review 并追加本记录。 |
| Approval / delivery | 提交前 staged 门禁为 143 files / `+20209 -118`；`HEAD=main@5d5f157`, `MERGE_HEAD=upstream/main@57914967c`。无 unstaged/untracked/unmerged/marker/features 删除；排除上游 source-freeze patch 后 diff check 退出 0。用户随后授权创建上述 merge commit；未 push、未创建 PR、未部署。 |
| Post-commit local main sync | 本地 `main` 通过 `git pull --ff-only` 从 `github/main` 快进到 `864bb85e80163b7b4601a272e3a92919b102cbba`，再以 `--no-commit --no-ff` 合回本分支。唯一冲突为 `llm-wiki/wiki/README.md`，处理为同时保留 v0.1.160 与子管理员知识条目；当前子管理员 migration、后端 DB 权限/路由白名单、前端路由/侧栏过滤均存在。按用户要求不重复执行测试，第二次 merge 保持未提交等待审核。 |

## 2026-07-19 main sync (v0.1.161; committed)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10161_合并1.161版本` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `332fdbd0b84619cfb1da6fcb57b65d4d9263b2e9`（本地 `main`） |
| Merge base | `57914967cbb127ff715719c3879d881c10d75274` |
| Upstream head / second parent | `d4b9797ff72024960a035cf22fdd8f213e149169` |
| Merge commit | `e3e6b52da43a5be351cf59089976759eebc28376`（第一父 `332fdbd0b84619cfb1da6fcb57b65d4d9263b2e9`；第二父 `d4b9797ff72024960a035cf22fdd8f213e149169`） |
| Upstream version / delta | `0.1.161`; 62 commits、257 files、`+13643/-1523`。`v0.1.161` tag commit `19149ca196e` 的 `VERSION` 仍为 `0.1.160`，因此固定采用后续 version-sync commit。 |
| Conflict files | `backend/cmd/server/wire_gen.go`; `backend/internal/server/routes/gateway.go`; `frontend/src/App.vue`; `frontend/src/components/account/CreateAccountModal.vue` |
| Conflict handling | Wire 重新生成并保留本地服务与上游 ingress/auth-cache 生命周期；gateway 保留 RequestArchive/RequestIntercept 并合入 text body limit、Grok video content；App 保留子管理员拒绝恢复并采用上游 branding helper；账号创建同时保留 compatible preset 与 upstream billing auto probe。 |
| Semantic overlap review | 对 merge base、本地 `main` 和固定 upstream 的 43 个双方修改文件逐一三方审查；未发现 4 个文本冲突之外还需修改的语义冲突。 |
| Local features | RequestArchive/Intercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、图片生成/支付、用户并发、compatible preset/options/cache usage、默认 reasoning effort、quota flusher、子管理员权限均保留或组合；`docs/features/` tracked 删除数为 0。 |
| Upstream behavior / issue boundary | 采用上游删除 API Key 明文 deleted-audit 归因与 hash/outbox 安全实现，不恢复旧测试。完整验证未发现需要在本分支修复的 upstream-native bug；本地 `main` 既有 `/auth/me` `admin_permissions: null` contract mismatch 只记录，不在本次合并修复。 |
| Verification | Backend targeted 通过；完整 unit 仅上述本地基线 contract 失败，完整 integration 退出 0；全量 lint 28 条既有债务，增量 lint 0 issues；`go mod tidy -diff` 仅提示 `main` 已有的 6 组 Wire CLI 校验和。Wire 连续生成稳定，SHA-256 `5F2930F8...3237AC`；frontend lint/typecheck、200 files / 1373 tests、981-module build 通过；embed build 通过（149,794,304 bytes）。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`、账号组件 README、执行计划与本次 merge review。 |
| Approval / delivery | 最终 staged snapshot 为 267 files / `+14033 -1540`；无 unmerged/unstaged/untracked/marker/whitespace/features 删除，收尾 fetch 确认 `upstream/main=MERGE_HEAD=d4b9797ff`。用户审核后明确接受本地 `main` 既有 `/auth/me` contract 失败暂不修复，并授权创建上述 merge commit；未 push、未创建 PR、未部署。 |

## 2026-07-20 main sync (v0.1.162; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10162_合并1.162版本` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `e52b5c89d07ac058043de5adb983cad8750cab58`（本地 `main`） |
| Merge base | `d4b9797ff72024960a035cf22fdd8f213e149169` |
| Upstream head / second parent | `e625ce3b3b3b955b7c3afc93221f7c5f0ae55aa8` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=e625ce3b3b3b955b7c3afc93221f7c5f0ae55aa8`** |
| Upstream version / delta | `0.1.162`; 114 commits、190 files、`+9841/-990`。`v0.1.162` tag `27f094e09` 的 `VERSION` 仍为 `0.1.161`, 因此固定采用后续 version-sync commit `e625ce3b3`。 |
| Conflict files | `backend/internal/server/routes/gateway_test.go` |
| Conflict handling | 采用上游 `newGatewayRoutesTestRouterWithConfig(cfg, platform...)` helper, 将本地 RequestArchive/RequestIntercept 路由测试迁入该 helper, 同时采用上游 Grok 根级/`v1` count-tokens 本地估算断言。未修改冲突之外的上游生产实现。 |
| Semantic overlap review | 对 merge base、本地 `main` 与固定 upstream 的 45 个双方修改文件逐一复核；除唯一文本冲突外未发现需要手工改写的语义冲突。功能重叠处采用上游实现, 本地独有调用链继续保留。 |
| Local features | 22 个 tracked `docs/features/` 文件零删除；RequestArchive/Intercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、图片生成/支付、用户并发 preset/`ConcurrencyCacheError`、OpenAI-compatible preset/options/cache usage、默认 reasoning effort、quota flusher 和子管理员权限均保留或与上游组合。 |
| Upstream behavior | 引入客户端 IP 兼容开关与自定义 header、异步生图对象存储后台热配置、Grok 本地 count-tokens/客户端工具缓存、Prompt Audit blocking-intent fail-closed、Codex manifest 401 账号隔离、Agent Identity Team 隔离、`UPDATE_GITHUB_TOKEN`、更新/回退 15 分钟请求 timeout、订阅分钟级到期展示和 SVG branding。无 schema/migration 变化。 |
| Issue boundary | Frontend Vitest 的 `admin.system.rollback.spec.ts` 两条断言未接受实现新增的 `{ timeout: 900000 }`; 实现和测试均与固定 upstream 完全一致, 作为 upstream-native test mismatch 记录且不修。本地 `main` 既有 `/auth/me` 响应多出 `admin_permissions:null` contract mismatch、全量 lint 28 项及 `go mod tidy -diff` 6 组旧 checksum 也不在本次冲突解决范围。 |
| Verification | Backend 完整 unit 为 51 包通过、1 包因上述本地 contract 失败；fresh `GOTMPDIR` 跳过该合同后 52 包通过, integration 47 包通过。全量 lint 28 项, `--new-from-rev=HEAD` 为 0 issues；module 文件与本地 `main` 一致。Frontend lint/typecheck 通过, Vitest 202/203 files、1383/1385 tests, production build 983 modules / 179 files / 5,840,458 bytes。Wire 重新生成无漂移（SHA-256 `81C4EFE8...665F2AF`）；fresh frontend 后 embed build 通过（114,522,112 bytes）。无 Windows file lock 或 Docker/Testcontainers 错误。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `security-and-reliability.md` 并追加本记录；本轮无数据模型或 migration 变化, `data-and-domain.md` 无需修改。 |
| Approval / delivery | 最终 staged snapshot 为 196 files / `+9903 -1051`；0 unstaged、0 untracked、0 unmerged、0 新增冲突标记、0 whitespace error、0 `docs/features` 删除, 且 `upstream/main=MERGE_HEAD=e625ce3b3`。保持 `git merge --no-commit --no-ff`, 未 commit、未 push、未创建 PR、未部署, 等待用户审核。 |

## 2026-07-20 v0.1.162 merge commit 回填

| Item | Value |
|---|---|
| Merge date | `2026-07-20` |
| Integration branch | `feature/hy/10162_合并1.162版本` |
| Upstream branch / pinned commit | `Wei-Shaw/sub2api main@e625ce3b3b3b955b7c3afc93221f7c5f0ae55aa8` |
| Merge commit | `ea26f2b0755323dcd750dbdb01cb35991a396be7` |
| Parent order | `e52b5c89d07ac058043de5adb983cad8750cab58`（本地 `main`）；`e625ce3b3b3b955b7c3afc93221f7c5f0ae55aa8`（上游固定边界） |
| Conflict files | `backend/internal/server/routes/gateway_test.go` |
| Conflict handling | 采用上游 `newGatewayRoutesTestRouterWithConfig(cfg, platform...)` helper, 将本地 RequestArchive/RequestIntercept 路由测试迁入该 helper, 同时采用上游 Grok 根级/`v1` count-tokens 本地估算断言；未修改冲突之外的上游生产实现。 |
| Verification | 提交前 `git diff --cached --check`、`git ls-files -u` 和 unstaged 检查均为空；`upstream/main` 仍精确等于第二父提交；fresh `GOTMPDIR` 下 `go test -tags=unit -p 1 -count=1 ./internal/server/routes` 通过。完整验证及已知上游/本地基线失败边界见上方同步记录。 |
| Approval / delivery | 用户审核后明确授权创建 merge commit；仅创建本地提交，未 push、未创建 PR、未部署。 |

## 2026-07-23 main sync (v0.1.163; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10163_合并1.163版本` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `e52b5c89d07ac058043de5adb983cad8750cab58`（本地 `main`） |
| Merge base | `d4b9797ff72024960a035cf22fdd8f213e149169` |
| Upstream head / second parent | `60013c5f100be7b4f2e6caee415883d221d33e32` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=60013c5f100be7b4f2e6caee415883d221d33e32`** |
| Upstream version / delta | `0.1.163`; 183 commits、319 files、`+17208/-1512`。`v0.1.163` tag 后由固定提交 `60013c5f1` 同步 `VERSION`，本次不包含该提交之后的上游改动。 |
| Conflict files | `backend/go.mod`; `backend/internal/server/routes/gateway_test.go`; `backend/internal/service/openai_gateway_response_handling.go` |
| Conflict handling | `go.mod` 采用上游依赖版本并保留本地 `x/sys`、`x/text` 直接依赖属性；gateway 测试采用上游 helper/Grok count-tokens 合同并保留 RequestArchive/RequestIntercept；response handling 同时保留本地 compatible cache usage 与上游 hosted-image usage/Grok 工具恢复逻辑。 |
| Local features | RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、用户并发 preset、quota flusher 等独特本地能力仍保留；`docs/features/` 无删除。功能重叠处采用上游实现。 |
| Upstream / baseline issue boundary | 前端固定上游提交中的 `35b5edb24` 为 update/rollback API 增加 15 分钟 timeout，但未同步 `admin.system.rollback.spec.ts` 的两个旧断言；当前实现和测试均与 `MERGE_HEAD` 一致，按要求不修。后端 unit 的 `/api/v1/auth/me` `admin_permissions: null` contract mismatch 是本地 `main` 既有问题；`go mod tidy -diff` 只报告固定上游提交遗留的旧 `go.sum` 行，均只记录不修改。 |
| Verification | `git ls-files -u` 为空；`go generate ./cmd/server` 与 `go generate ./ent` 通过且无生成漂移。后端完整 unit 仅上述既有 `/auth/me` 断言失败，service/routes/config/repository/pkg/ip 等关键包通过；integration 除首次 `service.test.exe` 被 Windows 文件锁阻断外其余通过，service 在独立 `GOTMPDIR` 重跑通过。前端 lint、typecheck、build 退出 0，build 为 988 modules / 14.94s；Vitest 为 207/208 files、1410/1412 tests，通过项之外仅上述两个上游旧断言失败。embed 后端构建退出 0，产物 150,144,000 bytes。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`，并追加本合并记录；Wiki 保持 LF。 |
| Approval / delivery | 当前保持 `git merge --no-commit --no-ff`，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-07-23 v0.1.163 merge commit 回填

| Item | Value |
|---|---|
| Merge date | `2026-07-23` |
| Integration branch | `feature/hy/10163_合并1.163版本` |
| Upstream branch / pinned commit | `Wei-Shaw/sub2api main@60013c5f100be7b4f2e6caee415883d221d33e32` |
| Merge commit | `3e4f4e3f1e987783298c3b28b60f01de80618ac2` |
| Parent order | `e52b5c89d07ac058043de5adb983cad8750cab58`（本地 `main`）；`60013c5f100be7b4f2e6caee415883d221d33e32`（上游固定边界） |
| Conflict files | `backend/go.mod`; `backend/internal/server/routes/gateway_test.go`; `backend/internal/service/openai_gateway_response_handling.go` |
| Conflict handling | `go.mod` 采用上游依赖版本并保留本地直接依赖属性；gateway 测试采用上游 helper/Grok count-tokens 合同并保留 RequestArchive/RequestIntercept；response handling 同时保留本地 compatible cache usage 与上游 hosted-image usage/Grok 工具恢复逻辑。 |
| Verification | 提交前生成代码无漂移；后端、前端和 embed 构建验证结果及既有失败边界见上方同步记录。固定上游提交仍精确等于 merge commit 第二父。 |
| Approval / delivery | 上述 merge commit 已创建；本条仅追加回填提交拓扑，不覆盖原审核记录。未在本条记录部署动作。 |

## 2026-07-23 main sync (v0.1.164; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10164_合并1.164版本` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `ddbf5ab414991475e6ad6f81663d5eed5b7d7d3a`（本地 `main`） |
| Merge base | `60013c5f100be7b4f2e6caee415883d221d33e32` |
| Upstream head / second parent | `cb24522dd53f8f363d008e3afdc8e4baf9788cab` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=cb24522dd53f8f363d008e3afdc8e4baf9788cab`** |
| Upstream version / delta | `0.1.164`; 202 files、`+17815/-444`。用户文字中的 1.163 以指定 SHA 的 `VERSION` 为准校正为 1.164。 |
| Conflict files | `backend/cmd/server/wire_gen.go`; `backend/internal/handler/content_moderation_helper.go`; `backend/internal/server/http.go`; `backend/internal/server/router.go`; `backend/internal/server/routes/gateway.go` |
| Conflict handling | Wire 先合并双方 provider 源图后重新生成；content moderation 采用上游 composite public-model helper/provider context 并保留本地 `PromptRiskJudgeHeader`；HTTP/router/gateway 同时保留本地 Prompt Metrics、RequestArchive/RequestIntercept 与上游 composite resolver，网关顺序为鉴权、composite target、group gate、本地 archive/intercept。未修改冲突之外的上游生产实现。 |
| Semantic overlap review | 上游预期与实际 staged 路径均为 202，集合差异 0；159 个仅上游修改文件逐 blob 对比固定 SHA 为 0 mismatch；43 个双方修改文件完成关键调用链复核。功能重叠处采用上游实现，本地独有调用链继续保留。 |
| Local features | 22 个 tracked `docs/features/` 文件与本地 `main` 一致且零删除；RequestArchive/Intercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、compatible usage、默认 reasoning effort、用户并发 preset、quota flusher 等独特本地能力仍可达。16 条 composite 根级/媒体路由均保留 archive/intercept。 |
| Upstream behavior / issue boundary | 合入 composite groups/model routes、Ollama Cloud usage、支付宝移动深链和 OpenAI proxy stream circuit 等上游能力。`go mod tidy -diff` 仅建议删除固定 upstream `go.sum` 中旧 checksum；按“只解决冲突、不修上游 bug”要求保持固定上游内容，不在本分支修正。 |
| Verification | Wire/Ent 生成通过且 Wire 连续生成无漂移；后端完整 unit、全量及增量 `golangci-lint`、embed build 通过；前端 lint、typecheck、完整 Vitest、production build 通过。完整 integration 总命令仅出现 Windows `*.test.exe` 文件锁，无业务断言失败；`cmd/server` 独立重跑退出 0，所有被锁包在独立 `GOTMPDIR` 下逐包重跑通过。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`，并刷新 Wiki 图谱（33 nodes / 67 edges，0 unresolved wikilink）；本条按追加规则写入。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff`，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-07-26 main sync (v0.1.165; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10165_合并1.165版本` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `e3b10c17b960bcf92d3e5ca340e3d39056f56c13`（本地 `main`） |
| Merge base | `cb24522dd53f8f363d008e3afdc8e4baf9788cab` |
| Upstream head / second parent | `2730c1c43b29be003925b033f3f9e645e726bb8c` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=2730c1c43b29be003925b033f3f9e645e726bb8c`** |
| Upstream version / delta | `0.1.165`; 上游预期与实际 staged 路径均为 168，集合差异 0。 |
| Conflict files | `backend/internal/config/config.go` |
| Conflict handling | 保留上游 `gateway.live.max_session_duration_seconds=3600`，同时保留本地 RequestArchive/RequestIntercept 配置；未修改冲突之外的上游生产实现。 |
| Semantic overlap review | 133 个仅上游文件与固定 SHA 逐 blob 一致；416 个仅本地修改路径未被触碰；35 个双方修改文件完成语义复核。上游扩展 `service.UserRepository` 后，仅给本地并发 preset 的 service/handler 测试桩补齐 `CreateWithEmailAliasGuard` 与 `ExistsByEmailAlias` 占位方法，生产代码未改。 |
| Local features | 22 个 tracked `docs/features/` 文件零删除；除本 ledger 追加记录外，其余 21 个文件零改动。RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、用户并发 preset、quota flusher 等本地能力均保留。功能完全重叠处采用上游实现。 |
| Upstream / baseline issue boundary | 固定上游提交的两个 `GroupsView` 测试 mock 未包含新增 `getLiveCapability`, 全量 Vitest 产生 10 个未处理 Promise 拒绝；rollback API 两条旧 timeout 断言仍失败。两类实现/测试均保持固定上游内容，不在本分支修复。本地 `main` 既有 `/auth/me` `admin_permissions:null` contract mismatch 与固定上游 `go.sum` 旧 checksum 也只记录不修改。 |
| Verification | Wire/Ent 生成通过且无生成漂移；backend targeted service/handler 测试、其余 unit/integration 包、`golangci-lint run ./...` 与 embed build 通过。`internal/handler/dto` 的 unit/integration 测试二进制在多个 fresh `GOTMPDIR` 中持续被 Windows 拒绝执行，按环境阻断如实记录。Frontend lint、typecheck、production build 通过；Vitest 为 213/214 files、1455/1457 tests，失败和 10 个 unhandled errors 均属于上条列明的上游/基线边界。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 和 3 个组件 README；刷新 Wiki 图谱为 33 nodes / 67 edges、0 unresolved links；本条按追加规则写入。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff`，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-07-27 main sync (v0.1.166; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10166_合并1.166版本` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `c819b17fdd024a7a936a45b6d725022f4fd6af6c`（本地 `main`） |
| Merge base | `2730c1c43b29be003925b033f3f9e645e726bb8c` |
| Upstream head / second parent | `59ce11c78000bde5bdd74930b5885753037a5841` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=59ce11c78000bde5bdd74930b5885753037a5841`** |
| Upstream version / delta | `0.1.166`; 142 files、`+7131/-512`。固定提交自身的 `backend/cmd/server/VERSION` 已验证为 `0.1.166`。 |
| Conflict files | `backend/go.mod`; `backend/go.sum`; `backend/internal/handler/dto/settings.go`; `backend/internal/server/router.go`; `backend/internal/server/routes/admin.go`; `frontend/src/api/admin/settings.ts`; `frontend/src/views/admin/SettingsView.vue`; `frontend/src/views/admin/__tests__/UsageView.spec.ts` |
| Conflict handling | 8 个文本冲突按语义并集解决：采用上游 Panel API 限流、partial settings、request ID 筛选和前端设置合同，同时保留本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员等独有链路；Prompt Metrics 独立 admin group 同步挂载 Panel `Global` 限流。`go.sum` 冲突中误留的两条 `mousetrap` checksum 经固定上游差异、`go mod why` 和 `go mod tidy -diff` 共同证明无依赖后删除。 |
| Semantic overlap review | 110 个仅上游路径与固定 SHA 逐 blob 一致；425 个仅本地修改路径未被触碰；32 个双方修改路径已逐项审查。功能完全重叠处采用上游实现；未在冲突解决之外修复上游业务问题。 |
| Local features | 23 个 tracked `docs/features/` 文件零删除；除本 ledger 追加记录外，其余 22 个文件零改动。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 均保留。 |
| Upstream behavior | 合入默认开启的 Panel API 分层限流、显式 `CONFIG_FILE`、settings PUT 省略字段保留、管理用量 request ID 精确筛选、支付看板按币种隔离统计、OpenAI WS 每轮模型映射/计费归因、Antigravity 原生 OAuth Chat/Responses 兼容、Codex++ Responses/Anthropic 工具兼容，以及 Caddy SSE 非压缩合同。 |
| Upstream / baseline issue boundary | 本地 `main` 既有 `/auth/me` 响应多出 `admin_permissions:null` 的 Go contract mismatch 保持不改。Frontend 全量 Vitest 仍有本地 `main` 已存在的 rollback timeout 两条断言失败，以及 `GroupsView` 两个旧 mock 未提供 `getLiveCapability` 导致 10 个 unhandled rejection；相关失败文件本轮零改动。全量 lint 的 28 项也均可追溯到本地 `main`，不在本次冲突解决范围。 |
| Verification | `go mod tidy -diff` 通过；backend 8 个高风险包 targeted unit 通过，完整 unit 仅上述 `/auth/me` 基线合同失败且 fresh 重跑已消除全部 Windows 锁，完整 integration fresh 重跑退出 0；`golangci-lint run ./...` 报 28 项基线债务，`--new-from-rev main` 为 0 issues。Frontend lint、typecheck、production build（996 modules）通过；focused 11 files / 78 tests 全通过，全量 Vitest 为 217/218 files、1485/1487 tests，失败边界见上条。Caddy policy fixture、Wire 生成和 backend embed build 通过；Ent 生成命令成功，本机生成器仅产生目标范围外的 `client.go` 格式重排，已恢复且未混入本次合并。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`；更新 common 组件 README 并新增 payment、usage、channels、user monitor 组件 README。Wiki 图谱刷新为 33 nodes / 67 edges、0 unresolved links，source hash 与当前 wiki 一致。 |
| Approval / delivery | 最终 staged snapshot 为 156 files / `+7301 -531`，0 unstaged、0 untracked、0 unmerged、0 conflict marker、0 whitespace error、0 `docs/features` 删除；保持 `git merge --no-commit --no-ff`，等待用户审核。未 commit、未 push、未创建 PR、未部署。 |

## 2026-07-29 main sync (v0.1.168; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10168_同步sub2api主线` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `2b5b2d94245cc9f72ca3df5de3b1db98c3c60c7e`（本地 `main`） |
| Merge base | `59ce11c78000bde5bdd74930b5885753037a5841` |
| Upstream head / second parent | `5a6143097db142b72a6fc848c214e97214470bdd` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=5a6143097db142b72a6fc848c214e97214470bdd`** |
| Upstream version / delta | `0.1.168`; 170 files、`+7690/-344`。固定提交自身的 `backend/cmd/server/VERSION` 已验证为 `0.1.168`; 不以更晚 upstream HEAD 或中间的 0.1.167 version-sync 替代固定边界。 |
| Conflict files | `backend/cmd/server/wire_gen.go`; `backend/internal/repository/user_repo.go`; `backend/internal/server/http.go`; `backend/internal/server/router.go`; `frontend/src/stores/auth.ts` |
| Conflict handling | 5 个文本冲突按语义并集解决：Wire 从 provider source 重新生成, 同时包含上游 Passkey/Optional JWT 与本地 Prompt Metrics；HTTP/router 保留 RequestArchive/RequestIntercept、Prompt Metrics、子管理员等本地链路并接入上游 Passkey/Model Plaza；`user_repo.go` 采用上游字段掩码写入, 不恢复整行回写；`auth.ts` 同时保留上游 `passkeyAPI` 与本地 `AdminPermission`。未修改冲突之外的上游业务实现。 |
| Semantic overlap review | 上游修改 170 个路径：134 个仅上游路径中 133 个与固定 SHA 逐 blob 一致, 唯一有意偏离为 `user_service.go` 的本地 `AdminPermissions` mask；36 个双方修改路径完成语义复核。冲突解决快照的 424 个仅本地路径均保持本地 `main` blob；收尾时仅给本地并发 preset 的 service/handler 测试 adapter 补齐上游新增的 `Update(..., UserUpdateFields)`、`AdjustBalance`、`SetBalance` 占位签名, 并更新本台账/Wiki/组件 README。 |
| Local features | 23 个合并前 tracked `docs/features/` 文件零删除；除本 ledger 追加记录外, 其余 22 个文件零改动。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 均保留；功能完全重叠处采用上游实现。 |
| Upstream behavior | 合入 Passkey/WebAuthn 登录与凭据管理、可选 JWT 的模型广场、用户/API Key declared-column update 与原子余额调整、显式 setup bypass, 以及 OpenAI passthrough/model mapping、GPT-5.6 effort、Kimi K3/1M、Live store 容错、Prompt Audit 配置恢复等上游改动。新增 `backend/migrations/191_passkey_credentials.sql` 与默认关闭的 `webauthn` 部署配置。 |
| Upstream / baseline issue boundary | 固定上游 `go.sum` 非 tidy：`go mod tidy -diff` 要求删除旧 jwt 5.2.2 checksum 并补 `go-tpm-tools`, 按要求保持不改。本地 `main` 既有 `/auth/me` 多出 `admin_permissions:null` 的 Go contract mismatch、Frontend rollback timeout 两条旧断言、GroupsView 旧 mock 的 10 个 unhandled rejection、全量 Go lint 28 项均保持不改；对应失败文件除上游修改的 `api_contract_test.go` 外, 其余与本地 `main` blob 相同。 |
| Verification | Wire 连续生成无漂移（SHA-256 `E1E98395...D498C5D`）；backend 完整 unit 在最终快照仅上述 `/auth/me` 基线合同失败, 其余包通过；focused `internal/service`, `internal/handler/admin`, `internal/pkg/websearch` 通过。Integration 命令退出 0：48 个包、7,578 条测试通过, 16 条因未配置 Redis/PostgreSQL/外部 TLS/OpenAI、Windows symlink 或既有 sentinel 而 skip, 不计为通过。`golangci-lint run ./...` 为 28 项基线, `--new-from-rev=main` 为 0 issues。Frontend lint/typecheck/build（1015 modules）通过, focused 7 files / 84 tests 全通过；全量 Vitest 为 220/221 files、1503/1505 tests, 失败边界见上条。Caddy policy fixture、backend embed build（117,611,008 bytes）通过。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`；更新 account/layout 组件 README, 新增 model plaza/profile README。Wiki 图谱刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved, `wikiSourceHash=f06aabd1f751...` 与当前 wiki 一致。 |
| Approval / delivery | 最终 staged snapshot 为 185 files / `+7806 -364`, 0 unstaged、0 untracked、0 unmerged、0 conflict marker、0 whitespace error、0 `docs/features` 删除；保持 `git merge --no-commit --no-ff`, 等待用户审核。未 commit、未 push、未创建 PR、未部署。 |

## 2026-08-03 main sync (v0.1.170; merged via PR #33)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10170_merge_upstream_v170` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `12770bc5da8c0ef6a2dd02b0e80a37f6eb26d408`（本地 `main`） |
| Merge base | `5a6143097db142b72a6fc848c214e97214470bdd` |
| Upstream head / second parent | `7e2e9ba05026b7126318aa0754c1afa0ac00bc58` |
| Merge commit | `7a537cffbbb6455ce2f777e70f369a3912738ebd`（PR #33） |
| Upstream version / delta | `0.1.170`; 99 commits、294 files、`+16749/-1179`。固定提交自身的 `backend/cmd/server/VERSION` 已验证为 `0.1.170`。 |
| Conflict files | `backend/cmd/server/wire_gen.go`; `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`; `backend/internal/server/routes/gateway.go`; `backend/internal/server/routes/gateway_test.go`; `backend/internal/service/content_moderation.go`; `frontend/src/views/admin/RiskControlView.vue` |
| Conflict handling | 6 个文本冲突按语义并集解决：双方独有能力并存, 功能重叠采用上游实现；Content Moderation 叠加上游代理能力并保留本地 Prompt Risk/LLM judge, Wire 注入 `ProxyRepository`, 4 个本地测试调用补 `nil` 参数；gateway 同时保留本地 RequestArchive/RequestIntercept 与上游 path guard/profit-control, 且 guard 必须位于 `RequestIntercept` 前；Responses bridge 同时保留本地兼容映射与上游 media tool-output；风险控制页面保留本地 Prompt Risk 并接入代理选择。 |
| Semantic overlap review | 三方路径集合为 only-local 411、only-upstream 242、both 52。24 个后端网关和 22 个外围自动合并路径完成逐路径三方审查, 未发现可定位的自动合并缺陷；冲突修复复审确认 guard 顺序。 |
| Local features | 23 个合并前 tracked `docs/features/` 文件零删除。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 均保留；功能重叠处采用上游实现。 |
| Upstream behavior | 合入分组利润控制、跨平台 API Key 上游账单探测与倍率同步、账号跨页全选/批量删除、内容审核代理、Responses/Gemini path allowlist、OAuth Responses namespace opt-in 摊平、compact home、订阅配额窗口到期对齐、proxy stream circuit 禁用开关和容器部署加固。新增 `backend/migrations/192_group_profit_control.sql` 与 `193_group_profit_control_auth_cache_invalidation.sql`。 |
| Final review follow-up | 修复本地 `RequestIntercept` 与 Gemini wildcard 路由组合导致 path guard 被短路的问题：`/v1beta/models/*modelAction` 和 `/antigravity/v1beta/models/*modelAction` 现在先执行共用 model/action 解析、action allowlist 与安全 model segment 校验。最终审查另发现 `rawOpenAIResponsesRequestPathSuffix` 的 `LastIndex("/responses")` 路径重锚风险；该实现同时存在于第一父和固定上游目标, 按本次“不修上游/引入前既有问题”约束未修改生产代码或测试, 留待上游或后续任务跟踪。安全 wiki 同步修正内容审核代理的状态与 1 分钟缓存 TTL 真实语义。 |
| Verification | `go generate ./ent` 与 `go generate ./cmd/server` 均退出 0, `backend/ent` 和 `backend/cmd/server/wire_gen.go` 目标生成物无漂移；默认 tag `go test -p 1 -count=1 ./...`、integration tag `go test -tags=integration -p 1 -count=1 ./...` 和 server build 均退出 0。unit tag `go test -tags=unit -p 1 -count=1 ./...` 退出 1, 仅 `/auth/me` fixture 比实际响应少 `admin_permissions:null`, 与第一父基线一致, 其余包通过；`golangci-lint run ./...` 退出 1 的 28 项均经 blob/引用审计确认为第一父既有, 增量 lint 因 v2.9.0 的仓库根/Go module 组合报 `no go files to analyze`, 不记为 0 issues。Frontend lint、typecheck 和 production build 均退出 0（Vite 1017 modules）；完整 Vitest 退出 1, 1567/1569 tests 通过, 仅 2 条第一父既有 rollback timeout 参数断言失败, 另有 10 个第一父既有 GroupsView mock unhandled rejection。两个 deploy fixture 经 Git Bash login shell 验证退出 0；首次直接 Bash 调用因 PATH 缺 `dirname` 未启动测试。已知基线失败按用户约束不修复。6 个冲突已暂存, `git ls-files -u` 为空, 冲突标记与 diff check 审计无异常, 23/23 `docs/features` 路径保留。Wiki 图谱已刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved, source hash 与当前 wiki 一致；状态检查仅因未提交 merge 工作树而为预期 `PARTIAL`。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 并追加本条；最终审查修正文档后 Wiki 图谱刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved, `wikiSourceHash=92afc7f004b5...` 与当前 wiki 一致。状态检查仅因合并工作树中的 wiki/图谱路径未提交而为预期 `PARTIAL`, 未报告图谱损坏。 |
| Approval / delivery | 最终 scoped re-review 为 `APPROVED`：I-1/I-3 已解决，I-2 满足“不修上游/既有问题”约束并已留痕，新 Critical/Important 为 0。已通过 PR #33 合入 `main@7a537cff`。 |

## 2026-08-05 main sync (v0.1.171; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10171_merge_sub2api_171` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `7a537cffbbb6455ce2f777e70f369a3912738ebd`（本地 `main`, 已含 v0.1.170 / PR #33）；功能分支创建时上游合入起点为 `12770bc5da8c0ef6a2dd02b0e80a37f6eb26d408` |
| Merge base with current main | `7e2e9ba05026b7126318aa0754c1afa0ac00bc58`（上游 v0.1.170） |
| Upstream head / second parent | `aac53afe0ef1ae850e2f18b5d2814ac67c835e7e`；功能分支 tip `3547702ff54d324cff2f83ec75bd8d9a501ea68f` |
| Merge commit | **待用户审核，尚未创建；当前 `MERGE_HEAD=3547702ff54d324cff2f83ec75bd8d9a501ea68f`** |
| Upstream version / delta | `0.1.171`; 相对 v0.1.170 的增量随功能分支带入；固定提交自身的 `backend/cmd/server/VERSION` 已验证为 `0.1.171`。 |
| Conflict files (into main) | `backend/internal/server/routes/gateway.go`; `backend/internal/server/routes/gateway_test.go`; `backend/internal/service/prompt_risk_judge_test.go`; `docs/features/sub2api -merage-list.md`; `llm-wiki/wiki/README.md`; `llm-wiki/wiki/backend.md`; `llm-wiki/wiki/data-and-domain.md`; `llm-wiki/wiki/frontend.md`; `llm-wiki/wiki/ops.md` |
| Conflict handling | 9 个文本冲突按语义并集解决：gateway 继续采用 middleware 形态的 `guardResponsesSubpath` 且必须位于 `RequestIntercept` 前（与 codexDirect/`/v1` group 一致），并保留本地 guard-before-intercept 测试；`prompt_risk_judge_test` 构造参数对齐 `NewContentModerationService(..., proxyRepo, authCacheInvalidator, emailService, cfg)` 共 7 个中间依赖 `nil`；ledger/wiki 同时保留 v0.1.170 与 v0.1.171 记录与增量说明。功能分支上已解决的上游 171 冲突（Wire/captcha/proxy/apicompat 等）随自动合并带入, 未再改写冲突外上游业务实现。 |
| Local features | 合并过程中未删除本地 `docs/features/` 新增功能文档；除本 ledger 追加记录外, 其他本地 features 文档保持。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 均保留。功能重叠处采用上游实现。 |
| Upstream behavior | 合入腾讯/阿里云动作验证码、内容审核代理选择、分组利润控制与 `profit-preview`、OpenAI Codex 客户端版本自动同步、上游倍率探测多平台写回、Groups Live capability 确认、Responses tool-output-media 兼容及大量网关/计费/前端增量。v0.1.170 已在 main 的利润控制/path allowlist 等能力继续保留。 |
| Upstream / baseline issue boundary | 本地 `main` 既有 `/auth/me` 响应多出 `admin_permissions:null` 的 Go contract mismatch 保持不改。Frontend 全量 Vitest 仍有 `admin.system.rollback.spec.ts` 两条旧断言失败, 因实现会向 rollback API 传 15 分钟 timeout；按“只解决冲突、不修上游 bug”要求保持不改。 |
| Verification | 冲突解决后对 `internal/server/routes` 与 `prompt_risk_judge` 相关包做 focused Go test；其余以上游/功能分支既有验证为参考。已知基线失败不在本分支修复。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`；本条按追加规则写入, 同时保留 v0.1.170 历史条目。 |
| Approval / delivery | 当前保持 `git merge --no-commit --no-ff`，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-08-09 main sync (v0.1.173; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10173_merge_sub2api_173` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `ddbb0426bfaa5623e31d588977004a9f62bb4772`（本地 `main`，刷新后与 `github/main` 一致） |
| Merge base | `aac53afe0ef1ae850e2f18b5d2814ac67c835e7e` |
| Upstream head / second parent | `48eb3766d2da817b171b45bb3036d42575e42b8f` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=48eb3766d2da817b171b45bb3036d42575e42b8f`** |
| Upstream version / delta | `0.1.173`; 从 merge base 到固定上游共 174 commits、493 files、`+39486/-3055`。固定提交自身的 `backend/cmd/server/VERSION` 已验证为 `0.1.173`。 |
| Conflict files | `.gitignore`; `backend/cmd/server/wire.go`; `backend/cmd/server/wire_gen.go`; `backend/cmd/server/wire_gen_test.go`; `backend/internal/config/config.go`; `backend/internal/server/routes/gateway.go`; `backend/internal/service/domain_constants.go`; `backend/internal/service/openai_gateway_chat_completions_raw.go`; `backend/internal/service/setting_service.go` |
| Conflict handling | 9 个文本冲突按语义并集解决：Wire 同时保留本地 Prompt Metrics、Token Analysis、并发 preset、quota flusher 与上游 Channel Monitor V2；配置/settings 同时保留本地 archive/intercept、Risk callback 与上游 Grok、monitor listeners；网关根级 video/TTS/STT/custom voices/realtime/web_search 显式保留 `RequestArchive -> RequestIntercept`，Responses guard 仍位于 Intercept 前；raw Chat 先执行上游 response-model observer，再保留本地 compatible cache usage 规范化。未修改上游冲突外生产逻辑。 |
| Semantic overlap review | 三方路径集合为 only-local 389、only-upstream 414、both 79；79 个双方文件含 9 个文本冲突与 70 个自动合并路径。自动合并另在两个 `GroupsView` 测试中重复声明同名 `getLiveCapability` mock，按双方相同语义去重，不改生产代码；最终独立审查为 0 Critical / 0 Important / 0 Minor。 |
| Local features | 合并前 23 个 tracked `docs/features/` 文件全部保留；除本 ledger 追加记录外，其余 22 个文件不改。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 均保留；功能真正重叠处采用上游实现。 |
| Upstream behavior | 合入 Channel Monitor V2 被动聚合与隐私视图、Grok Voice/Realtime/Video/Web Search 和 Redis 单次 OAuth session、上游响应模型审计、Gemini 实际图片数计费、邮箱主域单账户额度，以及 Grok 分组视频/音频/搜索定价。新增双 `194_`、双 `195_` 及 196-206、217-220 migrations，runner 按完整文件名排序和去重。 |
| Upstream / baseline issue boundary | migration 206 会把部分显式 false-like 隐私设置迁为 true；migration 220 的旧 checksum 数据库存在 composite 视频价格恢复风险；YesCaptcha key 未进入部署示例；`go mod tidy -diff` 仍建议删除固定上游的 5 组 CLI 传递校验和；固定上游文档有 3 处 trailing whitespace。本地第一父既有 `/auth/me` `admin_permissions:null` unit fixture 与全量 lint 28 项也保持不改。以上仅记录，等待上游或独立任务处理。 |
| Verification | Wire/Ent 重新生成成功且无生成漂移。Backend 默认全量与 integration 全量测试、`go build ./...`、`go build -tags embed` 通过；unit tag 仅上述第一父既有 `/auth/me` fixture 失败；全量 lint 28 项均来自第一父，`--new-from-rev=ddbb0426...` 为 0 issues。Frontend lint、typecheck、focused 2 files / 10 tests、完整 Vitest 246/246 files / 1694/1694 tests、production build（1052 modules）均通过。冲突与适配路径 whitespace/marker 检查通过；全量 diff check 仅报告固定上游文档第 3、4、50 行尾随空格。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 并追加本条。Wiki 图谱刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved，source hash `ef937051fe5e` 与当前 Wiki 一致；状态检查仅因 8 个 Wiki/图谱路径尚未提交而为预期 `PARTIAL`。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff`，等待用户审核；自有 GitHub 尚无同名 feature 分支。未 commit、未 push、未创建 PR、未部署。 |

## 2026-08-13 main sync (v0.1.176; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10176_merge_sub2api_176` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `cf5b7ee5a15cd04bb6134a372d20e86534660b93`（本地 `main`，未 pull/rebase） |
| Merge base | `48eb3766d2da817b171b45bb3036d42575e42b8f`（上游 v0.1.173） |
| Upstream head / second parent | `0e82efe48951cb7da1f8554639afdeab05bf16b8` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=0e82efe48951cb7da1f8554639afdeab05bf16b8`** |
| Upstream version / delta | `0.1.176`; 从 merge base 到固定上游共 107 commits、194 paths、`+10986/-667`。固定提交自身的 `backend/cmd/server/VERSION` 已验证为 `0.1.176`; 不以更晚的 `upstream/main@fbfdcef81...`、tag 或中间提交替代该边界。 |
| Conflict files | `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`; `backend/internal/service/openai_gateway_chat_completions_raw_test.go`; `backend/internal/service/openai_gateway_response_handling.go`; `frontend/src/views/admin/__tests__/UsageView.spec.ts` |
| Conflict handling | 4 个文本冲突按三方语义解决：Responses -> Chat 保留本地拆分后的 `ResponsesToChatCompletionsRequestWithOptions` 实现，把上游 `x_search` tool-choice 声明检查迁入现行文件，不恢复重复函数；usage 解析同时保留上游 Cline `data.*` candidate 与本地 compatible cache 互斥计费桶归一化；raw Chat 的本地 cache usage 测试与上游 Grok missing-usage guard 测试并存；UsageView stub 同时声明上游 `columns` 与本地 `userClickable`。 |
| Semantic overlap review | 三方路径集合为 local 513、upstream 194、both 43；4 个文本冲突与 39 个自动合并交叠路径已按网关/计费/安全、DTO/仓储/Wire/Ent、前端合同分组审查。`openai_silent_refusal.go` 的 reasoning-only failover 是本地独立功能，与上游本轮 empty `response.completed` failover 并存；未将其误判为重叠功能删除。最终 review 发现上游新增的根级 `POST /x_search` 未显式挂载本地 `RequestArchive -> RequestIntercept`（`/v1/x_search` 继承 group middleware，不受影响）；按既有根级 alias 合并规则补齐两项中间件，并新增实际 Gin handler-chain 顺序回归测试。这是保留本地横切能力所需的合并适配，不修改上游搜索业务实现。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件在冲突解决 index 中 24/24 保留、零删除；除本 ledger 追加外其他文件不改。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset、quota flusher 和 reasoning-only failover 均保留；功能真正重叠处采用上游实现。 |
| Upstream behavior | 合入分组逐模型定价/长上下文开关及 migration 221、Grok 4.6/JWT 档位与未知文本模型价卡回落、原生 `/x_search`、响应模型安全计费、备份分卷/定时 leader lock、Codex 指纹收敛、OpenAI pool auth/usage/empty-completed/WS audit 加固、Realtime 音频计费和管理用量 Request ID 列。 |
| Upstream / baseline issue boundary | 本地第一父已有 `/api/v1/auth/me` 响应包含 `admin_permissions:null`、unit contract fixture 未声明该字段，完整 unit 因此稳定失败；按要求不在本次合并修复。固定上游的 `TestGrokQuotaServiceQueryQuotaFreeFallsBackToGrok45` 在一次全 service unit 运行中失败，使用相同最终代码精确重跑随即通过，且相关实现/测试与固定上游 blob 一致，作为并行测试波动记录、不改上游代码。全量 Go lint 的 29 项历史债务同样保持不改。 |
| Verification | Ent/Wire 生成成功且二次生成无漂移。4 组 v0.1.176 focused Go tests（Responses/x_search/cache、Grok/JWT/Realtime、group pricing/migration 221、backup/leader lock）通过；默认与 integration 全量、`go build ./...`、`go build -tags embed ./...` 退出 0。最终 root `/x_search` review 适配按 TDD 验证：新增 handler-chain 测试先因缺少 `RequestArchive` 失败，补线后通过；`./internal/server/routes` 包与默认 `go test -p 1 -count=1 ./...` 随后重新退出 0。完整 unit 除上述第一父 contract 基线外通过；保留本地 cache 测试时遗漏的两个 `account` 参数已按上游新签名适配，精确回归通过。`golangci-lint run ./...` 报 29 项历史债务，`--new-from-rev=HEAD` 为 0 issues。Frontend pnpm 9.15.9 下 lint/typecheck、focused 5 files / 46 tests、完整 636 suites / 1740 tests、1052-module production build 全部通过。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 并追加本条；Wiki 图谱刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved，状态检查仅因未提交 merge 工作树为预期 `PARTIAL`。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff`, 等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-08-17 main sync (v0.1.177)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10177_merge_sub2api_177` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `65bd97fe3b8e78888f544f26027081bec97f7177`（最新本地 `main`，即 PR #40 合入后的 tip） |
| Merge base | `0e82efe48951cb7da1f8554639afdeab05bf16b8`（上游 v0.1.176） |
| Upstream head / second parent | `baeac1f3de21d37b129405f092ef86c24b3f203d` |
| Merge commit | `a5ad8dfb3ec40b820d9b13f1e1257264f06618b2`（第一父 `65bd97fe3b8e78888f544f26027081bec97f7177`，第二父 `baeac1f3de21d37b129405f092ef86c24b3f203d`） |
| Upstream version / delta | `0.1.177`; 从 merge base 到固定上游共 17 commits、76 paths、`+4522/-326`。固定提交自身的 `backend/cmd/server/VERSION` 已验证为 `0.1.177`; 不以更晚的 `upstream/main`、tag 或中间提交替代该边界。 |
| Conflict files | 无文本冲突。`git merge --no-commit --no-ff` 自动合并后创建上述双亲 merge commit。 |
| Conflict handling | 本轮没有手工修改业务代码。20 个双方修改路径逐一做三方语义审查：OpenAI 网关同时保留本地 schema 清洗、compatible cache usage 和计费保护，以及上游 remote compaction v2、turn-state、fingerprint opt-in；前端同时保留本地 compatible provider preset、子管理员合同和上游账号/分组改动。功能真正重叠处采用上游实现，不修复上游自身问题。 |
| Semantic overlap review | 三方路径集合为 only-local 496、only-upstream 56、both 20。56 个 only-upstream 文件逐 blob 等于固定上游目标，496 个 only-local 文件未被本次 merge 触碰；20 个 both 路径完成 config/service/repository/handler/routes/frontend 分组审查。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件全部保留、零删除；除本 ledger 追加外其余 23 个文件不改。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset、quota flusher 和 reasoning-only failover 均保留。 |
| Upstream behavior | 合入按配置时区维护的 `usage_group_daily_rollups`、昨日分组费用与清理/重算水位失效链（migrations 222/223），OpenAI 原生 remote compaction v2、`x-codex-turn-state` 同回合转发与跨账号回放防护，以及默认关闭且覆盖 passthrough 的 Codex 指纹收敛；Go module/CI/release 校验升到 `1.26.6`。 |
| Upstream / baseline issue boundary | 完整 unit 仍仅有第一父既有 `/api/v1/auth/me` fixture 少 `admin_permissions:null` 的失败；完整 integration 仅 `internal/pkg/tlsfingerprint` 访问 `tls.peet.ws` 时 3 条 `x509: certificate signed by unknown authority`，宿主环境精确重跑同样失败，相关包本轮未修改。全量 Go lint 仍为第一父既有 29 项，增量 `--new-from-rev=HEAD` 为 `0 issues`。`go mod tidy -diff` 仍建议删除第一父既有的 5 组 CLI 传递依赖 checksum；固定目标的 `deploy/Dockerfile` builder 仍为 Go 1.26.5，与 1.26.6 module/CI 基线不同。以上按“只解决冲突、不修上游 bug”要求仅记录、不改代码。 |
| Verification | Ent/Wire 连续生成两次均退出 0，生成物无漂移。Backend 默认全量、`go build ./...`、`go build -tags=embed ./...` 退出 0；unit 与 integration 的非通过边界如上，其余包（含 repository/service/migrations）通过。Frontend pnpm 9.15.9 下 lint、typecheck、完整 Vitest 252/252 files、1742/1742 tests，以及 production build 1052 modules 全部退出 0。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`，同步 `frontend/src/components/account/README.md` 并追加本条。创建 merge commit 并回填真实 SHA 后，Wiki 图谱再次刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved，source hash `c8a54acd1b64` 与当前 Wiki 一致。 |
| Approval / delivery | 最终 staged snapshot 为 86 files / `+4612 -349`；0 unstaged、0 untracked、0 unmerged，`git diff --cached --check` 退出 0。用户审核后授权创建上述 merge commit；未 push、未创建 PR、未部署。 |

## 2026-08-26 main sync (v0.1.183; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10183_merge_sub2api_183` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `0747c896abf8202dff9935a30f020317ebdc91fc`（任务开始时最新本地 `main`） |
| Merge base | `baeac1f3de21d37b129405f092ef86c24b3f203d`（上游 v0.1.177） |
| Upstream head / second parent | `7634e3c23b5b9afc588c37b170820f63f1d41bbb` |
| Merge commit | **待用户审核，尚未创建；当前 `MERGE_HEAD=7634e3c23b5b9afc588c37b170820f63f1d41bbb`** |
| Upstream version / delta | 固定 SHA 的 `backend/cmd/server/VERSION` 为 `0.1.183`，不是用户口述的 0.1.178；该边界已包含 `0.1.178@49504adc` 至 `0.1.183@7634e3c2`。从 merge base 到固定上游共 410 commits、771 paths、`+71087/-5334`，不以标签、口述版本或更晚 upstream HEAD 替代 exact SHA。 |
| Conflict files | `.gitignore`; `backend/cmd/server/wire.go`; `backend/cmd/server/wire_gen.go`; `backend/cmd/server/wire_gen_test.go`; `backend/go.mod`; `backend/internal/config/config.go`; `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`; `backend/internal/server/routes/gateway.go`; `backend/internal/service/openai_gateway_cc_pipeline.go`; `backend/internal/service/openai_gateway_chat_completions.go`; `backend/internal/service/openai_gateway_forward.go`; `backend/internal/service/openai_gateway_messages.go`; `backend/internal/service/openai_gateway_responses_chat_fallback.go`; `backend/internal/service/openai_responses_tool_schema.go`; `backend/internal/service/setting_service.go`; `backend/internal/service/settings_view.go`; `backend/internal/service/wire.go`; `frontend/src/api/admin/index.ts`; `frontend/src/components/account/CreateAccountModal.vue`; `frontend/src/components/admin/user/UserEditModal.vue` |
| Conflict handling | 20 个文本冲突按三方语义解决。Wire 源图同时保留本地 Token Analysis、RequestIntercept、组织用量等 provider，并接入上游 CN provider、Plugin、Model Plaza 生命周期后重新生成；Responses -> Chat 采用上游 reasoning cache 主实现，保留本地 `DropTemperature` / `DropMaxCompletionTokens` options；Tool Schema 采用上游有界 parser，继续清理本地 `text.format.schema` 的非支持 `format`；Responses 路由保持 subpath guard 位于 `RequestIntercept` 前。前端保留 OpenAI-compatible preset、`sub_admin` 权限和组织用量，并适配上游统一 `Select` 合同。未改写上游冲突外业务实现。 |
| Semantic overlap review | 对冲突和自动合并交叠路径按 Wire/config、网关/Responses、settings/repository、前端 API/组件分组审查。功能真正重叠处采用上游 reasoning cache、有界 schema parser、CN provider/Plugin/Model Plaza 实现；本地横切与独有能力继续保留。完整 Vitest 首轮发现两处合并适配问题：普通用户编辑触发无关权限目录 API、角色测试仍按旧原生 select 操作；仅修正合并合同并补跑全量验证，没有借机处理上游缺陷。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件全部保留、零删除；除本 ledger 追加外其余 feature 文档不改。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset、quota flusher 和 reasoning-only failover 均保留。 |
| Upstream behavior | 合入 Kimi/智谱/DeepSeek CN provider 与 adaptive protocol、Channel Monitor quota/quota_probe、OpenAI OAuth transport Plugin、正式 `/v1/responses/input_tokens`、Model Plaza 收敛、模型 Fast/Flex 与分时定价、Responses reasoning cache/tool identity、Tool Schema 资源上限、Go 1.27，以及 migrations 224-230。 |
| Upstream / baseline issue boundary | Windows 完整 default/integration/unit 测试中的 4 个 `TestPluginPackageInstaller` 用例因上游 Plugin installer 在临时目录 rename 时遇到文件锁而失败；unit 另有第一父既有 `/api/v1/auth/me` fixture 少 `admin_permissions:null` 的差异。两类问题均按“仅解决冲突，不修上游合并 bug”要求保留，不修改生产代码；排除 Plugin installer 用例后的 `internal/service` 全包通过。 |
| Verification | Ent/Wire 连续生成两次均退出 0，生成物无漂移，`go.sum` 复核为固定上游 blob。Backend `go build ./...`、`go build -tags=embed ./...` 通过；`golangci-lint v2.13` 在 Go 1.27 下以 `--new-from-rev=HEAD` 检查为 `0 issues`；`internal/service` 排除 `TestPluginPackageInstaller` 后全包通过（117.237s），完整套件仅有上述明确保留问题。Frontend pnpm 9.15.9 下 lint、typecheck、完整 Vitest 273/273 files、1940/1940 tests，以及 production build（1070 modules）全部通过。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 并追加本条；覆盖 0.1.183 架构、Go 1.27、CN provider、Channel Monitor quota、Plugin、Responses input tokens、migrations 224-230 和安全边界。Wiki 图谱在审核快照前刷新。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff`，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-09-01 main sync (v0.1.185; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10185_merge_sub2api_185` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `48b74c5d55ac4544cfef47411ac0cf1194c33859`（任务开始时最新本地 `main`；刷新后与 `github/main` 一致） |
| Merge base | `7634e3c23b5b9afc588c37b170820f63f1d41bbb`（上游 v0.1.183） |
| Upstream head / second parent | `a2fb09260a955676f99cdc92f05469febee82a08` |
| Merge commit | **待用户审核，尚未创建；当前 `MERGE_HEAD=a2fb09260a955676f99cdc92f05469febee82a08`** |
| Upstream version / delta | 固定 SHA 的 `backend/cmd/server/VERSION` 为 `0.1.185`。从 merge base 到固定上游共 196 commits、370 files、`+22665/-1995`；不以标签、版本口述或更晚 upstream HEAD 替代该精确边界。 |
| Conflict files | `backend/ent/user.go`; `backend/internal/handler/admin/user_handler.go`; `backend/internal/handler/dto/settings.go`; `backend/internal/server/routes/admin.go`; `backend/internal/service/admin_service.go`; `backend/internal/service/admin_user.go`; `backend/internal/service/settings_view.go`; `backend/internal/service/user.go`; `frontend/src/components/account/CreateAccountModal.vue`; `frontend/src/components/admin/usage/__tests__/UsageFilters.spec.ts`; `frontend/src/components/keys/UseKeyModal.vue` |
| Conflict handling | 11 个文本冲突按三方语义解决。用户链同时保留本地 `sub_admin` / `admin_permissions` 与上游 `restrict_public_groups`，并将权限、allowed groups 和公开分组限制变化都纳入 API Key auth cache 失效；设置 DTO/视图及 admin routes 同时保留本地 RequestArchive/RequestIntercept、Prompt Risk、Token Analysis、组织用量、并发 preset 入口与上游 OpenAI image cooldown 等新增设置；`CreateAccountModal` 保留本地 OpenAI-compatible provider preset，并接入上游智谱 team/model sync 与浏览器时区合同；`UsageFilters` 同时保留 sub-admin 限制与上游 native compaction 过滤。`UseKeyModal.vue` 属真实重叠功能，最终 blob 精确采用上游 routed Codex catalog / `OpenAI` provider 实现；自动合并测试遗留的两处旧 `xunyou` 断言仅按已采用的上游合同改为 `OpenAI`，未修改生产逻辑。 |
| Semantic overlap review | 三方路径集合为 local 515、upstream 370、both 75、only-local 440、only-upstream 295。在 wiki/ledger 收尾前的冲突解决快照中，295 个 only-upstream 索引 blob 等于固定上游，440 个 only-local 索引 blob 等于第一父，均 0 mismatch；随后只按项目规则更新 6 页 wiki、2 个 Wiki 图谱文件和本 ledger。11 个冲突与其余 64 个自动合并路径完成逐文件和非平凡新增行深扫；除 Ent 生成字段序号/容量、格式重排、UseKey 重叠实现替代及上述两处测试合同适配外，未发现本地独有调用链或上游增量丢失。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件在当前索引中 24/24 保留、零删除；除本 ledger 追加外其余 feature 文档不改。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset、quota flusher 和 reasoning-only failover 均保留；功能真正重叠处采用上游实现。 |
| Upstream behavior | 合入按 API Key 分组生成的 Codex routed model catalog 与鉴权 catalog 下载、请求值/最终转发值双 reasoning effort 口径、native compaction v2 用量标记和过滤、用户级公开分组限制、数据驱动长上下文阶梯、`pricing.override_file` 字段级浅合并，以及 PostgreSQL `57P03` / `08*` 短暂启动错误的有界重试。新增三个独立 `231_*` migrations：native compaction、requested reasoning effort、user restrict public groups。 |
| Upstream / baseline issue boundary | Backend 全量中的 `TestForwardStreaming_ServiceTierPropagatedToResult` 因固定上游新增 TTFT settings 读取与旧测试 stub 不兼容，panic `unexpected GetMultiple call`；固定上游目标可复现，按“仅解决冲突、不修上游 bug”要求保持不改。本地第一父既有 `/api/v1/auth/me` golden 少 `admin_permissions:null` 的差异同样保留。Cyber policy integration 的 1 秒条件曾偶发失败，fresh `GOTMPDIR` 精确复跑通过；需要 PostgreSQL 的 integration 因本机 Docker 不可用而 skip，不记为通过。 |
| Verification | Backend v0.1.185 focused tests 与本地 features 核心回归通过；`go build ./...`、`go build -tags=embed ./...`、`go mod tidy -diff` 均退出 0；`golangci-lint v2.13 --new-from-rev=HEAD` 为 `0 issues`。Frontend 首轮全量测试暴露上述两处旧 provider 断言，合同适配后 `UseKeyModal.spec.ts` 20/20 通过；最终 lint、typecheck、完整 Vitest 278/278 files、1999/1999 tests、production build 1072 modules 均通过。索引无 unmerged 文件或冲突标记，`git diff --cached --check` 与工作树 diff check 通过。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 并追加本条。Wiki 图谱刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved，source hash 与当前 Wiki 一致；`tools\check-understand-status.cmd -AllowDirtyWiki` 返回 READY。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff`，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-09-02 main sync (v0.2.0; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10200_merge_sub2api_200` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `ba4fdebb4b01c0088d387f2b649c46c38ef7b707`（任务开始时最新本地 `main`，与 `github/main` 一致） |
| Merge base | `a2fb09260a955676f99cdc92f05469febee82a08`（上游 v0.1.185） |
| Upstream head / second parent | `5097b31457e6dc9f49e5f5c9c72b925ce79543b3` |
| Merge commit | **待用户审核，尚未创建；当前 `MERGE_HEAD=5097b31457e6dc9f49e5f5c9c72b925ce79543b3`** |
| Upstream version / delta | 固定 SHA 的 `backend/cmd/server/VERSION` 为 `0.2.0`。从 merge base 到固定上游共 60 commits、148 files、`+4926/-543`；不以标签、版本口述或更晚 upstream HEAD 替代该精确边界。 |
| Conflict files | 无文本冲突。`git merge --no-commit --no-ff` 自动合并完成，`git ls-files -u` 为空。 |
| Conflict handling | 26 个双方修改路径完成三方语义审查；功能真正重叠处采用上游实现，本地独有能力继续保留。仅有两项必要合同同步：按上游扩展后的 reasoning effort mapping schema 连续生成 Ent，最终只留下生成注释同步；本地 large-request 测试按 0.2.0 API Key Chat 租户隔离 cache identity 合同，把 `prompt_cache_key` 旧“不存在”断言改为“存在”。未修改额外生产逻辑，未修复上游自身问题。 |
| Semantic overlap review | 上游增量 148 files 中 26 个 both-modified 路径按 Ent/schema、分组策略、API Key cache、网关转发、计费、前端分组/渠道/模型广场分组审查；新增 OpenAI Fast、reasoning effort 映射和渠道 cache-write 定价均与本地横切能力并存。Ent 连续生成两次稳定，未发现本地独有调用链或上游增量丢失。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件在当前工作树中 24/24 保留、零删除；除本 ledger 追加外其余 feature 文档不改。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、large-request compaction、quota flusher 和 reasoning-only failover 均保留；功能真正重叠处采用上游实现。 |
| Upstream behavior | 合入 OpenAI/Composite 分组强制 Fast 与 Fast 免费计费、按模型精确名/前缀/后缀限定的 reasoning effort 映射及超限降档/拒绝、渠道 1 小时 cache-write 价格、Kimi 原生 Responses、OpenAI API Key Chat 兼容路径的租户隔离 cache identity，并补充 Claude Fable 5.1 与多项网关边界修正；新增 migrations `232_channel_cache_write_1h_pricing.sql`、`232_group_force_openai_fast.sql`、`232_group_reasoning_effort_over_limit.sql`、`233_group_free_openai_fast.sql`。 |
| Upstream / baseline issue boundary | Windows backend default、unit、integration 全量均稳定复现 4 个 `TestPluginPackageInstaller*` 在保存插件包时 `rename ... The process cannot access the file because it is being used by another process`；相关实现和测试在第一父、固定上游及当前结果中的 blob 完全一致，按要求不修改。default 另有 `TestRecordCyberPolicyEvent_RuntimeSnapshotRefreshFailureKeepsStaleScope` 的 1 秒条件偶发未满足，fresh `GOTMPDIR` 精确重跑及随后 unit 全量均通过。unit 仍有第一父既有 `/api/v1/auth/me` golden 少 `admin_permissions:null` 的差异。integration 另有 17 个按既有前置条件 skip：Docker 未启用、Windows 无 symlink 权限，以及未提供 Prompt Audit Redis/PostgreSQL、TLS capture、OpenAI API Key、本地插件包等显式环境。以上只记录，不修上游或基线问题。 |
| Verification | Backend focused 回归通过；default 全量除上述 4 个 Plugin 文件锁和一次 cyber 时序波动外完成，cyber 精确复跑通过；unit 除 4 个 Plugin 文件锁及 `auth/me` 既有 golden 外完成；integration 除 4 个 Plugin 文件锁与 17 个前置条件 skip 外完成。`go build ./...`、`go build -tags=embed ./...`、`go mod tidy -diff` 均退出 0；CI 同版 `golangci-lint v2.13.0`（Go 1.27.0）执行 `--new-from-rev=HEAD` 为 `0 issues`。Frontend focused 9 files / 116 tests、lint、typecheck、完整 Vitest 280/280 files、2020/2020 tests、production build 1074 modules 均退出 0。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`，同步 5 个受影响组件 README 并追加本条。Wiki 图谱刷新为 33 nodes / 67 edges、8 layers、7 tour steps、49 wikilinks、0 unresolved，source hash `1576bbab0226` 与当前 Wiki 一致；`tools\check-understand-status.cmd -AllowDirtyWiki` 返回 READY。 |
| Approval / delivery | 最终 staged snapshot 为 162 files / `+5038 -562`，0 unstaged、0 untracked、0 unmerged；`git diff --cached --check` 通过，`MERGE_HEAD` 精确等于固定目标。保持 `git merge --no-commit --no-ff`，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-09-07 main sync (v0.2.1; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10201_merge_sub2api_201` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `cee4a36304180a41d2749bbfafb60b01ca9242e0`（任务开始时本地 `main`） |
| Merge base | `5097b31457e6dc9f49e5f5c9c72b925ce79543b3`（上游 v0.2.0） |
| Upstream head / second parent | `ab99d56e9626e6cd731592dae8553c9758a0efa2` |
| Merge commit | **待用户审核，尚未创建；当前 `MERGE_HEAD=ab99d56e9626e6cd731592dae8553c9758a0efa2`** |
| Upstream version / delta | 固定 SHA 的 `backend/cmd/server/VERSION` 为 `0.2.1`。从 merge base 到固定上游共 82 commits、297 paths、`+12622/-1033`；不以标签、版本口述或更晚 upstream HEAD 替代该精确边界。 |
| Conflict files | `backend/internal/handler/concurrency_error_response.go`; `backend/internal/handler/gemini_v1beta_handler_test.go`; `frontend/src/components/account/CreateAccountModal.vue` |
| Conflict handling | 并发错误响应采用上游四元组及 queue/concurrency code，同时保留本地 `ConcurrencyCacheError` 为 `server_error` 并补空 code；Gemini 测试合并上游自定义模型列表与本地路由/降级/缓存失败覆盖；账号弹窗 reset 同时保留本地 compatible provider 与上游 upstream request-id 状态。未修改其它生产逻辑，未修复上游自身问题。 |
| Semantic overlap review | 三方路径集合为 local 515、upstream 297、both 50；3 个文本冲突已解决，自动合并的网关、计费、服务、Ent、前端和迁移路径按职责抽查。功能真正重叠处采用上游实现，本地独有调用链和权限边界继续保留。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件在当前索引中 24/24 保留、零删除；除本 ledger 追加外其余 feature 文档不改。RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、large-request compaction、quota flusher 和 reasoning-only failover 均保留。 |
| Upstream behavior | 合入 Codex pinned-account/model manifest、GPT-6 Astra/ultrafast capability sync、usage log upstream request ID、OpenAI 生图 URL 到 `b64_json` 回填、定价文件热重载、Anthropic reasoning pricing、上游错误归因、WS replay/加密内容 lineage、会话槽释放和 Gemini custom model list；新增 migrations `232_add_usage_log_upstream_request_id.sql`、`233_add_usage_log_upstream_request_id_index_notx.sql`、`234_channel_max_reasoning_effort_multiplier.sql`、`234_group_codex_models_manifest_config.sql`。 |
| Upstream / baseline issue boundary | 后端完整 `go test ./... -count=1 -p 1` 仅 `internal/service` 的 4 个插件安装器用例因 Windows 临时目录 rename 文件锁失败：`TestPluginPackageInstallerInstallUnsignedDevelopmentPackage`、`TestPluginPackageInstallerAllowsRepeatedIdenticalUpload`、`TestPluginPackageInstallerVerifiesTrustedSignature`、`TestPluginPackageInstallerKeepsHostVersionMismatchDisabled`；单独精确重跑复现同一 `The process cannot access the file because it is being used by another process`。前端完整 Vitest `282` 个文件 / `2052` 个测试仅 `HelpTooltip > keeps a hover tooltip open while the pointer moves between the trigger and the tooltip` 失败。两类问题均按“仅解决冲突、不修上游 bug”要求保留，不修改生产代码或测试。 |
| Verification | `git ls-files -u` 为空、`git diff --cached --check` 通过、`MERGE_HEAD` 精确等于固定目标、24/24 `docs/features` 保留。Ent/Wire 连续生成成功且无漂移；`go build ./...`、`go build -tags=embed ./...` 通过；完整 Go 测试除上述 4 个插件安装器锁失败外其余包通过，排除该测试族的 `internal/service` 全包通过。Frontend lint、typecheck、production build（1078 modules）通过；完整 Vitest `281/282` files、`2051/2052` tests 通过。Wiki 图谱刷新为 33 nodes / 67 edges / 49 wikilinks / 0 unresolved；状态检查因本次 merge 尚未提交和 Wiki 改动为预期 `PARTIAL`。 |
| Documentation | 已更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 并追加本条；Wiki 图谱已刷新并通过结构校验。 |
| Post-review semantic correction | 复核确认 `HelpTooltip.vue` 的失败不是上游 bug，而是自动合并将上游 `useTemplateRef('trigger'/'tooltip')` 与本地旧 `ref(null)` 错配造成的回归。已恢复固定上游的模板 ref 绑定；窄测 `3/3`、完整 Vitest `283/283 files` / `2052/2052 tests`、typecheck 和 production build（1078 modules）均通过。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff`，等待用户审核；当前未 commit、未 push、未创建 PR、未部署。 |

## 2026-09-09 PR #6869 supplement (awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10203_merge_sub2api_203` |
| Pull request | `Wei-Shaw/sub2api#6869`（open，base `main`，head `codex/fix-heartbeat-envelope-fields`） |
| PR head | `a0babc93dd17becdb66507e92ede18f5bde38d9c`（`fix(openai): accept full heartbeat bootstrap envelopes`） |
| PR base | `270eac6973049fe1b50eb75560a74a029e82884c`，已存在于当前 `MERGE_HEAD` 的上游 0.2.3 合并边界 |
| Application | 当前分支已有未提交 `MERGE_HEAD=270eac...`，因此对 PR head 相对 base 的 2 文件精确补丁执行三方预检并叠加到现有索引；未覆盖本地冲突解决，也未使用 GitHub 临时 merge ref `8fc9624383d10e459bef057751936fe15c36f521` 作为第二父。 |
| Changed paths | `backend/internal/handler/openai_gateway_handler.go`; `backend/internal/handler/openai_automation_bootstrap_test.go` |
| Behavior | heartbeat envelope 允许严格闭集的 `automation_id`、RFC3339 `current_time_iso` 和非空 `instructions` 字段，拒绝重复/属性/namespace/嵌套/缺字段形态；保留 call_id、previous_response_id、namespace guard，归一化保持幂等。 |
| Verification | PR 补丁三方预检干净；`go test ./internal/handler -run TestNormalizeCodexAutomationBootstrap -count=1 -p 1` 通过。当前仍无 unmerged 文件、无 unstaged/untracked PR 文件。 |
| Approval / delivery | PR 内容已暂存到现有 0.2.3 review snapshot；未 commit、未 push、未创建 PR、未部署，等待用户审核后统一创建 merge commit。 |

## 2026-09-09 main sync (v0.2.3; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10203_merge_sub2api_203` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `f759315a8738c747f4e92970ed08698ead51be12`（任务开始时本地 `main`，版本 `0.2.1`） |
| Merge base | `ab99d56e9626e6cd731592dae8553c9758a0efa2`（上游 v0.2.1） |
| Upstream head / second parent | `270eac6973049fe1b50eb75560a74a029e82884c` |
| Merge commit | **待用户审核，尚未创建；当前 `MERGE_HEAD=270eac6973049fe1b50eb75560a74a029e82884c`** |
| Upstream version / delta | 固定 SHA 的 `backend/cmd/server/VERSION` 为 `0.2.3`。从 merge base 到固定上游共 178 commits、491 paths、`+20305/-2743`；不以标签、版本口述或更晚 upstream HEAD 替代该精确边界。 |
| Conflict files | `backend/internal/handler/wire.go`; `backend/internal/server/routes/gateway.go`; `frontend/src/views/admin/__tests__/GroupsView.columnSettings.spec.ts` |
| Conflict handling | Wire 同时保留本地 `UserConcurrencyPreset`/组织用量/Token Analysis/RequestIntercept/Prompt Metrics provider，并采用上游 `NewGroupHandlerWithConfig`；gateway routes 采用上游 `GroupModelAllowlist`、root alias helper 与 `/responses/input_tokens` 分流，保留本地 RequestArchive/RequestIntercept，确保 Responses subpath guard 先于拦截；GroupsView 测试同时保留 `getModelAllowlistCandidates` 与 live capability mock。未修改冲突外上游业务逻辑，未修复上游自身问题。 |
| Semantic overlap review | 三方路径集合为 local 513、upstream 491、both 64、only-local 449、only-upstream 427。64 个双方修改路径按 Ent/Wire、网关/Responses、计费、配置、管理 API、前端账号/设置/分组逐项抽查；生成物从源文件连续生成两次无漂移。旧 `models_list_config.go`、`group_models_list.go` 与上游 `model_allowlist` 功能真正重叠，采用上游实现；其余本地独有路径保持第一父内容。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件在当前索引中 24/24 保留、零删除；RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、large-request compaction、用户并发 preset、quota flusher 和 reasoning-only failover 均保留。 |
| Upstream behavior | 合入 `model_allowlist` 迁移/修复（235/236）、MiniMax 平台（237）、simple-mode group boundary、Grok media eligibility、Ollama Cloud/DeepSeek 输出上限、OpenAI mixed/Astra Ultra catalog、Channel Monitor 用户排行隐藏、Redis channel cache invalidation、HTTP/2 长流 keepalive、client disconnect/WS pending-turn 处理、proxy fallback/backup 与支付/i18n/拖拽页面更新。 |
| Upstream / baseline issue boundary | Go `internal/repository` 的 `TestPgDumperHoldsMigrationLockThroughReaderClose`、`TestPgDumperReleasesMigrationLockWhenProcessFails`、`TestPgDumperReportsUnlockFailureAndDiscardsConnection` 因 Windows 环境缺少 `sh.exe`（并触发 mock unlock 预期差异）失败；前端 `localeKeyCompleteness` 缺 `common.startDate/endDate/testing`、`ChannelMonitorView.grok` 仍期望 8 个 provider、`GroupsView.codexManifest` 与 `SubscriptionsView.userUsageLink` 未安装 Pinia，共 6 个测试失败。上述均与固定上游/测试装配或环境有关，按“仅解决冲突”要求不修改。 |
| Verification | `git ls-files -u` 为空；Ent/Wire 连续生成两次退出 0 且哈希无漂移；gateway routes 聚焦测试通过；`go build ./...` 与 `go build -tags=embed ./...` 通过。完整 Go 测试除上述 3 个 `backup_pg_dumper` 环境失败外通过；前端 lint、typecheck、`cmd.exe /c node_modules\\.bin\\vite.cmd build`（1079 modules）通过；完整 Vitest 292/296 files、2159/2165 tests 通过。`pnpm run build` 被同一上游 locale completeness 前置测试阻断；`go mod tidy -diff` 仅显示固定上游 `go.sum` 中若干未使用旧校验和/新增 `xxh3` 的整理差异，本轮不改依赖元数据。`git diff --cached --check` 仅报告上游新增 `instructions_gpt6_astra.txt` 的尾随空格，未改动该上游文件。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 并追加本条；Wiki 图谱未在本轮刷新，待用户审核/提交后按仓库规则刷新。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff`，等待用户审核；当前未 commit、未 push、未创建 PR、未部署。 |

## 2026-09-09 main sync (v0.2.4; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10204_merge_sub2api_204` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `f6bce5db1cda145f838bc8fa67b7c8dd90f6b0bd`（任务开始时本地 `main`，与 `github/main` 一致） |
| Merge base | `270eac6973049fe1b50eb75560a74a029e82884c` |
| Upstream head / second parent | `98d86915becae9fe9491a91ffc6defd5235c8d2b` |
| Merge commit | **待用户审核，尚未创建；当前 `MERGE_HEAD=98d86915becae9fe9491a91ffc6defd5235c8d2b`** |
| Upstream version / delta | 固定 SHA 的 `backend/cmd/server/VERSION` 为 `0.2.4`。从 merge base 到固定上游共 3 commits、19 paths、`+336/-10`；不以标签、版本口述或更晚 upstream HEAD 替代该精确边界。 |
| Conflict files | **无文本冲突**；三方预演和实际 `git merge --no-commit --no-ff` 均自动完成。双方修改路径为 `README_CN.md`、`backend/internal/service/openai_codex_transform.go`。 |
| Conflict handling | `README_CN.md` 保留本地部署/赞助文档并纳入上游 GPT Image 2.5 说明；`openai_codex_transform.go` 保留本地 `SupportsOpenAIReasoningEffort` 与上游 `openAIImagesResponsesMainModelValue()` 主控模型选择。17 个仅上游路径与 exact target blob 一致，未为通过测试改写上游业务逻辑。 |
| Semantic overlap review | 上游增加 GPT Image 2.5 Flare/Sunburst、日期快照、OAuth/Setup Token 生图 Responses 主控和 `SUB2API_IMAGES_MAIN_MODEL`、图片输入 token usage、2.5 fallback pricing、Compose 透传及前端白名单；真正重叠的图片模型/主控行为采用上游实现。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件在当前索引中 24/24 保留、零删除；RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、并发预设、compatible cache usage、默认 reasoning effort、quota flusher 和 reasoning-only failover 均保留。 |
| Upstream / baseline issue boundary | default/unit 全量均复现 3 个 `backup_pg_dumper` 用例因 Windows PATH 缺少 `sh.exe` 的环境失败；unit 另复现第一父已有 `GET /api/v1/auth/me` golden 未包含 `admin_permissions:null` 的差异。完整 Vitest 复现第一父已有 4 个失败：Channel Monitor provider 数量旧断言 1 个，Groups/Subscriptions 未装 Pinia 3 个。以上文件均未被本轮上游增量修改，按用户要求只记录、不修复。 |
| Verification | GPT Image 2.5 / 生图 / 定价专项 Go 测试通过；default/unit 除上述边界外其余包通过，排除已知失败的 repository/server 包重跑通过；integration 全量通过；Go normal/embed build、`golangci-lint v2.13.0 --new-from-rev=HEAD`（0 issues）通过。前端 lint/typecheck、模型白名单 `16/16`、production build（1079 modules）通过；完整 Vitest `293/296 files`、`2161/2165 tests`。`go mod tidy -diff` 仅报告固定基线 `go.sum` 的旧校验和清理与 `xxh3` 补齐差异，本轮不改依赖元数据。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md`；当前交付记录位于 `docs/delivery/2026-09-09-sub2api-v0.2.4-sync/`。Wiki 图谱刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved，状态 READY。 |
| Approval / delivery | 最终 staged snapshot 为 34 files / `+755/-27`，0 unstaged、0 untracked、0 unmerged；24/24 features 保留，`git diff --cached --check` 通过。保持 `git merge --no-commit --no-ff`，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |

## 2026-09-10 PR #6924 supplement (awaiting review)

| Item | Value |
|---|---|
| Integration branch / baseline | `feature/hy/10204_merge_sub2api_204@2398cc00df1eb15876e05504131775af13ba374e`；该提交已包含上游 `0.2.4` merge，任务开始时与本地 `main`、`github/main` 及远端同名分支一致。 |
| Pull request | `Wei-Shaw/sub2api#6924`，title `fix: validate Codex User-Agent before identity parsing`，状态 OPEN / MERGEABLE；GitHub `mergeStateStatus=UNSTABLE`，当前仅 CLA check SUCCESS，未提供完整后端 CI。 |
| PR base / head | base `98d86915becae9fe9491a91ffc6defd5235c8d2b`；head `4e5632c3e32f9a8a5150c44e8a7f46efe7fc2688`。仅合入 PR head，不使用临时 merge ref `df3a1b1f7f49cf78cc769c58ce2cb53e0c317e63`。 |
| Merge commit | **待用户审核，尚未创建；当前 `MERGE_HEAD=4e5632c3e32f9a8a5150c44e8a7f46efe7fc2688`**。 |
| Changed paths | `backend/internal/pkg/openai/request.go`; `backend/internal/pkg/openai/request_ua_validation_test.go`; `backend/internal/service/openai_codex_identity.go`; `backend/internal/service/openai_ua_validation_test.go`。 |
| Behavior | `PairCodexClientIdentity` 在 trim/identity 解析前使用 `httpguts.ValidHeaderFieldValue` 校验原始 User-Agent，并显式拒绝 CR/LF；NUL、DEL、控制字节或换行均不能贡献 originator/version/suffix。非法 canonical resolver 或 candidate 统一回退内置官方 UA/版本；transparent policy、随机 UA、安装/session ID、配置、依赖及 HTTP/WS 共用 identity 结构不变。 |
| Conflict handling | 三方路径集合为 local 520、PR 4、both 0；预演与实际 `git merge --no-commit --no-ff upstream/pr-6924-head` 均无文本冲突。4/4 结果 blob 与 PR head 一致，未修改 PR 生产实现或测试。 |
| Local features | 24 个 tracked `docs/features` 文件全部保留、零删除；PR 不触碰 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、并发预设、compatible cache usage、默认 reasoning effort、quota flusher 或 reasoning-only failover。 |
| Verification | UA/identity 精确过滤测试通过；`internal/pkg/openai` 与 `internal/service` default/unit 通过。一次未排除测试的 service 全包运行触发第一父已有 cyber-policy 1 秒时序波动，fresh `GOTMPDIR` 精确复跑通过，排除该用例后的完整 service 通过。Go normal/embed build、golangci-lint v2.13.0（0 issues）通过；`go mod tidy -diff` 仅复现 0.2.4 基线 `go.sum` 整理差异，未改文件。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `ops.md`, `security-and-reliability.md`，同步现有 0.2.4 delivery 文档并追加本条；Wiki 图谱刷新为 33 nodes / 67 edges、49 wikilinks、0 unresolved，状态 READY。 |
| Approval / delivery | 最终 staged snapshot 为 17 files / `+176/-24`，0 unstaged、0 untracked、0 unmerged；24/24 features 保留，`git diff --cached --check` 通过。保持 PR head 的未提交 merge，等待用户审核；未 commit、未 push、未创建本地 PR、未部署。 |

## 2026-09-16 main sync (v0.2.5; awaiting review)

| Item | Value |
|---|---|
| Integration branch | `feature/hy/10205_merge_sub2api_205` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `4c3362577a3fb76f0b0f02ea9e62c53dfb8d69d3`（任务开始时本地 `main`，刷新后与 `github/main` 一致） |
| Merge base | `4e5632c3e32f9a8a5150c44e8a7f46efe7fc2688` |
| Upstream head / second parent | `881f3202694c6bc932446931a30c27d9675178b9` |
| Merge commit | **待用户审核，尚未创建；`MERGE_HEAD=881f3202694c6bc932446931a30c27d9675178b9`** |
| Upstream version / delta | 固定目标的 `backend/cmd/server/VERSION=0.2.5`；相对 merge base 为 196 commits、443 paths，双方修改 66 paths；不以之后的上游 HEAD 替代该 SHA。 |
| Conflict files | `backend/cmd/server/wire_gen.go`; `backend/internal/config/config.go`; `backend/internal/handler/admin/idempotency_helper.go`; `backend/internal/service/idempotency.go`; `deploy/config.example.yaml`; `frontend/src/App.vue`; `frontend/src/api/admin/subscriptions.ts`; `frontend/src/components/account/CreateAccountModal.vue`; `frontend/src/components/layout/__tests__/AppSidebar.spec.ts`; `frontend/src/views/admin/SubscriptionsView.vue`（三方预演与实际合并均为 10 个文件；其中 Wire 为生成物）。 |
| Conflict handling | 配置保留本地默认 reasoning/archive/intercept，compact 默认与示例采用上游 `gpt-5.5`；幂等 helper/service 同时保留本地按筛选重置的 `AtomicSuccess` 事务和上游批量动作的 `ExecutionTimeout`/lease，失败标记继续使用本地有界独立 context；账号创建弹窗保留本地 OpenAI-compatible provider preset，adaptive base URL 条件采用上游多协议判定；`App.vue` 合并权限拒绝后的子管理员恢复与订阅 feature-flag 轮询；订阅 API/View 保留本地组织筛选/按筛选重置，同时纳入上游选中行批量动作；Sidebar 测试保留两侧断言。Wire 从 provider source 连续生成，不手改最终产物。 |
| Semantic overlap review | 66 个双方修改路径按 Ent/Wire、网关/计费/认证、订阅幂等/管理、前端账号/路由/开关和 i18n 审查。自动合并发现三处必要适配：(1) 本地 `subscriptionHandlerService` 窄接口缺上游 `BulkSubscriptionAction` 签名，仅补签名；(2) 上游批量订阅 UI 对本地子管理员可见，把批量选择/工具栏/弹窗/命令 guard 收口为完整管理员（`authStore.isAdmin` 严格 `role === 'admin'`），保留后端未知写路由默认拒绝——后端 `CanAccessAdminRoute` 为默认拒绝白名单，`POST /subscriptions/bulk-action` 不在 sub_admin 规则内，本地 `reset-daily-filtered` 仍在；(3) 上游新增的 `SubscriptionsView.bulkActions.spec.ts` 未 mock `@/stores/auth` 也未装 Pinia，而合并后组件因本地 `useAuthStore` 需要它，故按本地既有范式（`SubscriptionsView.spec.ts`）补 `authState` + `vi.mock('@/stores/auth')`，其中 `isAdmin` 必须为 `true`：它同时决定批量工具栏是否渲染，以及 `loadGroups()` 走已 mock 的 `groups.getAll()` 而非未 mock 的 `subscriptions.searchGroups()`。此为合并接线，不属于修上游。其它独有本地行为不做大块 ours/theirs 覆盖。 |
| Local features | 合并前 24 个 tracked `docs/features/` 文件全部保留，除追加本记录外其余 23 个未改。RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、默认 reasoning effort、compatible cache/参数过滤、large-request compaction、并发预设、quota flusher 和 reasoning-only failover 继续存在；真正重叠的 compact 默认模型采用上游版本。 |
| Upstream behavior | 合入 OpenCode Go/Zen 平台与按模型原生协议、单模型查询、站点充值/订阅模式、按项事务的批量订阅动作、图片直转/图片缓存读取用量、Ollama 429 异步 probe、OpenAI WS 生命周期修正、无限额平台配额行清理；新增两个独立 `238_*` migration。 |
| Upstream / baseline issue boundary | `TestOllamaProbeCallback_StaleLongDoesNotOverrideNewShort` 为 **flaky 而非确定性失败**：三次精确复跑结果为 1 通过 / 2 失败（stale long reset 通过 CAS）。测试将 `newShort` 设为 `now+5s`，而 `handle429` 已调度 gen@5s，CAS 结果取决于亚毫秒时序。`ratelimit_service.go`、`ratelimit_service_ollama_429.go` 与对应测试索引 blob 与固定上游完全一致 → 上游固有，本轮只记录等待上游修复；**按 flaky 跟踪**，避免其在 CI 静默转绿后掩盖后续回归。Go default 的 3 个 `backup_pg_dumper` 用例因 Windows 缺少 `sh.exe` 失败：依赖来自测试自身硬编码的 `exec.CommandContext(ctx, "sh", "-c", ...)`（5 处），生产 `backup_pg_dumper.go` 只调 `psql` 不经 shell，且该测试与实现文件 base/第一父/上游/index 四方 blob 一致，与本次合并无关（在 PATH 含 `sh.exe` 的 Git Bash 下 7 个用例全通过）。unit 另有第一父 `/auth/me` `admin_permissions:null` golden 差异：合并未触碰该 golden 块，本地独有 `dto.User.AdminPermissions` 无 `omitempty`，第一父即不匹配。前端完整 Vitest 失败自 12 降至 **8**：其中**批量订阅测试 4 个属于本次合并引入、已修**（详见下一行 Semantic overlap review）——该 spec 在目标上游自身为绿，上游 `SubscriptionsView.vue` 无 Pinia 依赖，仅在叠加本地 `useAuthStore` 后才失败，**不应归因为目标上游问题**；剩余 8 个为既有问题，均不修：Channel Monitor 旧 provider 数量断言 1 个（spec 与组件四方 blob 一致）、`GroupsView.codexManifest` 1 个（`GroupsView.vue` 的 `useAuthStore` 在 merge base 即存在）、`SubscriptionsView.userUsageLink` 6 个（本地版同样缺 `@/stores/auth` mock，第一父即红）。本机 `golangci-lint v2.9.0` 由 Go 1.26 构建，拒绝加载 Go 1.27 配置；`go mod tidy -diff` 只提示既有/目标 `go.sum` 的旧传递校验和与 `xxh3`，未改依赖元数据。按用户限定不修上游或第一父问题。 |
| Verification | 聚焦 Go handler/admin、routes、service 通过；Ent/Wire 两轮生成成功且关键产物 SHA256 一致；normal/embed `go build -p 1 ./...` 均退出 0。Go default 全量除 3 个 Windows backup 用例外其余包通过；unit 除这 3 个、第一父 `/auth/me` golden 和目标上游 Ollama CAS 用例外其余包通过，service 排除固定上游用例全包、repository/server 排除已知基线用例全包复跑通过；integration 全量退出 0。前端 lint/typecheck、24/24 权限/Sidebar 窄测、production Vite build（1089 modules）退出 0。补 auth mock 前完整 Vitest 为 309/313 files、2346/2358 tests；补后为 **310/313 files、2351/2359 tests**（`SubscriptionsView.bulkActions.spec.ts` 单跑 4/4 通过，`eslint` 与 `vue-tsc --noEmit` 均退出 0，无新增失败）。`git ls-files -u` 为空，24/24 features 索引保留；cached/worktree whitespace 检查通过。 |
| Documentation | 更新 `llm-wiki/wiki/README.md`, `backend.md`, `frontend.md`, `ops.md`, `data-and-domain.md`, `security-and-reliability.md` 和受影响组件 README，追加本条。 |
| Approval / delivery | 保持 `git merge --no-commit --no-ff` 等待审核；未 commit、未 push、未创建 PR、未部署。审核后新增两处工作区改动需一并 `git add` 后再提交，否则会漏出合并 commit：`frontend/src/views/admin/__tests__/SubscriptionsView.bulkActions.spec.ts`（+9 行 auth mock）与本文件。 |


## 2026-09-18 main sync (v0.2.6; awaiting review)

| Item | Value |
| --- | --- |
| Integration branch | `feature/hy/10206_merge_sub2api_206` |
| Upstream remote / branch | `upstream` -> `https://github.com/Wei-Shaw/sub2api.git`; `main` |
| Base before merge / first parent | `5ec57e4fc51a9052e8812f4cb925565c984856cc`（任务开始时本地 main，与 GitHub main 一致） |
| Merge base | `881f3202694c6bc932446931a30c27d9675178b9` |
| Upstream head / second parent | `8b69738d782ccaa7fd26511e1cca26ba8d1b58db`；固定 VERSION 为 `0.2.6` |
| Merge commit | **待用户审核，尚未创建；当前 MERGE_HEAD 为上述固定上游 SHA** |
| Upstream delta | 60 commits、132 paths、`+4836/-304`；双方修改 31 paths，仅本地修改 495 paths，仅上游修改 101 paths。 |
| Conflict files | `.gitignore`; `backend/go.mod`; `backend/cmd/server/wire_gen.go`; `backend/internal/service/setting_service.go`（预演与实际合并均为 4 个文本冲突）。 |
| Conflict handling | gitignore 合并双方文档例外；go.mod 沿上游依赖新版本并保留本地 x/sys、x/text 直接依赖；SettingService 保留 onRiskControlUpdate 并添加上游 ticket caches；Wire 从合并后的 provider source 生成，保留本地 handlers/后台任务并注入 SettingService、加入 ticket harvester cleanup。未额外修复上游或第一父业务/测试问题。 |
| Semantic overlap review | 31 个双方修改路径逐项记录在交付报告。代码处理结束时 495 个仅本地路径与第一父一致、101 个仅上游路径与固定上游一致，49 个仅上游测试原样保留；后续只补知识文档。真正重叠的 Gemini 模型发现、严格 Chat role 规范化等沿上游实现。 |
| Local features | 原有 24 个 tracked docs/features 文件全保留，23 个内容未改，本文件仅追加；RequestArchive/RequestIntercept、Prompt Metrics/Risk/LLM judge、Token Analysis、组织用量、子管理员、并发预设、quota flusher、compatible usage/参数/schema 清洗、默认 reasoning、大请求保护与 reasoning-only failover 均保留。 |
| Upstream behavior | 默认关闭的 Codex ticket 生命周期、热开关/代理及管理摘要；Gemini/Antigravity 混合模型；DeepSeek Responses tool output media；取消后 affinity 写入；暂停调度账号 token refresh；兑换历史分页、分组用量 SQL 优化及支付/通用组件交互修正。本轮无 SQL migration 或 Ent schema 变更。 |
| Verification | Wire 两轮生成无漂移；聚焦 Go、normal/embed build、go mod tidy -diff、增量 golangci-lint v2.13.0（0 issues）通过。Go default/unit 完整执行；default 仅 3 个 sh.exe 环境失败，修正独立进程 PATH 后 repository default/unit 全包通过；unit 另有 auth/me golden 和 Ollama CAS 两类既有失败。integration 退出 0，但显式跳过 17 个测试，repository 因 Docker 缺失整包未执行，不等同于真实数据库集成全绿。前端 lint/typecheck/build（1089 modules）通过；Vitest 325/326 files、2422/2428 tests，6 个订阅 Pinia 装配失败。 |
| Issue provenance | 订阅 6 个失败和 auth/me 的 admin_permissions:null golden 差异均在第一父独立源码快照中复现；Ollama CAS 当前精确复跑 3/3 失败，相关实现/测试 base/第一父/上游/index 四方一致，历史存在波动，继续按上游 flaky 跟踪；全部只记录不修复。 |
| Documentation | 更新六个 wiki 页面、六个组件 README、Wiki 图谱，并追加本条；图谱 33 nodes / 67 edges、49 wikilinks、0 unresolved，允许待提交 wiki 的状态检查 READY。详情见 `docs/delivery/2026-09-18-sub2api-v0.2.6-sync/review.md`。 |
| Approval / delivery | 保持 git merge --no-commit --no-ff，等待用户审核；未 commit、未 push、未创建 PR、未部署。 |


## 2026-09-19 Claude independent review supplement (v0.2.6; awaiting commit decision)

| Item | Value |
| --- | --- |
| Review source / conclusion | 用户提供的 Claude 独立复审结论：GO，未发现本轮合并引入的 finding；仅指固定 SHA、保留本地能力、只解决冲突范围，不代表 commit 授权或生产验收。 |
| Branch / fixed parents | `feature/hy/10206_merge_sub2api_206`；HEAD/main `5ec57e4fc51a9052e8812f4cb925565c984856cc`；MERGE_HEAD `8b69738d782ccaa7fd26511e1cca26ba8d1b58db`，均未变。 |
| Source fingerprint | `.gitignore`、backend、frontend、deploy 的 index inventory SHA256 仍为 `a5306abf9ebbb14838b08102d59dc0d9fd18eafc8ca3c368f56fa76231811a34`；本轮不改源码、测试、运行配置或依赖。 |
| Conflict review | Claude 确认四个文本冲突全部通过；31 个双方修改路径的 28 个行级并集零误差，3 个差异归于 Wire 参数串、go.mod direct 属性和 gofmt 对齐。此行级校验为 Claude 报告，GPT 本轮未重新执行。 |
| Final-state count clarification | 上条“495 个仅本地路径与第一父一致”为文档更新前状态口径；复审最终态为 479 个存在且 blob 相同、1 个本地删除路径保持删除、15 个文档/图谱差异。101 个仅上游路径与目标一致；24 个原有 tracked feature 文档保持，台账只追加。 |
| Review wording corrections | 上游确实修改两个 scheduler 文件（共 7 处 requireCompact 透传），候选 blob 与固定上游一致，不应写成上游零改动；关闭 harvester 时跳过账号查询，但 5 秒开关缓存过期后仍可能读 settings，不能称为无 DB。 |
| F1 / P2 / upstream | ticket fail-closed 注入错误在普通 Responses 构造请求阶段直接返回，缺少该 sentinel 的专门 failover 分类；默认关闭不触发此错误分支，未来开启需另行评估，本轮不修。 |
| F2 / P3 / upstream | harvester 无条件启动，周期完成后默认等待 6 秒；关闭时可能读 settings，开启时每周期全量 ListByPlatform 取 OpenAI 账号。生命周期正确、规模成本未实测，本轮不修。 |
| F3 / unconfirmed | retained_from 从 SQL AT TIME ZONE 改为 Go GroupUsageDate 的真实数据库/时区等价性尚未验证；Docker 不可用，repository integration 整包跳过。保持未确认，不写成缺陷或通过。 |
| Claude reported validation | 聚焦 Go 5/5 packages、普通 build、PgDumper 及前端 3 files / 92 tests 通过；auth/me golden、Ollama CAS count=3（3/3 失败）、订阅 Pinia 6 个失败仍为既有问题。未重跑的完整测试/lint/build/生成沿用 09-18，17 个显式 skip + repository 整包跳过保留。GPT 本轮未重跑业务验证；新测试结果来源为用户提供的 Claude 报告。 |
| Ollama risk wording | 两轮精确三次复跑均无绿灯；flaky 标签仅以 0.2.5 台账的历史 1 通过 / 2 失败为依据，不据此降低风险，也不以一次转绿声称已修复。 |
| Documentation / delivery | 新增 `docs/delivery/2026-09-18-sub2api-v0.2.6-sync/claude-review-result.md`，修订原审核报告和相关 wiki，图谱按暂存候选刷新。并行部门报表设计的 README 未暂存改动及两个未跟踪文档原样保留，不纳入本轮候选。未 commit、未 push、未部署，等待用户决定。 |

## 2026-09-19 v0.2.6 merge completion and department design handoff

| Item | Value |
| --- | --- |
| Integration branch | `feature/hy/10206_merge_sub2api_206` |
| Upstream branch / commit | `Wei-Shaw/sub2api main` / `8b69738d782ccaa7fd26511e1cca26ba8d1b58db` |
| Merge commit | `ee829b7773bb3148c915a98de5d951486f6ec41b`；现场确认第一父 `5ec57e4fc51a9052e8812f4cb925565c984856cc`，第二父为上述固定上游 SHA，MERGE_HEAD 已不存在 |
| Conflict files / handling | 延续 2026-09-18 记录的四个冲突与语义并集合并；本次不重复合并或修改业务源码 |
| Verification | 原合并与独立复审结果见前两条及 delivery 文档；本次现场确认 commit 拓扑、工作区仅部门设计文档未提交，并执行文档及 diff 校验；不将历史测试缺口写成通过 |
| Handoff | 用户授权提交部门设计、将当前分支合入本地 main，并从 main 创建独立部门功能分支实施；设计与后续实现分开提交 |


## 2026-09-20 v0.2.7 exact-SHA merge awaiting review

| 项目 | 记录 |
| --- | --- |
| 合并日期 / 工作分支 | 2026-09-20 / `feature/hy/10207_merge_sub2api_207` |
| 本地 main / 第一父 | `de5a3e383cd8eb197c1a83f12a71fb04d9e4e049` |
| 上游分支 / 提交 | `Wei-Shaw/sub2api main` / `fbb9006adef852c46f0c7f18b0a8a740722cfac7`，VERSION `0.2.7` |
| 共同祖先 / 增量 | `efe9aab1e4ec89a42ba45e8dac20e882c5409a6a`；34 commits、96 paths、+7652/-615；30 双方修改路径 |
| 合并提交 | 尚未创建，`MERGE_HEAD` 固定为上述 SHA，等待用户 commit 前审核 |
| 冲突文件 | 普通 merge：`backend/cmd/server/VERSION`；ticket 移除三方补丁：`backend/internal/service/setting_service.go`；语义冲突：`backend/internal/service/prompt_risk_input.go` 对上游新 collector 接口的调用适配 |
| 处理方式 | VERSION 取上游；SettingService 保留本地 onRiskControlUpdate；Prompt Risk 用 filterReminders=true 的薄转接维持第一父行为。上游强制改写历史并撤下 ticket，经用户明确选择同步移除后台打票/注入/设置/展示；正常 turn-state 与本地独有功能保留 |
| 本地 features | 25 个原有文件零删除，24 个内容不变、本台账仅追加；保留最新部门设计、归档/拦截、Prompt Metrics/Risk/judge、Token Analysis、组织用量、子管理员、并发预设、compatible cache、默认 reasoning、大请求保护、quota flusher 和空响应 failover |
| 上游功能 | Seedance Ark 原生任务、TypeSafe 独立内容审计引擎、插件 HostService/KV/账号目录/status、公开 model 还原、DeepSeek reasoning 兼容、CN quota 403 暂停和 HTTP/2 keepalive 容错 |
| 后端验证 | 专项和 default 全量通过；unit 两项实际失败（auth/me golden、Ollama CAS）均在第一父复现。integration 53 个测试包通过，repository 在 CI=true 下因无 Docker 失败，18 个显式 skip；不标记全绿。normal/embed build、tidy diff、golangci-lint v2.13.0 增量 0 issues |
| 前端验证 | lint/typecheck/build（1089 modules）通过；Vitest 325/326 files、2427/2433 tests。剩余 6 个订阅 Pinia 失败在第一父快照同样复现，未修 |
| 生成与已知问题 | Wire 重生成移除 ticket 参数/cleanup，保留上游生成物已有 SetAccountDirectory 行；其源图缺失接线为目标上游固有问题，未修。无 Ent schema 变化，仅新增原始 238b migration；未改历史 SQL |
| 文档 / 图谱 | 六个 wiki 页、账号/布局 README、审核报告已更新；wiki graph 为 34 nodes / 72 edges / 54 wikilinks / 0 unresolved，状态 READY（允许待审核 wiki dirty） |
| 审核材料 | `docs/delivery/2026-09-20-sub2api-v0.2.7-sync/review.md`；本机原始日志在忽略目录 `backend/.gocache/merge-207/` |
| 交付状态 | 仅解决冲突与经确认的 ticket 对齐，不修复上游/第一父既有问题；未 commit、未 push、未创建 PR、未部署 |

## 2026-09-23 审核文档路径迁移说明（非上游合并）

本次仅整理文档，未执行上游合并。既有条目保持原样：其中 `docs/features/sub2api-v0.1.135-merge-review-cn.md` 和 `docs/features/sub2api-v0.1.146-merge-review-cn.md` 已分别迁至 `docs/reviews/` 下同名文件。其余审核文档迁移映射见 `docs/reviews/features-review-archive-index.md`。

## 2026-09-23 本地分叉：`ProvidePluginManager`（下次上游合并必查）

上游 `c63bd14a0`（shaw，2026-09-19）直接手改 `backend/cmd/server/wire_gen.go`，在生成代码里调用 `pluginManager.SetAccountDirectory(openAIGatewayService)`；`wire.go` 源定义里没有这一步，重新执行 `go generate ./cmd/server` 会把它丢掉。本仓库在自助日重置分支把它移到 `backend/internal/service/wire.go#ProvidePluginManager`，由 Wire 源定义生成。

合并上游时：

- `wire_gen.go` 冲突以本地重新生成的结果为准，不整块接受上游手改版本。
- 若上游改了 `NewPluginManager` 的参数或 `SetAccountDirectory` 的接线，同步修改 `ProvidePluginManager`，然后重新执行 `go generate ./cmd/server`，确认生成结果里仍有 `SetAccountDirectory`。
- 若上游自己把这一步并进 Wire 源定义，删除本地 `ProvidePluginManager`，改回上游的 provider。


## 2026-09-28 v0.2.8 exact-SHA merge awaiting review

| 项目 | 记录 |
| --- | --- |
| 合并日期 / 工作分支 | 2026-09-28 / `feature/hy/10210_merge_sub2api_208` |
| 本地 main / 第一父 | `abd369d942b55a1a3314f386b51269cdf8210ec8` |
| 上游分支 / 第二父 | `Wei-Shaw/sub2api main` / `a3eb7ef302961cba716dc78b39b93b60c467db0e`，`VERSION=0.2.8` |
| 共同祖先 / 增量 | `fbb9006adef852c46f0c7f18b0a8a740722cfac7`；222 commits、439 paths、`+25657/-1573` |
| 合并提交 | 尚未创建；`MERGE_HEAD` 固定为上述上游 SHA，等待用户审核 |
| 冲突文件 | `.gitignore`、`backend/cmd/server/wire_gen.go` |
| 处理方式 | `.gitignore` 合并本地 features/reviews/图谱规则并加入上游 codex credits；Wire 同时保留本地组织用量、Token Analysis、并发预设、插件账号目录、Claude/OpenAI 同步及上游 OpenCode Go 用量。`ProvidePluginManager` 的等价重复 provider 删除一份，继续保留 `SetAccountDirectory`。未修复上游自身 bug。 |
| 本地 features | 相对本地 main 的 `docs/features/` 无删除或改动；RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、并发预设、quota flusher 等继续保留。 |
| 验证结果 | `git diff --check` 通过；前端 lint/typecheck/Vitest 通过（364 files、2718 tests）；Go 全量编译及绝大多数测试通过，仅 `backup_pg_dumper` 3 个用例因 Windows 缺少 `sh.exe` 失败。 |
| 交付状态 | 仅解决冲突和必要重复定义，未 commit、未 push、未创建 PR、未部署；等待用户审核后再决定 commit。 |


## 2026-09-29 v0.2.9 exact-SHA merge awaiting review

| 项目 | 记录 |
| --- | --- |
| 合并日期 / 工作分支 | 2026-09-29 / `feature/hy/10211_merge_sub2api_209` |
| 本地 main / 第一父 | `7373dc2674be8266cd048b7a79e0c184650a3f8b` |
| 上游分支 / 第二父 | `Wei-Shaw/sub2api main` / `9a62841fd124d026cf3694fcf9b79e98addcdbdc`，`VERSION=0.2.9` |
| 共同祖先 / 增量 | `a3eb7ef302961cba716dc78b39b93b60c467db0e`；70 commits、117 paths、+3133/-378 |
| 合并提交 | 尚未创建；`MERGE_HEAD` 固定为目标 SHA，等待审核 |
| 冲突文件 | `backend/internal/handler/concurrency_error_response_test.go`、`backend/internal/handler/gemini_v1beta_handler.go` |
| 处理方式 | 保留双方测试 import；Gemini 重叠并发处理采用上游统一映射及 slotType 参数，保留本地缓存故障脱敏 503 和统一路径解析；`gemini_v1beta_handler_test.go` 仅补调用参数。12 个双方修改路径已做语义核对，不修复上游自身 bug。 |
| 本地功能 | 36 个 tracked features 文件/资源保留，105 个仅上游路径逐 blob 等于目标；保留归档/拦截、Prompt Metrics/Risk、组织/部门、Token Analysis、子管理员、自助重置、GPT 额度展示、并发预设、quota flusher 和兼容参数/计费扩展。 |
| 验证结果 | default、专项、normal/embed build、tidy、增量 lint 0 issues、前端 lint/typecheck/build 与 373 files / 2810 tests 通过；unit 因本地 main 已有两个 ptrFloat 测试 helper 重复声明导致 service 编译失败；integration 退出 0 但 18 个显式 skip，repository 因 Docker 不可用整包跳过。未将其表述为全绿。 |
| 文档与图谱 | 更新 README/backend/frontend/data/security/ops，刷新 wiki 图谱；完整证据见 `docs/delivery/2026-09-29-sub2api-v0.2.9-sync/review.md`。 |
| 交付状态 | 未 commit、未 push、未创建 PR、未部署，等待提交前人工审核。 |

历史状态补记：上一条 0.2.8 记录中的待审核合并，实际已由 `253496336` 创建 merge commit 并包含在当前本地 main 中；本次仅追加事实，不改写历史台账条目。


## 2026-09-30 — 固定合并上游 0.2.10（待 commit 审核）

| 项目 | 记录 |
| --- | --- |
| 工作分支 | `feature/hy/10213_merge_sub2api_210` |
| 本地基线 | `main@bdf31e87223058200c614a807e24169e12bb31ea` |
| 上游分支 | `Wei-Shaw/sub2api main` |
| 上游提交 | `a60a29549f488a854966aaec9541abbe006cac22`，VERSION `0.2.10`；未合入更晚 upstream/main |
| 共同祖先 | `9a62841fd124d026cf3694fcf9b79e98addcdbdc` |
| 合并提交 | 尚未创建；MERGE_HEAD 固定上述目标，等待人工审核 |
| 上游增量 | 33 commits / 118 paths，+3759/-332；15 个文本冲突，37 个双方修改路径 |
| 处理方式 | 趋势接口同时保留本地 user_ids 和上游 metric；内容审计保留 Prompt Risk 前置阶段并接入上游 allowlist/log-only，热更新保留白名单；Wire 从合并源图生成并保留本地 provider；其他重叠协议/调度实现采用上游，仅解决冲突，不修上游 bug |
| 本地功能 | 保留 36 个既有 features 文件/资源；RequestArchive/Intercept、Prompt Metrics/Risk/Audit、Token Analysis、组织/部门、子管理员、自助重置、GPT 额度、并发预设及 quota flusher 保留；81 个仅上游路径与指定目标一致 |
| 验证通过 | Go default 全量、4 包专项及 2 包交叉合同、Wire 两次生成一致、tidy、normal/embed build、最终增量 lint 0 issues；前端 lint/typecheck/374 files・2828 tests/build；wiki 图谱刷新 READY（AllowDirtyWiki） |
| 验证边界 | unit service 包被本地 main 已有 ptrFloat 重复声明阻塞；integration 出现一次 cyber snapshot 刷新测试 1 秒超时，相同标签复跑 3/3 通过；Docker/Redis/PG/外部服务等前提不足的跳过不计通过。完整结果见审核报告 |
| 审核报告 | `docs/delivery/2026-09-30-sub2api-v0.2.10-sync/review.md` |

冲突文件（仓库相对路径）：

- `backend/cmd/server/wire_gen.go`
- `backend/internal/handler/admin/dashboard_handler.go`
- `backend/internal/handler/admin/dashboard_handler_cache_test.go`
- `backend/internal/handler/admin/dashboard_query_cache.go`
- `backend/internal/handler/admin/dashboard_snapshot_v2_handler.go`
- `backend/internal/repository/content_moderation_repo.go`
- `backend/internal/repository/usage_log_repo_integration_test.go`
- `backend/internal/repository/usage_log_repo_trend.go`
- `backend/internal/server/api_contract_test.go`
- `backend/internal/service/account_usage_service.go`
- `backend/internal/service/account_usage_service_batch_test.go`
- `backend/internal/service/content_moderation.go`
- `backend/internal/service/dashboard_service.go`
- `frontend/src/api/admin/dashboard.ts`
- `frontend/src/views/admin/DashboardView.vue`

本条仅追加记录，不改写历史条目。上一轮 0.2.9 已由 `bdf31e87223058200c614a807e24169e12bb31ea` 提交并进入本地 main；本轮尚未 commit/push/PR/部署。

## 2026-09-30 文档目录整理路径迁移说明（非上游合并）

本次仅整理 `docs/` 目录，未执行上游合并。本台账由 `docs/features/sub2api -merage-list.md` 迁至 `docs/upstream-sync/merge-log.md`，既有条目保持原样，其中的旧路径按以下规则查找：

- `docs/delivery/<日期>-sub2api-v<版本>-sync/`（含 `2026-07-14-sync-sub2api-v0-1-155/`）→ `docs/upstream-sync/<日期>-v<版本>/`
- `docs/reviews/` 下的上游合并审核（含 09-23 迁入的 `sub2api-v0.1.135/146-merge-review-cn.md`）→ `docs/upstream-sync/reviews/` 同名文件
- `docs/upstream-merge-playbook.md` → `docs/upstream-sync/playbook.md`

2026-09-20 条目引用的 `review.md` 曾在后续功能分支合并中丢失，已从 `d120d499e` 恢复到 `docs/upstream-sync/2026-09-20-v0.2.7/review.md`。完整映射见 `docs/README.md`。本条仅追加，不改写历史条目。


## 2026-09-30 - Sub2API 0.2.11 固定提交合并（待审核）

| 项目 | 结果 |
| --- | --- |
| 工作分支 | `feature/hy/10214_merge_sub2api_211` |
| 本地基线 | `main@ba53ec78d557ba2aa08efa5e28f2dde869b011da` |
| 上游分支 | `Wei-Shaw/sub2api main` |
| 上游提交 | `42bc7f6cffe24bcb471608e48e66b4a0afa1f882`（VERSION=0.2.11） |
| 共同祖先 / 增量 | `a60a29549f488a854966aaec9541abbe006cac22`；23 commits / 90 paths |
| 合并提交 | 尚未创建，保留 MERGE_HEAD，等待用户 commit 前审核 |
| 冲突文件 | `backend/cmd/server/wire_gen.go`；`backend/internal/service/openai_gateway_responses_chat_fallback.go` |
| 处理方式 | Wire 从联合 provider 源图生成；保留本地接线、兼容参数过滤/缓存，并合入上游 Claude 重置接线与 GPT-6.1 Sol 校验；19 个双方修改路径逐项复核，29 个 features 文件保持不变；不修上游 bug |
| 后端验证 | default 通过；unit 因第一父 ptrFloat 重复声明导致 service 包不能编译（其余 59 包通过）；integration 退出 0，但有 18 个显式 skip 及 Docker 缺失的 repository 整包跳过 |
| 其他验证 | Wire 两次一致、tidy、normal/embed build、增量 lint（0 issues）、前端 lint/typecheck/374 files・2871 tests/build 通过；Wiki 图谱刷新并通过 AllowDirtyWiki 检查 |
| 证据 | `docs/upstream-sync/2026-09-30-v0.2.11/review.md`；本机日志 `backend/.gocache/merge211-*.log` |

本轮未 commit/push/PR/部署，不把 unit 阻塞或集成跳过等同全绿。

补充（2026-09-30 提交前复核）：以 `-overlay` 临时绕过第一父 `ptrFloat` 重复声明补跑 unit，service 包仅 `TestApplyDefaultOpenAIReasoningEffort/config_none_normalizes_to_empty_->_disabled` 失败，第一父同样复现，非本次合并引入；其余 unit 包通过。详见 review.md「提交前复核补充」。

## 2026-10-03 - Sub2API 0.2.13 固定提交合并（待审核）

| 项目 | 结果 |
| --- | --- |
| 合并日期 / 工作分支 | 2026-10-03 / `feature/hy/10215_merge_sub2api_213` |
| 本地 main / 第一父 | `244b058680aa56b613a7cb0862e262ed028661ef` |
| 上游分支 / 第二父 | `Wei-Shaw/sub2api main` / `b8dece9000c68815a5b867ca5a1e6f236e173905`，`VERSION=0.2.13` |
| 共同祖先 / 增量 | `42bc7f6cffe24bcb471608e48e66b4a0afa1f882`；39 commits、157 paths、`+6027/-314` |
| 合并提交 | 尚未创建；`MERGE_HEAD` 固定上述上游 SHA，等待用户审核 |
| 冲突文件 | `backend/internal/handler/auth_oauth_pending_flow_test.go`、`backend/internal/handler/user_handler_test.go`、`backend/internal/service/auth_service_email_bind_test.go` |
| 处理方式 | 三处测试冲突均保留本地 `GetByIDWithAdminAccess` 适配，并并入上游 EmailCache 原子尝试/密码重置 token 桩方法；未修改冲突之外的业务逻辑。 |
| 本地功能 | 29 个 `docs/features` 文件及 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织/部门、子管理员、并发预设和 quota flusher 等独有能力保留；重叠能力采用上游。 |
| 验证结果 | Go default 通过（54 包、15 skip），integration 退出 0（54 包、19 skip，Docker/Prompt Audit DSN 前提缺失）；unit 受第一父 `ptrFloat` 重复声明阻塞（其余 59 包通过）。Go normal/embed build、tidy、Ent/Wire 生成、golangci-lint 2.13（0 issues）、前端 lint/typecheck/build 通过；锁定 Axios 1.20.0 后 Vitest 重跑仍为 375/376 files、2894/2897 tests 通过，3 个目标上游旧平台断言失败，未修改。 |
| 交付状态 | 未 commit、未 push、未创建 PR、未部署；等待人工审核。 |

上一轮 0.2.11 已由 `244b058680aa56b613a7cb0862e262ed028661ef` 创建 merge commit 并进入本地 main。本条仅追加历史状态事实，不改写已有条目。本轮审核报告：`docs/upstream-sync/2026-10-03-v0.2.13/review.md`。


## 2026-10-09 - Sub2API 0.2.15 固定提交合并（待审核）

| 项目 | 结果 |
| --- | --- |
| 合并日期 / 工作分支 | 2026-10-09 / `feature/hy/10216_merge_sub2api_215` |
| 本地 main / 第一父 | `cdc5178d26f5b9a9300604bf09f74e5f3e1eb18a` |
| 上游分支 / 固定提交 | `Wei-Shaw/sub2api main` / `3a6fd1c9db07203ca308aaba69e502bc1f35b307`（VERSION=0.2.15） |
| 共同祖先 / 增量 | `b8dece9000c68815a5b867ca5a1e6f236e173905`；154 commits / 301 paths / +20051/-1402 |
| 合并提交 | 尚未创建；保留精确 MERGE_HEAD，等待用户 commit 前审核 |
| 冲突文件 | `backend/go.mod`、`frontend/src/api/admin/users.ts` |
| 处理方式 | Go 采用上游 Go 1.27.2/x/* 版本并保留本地 x/sys、x/text 直接依赖；用户 API 合并上游平台清单与本地角色/权限类型 import。31 个双方修改路径核对完成，29 个非文本冲突路径的增量与上游一致；270 个上游独有 blob 一致，685 个本地独有路径在文档更新前无变化。 |
| 本地功能 | 29 个 tracked features 文件无改写/删除；归档/拦截、Prompt Metrics/Risk、Token Analysis、组织/部门、子管理员、订阅自助重置、GPT 额度展示、并发预设、quota flusher 与 compatible preset/默认 effort 等保留。重叠实现采用上游，不修上游 bug。 |
| 后端验证 | default 54 包通过（15 skip）；原 integration 退出 0（54 包、19 skip、Docker 仓储整包跳过），补跑隔离 PG18.1 专项 35 顶层 / 45 PASS（含子用例）且 0 skip，覆盖 migration 242、平台校验、Ops TPS 与本地部门/额度，测试库已停止。 |
| 单测边界 | 正式 unit 被 main 既有 ptrFloat 重复声明阻塞；首次 Ent 共享目录竞争独立复验通过。overlay 补跑 service，保留既有默认 effort none 断言失败和上游 Command Code catalog 用例波动（单独复跑通过），未修改仓库测试或代码。 |
| 其它验证 | Ent/Wire 两轮无漂移，normal/embed、lint 2.14（0 issues）、frontend frozen install/lint/typecheck/401 files・3101 tests/build 通过；tidy -diff 只报告上游 18 行旧 checksum，未清理。部署静态检查 4 项与 shell syntax 通过；Apple stat 与 Compose 缺 Docker 为环境边界。 |
| 文档 | wiki、组件 README、Wiki 图谱已更新；详见 `docs/upstream-sync/2026-10-09-v0.2.15/review.md`，本机日志 `backend/.gocache/merge215-*.log`。 |
| 交付状态 | 未 commit、未 push、未创建 PR、未合回 main、未部署，等待审核；Redis/Docker 全量与生产浏览器未验收。 |

上一轮 0.2.13 已由 `cdc5178d26f5b9a9300604bf09f74e5f3e1eb18a` 创建 merge commit 并进入本地 main。本条仅追加，不改写已有台账或历史审核报告。

提交前复核补充：指定上游 `3a6fd1c9db07203ca308aaba69e502bc1f35b307` 的原始源码执行 Command Code catalog 用例 `-count=3` 得到 2 pass / 1 fail，与合并结果首次失败位置一致；确认目标上游测试波动，未修复。默认 effort none 的相关函数和测试与第一父一致。


## 2026-10-19：Sub2API 0.2.17 固定提交合并（待审核）

| 项目 | 记录 |
| --- | --- |
| 工作分支 / 本地基线 | `feature/hy/10217_merge_sub2api_217` / `main@ded494b6dbcd6841818e494d0f694d8a96dd2b90` |
| 上游仓库 / 分支 / 提交 | `Wei-Shaw/sub2api` / `main` / `b0a02a3304a0a78cdd003ddda1dd23ba02c03084` |
| 共同祖先 / 增量 | `3a6fd1c9db07203ca308aaba69e502bc1f35b307`；127 commits / 332 paths，版本 0.2.17 |
| 合并提交 | 尚未创建；MERGE_HEAD 固定目标，未 commit / push，等待用户审核 |
| 冲突文件 | `backend/cmd/server/wire_gen.go`、`backend/internal/handler/gemini_v1beta_handler.go`、`backend/internal/handler/gemini_v1beta_handler_test.go`、`backend/internal/server/routes/gateway.go` |
| 处理方式 | 保留本地统一 Gemini 路径校验、缓存故障 503、归档/拦截链及测试，合入上游显式缓存/Ops 分类/Composite Gemini 路由；从源图生成 Wire 并保留全部本地接线。仅解决冲突，不修上游 bug。 |
| 本地功能 / 三方审查 | 29 份 features 文档不变；287 个仅上游路径匹配目标，45 个双方修改路径核对完成，其中 41 个自动合并增删序列匹配上游；本地独有源码保留。 |
| 验证通过 | Ent/Wire 两轮无漂移；default 54 包；前端 lint/typecheck、411 files / 3178 tests、build；normal/embed build；增量 lint 0 issues；独立 PG 30 顶层 / 76 PASS、0 skip，测试库已停止；wiki 图谱预提交检查通过。 |
| 保留边界 | unit 59 包通过，service 因 main 既有 ptrFloat 重复声明不能编译；overlay 补跑复现 none 旧断言及 Command Code 波动（原始上游 count=3：2 pass / 1 fail）。tidy 仅既有 go.sum 18 行旧 checksum。完整 integration 退出 0，但有 Docker 整包跳过及显式 skip；详见报告，不视作完整集成验收。 |
| Wiki / 审核报告 | 已更新六个 wiki 页面、四个组件 README 与 wiki 图谱；`docs/upstream-sync/2026-10-19-v0.2.17/review.md` |

0.2.15 已由 `ded494b6dbcd6841818e494d0f694d8a96dd2b90` 提交并进入本地 main；此前台账与历史审核报告保留原文，本条只补充已确认状态。


## 2026-10-19 / PR #8139 追加至 0.2.17 审核分支

| 项目 | 记录 |
| --- | --- |
| 日期 / 工作分支 | 2026-10-19 / `feature/hy/10217_merge_sub2api_217` |
| 上游仓库 / 分支 | `Wei-Shaw/sub2api` 的 `refs/pull/8139/head`；作者 `zenggang/my_sub2api:contribute/openai-preoutput-metadata-20261016`，PR base 为 `main` |
| 上游提交 | PR head `e068c3d02ff8664c1142d5f7c51a05a82f75ad3d`；父提交 `455d317d6a87d8519a52c8769a0727824c403171` 已是指定 0.2.17 的祖先；核验时 PR open / 未合并 |
| 合并提交 | 未创建，等待用户审核；HEAD/main 仍为 `ded494b6dbcd6841818e494d0f694d8a96dd2b90`，MERGE_HEAD 仍为 `b0a02a3304a0a78cdd003ddda1dd23ba02c03084`；本次为 PR 内容应用，不新增 PR 合并父链 |
| 冲突文件 | 无冲突；仅改 `backend/internal/service/openai_gateway_passthrough.go`、`openai_capacity_shed_test.go`、`openai_ws_http_bridge_test.go` |
| 处理方式 | 保存原 index tree/merge 元数据，以 `git apply --3way --index` 应用固定单提交 diff，+15/-1；生产文件只增加 queued/metadata 分类，两个测试 blob 与 PR 一致，本地独有功能继续保留 |
| 验证通过 | 130 个顶层流式/首输出/WS 用例连续 3 轮（390 顶层 / 600 含子用例 PASS，0 skip）；normal/embed build、lint 0 issues；handler/routes 默认测试通过 |
| 失败与边界 | service unit overlay 8438 顶层 PASS，effort none 旧断言失败；正式 unit 重复 ptrFloat 限制沿用前轮。default service 的 OAuth 刷新超时用例首败，代码与第一父/指定上游逐 blob 一致，单跑 10/10 通过；保留失败，不修复。前端/PG/集成/生成/tidy 沿用 0.2.17 阶段证据和缺口 |
| 文档与交付 | wiki 稳定合同、图谱与 `docs/upstream-sync/2026-10-19-v0.2.17/review.md` 更新；0.2.17 + PR 内容共同等待提交前审核，未 commit/push/部署 |


## 2026-10-28：固定同步 0.2.18（待 commit 审核）

| 项目 | 记录 |
| --- | --- |
| 日期 | 2026-10-28 |
| 工作分支 | `feature/hy/10224_merge_sub2api_218` |
| 本地基线 | `main@b3940712d7c7d6c1b7a7550fa661583363a3423f` |
| 上游仓库/分支 | `https://github.com/Wei-Shaw/sub2api` / `main` |
| 上游提交 | `5c185c5c5d4f5e409e2139806e0964ae944e03e8`（VERSION 0.2.18）；不追随其后 main |
| 共同祖先 | `b0a02a3304a0a78cdd003ddda1dd23ba02c03084` |
| 合并提交 | 尚未创建；MERGE_HEAD 固定为目标，等待用户审核 |
| 冲突文件 | 无文本冲突；1 处语义冲突：`backend/internal/service/token_analysis_forward_facts_test.go` 的旧 DeepSeek url 断言 |
| 处理方式 | 19 个双方修改路径三方复核；本地测试改为官方 image_url 且无重复 url，保留最终正文哈希校验，生产实现不改。重叠 PR #8139 采用上游整合；34 个 docs/features 文件及本地独有功能保留。不修上游 bug |
| 迁移 | 新增 246_enable_gemini_image_generation_groups，与本地 246_organization_usage_daily_rollups 按完整文件名共存，旧迁移不改；升级重新开启既有 Gemini/Antigravity 生图开关 |
| 验证 | 前端 frozen install、lint/typecheck、414 files / 3211 tests、build 通过；Go default 首轮仅本地旧断言失败，适配后 service 全包 4395 顶层 / 8933 PASS，其余 53 包沿用首轮通过；unit 58 包通过、5 顶层失败（基线/时序归属详见报告）；integration 退出 0、54 包返回通过但含 Docker 仓储整包跳过及 18 skip；独立 PG 21 顶层 / 84 PASS、双 246 与生图 SQL 实测通过、测试库已停止；normal/embed build 与最终增量 lint（0 issues）通过；Wiki 图谱刷新并通过 AllowDirtyWiki 校验 |
| 审核材料 | `docs/upstream-sync/2026-10-28-v0.2.18/review.md` |
| 交付边界 | 未 commit/push/部署；不宣称全绿或完整 Docker/真实上游/浏览器验收 |


### 2026-10-28：0.2.18 提交确认补记

- 用户明确授权提交与推送；实际合并提交：`93555b6290bba23c6d40547b47b539218a8f7a39`。
- 工作分支：`feature/hy/10224_merge_sub2api_218`；第一父 `b3940712d7c7d6c1b7a7550fa661583363a3423f`，第二父 `5c185c5c5d4f5e409e2139806e0964ae944e03e8`。
- 推送目标：`github`（`Oracle0703/xyai`）同名分支；本地 main 不变，未部署。上条待审记录保留作为历史快照。
- 沿用已完成的测试及失败归属；本次后续改动仅为提交状态文档，不改业务代码、不重跑无关测试。


## 2026-10-29 — 0.2.19 固定提交合并（待审核、未 commit）

| 项目 | 记录 |
| --- | --- |
| 工作分支 | `feature/hy/10225_merge_sub2api_219`，在原仓库操作，不使用 worktree |
| 第一父 / 本地 main | `eb34cc973ef99e9e20b9c6f8e7f4936a0551cd11`；用户授权先提交公司介绍资料后创建合并分支 |
| 上游分支 | `Wei-Shaw/sub2api main` |
| 上游固定提交 | `a9240d5016c226b341242a8c54a01a8605cbbc72`，VERSION 0.2.19 |
| merge base / 增量 | `5c185c5c5d4f5e409e2139806e0964ae944e03e8`；71 commits / 259 paths |
| 合并提交 | 未创建；保留 MERGE_HEAD，等待用户审核后再 commit |
| 文本冲突文件 | `.gitignore`、`backend/go.mod`、`backend/internal/config/config_test.go`、`backend/internal/handler/admin/subscription_handler.go`、`backend/internal/server/routes/admin.go`、`backend/internal/service/admin_service_role_test.go`、`backend/internal/service/openai_gateway_response_handling.go`、`backend/internal/service/openai_gateway_usage.go` |
| 处理方式 | 保留本地独有功能与上游增量；DeepSeek 重叠字段采用上游；订阅部门信封加受限响应投影、幂等回调接线、受限密钥 DepartmentActor、测试构造器/CAS 版本作必要语义适配，Wire 按生成结果更新；不修上游 bug |
| 本地保留 | 34 个 docs/features 文件及本地归档/拦截、Prompt Metrics/Risk、Token Analysis、组织/部门/日汇总、子管理员、订阅自助重置、并发预设、GPT 额度、compatible cache/默认 effort 等；旧 migration 不改写 |
| 前端 | frozen install、lint:check、typecheck、418 files / 3350 tests、build 全部通过 |
| 后端 | default 全量通过；unit 3 个顶层失败均在原始 main 复现；integration 命令通过但 Docker/外部依赖有跳过；normal/embed build、增量 lint 0 issues、最终 tidy -diff 通过 |
| PostgreSQL | 新密钥 unit 36 顶层 / 82 含子用例全部通过；PG integration 67 顶层通过、1 个部门并发超时、2 个性能 opt-in skip；超时用例双方各 3 次复跑全通过，保留首轮失败。新迁移共存及默认值/回读验证通过；隔离 PG 已停止 |
| Wiki / 审核 | 六页 wiki、组件 README 与 wiki 图谱已更新；完整冲突、验证和边界见 `docs/upstream-sync/2026-10-29-v0.2.19/review.md` |
| 状态 | 未提交本轮 merge、未推送、未合回 main、未部署；等待 commit 前审核 |


## 2026-11-08 — 0.2.20 固定提交合并（待审核、未 commit）

| 项目 | 记录 |
| --- | --- |
| 合并日期 | 2026-11-08 |
| 工作分支 | `feature/hy/10231_merge_sub2api_220`，原仓库操作，不使用 worktree |
| 第一父 / 本地 main | `bb52b73b10143a2478d66009349c8a52535a027f`（= github/main，fetch 后确认最新） |
| 上游分支 | `Wei-Shaw/sub2api main` |
| 上游固定提交 | `6b4b37db43443b5e88e424fe3c69602cc3810dfb`，VERSION 0.2.20（tag v0.2.20 的 VERSION 仍为 0.2.19，以同步提交为边界） |
| merge base / 增量 | `a9240d5016c226b341242a8c54a01a8605cbbc72`；112 commits / 459 paths，83 个双方修改路径 |
| 合并提交 | 未创建；保留 MERGE_HEAD，等待用户审核后再 commit |
| 冲突文件 | `.gitignore`、`backend/go.mod`、`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、`backend/internal/handler/admin/scoped_admin_subscription_response.go`、`backend/internal/handler/handler.go`、`backend/internal/handler/wire.go`、`backend/internal/server/router.go`、`backend/internal/server/routes/gateway.go`、`backend/internal/service/openai_gateway_responses_chat_fallback.go`、`frontend/src/api/admin/settings.ts`、`frontend/src/api/client.ts` |
| 处理方式 | 双方并集保留；订阅投影受限分支改用上游 `RestrictedFromContext`；chat fallback 用上游更名函数；Wire 按源图重新生成并还原 go.sum。语义适配：MCP admin 分发注入 `DepartmentActor`（新增回归测试）、两个上游 PG 集成测试补本地角色 CAS 版本。不修上游 bug |
| 本地保留 | 26 个 docs/features 文件零改动；725 个仅本地路径逐 blob 等于第一父；归档/拦截、Prompt Metrics/Risk、Token Analysis、组织/部门/负责人/分组归属、订阅自助重置、GPT 额度、并发预设、子管理员、生图等保留；新增上游管理路由对子管理员默认拒绝 |
| 迁移 | 新增 `249_mcp_oauth.sql`，与本地 `249_token_analysis_client_identity.sql` 按完整文件名共存；旧迁移零修改 |
| 验证 | 前端 frozen install（临时 npmmirror registry）、lint/typecheck、438 files / 3599 tests、build 通过；Go default 56 包、unit 62 包（13288 顶层 PASS、0 FAIL）、integration 56 包（7314 顶层 PASS，repository 因无 Docker 整包跳过）均退出 0；隔离 PG18 升级模拟 329→330、MCP/黑名单 6 例、scoped admin 26 顶层通过；repository PG 全套与第一父失败集合相同（Redis 依赖 + 既有 1 例）；Ent/Wire 两次无漂移、normal/embed build、增量 lint 0 issues、tidy -diff 无差异 |
| Wiki / 审核 | 六页 wiki、wiki 图谱、`docs/README.md`、`playbook.md` 已更新；完整记录 `docs/upstream-sync/2026-11-08-v0.2.20/review.md` |
| 状态 | 未 commit、未推送、未合回 main、未部署；等待 commit 前审核 |


### 2026-11-08：0.2.20 提交确认补记

- 用户审核后授权 commit、push 并通过 PR 合入 main。实际合并提交：`4acd8d9e49ebc16f92896fd2b30bf45bdac7098e`（第一父 `bb52b73b10143a2478d66009349c8a52535a027f`，第二父 `6b4b37db43443b5e88e424fe3c69602cc3810dfb`）。
- 推送到 `github`（`Oracle0703/xyai`）同名分支，经 PR #49 以 merge commit 方式合入 main（不 squash，保留上游父链）；未部署。上条待审记录保留为历史快照。
- 本补记只更新提交状态文档，不改业务代码，沿用已完成的测试结果。


## 2026-11-11 — 0.2.21（待用户审核，未提交）

| 项目 | 记录 |
| --- | --- |
| 工作分支 / 本地基线 | `feature/hy/10234_merge_sub2api_221` / `main@dc72e67a0449b025a83fed701d6ac2cf7818f0d6` |
| 上游分支 / 提交 | `Wei-Shaw/sub2api main` / `6dd5a045b62e27e5b5b139adef91a171097f639b`，0.2.21 |
| 合并提交 | 未创建；MERGE_HEAD 保留指定 SHA，等待用户审核 commit |
| 范围 / 冲突 | 82 commits、200 路径、40 双方修改；唯一文本冲突 `backend/internal/repository/migrations_runner.go`（常量与非事务迁移 switch） |
| 处理 | 本地 Token Analysis 索引恢复与上游 API Key cost 索引恢复并存；其余自动合并逐项核对，Ent/Wire 两次生成无漂移；保留本地功能，没有独立修上游 bug |
| 验证 | Go default/integration 退出 0；unit 存在上游新增 TTFT 时序用例失败，纯上游固定快照复现，按用户要求不修；显式 skip 与无 Docker 整包跳过见 review。隔离 PG 升级 330→332，202 个功能顶层用例与管理密钥专项通过；前端 438 files/3622 tests、lint/typecheck/build、Go normal/embed、增量/Windows/Linux 全量 lint 通过；tidy 的上游 8 行 checksum 整理差异仅记录 |
| 本地功能 / 文档 | 26 份 docs/features 零变更；wiki、组件 README、文档索引、Wiki 图谱已更新，台账只追加；旧 SQL 未改，旧归档目录未恢复 |
| 边界 | 无生产/真实模型/支付/SMTP/浏览器端到端验收；上游 migration 250 EOF 空行原样保留，diff-check 明确豁免 |
| 唯一审核记录 | `docs/upstream-sync/2026-11-11-v0.2.21/review.md` |


## 2026-11-15 — 上游 PR #8759 cherry-pick（已提交到本地 main，未推送）

| 项目 | 记录 |
| --- | --- |
| 合并日期 | 2026-11-15 |
| 工作分支 | 本地 `main`（用户指定直接合到本地 main）；在仓库外临时 worktree 提交与验证后 fast-forward，未改动 main 工作区已有的暂存文档 |
| 第一父 / 本地 main | `65674a94c`（已含 0.2.21：合并提交 `57d88abbc`，经 PR #52 合入 main） |
| 上游来源 | `Wei-Shaw/sub2api` PR [#8759](https://github.com/Wei-Shaw/sub2api/pull/8759)，核验时仍 open；head `8480cb0cd95710de66052dabf364f6e62d267f0f`，`fix(antigravity): match schema items to the selected type` |
| 合入方式 | `git cherry-pick -x 8480cb0`，生成 `9974cfdcc`；不建合并父。PR base `530c5e3a4` = 0.2.21 + 一个 README 赞助商提交（`chore: update sponsors`），按“PR base 不等于已合入边界时只纳入内容”的规则未带入该提交 |
| 改动路径 | `backend/internal/pkg/antigravity/schema_cleaner.go`、`backend/internal/service/antigravity_gateway_compat_test.go`（+72/-13）；两文件本地与 0.2.21 一致，结果 blob 逐个等于 PR head |
| 冲突文件 | 无冲突 |
| 处理方式 | 原样采用 PR：Gemini 工具 schema 只有 `type=array` 保留 `items`（缺失/非对象/空对象补 string），非 array 删除 `items`；不改其他上游或本地代码 |
| 验证 | gofmt 无输出；`go build ./...`、`go vet -tags=unit`（antigravity、service）通过；新回归 `TestAntigravityCompatToolSchemaItemsMatchSelectedType` chat/responses/messages 通过，换回旧 `schema_cleaner.go` 时失败；golangci-lint v2.14.0（全量参数，antigravity+service）0 issues；`-tags=unit` antigravity、handler/... 全部通过；service 唯一失败为既有上游时序用例 `TestOpenAIWSPassthroughFirstTokenFollowsTTFTMode`（visible 1.085s < 1.1s），已在 0.2.21 review 第 6 节登记，与本 PR 路径无关 |
| 边界 | 未发真实 Gemini/Antigravity 请求；未推送、未部署 |
| Wiki | `llm-wiki/wiki/backend.md` 新增 schema `items` 规则；`llm-wiki/wiki/README.md` 与 0.2.21 review 状态修正为已合入 main |


## 2026-11-15 — 上游 PR #8680 cherry-pick（已提交到本地 main，未推送）

| 项目 | 记录 |
| --- | --- |
| 合并日期 | 2026-11-15 |
| 工作分支 | 本地 `main`（用户指定）；仓库外临时 worktree 提交与验证后 fast-forward |
| 第一父 / 本地 main | `dcb40e360`（已含 0.2.21 与 PR #8759） |
| 上游来源 | `Wei-Shaw/sub2api` PR [#8680](https://github.com/Wei-Shaw/sub2api/pull/8680)，核验时仍 open；head `19b0c17477d2bd64ceedb38d29204f3bb721fe36`，`fix(openai): preserve Codex standalone context on Responses`；PR 提交 `e64d277c4`、`d2026584e`、`19b0c1747` |
| 合入方式 | `git cherry-pick -x` 三个提交，生成 `ec9f0be0c`、`662c21784`、`2933a058c`；不建合并父。PR base 同为 `530c5e3a4`（0.2.21 + README 赞助商提交），赞助商提交未带入 |
| 改动路径 | handler：`openai_gateway_handler.go`、`openai_page_context.go`、page/automation/delegation/standalone 四个测试；service：`openai_codex_transform.go`、`openai_responses_namespace.go`、`openai_desktop_context_forward_test.go` |
| 冲突文件 | 无冲突。`openai_gateway_handler.go`（本地 `service.IsSafeRetryAfter` 收敛）与 `openai_codex_transform.go`（本地 `SupportsOpenAIReasoningEffort`）有本地改动，自动合并；结果相对 PR head 的差异恰好等于本地增量，其余 7 个文件 blob 等于 PR head |
| 处理方式 | 原样采用 PR：删除 page/automation/delegation 改写为 user message 的逻辑，独立上下文原样转发，只在 call/result 校验副本中剔除精确白名单项。本地依赖已核对：RequestArchive 在路由层存原始请求体，Token Analysis 不受影响；被删函数无本地调用方 |
| 验证 | gofmt 无输出；`go build ./...`、`go vet -tags=unit`（handler、service）通过；PR 相关专项测试通过；golangci-lint v2.14.0（全量参数，handler/...、service/...）0 issues；`-tags=unit` 与 default tag 下 handler/...、apicompat 全部通过；service 唯一失败为既有上游时序用例 `TestOpenAIWSPassthroughFirstTokenFollowsTTFTMode`（499ms < 500ms、1.095s < 1.1s），已在 0.2.21 review 第 6 节登记，与本 PR 路径无关 |
| 边界 | 未发真实 Codex OAuth/API Key 请求；未推送、未部署 |
| Wiki | `llm-wiki/wiki/backend.md`、`security-and-reliability.md`、`README.md` 已更新独立上下文规则 |


## 2026-11-15 — 上游 PR #8829 cherry-pick（已提交到本地 main，未推送）

| 项目 | 记录 |
| --- | --- |
| 合并日期 | 2026-11-15 |
| 工作分支 | 本地 `main`（用户指定）；仓库外临时 worktree 提交与验证后 fast-forward |
| 第一父 / 本地 main | `6f97d1be7`（= github/main，已含 0.2.21、PR #8759、PR #8680） |
| 上游来源 | `Wei-Shaw/sub2api` PR [#8829](https://github.com/Wei-Shaw/sub2api/pull/8829)，核验时仍 open；head `297a2122701c853602294fb4b524327514171404`，`fix(antigravity): strip the Claude Code dual-use security sentence that triggers a fake 429` |
| 合入方式 | `git cherry-pick -x 297a21227`，生成 `67f5c493c`；不建合并父。PR base 同为 `530c5e3a4`，README 赞助商提交未带入 |
| 改动路径 | `backend/internal/pkg/antigravity/request_transformer.go`（本地与 0.2.21 一致）、新增 `upstream_trigger_filter.go` 与 `_test.go`；3 个结果 blob 均等于 PR head |
| 冲突文件 | 无冲突 |
| 处理方式 | 原样采用 PR：`NeutralizeSystemIdentity` 先删除 Claude Code Dual-use 安全句，新增启动时读取的可选环境变量 `SUB2API_ANTIGRAVITY_STRIP_PATTERNS`。调用方仅 Antigravity 三条链路；`gateway_service.go` 的 Claude Code 伪装提示词（含同一句）走原生 Anthropic 路径，不受影响 |
| 验证 | gofmt 无输出；`go build ./...`、`go vet -tags=unit`（antigravity、service）通过；PR 新增 5 个用例及 `TestNeutralizeClaudeIdentity` 通过；golangci-lint v2.14.0（全量参数，antigravity）0 issues；`go test -tags=unit ./internal/service/ ./internal/handler/... ./internal/pkg/...` 36 个包全部通过、退出 0（此前偶发的 TTFT 时序用例本次未失败，不代表已修复） |
| 边界 | 未发真实 Antigravity 请求；环境变量未加入 `deploy/.env.example`/Compose；PR 范围外的“裸 429 冷却整个 `antigravity:gemini` scope”（上游 #8824）未处理；未推送、未部署 |
| Wiki | `llm-wiki/wiki/backend.md`、`ops.md`、`README.md` 已更新 |


## 2026-11-15 — 上游 PR #8793 cherry-pick + 本地通用客户端身份改写（经 GitHub PR 合入 main，部署由用户执行）

| 项目 | 记录 |
| --- | --- |
| 合并日期 | 2026-11-15 |
| 工作分支 | `fix/antigravity-client-identity-429`（自本地 `main@51b330cf8` = github/main，已含 0.2.21、PR #8759、#8680、#8829） |
| 上游来源 | `Wei-Shaw/sub2api` PR [#8793](https://github.com/Wei-Shaw/sub2api/pull/8793)（Fix #8791），核验时仍 open；head `7478a34e7f660f855edf0f02b2a35b7f4073d59e`，`fix(antigravity): neutralize Pi identity in system prompts` |
| 合入方式 | `git cherry-pick -x 7478a34e7`，生成 `d3051740c`；不建合并父。PR base 同为 `530c5e3a4`，README 赞助商提交未带入 |
| 改动路径 | `backend/internal/pkg/antigravity/attribution_test.go`（blob 等于 PR head）、`request_transformer.go`（相对 PR head 的差异恰好是本地已有的 #8829 两行） |
| 冲突文件 | 无冲突 |
| 处理方式 | 原样采用 PR：`systemIdentityOpeners` 增加 Pi 身份句。另因部署 #8829 后生产 Cline 请求仍 429，本地新增 `client_identity.go`：专用规则未命中时，system 块开头 `You are <名字>`（内置产品名 / 环境变量 `SUB2API_ANTIGRAVITY_IDENTITY_NAMES` / 大写名字且同句含 agent 类描述词）改写为 `You are an AI agent`，保留后半句；`Antigravity`/`Gemini` 不改；`NeutralizeSystemIdentity` 末尾一行改为调用它。作用于全部 Antigravity 链路（gemini-* 与 claude-* 映射），其他平台不调用 |
| 生产实测（改代码前，118，分组 21，`claude-opus-5-5` → Antigravity Claude 模型，每次 429 后间隔 72s） | Cline 原请求 429；仅首句换成 `You are an AI agent.` 200；system 仅 `You are Cline, an AI coding agent.` 429、仅 `You are an AI agent.` 200；OpenCode `You are OpenCode, the best coding agent on the planet.` 429、改写结果 200；新代码对 Cline 原请求的实际改写结果 200 |
| 验证 | gofmt 无输出；`go build ./...`、`go vet -tags=unit`（antigravity、service）通过；新增 `TestNeutralizeSystemIdentity_ClientIdentity`、`TestCompileKnownClientIdentity_ExtraNames`、`TestTransformClaudeToGemini_NeutralizesClientIdentity`、`TestAntigravityClientIdentityAcrossProtocols`（chat/responses/messages × gemini/claude）、`TestInjectAntigravityGeminiClientIdentity` 通过，去掉调用后 4 个失败；golangci-lint v2.14.0（全量参数，antigravity、service）0 issues；`-tags=unit` `./internal/pkg/...`、`./internal/handler/...` 全部通过；service 唯一失败为既有时序用例 `TestOpenAIWSPassthroughFirstTokenFollowsTTFTMode`，单独重跑通过 |
| 边界 | 生产实测只覆盖分组 21 的 Antigravity Claude 映射，未测 gemini-* 映射；`/v1/messages` 中 role=system 的消息不经改写（既有缺口）；裸 429 冷却整个 scope（上游 #8836）未合入；未部署（用户自行部署） |
| Wiki | `llm-wiki/wiki/backend.md`、`ops.md`、`README.md` 已更新 |


## 2026-11-17 — 0.2.22（待用户审核，未提交）

| 项目 | 记录 |
| --- | --- |
| 合并日期 | 2026-11-17 |
| 工作分支 / 本地基线 | `feature/hy/10235_merge_sub2api_222` / `main@be6d173efcda73bcbd8313d7bb7d7627702e35e6`（= github/main） |
| 上游分支 / 提交 | `Wei-Shaw/sub2api main` / `15871f904056f548dd874a1d069ffc6cdf777b78`，0.2.22（共同祖先 `6dd5a045b`，0.2.21） |
| 合并提交 | 未创建；`git merge --no-commit --no-ff`，MERGE_HEAD 保留指定 SHA，等待用户审核 commit |
| 范围 | 187 commits、340 上游路径；61 双方修改、279 仅上游、775 仅本地 |
| 冲突文件 | 10 个文本冲突：`handler/openai_page_context.go`、`openai_page_context_test.go`、`openai_gateway_handler.go`、`service/openai_responses_tool_schema.go`、`repository/dashboard_aggregation_repo.go`、`dashboard_aggregation_group_usage_test.go`、`migrations/group_usage_rollup_migration_test.go`、`CreateAccountModal.vue`、`EditAccountModal.vue`、`cmd/server/wire_gen.go`；另有 PG 验证发现的语义冲突 1 个（上游隔离 schema 用例缺本地组织汇总函数） |
| 处理方式 | 本地 cherry-pick 的 #8680 被上游关闭、改合 #8769，两者只部分重叠：上游识别的 Codex 独立上下文采用上游改写，上游未覆盖的 7 个生产者（`browser_tabs`、`proposed_plan`、`untrusted_content`、3 个 `guardian_*`、`cloud_threads/send_message`）保留 #8680 原样转发，落在本地新文件 `handler/openai_standalone_context.go`（首版整体撤除造成的 HTTP 400 回退由独立复核发现并已修复）；#8759 双方一致；#8829/#8793 本地改写保留。工具 schema、账号弹窗、迁移测试双方并存；分区删除采用上游流程，本地组织日汇总整月标脏经 `monthStart` 参数接入同一事务，测试补标脏期望与隔离 schema 夹具；`wire_gen.go` 重新生成。未修上游 bug |
| 验证 | 前端 lint/typecheck/build 通过，Vitest 440 files / 3657 tests（独立 TEMP 重跑）通过；Go unit 全量 0 失败；#8680 兼容修复后审核方 11 个场景 11/11 放行，unit 全量重跑仅既有图片代理时序用例偶发失败一次（隔离与 handler 包重跑通过），lint 重跑 0 issues；default/integration 各仅上游 TTFT 时序用例失败，纯上游快照复现；隔离 PG 18.3 迁移 332→334，repository 包（仓库外副本补 DSN）852 顶层通过、仅 Redis 子用例失败；Ent/Wire 无漂移；normal/embed build 通过；golangci-lint（go1.27.4 构建）增量与 Windows/Linux 全量 0 issues；tidy 差异同 0.2.21 |
| 本地功能 / 文档 | `docs/features/` 零变更；wiki（README/backend/security/data/ops）、Wiki 图谱、playbook 规则已更新；台账只追加；旧文档目录未恢复 |
| 唯一审核记录 | `docs/upstream-sync/2026-11-17-v0.2.22/review.md` |

## 2026-11-18 — 0.2.23（待用户审核，未提交）

| 项目 | 记录 |
| --- | --- |
| 合并日期 | 2026-11-18 |
| 工作分支 / 本地基线 | `feature/hy/10236_merge_sub2api_223` / 本地 `main@d8dab5fad236a73a22f9701094931c85f7d08ca0`；原 main 的未提交改动保留，本轮使用独立 Git worktree |
| 上游分支 / 提交 | `Wei-Shaw/sub2api main` / `2af3f1e15c98c893a89255a037f551046883b8c0`，0.2.23；共同祖先 `15871f904056f548dd874a1d069ffc6cdf777b78` |
| 合并提交 | 未创建；`git merge --no-commit --no-ff`，MERGE_HEAD 保留指定 SHA，等待用户审核后 commit |
| 范围 | 32 commits / 90 上游路径；15 双方修改、75 仅上游、819 仅本地路径 |
| 冲突文件 | 1 个文本冲突：`backend/internal/service/openai_gateway_messages.go` |
| 处理方式 | 上游要求终态嵌套 `response.usage` 优先，本地已有相同顺序并含兼容缓存补充；保留本地完整段落，删除合并产生的重复赋值，最终该文件等于第一父。其余 14 个双方改动文件逐项保留双方增量；GPT-6.2、缓存 TTL 计费、渠道 Ultrafast、idle failover 与性能改动采用上游。未修上游 bug |
| 验证 | Go default/unit/integration 全量均退出 0（Docker/外部依赖跳过边界单列）；前端 lint/typecheck/build 通过，完整 Vitest 3660/3661 通过，唯一文案断言失败在纯上游复现、第一父通过，原样保留。PG 迁移 334→335，既有 checksum 不变；扩大回归 853 顶层通过、1 次并发时序失败，第一父整包与双方各 3 次精确复跑均通过；部分选集的订阅夹具残留在第一父同样复现。Ent/Wire 末轮零漂移；增量、Windows/Linux 全量 lint 均 0 issues；normal/embed 构建及 tidy 最终结果见 review |
| 本地功能 / 文档 | `docs/features/` 26 份文档零修改/零删除；本地独有功能与权限/路由接线保留；6 个 wiki 页、组件 README 与 Wiki 图谱已更新；台账只追加，旧文档目录未恢复 |
| 唯一审核记录 | `docs/upstream-sync/2026-11-18-v0.2.23/review.md` |

2026-11-18 工作位置更新：按用户要求，将同名分支的未提交合并迁回 `E:/allsite/xyai`，并快进纳入最新本地 `main@74af5ac80ab13c8bc0c134a674c75fbf07e17072` 的演示文件删除和 Grok wiki 补充。迁回后的暂存树与“原审核树 + 最新 main 增量”精确相等，backend/frontend 与已测试版本逐树一致；MERGE_HEAD 仍为指定 `2af3f1e15c98c893a89255a037f551046883b8c0`，未提交。原始验证基线和结果保留在上表，当前工作位置及迁移核对并入同一份 review；恢复备份与测试证据仍留在仓库外。

同次迁移清理完成：`E:/tmp/xyai-merge-223-20261118/worktree` 已取消 Git worktree 登记并删除实际目录；原有测试日志、快照和迁移恢复备份保留在其父目录，未删除其他任务的工作树。

## 2026-11-23 · 0.2.24

| 项目 | 记录 |
| --- | --- |
| 工作分支与第一父 | `feature/hy/10238_merge_sub2api_224`，本地 `main@80034d8eb6c63a552ed1aca051ebacde232e53b0` |
| 上游分支与提交 | `Wei-Shaw/sub2api main@328db26f450edbdf9f8d4344a3ea903ac6396842` |
| 合并提交 | 待审核，保留 MERGE_HEAD |
| 文本冲突 | `chatcompletions_responses_bridge.go`、`routes/gateway.go`、`openai_responses_namespace.go`、`openai_responses_tool_schema.go`、`AccountActionMenu.vue` |
| 裁决 | 上游 stop、路由字段检查、扫描优化和刷新提示并入本地行为；保留归档/拦截、具名上下文、schema 校正与子管理员权限。上游完整覆盖的两种 Codex 上下文改用上游实现 |
| 验证 | 前端 3700/3700、构建通过，Go default/unit/integration 全量已结束。WebSocket 时序断言两父均复现；独立 PG/Redis 仓储与审计套件通过，Windows 发布权限断言在第一父复现。详见[本轮审核](2026-11-23-v0.2.24/review.md)第 5、6 节 |

## 2026-11-24 · 0.2.25

| 项目 | 记录 |
| --- | --- |
| 工作分支与第一父 | `feature/hy/10240_merge_sub2api_225`，本地 `main@acc17da790dc776ec4f48154c520a9144a0783c1` |
| 上游分支与提交 | `Wei-Shaw/sub2api main@0f6671457132425d1b84f3d80536b53e02942424` |
| 合并提交 | 待用户审核后创建，MERGE_HEAD 保留 |
| 文本冲突 | `frontend/src/components/account/CreateAccountModal.vue` 与 `frontend/src/components/account/__tests__/EditAccountModal.spec.ts` |
| 处理 | 合入上游分组同步状态与 mock，保留本地兼容预设、时区和风险检查。GPT 降智后台探测适配新请求头签名，列表与创建表单沿用账号操作员权限 |
| 验证 | Go 默认及集成全量、独立 PG/Redis 套件、Go lint、前后端构建和健康检查通过。Go unit 的时序失败在两父复现，Vitest 的样式失败在指定上游复现。Windows 平台限制和逐项结果见[本轮审核](2026-11-24-v0.2.25/review.md) |

## 2026-11-28 · 0.2.26

| 项目 | 记录 |
| --- | --- |
| 工作分支与第一父 | `feature/hy/10242_merge_sub2api_226`，本地 `main@3a5c9453a0d97d67645209c8ce76acc405cda962` |
| 上游分支与提交 | `Wei-Shaw/sub2api main@f53641e53c8da5efd959595c1eac696bdc0a3a57` |
| 合并提交 | 提交前待审核，保留 MERGE_HEAD |
| 冲突 | 后端 config.go、content_moderation_repo_test.go、content_moderation.go、openai_gateway_responses_chat_fallback.go，前端 AccountsView.vue、RiskControlView.vue；完整路径见本轮审核 |
| 处理 | 保留大请求默认值、Prompt Risk 和受限角色边界。采用上游队列、工具请求账号切换、代理计数与图片安全命中展示 |
| 验证 | Go 三套全量、隔离 PG/Redis 和安全审计、前端 3837 项、增量/全量 Go lint、构建与回环健康检查通过。Windows 平台的两项原生权限验证和已有 tidy 差异见[本轮审核](2026-11-28-v0.2.26/review.md) |

## 2026-12-03 · 0.2.27

| 项目 | 记录 |
| --- | --- |
| 工作分支与第一父 | `feature/hy/10243_merge_sub2api_227`，本地 `main@e777ad2cb9c4d049a7b14b9f0cc2204df15ba775`。解决与验证在临时工作区的 `feature/hy/10244_merge_sub2api_227` 完成后逐树迁回 |
| 上游分支与提交 | `Wei-Shaw/sub2api main@4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5`（tag `v0.2.27`） |
| 合并提交 | 提交前待审核，保留 MERGE_HEAD |
| 冲突 | 后端 content_moderation_handler.go、openai_gateway_handler.go、coordinator_legacy.go、prompt_types.go、content_moderation.go、content_moderation_runtime_cache_test.go、openai_gateway_forward.go，前端 RiskControlView.vue；完整路径见本轮审核 |
| 处理 | 保留 Prompt Risk 接口与面板、judge 回环头、Token Analysis 传输标记。采用上游排除账户、`Retry-After` 下发、连接重置重放和 `agent` 独立上下文归一化；排除账户同时豁免 Prompt Risk（本轮合并裁决），本地 `agent/browser_tabs` 分支与 `copyFailoverRetryAfter` 由上游取代 |
| 验证 | Go 三套 tag 全量、增量与全量 Go lint、前端 3855 项、ESLint、类型检查、生产与 embed 构建通过。本机无 Docker，仓储数据库用例被跳过，独立 PostgreSQL / Redis 与启动健康检查未执行，见[本轮审核](2026-12-03-v0.2.27/review.md) |

## 2026-12-07 · 0.2.28

| 项目 | 记录 |
| --- | --- |
| 工作分支与第一父 | `feature/hy/10246_merge_sub2api_228`，本地 `main@51321e10decdeb4e6913b484f3a334ae70f2e59f` |
| 上游分支与提交 | `Wei-Shaw/sub2api main@aa5d53fe81509314f371d53e3b3aa6495ac88b00`（0.2.28） |
| 合并提交 | 提交前待审核，`MERGE_HEAD` 保留指定上游 SHA |
| 文本冲突 | 后端 apicompat/types.go、routes/gateway.go、service/admin_account.go、service/openai_plugin_transport.go；前端 OllamaCloudUsageCell.vue、CreateAccountModal.spec.ts、EditAccountModal.spec.ts。完整路径和裁决见本轮审核 |
| 处理 | 采用跨平台账号池、Ollama Cloud、压缩、缓存和 WebSocket 续链合同。保留本地归档/拦截、传输标志、时区、受限角色与 Codex 入口白名单，为组织报表补齐新增平台筛选 |
| 验证 | 三方消息矩阵、前端 3916 项、Go 全量验证及隔离 PG/Redis 的结果、首轮波动和平台限制见[本轮审核](2026-12-07-v0.2.28/review.md) |

## 2026-12-08 · 0.2.28 审核通过并合回 main

| 项目 | 记录 |
| --- | --- |
| 上游同步 | `feature/hy/10246_merge_sub2api_228` 已创建双亲合并提交 `cf757a31c89fdb27a38b40bb6c9898624e4676b4`，第二父为 `Wei-Shaw/sub2api main@aa5d53fe81509314f371d53e3b3aa6495ac88b00`。7 个上游同步冲突的裁决见上一条与本轮审核。 |
| 主分支合回 | `fef7adf5c73bc4763e435e793380164077467ede`，第一父为当时的最新 main `0b869cd958cf6aa1b6fd495fd581ff6e517990bb`，第二父为上述审核提交。无文本冲突，双方的运维说明自动合并。 |
| 主线保留 | `01ff14957`、`92d4a2f3a`、`0b869cd95` 三个提交均在 main 祖先链中。最终集成树的测试与重跑记录见[本轮审核](2026-12-07-v0.2.28/review.md)。 |

## 2026-12-14 · 0.2.29 提交前审核

| 项目 | 记录 |
| --- | --- |
| 分支与基线 | `feature/hy/10247_merge_sub2api_229`，第一父为快进后的本地 `main@bff53496f9b23f4b16e67f40d154f5abd2e8d901` |
| 上游分支与提交 | `Wei-Shaw/sub2api main@b0d97176144fddc6e860a011bb43e10397650165`，版本 0.2.29 |
| 合并提交 | 待审核，尚未创建。保留 `MERGE_HEAD`，未推送、未部署 |
| 文本冲突 | `backend/go.mod` 和 `backend/internal/service/` 下的 `admin_account.go`、`openai_bulk_account_settings.go`、`openai_reasoning_effort_policy.go`、`openai_ws_v2_passthrough_adapter.go` |
| 处理 | 采用上游依赖版本、中转计费校验与通用推理策略，保留本地直接依赖、时区和 Grok 自动强度。`openai_gateway_chat_completions.go` 另适配上游替换的归一化函数，按映射后模型处理默认等级。未额外修复上游缺陷 |
| 验证 | Go 默认、unit、integration 全量命令均退出 0。前端 3,949 项全过，独立仓储 905 项通过、6 项跳过。生成、构建、静态检查和本机冒烟通过。Grok 既有入口差异、平台限定测试失败及跳过明细见[本轮审核](2026-12-14-v0.2.29/review.md) |

## 2026-12-14 · 0.2.29 审核通过并合回 main

| 项目 | 记录 |
| --- | --- |
| 上游同步 | `feature/hy/10247_merge_sub2api_229` 合并提交 `dfca5c0b3127788e4cb27fc4e9f6b172d1eec686`，第二父为 `Wei-Shaw/sub2api main@b0d97176144fddc6e860a011bb43e10397650165` |
| 主线合回 | `21a33d86c730d48c706d70042a3fdec1b8f12e99`，第一父为 `bff53496f9b23f4b16e67f40d154f5abd2e8d901`，第二父为上述同步分支合并提交。合回无冲突，文件树与审核通过版本一致 |
| 处理与验证 | 上游同步的五个文本冲突和默认推理等级适配见上一条。保留本地功能和上游按模型处理 `max` 的规则，不应用混合输入补丁。Responses 入口 72 项与上游一致。Go、前端、隔离数据库和平台限制见[本轮审核](2026-12-14-v0.2.29/review.md) |

## 2026-12-17 v0.2.30（待审核）

- 工作分支 `feature/hy/10249_merge_sub2api_230`，基线 main `cec8f2290acd93cd11a6f1ed10bedbb46ac9f3c1`，上游 Wei-Shaw/sub2api main `bbdd6de93857a7c3c1a678488f9a963ba4406896`，合并提交待审核后生成。
- 冲突位于 backend/internal 下的 server/routes/gateway.go、service/openai_gateway_forward.go、service/openai_gateway_request_body.go、service/openai_gateway_usage.go 和 service/openai_reasoning_effort_policy.go。保留路由保护、Astra 与图片计费，采用上游缓存、活动更新解析和视频多轮计费。
- Go 默认、unit、integration、隔离仓储、前端测试和前后端构建通过。跳过项和测试适配见[审核记录](2026-12-17-v0.2.30/review.md)。

- 2026-12-18 补记：v0.2.30 合并提交 `6772aa17ea3e2467b55c4d5ef23a158f6836c912` 已纳入本地 main，双方父提交与上述基线、上游 SHA 一致。

## 2026-12-21 · v0.2.31

- 工作分支 `feature/hy/10250_merge_sub2api_231`，本地 main `792b25eb991aaf0e23ce2505131b44452fc59d30`，上游 Wei-Shaw/sub2api main `eb78a3370021d777dba47b3c5774e8165c49eea3`。合并提交待审核后生成。
- 冲突文件为 backend/cmd/server/{wire.go,wire_gen.go}、backend/internal/server/routes/gateway.go、backend/internal/service/{content_moderation.go,content_moderation_redact.go,model_protocol_catalog_test.go,openai_gateway_chat_completions_raw.go,openai_gateway_messages.go,openai_quota_service.go,ratelimit_service_ollama_429_test.go,subscription_service.go}、frontend/src/components/layout/AppSidebar.vue、frontend/src/views/admin/RiskControlView.vue。
- 采用上游生命周期、脱敏、渠道开关和冲突重叠测试，保留本地任务、归档拦截、Prompt Risk、用量解析、只读额度与部门权限。Go 三套、隔离仓储、安全审计、Vitest 与构建通过，Windows lint 7 项及 tidy 差异见[审核记录](2026-12-21-v0.2.31/review.md)。

- 2026-12-22 复核修正（未提交）：上一条中“采用上游脱敏”改为保留本地原文日志与 12000 字摘要，上游规则备用。`/v1beta/interactions` 补齐归档、请求拦截与 Prompt Risk 接入，初次合并时三者实际未生效。`tools/netprobe` 采集器改为识别 Supervisor 的 Worker。service、handler、server 的 Go unit 与默认测试、vet、Linux 构建、探针与发布工具测试通过，上游审核漏读 `user_input` 只登记不修。见[审核记录](2026-12-21-v0.2.31/review.md)。

- 2026-12-22 补记：v0.2.31 合并提交 `0a4540dfe42fbe31e07758ebca914d7d66b28371`，已含上述复核修正，双方父提交与本节基线、上游 SHA 一致。

## 2026-12-22 同步 v0.2.32

- 从 main@00df3ef582b9f89d49ea79adbae68330f9e98681 创建 `feature/hy/10252_merge_sub2api_232`，合入 Wei-Shaw/sub2api main@998890b2d8841464191cea06a297b27d39adb2f6。合并提交待审核后创建。
- 唯一冲突 `backend/internal/service/openai_gateway_passthrough.go`，保留 Astra 压缩重试强度重算，按上游每轮记录实际模型，去掉已失效的提前赋值。未另修上游问题。
- Go 三套、隔离数据库补测、前端全量、构建和健康检查通过。跳过范围、复跑、Windows 全量 lint 和 tidy 既有差异见[审核记录](2026-12-22-v0.2.32/review.md)。

- 2026-12-23 复核修正（未提交）：上游对 Claude 5.6 拒绝 temperature，使本地 Prompt Risk 语义复核恒定失败并放行，改为去掉该字段重试一次。补齐审核记录和 wiki 漏列的兜底价变化，更正 Token Analysis 文档中透传 `upstream_model` 的说明。非透传压缩换模的响应模型误判属上游问题，只登记不修。见[审核记录](2026-12-22-v0.2.32/review.md)。

- 2026-12-23 审核通过并提交：v0.2.32 合并提交 `6294da4fe`，父提交为 `00df3ef58` 与上游 `998890b2d`，已含上一条修正。随后在同一分支合入本地 `feature/hy/10251_astra_effort_level@27d817532`（Astra 全局与分组档位），合并提交 `09edac078`，无文本冲突。上游 105 个文件与 10251 的 45 个文件逐行核对，双方改动均保留。审核后另修三处：全局档位保存后回读失败仍立即生效，不限制的分组把后缀档位明确发给上游，“使用密钥”弹窗不再写入 `model_reasoning_effort`。Go 三套、前端全量与增量静态检查的结果见[审核记录](2026-12-22-v0.2.32/review.md)。未推送、未部署。

## 2026-12-27 同步 v0.2.33

- 从本地 main@0c20ef5a3edf3d92e2db665f2db0abd9995f04a8 创建 `feature/hy/10254_merge_sub2api_233`，合入 Wei-Shaw/sub2api main@efc24fdc0bc22376cb0c5652960c4637269155b9，与 v0.2.33 一致。合并提交待审核后创建。
- 冲突文件为 config.go、composite_platform.go、gateway_compat_effort_policy_test.go、content_moderation_repo.go、openai_account_scheduler.go、openai_gateway_messages.go、openai_reasoning_effort_policy.go、openai_ws_forwarder_ingress.go、openai_ws_v2_passthrough_adapter.go、ReAuthAccountModal.vue、RiskControlView.vue。保留本地归档、拦截、Prompt Risk、Grok 和 Astra 策略，通用档位、风控及 Google 重授权采用上游逻辑。本地 Antigravity 测试复用上游 gzip 解压助手。未另修上游缺陷。
- Go 三套、隔离库补测、前端 4067 项、生成、构建、隔离启动与增量 lint 通过。无 Docker，隔离仓储仍跳过 7 项，Windows 全量 lint 有 7 项既有 unused。详见[审核记录](2026-12-27-v0.2.33/review.md)。

- 2026-12-27 复核修正（未提交）：子管理员查看 Claude 用量不再撤销账号限流。分组回落到 Composite 后，Responses 和 Chat 的 Astra 改用新分组的档位与上限。Grok 自动档在 Composite 别名下按公开模型名匹配映射。过滤后换主机重试保留选号时核对过的代理。均补回归用例，Go unit、vet 与增量 lint 通过。Composite 映射改按公开模型名匹配，上线前需检查现有配置。见[审核记录](2026-12-27-v0.2.33/review.md)。

- 2026-12-27 已提交合并 `850f3e1fdb4f90492bad110d9dbc3523ce878f05`，父提交依次为本地 main `0c20ef5a3` 与上游 `efc24fdc0`。已包含上述复核修正。提交前重跑 handler 与 service 的 65 个顶层专项用例，含 5 个新增回归用例，均通过。未合回 main。
