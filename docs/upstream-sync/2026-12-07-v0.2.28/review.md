# 0.2.28 上游合并审核

2026-12-07 创建候选，2026-12-08 审核通过并合入 main。工作分支为 `feature/hy/10246_merge_sub2api_228`。

## 1. 范围

| 项目 | 核验结果 |
| --- | --- |
| 第一父 | 本地 `main@51321e10decdeb4e6913b484f3a334ae70f2e59f`，建分支时与其跟踪的 `github/main` 一致 |
| 第二父 | `Wei-Shaw/sub2api main@aa5d53fe81509314f371d53e3b3aa6495ac88b00`，`backend/cmd/server/VERSION` 为 `0.2.28` |
| 共同祖先 | `4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5`（0.2.27）。上轮合并 `a05200ceb` 已进入本地 main |
| 上游增量 | 239 个提交、461 条路径，+42,199 / −2,431 行。相对共同祖先，双方均修改 62 条路径，含 7 个文本冲突 |
| 合并状态 | 审核树 `8082500988b6a50efbb3dc01e57319869217487d` 原样提交为 `cf757a31c89fdb27a38b40bb6c9898624e4676b4`。main 合并提交 `fef7adf5c73bc4763e435e793380164077467ede` 的第一父为 `0b869cd958cf6aa1b6fd495fd581ff6e517990bb`，第二父为该审核提交 |

## 2. 文本冲突与处理

| 路径 | 裁决 |
| --- | --- |
| `backend/internal/pkg/apicompat/types.go` | 合并 SSE 事件结构，内容分片 `Part` 只定义一次，同时保留搜索引用 `Annotation` 与本地兼容字段。 |
| `backend/internal/server/routes/gateway.go` | 使用上游 Composite 候选池分发和 Responses 子路径平台判定。普通受支持的请求按既有顺序经过归档、子路径检查、拦截与分发；原生 input_tokens 处理后结束 Gin 链。 |
| `backend/internal/service/admin_account.go` | 创建和修改账号同时执行上游 Ollama 可出站模型定价检查与本地时区改写设置校验。 |
| `backend/internal/service/openai_plugin_transport.go` | 插件接手时保留真实传输标志；走原生传输时先对最终 Codex 请求体执行上游 zstd，再发送。 |
| `frontend/src/components/account/OllamaCloudUsageCell.vue` | 采用上游按 Legacy/Credits 渲染额度，刷新动作保留本地 `canManageAccounts` 门槛。 |
| `frontend/src/components/account/__tests__/CreateAccountModal.spec.ts` | 保留本地时区与上游 Ollama 账号创建用例。 |
| `frontend/src/components/account/__tests__/EditAccountModal.spec.ts` | 保留本地时区与上游 Ollama 账号编辑用例。 |

## 3. 本地能力与自动合并

- 组织/部门用量按真实平台筛选。原页面和服务端显式清单无法选择新增的 `ollama_cloud`，已同时补齐，并覆盖 UI 筛选和服务到仓储的过滤值。普通分组、Composite 实际账号归属以及跨站日汇总沿用原查询。账号批量更新的本地时区用例改为断言 Ollama 定价门禁共用一次预取，仍检查未指定时区时不注入字段。见[部门报表 §7.2](../../features/organization-department-usage-design-cn.md)。
- RequestArchive、RequestIntercept、Token Analysis 与 Prompt Metrics/Risk 的本地入口保留。协议转换保留第三方缓存用量、`prompt_cache_key` 与 `previous_response_id`，WS 首帧和后续帧保留本地时区改写与 Grok 自动推理强度处理。生图页、用户并发预设、GPT 额度与降智测试、组织/部门和账号操作员授权继续沿用本地实现。
- Codex 消息的入口放行与出站整形分别裁决。guardian 三类生产者和 cloud_threads/send_message 在第一父与合并后均放行，纯上游拒绝这些输入，保留本地入口白名单；agent/browser_tabs 由上游归一化。出站阶段采用上游 ExternalMessage 实现，移除重复的 namespace / call_id 特判；本地模型推理强度判断保留。三方转发矩阵与环境边界见第 5 节。
- 前端已在本地 main 合入的 DOMPurify 升级与上游重合，两侧锁文件均为 3.5.1。vue-i18n 与 @intlify/message-compiler 在本轮升至 11.4.25。合并后继续保留本地截图库 `html2canvas`。双亲树与 Git 暂存结果的核对见第 5 节。

