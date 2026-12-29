# 运维, 配置与验证基线

## 上游同步 0.2.33

- gateway.alpha_search.max_concurrent_per_user 默认 3，设 0 关闭。独立 /alpha/search 等待 gateway.alpha_search.wait_timeout_seconds 默认 15 秒，超限返回 429。
- gateway.openai_first_output_timeout_max_switches 默认 1，允许 1 至 3。gateway.openai_request_filtered_hosts 默认空，控制渠道 400 过滤后的跨主机重试。核对 backend/internal/config/config.go。
- Antigravity 流式请求体默认 gzip，os_type 和 arch 取运行环境。升级前核对出口代理对压缩请求的支持和账号环境变化。

## 上游同步 0.2.32

`security.url_allowlist.upstream_hosts` 默认新增 `api.minimax.cn`，用于 MiniMax 国内站新版 M Plan 额度查询。启用白名单并自行覆盖列表的环境需核对该域名。默认 `security.url_allowlist.enabled=false` 未变，见 `backend/internal/config/config.go`、`deploy/config.example.yaml`。

## 上游同步 0.2.31

- Unix 默认由 Supervisor 管理 Worker，继承监听 FD。新版服务单元用 `SIGUSR2` 触发 reload，`SUB2API_NO_SUPERVISOR=1` 可回退单进程。先核对实际单元及主进程，再决定能否 reload。旧 Worker 内存中的视频文件不会迁到新进程。
- 默认模式下 systemd MainPID 是只持有监听端口的 Supervisor，业务连接、日志和 CPU/内存都在它的子进程 Worker 上。按 PID 排查连接或核对程序时用 `ps -o pid,comm,args --ppid <MainPID>` 找 Worker。热重载只换 Worker，Supervisor 仍是旧程序，`tools/astra_release.py` 会因此拒绝执行，完整 `systemctl restart` 后恢复。
- 旧链路探针包 `831fabe2db14` 只认 MainPID，sub2api 升级后会静默采不到业务连接。升级前先更新采集器或设 `SUB2API_NO_SUPERVISOR=1`，见[探针文档 §10](../../docs/features/link-probe-118-design-cn.md#10-验证)。
- `server.shutdown_drain_seconds` 默认 0，整机停止时先将健康检查置为 503。`server.shutdown_timeout_seconds` 默认 5，热重载另用 `server.graceful_reload_timeout_seconds`，默认 600。见 `backend/internal/server/graceful/` 与 `backend/internal/config/config.go`。
- 顶层 `image_task_result_ttl_seconds` 默认 86400 秒。API Key 的视频中继需账号显式开启，下面的继承规则适用于 OAuth。

## 视频暂存部署

`gateway.codex_video_read_bridge_enabled` 默认关闭，见 `deploy/config.example.yaml`。账号显式值优先，其次渠道，最后取全局。多副本启用前，应按 Authorization 让上传、Responses 和删除命中同一实例。文件仅存进程内存，重启即失效，Redis 不共享文件。排查先核对开关、实例和 15 分钟有效期。

## 非流式请求断开后续跑

`gateway.non_stream_client_disconnect_timeout` 默认 `1800` 秒，取值 0 或 30–3600，见 `deploy/config.example.yaml`。`GatewayHandler` 的 Messages、Chat Completions、Responses 非流式请求在客户端断开后继续等上游，拿到响应照常计费。等待期间用户和账号的并发名额不释放，最长占用到该上限。设为 0 恢复断开即取消。流式请求和 `OpenAIGatewayHandler` 入口不走这条逻辑，等待响应头仍受 `gateway.response_header_timeout` 约束。断开后最终没有计费的请求记 `gateway.nonstream_client_disconnected_unbilled`，带原因、上游状态码和等待时长。实现见 `backend/internal/handler/gateway_nonstream_drain.go` 与 `backend/internal/service/nonstream_client_disconnect.go`。

## 压缩、分组隔离与 WebSocket 桥接

| 入口 | 生效条件与默认行为 |
| --- | --- |
| `gateway.upstream_gzip_request_hosts` / `GATEWAY_UPSTREAM_GZIP_REQUEST_HOSTS` | 默认空。支持主机名与 `*.example.com`。原生 HTTP transport 对可重放、未编码、16 KiB 至 64 MiB 的 JSON 尝试 gzip，压缩后的长度须低于原长度的 90%。4 个压缩槽已满时直接发送原请求。 |
| 账号 `extra.codex_request_compression` | 默认关闭。OpenAI OAuth / Setup Token 可为 ChatGPT Codex Responses 的 HTTP POST 启用 zstd，精确匹配端点。子路径、WebSocket 和已有 Content-Encoding 的请求沿用原传输。 |
| `simple_mode.group_isolation` / `SIMPLE_MODE_GROUP_ISOLATION` | Simple 模式默认使用原调度范围。启用后，有组 Key 只用组内账号，无组 Key 只用未分组账号。 |
| `gateway.openai_ws.http_bridge_threshold_bytes` | 默认随上游握手头 `x-codex-websocket-max-message-bytes` 调整，获知前回退 15 MiB。 |

四份标准 Compose 文件均传递 `SIMPLE_MODE_GROUP_ISOLATION`。gzip 主机名单可写进服务配置文件；使用环境变量时须传入后端容器。

OpenAI 流已向客户端输出后失败会记录 `stream_failed_after_output`。选号失败的模型冷却诊断带请求 ID，诊断结果合并并发查询并缓存 5 秒。同账号重试日志记录实际生效的次数上限与剩余等待预算。

## Antigravity 思考摘要与 OpenAI 传输冷却

- `gateway.retry_after_max_seconds` 默认 `300`：下发给客户端的 `Retry-After` 秒数上限，非正数回退默认值。上游或账号池给出的恢复时间可能长达数小时，客户端按原值冷却会长时间挂起。
- `gateway.antigravity_gemini_omit_include_thoughts` 默认 `false`，也可由 `GATEWAY_ANTIGRAVITY_GEMINI_OMIT_INCLUDE_THOUGHTS` 设置。启用时，Antigravity 的 Gemini Chat Completions / Responses 流省略显式摘要请求，由上游决定是否输出；无数据的思考阶段仍受流空闲超时约束。
- OpenAI 连接不可达的账号冷却为 30 秒，代理凭据被拒绝为 10 分钟。已有的禁用传输冷却开关覆盖两类。OpenCode 出站 User-Agent 的默认版本为 `1.19.6`，可用 `OPENCODE_USER_AGENT_VERSION` 覆盖。

## 0.2.25 验证入口

Go 工具链为 1.27.4，`github.com/gorilla/websocket` 使用上游固定的 `v1.5.4-0.20240701034025-d67f41855da4`。Go 三套构建标签、独立 PostgreSQL/Redis、前端与发布工具的验证见[本轮审核](../../docs/upstream-sync/2026-11-24-v0.2.25/review.md)。

## 0.2.24 验证入口

- 上游版本文件为 `backend/cmd/server/VERSION`，Go 1.27.4，原有前端锁文件适用。新增 Exa 可在 Web Search Emulation 的提供商列表中配置。
- 默认、unit、integration 全量 Go 测试，前端 Vitest、类型检查与构建，以及数据库测试环境与失败归属见 [本轮审核](../../docs/upstream-sync/2026-11-23-v0.2.24/review.md)。

## 0.2.23 运行与验证入口

- Go 维持 1.27.4；前端 package.json / pnpm-lock.yaml 与第一父相同。Windows 需显式使用同版本 GOROOT/编译器与由 Go 1.27.4 构建的 golangci-lint；各测试套件使用独立 GOTMPDIR，前端使用独立 TEMP/TMP。
- 新增 `252_channel_pricing_ultrafast_multiplier.sql`，存量卡 NULL 继续继承默认倍率；唯一新增迁移与本地同号文件共存，升级前后核对完整文件名与 checksum。无 Ent schema、Wire provider、新配置或环境变量变化。
- 全量 default/unit/integration、隔离 PG、前端测试与构建、生成一致性、lint 和失败归属均记录在 `docs/upstream-sync/2026-11-18-v0.2.23/review.md`。无 Docker 时 repository 整包跳过不能记作数据库通过；不为合并修复上游原生 bug。
- postgres-only 局部测试选择也可能受同一进程先前夹具残留影响：订阅列表用例应在全新库单独复核，并与第一父同选集对照，不能直接归因于合并。已确认的一组选择在两侧均残留 4 条订阅、导致相同 6 个子用例失败；独立订阅 suite 全部通过，细节见本轮 review。

## 0.2.22 运行与验证要点

- Go 升至 1.27.4（上游 #8767）。本机 golangci-lint 须用 `GOTOOLCHAIN=go1.27.4` 重建，go1.27.0 构建的旧二进制结果不可信。
- 新 migration `251_group_force_openai_ultrafast.sql`（加列，默认 false）与 `251_group_usage_rollup_nonblocking_build.sql`（`SET LOCAL lock_timeout = '5s'`，`usage_group_rollup_state` 加 `expired_before`/`building_until`/`build_dirty_from` 并替换失效函数与触发器）。与本地 `251_token_analysis_prefix_fingerprint.sql` 同前缀，按完整文件名执行。部署时 state 行被长事务占用会 5s 超时；该迁移在事务内执行，失败整体回滚且不写 `schema_migrations`，等长事务结束后重启即可重跑，不手工标记已执行。
- `concurrency.ping_interval` 允许 0（禁用并发等待期间的 SSE ping，避免提前提交 HTTP 状态）；非零仍须 5–30 秒，缺省行为不变。
- usage 保留期清理删除月分区时锁等待 3s，超时跳过该分区并改按行删除，日志为 `[DashboardAggregation] 删除分区 ... 等待锁超时`；空分区下次清理时再删除。
- 本地 PG 验证用 postgres-only harness 时：Redis 用例需 `-skip`（否则 panic 中止整包）；上游隔离 schema 用例依赖 Docker 分支才设置的 `integrationDSN`，只在仓库外副本补设后运行。vitest 出现大量 ENOENT/0 用例时先换独立 `TEMP` 重跑。
- 全量 default/unit/integration、lint、前端与构建结果见 `docs/upstream-sync/2026-11-17-v0.2.22/review.md`。

## 请求体自适应预算与 0.2.21 验证入口

- `gateway.request_body_memory_budget_bytes` 未在配置或非空环境变量中指定时，启动检测进程可用内存上限（Linux 同时检查 cgroup），默认 `max(内存上限 / 4, 1 GiB)`；显式正数固定预算、0 关闭。空环境变量不阻止自动计算，检测失败沿 1 GiB。示例 YAML 中显式配置会固定其值；大实例升级前应确认预期预算。
- 0.2.21 时 Go 为 1.27.3（0.2.22 起 1.27.4），前端 package/lockfile 未变；Ent usage schema 新增缓存时长字段，需要生成 Ent/Wire 并复核第二次无漂移。生成工具临时增加的 go.sum checksum 不混入合并。
- 固定上游 0.2.21 的全量 default/unit/integration、隔离 PG、lint、前端和构建结果集中在 `docs/upstream-sync/2026-11-11-v0.2.21/review.md`；不以无 Docker 时 repository 的整包跳过代替数据库验证。
- 该版本新增 `TestOpenAIWSPassthroughFirstTokenFollowsTTFTMode` 的第二轮耗时下界断言有时序敏感失败：unit 全量失败，合并结果三次复跑 2 pass/1 fail，指定上游原始快照 1 pass/2 fail。测试与核心 relay 原样保留，等待上游处理；不得把专项偶发通过或构建通过表述为全量 unit 全绿。

## 2026-11-03 PR #45–#47 合并后验证

- 固定 `main@0157f2c79`，前端 lint/typecheck、423 files / 3456 tests 和 build、Go normal/embed build、时间轮文件集 `-race -count=3` 通过。隔离 PostgreSQL 18.1：部门/成员/订阅 38 顶层通过（2 个性能用例 skip），受限管理密钥 `-tags=unit` 专项 57 顶层通过、0 skip；临时库已停止。
- 全量尚未全绿：unit 的两个分区清理 SQL mock 失败在合并前 `7d0f760fc` 复现；Command Code 协议用例当前精确复跑 2 pass / 1 fail、合并前 1 pass / 2 fail。PR #45 已修复默认 effort `none` 的既有 unit 失败。
- 默认全量曾出现一次 `TestPassthroughLifecycle_ResponseCreatedTimeoutClosesWithoutFailover` 关闭帧超时；unit/integration 全量及当前/基线各 3 次精确复跑通过，根因未闭环。全量 lint 34 项分布在本轮未改文件，增量 lint 0；integration 命令退出 0 但无 Docker 的 repository 整包跳过，另有 18 显式 skip，不能称完整集成通过。
- 分区清理 SQL mock 与 Command Code 目录缓存键碰撞已由 PR #48（`c1858e06c`）修复；WebSocket 关闭帧时序与全量 lint 34 项见 `docs/features/technical-debt-board-cn.md` TD-045、TD-004。原验证报告已移出仓库（最后存在于 `26f6363af`），未做真实账号浏览器或生产端到端验收。

## 0.2.20 配置与验证入口

- 新配置（默认值）：`mcp.public_url`（`MCP_PUBLIC_URL`，空=关闭 MCP/OAuth；非回环必须 HTTPS，路径固定 `/api/v1/mcp`）；`gateway.disable_openai_transport_error_cooldown`（false）；`gateway.request_body_memory_budget_bytes`（0.2.20 为 1 GiB；现行自动默认见页首，显式 0 禁用）；`gateway.request_body_read_timeout_seconds` / `downstream_write_timeout_seconds`（120，单次读/写 idle，0 禁用）；`gateway.sse_queue_max_bytes`（8 MiB）、`sse_event_max_bytes`（0=继承 max_line_size）、`sse_event_max_lines`（4096）。部署说明见 `deploy/EDGE_SECURITY.md`、`docs/mcp.md`。
- 前端依赖升级 vue-i18n 11.4.16：本机默认 npm registry `192.168.5.16:4879` 缺 `@intlify/*@11.4.16`（404），frozen install 需临时加 `--registry=https://registry.npmmirror.com/`（锁文件 integrity 仍校验，不改全局配置）。部署机构建同样要能拉到该版本。
- 后端依赖：MCP go-sdk v1.4.1、brotli v1.2.7、klauspost/compress v1.20.2、x/oauth2（indirect）；Go 仍 1.27.3。Wire 有新 provider（MCP OAuth），需 `go generate ./cmd/server` 后还原 go.sum 里的 subcommands checksum；Ent schema 无变化。
- 验证顺序同 0.2.19（default → unit → integration 依次跑、每套独立 GOTMPDIR）；结果和失败归属见 `docs/upstream-sync/2026-11-08-v0.2.20/review.md`。

## 0.2.19 合并验证入口

- 固定目标 `a9240d5016c226b341242a8c54a01a8605cbbc72`，Go 1.27.3；升级 x/net 等依赖，前端 package/lockfile 无上游变化。新增 `gateway.max_same_account_retries_gemini`：默认 4，不含首次请求；0 禁用同号重试，允许范围 0–10。
- Ent schema 和 Wire provider 均有变化，必须运行 `go generate ./ent`、`go generate ./cmd/server` 并核对生成漂移；生成工具附加的无关 go.sum 变化不混入交付。
- Windows 使用同一 Go 1.27.3 的绝对 go.exe、GOROOT/PATH、local toolchain、repo-local cache 和每命令独立 GOTMPDIR；顺序执行 default/unit/integration，避免 Ent 测试共享目录竞争。前端执行 frozen install、lint:check、typecheck、完整 Vitest/build；数据库验证使用本机新建隔离库，绝不复用生产配置。
- 受限密钥真实 SQL 用例要求 `SCOPED_ADMIN_TEST_DSN`（lib/pq keyword DSN，测试会追加 search_path 并创建临时 schema）；repository 隔离 PG 入口仍是 `SUB2API_POSTGRES_ONLY_INTEGRATION_DSN`。退出成功但 Docker/Redis/DSN 跳过必须单列。具体结果和失败归属见 `docs/upstream-sync/2026-10-29-v0.2.19/review.md`。

## 0.2.18 构建与验证入口

- 指定上游 `5c185c5c5d4f5e409e2139806e0964ae944e03e8` 将 `go.mod`、CI 版本检查和根 Dockerfile builder 升到 Go 1.27.3；前端 DOMPurify/锁文件及 follow-redirects override 同步。其余 Dockerfile 按实际源码核对，不将旧文档的“全部统一”当验证结论。
- Windows 使用 repo-local GOCACHE/GOMODCACHE、每套件独立 GOTMPDIR、Git usr/bin PATH；若宿主 GOROOT 固定到旧 Go，显式把 GOROOT/PATH 指向同一 1.27.3 工具链并设置 GOTOOLCHAIN=local，避免新 go 命令调用旧 compile。依次执行 Go default/unit/integration；前端 frozen install、lint:check、typecheck、完整 Vitest/build。退出成功但 Docker/外部依赖跳过的测试必须单独记录。
- 本轮无 Ent schema/provider 变更，不为合并重生成 Ent/Wire；新增 migration 246 与本地同号文件按完整文件名共存。实际验证结果及失败归属见 `docs/upstream-sync/2026-10-28-v0.2.18/review.md`；用户已确认提交，实际合并提交号见 README 与追加台账。

## unit service 编译状态

- 2026-10-25 `feature/hy/10220_sub_admin_accounts` 把 `backend/internal/service/gpt_quota_display_test.go` 的测试 helper 改名为 `gptQuotaPtrFloat`，`go test -tags unit ./internal/service/` 不再被 `ptrFloat` 重复声明阻塞。全量 unit service 在基线与该分支都剩 2 个既有失败：`TestApplyDefaultOpenAIReasoningEffort`（旧断言）和 `TestCommandCodeGatewayPassesThroughCatalogProtocols`（全量顺序相关，单跑通过）。
- 基线 `a058b81c6` 另可复现 repository unit 的 `TestDashboardAggregationRepositoryCleanupUsageLogsPartitionedSortsAndInvalidatesEachDropBeforeSync`、`TestDashboardAggregationRepositoryCleanupUsageLogsPartitionFailureRollsBackAndStops`：SQL mock 仍期待先 DROP TABLE，现有实现先标记用量汇总 dirty day。这两项及 effort none 旧断言不属于部门成员管理改动；复核用 `go test -tags unit -p 1 -count=1 ./internal/repository ./internal/service -run 'TestDashboardAggregationRepositoryCleanupUsageLogsPartitionedSortsAndInvalidatesEachDropBeforeSync|TestDashboardAggregationRepositoryCleanupUsageLogsPartitionFailureRollsBackAndStops|TestApplyDefaultOpenAIReasoningEffort'`。

## 0.2.17 配置与验证入口

- 同轮追加 PR #8139 固定 head `e068c3d02ff8664c1142d5f7c51a05a82f75ad3d` 的 3 文件增量；无冲突、无 schema/依赖/前端变更。叠加后流式/首输出/WS 专项 130 个顶层用例 × 3 轮通过，normal/embed 与增量 lint（0 issues）通过。service unit overlay 8438 顶层 PASS、仅 effort none 旧断言失败；default 受影响 3 包中的 OAuth 刷新时序用例首次失败，代码三方同 blob，聚焦 10/10 通过，原失败保留。其余验证沿用下述 0.2.17 阶段证据；最终结果见本轮 review，不宣称全绿。

- 从本地 `main@ded494b6dbcd6841818e494d0f694d8a96dd2b90` 创建 `feature/hy/10217_merge_sub2api_217`，固定合入上游 `b0a02a3304a0a78cdd003ddda1dd23ba02c03084`（0.2.17）；127 commits / 332 paths，4 个文本冲突、45 个双方修改路径。合并保持未提交，审核入口 `docs/upstream-sync/2026-10-19-v0.2.17/review.md`。
- 新增 `gateway.min_output_tokens` 默认 128，配置校验最低 16；控制 Chat/Anthropic 转 Responses 的最小 max_output_tokens。`gateway.gemini_cached_content_max_ttl_seconds` 默认 86400，非正数由缓存服务回退 86400；示例配置同步。
- Go 仍为 1.27.2，前后端依赖清单/锁文件未变。本轮 schema/provider 改动，需生成 Ent/Wire并复验无漂移；Windows 使用 repo-local cache、每命令 fresh GOTMPDIR、Git usr/bin PATH、`-p 1 -count=1`。Go default/unit/integration、前端全量、build、tidy 与增量 lint 分别记录，不能用跳过数据库测试替代真实验收。
- 本轮 Ent/Wire 两轮无漂移，default 54 包、前端 411 files / 3178 tests、lint/typecheck/build（1152 modules）、normal/embed build 和增量 lint（0 issues）通过；隔离 PG18.1 专项 30 顶层 / 76 PASS、0 skip，测试库已停止。正式 unit 59 包通过，但 service 受既有 ptrFloat 重复声明阻塞；overlay 补跑仅复现默认 effort none 旧断言与 Command Code 时序波动，原始上游 count=3 为 2 pass / 1 fail。tidy 仅有既有 18 行旧 checksum 差异，以上不修；完整 integration 与显式 skip 边界以审核报告为准。
- 上次 0.2.15 已由 `ded494b6dbcd6841818e494d0f694d8a96dd2b90` 提交并进入本地 main；下方历史测试结果仅描述当轮证据，本轮以 0.2.17 审核报告为准。

## 0.2.15 配置与验证入口

- 分支 `feature/hy/10216_merge_sub2api_215` 从本地 `main@cdc5178d26f5b9a9300604bf09f74e5f3e1eb18a` 创建，固定合入上游 `3a6fd1c9db07203ca308aaba69e502bc1f35b307`（0.2.15）；154 commits / 301 paths，2 个文本冲突、31 个双方修改路径。已由 `ded494b6dbcd6841818e494d0f694d8a96dd2b90` 提交并进入本地 main；历史报告 `docs/upstream-sync/2026-10-09-v0.2.15/review.md`。
- Go/CI/Docker builder 升到 `1.27.2`，CI golangci-lint 改为 `v2.14.0`；Vue/锁文件同步更新。Windows 沿用 repo-local cache、独立 GOTMPDIR、`-p 1 -count=1` 和 Git `usr/bin` PATH；不使用旧 lint exporter 验证新工具链。
- 本轮 Ent schema 和 migration 242 变更，需核对 Ent/Wire 生成漂移、迁移和平台清单回归；执行 default/unit/integration、tidy、normal/embed、增量 lint 及前端 frozen install/lint/typecheck/Vitest/build。退出码、显式 skip 和数据库前提分别记录，不把缺 Docker/DSN 的跳过称为完整集成通过。
- 新安装 `ADMIN_EMAIL` 留空时生成随机登录名，与自动密码一起仅首次日志输出；明确配置须通过邮箱/密码验证。已有部署不重新生成管理员。
- 本轮 default 54 包通过（15 skip），前端 401 files / 3101 tests、lint/typecheck/build（1148 modules）、Ent/Wire 两轮无漂移、normal/embed 和 lint 2.14（0 issues）通过。原 integration 退出 0，但有 19 skip 和 Docker 仓储整包跳过；随后新建隔离 PG18.1 补跑 migration 242/平台写入、Ops TPS、本地部门/额度相关回归，35 个顶层用例 / 45 条 PASS（含子用例），0 skip；测试库已停止，Redis/Docker 完整集成仍未覆盖。
- unit 正式命令仍受 main 既有 `ptrFloat` 重复声明阻塞；Ent 首次共享目录竞争独立复验通过。临时 overlay 补跑 service 时仍有 main 既有默认 effort none 断言失败，以及上游 Command Code 目录用例时序波动（单独复跑通过；指定上游原始源码 count=3 为 2 pass / 1 fail，确认不是合并引入）。`tidy -diff` 仅报告上游 go.sum 的 18 行旧 checksum；以上不修复，详见本轮报告。

## 0.2.13 配置与验证入口

- 分支 `feature/hy/10215_merge_sub2api_213` 从 `main@244b058680aa56b613a7cb0862e262ed028661ef` 创建，固定合入上游 `b8dece9000c68815a5b867ca5a1e6f236e173905`（`VERSION=0.2.13`），已由 `cdc5178d26f5b9a9300604bf09f74e5f3e1eb18a` 提交并进入本地 main。上游增量 39 commits / 157 paths，3 个文本冲突，33 个双方修改路径。
- 本轮涉及 Ent schema/migration、网关端点和前后端依赖；需核对 Ent 生成物、migration 241、Wire/路由编译、Go default/unit/integration 边界，以及前端 lint/typecheck/Vitest/build。Windows 测试沿用 repo-local cache、独立 GOTMPDIR、`-p 1 -count=1` 和 Git `usr/bin` PATH。
- 本轮只解决冲突，不修复上游 bug；完整冲突裁决、blob 审计、测试结果和未覆盖前提写入 `docs/upstream-sync/2026-10-03-v0.2.13/review.md`。
- default、Ent/Wire 无漂移、tidy、normal/embed、增量 lint 2.13、前端 lint/typecheck/build 通过。锁定 Axios 1.20.0 后 Vitest 为 2894/2897（目标上游旧 5 平台断言 3 项失败）；unit service 保留第一父重复 `ptrFloat` 编译阻塞；integration 退出 0 但有 19 个显式 skip 及 repository 的 Docker 整包跳过，不能视为完整集成通过。

## 0.2.11 配置与验证入口

- 分支 `feature/hy/10214_merge_sub2api_211` 从本地 `main@ba53ec78d557ba2aa08efa5e28f2dde869b011da` 创建，固定合入 `Wei-Shaw/sub2api main@42bc7f6cffe24bcb471608e48e66b4a0afa1f882`，已由 `244b058680aa56b613a7cb0862e262ed028661ef` 提交并进入本地 main。历史结果见 `docs/upstream-sync/2026-09-30-v0.2.11/review.md`。
- `api_key_create.max_active_per_user=200`、`max_per_user_per_hour=60`，0 表示不限，不允许负值。
- `billing.inflight_reservation` 默认：`enabled=true`、`ttl_seconds=900`、`default_max_tokens=8192`、`max_output_tokens=128000`、`max_input_tokens=200000`、`max_reservation_usd=0`（不封顶）、`fail_closed_on_unpriced=false`。配置/环境变量读取沿既有 Viper 规则；部署示例同步，不主动修改现有运行配置。
- Wire provider 变化后连续生成两次，核对本地接线并移除工具附加的 go.sum checksum；无 schema 变化，不生成 Ent。Windows 测试使用 repo-local cache、独立 GOTMPDIR、`-p 1 -count=1`，测试进程 PATH 加入 Git `usr/bin`。

## 0.2.10 同步与验证入口

- 本轮 default 全量、前端 374 files / 2828 tests、lint/typecheck/build、Go normal/embed、tidy 和最终增量 lint 通过。unit 保留 main 既有 ptrFloat 重复声明阻塞；integration 一次 cyber snapshot 1 秒时序失败（同标签复跑 3/3 通过），另有 18 个显式 skip 和 repository Docker 整包跳过，不是全绿/完整集成验收。

- 第一父为本地 `main@bdf31e87223058200c614a807e24169e12bb31ea`，分支 `feature/hy/10213_merge_sub2api_210`，固定合入 `Wei-Shaw/sub2api main@a60a29549f488a854966aaec9541abbe006cac22`。远端 main 已前进，本轮不跟随更晚提交。合并已由 `87abb8a89` 提交并合入本地 main（`github/main` 已包含）。
- 15 个文本冲突、37 个双方修改路径；无 schema/migration 变化，不生成 Ent。Wire 连续生成两次一致，保留插件目录接线；剔除仅由 Wire 工具产生的 go.sum 附加 checksum。
- Windows 验证沿用 repo-local cache、fresh GOTMPDIR、`-p 1 -count=1` 和测试进程 Git `usr/bin` PATH。完整命令、结果和未执行集成前提见 `docs/upstream-sync/2026-09-30-v0.2.10/review.md`；未把基线/上游失败修复混入合并。


## 0.2.9 合并与验证基线

- 本轮 default 全量、前端 lint/typecheck/373 files・2810 tests/build、normal/embed build、tidy 和增量 lint（0 issues）通过。unit 的 service 包被本地 main 已有 `ptrFloat` 重复测试声明阻塞；integration 退出 0 但有 18 个显式 skip 及 Docker 缺失的 repository 整包跳过，不是完整集成验收。
- 固定上游 `9a62841fd124d026cf3694fcf9b79e98addcdbdc`，分支 `feature/hy/10211_merge_sub2api_209`，第一父为本地 `main@7373dc2674be8266cd048b7a79e0c184650a3f8b`；该轮已由 `bdf31e87223058200c614a807e24169e12bb31ea` 提交并合入本地 main。
- 三份 `deploy/docker-compose*.yml` 将 Redis command 改为 exec 数组，密码仍取 `REDIS_PASSWORD`；setup 新写配置不再生成已废弃 `rate_limit` 默认节，不主动修改现有配置。
- 验证沿用 repo-local Go cache、每组 fresh GOTMPDIR、`-p 1 -count=1`，测试进程 PATH 加入 Git 的 `usr/bin` 以满足 `sh`；结果和环境边界见 `docs/upstream-sync/2026-09-29-v0.2.9/review.md`。本轮无 schema/provider 变化，不重生成 Ent/Wire。

## 部门功能验证与上线

- 组织负责人专项：先跑 `go test -tags=unit -count=1 ./internal/service -run 'AdminPermission|SubAdminWrite|OrganizationManage'`（`admin_permission_test.go` 带 `unit` 构建标签，默认标签跑不到；新增权限码必须同步目录项数与写白名单）。隔离 PG 设置 `SUB2API_POSTGRES_ONLY_INTEGRATION_DSN` 后运行 `go test -tags=integration -p 1 -count=1 ./internal/repository -run 'TestOrganizationLeader|TestDepartment|TestOrganizationUsage|TestUserAdminAccessIntegration|SubscriptionSelfReset' -v`。上线顺序：迁移 262 → 所有实例发布新版本 → 再配置组织负责人；扩展（D9–D12）会放宽部门负责人的额度重置对象（含本人和部门内子管理员），线上尚未配置负责人，无需提前告知；D11/D12 的回归在 `organization_leader_extension_integration_test.go`（同一筛选覆盖）与 `handler/admin/organization_leader_extension_handler_test.go`。回退先在新版本上撤销全部组织负责人、等待在途写入结束，再替换应用。

- 成员管理扩展的固定签名、四阶段门禁和交付要求见 `docs/features/department-member-management-design-cn.md` §4.4、§9（任务卡已并入）；锁定测试基线 `a058b81c6`，只允许管理集成测试去掉 pending 标签。保持 Go 1.27.3、每命令独立 GOTMPDIR、repo 缓存；Ent/Wire 生成后还原工具引入的 module 条目并验证无漂移。
- 在全新隔离 PostgreSQL 库通过 `SUB2API_POSTGRES_ONLY_INTEGRATION_DSN` 执行 `go test -tags integration -p 1 -count=1 ./internal/repository -run 'TestDepartmentMember|TestDepartmentRepositoryIntegration|TestDepartmentSubscriptionsIntegration|TestOrganizationUsageDepartmentIntegration|TestDepartmentQueryCountIntegration|TestUserAdminAccessIntegration' -v`。`TestDepartmentMember` 包含锁定测试、迁移/审计补测及并发/鉴权补测；不能把无 Docker 时仓储包整体 skip 当通过。
- `department_member_outbox_integration_test.go` 以隔离 PG、生产 worker/APIKeyService 和 miniredis TCP/PubSub 验证遗漏主动失效后的远端 L1/L2 收敛，保留实际 30 秒二次投递；Claim 仅筛选测试自己的随机 key hash，哨兵断言其他事件不被消费。此替身测试不代表真实 Redis 故障或生产多进程验收。
- migration 261 与新应用必须在所有写入实例就绪后再开放成员权限；旧版本不认识重复封禁来源协议，混合版本期间不开放。回退先撤销成员权限并等待在途写入结束，保留两列/兼容触发器；旧版本运行过后再次升级，须在开放前执行 `UPDATE users SET disabled_source='other' WHERE status='disabled';`，已应用迁移不会自动重跑。`TestDepartmentMemberManagementIntegration_LegacyRollbackRequiresSourceReset` 用测试用户验证旧写法、重置、负责人启用拒绝及管理员恢复；本轮仅在隔离库执行。测试 TypeSafeLive/真实 Redis/外部通知及既有 unit 失败分别记录，不用合成结果代替实际验收。
- PostgreSQL-only DSN 不提供 Redis，不能用于宣称完整 integration 通过：未筛选的 Redis 用例会在 `integration_harness_test.go:testRedis` 访问空客户端并失败。完整路径需要 Docker PG+Redis；无 Docker 时跑本节 PG 专项并单列环境限制。基线 `a058b81c6` 的 `TestIdempotencyCoordinator_AtomicSuccessRollsBackFilteredDailyResetWhenMarkSucceededFails` 另有测试夹具 `Group.name` 超长错误，可在全新 PG 库独立复现；与成员管理无关。

状态：2026-09-20 S1–S6/RV1–RV8 本机隔离验收完成。Go default/unit、11 组真实 PG、前端 329 files / 2,459 tests、lint/typecheck/build、normal/embed build 通过。旧日志与首次失败保留，证据见部门验收表。RV3-O/RV4-O 未启用。

- 2026-09-21 精简复验：default/unit 全量、12 组真实 PG、前端全量 331 files / 2,480 tests 及最后导出专项 54 项、lint/typecheck/build、normal/embed、tidy 通过。初次接口编译/夹具/未用 import 失败已修正，日志和精确边界见代码审核报告；本轮留在工作区未提交。
- 上线按 `docs/features/organization-department-usage-design-cn.md` 第 10 节：备份，应用 migration 239/240，发布应用，由完整管理员建立各组织部门并核对成员，再授予试点负责人权限。不按订阅组自动回填；回退先撤销新增权限，保留部门数据，不改写已应用 migration。
- 真实 PostgreSQL 专项从 `backend/` 运行：`go test -tags=integration -p 1 -count=1 ./internal/repository -run 'TestDepartmentRepositoryIntegration|TestDepartmentSubscriptionsIntegration|TestOrganizationUsageDepartmentIntegration|TestOrganizationUsageRepositoryIntegration|TestDepartmentQueryCountIntegration|TestUserAdminAccessIntegration' -v`；`SUB2API_POSTGRES_ONLY_INTEGRATION_DSN` 必须指向隔离测试库。
- 性能在同一库用 `DEPARTMENT_USAGE_RUN_PERFORMANCE=1` 和 `-run '^TestDepartmentUsagePerformanceIntegration$'` 启动；600 用户、219,600 日志，30/90/366 天 × 全部/组织/部门/平台各 10 次，p95 3 秒门槛，记录 EXPLAIN 和导出首末页。结果只描述测试机仓储调用，不承诺生产 HTTP SLA。
- 管理接口对比使用 `TestDepartmentAdminPerformanceIntegration`，环境变量见该测试；600 用户/40 部门/600 订阅、50 样本，部门页/详情/重置改善，成员/订阅列表 p95 未改善，结果不能外推生产 SLA。查询次数与 EXPLAIN 由 `TestDepartmentQueryCountIntegration_BoundedPagesAndGlobalFastPath` 验证。
- Windows 继续使用下文 repo-local cache/fresh GOTMPDIR 和 `-p 1 -count=1`。涉及 PgDumper 时先确认 `sh.exe` 可用，本机 Git shell 在 `F:\an\Git\usr\bin`；增量 lint 使用匹配 Go 1.27 的 golangci-lint 2.13，旧全局 2.9 不适用。
- 最终门禁：Go default/unit、PG 专项、schema/provider 改变时生成 Ent/Wire 并查漂移（本次无变化）、`go mod tidy -diff`、增量 lint、normal/embed build；前端 `pnpm.cmd typecheck`、`lint:check`、`test:run`、`build`。完整证据见部门验收表，不把跳过 integration 当通过。

## 0.2.8 合并与验证基线

- 本地 `main@abd369d942b55a1a3314f386b51269cdf8210ec8` 创建 `feature/hy/10210_merge_sub2api_208`，固定上游 `main@a3eb7ef302961cba716dc78b39b93b60c467db0e`，`VERSION=0.2.8`，merge base=`fbb9006adef852c46f0c7f18b0a8a740722cfac7`。普通 merge 仅有 `.gitignore`、`backend/cmd/server/wire_gen.go` 两个文本冲突；Wire 保留本地 provider 链并接入 OpenCode Go/Claude Code 服务。
- `go test ./...` 编译与绝大多数包通过；3 个 `backup_pg_dumper` 用例因 Windows PATH 缺少 `sh.exe` 失败，属于环境/上游测试边界，本轮不改。前端 `pnpm run lint:check`、`pnpm run typecheck`、`pnpm run test:run` 通过，Vitest 364 files / 2718 tests。
- 0.2.8 当轮仅解决冲突及必要的重复 provider 合并，不修复上游自身问题；该目标现已包含在本地 main 历史中。

## 0.2.7 合并与验证基线

- 本地 `main@de5a3e383cd8eb197c1a83f12a71fb04d9e4e049` 为第一父，分支 `feature/hy/10207_merge_sub2api_207`，固定上游 `main@fbb9006adef852c46f0c7f18b0a8a740722cfac7`，`VERSION=0.2.7`；共同祖先为 `efe9aab1e4ec89a42ba45e8dac20e882c5409a6a`。上游曾强制更新历史，普通 merge 会保留已撤下的 0.2.6 ticket；本轮按用户明确选择同步移除。
- `gateway.openai_codex_ticket` / `GATEWAY_OPENAI_CODEX_TICKET_*`、后台票据开关/代理和 harvester 已移除；普通 Codex turn-state 机制仍在。旧配置/数据库值不由本轮主动清理，下方 0.2.6 ticket 配置仅供历史追溯。
- Go 1.27.0 和前端 package/lockfile 不变；采用已有 pnpm 9 依赖。Wire 重生成后必须核对目标上游已有 `pluginManager.SetAccountDirectory(openAIGatewayService)`：上游源图缺少这条接线，生成器会删除它。本轮保留目标行为并登记问题，不修复源图。
- 验证使用仓库 `.gocache`、每命令独立 GOTMPDIR、`-p 1 -count=1`，测试进程 PATH 加入 Git `usr/bin`；完整 default/unit/integration、前端 Vitest、lint/typecheck/build 与已知失败归属见 `docs/upstream-sync/2026-09-20-v0.2.7/review.md`。退出 0 但因 Docker/凭据缺失而 skip 的测试不算完整执行覆盖。

- 本轮 default、专项、normal/embed build、tidy、增量 lint、前端 lint/typecheck/build 通过；unit 留有第一父 auth/me golden 与 Ollama CAS，Vitest 留有第一父 Pinia 6 失败。integration 在 `CI=true` 下因 Docker 不可用使 repository 包失败，另有 18 个显式 skip；未把退出码或跳过视为全量覆盖。

## 0.2.6 合并与验证基线

- 基于本地 `main@5ec57e4fc51a9052e8812f4cb925565c984856cc` 创建 `feature/hy/10206_merge_sub2api_206`，固定合入 `Wei-Shaw/sub2api main@8b69738d782ccaa7fd26511e1cca26ba8d1b58db`；merge base 为 `881f3202694c6bc932446931a30c27d9675178b9`，`VERSION=0.2.6`。该轮已由 `ee829b777` 创建 merge commit 并合入 main；ticket 后续在 0.2.7 按目标上游移除。
- 新增 `gateway.openai_codex_ticket` 配置：`enabled=false`、`target_length=292`、`ttl_seconds=3600`、`refresh_before_seconds=600`、`harvest_proxy_url=""`、`harvest_probe_interval_seconds=6`、`harvest_attempt_timeout_seconds=25`、`fail_closed=true`，models 默认 `gpt-6-astra` / `gpt-5.6-sol`。环境变量使用 `GATEWAY_OPENAI_CODEX_TICKET_*`；后台总开关与代理设置优先于 YAML/env，读取缓存 5 秒；后台代理输入留空保存表示保持已有值。
- Go 保持 1.27.0，gRPC 升至 1.83.2，并沿上游同步 x/*、OpenTelemetry 等依赖；本地直接引用的 `golang.org/x/sys` / `golang.org/x/text` 继续列为直接依赖，但采用上游版本。Wire provider 变化已连续生成两次并核对一致；本轮无 Ent schema 变化，无需重建 Ent。生成工具临时增加的 checksum 不属于业务依赖，生成后恢复目标 `go.sum`。
- Windows 验证可仅在测试进程 PATH 加入现有 Git for Windows 的 `usr/bin`，满足 `backup_pg_dumper` 测试硬编码的 `sh` 依赖；不用修改生产实现或测试。`golangci-lint` 使用仓库缓存中与 CI 相同的 v2.13.0/Go 1.27 二进制，避免默认旧 v2.9.0 拒绝加载。
- 本轮测试结果与基线归属见 `docs/upstream-sync/2026-09-18-v0.2.6/review.md`；完整测试存在失败时不得将交付表述为全绿。
- 2026-09-19 Claude 独立复审为 GO（仅冲突合并范围，非 commit/上线授权），结果及上游 F1/F2、未确认 F3 见同目录 `claude-review-result.md`。Claude 报告聚焦 Go、普通 build、前端 3 files / 92 tests 通过，其余完整验证沿用 09-18；GPT 本轮仅核对源码/索引并记录文档，没有重跑这些测试。Ollama CAS 在两轮精确三次复跑中均未转绿，flaky 标签仅有 0.2.5 台账历史支撑，不降低风险；17 个显式 skip 和 repository 整包 Docker 跳过仍未补齐。

给人读的完整架构、配置、部署、值班与改代码手册见 `docs/ARCHITECTURE_AND_OPS_HANDBOOK.md`。本页保持 AI 可快速扫描的命令、配置组和约束；手册写操作步骤。

手册 2026-09-11 已按源码重写: 进程配置逐项在第 20 章、热配置逐项在第 21 章、后台任务与锁键在第 11 章、排障树在第 25 章。本页不抄整章。

源码核对得到、手册与本页共同遵守的几个事实:

- 后台任务锁分两类: `LeaderLockCache` 的 Redis 键是 `leader:lock:` + 逻辑键（如 `dashboard:aggregation:leader`、`backup:scheduled:leader`、`token-analysis:classification:leader`(Token Analysis 分类作业, 每分钟, TTL 10 分钟, 仅 `index_enabled` 时启动)、`payment:order:expiry:leader`、`jobs:openai-auto-reset-credit`）, 无续约、完成即释放, Redis 不可用回退 PG advisory; Ops 系列（`ops:metrics:collector:leader`、`ops:aggregation:hourly|daily:leader`、`ops:alert:evaluator:leader`、`ops:cleanup:leader`、`ops:scheduled_reports:leader`）是业务自行 `SETNX` 的裸键, 没有 `leader:lock:` 前缀; Channel Monitor V2 聚合只用 PG advisory。
- 无跨实例锁、多副本会重复执行的任务: TokenRefreshService（靠 per-account 锁与 provider 并发/QPS 门减轻）、Channel Monitor V1 runner（每实例都探测）、TokenAnalysis 自动索引、CN provider 余额检查、UsageCleanup 任务执行器（任务表抢活）。
- 多实例共享 Redis 的未解决冲突: 每个进程启动时 `backend/internal/service/wire.go#ProvideConcurrencyService` 无条件执行 `CleanupStaleProcessSlots`, 按本进程随机前缀删除活跃索引内其它前缀的账号/用户并发槽并删除等待计数键（`backend/internal/repository/concurrency_cache.go`）, 没有配置开关也不区分节点, 任一实例启动都会清掉其它实例的在线槽。等待计数是普通计数器, 每次成功入队刷新 TTL, 进程异常退出后的残留只靠这次启动清理删除, 所以不能简单跳过清理。上线第二个实例前必须先处理。
- Token Analysis 历史故障恢复不能只点增量索引或清空错误数字：需保留原文，按 archive_id/字节位置/哈希预检缺口，分别恢复摘要、净输入、响应事实，再核对计费关联。损坏正文不可推测补造，失败计数含 response 与坏行，不能当请求数。一次性生产恢复与隔离 helper 测试入口：`docs/features/token-analysis-design-cn.md` §13.2（补录验收已并入）；正式机制设计：`docs/features/token-analysis-design-cn.md` §13–§14（恢复方案已并入），尚未部署。
- 启动迁移的 PostgreSQL advisory lock ID 为 `694208311321144027`, `pg_try_advisory_lock` 每 500ms 轮询, 迁移总超时 10 分钟; 瞬时错误重试实现在 `backend/internal/repository/ent.go`, 不在 `migrations_runner.go`。
- settings 没有统一缓存也没有 settings 级 Redis pub/sub: Panel 限流与网关运行态各 60s（出错 5s）, 请求归档 5s（出错 1s）, OpenAI API Key 健康熔断 30s, Ops 运行态 30s; 只有 Prompt Audit 配置额外用 Redis 频道 `sub2api:prompt_guard:config:invalidate`。

## 历史版本同步与约束

- 2026-09-16 本地 `main@4c3362577a3fb76f0b0f02ea9e62c53dfb8d69d3` 与刷新后的 `github/main` 一致；新分支 `feature/hy/10205_merge_sub2api_205` 固定合并 `upstream/main@881f3202694c6bc932446931a30c27d9675178b9`，`backend/cmd/server/VERSION=0.2.5`，merge base `4e5632c3e32f9a8a5150c44e8a7f46efe7fc2688`。上游相对 merge base 为 196 commits / 443 paths，10 个文本冲突、66 个双方修改路径；该轮已创建 merge commit `1ac03ae45` 并合入当前本地 main；固定上游边界不变。
- 新版本 `gateway.openai_compact_model` 的代码默认值及 `deploy/config.example.yaml` 示例同步为 `gpt-5.5`，本地 `gateway.openai_default_reasoning_effort` 与 `request_archive`/`request_intercept` 配置仍保留。OpenCode Go 引入 SQL migration `238_opencode_go_platform.sql`，无限额 quota 清理为另一个独立的 `238_purge_unlimited_user_platform_quotas.sql`；runner 仍按完整文件名处理，不修改既有迁移。Wire 工具生成时可增加仅供工具运行的 `go.sum` 传递校验和，不把该副作用作为上游依赖提交。
- 0.2.5 历史验证归属（以合并记录修订为准）：`backup_pg_dumper` 的 3 个失败来自测试进程 PATH 缺少 `sh.exe`；unit `/auth/me` 存在第一父 `admin_permissions:null` golden 差异。Ollama CAS 用例三次精确复跑为 1 通过 / 2 失败，按上游 flaky 跟踪。订阅批量动作测试缺少本地 auth mock 属于当轮合并引入的装配冲突，已修并提交；修正后完整 Vitest 为 310/313 files、2351/2359 tests，剩余 8 个是 Channel Monitor 旧计数、Groups/Subscriptions 既有 Pinia 装配问题。0.2.6 上游已修改其中 Channel Monitor/Groups 测试，当前结果见本轮交付报告。

- 2026-09-10 当前 `feature/hy/10204_merge_sub2api_204@2398cc00df1eb15876e05504131775af13ba374e` 已包含上游 `0.2.4` merge commit；现以 `git merge --no-commit --no-ff` 叠加 PR #6924 head `4e5632c3e32f9a8a5150c44e8a7f46efe7fc2688`，PR base 为 `98d86915becae9fe9491a91ffc6defd5235c8d2b`。4 个路径自动合并，无文本冲突或双方修改路径，当前 `MERGE_HEAD` 固定为 PR head 并等待审核。
- PR #6924 本地验证：User-Agent/identity 专项通过；`internal/pkg/openai` 与 `internal/service` default/unit 通过；normal/embed build 和 golangci-lint v2.13.0（0 issues）通过。一次未排除测试的 service 全包运行触发第一父已有 `TestRecordCyberPolicyEvent_RuntimeSnapshotRefreshFailureKeepsStaleScope` 时序波动，fresh `GOTMPDIR` 精确复跑通过，排除该用例后的 service 全包通过；`go mod tidy -diff` 仍仅报告 0.2.4 基线 `go.sum` 整理差异。

- 当前在 `feature/hy/10204_merge_sub2api_204` 以本地 `main@f6bce5db1cda145f838bc8fa67b7c8dd90f6b0bd` 为第一父，固定合并上游 `Wei-Shaw/sub2api main@98d86915becae9fe9491a91ffc6defd5235c8d2b`；merge base 为 `270eac6973049fe1b50eb75560a74a029e82884c`，`backend/cmd/server/VERSION` 为 `0.2.4`。相对 merge base 为 3 commits、19 paths、`+336/-10`；自动合并无文本冲突，当前保留 `MERGE_HEAD=98d86915becae9fe9491a91ffc6defd5235c8d2b` 等待用户审核，未创建 merge commit。
- `SUB2API_ANTIGRAVITY_STRIP_PATTERNS`（可选，PR #8829 起）：每行一个 Go 正则，叠加在内置 Dual-use 句规则之后，从转发给 Antigravity 的 system 文本中删除匹配内容。进程启动时读取一次（包级变量），修改后必须重启；非法正则跳过并记 `[Antigravity] ignoring invalid strip pattern` 日志。未写入 `deploy/.env.example` 或 Compose 透传，容器部署需自行在环境中加入。规则过宽会删除用户 system 内容，只针对已复现的上游拦截句配置。
- `SUB2API_ANTIGRAVITY_IDENTITY_NAMES`（可选，本地 2026-11-15 起）：逗号分隔的客户端产品名，叠加在 `backend/internal/pkg/antigravity/client_identity.go` 内置名单（opencode、cline、kilo code、roo 等）之后；转发给 Antigravity 的 system 块以 `You are <名字>` 开头时改写为 `You are an AI agent`（不区分大小写，不要求描述词）。`antigravity`/`gemini` 开头的名字被忽略。启动时读取一次，修改后必须重启；同样未写入 `deploy/.env.example` 或 Compose。新客户端身份句触发假 429 时先加这里，删除型拦截句用 `SUB2API_ANTIGRAVITY_STRIP_PATTERNS`。
- 生图 OAuth/Setup Token 的 Responses 主控模型可通过 `SUB2API_IMAGES_MAIN_MODEL` 覆盖；默认值为 `gpt-5.6-luna`。`deploy/.env.example` 与四个 Compose 文件均提供默认透传。修改 `.env` 后需按对应 Compose 流程重建/重启容器。
- 验证结果：GPT Image 2.5 / 生图 / 定价专项 unit、integration 全量、Go normal/embed build、golangci-lint v2.13.0（0 issues）、前端 lint/typecheck、模型白名单 16/16 和 production build（1079 modules）通过。default/unit 全量除 3 个 `backup_pg_dumper` 因 Windows 缺 `sh.exe` 失败、unit 另有第一父 `/api/v1/auth/me` golden 未包含 `admin_permissions:null` 外，其余包通过；完整 Vitest 为 293/296 files、2161/2165 tests，4 个失败来自第一父旧断言/Pinia 测试装配。`go mod tidy -diff` 仅报告第一父已有 `go.sum` 整理差异。按“仅解决冲突”要求未修复这些基线/环境问题。

- 当前在 `feature/hy/10203_merge_sub2api_203` 以本地 `main@f759315a8738c747f4e92970ed08698ead51be12` 为第一父，固定合并上游 `Wei-Shaw/sub2api main@270eac6973049fe1b50eb75560a74a029e82884c`；merge base 为 `ab99d56e9626e6cd731592dae8553c9758a0efa2`，`backend/cmd/server/VERSION` 为 `0.2.3`。相对 merge base 共 178 commits、491 paths、`+20305/-2743`；当前保留 `MERGE_HEAD=270eac6973049fe1b50eb75560a74a029e82884c` 等待用户审核，未创建 merge commit。
- 本轮 3 个文本冲突已解决：`backend/internal/handler/wire.go` 同时保留本地并发预设 provider 与上游带 config 的 Group handler；`backend/internal/server/routes/gateway.go` 保留上游模型白名单/rootRoute，同时把本地 RequestArchive、RequestIntercept 和 Responses subpath/input_tokens guard 按顺序接入；`frontend/src/views/admin/__tests__/GroupsView.columnSettings.spec.ts` 同时保留双方 API mock。Ent/Wire 连续生成两次无漂移。
- 验证结果：Go normal/embed build 通过；完整套件除 3 个 `backup_pg_dumper` 用例因 Windows 环境无 `sh.exe` 失败外全部通过；前端 lint/typecheck、绕过上游 locale completeness 前置检查的 Vite production build（1079 modules）通过，Vitest 292/296 files、2159/2165 tests，6 个失败均为上游新增 locale/MiniMax/Pinia 测试边界。`go mod tidy -diff` 仅显示固定上游 `go.sum` 的旧未使用校验和与 `xxh3` 整理差异，本轮不改依赖元数据。按“仅解决冲突”要求未修复上述上游/环境问题。
- 在同一待审核快照上叠加 PR #6869 head `a0babc93dd17becdb66507e92ede18f5bde38d9c`；该 PR 以 `270eac6973049fe1b50eb75560a74a029e82884c` 为父，仅修改 OpenAI heartbeat envelope 校验和测试。`go test ./internal/handler -run TestNormalizeCodexAutomationBootstrap -count=1 -p 1` 通过；仍保持 `MERGE_HEAD=270eac...`，不在审核前创建第二个提交。
- 当前在 `feature/hy/10201_merge_sub2api_201` 以本地 `main@cee4a36304180a41d2749bbfafb60b01ca9242e0` 为第一父，固定合并上游 `Wei-Shaw/sub2api main@ab99d56e9626e6cd731592dae8553c9758a0efa2`；merge base 为 `5097b31457e6dc9f49e5f5c9c72b925ce79543b3`，`backend/cmd/server/VERSION` 为 `0.2.1`。相对 merge base 共 82 commits、297 paths、`+12622/-1033`，当前保留 `MERGE_HEAD=ab99d56e9626e6cd731592dae8553c9758a0efa2` 等待用户审核；不要用标签、版本口述或更晚 upstream HEAD 替代该精确边界。
- 本轮合并验证：Ent/Wire 连续生成无漂移，`go build ./...`、`go build -tags=embed ./...`、前端 lint/typecheck 和 production build（1078 modules）通过。完整 Go 测试仅保留 4 个 Windows 插件安装器临时目录 rename 锁失败；`HelpTooltip` 自动合并回归已恢复上游模板 ref 绑定，完整 Vitest 为 283/283 files、2052/2052 tests，typecheck 和窄测均通过。按合并边界要求不修复插件安装器上游/环境问题；排除插件安装器测试族的 `internal/service` 全包通过。
- 当前在 `feature/hy/10200_merge_sub2api_200` 以最新 `main@ba4fdebb4b01c0088d387f2b649c46c38ef7b707`（与 `github/main` 一致）为第一父，固定合并上游 `Wei-Shaw/sub2api main@5097b31457e6dc9f49e5f5c9c72b925ce79543b3`；merge base 为 `a2fb09260a955676f99cdc92f05469febee82a08`，`backend/cmd/server/VERSION` 为 `0.2.0`。上游增量共 60 commits、148 files、`+4926/-543`，当前保留 `MERGE_HEAD=5097b31457e6dc9f49e5f5c9c72b925ce79543b3` 等待用户审核；不要用标签、版本口述或更晚 upstream HEAD 替代该精确边界。
- 当前在 `feature/hy/10185_merge_sub2api_185` 以最新 `main@48b74c5d55ac4544cfef47411ac0cf1194c33859` 为第一父，固定合并上游 `Wei-Shaw/sub2api main@a2fb09260a955676f99cdc92f05469febee82a08`；merge base 为 `7634e3c23b5b9afc588c37b170820f63f1d41bbb`，`backend/cmd/server/VERSION` 为 `0.1.185`。相对 merge base 共 196 commits、370 files、`+22665/-1995`，当前保留 `MERGE_HEAD=a2fb09260a955676f99cdc92f05469febee82a08` 等待用户审核；不要用标签、版本口述或更晚 upstream HEAD 替代该精确边界。
- `feature/hy/10183_merge_sub2api_183` 已以 merge commit `48b74c5d55ac4544cfef47411ac0cf1194c33859` 合并上游 `Wei-Shaw/sub2api main@7634e3c23b5b9afc588c37b170820f63f1d41bbb`；第一父为 `0747c896abf8202dff9935a30f020317ebdc91fc`，merge base 为 `baeac1f3de21d37b129405f092ef86c24b3f203d`，当时 `backend/cmd/server/VERSION` 为 `0.1.183`。该 exact SHA 依次包含 VERSION 同步边界 `0.1.179@2bc139ab`、`0.1.180@03e8ab41`、`0.1.181@e2d9b823`、`0.1.182@aa2c4e8d`、`0.1.183@7634e3c2`，并包含 `0.1.178@49504adc`。
- `feature/hy/10177_merge_sub2api_177` 已以 merge commit `a5ad8dfb3ec40b820d9b13f1e1257264f06618b2` 合并上游 `Wei-Shaw/sub2api main@baeac1f3de21d37b129405f092ef86c24b3f203d`: 本地第一父/合并前 HEAD 为 `main@65bd97fe3b8e78888f544f26027081bec97f7177`, 与上游的 merge base 为 `0e82efe48951cb7da1f8554639afdeab05bf16b8`, `backend/cmd/server/VERSION` 为 `0.1.177`。不要用标签、远程最新 HEAD 或其他中间提交替代这些精确边界。
- `feature/hy/10176_merge_sub2api_176` 已以 merge commit `e2d3a4984087e69ae778b1237dfcc14bca9f1749` 通过 PR #40 合入 `main@65bd97fe3b8e78888f544f26027081bec97f7177`; 固定上游提交为 `0e82efe48951cb7da1f8554639afdeab05bf16b8`, 后端版本为 `0.1.176`。
- 当前正在 `feature/hy/10173_merge_sub2api_173` 合并上游 `Wei-Shaw/sub2api main@48eb3766d2da817b171b45bb3036d42575e42b8f`: 本地第一父/合并前 HEAD 为 `ddbb0426bfaa5623e31d588977004a9f62bb4772`, 与上游的 merge base 为 `aac53afe0ef1ae850e2f18b5d2814ac67c835e7e`, `backend/cmd/server/VERSION` 为 `0.1.173`。当前保留 `MERGE_HEAD`, merge commit 待用户审核；不要用标签、远程最新 HEAD 或其他中间提交替代这些精确边界。
- 当前集成分支为 `feature/hy/10171_merge_sub2api_171`: 合入已含 v0.1.170 的本地 `main@7a537cffbbb6455ce2f777e70f369a3912738ebd`, 第二父/功能分支 tip 为 `3547702ff54d324cff2f83ec75bd8d9a501ea68f`, 固定上游边界为 `Wei-Shaw/sub2api main@aac53afe0ef1ae850e2f18b5d2814ac67c835e7e`, 与 main 的 merge base 为上游 `7e2e9ba05026b7126318aa0754c1afa0ac00bc58`, `backend/cmd/server/VERSION` 为 `0.1.171`。合并保持 `MERGE_HEAD` 待用户审核；不要用版本标签、当前 upstream HEAD 或其他中间提交替代该精确提交。
- `feature/hy/10170_merge_upstream_v170` 已通过 PR #33 合入 `main@7a537cff`, 固定上游提交 `7e2e9ba05026b7126318aa0754c1afa0ac00bc58`, 后端版本 `0.1.170`。
- `feature/hy/10168_同步sub2api主线` 的固定上游提交为 `5a6143097db142b72a6fc848c214e97214470bdd`, 后端版本为 `0.1.168`。
- `feature/hy/10161_合并1.161版本@e3e6b52da43a5be351cf59089976759eebc28376` 的 `backend/cmd/server/VERSION` 为 `0.1.161`; 对应固定上游提交 `d4b9797ff72024960a035cf22fdd8f213e149169`。
- `backend/go.mod` 声明 Go `1.27.3`；backend CI、security scan、release workflow 与根 Dockerfile 使用 1.27.3。指定 0.2.18 的 `backend/Dockerfile` 和 `deploy/Dockerfile` 仍为 1.27.2，是上游版本不一致，本地合并不修；CI lint 使用 v2.14.0。
- Wire provider 或后台服务签名变动后, 在 Windows 上建议使用仓库内 `GOCACHE`/`GOTMPDIR` 重新生成并测试, 避免默认 Go build cache 权限噪音。`backend/cmd/server/main.go` 的生成指令固定为 `go run -mod=mod github.com/google/wire/cmd/wire`; 干净模块缓存下缺少 `-mod=mod` 会因 Wire 工具传递依赖缺少 `go.sum` 条目而失败。
- 0.1.163 继续保留 `securityaudit.ProviderSet` 的 `PromptAdminService -> *PromptService` binding；`go generate ./cmd/server` 应从合并后的 Wire 源图同时生成上游 Ops/auth-cache/image-storage 生命周期与本地 Prompt Metrics、Token Analysis、并发 preset、quota flusher 链。
- 0.1.168 的 Wire 图还必须包含 `NewPasskeySessionStore`、`NewOptionalJWTAuthMiddleware` 与 Passkey service/handler；冲突处理应修改 provider source 后重新生成, 不直接手改 `wire_gen.go`。`deploy/config.example.yaml` 新增默认关闭的 `webauthn` 配置, 生产启用时必须显式提供 RP ID 和 HTTPS origins。
- 0.1.170 的 Content Moderation service 新增 `ProxyRepository` 注入；Wire 必须从 `backend/internal/service/wire.go` 生成该依赖, 本地测试桩可传 `nil` 表示不启用代理。不要直接手改 `wire_gen.go` 固化构造签名。
- 0.1.171 的 Wire 图还必须包含 Tencent/Aliyun captcha service、`ProvideContentModerationService(..., proxyRepo, ...)`、`ProvideOpenAICodexVersionSyncService` 与 `OpenAICodexVersionSyncService` cleanup。Provider source 改完后运行 `cd backend && go generate ./cmd/server`, 不手工编辑 `wire_gen.go`。
- 0.1.183 的 Wire 图还必须包含 CN provider quota/balance/adaptive services、Plugin repository/manager/runtime cleanup 与 `ModelPlazaService`。`go generate ./cmd/server` 可能因 Wire CLI 下载临时增加 tool checksum；生成后以目标依赖合同复核 `go.sum`，不要把工具副作用当业务依赖提交。
- 插件配置位于 `plugins`: `data_dir` 默认继承 `DATA_DIR/plugins`，`allow_unsigned=false`，`trusted_publishers` 只追加 Ed25519 公钥，上传/解压上限默认 128/256 MiB，启动超时默认 15 秒。生产必须维持签名校验并使用低权限服务用户；插件子进程不是 OS sandbox。
- `frontend/src/i18n/__tests__/localesMessageCompile.spec.ts` 使用的 `@intlify/message-compiler@9.14.5` 已由上游补入 `frontend/package.json` 与 lockfile；Windows 完整前端验证使用 `corepack pnpm@9.15.9` 读取 lockfile v9。
- 前端 `pnpm.overrides` 强制 `postcss@<8.5.18` 升到安全版本, lockfile 当前解析为 `8.5.23`; 修改 override 必须用 pnpm 9 重建 lockfile 并复跑 frontend security audit。仓库本地已移除 `vite-plugin-checker` 及其 Vite 插件配置, 合并上游时依赖清单与 `vite.config.ts` 必须保持一致。
- OpenAI Live 的服务端 attestation 仅在 Apple Silicon macOS 且已安装官方 ChatGPT App 时可用；其他平台正常构建但 capability 返回不可用。`gateway.live.max_session_duration_seconds` 默认 3600, 非正值在配置校验时回落该默认值。

## Claude Code 客户端配置脚本

- 静态接入页 `tools/claude-setup/claude.html` 已发布到 `http://118.25.112.30:52996/claude.html`；同目录分发两套脚本，线上目录 `/opt/xunyou/xunyou-codex-guide`。只引导本机 VS Code 官方扩展图形面板，关闭 `useTerminal`、开启 `disableLoginPrompt`；页面使用规范不等于网关强制鉴权，未添加服务端客户端限制。官方扩展说明与验证边界见唯一功能文档。
- 独立分发入口 `tools/claude-setup/setup-claude.ps1`、`setup-claude.sh`；使用、配置字段、备份恢复和验证边界见 `docs/features/claude-client-setup-design-cn.md`。用户交互输入 Key 后写入 `env.ANTHROPIC_AUTH_TOKEN`，不发模型请求。
- 两套脚本提示为中文，Key 输入可见（Windows `Read-Host` / macOS `read -r`）。`.ps1` 源文件必须保留 UTF-8 BOM 以兼容 PowerShell 5.1 中文；生成的 JSON 仍不带 BOM。
- VS Code 的 `allowDangerouslySkipPermissions` 是独立扩展开关：接入页提示搜索 `bypass` 手动勾选，并提供用户截图示意；脚本不修改 VS Code 设置。发布页面时一并分发 `tools/claude-setup/assets/` 中被引用的带内容哈希图片。
- Windows 按系统 UserProfile 定位 `.claude/settings.json`，macOS 使用系统 Foundation 写入该 JSON 及 Zsh/Bash 启动文件；尊重 `CLAUDE_CONFIG_DIR`、macOS `ZDOTDIR`，不写死用户名/盘符。JSON 递归合并保留无关配置，坏 JSON/字段结构/不完整 shell 标记拒绝覆盖，写入前备份；macOS 配置块可重复更新。
- 固定网关 `http://118.25.112.30:52997`，包含用户指定的 `bypassPermissions` 等模板值。测试入口 `node tools/claude-setup/test-setup.cjs`，只写临时目录；macOS 文件桥接替身不等于实机验收。

## 118 链路探针与 124 对照采集

- 设计、三处实查配置和包版本见 [118 双向链路探针 §10](../../docs/features/link-probe-118-design-cn.md#10-验证)。阶段 1 由 `tools/netprobe/` 的独立 systemd 服务采集；网关请求级埋点属阶段 2，未批准。
- 已核实拓扑：客户端直连 sub2api 的 52997（明文 HTTP，无反向代理，`eth0`）；上游 443 经隧道接口 `looped-network`（外层 `eth1`）直连，主机层没有统一的应用层代理；隧道对端与公司出口归网络部。抓 52997 的包只能截取包头（54 字节），否则会写入请求正文。
- 上一条只描述主机网络路径，不代表账号都走直连。2026-12-23 只读查询：118 有 21 个账号绑定代理（19 个 OpenAI OAuth、2 个 Kimi API Key），回退模式均为 `none`；124 有 3 个 OpenAI OAuth 账号绑定代理。这些账号的上游流量先到代理地址，规则见 [backend](backend.md) 的“账号代理出口”。
- 2026-12-08 11:03–11:05（北京时间）只读核验，三处安装包均为 `831fabe2db14`。118 的主采集器与 UDP 应答端均为 `inactive/disabled`、`MainPID=0`，UDP 2112 无监听。停采时刻为 12 月 7 日 17:47:51，保留在 `/var/lib/xyai-netprobe/data/summary.json` 的最终状态为 `stopped`。
- 内网客户端仍为 `active/enabled`。12 月 8 日 10:54:06–11:04:06，访问 118 的 `/health` 有 60/60 次 HTTP 200，向同一主机发起的 10 次 irtt 会话均失败。健康检查与 UDP 结果分别读取；此窗口无法计算分方向丢包率。124 的主采集器自 12 月 3 日 21:28:27 启动，本次仍为 `active/enabled`，11:04:36 有新指标；124 未安装应答端或客户端单元。
- 118 与 124 主采集器配置为工作日 09:00–19:00 每 5 秒、其余每 30 秒，原始指标保留 3 天，事件证据上限 20 GiB。公网按 eth0 收发合计 2000 Mbps 计算，隧道与公司出口容量未知。对运行包支持的 `ss` 计数器，已能判断为零的省略值按零处理；旧版 `ss` 从未输出的接收侧 `rcv_ooopack` 保留缺失。缺少乱序或同窗 UDP 证据时，`c2s`、`u2s` 保持方向未知。
- 日报的 `observed_bytes` 累加相邻两次采样中同一套接字的字节增量，可能漏掉采样间隙结束的连接；当前运行包遇到缺少 TCP 信息的短行也可能高估下一次增量。流量总量与峰值以接口计数（`host.ifaces`、`peak_combined_mbps`）为准。TLS 失败数按地址族拆开解读。
- 2026-11-25 一次性采集的结论与缺口见该文档 §2；原始采集器和报告在仓库外 `E:\tmp\xyai-network-workday-20261125\`。

## 本地启动

Windows 本地脚本:

- 启动: `start-local.cmd`
- 停止: `stop-local.cmd`
- PowerShell 启动: `powershell -ExecutionPolicy Bypass -File .\tools\start-local.ps1`
- PowerShell 停止: `powershell -ExecutionPolicy Bypass -File .\tools\stop-local.ps1`

当前本地脚本假设:

- PostgreSQL: `127.0.0.1:5432`
- Redis 或 Memurai: `127.0.0.1:6379`
- 后端监听 `0.0.0.0:8080`
- 本地环境文件: `.localdev/local-env.ps1`
- 日志: `.localdev/logs/backend.log`, `.localdev/logs/frontend.log`
- 后端 data/config: `.localdev/backend-data/config.yaml`

开发模式手动启动:

```bash
cd backend
go run ./cmd/server
```

```bash
cd frontend
pnpm run dev
```

## 构建

`backend/go.mod`、后端 CI、发布、安全扫描和三份 Dockerfile 使用 Go 1.27.5。Windows 上用同版 Go 构建 golangci-lint。`golang.org/x/net` 为 v0.64.0，本地直接导入的 `x/sys` 与 `x/text` 分别使用 v0.50.0、v0.44.0。前端 `pnpm run build` 依次执行 `check:i18n`、`vue-tsc -b` 和 Vite 构建。

根目录:

```bash
make build
```

后端:

```bash
cd backend
make build
```

前端:

```bash
pnpm --dir frontend run build
```

前端构建产物输出到 `backend/internal/web/dist`, 后端使用 embed tag 打包前端。

图片生成页端点为构建期变量: `VITE_IMAGE_GENERATION_ENDPOINT`(默认 `/v1/images/generations`)、`VITE_IMAGE_EDIT_ENDPOINT`(默认 `/v1/images/edits`)、`VITE_IMAGE_MODELS_ENDPOINT`(默认 `/v1/models`)。三者解析后的 origin 必须一致, 否则页面停用模型自动发现、仅允许手动模型; 把生图端点指向外部网关时须同时配置同 origin 的模型端点, 并由该服务提供 HTTPS 与 CORS。

人员表截图依赖 `html2canvas`，`frontend/vite.config.ts` 将其单独分为 `vendor-screenshot`，只在点击截图时动态加载。验证分包时应确认产物含该 chunk，且 `index.html` 不预加载它；单独运行 Vite 验证时显式传 `--config vite.config.ts`，避免本机旧生成的 `vite.config.js` 覆盖源码配置（正式 build 先执行 `vue-tsc -b`）。

embed 模式只给 Vite `assets/` 下文件名带 8 字符 fingerprint 的资源设置一年 `immutable` 缓存; unhashed assets、`logo.svg`、`favicon.ico`、HTML 和 SPA fallback 不使用静态长缓存。`deploy/Caddyfile` 只负责 TLS/反向代理, 不重复按路径强制 immutable, fingerprint 判定由后端 `static_cache.go` 统一负责。根级 API `/alpha/search` 和 `/videos/*` 必须由 `shouldBypassEmbeddedFrontend` 旁路, 不能回退为 SPA HTML。更改资源路径、根级 API 或 Vite 文件名策略时要同步 `backend/internal/web/embed_on.go`、`static_cache.go` 与测试。

bundled `deploy/Caddyfile` 的 `encode` 使用显式 content-type allowlist, 不匹配 `text/event-stream`; 不要改回 `text/*` 或 `encode gzip zstd`, 否则 SSE 可能被压缩并缓冲到流结束。`flush_interval` 保持未设置, 让 Caddy 自动 flush SSE 且客户端断开能继续向上游传播；`deploy/test-caddyfile-cache.sh` 同时守卫唯一 encode block、非 SSE 压缩列表和该 flush 合同。Nginx 同样要把 `text/event-stream` 排除在 `gzip_types` 外。

## Apple container

Apple 芯片 Mac + macOS 26 可使用 Apple `container` 1.1.0+ 运行本地 Sub2API/PostgreSQL/Redis。入口为 `deploy/apple-container.sh`, 完整限制、持久化和升级说明在 `deploy/APPLE_CONTAINER.md`:

```bash
cd deploy
./apple-container.sh init
./apple-container.sh up
./apple-container.sh status
```

该脚本面向本地开发和人工运维, 不提供生产级持续重启监管。shell 语法与 fixture 测试由 `.github/workflows/backend-ci.yml` 的 macOS `shell` job 执行 `/bin/bash -n deploy/apple-container.sh` 和 `/bin/bash deploy/tests/apple-container-test.sh`; Windows 本机没有 bash 时可依赖该 CI 关卡, 不要用 PowerShell 解释脚本。

## Astra 紧急回退

只想不限制档位时，在系统设置把“GPT-6.3 Astra 思考档位（全局）”选为“关闭（不限制）”即可，不影响有分组档位的分组。以下标记文件用于后台不可用或规则本身异常。

适用于已经部署本版本的 Linux 实例，118、124 分别操作。默认路径下，`sudo touch /etc/sub2api-astra-effort.disabled` 停用本地强度限制，`sudo unlink /etc/sub2api-astra-effort.disabled` 重新启用。不需重启，下一次 HTTP 请求或已有 WS 的下一轮生效。标记检查失败时旁路本地规则，状态变化查看 `[Astra] local effort rule`。若配置了 `SUB2API_ASTRA_EFFORT_DISABLE_FILE`，使用该绝对路径。不要把标记放在发布树或共享网络目录。停用后全局档位不再执行，分组档位映射退回普通映射，只对模型名写作 `gpt-6.3-astra` 的请求把明确的 max 改写成转发值（等价拼写和未带 model 的 WS 续轮不改写，要压住须设分组上限），Codex 客户端已缓存的目录默认档位要等目录刷新（约 15 分钟）才恢复。

上线前及每次调高或关闭全局档位（系统设置 `openai_astra_reasoning_effort`）前，按[上线与调档前检查](../../docs/features/openai-astra-reasoning-effort-design-cn.md#上线与调档前检查)在该站点执行分组检查 SQL。分组的上限和映射只对新建的 WS 连接生效，全局档位则从下一轮生效：改完分组后等已有连接重连（或重启服务）再调高全局档位。默认配置上线也会让没选过档位的 Codex 用户从 low 升到 medium，先上一个站点观察 Astra 用量。

本功能首次上线应先创建禁用标记，先验证一个站点。源码部署时将下文构建输出改为 `bin/server.next`，不要直接覆盖 `bin/server`。按[首次发布与备份](../../docs/features/openai-astra-reasoning-effort-design-cn.md#首次发布与备份)安装并使用 `tools/astra_release.py`。新程序不能启动或热关闭无效时，已完成此工具备份的主机可执行 `sudo /usr/local/sbin/xyai-astra-release rollback`。工具仅恢复同机应用二进制，须确认数据库与配置兼容。验证用 `python -B -m unittest discover -s tools -p test_astra_release.py`。

## 生产源码部署

生产服务器源码部署基线:

- 代码目录: `/opt/sub2api`
- 部署方式: 源码 + systemd, 不是 Docker
- 应用服务: `sub2api`
- systemd 启动二进制: `/opt/sub2api/backend/bin/server`
- systemd 工作目录: `/opt/sub2api/backend`
- 禁止操作: 不重启 PostgreSQL, Redis, Nginx; 不修改服务器 Codex 登录或认证配置。

上线前只读检查:

```bash
cd /opt/sub2api
git status --short --branch
git fetch origin
git log --oneline -n 3 origin/main
```

如果工作树不干净, 立即停止上线。确认干净后再切换和拉取目标分支, 例如部署 `origin/main`:

```bash
cd /opt/sub2api
git checkout main
git pull --ff-only origin main
```

生产构建顺序必须先前端、后后端:

```bash
cd /opt/sub2api
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run build

cd /opt/sub2api/backend
CGO_ENABLED=0 go build -tags embed -ldflags="-s -w -X main.Version=$(tr -d '\r\n' < ./cmd/server/VERSION)" -trimpath -o bin/server ./cmd/server
chown sub2api:sub2api /opt/sub2api/backend/bin/server
chmod 0750 /opt/sub2api/backend/bin/server
```

关键原因:

- 前端必须先构建到 `backend/internal/web/dist`, 否则后端二进制不会嵌入最新前端产物。
- 后端必须使用 `-tags embed`, 否则会编入 `backend/internal/web/embed_off.go`, 页面可能返回 `Frontend not embedded. Build with -tags embed to include frontend.`
- root 构建后要修正 `/opt/sub2api/backend/bin/server` 的 owner 和 mode, 否则 systemd 以 `sub2api` 用户启动时可能报 `status=203/EXEC` 和 `Permission denied`。

仅重启应用服务:

```bash
systemctl restart sub2api
```

重启后检查:

```bash
systemctl status sub2api --no-pager
journalctl -u sub2api -n 120 --no-pager
ss -lntp | grep sub2api || ss -lntp | grep -E '8080|5299'
curl -fsS http://127.0.0.1:52997/ | head -5
```

`curl` 返回 `<!doctype html>` 和 `<html lang="zh-CN">` 说明前端已正确嵌入。

部署后核对清单（2026-10-25/26 两次部署沿用）：本机与公网 `/health` 返回 200 且 `status=ok`；本次改动涉及的页面路由返回 200，且线上对应 `assets/*.js` 与本次构建产物逐字节一致；运行中进程的二进制（`/proc/<pid>/exe`，0.2.31 起 MainPID 与其 Worker 子进程都要查）与磁盘 `bin/server` 的 SHA-256 相同、`NRestarts=0`；记录 Redis、PostgreSQL、Nginx 部署前后的 PID 与启动时间，证明只重启了 sub2api；启动日志无 ERROR/FATAL/panic（既有 trusted_proxies/CORS 警告除外）。这些只证明构建与启动正确，不替代新功能的业务验收。`systemctl restart sub2api` 会进入应用启动流程, 应用启动会自动执行 `backend/migrations` 中未执行的 SQL migration; 不要手动处理数据库。若启动失败, 先看 `journalctl -u sub2api -n 120 --no-pager`。

## 验证命令

后端:

```bash
cd backend
go test -tags=unit ./...
go test -tags=integration ./...
golangci-lint run ./...
```

Ent schema 或 Wire provider/lifecycle 变化后必须从生成源刷新产物:

```bash
cd backend
go generate ./ent
go generate ./cmd/server
```

从仓库根目录可等价运行 `make -C backend generate`；生成失败时修复 schema/provider source 或工具依赖, 不直接手改 `backend/ent/` 与 `backend/cmd/server/wire_gen.go`。

Windows 本地 Go 验证固定入口:

- 不直接用默认 `go env`; 本机默认 `GOMODCACHE` 可能指向 `D:\project\pkg\mod`, 默认 `GOCACHE` 可能指向用户级 `go-build`, 容易出现 `Access is denied` 或 `.test.exe` 文件锁。
- 固定复用 `backend/.gocache/review-cache` 作为 `GOCACHE`, `backend/.gocache/review-gopath/pkg/mod` 作为 `GOMODCACHE`; 这样第二次以后不需要重新下载 toolchain 和模块。
- 每一轮测试必须使用新的 `GOTMPDIR`(`backend/.gocache/run-tmp-*`), 不复用上一次的临时目录。Windows 可能短暂占用 `*.test.exe`; 如果复用同一个 `GOTMPDIR`, 下一次容易继续失败。
- 串行运行 `-p 1 -count=1`; 全包很慢时先跑 smoke 包, 再按风险面追加包。
- `backend/.gocache` 里若存在历史 `00` 到 `ff` 分片目录、`review-tmp` 或固定 `run-tmp`, 视为旧实验缓存; 稳定入口只依赖 `review-cache`, `review-gopath` 和每轮新建的 `run-tmp-*`。
- 仓库内打包/编译缓存目录由根 `.gitignore` 排除, 不计入提交: `.gocache/`、`.gomodcache/`、`.gotmp/`、`backend/.gocache/`、`backend/.gomodcache/`、`backend/.gotmp/` 及 `backend/.go-test-cache/`、`backend/.gocache-test/`、`backend/.gotmp-*`。根目录或 `backend` 下若用 `GOCACHE`/`GOMODCACHE` 指向这些路径, 仅本机使用。

```powershell
$ErrorActionPreference = "Stop"
$repo = (git -C . rev-parse --show-toplevel).Trim()
$backend = Join-Path $repo "backend"
$cacheRoot = Join-Path $backend ".gocache"
$env:GOCACHE = Join-Path $cacheRoot "review-cache"
$env:GOPATH = Join-Path $cacheRoot "review-gopath"
$env:GOMODCACHE = Join-Path $env:GOPATH "pkg\mod"

$resolvedRepo = (Resolve-Path -LiteralPath $repo).Path
foreach ($path in @($env:GOCACHE, $env:GOPATH, $env:GOMODCACHE)) {
  $parent = Split-Path -Parent $path
  if (-not (Test-Path -LiteralPath $parent)) {
    New-Item -ItemType Directory -Force -Path $parent | Out-Null
  }
  $candidate = if (Test-Path -LiteralPath $path) { (Resolve-Path -LiteralPath $path).Path } else { $path }
  if (-not $candidate.StartsWith($resolvedRepo + [System.IO.Path]::DirectorySeparatorChar)) {
    throw "Refusing path outside workspace: $candidate"
  }
}
New-Item -ItemType Directory -Force -Path $env:GOCACHE,$env:GOMODCACHE | Out-Null

# 只清理临时执行目录; 不清 review-cache / review-gopath, 否则下次会重新下载和编译。
Get-ChildItem -LiteralPath $cacheRoot -Directory -Filter "run-tmp-*" -ErrorAction SilentlyContinue |
  Remove-Item -Recurse -Force

Set-Location $backend
$packages = @(
  "./internal/config",
  "./internal/server/routes",
  "./internal/handler"
)

for ($attempt = 1; $attempt -le 3; $attempt++) {
  $env:GOTMPDIR = Join-Path $cacheRoot ("run-tmp-{0}-{1}" -f (Get-Date -Format "yyyyMMddHHmmss"), $attempt)
  New-Item -ItemType Directory -Force -Path $env:GOTMPDIR | Out-Null
  Write-Host "attempt=$attempt GOTMPDIR=$env:GOTMPDIR"

  go test -tags=unit -p 1 -count=1 @packages
  if ($LASTEXITCODE -eq 0) {
    break
  }

  Start-Sleep -Seconds 2
}

if ($LASTEXITCODE -ne 0) {
  exit $LASTEXITCODE
}
```

常用包组合:

| 场景 | 包 |
| --- | --- |
| 后端 smoke / 合并后路由和 handler 基线 | `./internal/config ./internal/server/routes ./internal/handler` |
| 网关/service 高风险改动 | `./internal/service` |
| repository 或 SQL 相关改动 | `./internal/repository ./internal/config` |
| Wire/provider 变更 | `./cmd/server ./internal/handler ./internal/server/routes` |

0.1.172-0.1.173 专项回归入口（后端命令在 `backend/` 目录运行）:

| 风险面 | 命令 |
| --- | --- |
| migration checksum / `_notx` / invalid index 恢复 | `go test -tags=unit -p 1 -count=1 ./internal/repository -run 'Migration|Migrations'`；需要真实 PostgreSQL schema 时再运行 `go test -tags=integration -p 1 -count=1 ./internal/repository -run 'Migration|Migrations'` |
| Channel Monitor V1/V2 互斥、聚合和权限 | `go test -tags=unit -p 1 -count=1 ./internal/service ./internal/repository ./internal/handler ./internal/server/routes -run 'ChannelMonitor(V2|Mode|Probe)'` |
| Grok OAuth/session、Voice/Search/Video 路由 | `go test -tags=unit -p 1 -count=1 ./internal/pkg/xai ./internal/service ./internal/repository ./internal/handler ./internal/handler/admin ./internal/server/routes -run 'Grok|SessionStore|WebSearch'` |
| 上游响应模型采集与 mismatch 三态 | `go test -tags=unit -p 1 -count=1 ./internal/service ./internal/repository ./internal/handler ./internal/handler/dto -run 'Upstream(ResponseModel|ModelMismatch)|UpstreamModel'` |
| Gemini 实际图片计数与 failover 重置 | `go test -tags=unit -p 1 -count=1 ./internal/service -run 'GeminiImage|Gemini.*Image'` |
| 前端 settings/auth/usage 往返 | `pnpm --dir frontend exec vitest run src/views/admin/__tests__/SettingsView.spec.ts src/views/auth/__tests__/RegisterView.spec.ts src/views/auth/__tests__/EmailVerifyView.spec.ts src/components/admin/usage/__tests__/UsageFilters.spec.ts src/components/admin/usage/__tests__/UsageTable.spec.ts src/views/admin/__tests__/UsageView.spec.ts`（仓库根目录运行） |

0.1.174-0.1.176 专项回归入口（后端命令在 `backend/` 目录运行）:

| 风险面 | 命令 |
| --- | --- |
| Responses/Chat `x_search`、reasoning alias、Cline usage 包装与 compatible cache | `go test -p 1 -count=1 ./internal/pkg/apicompat ./internal/service -run 'XSearch|ReasoningAlias|NestedData|CompatibleCache|ExtractOpenAIUsage'` |
| Grok 缺 usage guard、Grok 4.6/JWT tier、Realtime 音频计费 | `go test -p 1 -count=1 ./internal/pkg/xai ./internal/service ./internal/handler -run 'Grok|SubscriptionTier|Realtime|MissingUsage'` |
| 分组逐模型定价、长上下文开关与 migration 221 | `go test -p 1 -count=1 ./internal/service ./internal/repository ./internal/handler/admin -run 'Group.*Pricing|ModelPricing|LongContext|Migration'` |
| 备份分卷、manifest 验证与定时 leader lock | `go test -p 1 -count=1 ./internal/service ./internal/repository -run 'Backup|Archive|Leader'` |
| 前端分组定价、备份、Usage Request ID 和 Grok 档位 | `pnpm --dir frontend exec vitest run src/views/admin/__tests__/UsageView.spec.ts src/components/admin/usage/__tests__/UsageTable.spec.ts src/views/admin/__tests__/BackupView.spec.ts src/views/admin/__tests__/groupsImagePricing.spec.ts src/components/common/__tests__/PlatformTypeBadge.grok.spec.ts`（仓库根目录运行） |

0.1.177 专项回归入口（后端命令在 `backend/` 目录运行）:

| 风险面 | 命令 |
| --- | --- |
| 分组日用量 rollup、清理/重算水位和配置时区 | `go test -p 1 -count=1 ./internal/repository ./internal/service ./internal/handler/admin -run 'GroupUsage|Rollup|UsageSummary|Timezone'`；真实 PostgreSQL trigger/DST 行为再用 `-tags=integration` 对 `./internal/repository` 运行同一过滤条件 |
| remote compaction v2、Responses capability 与账号调度 | `go test -p 1 -count=1 ./internal/handler ./internal/service -run 'Compact|Compaction'` |
| `x-codex-turn-state`、指纹 opt-in 与 passthrough | `go test -p 1 -count=1 ./internal/service -run 'TurnState|Fingerprint|Passthrough'` |
| 前端分组今日/昨日费用和账号表单默认值 | `pnpm --dir frontend exec vitest run src/api/__tests__/admin.groups.usage-summary.spec.ts src/views/admin/__tests__/GroupsView.columnSettings.spec.ts src/components/account/__tests__/CreateAccountModal.spec.ts src/components/account/__tests__/EditAccountModal.spec.ts src/components/account/__tests__/BulkEditAccountModal.spec.ts`（仓库根目录运行） |

0.1.185 专项回归入口（后端命令在 `backend/` 目录运行）:

| 风险面 | 命令 |
| --- | --- |
| Codex routed catalog、分组隔离与路由 | `go test -p 1 -count=1 ./internal/handler ./internal/server/routes ./internal/service -run 'CodexModels|GatewayCodexModels|CodexModel|Catalog'` |
| 价格 override、目录长上下文阶梯与 DB 启动重试 | `go test -p 1 -count=1 ./internal/service ./internal/repository -run 'Pricing|LongContext|DeepSeek|TransientDatabase|InitializeDatabase'` |
| native compaction、reasoning 双口径与公开分组限制 | `go test -p 1 -count=1 ./internal/handler ./internal/handler/admin ./internal/repository ./internal/service -run 'NativeCompaction|RequestedReasoningEffort|ReasoningEffort|UserCanBindGroup|RestrictPublicGroups'` |
| 前端 Codex config、用量和本地时间口径 | `pnpm --dir frontend exec vitest run src/__tests__/integration/usage-reasoning-effort.spec.ts src/api/__tests__/codex.spec.ts src/utils/__tests__/codexCatalogConfig.spec.ts src/utils/__tests__/formatDateTimeLocalInput.spec.ts src/utils/__tests__/formatReasoningEffort.spec.ts src/components/keys/__tests__/UseKeyModal.spec.ts src/components/admin/usage/__tests__/UsageFilters.spec.ts src/components/admin/usage/__tests__/UsageTable.spec.ts src/views/admin/__tests__/UsageView.spec.ts src/views/user/__tests__/UsageView.spec.ts`（仓库根目录运行） |

0.2.0 专项回归入口（后端命令在 `backend/` 目录运行）:

| 风险面 | 命令 |
| --- | --- |
| 分组 Fast/Free Fast、reasoning 模型范围与超限动作 | `go test -p 1 -count=1 ./internal/handler/admin ./internal/handler/dto ./internal/repository ./internal/service -run 'OpenAIFast|ForceOpenAIFast|FreeOpenAIFast|ReasoningEffort'` |
| Kimi 原生 Responses、API Key cache identity 与网关边界 | `go test -p 1 -count=1 ./internal/handler ./internal/pkg/claude ./internal/service ./internal/service/openai_ws_v2 -run 'Kimi|CNProvider|PromptCache|AutomationBootstrap|Fallback|TerminalEvent|ModelNotFound'` |
| migration 232/233、渠道 1h cache-write 和 Fable 5.1 价格 | `go test -p 1 -count=1 ./internal/pkg/claude ./internal/repository ./internal/service ./migrations -run 'Migration|CacheWrite|ChannelPricing|Fable|OpenAIFast'` |
| 前端分组策略、账号、渠道/Model Plaza 和 Key 模型 | `pnpm --dir frontend exec vitest run src/components/account/__tests__/CreateAccountModal.spec.ts src/components/account/__tests__/EditAccountModal.spec.ts src/components/account/__tests__/credentialsBuilder.cnAdaptive.spec.ts src/components/admin/group/__tests__/ReasoningEffortPolicyFields.spec.ts src/components/keys/__tests__/UseKeyModal.spec.ts src/components/modelPlaza/__tests__/PlazaModelPricingTable.spec.ts src/composables/__tests__/useModelWhitelist.spec.ts src/views/admin/__tests__/groupsOpenAIFast.spec.ts src/views/admin/__tests__/groupsReasoningEffort.spec.ts`（仓库根目录运行） |

如果出现 `fork/exec ... *.test.exe: The process cannot access the file because it is being used by another process.`, 不要改业务代码, 也不要切回默认 Go cache。确认没有残留 `go.exe` / `*.test.exe` 进程后, 用上面的固定入口重跑; 它会换新的 `GOTMPDIR`。只有怀疑缓存损坏时才删除 `backend/.gocache/review-cache` 或 `backend/.gocache/review-gopath`, 删除后首次运行会重新下载 Go toolchain 和模块。

如果同一测试二进制在多个 fresh `GOTMPDIR` 中持续 `Access is denied`, 且连 `Get-Acl` 或只读文件句柄都被拒绝, 应通过 `Get-CimInstance -Namespace root/SecurityCenter2 -ClassName AntiVirusProduct` 核对第三方安全软件, 不要只查 Windows Defender。未经授权不得关闭杀软或添加白名单; 也不能把 `go list -tags=...` 的文件集合等价、其他 tag 通过或 `go test -c` 编译成功写成被阻断命令的“通过”。交付记录必须分别列出完整命令的通过包、被阻断包、独立重跑和环境证据。

Repository 的纯 PostgreSQL integration 可显式复用外部临时数据库, 不启动 Testcontainers PostgreSQL/Redis。仅在 `-run` 已限定为不依赖 Redis 的数据库测试时设置 `SUB2API_POSTGRES_ONLY_INTEGRATION_DSN`; 默认未设置时仍使用 CI 的 Docker Testcontainers 完整路径。DSN 只通过当前进程环境变量传入, 不写入仓库或测试日志。

```powershell
$env:SUB2API_POSTGRES_ONLY_INTEGRATION_DSN = "host=127.0.0.1 port=55432 user=postgres dbname=postgres sslmode=disable"
go test -tags=integration -p 1 -count=1 ./internal/repository -run OrganizationUsage -v
Remove-Item Env:SUB2API_POSTGRES_ONLY_INTEGRATION_DSN
```

```powershell
Get-CimInstance Win32_Process |
  Where-Object { $_.Name -match "^(go|compile|link|vet|.*\.test)\.exe$" } |
  Select-Object ProcessId,ParentProcessId,Name,CommandLine
```

不要在已经 `cd backend` 后再写 `Join-Path (Get-Location) "backend\..."`, 这会生成 `backend/backend` 缓存目录; 该目录可能被 Go/gopls 暂时锁住, 清理会反复失败并污染后续状态判断。

2026-07-09 重启后本机复测: 上述固定入口已验证 `go test -tags=unit -p 1 -count=1 ./internal/config ./internal/server/routes ./internal/handler` 通过。复测过程中固定复用同一个 `GOTMPDIR` 曾触发 `config.test.exe` 文件占用; 改为 fresh `run-tmp-*` 后通过。前端同步验证 `cmd.exe /c pnpm --dir frontend run typecheck` 通过。全包后端测试日志若混入预期 error 日志, 只以 `^--- FAIL:` / `^FAIL` 判定真实失败。
前端:

```bash
pnpm --dir frontend run lint:check
pnpm --dir frontend run typecheck
pnpm --dir frontend exec vitest run
```

根目录 Makefile:

```bash
make test-backend
make test-frontend
make test
```

Windows 没有 make 时, 直接运行 Makefile 内对应原始命令。

## CI

`.github/workflows/backend-ci.yml`:

- Apple container shell: macOS 15, 检查脚本语法并运行 fixture test。
- 后端单元测试: `make test-unit`
- 后端集成测试: `make test-integration`
- 前端: pnpm 9, Node 20, `pnpm install --frozen-lockfile`, `make test-frontend`
- golangci-lint: `golangci/golangci-lint-action@v9`, version `v2.14.0`, working-directory `backend`，**全量扫描**（没有 only-new）。2026-11-08 起全量为 0（TD-004 关闭），新增任何 lint 问题都会让 CI 变红。本地核对：`golangci-lint run --timeout=30m --max-same-issues=0 --max-issues-per-linter=0 ./...`，再加 `GOOS=linux` 跑一遍（CI 在 Linux）；不加两个 max 参数时数量会被默认上限截断（曾经显示 34，实际 95）。
- Go 版本校验使用 `go1.27.5`

`.github/workflows/security-scan.yml`:

- 后端: `govulncheck ./...`
- 前端: `pnpm audit --prod --audit-level=high --json > audit.json || true`
- audit 例外检查: `tools/check_pnpm_audit_exceptions.py --audit frontend/audit.json --exceptions .github/audit-exceptions.yml`

`.github/workflows/release.yml` 负责 tag `v*` 发布。管理端版本徽章可查询最近 3 个 GitHub release 并触发在线回退; 服务端实现位于 `internal/service/update_service.go` 和 `internal/repository/github_release_service.go`, 回退属于高风险系统操作, 必须保留管理员校验、目标版本校验和执行日志。可选环境变量 `UPDATE_GITHUB_TOKEN` 只给 `https://api.github.com` release 查询附加 Bearer token, `GITHUB_TOKEN` / `GH_TOKEN` 不复用；release asset 与 checksum 下载保持匿名, API redirect 离开该 host 时删除 Authorization。

## 多站点用量与人员同步（118 ⇄ 外站）

设计、上线顺序与回滚唯一入口：`docs/features/multi-node-usage-sync-design-cn.md`。状态（2026-12-04）：全部上线。124 权限治理与人员同步（`apply`，118 每 10 分钟）；118 已发版带上 migration 266，用量同步每日 01:00，`2026-12-02` 起的历史已回刷并与 124 对平。未做的验收项与待办以设计文档 §10 为准。

- 脚本在 `tools/multi-site-sync/`，两站都装在 root 所有的 `/opt/xyai-multi-site-sync/`（仓库安装副本，不在服务器上直接改）。不要装进 `/opt/sub2api`：118 那里是必须保持干净的发布工作树，且应用目录归应用用户所有，强制命令脚本放进去应用用户就能替换。只依赖 Python 3.8 标准库、`psql`、`ssh`；用法、配置键与退出码写在各文件头。
- 118 侧：运行用户 `xyai-sync`（无登录 shell，主目录 `/var/lib/xyai-multi-site-sync` 放告警状态、进程锁、`known_hosts`），数据库角色 `multi_site_sync`（`users` 六列只读，外加两张外站表）。`/etc/cron.d/xyai-multi-site-sync`：`sync_users.py` 每 10 分钟（错开到 5 分）并在 01:00 先兜底跑一次，`sync_external_usage.py` 每日 01:00 紧随其后；二者共用 `sync_common.py`。日志 `/var/log/xyai-multi-site-sync/{users,usage}.log`（logrotate 按周）。配置 `multi-site-sync.json`（示例 `config.example.json`，`root:xyai-sync` 0640）；数据库与 SMTP 密码放 `PGPASSFILE`、`smtp_password_file`，不进配置文件。告警发给配置里的 `alert.to`。
- 外站侧：`remote/export_usage_daily.sh`、`remote/apply_user_sync.sh` 分别是两把 SSH 密钥在 `authorized_keys` 里的强制命令（`restrict,from="<118 私网地址>",command="..."`），同目录 `site.conf`（示例 `remote/site.conf.example`）。两把密钥共用登录用户 `xyai-sync`，其主目录与 `authorized_keys` 归 root。`backend/internal/repository/sql/` 的两份函数 SQL 用应用表属主手工执行，文件改动后重新执行；签名变化先 `DROP FUNCTION` 旧签名。
- 连不上外站时先看两处：124 的 sshd 有 TCP wrappers，`/etc/hosts.allow` 里要有 118 的私网地址，否则报 `kex_exchange_identification: Connection reset by peer`；118 运行用户的 `known_hosts` 要有 124 全部类型的主机密钥，只有一种时可能报 `Host key verification failed`。
- 用量同步：自动窗口从 `min(昨天-2 天, 上次成功日或站点 first_date)` 到昨天，连续失败后自动补齐。手工 `--from`/`--to` 必须带 `--site`；`--from` 晚于水位次日、`--to` 晚于昨天会被拒（退出码 2）。某天请求数比库内少则整轮拒绝并保留旧数据，确属外站有意清理才带 `--allow-shrink`，且必须同时写明 `--site`、`--from`、`--to`（不能落在自动窗口上，否则退出码 2）。`--dry-run` 不写库。
- 人员同步：118 只送快照。演练/落库（`USER_SYNC_MODE`，缺省 `dry-run`）、管理员白名单、一次性 force（在外站 `touch` 标志文件，一小时内有效、用一次即删）都只在外站 `site.conf` 与本机操作，118 侧没有对应参数。force 标志进入数据库调用就算用掉：那一轮被函数拒绝或数据库失败时，告警里会写 `force flag ... was used up`，修好原因后要重新 `touch`。批量停用阈值是启用非白名单账号数的 10%（向下取整，至少 1）。被拒原因见 security-and-reliability“多站点用量与人员同步边界”。
- 观测：`SELECT id, site_id, window_start, window_end, status, unmatched_emails, error_message, started_at FROM external_usage_sync_runs ORDER BY id DESC LIMIT 10;` 最近一次失败或水位未到昨天（01:30 后）时，报表页外站水位显示告警徽标。告警邮件按告警键退避（缺省 1 小时）。
- 停用：注释 118 的 cron 并清空 `external_usage_user_daily_rollups` 与 `external_usage_sync_runs`，报表立即回到单站口径，无需重启。
- 验证：`python -m unittest discover -s tools/multi-site-sync -p "test_*.py" -v`（强制命令脚本的用例在没有 `flock` 的 Git Bash 下跳过）；Go 集成 `go test -tags=integration -p 1 -count=1 ./internal/repository -run 'TestOrganizationUsageExternalIntegration|TestExternalUsageSyncSQL' -v`，以两个受限角色实测最小权限。服务端 `lc_messages` 非英文时权限错误文本是本地化的，判定一律用 SQLSTATE。
- 本机端到端实跑方法（2026-12-04 做过一次）：嵌入式 PG 起两个库分别充当 118 与外站，用真实 `psql` 安装角色与两份函数，`ssh.command` 指向一个把远端命令放进 `SSH_ORIGINAL_COMMAND` 后本地执行强制命令脚本的替身。Windows 上要把强制命令脚本里的进程替换改成临时文件（原生 `psql.exe` 打不开 `/dev/fd`），并在替身里去掉 Python 文本管道加上的回车。

## 组织用量日汇总验证与上线

- 迁移 `246_organization_usage_daily_rollups.sql` 在 `usage_logs` 上创建触发器（`CREATE TRIGGER` 短暂持有 SHARE ROW EXCLUSIVE），建议低峰发布。部署后作业逐日回填约 90 天，回填期间未发布日期自动读原始日志。
- 观测：`SELECT closed_before FROM usage_user_rollup_state` 应在午夜 00:10 后推进到当天；`usage_user_rollup_dirty_days` 应在 1 分钟内清空；日志关注 `organization_usage_rollup_reconcile_mismatch`（每小时对账发现不一致并已登记重建）与 `organization_usage_rollup_run_failed`。
- 正确性专项（真实 PG）：`go test -tags=integration -p 1 -count=1 ./internal/repository -run 'OrganizationUsageRollup' -v`，覆盖汇总开/关逐位一致、迟到写入/删除/改平台、触发器和对账修复。
- 性能：`ORGANIZATION_USAGE_ROLLUP_BENCH=1` 跑 `TestOrganizationUsageRollupIntegration_ProductionShapedBenchmark`（135 用户、每天 4.7 万日志、30 天）；`ORGANIZATION_USAGE_PERF_ROLLUP=1` 让既有部门性能/EXPLAIN 测试先发布汇总再测。
- 本机嵌入式 PG 反复复用会残留其他套件提交的当天数据，`UsageLog`/订阅列表若干用例在同库重跑时失败；验证新改动时用新建空库跑全量。

## 忘记密码与邮件重置地址

- 管理后台 `/admin/settings` 的“注册设置”中，开启“邮件验证”和“忘记密码”后显示“前端地址”（数据库 setting `frontend_url`）。填写用户可访问的前端站点根地址，如 `https://example.com`，不带 `/login`、`/admin`、`/api/v1` 或 `/reset-password`；邮件发送还需在“邮件设置”配置可用 SMTP。
- `backend/internal/service/setting_public.go` 的 `GetFrontendURL` 优先读取非空数据库设置，否则回退 `server.frontend_url`；两者都为空时忘密接口返回 `Password reset is not configured`。
- `backend/internal/service/auth_service.go` 自动追加 `/reset-password`，`email_service.go` 再追加编码后的 `email`、`token` 查询参数；默认链接有效期 30 分钟。前端路由在 `frontend/src/router/index.ts`，无需另建重置页面。
- 验证入口：核对上述地址、开关与 SMTP 配置；经授权向自有测试账号发重置邮件后检查链接与页面。接口成功响应本身不证明账号存在或邮件已送达（异步队列及防账号枚举）。

## 配置文件

示例配置: `deploy/config.example.yaml`。

配置来源优先级: 环境变量覆盖配置值；显式非空 `CONFIG_FILE` 时只读取该文件, 不再扫描 `DATA_DIR` 或默认目录, 文件缺失属于启动错误。未设置 `CONFIG_FILE` 时按 `DATA_DIR`、`/app/data`、当前目录、`./config`、`/etc/sub2api` 搜索 `config.yaml`；setup 前的 `GetServerAddress()` 使用同一文件选择逻辑。

主要配置组:

- `server`: host, port, mode, frontend_url, trusted_proxies, h2c, request body 上限; `read_header_timeout=10`、`max_header_bytes=65536`、`idle_timeout=120` 构成 HTTP ingress 基线, 不设置会截断 SSE/WS 的 `WriteTimeout`; `enable_server_timing` 默认 `false`, 也可用精确环境变量 `ENABLE_SERVER_TIMING=true` 开启管理端可观测响应头。`server.trusted_proxies` 只有在显式出现在配置或 `SERVER_TRUSTED_PROXIES` 环境变量时才启用 Gin 可信代理链；显式空数组表示禁用转发 IP 信任, 未配置时也使用直连 peer。
- `security.trust_forwarded_ip_for_api_key_acl` 是旧部署兼容开关, 代码默认 `true`: 开启时原始转发头接管客户端 IP 解析, 并按 `security.forwarded_client_ip_headers`、`CF-Connecting-IP`、`X-Real-IP`、`X-Forwarded-For` 顺序取值；关闭时才以 `server.trusted_proxies` 为权威。自定义头最多 16 个合法且不重复的 HTTP header 名, 可用 `SECURITY_FORWARDED_CLIENT_IP_HEADERS` 逗号分隔注入, 也可在管理设置页热更新。`deploy/config.example.yaml` 明确采用更安全的 `false` 与 loopback trusted proxies, 生产应按真实直连代理 CIDR 收紧。
- `run_mode`: `standard` 或 `simple`。
- `cors`: allowed origins 和 credentials。
- `security`: URL allowlist, response headers, CSP, proxy probe, proxy fallback, `trust_forwarded_ip_for_api_key_acl` 与 `forwarded_client_ip_headers`。客户端 IP 兼容开关默认 `true` 以兼容反代/Docker 升级；自定义 header 最多 16 个、按配置顺序优先, 仅在该开关开启时有效。关闭后必须正确配置 `server.trusted_proxies`。
- `gateway`: 上游超时, body size, request archive, request intercept, OpenAI WS, 调度, usage record, connection pool, Codex bridge。`max_body_size` 默认 256 MiB 供多模态/media, `text_max_body_size` 默认 32 MiB 并只用于 embeddings 与 alpha search 等纯文本入口。
- `token_analysis.client_family_rules`: User-Agent → 客户端族的有序规则(`family` 须匹配 `^[a-z0-9_]{1,32}$`, `pattern` 为不区分大小写的正则, 至多 64 条); 留空用内置规则, 配置即整体替换, 重启生效。已识别行按存下的 UA 自动重新映射: 自动索引每轮按 id 游标处理一批, 扫完一遍隔 1 小时复查, 写回按读出的 UA 与版本快照条件提交。多实例必须配置相同规则, 规则不同的实例长期并存会互相改写客户端族, 只允许滚动发布期间短暂出现。
- `gateway.grok.password_auth_enabled` 默认 `false`, 是 Grok 邮箱/密码转 SSO 再转 Build OAuth 的服务端能力开关；前端必须以 capabilities 响应为权威, 不能只根据本地状态显示入口。开启后 YesCaptcha 优先读取 `YESCAPTCHA_CLIENT_KEY`, 兼容旧名 `YESCAPTCHA_API_KEY`; 两者都缺失时密码授权返回 `GROK_OAUTH_CAPTCHA_KEY_REQUIRED`。密码和原始 SSO 只允许在单次授权链内短暂存在, 不写入配置、日志或账号凭据。
- Channel Monitor 的 `channel_monitor_enabled`、`channel_monitor_mode`(`v1|v2`)和 `channel_monitor_hide_throughput` 都是数据库 settings, 不是 YAML 配置。`channel_monitor_mode` 默认 `v1`; V1 主动探测与 V2 被动聚合互斥。`CHANNEL_MONITOR_V2_DISABLE_AGGREGATOR=1` 只跳过本节点 aggregator 的 `Start()`, 不改 mode、API guard 或数据库配置, 仅用于本地 seeded-data/demo 场景。
- 管理端运行时设置 `enable_client_dateline_normalization` 默认 `true`, 仅影响 Anthropic OAuth/SetupToken 转发, 用于清理客户端 dateline 隐写指纹; 关闭后请求体保持原样透传。
- `gateway.openai_ws.scheduler_score_weights.reset`: 默认 `0.0`, 用于给会话窗口最早重置的 OpenAI 账号加分; 关闭时不改变原调度行为。
- `gateway.openai_ws.scheduler_score_weights.quota_headroom`: 默认 `0.0`, 用于按 OpenAI/Codex 7d 剩余额度健康度给账号加分; 关闭时不改变原调度行为, 小流量灰度可从 `0.3` 起。
- `gateway.openai_scheduler`: OpenAI sticky session 逃逸配置; 默认开启, 可按 TTFT/error rate 跳过劣化 sticky 账号。
- `gateway.openai_proxy_stream_circuit`: OpenAI Responses SSE 代理断流的进程内 proxy-ID 熔断；`disabled` 默认 `false`, 可由 `GATEWAY_OPENAI_PROXY_STREAM_CIRCUIT_DISABLED` 整体关闭。`failure_threshold` 默认 2、`window_seconds` 默认 60、`ttl_seconds` 默认 600, 配置值只能非负, 0 回落默认。该状态不跨实例、不持久化, 重启清空；成功流清除观察, context cancel/deadline 不计失败。
- `gateway.openai_compact_model`: OpenAI `/responses/compact` 上游默认模型, 默认 `gpt-5.5`; 可在 compact endpoint 暂未支持新模型时临时降级, 不影响普通 `/v1/responses`。
- `gateway.openai_first_output_timeout_seconds`: 默认 `0` 关闭; 非零必须为 30-600 秒, 否则启动校验失败。只保护 native OpenAI HTTP streaming Responses, deadline 包含响应头等待, 不作用于 passthrough/WS; 首次语义输出前单次 attempt 暂存上限 8 MiB, 超时最多切号一次。原 attempt 可能已产生上游用量, 开启后必须接受重复上游计费风险。
- `gateway.openai_high_effort_first_output_timeout_seconds`: 默认 `0`, 表示 high/xhigh/max 继承标准 first-output timeout; 非零必须为 30-1800 秒, 且只有标准 timeout 已启用时才生效。
- `gateway.image_nonstream_keepalive_interval`: OpenAI 非流式图片 JSON 心跳秒数, 默认 `0` 关闭; 非零只允许 5-60 秒。首个心跳会提交 HTTP 200, 开启前必须确认调用方能接受已提交状态后的错误语义。
- `gateway.scheduling.prefer_soonest_reset`: 默认 `false`, 开启后负载感知调度优先选用会话窗口最早重置账号。
- `gateway.openai_ws`: OpenAI Responses WebSocket v2 和 HTTP bridge 配置; 首包较大时可保持客户端 WS, 改用 HTTP Responses 上游; `ingress_mode_default` 支持 `off|ctx_pool|passthrough|http_bridge`, 旧值 `shared/dedicated` 按 `ctx_pool` 兼容。
- `gateway.openai_ws.client_first_message_timeout_seconds`: 默认 30 秒, 必须为正数, 否则启动校验失败; 覆盖首条客户端 `response.create` 的完整读取和解压。大请求或慢链路可调到 120-300 秒, 但值越大会越久占用 ingress 连接和 lease 资源。
- `gateway.openai_ws.ingress_inter_turn_idle_timeout_seconds`: completed turn 之间的客户端空闲上限, 默认 300 秒, 0 关闭, 负数配置拒绝启动。
- `gateway.openai_ws.max_ingress_connections_per_api_key`: 多实例范围每个 API Key 的存活 ingress 连接上限, 默认 64, 0 关闭; 依赖 Redis lease, 缓存不支持或 lease 丢失时 fail-close。
- `database`: PostgreSQL 连接池。启动 migration 对 SQLSTATE `57P03` 和 `08*` 连接异常最多额外重试 8 次，退避从 1 秒开始并在 30 秒封顶；认证、checksum 和 SQL 等永久错误立即失败。Compose PostgreSQL healthcheck 同时执行 `pg_isready` 与 `SELECT 1`，只负责启动排序，不替代应用层重试。
- `database.user_platform_quota_flusher_*`: user x platform quota 写聚合 flusher 配置; 默认关闭, 开启时必须考虑多实例 leader lock。
- `redis`: Redis 连接池、ACL `username`、password 和 TLS；使用默认 Redis 用户时 `username` 留空。
- `api_key_auth_cache`: L1/L2 TTL、singleflight、`lookup_concurrency=64` 和进程内 invalid-auth abuse limiter；默认每可信客户端 IP（IPv6 按 `/64`）60 秒 120 次无效凭据后阻断 60 秒, capacity 16384。它不是 CDN/WAF 的替代品。
- `ops`: 运维监控开关。
- Panel API 限流不是 YAML 组, 由数据库 setting `panel_rate_limit_settings` 热管理；默认 `enabled=true,user_rpm=240,heavy_rpm=60,public_ip_rpm=300,exempt_admin=true`, 当前节点保存后立即刷新, 多节点最多等待 60 秒缓存 TTL。
- 动作验证码不是 YAML 独立组, 由数据库 settings 管理。腾讯验证码保存 AppID、AppSecretKey、Cloud SecretID/SecretKey；阿里云验证码保存 AccessKeyID/Secret、SceneID、Prefix、Region。默认关闭, public settings 只返回前端初始化所需的非 secret 字段。CSP 默认策略已放行 Cloudflare Turnstile、腾讯验证码和阿里云验证码 SDK/样式域名。
- OpenAI Codex 客户端版本自动同步默认开启, setting key 为 `openai_codex_version_auto_sync_enabled`；同步结果写入版本设置供 `codex_cli_only` 策略缓存读取。若部署不能访问 GitHub release API, 服务会保留旧值并告警。
- `jwt`, `totp`: 登录和 2FA 安全配置。
- OAuth: LinuxDo, WeChat, OIDC, DingTalk, GitHub, Google。
- `pricing`: 模型价格远程源、hash 校验和 fallback 文件。可选 `override_file` 优先级最高，按精确模型名对 JSON 字段做浅合并，值为 `null` 表示删除字段；修改后重启或等待下次目录下载生效。文件缺失/无效只告警并跳过 override，不中断目录/fallback 加载。
- `billing`: 计费熔断。
- `organization_usage.rollup_enabled`: 默认 `true`（环境变量 `ORGANIZATION_USAGE_ROLLUP_ENABLED`）。开启时组织用量报表读日汇总并启动 `OrganizationUsageRollupService`；配置只在启动时读取：设为 `false` 并重启应用进程后回到原始 `usage_logs` 聚合，无需改库，触发器继续登记脏日期，重新开启后自动补齐。
- `gemini`: OAuth 和本地 quota 模拟。
- `image_storage`: 异步图片任务总开关与 S3-compatible 结果存储; `enabled=true` 仍要求 bucket/access key/secret 完整。`endpoint`, `region`, `prefix`, `public_base_url`, `presign_expiry_hours`, `max_download_bytes` 控制 R2/S3 兼容上传和 URL 结果下载上限。管理端备份页通过 `/api/v1/admin/backups/image-storage` 读取、测试和保存运行时设置, 可复用备份 S3 凭据；保存目标受 step-up 2FA 保护, 独立 secret 加密入库且 API 不回显。数据库配置优先且保存后失效 resolver/uploader 缓存, 下一次异步图片请求立即采用新配置, 无需重启；从未保存过后台配置时回落 YAML/环境变量。`IMAGE_STORAGE_*`、`SERVER_TRUSTED_PROXIES` 和 `SECURITY_FORWARDED_CLIENT_IP_HEADERS` 已有 env reachability guard。当前任务 worker 只在进程内运行, 服务重启不会恢复 Redis 中的 `processing` 任务, 可能保留到默认 24h TTL。生产环境若上游 URL 不可信, 应保持 `image_storage` 关闭直至 SSRF/任务恢复风险被上游修复。
- Ollama Cloud usage 不是 YAML 配置组, 由数据库 setting `OLLAMA_CLOUD_USAGE_SETTINGS` 热管理；默认 `enabled=false`、`interval_minutes=60`、`debounce_minutes=1`, 保存时分别钳制到 15-1440 与 1-60。后台 worker 由模型请求更新时间驱动 due 判定, 使用 PostgreSQL/Redis leader lock, 单周期最多刷新 20 个 eligible 账号、并发 4, 通过账号代理访问固定 `https://ollama.com/settings`；session 持久化要求固定 `TOTP_ENCRYPTION_KEY`。

Prompt Audit 是数据库运行时设置, 不在 YAML 中新增独立配置组:

- `settings.prompt_audit_config` 保存配置版本、启用/阻断开关、worker/queue、group 范围、scanner 和 OpenAI-compatible Guard endpoints；节点 token 以密文保存。`risk_control_enabled` 是上层总开关。
- 默认 `enabled=false`, 有效模式为 off / async audit / blocking。配置加载失败只在最近一次可解码的存储意图明确要求 blocking 且 `risk_control_enabled=true` 时 fail-closed；默认关闭或 async intent 不得因 untrusted config 被提升为 blocking。async 原文扫描载荷写 Redis key `sub2api:prompt_audit:payload:<job_id>`, TTL 最长 30 分钟, 完成或非重试失败后主动删除。
- 默认 worker 数 4、queue capacity 32768、节点 timeout 3000 ms、input limit 4000 rune。更新配置时必须带 `expected_config_version`, 多实例通过 PostgreSQL advisory lock 和 Redis version 通知刷新快照。
- 管理端读取 config 必须来自成功加载的 snapshot；持久配置激活失败且没有可信 snapshot 时返回 `prompt_audit_config_unavailable`, 不返回看似可用的默认关闭配置。setting 真正缺失时仍会成功建立 version 1 默认 snapshot；reload 失败保留最后一次可信 snapshot。

`token_refresh` 的运行时有效值会对非正数回退默认值、对超过上限的正数封顶:

| 配置 | 默认值 | 运行时上限 | 含义与风险 |
| --- | ---: | ---: | --- |
| `candidate_page_size` | 200 | 1000 | 游标页越大, 单页内存和单周期待处理量越高。 |
| `provider_concurrency` | 4 | 32 | 每 provider 并发 attempt; 过高会放大上游和代理压力。 |
| `provider_qps` | 2 | 100 | 每进程、每 provider QPS; 后台与 admin reconcile 共用 gate。 |
| `provider_failure_threshold` | 3 | 100 | 当前周期连续临时失败熔断阈值; 过高会延迟 provider 隔离。 |
| `attempt_timeout_seconds` | 15 | 300 | 单次刷新 attempt; 还会被分布式刷新锁 lease 的安全余量进一步收紧。 |
| `cycle_timeout_seconds` | 240 | 3600 | 单个后台周期总时限; 到期后保留未完整页游标供后续恢复。 |

候选账号按 ID 游标分页, 各 provider 独立处理和熔断; 一个 provider 失败不阻断其他 provider。调整并发/QPS/超时时要同时评估上游限流、代理容量、周期能否扫完整页和多实例总压力。

修改配置要同步代码默认值, 示例配置, 校验逻辑和文档。

## 部署入口

- 2026-12-04，118 的 `/opt/sub2api` 从 main `2dca63e95`（0.2.26）快进部署至 `a75736f04`（0.2.27 与多站点组织用量汇总）。先拉取并构建到 `backend/bin/server.next`，确认后再改名替换并只重启 sub2api（约 6 秒恢复），旧程序留在 `backend/bin/server.prev`。migration 266 自动执行；内外网健康检查、线上资源与构建产物一致、运行中二进制与磁盘一致、PostgreSQL/Redis/Nginx PID 未变、启动日志无报错。

- 2026-10-26，118 的 `/opt/sub2api` 已从 main `777960134` 快进部署至 `25bedc620`，包含子管理员账号操作员与额度展示增量。前后端构建、内外网健康检查、Token Analysis/账号/额度页面资源一致性通过；仅重启 sub2api，Redis/PostgreSQL/Nginx 的 PID 与启动时间未变，无手工 SQL 或生产业务写操作。本轮无新增 migration；原记录已移出仓库（最后存在于 `26f6363af`）。

- 2026-10-25，118 的 `/opt/sub2api` 已按 main `777960134` 完成 Token Analysis 关联修复源码部署。前后端构建、内外网健康及新版资源校验通过；只重启 sub2api，其他服务 PID 未变，迁移由应用启动处理，未手工 SQL 或历史重索引。部署结论见 `docs/features/token-analysis-usage-link-design-cn.md`；此记录不替代生产样本恢复验收。

- Dockerfile: 根目录 `Dockerfile`, `deploy/Dockerfile`。
- Compose: `deploy/docker-compose.yml`, `deploy/docker-compose.local.yml`, `deploy/docker-compose.dev.yml`, `deploy/docker-compose.standalone.yml`。
- 上述生产与开发 Compose 的 `sub2api` 服务都必须设置 `security_opt: no-new-privileges:true`; `deploy/tests/docker-compose-security-test.sh` 由 backend CI shell job 校验, 新增 Compose 变体时要同步覆盖。
- `deploy/Dockerfile` 的运行阶段必须把 builder 中的 `backend/resources` 复制到 `/app/resources` 并归属 `sub2api`, 保证容器运行时具有内置模型价格和上下文窗口 fallback 数据；release Dockerfile / GoReleaser 配置也必须保留等价资源打包, `deploy/tests/docker-runtime-resources-test.sh` 提供部署检查。
- systemd: `deploy/sub2api.service`, `deploy/sub2api-datamanagementd.service`。
- 安装脚本: `deploy/install.sh`, `deploy/docker-deploy.sh`, `deploy/install-datamanagementd.sh`。
- Caddy 示例: `deploy/Caddyfile`; 只负责 TLS/反向代理, 不负责静态资源 immutable 分类, 该规则由 embedded backend 按 filename fingerprint 判定。
- Edge 基线见 `deploy/EDGE_SECURITY.md`; bundled Caddyfile 以直连 Caddy 为前提, CDN 前置时必须改用精确 trusted proxy CIDR 与 `{client_ip}`。Dockerfile 使用宿主架构 Go 交叉编译目标镜像, Apple Silicon 构建 amd64 不再依赖 QEMU 执行 Go；三份 `deploy/docker-compose*.yml` 的 Redis command 已改为 exec 数组，直接传递持久化参数与 `REDIS_PASSWORD`，不再依赖 shell 续行。

## OpenAI 请求时区改写上线与回退

- 2026-09-30 二轮复核门禁：CAS/回读失败失效修复已通过专项；仍需修复三次 CAS 冲突耗尽后返回旧开启结果的降级分支，才放行开启灰度。默认全关部署属于条件 GO，发布仍须处理既有 CI 门禁；详见 backend 页。

- 部署后默认不改写任何请求：全局 `enable_openai_request_timezone_rewrite` 与账号 `extra.openai_request_timezone_rewrite_enabled` 均缺省关闭，无需数据迁移。
- 验证顺序：先只在生产专用 OpenAI 账号编辑弹窗开启账号开关（可选目标时区，默认 `America/Los_Angeles`），再在 系统设置 → 网关 打开全局开关；其它账号保持关闭即不受影响。
- 紧急关闭：关闭全局开关并保存（`PUT /api/v1/admin/settings` `{"enable_openai_request_timezone_rewrite": false}`）。保存所在实例立即生效，其它实例最迟 60 秒；已有 WS 连接在下一个 `response.create` 起按同一时限停止改写，不需要重启或断连。
- 灰度隔离：开启账号开关的专用账号应放在只有验收 API Key 使用的独立分组，否则同组调度到它的正式流量也会被改写；若该账号有 Spark 影子，影子跟随母账号生效，需确认影子不在共享分组。
- 观察：`config.yaml` 的 `log.level` 会被数据库运行时日志配置覆盖；临时排查用 `PUT /api/v1/admin/ops/runtime/logging`（`level: debug`，热生效，全局生效，结束后改回 `info`），看 `openai request timezone normalization` 的 `reason`（`account_disabled`/`global_disabled`/`settings_unavailable`/`replaced` 等）、`request_id`、计数；日志不含客户端时区值或正文。
- 本地整栈演练（嵌入式 PG + 本地 Redis + 假 OpenAI 上游，不调用真实模型）脚本在 `E:/tmp/e2e-tz`（`tz_rehearsal.py`、`tz_rehearsal_chat.py`），非仓库文件。假上游需对 Responses 能力探测返回 `function_call`，否则 API Key 账号会被标记为不支持 Responses 而改走 Chat Completions。

## 常见维护陷阱

- `frontend/package.json` 改依赖后必须更新并提交 `frontend/pnpm-lock.yaml`。
- Ent schema 改动必须生成 Ent 和 Wire。
- 已应用 migration 不可修改, 只能新增 migration。
- 高风险接口新增写操作时要考虑 `Idempotency-Key`。
- 修改网关 body/stream 逻辑要验证流式和非流式两类请求。
- 更改 OpenAI WS 或调度配置要检查 fallback, sticky session 和连接池策略。
- 修改 Wire provider 或后台服务启动/清理逻辑后运行 `cd backend && go generate ./cmd/server` 与 `go test ./cmd/server -run Wire`。

## 自助日重置专项验证（2026-09-23）

- 后端在 `backend/` 按本页 Go 缓存入口运行 `go test -tags=unit -p 1 -count=1 ./internal/service ./internal/handler ./internal/server/middleware ./internal/server/routes -run 'SubscriptionSelfReset|AdminPermission|CanAccessAdmin|SubAdmin|AdminAuth|BackendModeUserGuard|SubscriptionBulkActionRoutes'`。
- 隔离 PostgreSQL 设置 `SUB2API_POSTGRES_ONLY_INTEGRATION_DSN` 后执行 `go test -tags=integration -p 1 -count=1 ./internal/repository -run SubscriptionSelfReset`。覆盖并发、单连接池、回滚、DATE、组织一致性及两个服务实例缓存回读；缓存测试用 miniredis TCP/PubSub，不代表生产 Redis 集群故障验证。勿对业务库运行迁移测试。既没有 Docker 也没有设置该 DSN 时，`TestMain` 会打印 `docker is not available; skipping integration tests` 并返回 `ok`，必须加 `-v` 确认三个用例 `--- PASS`。main 上 CI 的单测步骤当前失败，集成步骤不会执行，CI 不能替代这一步。上线后的 SQL 验证步骤见交付记录「上线与 PostgreSQL 验证」。
- 前端 `pnpm --dir frontend exec vitest run src/views/user/__tests__/SubscriptionsView.selfReset.spec.ts src/composables/__tests__/useSubscriptionSelfReset.spec.ts src/components/admin/subscription/__tests__/SubscriptionSelfResetPolicyDialog.spec.ts`，并运行既有管理订阅用例、locale 完整性、typecheck 与 ESLint。
- 发布须随正常启动应用追加 migration 241；本轮只迁移临时测试库，未更新运行中的业务服务。交付边界见 `docs/features/subscription-self-daily-reset-design-cn.md` §14–§15（交付记录已并入）。实现审核见 `docs/features/subscription-self-daily-reset-design-cn.md` §16（审核已并入）。

## 上游历史分支合并注意事项

- `upstream/revert-114-feature/atomic-scheduling` 是 Wei-Shaw/sub2api 在 2026-01-01 创建的旧分支, 单提交 `30326cf2671a` 用于撤销早期 `#114` 负载感知账号调度优化。
- 当前分支历史已包含后续主线的同内容 revert `c5c12d4c8`, 也包含后续 reapply `7568dc850`; 当前 `GatewaySchedulingConfig`, `SelectAccountWithLoadAwareness`, `ConcurrencyService.GetAccountsLoadBatch`, scheduler snapshot/outbox 与 wait plan 代码是后续演进后的稳定实现。
- 以后若再次合并该元旦分支或等价历史分支, 冲突处理不应整块接受该旧 revert 的删除侧, 否则会回退当前网关调度、OpenAI/Gemini/Grok 路由选择和并发缓存能力。应先核对 `git log --grep "Reapply.*负载感知"` 与当前调用点, 再决定是否只补齐 merge 拓扑。

## 知识图谱工具

- `tools\check-understand-status.cmd`
- `tools\start-understand-dashboard.cmd`
- `tools\refresh-understand-wiki.cmd`
- 代码图谱重建: `/understand`（范围见 `.understand-anything/.understandignore`）
- Wiki 图谱重建: `/understand-knowledge llm-wiki` 或 refresh `.cmd`
- 入口说明: 使用 `.cmd`（内置 `-ExecutionPolicy Bypass`），避免 RemoteSigned 下 `powershell -File` 被拒

## OpenAI 首字耗时排查

- 对比 `usage_logs.first_token_ms` 时先对齐实际账号、`upstream_model`、推理强度、`service_tier`、请求类型与上下文大小；账号相同不表示分组 Fast 策略相同。上下文按本项目字段 `input_tokens + cache_read_tokens` 观察，缓存命中高不代表长上下文无推理开销。
- 原生 HTTP Responses 的计时起点在 `OpenAIGatewayService.Forward` 内，终点由 `openai_gateway_response_handling.go` 按 `openai_ttft_mode` 判定事件，首输出 staging 路径在事件提交/flush 附近记录。包含本次转发准备与上游等待，可能受下游写出等待影响；不是客户端 RTT 或实际渲染耗时，不能仅凭该字段判断 VPN，也不能全部归为模型计算。
- 2026-10-27 只读排查实例：同一上游账号、同模型同推理强度下，强制 Fast（`service_tier=priority`）且平均上下文约 6 万 Token 的用户首字中位约 3.8 秒，未指定档位且平均上下文约 28 万 Token 的用户约 13.4 秒；后者当天随会话上下文从 6 万涨到 53 万，小时首字中位从约 7 秒升到约 27 秒。结论只能说明档位与长上下文是优先排查项，不能量化各自贡献，也不能排除客户端网络。排查顺序：先压缩/新开会话看上下文下降后的延迟，再在同模型、同档位、相近上下文与时段下对照，最后固定这些条件比较 VPN 开关。原报告已移出仓库（最后存在于 `26f6363af`）。
- 调整分组强制 Fast 前需同时核对收费配置（`free_openai_fast` 是收费配置，不是速度档位），用户侧网络归因需要固定模型/档位/上下文的客户端对照。

## 相关页面

- [[README]]
- [[backend]]
- [[frontend]]
- [[ops]]
- [[data-and-domain]]
- [[security-and-reliability]]
- [[ai-workflow]]
