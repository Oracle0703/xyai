# Account Components

## OpenAI 中转计费与自动用卡

- 创建、编辑、批量编辑的 API Key 计费选项依赖 `openaiServiceTierBilling.ts`。自定义中转地址可选择忽略响应 `default` 引起的降档，改地址后重新选择。批量操作还要由服务端逐个校验生效地址。
- `EditAccountModal.vue` 允许 OpenAI OAuth 母账号分别选择 5 小时和 7 天窗口。启用自动用卡时禁止全部取消。窗口未配置时默认均选中。回归见三种表单及 `openaiServiceTierBilling.spec.ts`。

## Ollama Cloud 与 Codex 压缩

创建和编辑账号时分别保存 Ollama Cloud 配额模式、Codex zstd 和本地时区设置。`OllamaCloudUsageCell.vue` 按 Legacy 或 Credits 渲染额度，手工刷新仍检查 `canManageAccounts`。回归入口为同目录 `__tests__` 下的 CreateAccountModal、EditAccountModal、OllamaCloudUsageCell 用例。

## 上游分组同步

`UpstreamGroupSyncButton.vue` 在创建和编辑表单预览上游名称、备注及自动同步设置。关闭计费探测会关闭自动同步。本地创建表单为受限操作员隐藏该控件，OpenAI-compatible 预设仍单独初始化和重置。

## 0.2.24

Claude OAuth 与 setup-token 的用量单元格展示 5 小时及 7 天估算成本。批量账号的透传模型过滤只在显式勾选修改时提交。

## 刷新与额度保留

- `AccountUsageCell.vue` 刷新时保留已有额度；Antigravity 手动查询绕过服务端缓存，状态提示区分查询中。`AccountStatusIndicator.vue` 保留冷却状态展示。回归：AccountUsageCell、AccountStatusIndicator；本地 GPT 额度与账号操作员限制不变。

## 0.2.19 Grok 模型诊断

- `GrokModelDiagnosticsPanel.vue` 展示受管目录来源、时效、尝试和映射状态；EditAccountModal 保留草稿并隔离账号/模式的迟到同步。ModelWhitelistSelector/useModelWhitelist 维护受管模型 ID。本地 compatible preset、GPT 额度和子管理员限制继续保留。
- 回归：EditAccountModal.grokUpstream、GrokModelDiagnosticsPanel、ModelWhitelistSelector 与完整 Vitest/typecheck。

## 0.2.18 配额能力

- Create/Edit、AccountCapacityCell、AccountUsageCell 统一使用 `utils/accountQuota.ts#supportsAccountQuota`，支持 Vertex service_account 总/日/周配额；池模式不随配额集合扩大。本地 GPT 双来源额度圆环和 compatible preset 继续保留。
- 回归入口：AccountUsageCell、EditAccountModal、CreateAccountModal 现有测试，以及完整前端 Vitest/typecheck。

## 0.2.17 同步

- Gemini 账号支持 Agent Platform (Vertex) API Key、显式缓存说明、模型目录及 thinking；第三方/Vertex 不展示 AI Studio 模拟额度。本地 OpenAI-compatible preset 的显隐、reset 与提交保持。回归覆盖 Create/Edit、AccountUsageCell、UsageProgressBar、ModelWhitelistSelector。

## 0.2.15 平台清单与协议

- Create/Edit 和 `credentialsBuilder.ts` 从 `constants/platformCatalog` 的内置 provider profile 读取模式、协议和端点；新增 Command Code/Cline 通用表单。本地 OpenAI-compatible preset 的显隐、reset 和 payload 继续保留。
- `OpenCodeGoProtocolRulesEditor.vue` 支持首选协议和额外支持协议；按模型分流的规则/上游目录支持入站协议时同协议直通。上游目录仅对 profile 声明的供应商生效；目录不可用时沿上游默认 Chat Completions。
- 用量展示区分套餐和钱包，模型同步按平台能力显示。验证覆盖 `credentialsBuilder.platformCatalog.spec.ts`、Create/Edit、AccountUsageCell 和 ModelWhitelistSelector；清单与后端由 `TestFrontendBuiltinPlatformCatalogInSync` 校验。

## 0.2.11 同步

- `ClaudeResetCreditsCell.vue` 在查询到可用次数后显示确认兑换流程，提交幂等键并刷新脱敏 outcome；`AccountUsageCell.vue` 刷新关联用量。重置不替代本地 GPT 额度展示。
- `credentialsBuilder.ts` 复用 `utils/planType.ts` 的当前计划列表和标签，保留已存别名及未知值；Pro 显示 100/200/500 档位。

## 0.2.7 合并增量