## 4. 上游行为与客户端影响

| 领域 | 本次采用的行为 |
| --- | --- |
| Composite、Simple | 兼容账号可跨协议族组成候选池，按粘性及负载调度。多协议账号优先直连同协议，按入口能力转换其他请求。Simple 新增默认关闭的 `simple_mode.group_isolation`，开启后有组 Key 限组内，无组 Key 限未分组账号。 |
| Ollama Cloud | 正式平台、默认模型清单、专属云端定价、`:tag` 二级查价、保存/转发时无价拦截、渠道监控与用量展示。Legacy 的 5h/7d 窗口支持阈值停调；Credits 使用月度信用额度。迁移 243 扩展两个渠道监控 provider 约束。 |
| 请求压缩与大请求 | OpenAI OAuth / Setup Token 可单独启用 Codex zstd；`gateway.upstream_gzip_request_hosts` 可对匹配主机的可重放 JSON 启用 gzip。两者默认关闭。Responses 会话哈希改为流式处理，入口与转发复用扫描结果，内容审核扫描前剥离已校验的内联 Base64 图片。 |
| **Claude 缓存计费变化** | Chat Completions 转 Anthropic API Key 的 Claude 模型，默认发顶层 ephemeral 缓存指令。可传自定义 ephemeral 对象，或用 `null` / `false` 关闭。用量可新增缓存写入和读取 token。 |
| Gemini、图片 | Gemini 支持 Responses、按用户及 Key 隔离的多轮缓存、搜索选项与 grounding 引用映射。原生工具结果支持 PDF 等非图片文档，models 透传分页参数。GPT Image 2.6 generations 支持 images/image、mask 与 markup，输入图片参与审核，edits 遇 404/405 可回退 generations。 |
| **WebSocket 续链变化** | previous_response_id 无法解析、绑定过期或上下文不完整时显式报错或以 1008 关闭，客户端需重发完整上下文。HTTP 桥接同样执行。上下文切换清理旧锚点。桥接阈值自动跟随握手声明，并发满的轮次进入至多 60 秒的等待队列。 |
| 重试、熔断与日志 | 上游容量降载等待超过 8 秒，非号池账号立即切换，向客户端剥离长 retry-after；可重放 WS 轮次保留同号重试。SSE 熔断按账号和代理组合隔离。选号诊断缓存 5 秒并合并并发查询，记录模型冷却原因和请求 ID。同号重试记录实际次数上限与时间预算，流已输出后失败记录 stream_failed_after_output。 |
| Codex、Responses | Codex 模型目录为空、不支持或候选全部失败时回退本地清单，目录下载支持 `format=codex`。heartbeat 支持历史与未转义 instructions 共存。ExternalMessage 保留身份，无 call_id 的独立派发走专用规则。仅思考项的空回复、非流式 JSON 错标 SSE 导致的零用量、SSE 读取 panic 均采用上游处理。 |
| 厂商兼容 | 智谱 GLM-5.4 / GLM-5.3-Flash 保留 low；MiniMax M4 有参考价并记录 max 强度。Claude Code 经 Vertex 的缓存用量、思考签名、工具顺序、错误文档与安全中止映射采用上游。Antigravity 429 遵循 Retry-After，短期令牌故障有独立提示。Grok 超长上下文返回 context_length_exceeded 并透传 X-Grok-Context-Window。 |
| 错误、支付与告警 | 号池遇临时 model_not_found 或连接故障时避免错误冷却。Chat/Responses 兼容入口的非 failover 4xx 使用错误透传规则。过期订单收到有效成功回调可补账，查单故障保留待支付状态。余额同日回升后再次跌破阈值会重新告警。 |
| 管理端与依赖 | CC-Switch 导入 Codex 可选 HTTP 或 WS。代理选择器和列表可按 IP/主机搜索。用户最后使用时间走索引回扫的 Lateral 查询，用量排序覆盖全部匹配用户，移动端列表与菜单布局采用上游调整。纳入 vue-i18n 与 DOMPurify 安全升级。 |
| **自定义 Key API 变化** | 格式非法、过短、与已有 Key 冲突均返回 HTTP 400 和 `API_KEY_UNAVAILABLE`，旧客户端需移除按 409 或三个旧错误码区分原因的处理。 |

