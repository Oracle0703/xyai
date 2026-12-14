# Sub2API 0.2.29 合并审核

2026-12-14 · `feature/hy/10247_merge_sub2api_229` · 审核通过并合回 main

**合并结论**　保留本地默认推理等级，采用上游按模型处理 §max§ 的规则。Chat 请求混用 Responses 的持久推理对象时仍有兼容性风险，详见第 6 节。该扩展场景不阻塞合并，不应用候选补丁，不额外修复上游问题。

## 1. 范围

| 对照 | 已核验版本 |
| --- | --- |
| 合并提交 | 同步分支 `dfca5c0b3127788e4cb27fc4e9f6b172d1eec686`，合回 main `21a33d86c730d48c706d70042a3fdec1b8f12e99`。两次合并的文件树一致，保留第一父和指定上游的完整历史 |
| 第一父 | 本地 `main` 从 `bc62ade01` 快进两个提交至 `bff53496f9b23f4b16e67f40d154f5abd2e8d901`，与抓取的 `github/main` 一致，已包含用量索引测试夹具更新 |
| 第二父 | [Wei-Shaw/sub2api main](https://github.com/Wei-Shaw/sub2api/commit/b0d97176144fddc6e860a011bb43e10397650165) 的指定提交 `b0d97176144fddc6e860a011bb43e10397650165`，`backend/cmd/server/VERSION` 为 `0.2.29` |
| 共同祖先 | `aa5d53fe81509314f371d53e3b3aa6495ac88b00`（0.2.28） |
| 上游增量 | 23 个提交，88 个路径，+5033 / -268。无 SQL 迁移、Ent schema、Wire 源图、前端依赖清单或锁文件变更 |
| 三方核验 | 共同祖先到第一父有 927 个变更路径，其中 27 个也由上游修改。对比 Git 的 `AUTO_MERGE` 和文档更新前的候选树，手工调整仅限下表 6 个文件，其他 21 个共同修改路径保持 Git 合并结果 |

## 2. 冲突与处理

前 5 个文件存在文本冲突。最后一个文件由 Git 自动合并，需要适配上游移除的接口。除 `go.mod` 外，下表文件均位于 `backend/internal/service/`。

| 文件 | 裁决和复核重点 |
| --- | --- |
| `backend/go.mod` | 采用上游 Go 1.27.5 和全部模块版本。保留本地直接引用的 `x/sys` v0.50.0、`x/text` v0.44.0 为直接依赖。`go.sum` 与第二父完全相同 |
| `admin_account.go` | 创建和复制依次执行上游中转计费规范化与本地时区校验。更新 Extra 时两组规则独立校验，共用上游 `loadAccount`。未放宽影子账号限制 |
| `openai_bulk_account_settings.go` | `any()` 同时识别时区和计费变更。逐账号检查时区继承、账号类型及更新后生效的中转地址，任一项不合法时拒绝整批 |
| `openai_reasoning_effort_policy.go` | 通用等级和历史配置更新使用上游 `evaluateEffort`。本地 `evaluateReasoningEffort` 仍供 Grok 根据客户端模型名处理自动推导的等级 |
| `openai_ws_v2_passthrough_adapter.go` | 首帧和后续 `response.create` 在模型替换后先处理 Grok 自动强度并记录原请求，再执行 GPT-6.3 持久推理校验。与池化 WS 顺序一致，保留本地时区改写 |
| `openai_gateway_chat_completions.go` | 上游删除 `normalizeOpenAIReasoningEffort`，本地缺省注入改用 `normalizeOpenAIReasoningEffortForModel(configEffort, billingModel)`。未开启、非 Chat、非推理模型、已有等级字段或模型后缀时不注入。尚未识别新增的持久推理对象 |

## 3. 保留的本地能力

- 原有 `docs/features/` 30 份文档全部保留。[默认推理等级](../../features/openai-default-reasoning-effort-design-cn.md)同步新函数和模型差异，[Grok 自动推理](../../features/grok-auto-reasoning-effort-design-cn.md)补充既有入口限制。新版本未替换组织、部门、订阅管理、跨站报表、GPT 额度与降智测试、生图页、并发预设等本地模块。
- 复核双方共同修改的 18 个后端、7 个前端文件和中英文 README。管理端保留已有账号的受限导入跳过、时区接口与表单、兼容供应商预设和受限角色边界。README 按上游删除对应赞助内容。
- 网关复核覆盖 Responses / Chat 直转和回退、HTTP 与 WS、Composite 池、请求归档与拦截、Prompt Risk、Token Analysis、兼容缓存计量、历史工具输出压缩及空流兜底。未新增管理路由或放宽授权。Grok 的入口差异见第 6 节。

## 4. 采用的上游行为

- GPT-6.3 Astra 支持模型目录、日期快照、工具调用、采样参数清理和计价。分组策略处理公开 API 的持久推理对象与 Codex 对应取值。`configuration_update` 按每次检查能识别的最后一条处理。别名解析前后可能命中不同项，例外见第 6 节。
- OpenAI API Key 仅在自定义 HTTP(S) 中转地址下可显式选择忽略 `default` 降档。开关默认关闭。启用后仍记录实际回传值，明确的更低档位仍参与降档。创建和编辑表单改地址后重置选择。批量操作由服务端校验各账号的生效地址。
- OpenAI OAuth 母账号可分别选择 5 小时和 7 天自动用卡窗口。已开启的历史账号缺省选中两项。未选窗口仍可触发普通自动暂停。模型冷却同时检查映射键和实际转发模型。
- 重叠的通用推理策略采用上游实现。未引入指定 SHA 之后的提交，未改写上游测试或额外修复上游缺陷。

## 5. 验证

Go 使用 1.27.5，三套全量命令均为 `go test -p 1 -count=1 -json -timeout 60m ./...`，分别使用默认、`-tags=unit` 和 `-tags=integration`。按顶层用例计数，不跨套件累加重复项。临时组合测试通过仓库外 overlay 运行，未加入合并内容。

| 检查 | 实测结果 |
| --- | --- |
| Go 默认 | 57 包，8,604 通过、14 跳过，退出 0 |
| Go unit | 63 包，14,888 通过、41 跳过，退出 0。按包名和测试名核对，独立环境补跑通过 23 个权限相关用例和 9 个安全审计用例 |
| Go integration | 57 包，8,079 通过、18 跳过，退出 0。标准命令未执行仓储整包。另用真实 Redis 补跑 2 项 TTL 和 1 项注册限流测试，全部通过。9 项安全审计跳过已由独立空库覆盖 |
| 构建 | `go build ./...` 和前端构建后的 `go build -tags embed -trimpath -o <输出文件> ./cmd/server` 均通过 |
| 静态检查 | `go vet -tags=unit ./...` 通过。使用 Go 1.27.5 编译 golangci-lint 2.14.0。相对第一父的增量、Windows 全量、`GOOS=linux` 目标全量均为 0 issues |
| 前端 | pnpm 9.15.9 冻结安装、lint:check、typecheck、i18n 3 项和生产构建通过。Vitest 3 个 worker 跑完 457 个文件、3,949 项，零失败和跳过，JSON 与发现清单逐文件相符。仓库外另测 5 个表单组合全过，涵盖受限操作员、预设切换、时区、计费、自动用卡与影子账号 |
| 专项 | service、handler 和 handler/admin 共 44 个顶层用例通过，含子项 230 项。额外 8 个缺省等级场景覆盖 GPT-5.5、GPT-6.3 与日期快照、关闭和显式值，4 个组合场景覆盖时区与计费同时更新、官方地址、非法时区和 OAuth |
| 合并交叉验证 | 复核对象为暂存树 `20de334ae`。第一父、纯上游和候选分别采集 168 个默认等级及显式输入场景、72 个持久推理转发场景、72 个 `OpenAIGatewayHandler.ChatCompletions` 场景。均使用本机模拟 transport，按出站字段、HTTP 状态及转发结果比较，观察结果见第 6 节 |
| WS 与账号 | 三方各跑 20 个场景、50 轮回环 WS。候选 42 轮转发、8 轮按策略拒绝，转发时区正确，Grok 自动强度与映射、计量均保留。账号相关 47 项通过，含新增 19 个创建、复制、影子、混合批次及重新授权场景。另有 8 个 GPT-6.3 转发、缓存、计费、回退和 Token Analysis 组合通过 |
| 生成与模块 | 导出暂存后端，`go generate ./ent` 和 `go generate ./cmd/server` 各两遍。生成代码与暂存树一致，第二轮无变化。首轮仅临时副本 `go.sum` 增加工具校验和。原候选 `go mod tidy -diff` 退出 0 |
| 隔离数据库 | 全新库及回环 Redis，通过临时 Go overlay 提供仓储测试连接。仓储 905 通过、6 跳过，含子项 1,966 通过、7 跳过。跳过项包括压力、执行计划、组织环境、生产规模基准及源码标记跳过的并发缓存子用例。额外 10 个读写场景通过，覆盖时区与中转计费同时更新、地址变化、非法参数拒绝后无部分落库 |
| 安全与权限 | 安全审计按 integration 和 unit 各用独立空库，分别 125 个顶层用例全过。受限密钥和代理相关 105 个顶层用例通过。与标准命令有重叠，不另累加 |
| 服务冒烟 | 嵌入式版本 0.2.29。隔离 PostgreSQL 18.3、Redis 8.10.2 和本地定价文件，`/health` 返回 200 与 `status=ok`，首页 HTML 和入口 JS 返回 200，JS 与本轮 dist 字节一致，Redis 返回 PONG |
| 辅助工具 | 生图 3/3、请求归档 2/2、netprobe 40/40。跨站同步 117 通过、15 跳过。发布矩阵 11/12。部署环境、安全、资源、Caddy 和安装脚本通过。Compose 自动建组与隔离各 16 组配置匹配，Bash 22 份和 PowerShell 6 份语法检查通过 |
| Git 与文档 | 61 条仅上游变更的路径均与指定目标的文件模式和 blob 一致。900 条仅本地变更路径中，文档更新前全部与第一父一致。这 900 条中最终 887 条保持一致，13 条为文档、台账和 Wiki 图谱。图谱 35 个节点、76 条边，无未解析链接。本轮只有这一份审核记录 |

## 6. 遗留问题与验证边界

### Chat 混用 Responses 扩展字段的兼容边界

上游区分 Codex 的 §reasoning.effort="disabled"§ 和公开 Responses 的 §reasoning.experimental.persistent§。通过真实 §/v1/responses§ 处理函数和模拟上游，对照指定提交与合并候选。72 个场景的 HTTP 状态、出站路径、模型、推理字段与采样处理逐项一致，覆盖真实模型名、账号别名、日期快照、分组降档和拒绝、直转及回退。Chat 显式传入 §reasoning_effort="disabled"§ 时也符合上游降档行为。以下复现仅涉及混合输入。

`/v1/chat/completions` 携带 `messages` 和 `reasoning.experimental.persistent` 对象，无显式固定等级。账号将 `client` 映射为 `gpt-6.3-astra`，使用 API Key 直转 Chat，站点默认 `high`，分组超限策略为降至 `medium`。模型为日期快照时结果相同。

| 版本或对照条件 | 实际捕获的出站字段 |
| --- | --- |
| 合并提交 | 同步分支 `dfca5c0b3127788e4cb27fc4e9f6b172d1eec686`，合回 main `21a33d86c730d48c706d70042a3fdec1b8f12e99`。两次合并的文件树一致，保留第一父和指定上游的完整历史 |
| 第一父 | 顶层 `reasoning_effort=high`，保留持久推理对象，当时未识别 GPT-6.3 的新规则 |
| 指定上游 | 移除持久推理对象，仅嵌套 `reasoning.effort=medium` |
| 合并候选 | 移除持久推理对象，顶层 `high` 和嵌套 `medium` 同时存在。转发结果记录 `medium` |
| 候选关闭默认等级，或请求直接使用真实模型名 | 仅嵌套 `medium`，与上游一致 |

`openai_gateway_chat_completions.go` 的 `applyDefaultOpenAIReasoningEffort` 只识别等级字段和模型后缀。别名在入口尚未解析，注入默认等级后，`openai_gateway_chat_completions_raw.go` 调用 `enforceOpenAIGPT63PersistentCeilingFromContext`，后者删除持久推理对象并写入嵌套等级，顶层默认值仍在。若默认配置为 `minimal`，相同的别名请求会在降档前被模型校验拒绝，候选返回 400，两父在模拟上游下均返回 200。未验证供应商收到冲突字段时会选用哪个等级。

**已验证但未采用的方案**　仅在本地缺省注入前额外识别映射后的 GPT-6.3 与持久推理对象，命中时跳过注入。用仓库外 Go overlay 对照，72 个处理函数场景中 22 个发生变化，均与纯上游结果相同，另 50 个保持原样。该改动只针对混合输入，按审核决定不应用。Chat 转 Responses 链在转换中丢失该扩展对象的情况也可在纯上游复现，本轮保留上游转换器。

### 配置兼容性与上游边界

- 本地站点显式配置 `gateway.openai_default_reasoning_effort=max` 时，第一父总是注入 `xhigh`。合并后使用上游按模型的归一化，实测 GPT-5.5 仍为 `xhigh`，GPT-6.2 Astra、GPT-6.3 Astra 日期快照和 o3 变为 `max`。默认配置为空，不触发注入。管理端说明仅对客户端主动请求的等级限档，不能以分组上限推断站点后补等级。
- **纯上游可复现的 WS 历史改写。** 模型别名映射至 GPT-6.3 Astra 日期快照，组上限 `medium`，两条 `configuration_update` 依次为 `high` 和 `disabled`。池化和透传下，第一父均发出原两值，纯上游和候选均发出 `medium / medium`。映射前后各识别了一条生效配置，历史项也发生变化。未修改上游实现。

**第一父已有的 Grok 自动等级差异。** 在第一父导出副本和候选分支上分别组合调用真实入口策略函数与 `prepareGrokAutoHTTPEffort`。使用 OpenAI API Key 将 `client` 映射到 `grok-4.7`，请求带 `chat_template_kwargs.enable_thinking=true`。组上限为 `medium`，分别配置降档和拒绝，两侧各 8 个结果逐一一致。

| HTTP 入口 | 降档策略 | 拒绝策略 |
| --- | --- | --- |
| 普通 OpenAI Chat | `medium` | 拒绝 |
| 普通 OpenAI Responses | `high` | `high` |
| Composite 池选中 OpenAI 账号的 Chat 和 Responses | 两者均为 `high` | 两者均为 `high` |

`composite_platform.go` 中的 `applyOpenAIReasoningEffortPolicyForRequestWithFields` 和 `applyCompositePoolReasoningEffortPolicyForSelectedAccount` 均未绑定本地 `WithGrokAutoEffortPolicy`。上述检查截止到自动强度处理步骤，不能推断生产出站数据。该差异已存在于本地 main，本轮未修复。

**平台与覆盖范围**

- 前端默认链接安装遇 Windows EPERM，改为仅本次进程启用 hoisted 布局并离线冻结安装，未改项目配置与锁文件。构建保留大于 500 kB 的分包、混合导入及 Browserslist 数据年龄提示。
- Windows 回读 Linux 发布文件的 `0755` 权限为 `0666`，独立临时文件有相同表现。Apple 容器生命周期测试在 macOS 专用 `stat -f '%Lp'` 处中止。跨站用户同步的 15 个用例依赖 `flock`，当前 Git Bash 缺少该工具。上述脚本与两父版本一致，需在相应系统复核。
- 其余 Go 跳过项包括源码明确跳过的占位测试和旧数据场景、Linux 专用样本、外部 TLS 测试、依赖真实厂商的用例及需另行提供的插件包。标准命令缺少 Docker，仓储整包跳过，独立数据库结果单列。
- 本机验证使用测试凭据和隔离服务。测试期间未调用真实模型、支付或生产环境，也未做登录后的浏览器端到端验收。
