# 0.2.26 上游同步审核

2026-11-28 · `feature/hy/10242_merge_sub2api_226` · 提交前审核

## 1. 范围

| 项目 | 内容 |
| --- | --- |
| 第一父 | 本地 `main@3a5c9453a0d97d67645209c8ce76acc405cda962`，拉取后与跟踪分支 `github/main` 一致 |
| 第二父 | `Wei-Shaw/sub2api main@f53641e53c8da5efd959595c1eac696bdc0a3a57`，`VERSION=0.2.26` |
| 共同祖先 | 上一轮 0.2.25 上游提交 `0f6671457132425d1b84f3d80536b53e02942424` |
| 上游增量 | 152 个提交、201 个路径。与本地相比，153 个路径仅上游改动，830 个仅本地改动，48 个双方均改动 |
| 基线范围 | 自助重置按组织勾选分组的 `cc103d930` 位于单独的 10241 分支。此次沿用第一父已有的自助重置功能 |

## 2. 冲突与处理

| 文本冲突路径 | 裁决 |
| --- | --- |
| `backend/internal/config/config.go` | 同时初始化本地大请求压缩的默认值和上游 Antigravity Gemini 摘要开关 |
| `backend/internal/repository/content_moderation_repo_test.go` | 保留本地观察、放行查询断言，加入上游对图片安全拒绝的错误筛选断言 |
| `backend/internal/service/content_moderation.go` | 使用上游队列按需分配和唤醒机制。保留本地配置注入及 Prompt Risk 判定器并发信号量 |
| `backend/internal/service/openai_gateway_responses_chat_fallback.go` | 使用上游转换前的模型校验、账号切换和 reasoning effort 提取顺序，移除重复检查。通过检查后继续调用本地 compatible 参数过滤 |
| `frontend/src/views/admin/AccountsView.vue` | 完整管理员使用上游带计数代理刷新。受限账号操作员继续使用精简选项，创建、打开弹窗和创建成功后的刷新均受角色约束，编辑入口沿用本地权限 |
| `frontend/src/views/admin/RiskControlView.vue` | 保留本地 Prompt Risk 观察及阻断样式，以及上游图片安全命中样式；图像拒绝证据优先于通用错误标记 |

## 3. 本地功能核对

第一父的 28 份 `docs/features/` 文件逐 blob 相同。除上述文本冲突，自动合并后的行为检查还有以下适配。

| 交叉点 | 证据与处理 |
| --- | --- |
| 受限账号操作员 | 扩展 `AccountsView.accountsOperator.spec.ts`，从打开创建弹窗到创建成功均断言管理员代理计数接口调用为零 |
| 管理员代理计数测试 | 上游 `ProxySelector.accountCount.spec.ts` 在本地选择器挂载时缺少角色上下文。沿用同组件既有测试的管理员 fixture，保留中英文、位置与缺省计数的全部断言 |
| Antigravity 无版本 Codex 开场白 | 上游新增完整开场句的正则，并断言缺句号、长句、相似词和句点后紧接字母四种近似输入原样通过。第一父的通用客户端身份规则会把这四种输入改写为 `You are an AI agent, ...`（Antigravity 以假 429 拒绝带产品身份的开场白）。保留本地行为，`client_identity.go` 不改；改上游测试期望：`attribution_test.go` 四行、`antigravity_gateway_compat_test.go` 两个输入 |
| 图片安全证据脱敏 | 上游 `content_moderation_image_safety.go` 调用 `redactContentModerationSecrets`，本地该函数受 `contentModerationRedactSecrets` 控制（本部署关闭，开关覆盖的正是提示词摘要与错误体）。生产文件保持上游原样，图片安全证据与其他风控日志口径一致；上游测试的脱敏断言按开关分支，写法同 `content_moderation_test.go` |

153 个仅上游路径中，150 个与第二父一致；例外是 Codex 近似句和图片证据脱敏的两个测试文件，以及代理计数测试的角色 fixture，生产代码无偏离。830 个仅本地路径中只有账号操作员测试一个适配文件，其余保留第一父版本。

双方共同修改的其余路径覆盖 Wire、用量 DTO 与列表、代理选择器、账号表单、中文和英文文案、协议转换、鉴权后的错误处理等。Codex `terminal_info` 由上游改写，本地未重叠的独立上下文生产者仍走原校验。用户用量保留本地账号摘要，渠道可另行允许显示最终响应模型。请求归档和拦截、Token Analysis、组织和部门权限、图片生成、并发预设及 GPT 降智测试继续使用第一父的入口。

## 4. 采用的上游行为

采用渠道响应模型开关、账号上游错误统计、代理计数及新鲜度控制、图片安全拒绝记录、Kimi K3.1、Codex 能力目录和网关协议更新。账号切换、黏性绑定回写及异步审核队列均接入上游实现。该上游增量没有数据库迁移或 Ent schema 变更。`docs/changes/2026-11-12-request-memory.md` 是上游原生变更说明。

上游发布说明标注的破坏性变更随本轮生效，上线前需告知下游：