- 创建、编辑、批量编辑账号支持显式选择 `seedance`，默认仍为 chat/embeddings；不能因 capability 数量为 2 就错误删除包含 Seedance 的配置。
- 跟随固定上游移除 0.2.6 Codex ticket 展示，保留 OpenAI-compatible preset、指纹和 CN protocol。验证覆盖 AccountUsageCell、Create/Edit/BulkEditAccountModal 的现有测试。

本目录维护管理端账号创建、编辑、认证、配额展示和凭据构建组件。账号字段变更必须同时检查 UI 显隐、初始化、提交 payload 和后端账号语义。

## 主要文件

| 文件 | 职责 |
|---|---|
| `CreateAccountModal.vue` | 创建 Anthropic/OpenAI/Gemini/Antigravity/Grok 等账号，组织 OAuth/API Key/Setup Token 流程 |
| `EditAccountModal.vue` | 编辑凭据、模型映射、endpoint capability、pool mode、订阅档位和平台扩展 |
| `credentialsBuilder.ts` | 纯函数形式构建、清理和规范化账号 credentials |
| `AccountUsageCell.vue` / `UsageProgressBar.vue` | 账号额度、剩余额度和未知状态展示 |
| `AccountStatusIndicator.vue` | 账号状态、模型 scope 和短标签展示；Claude Fable 5.1 / Opus 5 / Sonnet 5 分别使用 `CFable51` / `COpus5` / `CSonnet5` |
| `ModelWhitelistSelector.vue` | 账号模型白名单选择、搜索和模型 ID 复制；复制动作不改变当前选中状态 |
| `OAuthAuthorizationFlow.vue` | OAuth 授权输入和状态复用 |
| `UpstreamBillingRateCell.vue` | 全部 API Key 平台账号的自动探测状态、倍率快照、下次 probe、stale 状态和手动 probe |
| `GrokBaseUrlPresets.vue` / `HeaderOverrideEditor.vue` | Grok 上游地址 preset 与自定义请求头编辑 |
| `OpenAIRequestTimezoneField.vue` | OpenAI 账号“启用请求时区改写”开关（默认关）与目标时区白名单选择（默认 `America/Los_Angeles`，关闭时禁用但保留）；仅在用户操作时 emit，未调整不写 extra；Spark 影子显示母账号管理提示。需同时开启系统设置的全局开关才生效 |

## API Key 创建契约

`CreateAccountModal.vue` 的 API Key 路径统一提交 `credentials.base_url` 和 `credentials.api_key`：

| 平台 | 默认 Base URL | API Key 占位 | 额外规则 |
|---|---|---|---|
| OpenAI | `https://api.openai.com` | 由 compatible provider preset 决定 | preset 可同时调整 base URL、key 占位和 endpoint capability；提交前仍应用本地 capability 构建逻辑 |
| Gemini | `https://generativelanguage.googleapis.com` | `AIza...` | 同时提交 `tier_id` |
| Grok | `https://api.x.ai/v1` | `xai-...` | 支持 Grok API Key 账号，不显示空的通用 hint |
| Anthropic | `https://api.anthropic.com` | `sk-ant-...` | 可配置 header override 等既有扩展 |

OpenAI-compatible provider preset 是本地功能，不能在上游合并时被整块替换。Grok API Key 是 0.1.153 新增路径，两者必须同时保留；对应回归位于 `__tests__/credentialsBuilder.spec.ts` 和 `__tests__/CreateAccountModal.grok.spec.ts`。

## CN provider 原生 Responses

- `credentialsBuilder.ts#cnSupportsNativeResponses` 从当前平台/模式的 profile 判断原生端点；DeepSeek、Kimi 和 MiniMax 可选 `responses`，Zhipu 不可选。
- Kimi PayG 默认 Responses base 为 `https://api.moonshot.cn/v1`，Coding Plan 为 `https://api.kimi.com/coding/v1`；端点路径由后端追加 `/responses`。
- adaptive 模式下是否直通 Responses 由当前平台/模式的 profile 决定；Zhipu 无该端点，回落 Chat Completions 转换链。修改协议选项、base URL 或 reset 逻辑时同步 `credentialsBuilder.cnAdaptive.spec.ts`、`CreateAccountModal.spec.ts` 和 `EditAccountModal.spec.ts`。
- `AccountUsageCell.vue` 与 `AccountStatusIndicator.vue` 已将 `claude-fable-5-1` 纳入 Antigravity Claude 用量和状态展示，不应回退到 Fable 5 的模糊标签。

## 编辑与凭据规则

### OpenAI `plan_type`

- 仅 OpenAI OAuth、非 Spark 影子账号允许手动覆盖。
- `credentialsBuilder.ts#readPlanType` 只接受字符串，脏数据不回填。
- 下拉预设包含 Plus、Pro、Free，同时保留后端返回的未知 canonical 值。
- 选择空值表示恢复自动识别，提交时必须删除 `credentials.plan_type`，不能发送 stale value。
- 该字段影响 `Account.IsOpenAIChatGPTSubscription`，空、`free`、`abnormal` 不视为订阅账号。

