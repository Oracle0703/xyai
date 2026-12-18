# v0.2.30 上游同步审核

## 1. 范围

从本地 main 与 github/main 一致的 `cec8f2290acd93cd11a6f1ed10bedbb46ac9f3c1` 新建 `feature/hy/10249_merge_sub2api_230`。共同祖先 `b0d97176144fddc6e860a011bb43e10397650165`。核对 [发版说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.30)，抓取时 upstream/main、v0.2.30 和 MERGE_HEAD 均为 `bbdd6de93857a7c3c1a678488f9a963ba4406896`。使用 `--no-ff --no-commit`，2026-12-18 以合并提交 `6772aa17ea3e2467b55c4d5ef23a158f6836c912` 纳入本地 main。

## 2. 冲突与处理

路径相对 backend/internal。共 5 个文本冲突。

| 文件 | 处理与依据 |
| --- | --- |
| server/routes/gateway.go | 保留根路径 Responses 子路由在本地拦截器前的保护，接入上游 files 上传及删除，核对 /v1 与根路径 |
| service/openai_gateway_forward.go | 先保留 Astra 目标模型规范化，再使用上游缓存前缀判定，避免重复注入默认提示 |
| service/openai_gateway_request_body.go | 更新项扫描统一使用上游返回位置与档位的函数。请求记录可以取原始值，策略与转发用量取最后可识别值 |
| service/openai_reasoning_effort_policy.go | 保留本地统一字段处理、Grok 与 Astra 策略，活动更新调用上游筛选器，历史项不重写 |
| service/openai_gateway_usage.go | 本地图片缺价和零费用模式与上游视频多轮计费互不替代，保留两组函数 |

另有 5 份测试适配。openai_astra_http_effort_test.go 与 openai_astra_ws_effort_test.go 使用新签名。热关闭后的 HTTP 桥接回放保留上一轮 low 更新，顶层与请求记录仍为 high，实际用量按上游规则取 low。openai_oauth_passthrough_test.go 的三个 Astra 缓存场景按本地规则要求 high 转 medium，仍逐项检查前缀位置、消息和其他模型。

handler/gateway_compat_effort_policy_test.go 与 service/openai_gateway_responses_chat_fallback_test.go 分别验证开关两态。关闭时保留上游固定值、活动更新和分组上限预期。开启时核对本地 Astra 取最后可识别更新、保留 low、其余限制到 medium 的实际发包与用量。仅调整测试接入和预期，未改上游业务逻辑来消除失败。

## 3. 本地能力

相对 Git 自动合并树，手工代码改动限上述五处与五个测试文件。docs/features 无删除，仅同步 [Astra 功能文档](../../features/openai-astra-reasoning-effort-design-cn.md) 的用量口径、代码地图和合并验收命令。核对本地请求拦截、Token 分析、图片计费、Astra 热开关与跨轮回放。部门权限、组织用量、并发方案、请求归档和本地前端通过现有套件覆盖，未做线上验收。

## 4. 采用的上游行为

保留视频读取、模型目录与缓存、Composite 导入、WebSocket 工具 ID、流异常及限流处理和支付页标题等上游变更。无新增数据库迁移。视频开关默认关闭，如启用需按 Authorization 保持实例亲和。视频走上游独立入口，早于普通 Responses 的本地 Astra 和 Token 分析预处理，本轮未向新路径扩展本地策略，已确认接受。

`gateway.non_stream_client_disconnect_timeout` 默认 1800 秒并随本轮生效。GatewayHandler 的非流式请求在客户端断开后继续等上游并计费，期间占用用户和账号并发名额。沿用上游默认值，设为 0 可关闭，运行说明见 [ops](../../../llm-wiki/wiki/ops.md#非流式请求断开后续跑)，运维手册 5.4、6.5 和 20.8 已补该项。

转发用量的实际推理强度改为优先取最后一条可识别的 `configuration_update`。Astra 规则启用时与顶层一致，关闭时可与顶层不同，已写入 Astra 功能文档。

## 5. 验证

Go 1.27.5 在 backend 运行 `go test -p 1 -count=1 -json -timeout 60m ./...` 及 unit、integration 标签变体。按顶层用例分别统计，套件有重叠。

| 套件 | 通过 | 跳过 | 失败 |
| --- | ---: | ---: | ---: |
| 默认 | 8707 | 14 | 0 |
| unit | 15062 | 41 | 0 |
| integration | 8181 | 18 | 0 |
| 独立仓储 | 906 | 6 | 0 |
| 安全审计包补跑 | 125 | 0 | 0 |
| Vitest（460 文件） | 3983 | 0 | 0 |

Astra、GPT-6.3、缓存专项 45 项通过，Python 发布回退 9 项通过。前端冻结安装、lint:check、typecheck、i18n、生产构建通过，Go embed 构建通过。前端有 Browserslist 数据旧和分块体积警告。

## 6. 遗留问题与验证边界

- Windows 备份测试最初找不到 sh，测试进程追加本机 Git usr/bin 后通过。隔离 PostgreSQL 14 首次因上海时区与断言 UTC 不一致失败，切换 UTC 空库重跑通过。Retry-After 和数据库计时断言曾波动，分别精确复跑 3 次通过，后续默认全量通过。未改产品代码或放宽计时断言。
- Docker 不可用，标准 integration 跳过仓储整包。另用仓库外 Go overlay 仅向测试环境注入独立 PostgreSQL DSN 与 Redis 8.12.2 客户端。仓储跳过部门性能、组织环境、执行计划及生产规模基准等 6 项，另有并发缓存子项跳过。安全审计独立空库补跑覆盖其 9 个环境跳过项。
- 标准套件仍有依赖 Docker 的限流、外部厂商、平台样本和插件等跳过项。无线上部署或真实厂商验证。未主动修复上游缺陷。
