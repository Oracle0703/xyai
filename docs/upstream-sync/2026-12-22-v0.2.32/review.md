# v0.2.32 合并审核

## 边界

| 项目 | 核对结果 |
| --- | --- |
| 分支 | `feature/hy/10252_merge_sub2api_232`，2026-12-22 从干净的本地 main 创建 |
| 第一父 | `00df3ef582b9f89d49ea79adbae68330f9e98681`，与 fetch 后的跟踪分支 github/main 一致 |
| 第二父 | Wei-Shaw/sub2api main、v0.2.32 标签和 MERGE_HEAD 均为 `998890b2d8841464191cea06a297b27d39adb2f6`，VERSION 为 0.2.32 |
| 共同祖先 | `eb78a3370021d777dba47b3c5774e8165c49eea3`，上游增量 33 个提交，105 个文件 |
| 合并提交 | `6294da4fe`，2026-12-23 审核后提交，含下文 Prompt Risk 修正 |
| 同分支合入 | 本地分支 `feature/hy/10251_astra_effort_level`（`27d817532`，基于同一第一父），合并提交 `09edac078`，见[合入 10251](#合入-10251) |
| 状态 | 只在本地提交，未推送、未部署 |

## [上游发布说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.32) 与上线关注项

- 兜底计费有不兼容变化。每百万 token 美元价，Kimi K2.7 Code 输入/输出从 0.56/2.24 调至 0.95/4，K3 新增 5 分钟/1 小时缓存写入费 3/6，K2.6 缓存读取调至 0.16，GLM-4.6V-Flash 免费。应按实际命中的价卡评估账单影响。
- 另有几个型号变化更大。涨价或首次计价（输入/输出）：`kimi-for-coding-highspeed` 从 0.95/4 调至 1.90/8，`kimi-k2.7-code-highspeed` 从 0.56/2.24 调至 1.90/8，`minimax-m4-highspeed` 从无兜底价变为 1.60/6.20。`kimi-k2.7-code` 缓存读取从 0.14 调至 0.19。降价：GLM-4.6V 从 0.60/2.20 调至 0.30/0.90，GLM-4.6V-FlashX 从 0.60/2.20 调至 0.04/0.40，GLM-4.5V 输出从 2.20 调至 1.80。内置价目表没有这些型号，未配置远程价目表或渠道自定义价时按兜底价收费。
- Claude Opus/Sonnet 5.6 支持 1M、adaptive thinking、effort 和 Bedrock global，Opus Fast 为 2 倍。补齐 Kimi、智谱、MiniMax 模型与价格。自定义白名单需核对 api.minimax.cn。
- Composite 无可用账号的 503 可按平台和关键词改写。沿用上游的 Codex 工具清理、MiniMax 图片输入、Antigravity Free 路由、上游模型记录、账号测试终态检查、分页下界和会话刷新处理。无数据库迁移，未另修上游问题。

## 冲突与本地能力

唯一文本冲突在 `backend/internal/service/openai_gateway_passthrough.go`。本地压缩换模重试要从 Astra 快照重算 effort，上游要在每次发送前写入实际模型并重启响应模型观察，两者都保留。首次编译发现同文件的提前赋值引用上游已后移的变量。去后缀时只更新请求体和 policyModel，循环内统一记录最终模型。

在补文档前对 Git 树 `a99f647419b06c04f29638e523fe5393ffc7828b` 逐路径核验。82 个仅上游路径与目标一致，928 个仅本地路径与第一父一致，31 份 docs/features 零变动。对 23 个共同修改路径从两侧分别比较零上下文增删行及重复次数，只有上述赋值需要适配。

| 双方修改范围 | 裁决 |
| --- | --- |
| 配置、配置测试、部署示例、domain 常量、apicompat 类型 | 合入国内站域名、Bedrock 映射与图片 URL 兼容，保留本地归档、拦截与兼容字段 |
| Gemini、OpenAI、管理用量 handler | 接入组合分组错误规则与分页下界，保留本地请求检查和权限裁剪 |
| Codex transform、OpenAI forward、透传、请求体、用量及 OAuth 测试 | 采用上游工具清理和模型观察，保留 Astra、Token Analysis、请求时区、缓存与用量逻辑。保留双方测试 |
| 前端包及锁文件、中英文设置、auth 与测试、类型、UsageView 与测试 | 合入 parse5 约束、规则提示、会话序号和总数下界，保留本地角色、管理用量与筛选逻辑 |

2026-12-23 复核修正一处无文本冲突的行为冲突。上游开始在网关内拒绝 Claude 5.6 的 temperature，而本地 Prompt Risk 语义复核固定发送 `temperature: 0`。复核模型经本网关使用 5.6（含映射别名）时每次返回 400，按失败放行规则把应拦截的请求放行。现在收到提到 temperature 的 400 时去掉该字段重试一次，其他错误仍不重试。既有的 Sonnet 5.5 同类失败一并解决。judge 默认关闭，默认配置不受影响。

其余本地功能包括组织与部门授权、跨站汇总、子管理员、Prompt Risk、Prompt Metrics、图片生成、GPT 额度与降智测试、订阅重置、并发预设和 Redis 版本要求。文件核验与自动测试不能替代生产验收。

## 合入 10251

[GPT-6.3 Astra 全局档位与分组档位](../../features/openai-astra-reasoning-effort-design-cn.md)与 v0.2.32 放在同一分支审核和发布。合并无文本冲突。

- **范围。** 计入 10251 后，上游改动 105 个文件，本地改动 959 个，共同修改 24 个。比上文 23 个多出 `backend/internal/service/openai_codex_models_service.go`：上游补齐模型目录，10251 在计算 ETag 前改写默认档位，两者都在。10251 自身 45 个文件与上游重叠 4 个，另外 3 个是 `openai_gateway_forward.go` 和中英文 `settings.ts`。
- **无相互覆盖。** 逐行比较双方的增删行及重复次数，上游 105 个文件和 10251 的 45 个文件的改动全部保留。上文“31 份 docs/features 零变动”只针对 v0.2.32，10251 改了其中 2 份。
- **审核后的三处修正。** 保存全局档位后若回读失败，本实例立即使用新档位，不再沿用旧值。不限制的分组只用后缀选档（如 `gpt-6.3-astra-max`）时，把所选档位明确发给上游，并受分组上限和拒绝规则约束，此前按 max 计费却没有发出档位。“使用密钥”弹窗不再把目录默认档位写进 Codex 配置，否则复制过配置的用户不再跟随后续调整。
- **上线前必做。** 先在 118、124 各执行[上线与调档前检查](../../features/openai-astra-reasoning-effort-design-cn.md#上线与调档前检查)的第一条查询。没选过档位的 Codex 用户会从 low 升到 medium，用量随之上升，建议先上一个站点观察一天。

## 验证

下表是 v0.2.32 单独合并时的结果，合入 10251 并修正后的复验见表后。以下 Go 数字含子测试，不同套件有重叠。使用 Go 1.27.5，三套均执行 go test -p 1 -count=1 ./... 并分别指定标签。

| 检查 | 结果 |
| --- | --- |
| 默认 | 19721 通过，14 跳过。首次完整运行时大行 SSE 归档等待超时，原包 368 项及第二次全量通过 |
| unit | 35695 通过，41 跳过。Astra 与透传模型专项另跑 273 项通过，含压缩重试、WS 跨轮开关、分组限制和实际发包。Python 回退测试 9 项通过 |
| integration | 18824 通过，18 跳过。无 Docker，标准仓储整包跳过，不计为实际覆盖 |
| 隔离数据库 | PostgreSQL 18.3 与 Redis 8.10.2。仓库外 overlay 注入连接，仓储 1976 通过、8 跳过。图片终态改用 TCP 替代 Unix socket 启动并保留断言，另跑 8 项通过。安全审计 259、权限 271 项通过。性能、执行计划、组织环境和并发缓存子项仍有跳过 |
| 前端 | pnpm 冻结安装、typecheck、lint:check、i18n 和生产构建通过。首轮 3 个 GroupsView 用例超时，AccountsView.selectAllResults 有未处理异步错误。分组 3 文件 17 项复跑通过，限制 2 至 6 个 worker 后全量 466 文件 4032 项通过，未改超时和断言 |
| 生成与构建 | unit vet、go build ./...、embed 构建通过。隔离启动 /health、首页及主 JS 均 200，Redis PONG，临时服务已停。仓库外候选代码两轮 Ent、Wire 生成，第二轮无漂移，与暂存树仅临时 go.sum 不同 |
| 静态检查 | golangci-lint 2.14.0 相对第一父增量 0。Windows 全量仍报 7 项 unused，均在未改动的 internal/server/graceful/protocol.go。go mod tidy -diff 仍提示 testcontainers-go v0.40.0 从间接依赖移为直接依赖，保留原文件 |

2026-12-23 合入 10251 并完成上述修正后复验，全部退出 0：

| 检查 | 结果 |
| --- | --- |
| Go | 默认 19728 通过、14 跳过，unit 35784 通过、41 跳过，integration 18831 通过、18 跳过。仍无 Docker，仓储整包未覆盖，隔离数据库未重跑 |
| Astra 验收命令 | 62 个顶层测试通过，无跳过。Python 回退测试 9 项通过 |
| 前端 | typecheck、lint:check 通过，466 文件 4034 项通过。未重跑生产构建 |
| 静态检查 | unit 与 integration 的 go vet 通过，golangci-lint 相对第一父增量 0 |

同日其他轮次遇到两处偶发失败，在合并前的 main 上同样能复现：默认标签下的 `..._TurnRetryForcesFreshConn`（WebSocket 关闭超时）和 `AccountsView.selectAllResults.spec.ts` 的未处理异步错误。

未接入真实厂商或生产环境。建议先审核合并和价格变化，发布另行确认。

## 遗留的上游问题

非透传 HTTP 的压缩换模重试没有逐次重置响应模型观察器（`openai_gateway_forward.go` 的 `Forward` 只在入口调用一次 `beginUpstreamResponseModelObservation`）。首次流内失败已带旧模型时，换模成功后仍记为 `UpstreamResponseModelConflict`，按响应模型计费的渠道会退回基线价。纯上游 998890b2d 可复现，透传路径无此问题。本地不改，等上游修复。
