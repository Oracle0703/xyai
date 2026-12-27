# v0.2.33 合并审核

从本地 main（与抓取时的 github/main 一致）`0c20ef5a3edf3d92e2db665f2db0abd9995f04a8` 新建 `feature/hy/10254_merge_sub2api_233`。合入 [Wei-Shaw/sub2api main](https://github.com/Wei-Shaw/sub2api/commit/efc24fdc0bc22376cb0c5652960c4637269155b9) 的 `efc24fdc0bc22376cb0c5652960c4637269155b9`。v0.2.33 的附注标签解引用到同一提交。合并提交为 `850f3e1fdb4f90492bad110d9dbc3523ce878f05`，已包含下文的复核修正。

## 发布前关注

依据[上游发版说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.33)及合并代码，优先检查以下变化。

| 范围 | 对现网的影响 |
| --- | --- |
| 风控 | 非生图 OpenAI 安全拒绝包括模型 refusal 默认计入自动封号。如需维持仅留证须评估“上游安全拒绝不计入封号次数”对其他平台的共同影响。图片拒绝仍仅留证。 |
| 独立搜索 | /alpha/search 每用户默认 3 并发，默认等待 15 秒，超限 429。gateway.alpha_search.max_concurrent_per_user 设 0 关闭。 |
| Antigravity | 流式请求体默认 gzip，系统和架构随部署主机变化。核对网络出口与上游平台兼容性。 |
| 计费与迁移 | Gemini 3+ 原生文本在 Gemini 分组设置正数搜索单价后会叠加查询费。离线模型价格与 alias_of 解析有变化。254_allow_8k_image_usage.sql 与本地 254_token_analysis_classification_indexes_notx.sql 由 migrations_runner.go 按文件名分别执行。 |
| Composite 档位映射 | 映射改按客户端请求的公开模型名匹配，不再按路由改写后的名字。写了路由目标名的限档会静默失效，例如 `team-astra` 路由到 `gpt-6.3-astra`、映射写在后者上时，max 不再降档。上线前检查 118、124 中 Composite 分组限定了模型的映射，改写为公开名。 |
| 认证与协议 | 重置密码允许按白名单选取前端网址。受限 Key 增加 claude.resets.read。Chat 转 Claude 增加签名思考块，首字前切号、流中错误帧和额度耗尽处理变更均沿用上游。 |

## 11 个冲突文件

下表 Go 路径相对 backend/internal，Vue 路径相对 frontend/src。

| 文件 | 合并取舍 |
| --- | --- |
| config/config.go | 归档和拦截默认值与独立搜索并发配置分属不同键，均保留。 |
| handler/composite_platform.go | 合并原始档位、协议偏好和待定 Persistent 标记。保留本地 Grok 自动档上下文，通用映射和自动档都按客户端模型匹配。 |
| handler/gateway_compat_effort_policy_test.go | 测试助手同时支持账号模型映射和分组档位映射。关闭本地规则验证原版 Persistent 和别名，开启时另验真实出站与用量。 |
| repository/content_moderation_repo.go | 同时排除图片拒绝与本地 prompt_risk_*。保留上游 hash_block 和 image_safety 相邻条件，满足原有 SQL 测试。 |
| service/openai_account_scheduler.go | 本地档位拒绝与上游音频输入校验失败都不归责于账号。 |
| service/openai_gateway_messages.go | 上游诊断先采集原始值，Astra 每次尝试只决策一次。重试使用该次决策后、国产平台改写前的请求。 |
| service/openai_reasoning_effort_policy.go | 通用映射、上限及 Persistent 处理采用上游。保留 Astra 的原始分组规则，避免清除已执行映射时丢失“不限制”。同步调整 openai_gateway_astra_effort.go 的内部函数参数。 |
| service/openai_ws_forwarder_ingress.go | 按有效上游模型解析请求档位，保留本地逐轮开关、模型继承、语言及档位处理。 |
| service/openai_ws_v2_passthrough_adapter.go | 首帧和后续帧都保留请求与实际模型，后续帧通过策略后更新用量，避免覆盖本地原始档位。 |
| components/admin/account/ReAuthAccountModal.vue | Google 重授权与本地能力重叠，采用上游完整文件，保留模型映射并清空旧身份残值。 |
| views/admin/RiskControlView.vue | 上游按模式区分留证和计次，保留本地 Prompt Risk 观察和阻断样式。 |

docs/features 只更新了复核涉及的 Astra 和子管理员两份。除上述交叉点外保留本地 Token Analysis、归档与拦截、部门权限和组织报表、图片工具、并发方案、代理出口一致性等实现。未独立修复上游缺陷，未访问生产服务或调用真实模型。

## 验证

除文本冲突外，上游 Antigravity 请求改用 gzip，本地独有的 `backend/internal/service/antigravity_client_identity_test.go` 仍把压缩字节作为 JSON 读取。首轮在身份断言失败。与上游同类测试一致，改用 readUpstreamRequestBody 解压，保留全部身份和任务文本断言，专项复跑通过。未改线上压缩逻辑。

| 检查 | 结果与边界 |
| --- | --- |
| 前端 | pnpm install --frozen-lockfile、typecheck、lint:check、test:run、build 均通过。469 文件、4067 项，构建包含 i18n 检查。 |
| Astra | 专项 64 个顶层用例通过（含 Persistent 和别名），Python 回退测试 9 项通过。首轮发现普通映射清空后丢失本地“不限制”规则，已在冲突处保留原始策略。开启本地规则时原始请求可记 disabled 或 persistent，实际发包按本地档位；关闭时走上游 Persistent 语义。 |
| 隔离数据库 | 无 Docker。仓库外 Go overlay 对新建的 PostgreSQL 18.3、Redis 8.10.2 注入连接，图片终态测试改用回环 TCP 代替 Unix socket。仓储首次出现 SQL 条件顺序匹配失败，调整后新库重跑 1987 项通过、7 项跳过。跳过范围为并发缓存批量加载、部门性能、组织环境与生产规模基准及执行计划。安全审计 259 项、管理权限 283 项通过。数量含子测试。 |
| 生成与构建 | 在仓库外对候选后端两轮 go generate ./ent 和 ./cmd/server，第二轮零漂移，与暂存版本仅临时 go.sum 不同。最后的 gzip 适配仅改本地测试。go build ./... 和前端构建后的 embed 均通过。隔离启动 /health、首页、主页脚本均 200，Redis PONG，临时实例已停止。 |
| 静态检查 | Go 1.27.5 的 unit、integration vet 均通过。golangci-lint 2.14.0 相对第一父 0 issues。Windows 全量仍有 7 个 unused，均位于未改动的 backend/internal/server/graceful/protocol.go，本轮不处理。 |
| Go 全量 | backend 下 go test -p 1 -count=1 ./...，默认、-tags=unit、-tags=integration 最终均退出 0，分别有 59、65、59 个包报告 ok。unit 最终全量复跑设置 -timeout 60m。无 Docker 时 integration_harness_test.go 跳过仓储包并返回 0，实际覆盖见隔离补测行。 |
| Git | 无未解决索引条目，暂存差异检查通过。上游原有 docs/admin-api-keys.md 随同步更新，未恢复旧文档目录。 |

本次验证未覆盖真实业务流量、生产迁移或真实模型调用。既往已登记的上游问题未专项复现，不据此判定已消失。

## 独立复核

2026-12-27 复核。上文“验证”是复核修正前的结果，修正后的复验见本节末尾。249 个仅上游改动的文件与上游逐字节一致，71 个自动合并的共同文件逐行保留双方改动。以同一输入对比第一父、合并结果和纯上游，发现并修正四处问题，均补了回归用例，用例在修正前的源码上失败。

| 问题 | 修正前后 |
| --- | --- |
| 子管理员查看 Claude 用量会撤销账号限流。上游新增的恢复动作没有接上本地的子管理员限制 | `account_usage_service.go` 对子管理员跳过恢复，完整管理员仍按上游恢复。规则见[子管理员设计](../../features/sub-admin-accounts-operator-design-cn.md)第 8 节第 9 条 |
| ClaudeCodeOnly 分组回落到 Composite 后，Responses 和 Chat 的 Astra 仍用原分组的档位、上限和“不限制” | 由本轮新增的 `WithAppliedOpenAIReasoningEffortPolicy` 引入。现在记录入口分组，切组后改读新分组。32 个对照场景修正前有 20 个与第一父不同，修正后全部一致 |
| Composite 别名下，Grok 自动档按改写后的模型匹配映射，明确的 high 按公开名匹配 | 两者都按公开名匹配。HTTP Responses 的自动档本轮起也受分组映射、上限和拒绝规则约束 |
| `openai_request_filtered_hosts` 换主机重试改用调度缓存中的账号，缓存未更新时走旧代理，缓存缺代理时直连 | 重试保留选号时核对过的代理。该配置默认为空，未启用时不受影响 |

WebSocket 三种模式与 Messages 重试的 151 个对比点，合并结果都与第一父或上游之一相同，修正后没有变化。历史 openai_safety 日志是仅留证模式，升级后不会追溯计入封号。

只登记不修改的问题：

- 上游问题：上述分组回落后，业务别名映射到 Astra 的 Persistent 请求仍用原分组上限，新分组上限不生效。第一父会降档，合并结果与纯上游都原样发出 disabled。
- 第一父既有：子管理员查看用量仍会撤销 Fable 的模型级限流。与子管理员设计不符，是否收紧待定。
- 第一父既有：Chat 收到只有拒答文本且没有 usage 的响应时，按空响应切换账号，拒答不会返回给用户。纯上游会正常返回。
- 测试夹具：`TestOpsOutputTPSDistribution` 用纳秒时间戳拼 request_id，Windows 上可能重复而失败，第一父可复现。

复验结果：Go unit 65 个包、默认标签 service、handler、server、cmd 通过，unit 与 integration vet 通过，相对第一父增量 lint 0 issues，Astra 回退测试通过。前端未改动，修正前独立重跑 4067 项、eslint 和类型检查通过。修正前另用新建的 PostgreSQL、Redis 重跑，安全审计 259 项、管理权限 283 项通过，仓储仅上述夹具用例失败。integration 标签全量、代码生成、前端生产构建和启动冒烟未重跑，仅核对了首轮原始日志。