## 5. 验证

| 检查 | 结果与覆盖范围 |
| --- | --- |
| Ent / Wire | 在仓库外导出暂存后端，分别执行两轮 `go generate ./ent` 和 `go generate ./cmd/server`。四次退出码均为 0，生成代码与暂存树一致；第二轮文件无漂移。生成工具补充的 go.sum 校验和只在临时目录。 |
| Go 模块 | 合并结果、第一父、纯上游分别执行 `go mod tidy -diff`，三份输出 SHA-256 完全相同，均建议删去旧版本的 12 条 go.sum 校验和。本轮保留双亲一致的 go.mod/go.sum。 |
| Codex 三方转发 | 模拟 transport 调用真实 Forward，每方 84 项，覆盖 7 种输入、OAuth / API Key、normal / compact / flatten 和透传开关。第一父全部保留 namespace；候选与纯上游 84/84 一致，42 项保留、42 项按 compact 或 OAuth flatten 协议移除。三方均保留 item id，均未生成 call_id。另测 HTTP 入口，4 种本地消息仅第一父与候选放行，browser_tabs 三方均归一化后放行。 |
| 部署配置 | 四份 Compose 文件各用未设置、空、true、false 渲染，16/16 符合 `SIMPLE_MODE_GROUP_ISOLATION` 合同。仓库的 Simple 自动创建默认分组环境测试相同 16 组断言也通过。Windows 使用校验过 SHA-256 的 Compose standalone 5.8.1 与临时空 env 文件运行原断言。网关环境、Compose 安全/资源配置、Caddy 缓存脚本通过。 |
| 本地辅助测试 | 静态生图页 pytest 3 项、请求归档脚本 2 项、链路探针 34 项全过。跨站同步 132 项中通过 117 项，Git Bash 环境跳过 15 项远端脚本测试。 |
| 平台限定的 CI | Apple 容器脚本语法检查通过，模拟生命周期套件在 macOS 专用 `stat -f '%Lp'` 处中止；发布矩阵 Python 测试 11/12 通过，Windows 文件系统的可执行权限掩码无法满足 Linux 的 0755 断言。发布脚本语法检查通过。上述 CI 脚本在两父版本相同。 |
| 前端 | pnpm 9.15.9 冻结安装、ESLint、vue-tsc、生产构建及 i18n 3 项通过。Vitest 首段回执 415 文件 / 3791 项，补跑的 41 文件 / 124 项有独立 JSON，两份清单无交集且覆盖全部 456 文件。随后新增的操作员权限用例也通过，最终去重 3916 项。构建保留分包体积、Browserslist 数据年龄提示。 |
| Go 默认 / unit | Go 1.27.4，均使用 `-p 1 -count=1 ./...`；unit 另加 `-tags=unit`。默认 57 包、8591 个顶层用例通过，14 跳过；unit 63 包、14849 个顶层用例通过，41 跳过。本地时区批量更新用例在最终版本通过。 |
| Go 静态检查与健康检查 | 全量 unit-tag vet、golangci-lint 2.14.0 第一父增量及全量均通过，lint 为 0 issues。最终 service 包补跑 vet 与两种 lint 也通过。嵌入式二进制报告 0.2.28，独立 PostgreSQL/Redis 环境启动后 `/health` 返回 200、status=ok，首页 200 HTML，Redis 8.10.2 返回 PONG。 |
| 真实数据库补测 | 在新库执行仓储与安全审计套件。仓储完整复跑 904 个顶层用例通过，6 个顶层跳过；含子项 1965 通过、7 跳过。securityaudit 125 个顶层用例、含子项 259 全过。组织报表跨视图同范围、用户最新使用时间与用量排序先于分页均实际通过。 |
| Go integration / 普通构建 | `go test -tags=integration -p 1 -count=1 ./...` 退出 0，57 包、8067 个顶层测试通过，18 项显式跳过。Docker 不可用，标准命令的 repository TestMain 跳过整包；上表数据库补测在仓库外用 Go overlay 注入独立 DSN 与回环 Redis，不修改项目 harness。`go build ./...` 通过。 |
| Git 与文档 | 399 条仅上游变更路径的模式和 blob 全部与第二父一致。864 条仅本地变更路径中，847 条与第一父一致。其余 17 条为组织报表前后端适配、本地测试、文档及图谱。30 份本地功能文档零删除，仅 §7.2 补入平台筛选；本轮新增一份 review。无未合并索引项，暂存差异检查通过。wiki 图谱 35 个节点、76 条边，0 个未解析 wiki 链接。 |