| 变更 | 影响与入口 |
| --- | --- |
| Chat→Responses 流因 length 截断时以 `response.incomplete` 收尾 | 此前为 `response.completed`。只认 completed 的客户端需适配；`apicompat/chatcompletions_responses_bridge.go` |
| Antigravity 全池配额耗尽返回 503/502 | `QUOTA_EXHAUSTED` 429 立即冷却并切换账号，不在同号退避；原 429 响应体透传规则对该场景失效。`antigravity_gateway_retry.go` |
| 原生 Anthropic 流中断时计入 `message_start` 已上报的 output_tokens | 中断请求的用量与扣费会增加。`gateway_upstream_response.go`、`gateway_anthropic_passthrough.go` |
| Kimi `k3.1-pro` 裸模型 ID 按内置参考价计费 | 此前为 $0。`k3.1-pro` 输入 2、输出 10 美元/百万 token，`k3.1-pro-highspeed` 翻倍；`model_prices_and_context_window.json` |

## 5. 验证

Go 1.27.4。三套全量在 `backend/` 执行 `go test -json -p 1 -count=1 -timeout 60m ./...`，另外两套分别指定 `-tags=unit` 与 `-tags=integration`。按顶层用例计数，套件之间有重叠。

| 后端套件 | 通过 | 失败 | 显式跳过 |
| --- | ---: | ---: | ---: |
| Go 默认 | 8242 | 0 | 14 |
| Go unit | 14172 | 0 | 41 |
| Go integration | 7735 | 0 | 18 |
| 独立 PostgreSQL / Redis 仓储包 | 881 | 0 | 6 |
| 独立库安全审计 | 114 | 0 | 0 |

五次运行退出码均为 0。逐项跳过原因见仓库外 `skipped-tests.json`。首次全量曾出现三个 Go 顶层用例及三个前端用例失败，分别涉及 Codex 匹配、图片证据脱敏及代理计数的角色上下文；按第 3 节处理后重跑全量得到表中结果。固定上游快照的相应 Go 专项通过；对第一父原实现叠加上游版本的输入表，可复现四组 Codex 近似句被再次改写。

表中结果对应独立复核前的快照。复核把 Codex 近似句和图片证据脱敏两项由“改生产代码”改为“改上游测试期望”（见第 3 节），`client_identity.go`、`client_identity_test.go` 回到第一父，`content_moderation_image_safety.go` 回到第二父。改后重跑 `internal/service`（默认与 unit）、`internal/pkg/antigravity`（默认与 unit）、`internal/handler`（unit）整包，均通过；`golangci-lint --new-from-rev=HEAD` 对 service 与 antigravity 为 0 issues。三套全量与前端全量未在改后重跑，本次只动了三个 Go 测试文件和文档。

| 验证项 | 结果 |
| --- | --- |
| 前端 | Vitest 全量 453 个文件、3837 个用例全部通过；ESLint、vue-tsc、生产构建均通过。受限账号操作员 7 项、代理计数 3 项也分别通过 |
| 数据库与缓存 | 标准集成套件的仓储 TestMain 依赖 Docker。本机另起回环 PostgreSQL 18.3 和 Redis 8.10.2，在仓库外用 Go overlay 仅为 postgres-only 测试夹具注入同一 DSN 与 Redis 客户端，仓储包 881 项通过、6 项跳过；安全审计另建空库，使用原夹具 114 项通过 |
| 后端构建与静态检查 | 普通及 embed 构建、embed Web 测试通过；增量及全量 golangci-lint 均为 0 issues。用本轮 dist 构建的服务报告 0.2.26；隔离启动后 `/health` 为 200、正文为 `{"status":"ok"}`，首页为 200 HTML；测试实例已停止 |
| 生成一致性 | 在暂存代码快照副本上分别运行 Ent 和 Wire 两次，第一次生成源码与暂存结果一致，第二次无漂移。生成工具的临时 go.sum 变化留在副本 |
| 部署与工具 | Compose 安全、网关环境变量、资源限制和 Caddy 缓存检查通过。simple mode 原 Shell 入口在本机返回 49；改用已核哈希的独立 Compose 和本机 Python 运行相同断言，4 个配置 × 4 组取值全过。静态生图页和归档工具的 Python 用例 5/5 |
| 文档与 Git | 刷新 wiki 图谱后有 35 个节点、76 条边，扫描的 wiki 链接无悬空项。冲突索引为空，`git diff --cached --check` 通过。收尾再次查询远端，`github/main` 仍与第一父一致。原始日志、两父快照与逐文件比较在仓库外 `E:/tmp/xyai-merge-226-20261128/` |

## 6. 遗留问题

| 项目 | 证据与判断 |
| --- | --- |
| Linux 发布权限 | 发布工具 Python 套件在 Windows 为 9/10，Linux 可执行位断言读到 0666，预期 0755。第一父快照同环境复现；本轮发布工具文件未变 |
| macOS Apple Container | 原生脚本依赖 BSD stat 检查 0600，本机 Git Bash 的 GNU stat 在该步骤失败。两个父版本的脚本一致，macOS 生命周期仍待该平台验证 |
| Go 依赖校验和 | `go mod tidy -diff` 返回 1；第一父、指定上游和最终合并工作树的差异输出逐字节相同。保留两个父版本共用的 go.sum |