### OpenAI Codex 指纹收敛

- 仅 OpenAI OAuth 账号可配置 `codex_fingerprint_mode`；缺失、空值、`off` 或非法值都表示关闭收敛，保留客户端原始 device/session 标识。
- `device`、`session`、`full` 是显式 opt-in，创建、编辑和批量编辑提交时必须原样写入 `extra.codex_fingerprint_mode`；选择 `off` 时删除该键。
- passthrough 与普通 Responses 转发使用同一套派生 ID。每次账号 attempt 都要覆盖暂存指纹状态，不能在 failover 时复用上一账号的值。

### Pool mode retry

- `pool_mode_retry_count` 只在 pool mode 开启时提交，关闭时与 status code 列表一起删除。
- 前端通过 `normalizePoolModeRetryCount` 收口数值；后端 `Account.GetPoolModeRetryCount` 读取并限制范围。
- 0 表示不做同账号重试；配置值现已在 Anthropic、Gemini 和通用转发 failover 路径生效，不能退回硬编码次数。

### Grok Base URL

- Grok API Key 默认使用官方 credit-backed API。
- Grok OAuth 默认使用 CLI subscription proxy；旧的官方 API base URL 会在运行时归一到 CLI proxy。
- 自定义 OAuth base URL 必须通过 `xai.ValidateTrustedBaseURL`。未显式允许不安全覆盖时，普通第三方 URL回落到默认 CLI proxy。

### 管理端账号复制

- 账号操作菜单只为 API Key、upstream、Bedrock、service account 等静态凭据账号显示复制入口；OAuth/cookie 等旋转凭据和 credential shadow 不可复制。
- 前端 `adminAPI.accounts.duplicate` 为同一账号在内存和 sessionStorage 中复用 `Idempotency-Key`, 成功后才清理；超时/网络失败时保留 key 供重试恢复同一个副本。
- 后端返回的新账号默认不可调度，前端只刷新列表和显示结果，不自动启用。

### 上游计费倍率与账号外链

- upstream billing probe 适用于全部 `type=apikey` 平台；单个/批量 probe 结果更新 `account.extra.upstream_billing_probe`，UI 根据采集时间显示 stale 状态。
- 创建 API Key 账号时 `upstream_billing_probe_enabled` 默认 `true`; 创建成功后等待首次 `probeUpstreamBilling(account.id)` 完成再刷新列表, probe 失败只告警而不撤销已创建账号。用户关闭 toggle 时必须显式提交 `false`; OAuth、Bedrock 等非 API Key 类型不发送该字段。
- 本地 OpenAI-compatible provider preset 与上游自动 probe 是两个独立合同：preset 继续决定 base URL、key placeholder 和 endpoint capability, auto probe 只决定倍率探测。reset 和 submit 必须同时保留两套状态。
- 账号名称只有在上游 URL 可安全解析为 HTTP(S) 站点时才渲染外链；缺失、非法或凭据型值保持纯文本，不能拼接为可点击 URL。
- probe 设置、账号快照和调度成本倍率属于同一合同；修改 `UpstreamBillingRateCell.vue` 时同步 API client、账号类型和对应 spec。

### Antigravity refresh token

- 批量 refresh-token 导入必须把管理员原始输入继续传入 OAuth 组合逻辑；解析结果不能替代原始 refresh token，否则手工 token 会在授权流程中丢失。

### OpenCode Go/Zen

- `CreateAccountModal.vue` / `EditAccountModal.vue` 使用 `credentialsBuilder.ts` 的 `OpenCodeAccountMode`、`OpenCodeGoProtocolRule` 管理账号模式与按模型协议；规则未命中时 profile 声明的供应商先查上游模型目录，目录不可用才回退 Chat Completions。Zen 按量和 Go 订阅不能共用错误的 base URL。
- OpenAI-compatible provider preset 仅在 `platform=openai` API Key 表单显示；OpenCode 的 adaptive base URL 条件使用 `isMultiProtocolPlatform`，但不能删除本地 preset 的 UI、reset 和最终提交状态。
- `OpenCodeGoProtocolRulesEditor.vue` 的模型规则与账号 credentials 互为同一合同，改变一侧时运行 `CreateAccountModal.spec.ts`、`EditAccountModal.spec.ts` 与 `credentialsBuilder.spec.ts`。

## 验证

```powershell
cmd.exe /c pnpm --dir frontend exec vitest run src/components/account
cmd.exe /c pnpm --dir frontend run typecheck
```

修改 credentials 时还应运行后端账号与网关聚焦测试，确认 UI payload 和服务端读取契约一致。

AccountUsageCell 的 usageRefreshKey 变化走父级批量刷新，OpenAI 账号不额外传 force，避免重复触发强制探测。