## 6. 遗留问题与验证边界

- 隔离仓储首轮 `TestDepartmentMemberConcurrencyIntegration_SystemBanWinsOverManagerEnable/enable_first` 与 `TestOrganizationLeaderIntegration_ConcurrentDepartmentWrites` 超时，未在规定时间内观察到等待锁的写入方。候选与本地 main 各自换新库后两项分别连续 3/3 通过，候选再换新库完整复跑通过。首轮另有 Windows 临时拒绝启动 vet.exe，独立 vet 检查通过。时序波动原因未定。
- 仓储套件显式跳过的 6 个顶层入口覆盖部门压力、组织用量环境/执行计划、生产规模基准等 opt-in 检查。Apple 权限与 Linux 可执行位仍需对应平台 CI 确认。真实供应商、真实支付回调与生产部署不在这轮本地验证范围内。
- 标准测试、数据库补测和父本对照的原始回执保存在仓库外。审核快照的两个父提交见第 1 节。main 自建分支后新增的 `01ff14957`、`92d4a2f3a`、`0b869cd95` 均为合回提交的祖先。两侧共同修改的 `llm-wiki/wiki/ops.md` 自动合并，保留了两侧的配置及运维记录。

## 合回 main 后的验证（2026-12-08）

测试基线为 `fef7adf5c73bc4763e435e793380164077467ede`。相对共同基线 `51321e10d`，11 个仅 main 修改的路径和 478 个仅版本分支修改的路径均与对应父提交的文件模式及 blob 一致。唯一共同修改的 `llm-wiki/wiki/ops.md` 与三方自动合并结果逐字节相同。后端和前端源码树与审核提交 `cf757a31c` 一致。

| 检查 | 最终集成树的实测结果 |
| --- | --- |
| 前端 | 冻结锁文件安装、ESLint、类型检查与生产构建通过。8 份 Vitest JSON 与全部 456 个发现的文件逐项相符，3916 个用例通过，零跳过。 |
| 主分支增量与辅助工具 | netprobe 完整离线测试 40/40 通过，静态生图页 3/3、归档脚本 2/2 通过。 |
| 静态检查 | 全量 unit-tag Go vet 通过。golangci-lint 2.14.0 相对 `0b869cd95` 的增量检查和全量检查均为 0 issues。 |
| Go 测试与构建 | 最终完整运行均退出 0。默认套件 8591 个顶层用例通过、14 跳过；unit 14849 通过、41 跳过；integration 8067 通过、18 跳过。普通及 embed 构建通过，嵌入式二进制报告 0.2.28。 |
| 独立数据库补测 | 标准 integration 缺少 Docker，仓储 TestMain 跳过；另用独立 PostgreSQL / Redis 完整复跑仓储，904 个顶层用例通过、6 跳过。独立安全审计 125 个顶层用例全过。 |

首轮默认套件的流式预留续期用例、首轮仓储的部门订阅读取/重置隔离、账号分组绑定与受保护删除、组织负责人并发部门写入用例遇到等待超时。最终每项独立复跑 3 次均通过，随后完整默认套件和新库完整仓储套件均通过。首轮与复跑结果均按各自套件记录。
