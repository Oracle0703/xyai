# 前端知识基线

## 上游同步 0.2.33

- SettingsView 管理找回密码的前端网址白名单，GroupsView 支持 Gemini 搜索单价。RiskControlView 按 mode 区分上游仅留证和计次动作，保留本地 Prompt Risk 观察与阻断。
- ReAuthAccountModal 的 Google 重授权保留账号配置。批量用量刷新避免循环强制探测，后台大批量导出和支付结果页分别核验 UsageView 与 PaymentResultView。

## 上游同步 0.2.32

- 管理端 `UsageView.vue` 把 `total_is_lower_bound` 传给 Pagination。预读分页时总数只是下界，后续精确响应缺字段时清除下界标记。
- `frontend/src/stores/auth.ts` 用会话版本和已应用的请求序号防止旧用户信息覆盖新余额。登录、恢复、退出切换会话，令牌轮换保留会话。账号连通性测试须检查文本输出与终态。

## 上游同步 0.2.31

`frontend/src/components/layout/AppSidebar.vue` 通过 channelNavItems 统一渠道入口可见性，GPT 额度入口仍由 flagGPTQuota 控制。`frontend/src/views/admin/RiskControlView.vue` 同时区分 Prompt Risk 观察、阻断与上游 OpenAI 安全拒绝、Claude Safeguard。OpenAI API Key 视频中继需在账号显式启用。

## 视频桥接与组合分组导入

OpenAI 账号创建和编辑弹窗及 `frontend/src/views/admin/ChannelsView.vue` 支持 video_read 覆盖。继承与显式关闭需区分。组合分组 Key 在 `frontend/src/views/user/KeysView.vue` 导入 CC Switch 时可选 Claude Code、Codex HTTP 或 Gemini CLI，生成逻辑见 `frontend/src/utils/ccswitchImport.ts`。

## OpenAI 账号与模型选项

- 创建和编辑表单使用 `account/openaiServiceTierBilling.ts` 校验自定义地址。更换地址后须重新选择。批量编辑只在选中项均为 OpenAI API Key 且勾选修改时提交该字段，生效地址由服务端逐个验证。独立保存本地时区设置，影子账号沿用母账号时区。
- `EditAccountModal.vue` 中 OpenAI OAuth 母账号可分别选中 5 小时、7 天自动用卡窗口。开启时至少选一项，界面百分比保存为比例。非适用账号剔除相关字段。
- `SettingsView.vue` 网关页的“GPT-6.3 Astra 思考档位（全局）”读写 `openai_astra_reasoning_effort`，其中“关闭（不限制）”存为 `off`。单个分组的档位在分组表单的推理强度映射中设置，没有专门控件。
- `UseKeyModal.vue` 和 `useModelWhitelist.ts` 加入 `gpt-6.3-astra`。OpenCode 配置沿用 `solAstraOptions`，实际可用性仍取决于账号。

## 账号、代理与用户管理

- Ollama Cloud 账号支持 Legacy 与 Credits、月度信用额度和默认模型清单。用量单元格按账号模式显示，手工刷新仍由本地 `canManageAccounts` 控制。OpenAI OAuth / Setup Token 的创建、编辑表单可单独设置 Codex zstd，账号时区改写仍使用本地开关。
- CC-Switch 导入 Codex 时可选择 HTTP 流式或 WebSocket，配置写入 `supports_websockets`。代理列表和选择器支持主机名/IP 搜索。管理端用户用量排序按服务端全量结果分页，移动端用户菜单适配窄屏。
- 组织用量报表的平台筛选包含 `ollama_cloud`，前端选项与服务端过滤共用同一平台值。

## 账号弹窗的代理计数与权限

- `AccountsView.vue` 为完整管理员通过 `getAllWithCount()` 读取代理及绑定账号数。打开创建、编辑、批量编辑弹窗以及创建成功时刷新。异步结果以已成功应用的请求序号判定，新请求失败时仍可采用较早的成功结果。
- 受限账号操作员通过 `accounts.getFormOptions()` 获取精简分组和代理。创建弹窗及其成功回调共用带权限检查的刷新入口。回归见 `AccountsView.accountsOperator.spec.ts`。

## 同步上游分组

管理员可在创建、编辑表单预览上游分组名和备注，列表行同步仅写入有变化的非空字段。创建表单保留本地 OpenAI-compatible 供应商预设。受限账号操作员的创建表单和列表隐藏同步入口。覆盖见 `CreateAccountModal.spec.ts`、`EditAccountModal.spec.ts`、`AccountsView.lite.spec.ts` 与 `AccountsView.accountsOperator.spec.ts`。

## 账号管理与模型广场

- Claude OAuth/setup-token 展示 5 小时与 7 天窗口估算成本，Claude/Gemini 用量快照变化可触发缓存刷新。每个账号 60 秒内再次手动刷新 token 会提示，仍会执行。刷新按钮受本地 `canManageAccounts` 控制。
- 批量编辑透传模型过滤需要显式启用。模型广场支持复制模型 ID。回归入口为 AccountUsageCell、BulkEditAccountModal、AccountsView 和 PlazaModelPricingTable 的测试。

## 渠道 Ultrafast 价格与 GPT-6.2

- OpenAI 渠道定价卡增加 `ultrafast_multiplier`，空输入提交 NULL（继承模型默认），有效值必须为正数；创建、编辑、模型同步、API 回填与保存均贯通。组件回归见 `ChannelsView.ultrafastPricing.spec.ts`，接口与后端约束见 data-and-domain。
- UseKeyModal 的 OpenCode 模型与白名单加入 GPT-6.2 Sol/Astra，context 1,050,000 / output 128,000，effort 为 low/medium/high/xhigh/max。实际权限由上游账号决定；Token Analysis、组织/部门、子管理员、本地生图页与用户账户列没有被替换。

## 账号刷新、缓存时长与设置保存

- 账号列表刷新保留旧行，并在加载期间禁用现有表格操作；`AccountUsageCell` 保留上次配额数值，Antigravity 查询可强制刷新。`AccountsView` 的 `canManageAccounts`、精简表单选项和受限操作员边界继续保留。
- 管理用量表显示上游报告的 30m/12h cache-write 明细与 12h 标记；渠道、分组、模型广场支持 `cache_write_12h_price`，NULL 与显式 0 不混淆。用户 `/usage` 本地账户列及 `account{id,name}` DTO 保留，管理员独有倍率/上游模型字段仍受投影限制。
- API Key 列表先展示列表再异步加载用量；系统设置保存按钮为底部 sticky 浮标（备份页除外），充值倍率输入/预览支持 6 位小数；EasyPay 配置可选退款成功码 1/0。
- UseKeyModal/OpenCode 与白名单增加 Claude Fable/Mythos 5.2，实际可用性取决于上游账号。生图、Token Analysis、组织报表等本地页面保留；图片格式可能与请求不一致，依上游 `docs/OPENAI_IMAGES_CODEX.md` 核对实际输出。

## 图片生成页动态模型与记住 Key

- 设计: `docs/features/image-gen-design-cn.md`。纯函数在 `frontend/src/utils/imageGenModels.ts`(候选判定/目录解析/排序/origin 校验/存储读写), 时序与状态在 `frontend/src/stores/imageGen.ts`。
- 模型不再写死: 按当前 Key 独立 `fetch` `VITE_IMAGE_MODELS_ENDPOINT`(默认 `/v1/models`), 不带登录 JWT 与 `client_version`; 候选判定镜像后端 `validateCompatibleImagesModel`(gpt-image- / grok-imagine(-edit) / grok-imagine-image* / gemini-*-image), 改后端判定须同步。2.5 实际 ID 为 `gpt-image-2.5-flare` / `gpt-image-2.5-sunburst`。
- 触发: 只有 Key 框回车与"加载模型/刷新模型"按钮把当前 Key 发往目录端点(总是请求, 同 Key 在途去重, 按住回车连发被忽略); 输入、粘贴、失焦、勾选记住都不发请求——密码管理器可能把登录密码填入 Key 框, `autocomplete`/`isTrusted` 不能可靠区分。唯一例外: 打开页面时恢复显式记住的 Key 加载一次。Key 框与手动模型框回车 `preventDefault`, 不提交生图表单。生成不要求先加载模型, 直接用输入框 Key, 但不保存/不替换已保存 Key。
- 选择: 目录失败不清除当前选择, 仅标"未确认"且仍可生成; 目录成功但缺少当前列表模型时清除并提示, 本次不自动改选; 无选择时取目录中的偏好或唯一候选; 手动模型不受目录影响; `restoreHistory` 不改模型。迟到响应按序号+Key 快照丢弃, 包括"成功目录后写入 Key"(写入前还读最新勾选状态, 跨标签页清除后不写回)。
- 存储: 模型偏好 `image-gen-model-v1` 始终保存(不含 Key); Key 仅在勾选"记住"且当前 Key 最近一次获得结构合法的成功目录响应(其后无失败、未改 Key)时写入 `image-gen-key-v1`(端点不同源停用发现时改为勾选/回车写入)。编辑 Key 不删旧值, 新 Key 显式加载成功后才覆盖; 覆盖写入失败则删除旧值并退出记住。删除失败用响应式 `keyRemovalFailed` 保留残留警告、"重试清除"与清除入口, 直至删除/覆盖成功或其他标签页删除/覆盖该记录; 跨标签页只监听 Key 存储并退出记住状态; 退出时若存储里仍是本页写入的值(迟到写入先于对方事件)一并删除。
- 错误脱敏: 目录与生图错误在进入页面/toast 前用请求发起时的 Key 快照替换为 `***`(`redactCredential`), 兼容 `message` 与 `error.message`。
- 自定义尺寸: 宽高 64~4096 整数(`frontend/src/utils/imageGenSizes.ts#parseImageSize`), 网关不校验尺寸、能否出图由上游决定。非预设尺寸存 localStorage `image-gen-custom-sizes-v1`(最新在前, 最多 20, 不含 Key), 只记列表不记选中项; 当前尺寸不在列表中(历史恢复/已删除)时下拉框单独列出; 跨标签页经 storage 事件同步。详见 `docs/features/image-gen-design-cn.md` §5。

## 0.2.20 MCP 连接、注册黑名单与依赖升级

- 新增用户页 `/settings/mcp`（`views/user/MCPView.vue`）和授权页 `/oauth/mcp/authorize`（`views/auth/MCPOAuthAuthorizeView.vue`），API 在 `api/mcp.ts`；侧栏入口受 `FeatureFlags.mcp`（公开设置 `mcp_enabled`）控制，均为普通用户路由，不影响本地子管理员菜单过滤。
- 设置页新增 `RegistrationEmailBlacklistEditor.vue`（保存时可查命中用户并批量禁用），管理密钥支持全权兼容模式与统计权限；账号弹窗新增 `OpenAIImageSizeTiersField.vue`。本地归档/拦截设置、Prompt Risk、GPT 额度等设置项保留，`api/admin/settings.ts` 两组导出并存。
- `api/client.ts` 拒绝对象同时带本地 `retryAfter`（原始头，供 `useSubscriptionSelfReset`）和上游 `retry_after_seconds`（仅整数秒，供用量导出重试）；以后统一时把本地 composable 改到上游字段并删 `retryAfter`。
- vue-i18n 升到 v11（`@intlify/message-compiler` 11.4.16）；本地代码未用已移除的 `tc/$tc/v-t`，`i18n/__tests__/localesMessageCompile.spec.ts` 会用新编译器校验全部文案。

## 0.2.19 管理密钥与模型界面

- 设置安全页接入 `components/admin/settings/AdminAccessKeysSettings.vue` 与 `api/admin/adminAccessKeys.ts`：按操作/资源配置密钥，密钥明文仅创建/轮换结果显示；旧版全权密钥只保留已有密钥的轮换/删除，并使用 step-up。本地 Prompt Risk、归档配置及 JWT 子管理员菜单继续保留。
- `GrokModelDiagnosticsPanel.vue` 展示目录来源、时效、上次尝试及映射诊断；EditAccountModal 保持草稿与账号/模式隔离，ModelWhitelistSelector 支持受管目录。新增接口不扩大本地 `admin.accounts_operator` 的模型同步权限。
- 分组页新增 OpenAI/Composite `image_count_billing` 开关，默认关闭；模型广场采用分组模型价格优先口径。渠道 web search 配置保留平台维度；UseKeyModal 增加上游 Terra 客户端配置。本地生图 Pinia 状态/多图输入是独立能力，继续保留。

## 公司介绍资料（独立 HTML）

- `docs/presentations/2026-10-29-company-introduction/index.html` 是面向管理层及各岗位的离线介绍页，包含岗位预设演示、协作链、收益测算及章节演示模式，不属于应用路由，也不调用业务或模型 API。讲解提纲、来源和使用方式见同目录 `README.md`。
- 使用数据为 2026-10-23 15:41 北京时间的既有核验快照：135 个启用账号、近 30 天 111 个使用账号和 1,049,987 条用量记录、91 个连续有记录日期。不能替换为实时人数、成功业务任务、节省工时或可用率；该快照尚无部门归属配置。
- 岗位案例是推荐场景，收益计算参数是假设，不能作为已验证的提效或现金节约。更新介绍时保持这些口径，以及开源底座、平台贡献、客户端能力和模型能力的边界。

## 0.2.18 账号与分组界面

- `utils/accountQuota.ts#supportsAccountQuota` 统一 apikey/bedrock/service_account 配额能力；Create/Edit、用量/容量单元格和账号操作菜单同步支持 Vertex 配额。本地 GPT 双来源额度圆环与子管理员 `useAccountOperatorAccess` 仍保留，不能因额度能力扩大而放宽管理权限。
- `views/admin/AccountsView.vue` 用 `account-filter-values` 保存平台与状态筛选，加载时按平台目录和状态白名单校验；存储不可用时仍可筛选。
- Gemini/Antigravity 分组展示生图开关；服务端按同一开关限制 Gemini 系入口。前端依赖及锁文件同步 DOMPurify 3.4.17 和 follow-redirects 安全版本约束。

## 0.2.17 分组译文与 Gemini 账号

- 管理分组新增 `components/admin/group/GroupI18nField.vue` 编辑名称/描述译文；用户侧分组显示遵循服务端 Accept-Language 本地化。管理编辑仍回传原始字段，不能把展示译文覆盖原名。
- Gemini 创建/编辑支持 Agent Platform (Vertex) 的 API Key 认证、显式缓存说明、模型目录与 thinking 档位；第三方 API Key/Vertex 不套用 AI Studio 模拟额度。保留本地 OpenAI-compatible preset 与 payload/reset 合同。
- 账号恢复内联筛选；分组倍率正数校验、RPM 迟到请求、Select 输入法键盘行为、监控自动刷新、Ops 本地时区/账号名和支付倒计时采用固定上游实现。前端 package/lockfile 相对上一轮无变化。

## 0.2.15 平台清单与账号表单

- `constants/platformCatalog.ts` 读取随应用发布的内置 JSON，平台选项、配额平台、展示名和多协议账号表单从清单派生；`AccountPlatform` 允许后端新登记值，服务端仍负责合法性校验。
- Create/Edit 账号表单使用 provider profile 的模式/协议/端点；OpenCode、Command Code 支持按模型协议集合，Cline 使用通用 API Key 表单。模型白名单、账号用量与定价模型同步按平台能力显示；本地 OpenAI-compatible preset 的 UI、reset、payload 保留。
- 默认额度和用户配额改用全部具体平台；Codex remote model catalog 配置增加 `features.api_key_model_discovery=true`。用量表显示输出 TPS、长上下文提示并保留显式零倍率。
- Vue 升至锁定的 3.5.43，source-map-js override 升级；对话框 Escape 只关闭最上层，disabled 下拉收起，迟到请求与卸载计时器采用上游处理。本地组织/部门筛选的新平台适配边界见 [[security-and-reliability]]。

## 0.2.13 前端同步合同

- `CreateAccountModal.vue`、平台类型和模型白名单接入 TypeSafe/Jev System One；TypeSafe 使用 `https://api.typesafe.ai`、`ts-...` key 占位和 `jev-latest` 白名单，平台切换时保持本地 OpenAI-compatible preset 等旧状态隔离。
- 管理设置新增充值优惠阶梯编辑器，支持按档位 bonus/discount 模式和促销提示；加载时归一化，提交前清洗空行，不能把草稿行直接写入 API。
- API Key/账户和支付页面同步上游排序、优先级快捷调整、Axios 1.20.0 及 locale 文案变化；重叠实现采用上游，本地组织/部门、Token Analysis、Prompt Risk 和权限入口继续保留。

## 0.2.11 前端同步合同

- `ClaudeResetCreditsCell.vue` 增加显式确认的重置按钮，先查询可用次数，再通过 `api/admin/claudeResetCredits.ts` 提交带幂等键的兑换，展示脱敏 outcome 并刷新；不替代本地订阅重置和 GPT 额度展示。
- `UseKeyModal.vue` 的 Codex/Codex WS 配置默认使用 provider 内 `model_catalog_url`（网关 `/v1/models`）；可选本地 `model_catalog_json`，预览响应超过 1 MiB 时切换为文件。预览请求带 `client_version`，认证保留既有模板方式。
- `utils/planType.ts` 统一当前 OpenAI plan 标签和选项（Pro 100/200/500、Business/Edu/Enterprise 等）；账号组件与 `PlatformTypeBadge` 共用此映射。OpenCode 配置与模型白名单增加 GPT-6.1 Sol。

## 0.2.10 前端同步合同

- 管理首页最近使用 Top 12 支持 Token / 实际消费切换，采用上游 `metric` 请求和图表格式化，保留本地有限数值保护、消费榜和旧请求序号隔离。API client 的 `user_ids` 筛选继续供本地选人趋势使用。
- Claude 账号显示按需查询的重置次数/冷却/到期状态；不替代本地 GPT 账号额度页。账号模型白名单阻止覆盖已有非等值映射；Claude Code-only 分组仅展示支持的客户端说明。
- 设置页新增风控白名单用户选择器，API 保存 `cyber_policy_user_allowlist`；本地 Prompt Risk 独立配置不被合并删除，具体适用边界见 [[security-and-reliability]]。

## OpenAI 请求时区

- `CreateAccountModal.vue`、`EditAccountModal.vue` 对 OpenAI 账号显示 `OpenAIRequestTimezoneField.vue`：“启用请求时区改写”开关默认关闭，目标时区选择器随开关禁用但保留已选值（默认 `America/Los_Angeles`），白名单来自 `GET /api/v1/admin/accounts/openai-request-timezones`，后端再次校验。
- 组件只在用户操作时 emit；弹窗记录 touched，只有管理员调整过才写 `extra.openai_request_timezone_rewrite_enabled` 与 `extra.openai_request_timezone`。未调整时新建不写字段（即关闭）、编辑保留 extra 现值、Codex 重导入不覆盖已有账号。
- Spark 影子账号只显示“请在母账号中管理”，提交时删除残留的两个字段（后端拒绝影子写入非 null 值）。
- 全局开关在系统设置 Gateway 标签页 `enable_openai_request_timezone_rewrite`（默认关闭），GET/PUT 与 `SettingsView.vue` form/payload 三端同步。

## 0.2.9 前端同步合同

- 分组模型白名单允许任意位置的 `*`（例如 `gpt-*-codex`）；前端校验与提示随 `groupModelAllowlist.ts` / 后端 glob 合同同步。
- 模型广场展示视频倍率；账号用量条在 idle 状态也展示 reset 倒计时；分组 RPM/倍率弹窗清理异步请求状态。
- Codex 使用说明在 Windows 也使用 `~/` 模型目录路径；CC Switch 导出保留 provider 根端点并规范 usage `/v1` 路径。本地组织/部门报表、Token Analysis 和权限入口不受此次上游 UI 改动影响。


## 部门管理与负责人入口

- 组织负责人复用 `DepartmentsView.vue`（组织选项来自 `/admin/organization/scope` 的 `full_organizations`），负责人任命用 `OrganizationLeaderDialog.vue`，编辑前必须取详情接口的完整授权；管理员在用户编辑中经 `OrganizationScopeDialog.vue` 配置，`admin.organization_manage` 及其捆绑能力在通用权限勾选中锁定、新建用户不提供。`MyDepartmentView.vue` 的未分配选项值为 `unassigned:<组织>`，更新未分配成员必须发送 `expected_department_id: null`。`DepartmentMembersDialog.vue` 只勾选 `manageable` 行（组织负责人的本人、admin、同级、不可托管负责人只读），“选择本页”也跳过，避免整批被后端 403；写入仍按最新权限重新鉴权，列表标记不代表授权。规则见设计 §14 K9–K10。扩展后组织负责人在 `SubscriptionsView.vue` 显示分配按钮，行内延期/撤销/恢复只看服务端 `can_manage`（`canWriteRow`），分配搜索 `searchAssignmentUsers` 固定带 `purpose=assign`；`MyDepartmentView.vue` 可管理行对组织负责人提供重置密码（至少 6 位）和删除用户（`deleteOrganizationUser` 发送成员 CAS，未分配为 null）。

完整管理员部门合同见 `docs/features/organization-department-usage-design-cn.md`；负责人受限成员管理见 `docs/features/department-member-management-design-cn.md`，执行与验证要求见对应 implementation-plan 及 [[ops]]。

- `views/admin/DepartmentsView.vue` 向完整管理员和 `admin.organization_manage` 组织负责人开放；`components/admin/department/` 管理成员、负责人授权和用户页分配。成员 CAS 冲突需刷新再确认；管理员授权保留其他部门，切换全站订阅需显式确认。
- `admin.organization_usage`、`admin.department_subscriptions`、`admin.department_members` 分别控制报表、订阅查询/额度重置、成员管理，共用后端 grants；勾选一个权限不自动授予另外两项。`DepartmentAccessDialog.vue` 的成员管理默认关闭，加载已有账号时从权限集合恢复三项勾选，保存始终发送 `manage_members` 布尔值；member-only 账号重开保存不得隐式增加报表/额度权限。
- `views/admin/MyDepartmentView.vue` 对应 `/admin/my-department`，仅使用 `api/admin/departments.ts` 的五个 `/admin/department-members` 接口。先读 scope，单部门自动选中，无 grants 显示空授权状态并停止循环请求；全部范围仅指已授权部门。选项、名单及添加弹窗以“组织 · 部门名”区分跨组织同名部门。
- 负责人名单包含停用成员；`manageable=false` 的行只读且不显示负责人备注，写操作以服务端可管理标记及归属快照为准。启用按钮仅在 `can_enable=true` 时出现；停用来源区分“负责人停用”和“管理员或系统停用”。停用部门禁止加入，已有可管理成员仍可编辑、启停用或移出。
- 添加成员必须选择一个 active 部门，候选搜索 trim 后至少 2 个 Unicode 字符，每次最多 20 个本组织未分配普通用户；切换部门、改搜索词或关闭弹窗清空候选选择。负责人不调用全站用户/部门管理接口，不提供跨部门转岗、密码、余额、权限或订阅分配操作。
- 编辑只提交变更的 `username/department_note`，不回写旧 `status`；用户名限制为 100 UTF-8 字节，负责人备注为 1000 Unicode 字符，最终由服务端校验。编辑及启停用携带 `expected_department_id/expected_department_version`；加入/移出携带逐成员旧归属和版本。版本冲突必须刷新后重新确认，不自动重放写请求。
- `department_note` 与管理员 `notes` 隔离，负责人界面不读取/提交 `notes`。普通用户和嵌套 DTO 不返回负责人备注。完整管理员在 `UsersView.vue` 的部门列下只读查看备注，状态列标识负责人停用；`UserEditModal.vue` 不增加备注写入字段，完整管理员直达新页面时也只读备注。移出/转岗确认提示负责人备注会清空，账号及订阅保留。
- `UserEditModal.vue` 每次打开/切换先 GET 用户详情和 `admin_access_version`，加载失败禁止保存，忽略迟到结果；仅提交改动字段，角色/权限集合变化时才同时发送两字段与 `expected_admin_access_version`。冲突刷新后手动确认，备注不能覆写旧权限。
- 成员页按错误原因恢复：范围/权限类 403 清空名单、候选、选择和编辑快照，作废在途请求并至多刷新一次 scope；`DEPARTMENT_MEMBER_ENABLE_DENIED` 提示联系管理员并刷新成员状态，不误判为全部授权丢失；`DEPARTMENT_CONFLICT` 关闭旧确认状态后刷新。普通写失败保留编辑草稿并在弹窗内显示错误。
- 读请求捕获各自的 AbortSignal，成功、失败及 finally 都检查取消状态，不能仅依赖传输层取消；切换范围、关闭弹窗及卸载使迟到响应失效。成员写入另以页面上下文版本保护写后副作用，写入期间禁止重复提交、切换范围和关闭确认框。
- 报表先读 `catalog_version` 目录，再并行请求首个 Summary 与 Trend；Summary 建立 canonical `as_of/scope_version`，Trend 与之不一致或失败时每周期最多重拉一次（2026-10-23 起恢复并行）。仅 REPORT_SCOPE_CHANGED 最多重建一次，持续冲突停止。403/范围切换清数据、取消导出并作废迟到响应，空授权不回退全站。
- 订阅重置绑定最新成功列表返回的筛选及 scope_version；加载/失败立即使旧快照失效，不能使用目录版本。单项或按筛选重置返回 403 / `REPORT_SCOPE_CHANGED` 时关闭确认、丢弃快照与幂等键并重载列表，其他失败保留确认以便用同一幂等键重试。组织用量导出沿用页面已建立的 `as_of` 快照，与页面数字一致。负责人姓名不链接全站 usage。
- `utils/departmentErrors.ts` 优先读取业务 `reason`，兼容中间件字符串 `code` 及 Axios/普通错误对象；数字 HTTP code 或普通 409 不能触发报表范围重载。部门停用、跨组织、版本、启用拒绝和全站切换错误分别显示中英文提示。
- Excel 的页面筛选、当前归属、as_of/scope_version 与各分页/Sheet 一致；变化中止。首响应必须有 as_of/scope_version，后续页及 Sheet 严格一致，不回退客户端时间或无版本结果。仅部门权限账号在标准/backend 模式均按“报表 → 订阅 → 我的部门”选择默认登录页，保留显式 redirect 与个人 dashboard。
- 前端专项入口：`views/admin/__tests__/MyDepartmentView.spec.ts`、`components/admin/department/__tests__/DepartmentAccessManageMembers.spec.ts`（锁定）、`DepartmentManagement.spec.ts`、`components/layout/__tests__/AppSidebarDepartmentMembers.spec.ts`、router 的 `subAdminRoutes/feature-access` 以及 utils 的 `adminPermissions/departmentErrors`；中英文 key 由 `i18n/__tests__/localeKeyCompleteness.spec.ts` 检查。测试结果与真实浏览器/部署验收分别记录。

## 0.2.7 合并增量

- 跟随固定上游移除 Codex ticket 设置字段、账号状态展示与类型；原有归档设置、本地 OpenAI-compatible preset 和子管理员权限保留。
- 账号创建、编辑与批量编辑支持显式 `seedance` 能力；默认仍为 chat/embeddings，空选项不隐式启用 Seedance。相关合同集中在 `components/account/README.md`。
- `RiskControlView.vue` 增加 OpenAI / TypeSafe 引擎选择，分别维护 URL/model/keys/proxy/thresholds，测试 key 使用当前草稿引擎；本地 `PromptRiskPanel`、独立保存与风险结果筛选继续保留。
- `PluginsView.vue` 和 API client 增加只读状态通道；竖屏移动端顶栏保留模型广场图标入口。完整 Vitest 的第一父失败与本轮验证见 `docs/upstream-sync/2026-09-20-v0.2.7/review.md`。

## 0.2.6 合并增量

- 管理设置增加 `openai_codex_ticket_enabled`、`openai_codex_ticket_harvest_proxy_url` 与只读 `openai_codex_ticket_harvest_proxy_configured`。读取时代理 URL 留空，仅展示已配置状态；空输入保存保持已有代理，替换时提交完整新 URL。本地请求归档设置、子管理员类型及 auth-source 默认值 fallback 仍保留。
- `AccountUsageCell.vue` / `EditAccountModal.vue` 展示 `codex_turn_tickets` 的模型、ready/blocked、剩余时间；前端不接收票据 state blob，也不从空票据自行推断封禁。
- 用户兑换历史改用分页 API，列表与分页器共用响应总数，旧的不带分页参数调用仍返回数组。订单状态筛选重置页码，payment store 等待既有配置请求，subscriptions store 清理时复位 loading，公告批量已读保留成功项。
- 通用组件吸收上游的独立 dialog title ID、数字页码跳转、代理探测去重；支付输入恢复最后合法文本，退款余额提示比较本次退款金额，TOTP 输入和规范化错误同步。对应新增测试随上游原样合入。

## 0.2.5 合并增量

- OpenCode Go/Zen 账号在 `components/account/credentialsBuilder.ts` 与创建/编辑弹窗维护按模型原生协议规则；本地 OpenAI-compatible provider preset 只在 OpenAI API Key 分支显示，不能被新的 `isMultiProtocolPlatform` base-URL 条件覆盖。对应平台类型、白名单和渠道选项要同时保真。
- `SubscriptionsView.vue` 保留本地组织筛选和按已应用列表筛选范围重置日限，并接入上游选中行的 extend/reset/revoke/restore 批量动作。前者用独立 `resetDailyFiltered` 幂等键，后者用 `bulkAction` 幂等键；子管理员只可执行本地已授权的单条与筛选重置，不展示新增批量管理动作。`App.vue` 保留子管理员权限拒绝后的会话恢复，同时按公开 `subscription_enabled` 开关启停订阅轮询。
- 站点购买模式从公开 `subscription_enabled` 与 `payment_balance_disabled` 派生；管理端设置页单选可写回两者。仅充值时用户订阅路由、侧栏、购买页订阅内容隐藏，但已存订阅计费及管理 API 不由前端开关取消。平台 quota 三档均空时前端不制造有限额假象。

## 0.2.4 合并增量

- `frontend/src/composables/useModelWhitelist.ts` 增加 `gpt-image-2.5-flare` 与 `gpt-image-2.5-sunburst`；日期快照仍由后端账号映射/分组白名单合同控制，前端候选扩展不能替代服务端准入。
- 图片模型与 OAuth Responses 文本主控模型是两套状态：`SUB2API_IMAGES_MAIN_MODEL` 只在后端运行时选择主控，前端图片模型选择和 `/v1/images/*` payload 不应把主控模型当作图片模型提交。

## 技术栈与入口

- Vue 3 + Composition API + TypeScript。
- 构建: Vite 5。
- 状态管理: Pinia。
- 路由: Vue Router 4。
- 样式: TailwindCSS, 全局样式在 `frontend/src/style.css` 和 `frontend/src/styles/`。
- 国际化: `vue-i18n`, 入口 `frontend/src/i18n/index.ts`。
- `frontend/src/i18n/locales/en.ts` / `zh.ts` 已拆分为 `locales/{en,zh}/index.ts` + `common/dashboard/landing/misc` + `admin/*` 域模块; 新增文案应放入对应域模块, 并保留 `localesNoKeyCollision.spec.ts` 的 spread 键冲突守卫。
- 包管理器: pnpm, 不使用 npm/yarn。

## 0.2.3 合并增量

- `GroupsView.vue` 与 `groupModelAllowlist.ts` 采用上游 `model_allowlist` 状态/候选接口，覆盖创建、编辑、模型列表和 gateway 入口；旧 `models-list` helper/测试重叠处按上游实现迁移。MiniMax 平台、Grok media eligibility、账号到期预设、OpenAI mixed catalog/Astra Ultra 与 proxy/backup 管理 UI 同步接入。
- Channel Monitor V2 新增用户排行隐藏设置；`ChannelMonitorView.vue`、设置表单及中英文 locale 保持服务端字段一致。订阅管理页链接到用户用量筛选，账户编辑保留本地 OpenAI-compatible preset、Prompt Metrics/RequestIntercept/Organization Usage/Token Analysis 和并发预设页面。
- 上游新增的 draggable custom-page、支付 Markdown、i18n key 完整性守卫和账号/代理部分更新已合入；本轮未修改上游测试缺失 locale、MiniMax 计数或 Pinia 装配问题。

## 0.2.0 合并增量

- `GroupsView.vue` 仅在 OpenAI/Composite 分组展示“强制 Fast（priority）”和“Fast 免费计费”开关；创建、编辑、复制和 API 类型要同时保真，切换到其他 platform 时必须清空。两个字段是管理策略，不应从普通分组 DTO 推断或展示。
- `ReasoningEffortPolicyFields.vue` 将映射按 `exact|prefix|suffix + model` 范围分组，同一范围可配置多个 from/to pair；全局范围的类型和模型都留空。表单要拒绝重复范围和同范围重复 source，并在设置上限时保真 `downgrade|deny` 超限动作；仅 OpenAI/Composite 可编辑。
- 渠道与 Model Plaza 价格类型新增可空 `cache_write_1h_price`。`PricingEntryCard.vue` / `IntervalRow.vue` 分开编辑 5 分钟和 1 小时 cache-write 价；`SupportedModelChip.vue` 与 `PlazaModelPricingTable.vue` 只在 1h 值存在时增显该档，不得把缺失值当成免费。
- Kimi PayG/Coding 账号现在可在创建、编辑和 adaptive protocol 配置中选择原生 Responses；`credentialsBuilder.ts#cnSupportsNativeResponses` 是 DeepSeek/Kimi 共用的能力判定，Zhipu 仍不显示该选项。Claude Fable 5.1 同步加入模型白名单/preset、Antigravity 状态与用量展示、OpenCode 模型配置。

## 0.2.1 合并增量

- `CreateAccountModal.vue` / `EditAccountModal.vue` 新增可选的上游 request-id 响应头字段，并保留本地 OpenAI-compatible provider preset；OpenAI API Key 账号可切换 URL 生图结果回填 `b64_json`。reset、平台切换和提交 payload 必须分别清理这些状态。
- 分组管理页新增 Codex manifest accounts 配置、pinned account 选择和 GPT-6 Astra/ultrafast 能力展示；账号列表使用 compact DTO 时仍需保留批量选择、凭据脱敏和本地 `sub_admin` 权限边界。
- 用量表格支持上游 request ID 展示/筛选，渠道价格与 reasoning effort 表单继续复用既有 1h cache-write、模型范围和本地并发 preset 合同；重叠模型 catalog 行为采用上游实现。

## 0.1.185 合并增量

- `UseKeyModal.vue` 通过当前 API Key 请求 Codex routed catalog，可下载 `codex-models.json` 并在 `config.toml` 写入 `model_catalog_json`。Unix 默认使用 `~/.codex/codex-models.json`，Windows 使用 `%userprofile%\.codex\codex-models.json`；界面不能从未鉴权的公共模型列表猜测 catalog。获取目录后也不写 `model_reasoning_effort`（本地去掉了上游的这一行）：Codex 会把它当作用户明确选择，之后不再跟随目录默认档位。
- 用量界面优先展示客户端请求的 reasoning effort；管理表格可同时展示策略/模型映射后的 `upstream_reasoning_effort`，普通用户响应不暴露该字段。用户与管理视图都支持 `native_compaction_v2` 三态过滤，并将该维度传入列表、统计、模型分布和 snapshot 请求。
- `UserAllowedGroupsModal.vue` 的公开分组默认仅展示为可用；开启 `restrict_public_groups` 后才允许逐项选择，保存时将选中的公开分组与专属分组一起写入 `allowed_groups`。关闭限制时公开分组恢复全选展示，且不作为额外授权提交。
- 兑换码到期时间按用户本地时区严格解析 `datetime-local`，编辑、复制和展示必须共用 `formatDateTimeLocalInput` 口径，不能将无时区字符串当 UTC 再二次偏移。

## 0.1.183 合并增量

- 账号创建/编辑支持 Kimi、智谱、DeepSeek，统一 provider catalog、颜色和图标；CN 账号可配置 OpenAI/Anthropic/adaptive protocol、base URL preset 与 header overrides。`CreateAccountModal.vue` 仍必须保留本地 OpenAI-compatible provider preset，平台切换时分别重置上游 CN 状态与本地 preset 状态。
- Channel Monitor 表单使用 segmented mode 选择 `probe`、`quota`、`quota_probe`；quota 模式通过可远程搜索的统一 `Select` 关联账号，用户/管理员视图复用 `MonitorQuotaView`。纯 quota 行的模型占位符为 `quota`，展示时必须本地化，不能当作真实模型。
- `/admin/plugins` 及侧边栏入口受 opt-in `plugin_management_enabled` 控制。`PluginsView.vue` 提供 `.s2plugin` 上传、兼容性/签名/运行时状态、rollout、启停/卸载/测试和 sandbox iframe 配置；写操作复用 `useStepUp`，iframe bridge 必须校验 source、token 和 request ID。
- 渠道页新增分时定价与 Fast/Flex multiplier 编辑；Model Plaza 统一通过 `ModelPlazaService` 数据合同，并修正首页/分组展示。账号、渠道、监控等 option set 继续复用 `components/common/Select.vue`，远程搜索必须保留 loading/search 事件合同。
- `UserEditModal.vue` 接入统一 `Select` 后仍保留本地 `sub_admin` 和 `admin_permissions` 精确提交；并发值 `0` 是合法值，不得被 falsy fallback 改写。

## 0.1.177 合并增量

- `GroupsView.vue` 的用量列同时展示服务端配置时区下的今日、昨日和当前保留记录累计费用。`adminAPI.groups.getUsageSummary()` 不再接收浏览器时区参数，响应新增 `yesterday_cost`；前端不得用 `Intl.DateTimeFormat()` 覆盖服务端统计口径。
- OpenAI OAuth 账号的 Codex 指纹收敛默认值改为 `off`。创建、重置和提交都以显式 opt-in 为准：`off` 不写 `extra.codex_fingerprint_mode`，`device/session/full` 必须原样持久化；编辑和批量编辑沿用同一默认，不能再把缺失键解释成 `session`。
- `CreateAccountModal.vue` 继续保留本地 OpenAI-compatible provider preset；它与上游 fingerprint 默认值、remote compaction capability、上游倍率 probe 是独立状态，平台切换和表单 reset 必须分别归零，不能互相覆盖。

## 0.1.176 合并增量

- `GroupsView.vue` 可维护分组逐模型定价与长上下文阶梯开关；定价表单复用 Channel pricing entry/billing mode 合同，视频使用 `video` 按秒模式。修改 groups pricing 时要同步 `groupsImagePricing.ts`、前后端 DTO 和 `frontend/src/components/admin/channel/PricingEntryCard.vue`。
- `UsageView.vue` 的管理列包含 `request_id`, 对旧/新本地列配置都默认隐藏，可从列设置显式开启；`UsageTable.vue` 提供单行 Request ID 复制。本地子管理员链继续通过 `userClickable` 禁止未授权的用户跳转，测试 stub 必须同时声明 `columns` 和 `userClickable`。
- `BackupView.vue` 显示分卷数并按顺序下载各卷；分卷是同一 gzip 字节流的物理切分，必须按 part index 串联后再解压。
- Grok 账号徽章与用量单元格优先读实时 `grok_usage_snapshot`, 并识别 `xbasic`、`supergroklite`、`supergrokplus`、`supergrokheavy` 等 JWT 档位；不应只靠过期的持久化 `plan_type` 判断容量。

## 0.1.171 合并增量

- 登录、注册、OAuth start 和 Passkey 登录可通过 `ActionCaptchaRequestProof` 传动作验证码。腾讯验证码组件为 `TencentCaptchaGate.vue` / `TencentCaptchaGate` 流程, 阿里云组件为 `AliyunCaptchaWidget.vue`; 阿里云 `captchaVerifyParam` 复用 `turnstile_token` 字段, 腾讯使用 `tencent_captcha_ticket` 与 `tencent_captcha_randstr`。
- `authStore.loginWithPasskey(proof?)` 会把动作验证码 proof 传给 `passkeyAPI.login`, 并继续复用 token/session 落盘流程；合并 `frontend/src/stores/auth.ts` 时必须同时保留 `ActionCaptchaRequestProof` 类型和本地 `AdminPermission` / 子管理员权限逻辑。
- `GroupsView.vue` 启用 OpenAI Live 时会调用 `adminAPI.groups.getLiveCapability()`。服务端不支持 Live attestation 时, UI 需要二次确认后才提交 `allow_live=true`; 单测 mock `@/api/admin` 时要补齐该方法, 否则会产生挂载后的 unhandled rejection。

## 0.1.170 合并增量

- OEM 设置新增 `compact_home_enabled`（默认 `false`）, 并随 public settings 返回。`HomeView.vue` 优先渲染 trim 后非空的 `home_content`; 只有内容为空时才按该开关显示内置简洁首页。简洁首页根据认证状态跳转 `/login`、`/dashboard` 或 `/admin/dashboard`。
- `GroupsView.vue` 只为 `openai`、`anthropic`、`gemini`、`grok`、`antigravity` 显示和提交利润控制。辅助逻辑在 `frontend/src/views/admin/groupsProfitControl.ts`, 界面用百分比编辑, API/数据库使用小数；启用时 margin、buffer 均在 `[0,1)` 且和小于 1, 并先拦截 `margin + buffer >= 100%` 与四舍五入后等于 1 的边界；切换到不支持的平台时清零并关闭。
- 所有 API Key 平台账号都可配置 upstream billing probe；启用 `upstream_billing_rate_sync_enabled` 后必须禁用人工 `rate_multiplier` 编辑。只有 OpenAI OAuth 账号显示 `extra.openai_responses_flatten_namespaces` 兼容开关, 缺省保持 namespace 原样。`ModelWhitelistSelector` 等跨平台组件需按 selected platforms 合并候选。
- 账号列表的“选择全部结果”按当前筛选遍历全部页收集 ID；批量删除调用 `POST /api/v1/admin/accounts/batch-delete`, 并按 `success_ids` / `failed_ids` 展示部分成功结果。
- 风险控制页 `RiskControlView.vue` 的内容审核保存与 API Key 测试都支持代理选择：省略表示沿用, `0` 表示强制直连/清除, 正数表示代理 ID。依赖 `ProxySelector` 与 `riskControlAPI` 的 `proxy_id` 字段；代理列表加载失败不能阻断页面其他配置。

## 0.1.168 合并增量

- `/model-plaza` 是公开声明但受 public settings 双门控的页面：`model_plaza_enabled` 控制入口和 API 是否存在, `model_plaza_require_auth` 决定匿名访问是否允许。页面由 `ModelPlazaView.vue` 与 `components/modelPlaza/` 组成, 登录用户从可选 JWT 取得个人倍率；未登录用户只看到可公开分组。
- Passkey client 位于 `frontend/src/api/passkey.ts`, 负责 WebAuthn JSON 编解码和 `navigator.credentials` 调用；`authStore.loginWithPasskey()` 复用正常 token/session 落盘流程。登录页只在服务端开关开启且浏览器支持时显示入口, Profile 的 `ProfilePasskeyCard` 支持注册、重命名和删除。
- `frontend/src/stores/auth.ts` 的合并合同同时包含上游 `passkeyAPI` 和本地 `AdminPermission` / 子管理员权限计算, 两者不能在冲突解决中互相覆盖。

主入口:

- `frontend/src/main.ts`: 初始化主题, Pinia, 注入配置, 首屏标题/favicon, i18n, router, mount。
- `frontend/src/App.vue`: 全局导航进度, RouterView, Toast, AnnouncementPopup, setup 检查, 公共设置加载, branding 热更新和子管理员权限拒绝恢复。

## Vite 构建行为

`frontend/vite.config.ts`:

- `@` 指向 `frontend/src`。
- `vue-i18n` alias 到 runtime 版本, 避免 CSP unsafe-eval。
- dev server 默认端口来自 `VITE_DEV_PORT` 或 `3000`。
- dev proxy 转发 `/api`, `/v1`, `/setup` 到 `VITE_DEV_PROXY_TARGET` 或 `http://localhost:8080`。
- build 输出到 `../backend/internal/web/dist`, 供后端嵌入。
- `html2canvas` 单独输出 `vendor-screenshot` chunk，由表格截图工具动态加载；不得并入首屏共享的 `vendor-misc`。
- dev 模式会尝试从后端 `/api/v1/settings/public` 注入 `window.__APP_CONFIG__`, 并在 HTML 返回前注入安全转义的站点标题/favicon, 模拟生产 embedded HTML 注入行为。默认 favicon 与静态品牌资源已统一为 `/logo.svg`, README 使用 `assets/logo.svg`; 自定义 favicon 只接受相对路径、HTTP(S) 或 `data:image/*`, runtime 统一复用 `frontend/src/utils/branding.ts`。

## 路由与守卫

`frontend/src/router/index.ts` 集中定义路由。

主要分组:

- setup: `/setup`
- public: `/home`, `/login`, `/register`, OAuth callback, `/key-usage`, `/image-gen`, `/legal/:documentId`
- batch image: `/batch-image`(alias `/docs/batch-image`) 使用 `BatchImageGuideView.vue`, 侧栏入口由 `useBatchImageAccess` 按用户/分组能力刷新显示。
- user: `/dashboard`, `/keys`, `/usage`, `/redeem`, `/affiliate`, `/available-channels`, `/profile`, `/subscriptions`, `/purchase`, `/orders`, payment 页面, `/custom/:id`
- admin: `/admin/dashboard`, `/admin/ops`, `/admin/users`, `/admin/groups`, `/admin/channels/*`, `/admin/accounts`, `/admin/audit-logs`, `/admin/settings`, `/admin/risk-control`, `/admin/prompt-audit`, `/admin/request-intercept`, `/admin/usage`, `/admin/organization-usage`, `/admin/token-analysis`, payment admin, affiliate admin

守卫要点:

- 首次导航调用 `authStore.checkAuth()` 恢复 localStorage 会话。
- `requiresAuth` 默认 true, 显式 false 才是公开页。
- `requiresAdmin` 使用 `authStore.canAccessAdmin`; 子管理员路由还必须声明 `meta.adminPermission`, 缺失或不匹配时跳到安全落点。
- `requiresPayment` 依赖 public settings 中的 payment 开关。
- `requiresRiskControl` 依赖 risk control 开关。
- feature route guard 会先等待 `appStore.fetchPublicSettings()`; 只有 settings 已成功加载且开关显式为 `false` 才重定向。加载失败属于未知状态, 不能误判为功能关闭。`app.ts` 用单一 in-flight promise 合并并发 public-settings 请求, force refresh 也不能让旧请求覆盖新结果。
- simple mode 对用户侧受限页面一视同仁, 不能因裸 `sub_admin` 角色绕过。
- backend mode 下完整管理员进入管理总览; 至少有一项权限的子管理员进入首个授权页; 空权限子管理员只能停留在登录页。
- chunk load error 会触发一次页面 reload。
- 页面标题由 `frontend/src/router/title.ts` 的 `resolveRouteDocumentTitle` 统一生成; `CustomPage` 会优先使用公开自定义菜单项或管理员自定义菜单项 label, 语言切换、站点名变化、自定义菜单加载后都会重新解析标题。

## API Client

`frontend/src/api/client.ts`:

- Axios baseURL 由 `frontend/src/api/url.ts#getAPIBaseURL` 统一归一化: `VITE_API_BASE_URL` 或 `/api/v1`, 会去尾斜杠并支持绝对 URL。
- 默认 `withCredentials: true`, timeout 30s。
- 请求拦截:
  - 从 localStorage 读取 `auth_token` 写入 Authorization。
  - 写入 `Accept-Language`。
  - GET 请求追加 `timezone`。
  - 管理端页面请求继续按路径/页面附加 `X-Admin-UI-Request: 1`; allowlist 内的已认证用户 Web API 还会附加 `X-User-UI-Request: 1`, 供 opt-in Server-Timing 确定采集范围。两个 header 都不是授权凭据, 后端仍按认证角色和路径决定是否返回 timing; public payment/webhook、登录和网关请求不加用户标记。
- 响应拦截:
  - 自动解包 `{ code, message, data }`。
  - 401 时使用 `refresh_token` 调 `/auth/refresh`, 并重试原请求。
  - refresh 失败会清理 localStorage 并跳转 `/login`。
- 直连 fetch/WebSocket/setup 等不走 Axios 的请求必须使用 `buildApiUrl` 或 `buildGatewayUrl`, 避免部署在自定义 `VITE_API_BASE_URL` 时仍打到当前 origin; `buildGatewayUrl` 用于 `/setup`, `/api/v1/admin/ops/ws/qps` 等网关根路径。
  - 管理端可观测请求使用 `frontend/src/api/adminUIRequest.ts`, 统一附加 `X-Admin-UI-Request: 1`; 普通用户和第三方请求不要伪造该标记。后端仍会校验已认证 admin role 后才返回 Server-Timing。
  - ops disabled 的 404 会写缓存并跳转设置页。

API 模块分布:

- 用户侧: `frontend/src/api/auth.ts`, `keys.ts`, `usage.ts`, `user.ts`, `redeem.ts`, `payment.ts`, `groups.ts`, `channels.ts`, `totp.ts`, `channelMonitor.ts`。
- 管理侧: `frontend/src/api/admin/**`。
- 统一导出: `frontend/src/api/index.ts` 和 `frontend/src/api/admin/index.ts`。

管理端账号与监控:

- `CreateAccountModal.vue` 的 Grok OAuth 流支持 Web SSO key 批量导入, 每行一个 key, 通过 `adminAPI.grok.createFromSSO` 提交; SSO 模式允许账号名留空, 部分成功时保留失败明细。修改该流程时同步 `OAuthAuthorizationFlow.vue`、`useGrokOAuth.ts`、中英文 `admin/accounts.ts` 和 `CreateAccountModal.spec.ts`。
- `CreateAccountModal.vue` 的 Antigravity 批量 refresh-token 导入会保留管理员原始输入并传给 OAuth 组合逻辑, 不能只传解析后的 credential 结果, 否则手工 refresh token 会在后续流程中丢失。
- OpenAI OAuth/API Key 账号增加 `openai_long_context_billing_enabled` 开关, 默认关闭; Codex session/PAT 导入只有用户实际触碰开关时才覆盖服务端默认, 避免旧导入流程无意开启长上下文计费。
- API Key 账号创建默认提交 `upstream_billing_probe_enabled=true`, 账号创建成功后等待首次 probe 再刷新列表；用户可在创建弹窗关闭该开关。该能力不限 OpenAI 平台, 但非 OpenAI 官方根域账号会由后端标记为 `unsupported`。该状态与本地 compatible provider preset 独立, 两者必须同时进入最终 payload。
- 管理端 OpenAI 分组可通过 `allow_live` 显式开放 Live；前端保存前调用 `/api/v1/admin/groups/live-capability` 检查服务端 attestation 能力, 不支持时必须二次确认, 默认仍关闭。服务端平台和权限校验是最终边界。
- Channel Monitor 支持 Grok provider、模板和筛选; `GrokQuotaProbeCell.vue` 的 Free 配额显示按本地滚动 24 小时 Token 用量估算, 与上游 weekly header 分开展示。
- `AuditLogView.vue` 通过 `frontend/src/api/admin/audit.ts` 查询操作审计; 清空要求现场 TOTP。敏感导出/备份动作复用 `useStepUp.ts` + `TotpStepUpDialog.vue`, 收到 `STEP_UP_REQUIRED` 后取得短期 grant 并重试一次。`SettingsView.vue` 暴露默认关闭的 session binding 与 step-up 开关；关闭已启用的 step-up 本身需要二次验证, 开启前当前管理员必须已配置 TOTP。API Key ACL 的兼容开关开启时还可编辑最多 16 个自定义客户端 IP header；前端做 header token 校验、大小写规范化和去重, 后端仍是最终校验边界。
- `UsersView.vue` 的 `BulkEditUserModal.vue` 调用 `/admin/users/batch-limits`, 可更新选中用户或 `all=true` 全量用户的 concurrency/RPM; 0 必须原样提交, 不能被空值归一化丢失。

## Pinia Store

`frontend/src/stores/`:

- `auth.ts`: 登录, 注册, 2FA, OAuth callback token, refresh token, pending auth session, localStorage 持久化; 角色支持 `admin` / `sub_admin` / `user`, 并提供 `isSubAdmin`、`canAccessAdmin`、`hasAdminPermission`。
- `app.ts`: 全局 UI, theme, public settings, toast, backend mode 等。
- `subscriptions.ts`: 当前用户订阅轮询。
- `announcements.ts`: 公告拉取和已读状态。
- `adminSettings.ts`: 管理端设置缓存。
- `payment.ts`: 支付流程状态。
- `onboarding.ts`: 引导流程状态。
- `imageGen.ts`: 图片生成页全部状态与生成请求(表单/原图列表/结果/历史)。路由切换卸载视图后状态不丢, 进行中的生成在 store 里跑完并经 app store toast 通知。API Key 默认只在内存, 仅用户勾选"记住"后写入 `image-gen-key-v1`(规则见本页"图片生成页动态模型与记住 Key"); 历史用 localStorage key `image-gen-history-v1`, 不得写入 Key; 生成请求与历史的 model 均取发起时的快照。图改图支持多图(`image[]` 最多 16 张, 前端单张 ≤20MB(`MAX_SOURCE_IMAGE_SIZE`), 总量 ≤100MB; 后端 `openAIImageMaxUploadPartSize` 自 `cde6ddfd8` 起为 50MB 且超限直接报错、不再静默截断, 前端上限是否放宽待定, 见 `docs/features/image-gen-design-cn.md` §5)。store 内部从 `./app` 文件模块导入 app store(测试按文件模块 mock, 见 ImageGenView.spec.ts)。原图预览用 `URL.createObjectURL`, 依赖 CSP `img-src` 放行 `blob:`(security_headers.go 的 requiredCSPDirectiveValues 会给旧配置补上)。

`auth.ts` localStorage key:

- `auth_token`
- `auth_user`
- `refresh_token`
- `token_expires_at`
- `pending_auth_session`

## 组件与页面约定

目录:

- `frontend/src/views`: 页面级组件。
- `frontend/src/components`: 业务和通用组件。
- `frontend/src/composables`: 可复用组合逻辑。
- `frontend/src/utils`: 纯工具函数。
- `frontend/src/types`: TS 类型。
- `frontend/src/constants`: 常量。

提示词审计管理端:

- `/admin/prompt-audit` 懒加载 `frontend/src/features/prompt-audit/PromptAuditView.vue`, 并通过 `requiresRiskControl` 与管理端权限守卫。侧栏把既有 Risk Control 与 Prompt Audit 放在 Security Audit 分组中, 本地 `/admin/request-intercept` 仍保持独立入口。
- `frontend/src/features/prompt-audit/api.ts` 维护配置、运行态、节点 probe 和事件删除合同；`components/` 下的 policy、endpoint pool、runtime、event workspace/detail 和 filter-delete dialog 组成页面。筛选删除必须先拿 preview 的 `snapshot_max_id` / `filter_hash`, 再显式确认。
- `blocking_latest_turn_only` 只有在 Prompt Audit 和 blocking 均已启用时才可编辑；配置保存和变更摘要都必须保留该字段, 便于审计阻断范围。
- `RiskControlView.vue` 的内容审核配置和 API Key 测试共用代理语义：`undefined` 不覆盖, `0` 强制直连, 正 ID 使用指定代理；前端控件不可改变后端对这些值的最终校验。
- `frontend/src/views/admin/BackupView.vue` 同时管理备份 S3 与异步生图/图片对象存储。生图卡片可复用备份 S3 的 endpoint/region/credentials 并单独指定 bucket/prefix, 或保存独立凭据；保存即让后端运行时缓存失效、无需重启。两类 S3 保存都必须通过 `backupStepUp.run`, 用户取消 step-up 只结束保存态, 不把取消显示成网络错误。测试连接与读配置使用 `frontend/src/api/admin/backup.ts` 的 `/backups/image-storage` 合同, secret 只显示 configured 状态而不回填明文。
- `frontend/src/views/admin/SettingsView.vue` 的安全设置暴露客户端 IP 兼容开关和有序自定义 header 列表。header 只在兼容模式开启时显示/提交, 前端去重并规范化, 服务端仍负责合法 header 名和最多 16 项的最终校验。
- `SettingsView.vue` 的 Ollama Cloud 自动刷新表单同时提交 `debounce_minutes` 与 `interval_minutes`: 前者表示最后一次模型请求后的安静等待, 后者表示持续请求下的最长等待；隐藏或缺失字段不能把后端已保存值意外清空。
- `SettingsView.vue` 的 Panel API 限流表单读写 `/admin/settings/panel-rate-limit`, 暴露总开关、普通用户 RPM、重查询 RPM、公开 IP RPM 和完整管理员豁免。RPM 为 0 表示该档不限；默认值与最终校验由后端负责, 前端保存成功后回填规范化响应。
- `frontend/src/api/admin/system.ts` 为在线更新与回退单独使用 15 分钟 axios timeout；修改该调用签名时必须同步 `frontend/src/api/__tests__/admin.system.rollback.spec.ts` 的第三参数断言。
- 公告编辑页复用 `AnnouncementPopup.vue` 做预览；preview 关闭只发 `close`, 不调用已读接口。公告铃与弹窗统一加载 `frontend/src/styles/announcement-markdown.css`, Markdown/内嵌 HTML 都先经 DOMPurify 后在同一 `.markdown-body` 规则下渲染。

订阅管理:

- 用户订阅自助日重置已实现：用户页在续费后显示“重置（N）”，每订阅独立计次，组织默认上限 1；用尽显示 0 并禁用。日卡、零用量、无日限或不可用订阅不能自助，管理端原重置不限次。设计见 `docs/features/subscription-self-daily-reset-design-cn.md`，交付证据见 `docs/features/subscription-self-daily-reset-design-cn.md` §14–§15（交付记录已并入），实现审核见 `docs/features/subscription-self-daily-reset-design-cn.md` §16（审核已并入）。审核问题已于 2026-09-23 修复，见交付记录“审核后修复”。
- `useSubscriptionSelfReset.ts` 的 refresh 同时读次数状态和页面列表。刷新期间保留上一份状态，不闪成“—”；只有状态请求失败才清空状态、禁用按钮并显示“状态暂不可用”。列表失败由 `loadSubscriptions` 自己提示 `failedToLoad`，不连带丢弃状态。全局 store 只在重置成功后强制刷新；失败时提示并在下一次 refresh 补刷，切回标签页平时不刷新它。旧响应按代次丢弃，按钮只认 can_reset。
- 操作键首次提交用 getRandomValues 生成，提交前按订阅记入内存和按用户隔离的 sessionStorage（写入失败退回内存，不拒绝提交）。未知结果、401/408/429、处理中/退避都保留原键原日期，并遵守 Retry-After；关闭弹窗或刷新页面后再次打开同一订阅仍沿用原键并提示结果未确认。只有成功或确定性失败才删除，日期变化后作废。不能靠 NO_USAGE 兜底：上限 ≥2 且原请求已提交后又有新用量时，新键会再清零、再扣一次。未确认的键不锁其他订阅。
- 管理订阅页“自助重置设置”只对完整管理员显示；独立 `SubscriptionSelfResetPolicyDialog.vue` 配置三类组织的 0–100 整数、以及 `rollout=off/admin/all`。默认 `admin` 只开放完整管理员，验证后切为 `all`，异常时可切回 `off`。用户页对 `ROLLOUT_DISABLED` 或尚未加载成功的状态不渲染按钮和提示行，灰度期间普通用户看不到该功能。读取失败时显示空白输入框，不填默认值，可重试，也可填满三项后保存覆盖损坏或缺失的配置。

- 管理端订阅页在 `frontend/src/views/admin/SubscriptionsView.vue`。
- 筛选项包含状态、用户、分组、平台、组织及部门；组织内部值为 `xunyou / wsdashi / other`。部门负责人先请求 subscription scope，默认其唯一组织/部门；compact 用户及分组选项限制授权范围，保留原列表排序合同。
- 操作列的“重置配额”调用 `adminAPI.subscriptions.resetQuota(id, { daily: true, weekly: true, monthly: true })`, 会同时归零日/周/月用量。
- 操作列的“重置日限”调用 `adminAPI.subscriptions.resetQuota(id, { daily: true, weekly: false, monthly: false })`, 只归零每日用量, 不修改周/月用量。
- “分配订阅”后的一键重置按钮对完整管理员和持有 `admin.subscriptions` 或 `admin.department_subscriptions` 的子管理员显示。每次列表请求开始时立即使 `status,user_id,group_id,platform,organization,department_id,scope_version` 的 applied snapshot 失效, 只有最新请求成功后才恢复；初次加载、筛选请求在途或失败时按钮均禁用, 避免按旧筛选范围批量重置。打开确认框时复制该快照, 调用 `resetDailyFiltered` 时不携带分页或排序字段；同一确认框失败重试复用 `Idempotency-Key`, 重新打开才生成新键。
- 一键重置成功后关闭确认框并刷新列表, `reset_count > 0` 显示数量, `reset_count = 0` 显示无匹配；失败保留确认框和筛选状态, 请求进行中忽略重复确认。
- 管理端订阅支持撤销/恢复: revoked 订阅在列表中保留历史, 操作列显示 restore; 恢复时后端会按当前过期时间决定 active/expired。用户侧和管理侧订阅卡展示 `expires_at` 剩余时长, one-time daily quota 会使用剩余时长文案。

管理端支付看板:

- `DashboardStats` 的 `today_amount`、`total_amount`、`avg_amount`、daily series 和 payment method amount 都是 `Record<currency, amount>`, `top_users` 也是按币种分组的独立排行。`OrderStatsCards.vue`、`DailyRevenueChart.vue`、`PaymentMethodChart.vue` 和 `TopUsersLeaderboard.vue` 不得把不同 ISO 4217 币种相加；展示顺序按币种码稳定排序并用对应币种格式化。

管理端用量统计:

- `frontend/src/components/admin/usage/UsageStatsCards.vue` 总 token 卡片展示 input/output/cache 总量, cache tooltip 展示缓存创建 token 与缓存命中 token 明细; API 类型在 `frontend/src/api/admin/usage.ts` 暴露 `total_cache_creation_tokens` / `total_cache_read_tokens`。
- `frontend/src/components/admin/usage/UsageTable.vue` 的 IP 地址列可渲染 `IpGeoCell`, 并提供批量获取地区工具栏; `frontend/src/utils/ipGeoLookup.ts` 调用 geojs 单查/批量接口, 跳过内网 IP, 成功结果缓存到 localStorage `sub2api:ip-geo-cache:v1` 24 小时。用户侧 UsageView 复用同一表格事件处理。
- `UsageRequestType`、管理端/用户侧 UsageView、`UsageFilters.vue` 和 `UsageTable.vue` 均包含独立 `live` 类型及绿色 badge；它与 `sync`/`stream`/`ws_v2`/`cyber` 并列, 不应回落为 legacy stream。UsageLog 的可选 `session_id` 只用于筛查客户端会话关联。
- 管理端 UsageView 新增 `UserTokenRanking.vue`, 按筛选条件展示用户 Token 排行; `frontend/src/api/admin/dashboard.ts` 的 `UserBreakdownParams.request_type` 使用 `UsageRequestType`, 后端 `GetUserBreakdown` 通过 `ParseUsageRequestType` 解析, 不能退回普通 number 造成筛选口径漂移。用量表同时展示由 `latencyHealth.ts` 统一计算的延迟健康等级, 修改阈值或列设置时要同步 `UsageView.spec.ts`、`UserTokenRanking.spec.ts` 和 `latencyHealth.spec.ts`。
- `/admin/usage?user_id=` 初始化时会异步读取用户邮箱回显筛选标签；`UsageFilters.vue#getUserSearchRevision` 用 revision 防止迟到 lookup 覆盖用户随后输入或新的 user ID。程序化调用 `setUserKeyword` 也会推进 revision, 修改筛选器 exposed API 时要保留该竞态合同。

管理端组织用量报表:

- 完整设计见 `docs/features/organization-usage-report-design-cn.md`；趋势图见 `docs/features/organization-usage-report-design-cn.md` §4.4、§5.4、§8.5（趋势图设计已并入）。
- 独立页面是 `frontend/src/views/admin/OrganizationUsageView.vue`, 路由 `/admin/organization-usage`; 月报、自然周报和最长 366 天自定义范围统一使用北京时间, 支持授权组织/部门/平台/邮箱筛选、服务端排序分页、范围内组织/部门/平台汇总、用量趋势折线和个人/团队日周月峰值。
- 前端合同在 `frontend/src/api/admin/organizationUsage.ts`（含 `getTrend`）; 页面先读取 scope 目录，再用同一候选 `as_of` 并行发起首个 Summary 与 Trend（首个 Trend 不带 `scope_version`）; Summary 确定查询 `scope_version` 与 canonical `as_of`, Trend 只在两者一致时保留, 否则单次用 Summary 快照重拉; 目录 `catalog_version` 不作为查询版本; 人员翻页/排序只打 Summary 且不打断趋势。正式导出会先固定候选 `as_of`, 再使用 Summary 首响应回显的 canonical `as_of` 继续后续 Summary 与日/周/月分页; `fetchAll` 不调用 trend。该值只固定用量查询上界, 不是密码学签名。
- 趋势粒度由 `inferOrganizationUsageTrendGranularity`（`organizationUsageReport.ts`）按含首尾自然日自动推断; 组件 `OrganizationUsageTrendChart.vue` 使用 Chart.js 双轴（左 Token、右 requests）, 系列为总 Token、各组织总 Token（来自 `points[].organizations`，颜色按组织固定；“其他”仅有用量时画；可见组织不足两个时不画）与请求数，2026-11-08 起不再画输入/输出 Token。`total_tokens` 包含缓存创建和缓存读取两类 Token。
- 人数只改前端展示名：`active_users` 显示为“成员人数”，`used_users` 显示为“活跃人数”，后端统计条件和 API 字段不变。组织内部键/API 筛选值仍为 `xunyou` / `wsdashi` / `other`，页面在 Filters、组织汇总和人员表显示为“迅游”/“速宝”/“其他”。
- Excel 构建在 `frontend/src/utils/organizationUsageReport.ts`, 生成“报表概览、人员汇总、组织汇总、部门汇总、平台汇总、月度明细、周度明细、日度明细”八个 Sheet。人员汇总为筛选范围内全部人员（含零用量成员、组织/部门、费用和日周月峰值），设置列宽与自动筛选，不受页面分页限制。所有数据 Sheet（含新增汇总）合计最多 100,000 行; workbook 构建与 `XLSX.write` 在可终止的 `organizationUsageExport.worker.ts` 中执行, 页面卸载只清理任务, 不显示用户主动取消提示。
- 人员表“每页”前的截图按钮通过 `utils/tableScreenshot.ts` 按需加载 `html2canvas`，下载当前页所有实际人员行及完整宽表列的 PNG，文件名包含日期范围和页码；截图不请求其它分页。空数据/加载中禁用，重复点击防重，分页、查询数据变化或卸载时作废在途截图。
- 页面人员表（`OrganizationUsagePeopleTable.vue`）2026-11-13 起不展示实际成本，原位置改为前端计算的“输入输出比”= `output_tokens / input_tokens × 100%`（一位小数，输入为 0 显示 `-`）；该列服务端排序，`sort_by=output_input_ratio`（`ORGANIZATION_USAGE_SORT_FIELDS`），无比值的行升降序都排最后；`actual_cost` 排序键仍保留但页面不再触发。概览卡片、组织/部门/平台汇总和 Excel 仍含实际成本，响应字段不变。
- 外站汇总水位：Summary 可选字段 `external_sites`（`OrganizationUsageExternalSiteStatus`，无外站同步记录时不返回）经 View 传给 `OrganizationUsageOverview.vue`，在“数据截至”后逐站显示“已汇总至某日（T+1）”；`stale=true` 时改为告警徽标，是否延迟只看后端给的 `stale`，前端不推算。接口不返回失败原因。Excel 报表概览在“数据截至”下一行写“外站汇总截至”，无外站时不写该行。
- 页面组件位于 `frontend/src/components/admin/organization-usage/`; 人员表始终保持宽表横向滚动, 不使用移动端卡片化 DataTable。修改筛选、组织汇总、峰值、趋势或导出交互时同步该目录 README、View/Worker 测试与中英文 `admin/organizationUsage.ts` locale。

管理端 Token Analysis 计费用量趋势:

- 索引状态展示的既有歧义：标签数字是 `archiveFiles.length`（当前目录文件数），不是错误数；`last_error` 为历史粘性错误，仍被 `tokenAnalysisIndexState` 映射为非运行态 `error`，状态卡无条件显示，最近水位仅展示前 5 条。失败合计来自最近更新的 50 个水位，不是本轮/所选日期失败数，历史文件退出窗口会使合计下降。它不能证明本轮执行失败或历史错误恢复；区分当前运行状态与历史失败、展示错误来源及统计范围的建议尚未实施，机制见 `docs/features/token-analysis-design-cn.md` §12–§13（调查结论已并入），页面 8 行与全库 14 行的生产复核见 `docs/features/token-analysis-design-cn.md` §12–§13（调查结论已并入）。

- 页面布局: 顶部筛选卡(共用 `DateRangePicker` + 邮箱/项目/模型/风险分, ID 类与"排行含未关联请求"收在"更多筛选"; 已应用筛选按最近一次提交的快照 `appliedFilters` 显示为可移除标签, 概览/列表/排序翻页续查/趋势/索引触发也都只读该快照, 排序翻页不提交输入框草稿; 已知例外: 索引完成轮询仍调用 `reloadAll` 并提交当前草稿, 待分离提交与刷新入口, 见 `docs/features/token-analysis-request-origin-design-cn.md` §9（审核已并入） 的 P3; 右侧索引状态胶囊与"索引当前范围") → `TokenAnalysisOverview.vue`(5 张 KPI 卡、Token 构成条、风险原因条形列表, 点击条目切换全局 `risk_reason`) → 四个标签页(用户排行+趋势 / 项目 / 请求明细 / 索引与归档)。标签页用 `v-show`, 各列表仍在 `reloadAll` 中一次加载, 计数显示在标签上。数据加载、竞态与索引轮询仍集中在 View, 目录组件只做展示。默认日期取浏览器本地日(与请求 `timezone` 一致), 不用 UTC 日期。
- 请求来源：请求表与抽屉共用 `components/admin/token-analysis/requestOrigin.ts` 校验 v1/v2；v2 的 compaction_resume 为 ai/medium，非法组合/未知版本显示“—”，不从预览或重复数推断。概览、用户/项目排行展示 human_input_count 估算及 title 说明，邮箱筛选同时作用于概览（含计费分母）。明细来源与“最近用户输入”口径不同，机器通知/压缩文本仍可能进入预览。当前实现已复审、未部署；合同见 `docs/features/token-analysis-request-origin-design-cn.md`，验证见 `docs/features/token-analysis-request-origin-design-cn.md` §9、§11（复审已并入）。
- 计费关联展示：`components/admin/token-analysis/usageLink.ts` 读取 `usage_link_status`/`usage_match_method`（旧接口缺字段时按 `usage_log_id`），非 linked 行在请求表与抽屉显示 `—` 和状态标签（未关联计费/请求失败/不计费），说明 Token/费用未知、不代表零消耗；抽屉“计费关联”组显示关联方式、匹配置信度、账单 ID、完成时间、响应状态。请求明细是完整归档视角（服务端忽略 `include_unmatched`），该勾选改名“排行含未关联请求”，只影响排行请求数。来源列为“本次调用来源”，预览列为“最近用户输入”，两者口径不同。筛选卡在风险分旁有来源筛选（全部/人工/AI/尚未识别，参数 `origin`），进入 `appliedFilters` 快照与已应用标签，作用于概览、排行和请求明细；“尚未识别”含未写入来源的旧行，计费趋势不受影响。缺陷与修复见 `docs/features/token-analysis-usage-link-design-cn.md` §1–§2（缺陷调查已并入）、`docs/features/token-analysis-usage-link-design-cn.md`。
- `frontend/src/views/admin/TokenAnalysisView.vue` 的用户排行可跨分页选择最多 5 名存在 `user_id` 的用户; 选择状态保存用户 ID、邮箱和选择顺序, 达到上限后只禁用未选项, 已选项仍可取消。
- 趋势面板调用 `adminAPI.dashboard.getUserUsageTrend`, 数据源是后端 `usage_logs` 计费用量而不是归档摘要。`frontend/src/api/admin/dashboard.ts` 把 `number[]` 序列化为逗号分隔 `user_ids`; 空数组不发送该参数, 避免误进入后端严格选人模式。
- 日粒度按筛选范围生成完整日期轴; 小时粒度只在同一日期可选并生成 24 个北京时间整点。颜色槽位在选中时分配并固定(取消其他用户不重排颜色, `tokenAnalysisFormat.ts` 的亮/暗两套色板已用 dataviz 校验且不含红色), 图上方已选用户标签即图例, 缺失周期补 0, 完全无用量仍渲染零值折线并显示空用量提示。
- 用户/粒度/筛选变化先清空旧点并递增请求序号, 迟到响应不得覆盖最新选择; 错误态在面板内重试。Chart.js 只在 `TokenAnalysisUserTrend.vue` 内注册并复用 `vue-chartjs` 的 `Line`, 不新增全局图表组件或页面路由。
- 回归测试位于 `frontend/src/views/admin/__tests__/TokenAnalysisView.spec.ts` 与 `frontend/src/api/__tests__/admin.dashboard.spec.ts`; 修改选择上限、分页、时间轴或竞态处理时同步中英文 `admin/tokenAnalysis.ts` 文案和这两组测试。

用户侧用量页:

- `frontend/src/views/user/UsageView.vue` 使用 `frontend/src/api/usage.ts#getDashboardSnapshotV2` 拉取 trend/group 图表, `getDashboardModels({ model_source: "requested" })` 拉取请求模型分布, 过滤项与后端共享 `api_key_id`、`group_id`、`model`、`request_type`、`billing_type`、`billing_mode` 和日期范围。
- 本地定制（2026-11-08）：`views/admin/DashboardView.vue`、`views/admin/UsageView.vue`、`views/user/UsageView.vue` 的默认及重置日期范围为浏览器本地“今天”（`getTodayRangeDates`），上游为近 24 小时（昨天..今天）；`DateRangePicker` 仍保留“近24小时”预设。上游合并时保留本地默认值。
- 用户用量页的列显隐持久化 key 为 `user-usage-hidden-columns`; `created_at` 始终可见, 仅 `user_agent` 默认隐藏；已有保存的列显隐设置优先。CSV 导出沿用当前过滤条件, 并按 `billing_mode`/图片请求修正展示计费模式。
- 本地定制（2026-11-11）：用户用量页在 API Key 后增加 `account` 列（文案复用 `admin.usage.account`），默认显示，由 `UsageTable.vue` 的 `#cell-account` 渲染 `row.account?.name`；`UsageLog` 类型带可选 `account{id,name}`。CSV 导出未加该列；账号倍率/账号计费仍只在管理端（`showAccountBilling=false`）。
- `GroupDistributionChart.vue` / `ModelDistributionChart.vue` 可通过 `enableBreakdown=false` 和 `showAccountCost=false` 在用户侧复用, 避免暴露管理端 account cost 或用户拆分下钻。

项目已有组件 README:

- `frontend/src/components/admin/payment/README.md`
- `frontend/src/components/admin/usage/README.md`
- `frontend/src/components/channels/README.md`
- `frontend/src/components/common/README.md`
- `frontend/src/components/layout/README.md`
- `frontend/src/components/user/monitor/README.md`
- `frontend/src/router/README.md`
- `frontend/src/stores/README.md`
- `frontend/src/views/auth/README.md`

修改 `frontend/src/components/` 下模块时, 必须同步更新该模块目录下 README; 缺失则新建。

## 账号与 Key 配置 UI

- `GroupsView.vue` 通过 `groupsReasoningEffort.ts` 的 `supportsReasoningEffortPolicyPlatform` 为 OpenAI、Anthropic 和 Composite 展示 `ReasoningEffortPolicyFields.vue`。表单按平台限制可选等级，按来源等级和模型作用范围判重。
- `GroupsView.vue` 支持创建 `composite` 分组、从具体平台分组复制账号, 并通过 Routes 操作维护 exact/prefix、endpoint、target platform、upstream model、priority 和 enabled。route modal 可 CRUD 并调用 preview 展示 route/detector 来源；API 类型与调用集中在 `frontend/src/api/admin/groups.ts`。具体平台的渠道映射/定价仍按 resolved platform 配置, 不在 composite 层伪造价格。
- `frontend/src/components/account/CreateAccountModal.vue` 和 `EditAccountModal.vue` 维护 OpenAI/Grok 账号创建编辑能力。OpenAI API Key 创建保留本地 compatible provider preset、endpoint capabilities、Responses WebSocket V2 mode、Codex CLI only 和 Claude Code allowlist; Grok API Key 默认 `https://api.x.ai/v1`、占位 `xai-...`。两条分支共享同一个 API Key 容器, 修改条件或 placeholder 时要同时跑 `CreateAccountModal.grok.spec.ts` 与 `credentialsBuilder.spec.ts`。
- OpenAI OAuth 编辑可手动覆盖 `credentials.plan_type`; 仅非 Spark 影子账号生效。空选项表示恢复自动识别, 提交时删除 stale `plan_type`; Plus/Pro/Free 预设之外的 canonical 值要保留。pool mode 的 `pool_mode_retry_count` 默认 3, 前后端都规范化到 `0..10`; 开启时提交规范化值, 关闭时必须和 retry status codes 一起删除。
- `frontend/src/components/keys/UseKeyModal.vue` 生成 Codex/OpenAI/Grok 使用示例。普通 OpenAI Codex 与 WebSocket v2 模板均使用 `model_provider = "OpenAI"` 与 `[model_providers.OpenAI]`。两种模板都支持 Legacy Login(`requires_openai_auth=true`)与 API Key Mode(`requires_openai_auth=false` + `experimental_bearer_token` + `x-openai-actor-authorization`)切换；只有 Legacy Login 额外生成 `auth.json`，API Key Mode 只生成 `config.toml`。修改 provider 名或认证模式时必须同步两种模板和 `UseKeyModal.spec.ts`。Grok 默认页签生成 `~/.grok/config.toml` / `%userprofile%\.grok\config.toml`, provider/model key 统一为 `grok`, 使用网关 API Key、Responses backend 和 `grok-4.5`; OpenCode 使用 `@ai-sdk/openai` 与显式 Grok 模型清单。
- `frontend/src/views/user/KeysView.vue` 的列显隐设置持久化在 localStorage: `api-key-hidden-columns` 与 `api-key-column-settings-version`; `name` 和 `actions` 始终可见。Key 列表支持按当前并发排序并展示 last used IP。编辑 quota exhausted / expired key 时, 只有用户明确改回 active 才提交 `status`, 防止无限额度 key 被误保持耗尽态。
- `frontend/src/views/admin/AccountsView.vue` 支持从 OpenAI OAuth 母账号创建 Spark 影子账号; 影子账号导出时会被排除, 后端返回 `skipped_shadows` 后前端提示。账号 action menu 的 create spark shadow 只应用于可作为母账号的 OpenAI OAuth 账号。
- 账号 action menu 对可复制的静态凭据账号提供一键复制, 调用 `POST /admin/accounts/:id/duplicate`; API client 为同一账号复用 session-scoped `Idempotency-Key`, 只有成功后才清理 key, 让网络重试可恢复同一个副本。复制成功后刷新列表; shadow 与旋转凭据账号不显示该入口。
- `AccountsView.vue` 的 `scheduler_score` 默认隐藏; 前端只在列可见时传 `include_scheduler_score=1`, 避免账号列表默认触发高成本调度分计算。
- `AccountsView.vue` 为 OpenAI API Key 账号展示 `UpstreamBillingRateCell.vue`, 显示账号自动探测状态、全局开关、最近倍率/时间、下次 probe 和 stale 状态, 并支持单个/批量探测；全局周期设置位于 `SettingsView.vue`。`CreateAccountModal.vue` 默认开启新账号自动探测并等待首次 probe, 但继续保留本地 OpenAI-compatible provider preset/base URL/endpoint capability 构建。账号名称仅在上游 URL 可安全解析时提供外链。Stripe 支付 SDK 改为在支付组件内动态 import, 不得重新放回首屏 vendor bundle。
- Ollama Cloud eligible 账号在 `AccountUsageCell.vue` / `OllamaCloudUsageCell.vue` 按模式展示 Legacy 的 5 小时、7 天窗口或 Credits 的月度信用信息；`OllamaCloudUsageSettings.vue` 负责保存/删除 web session、账号级自动刷新和手工刷新。全局开关与 15-1440 分钟间隔位于 `SettingsView.vue`, 默认关闭；UI 不回显 session 明文。
- `PaymentStatusPanel.vue` 在 Alipay precreate 返回 QR/URL 时通过 `alipayDeepLink.ts` 生成支付宝 App/Universal Link, 移动端可直接拉起并保留二维码回退；只允许 `alipay:` 和受信 `https://qr.alipay.com` / `https://render.alipay.com/p/s/i` 目标, 其他值不生成深链。
- `DataTable.vue` 默认仅在桌面行数大于 `virtualizeThreshold`(默认 100)时启用虚拟化, 小列表全量渲染以避免可变行高滚动补偿抖动; 虚拟行高缓存用 `rowKey` 而不是 index。分页/筛选换成不同 row identity 集合时必须清理旧 element/size cache, 仅同一组稳定 row key 或同一批对象的纯重排可复用缓存; duplicate/缺失 key 要保守失效。账号表显式使用阈值 50。修改虚拟化时要保持 mobile 非虚拟化、stable sort 和 exposed virtualizer/swipe selection 合同。
- `Select.vue` 的 teleported dropdown 必须保留 8px viewport padding, `left`/`minWidth`/`maxWidth` 都按当前视口可用宽度收敛；窄屏不能因 200px 首选最小宽度溢出。`GroupOptionItem.vue` 的 description 保留换行、允许任意长词断行并最多显示 3 行。
- `AvailableChannelsTable.vue` 在 `lg` 及以上使用按渠道/platform 分组的 table, 较小视口改为无横向滚动的 channel section；分组 badge、峰值倍率和模型 chip 都必须 `min-w-0`/wrap。`MonitorTimeline.vue` 的 60 个 bar 使用 `flex-1 min-w-0`, 避免窄监控卡被固定最小宽度撑破。
- 用户 Key 列表和管理端 Group 列表可选显示 ID 列, 默认隐藏并沿用各自列设置持久化；新增/调整列时不能覆盖用户现有显隐选择。

## 管理端用户筛选

- `/admin/users` 页面在 `frontend/src/views/admin/UsersView.vue`; 后端 `GET /api/v1/admin/users` 支持 `group_name` 按用户授权分组名模糊过滤, 也支持 `api_key_group_id` 按用户实际拥有的未软删除 API Key 绑定分组精确过滤。
- API Key 分组筛选选项由 `frontend/src/views/admin/apiKeyGroupFilterOptions.ts` 构建, 会包含停用分组, 便于排查仍绑定到停用分组的 key; 分节 header 使用负数 sentinel, 不要改成 `null` 以免 Select key 冲突。
- 管理端创建/编辑用户支持 `user` / `sub_admin` / `admin`; 子管理员权限清单从 `GET /api/v1/admin/permissions/catalog` 获取, 不在弹窗内硬编码。后端服务禁止误删或降级最后一名管理员。角色字段或文案变化要同步 User DTO、两个用户弹窗、列表筛选和角色测试。
- 注册页在强制邀请码关闭但 affiliate 开启时显示可选 `aff_code` 输入；URL/localStorage referral 仍由 `syncAffiliateReferralCode` 预填。强制邀请码开启时只显示原校验输入, 不能同时渲染两个邀请码字段。

## 子管理员菜单与页面

- 权限路由顺序和 backend landing 的最小映射在 `frontend/src/utils/adminPermissions.ts`; 权限目录本身由后端 API 返回。
- `AppSidebar.vue` 为子管理员增加“管理功能”分区, 只显示已授权的订阅管理、组织用量报表、我的部门（`admin.department_members`）、使用记录、Token 分析、账号管理（`admin.accounts_operator`）; 风控、请求拦截、设置和管理员自定义菜单不显示。完整管理员侧栏继续使用部门管理和用户管理，不增加“我的部门”入口；直达新路由仍允许完整管理员。
- 账号页受限模式统一用 `composables/useAccountOperatorAccess.ts` 的 `canManageAccounts`（= 完整管理员）判断：`AccountsView.vue` 隐藏编辑/删除、勾选列与批量栏、数据/工具菜单、回退代理，调度开关只读，优先级纯展示，管理员专用弹窗不挂载，分组/代理改走 `accounts.getFormOptions()`，不读取计费探测设置；行菜单只剩测试连接、统计、重新授权；配额重置/推荐邀请/用量刷新/Claude 兑换/计费探测/代理测试/临时不可调度恢复按钮在组件内隐藏；`CreateAccountModal.vue` 跳过 Web Search 与额度通知设置、TLS 指纹、创建后的模型同步与计费探测。任何越权请求都会经 `admin-permission-denied` 把用户重定向走，新增账号页调用前必须确认已在白名单。
- `AccountsView.vue#loadUpstreamBillingProbeGlobalState` 在加载函数内检查 `canManageAccounts`，覆盖首次加载与手动刷新；只在 `onMounted` 守卫会漏掉刷新按钮。新建表单的时区选项与 Antigravity 默认映射是已放行的只读依赖；切换 Antigravity 或关闭弹窗的 `resetForm` 都可能加载默认映射，不能只核对页面首次加载请求。
- `ReAuthAccountModal.vue` 所有平台（含 Gemini/Antigravity）都用 `applyOAuthCredentials` 落库，不再调用 `PUT /accounts/:id` + `clear-error`。挂载账号页组件的单测需 mock `useAccountOperatorAccess`（返回 `ref(true)` 走管理员路径）。
- Gemini 重新授权已知接口边界（用户决定暂缓）：直接调用 ApplyOAuthCredentials 把 Code Assist 改为 AI Studio 且省略 project_id 时，全 key 合并会保留旧项目，兼容转发仍按非空项目走 Code Assist。当前 `ReAuthAccountModal.vue` 的 Gemini 类型是只读展示、取自原账号，不能描述成用户可在该弹窗直接切换类型。将来开放类型切换时需区分身份字段清理与 model_mapping 等配置保留。证据与首轮表述更正见 `docs/features/sub-admin-accounts-operator-design-cn.md` §9–§10（审核已并入）。
- 分组归属（D13，仅完整管理员）：`GroupsView.vue` 订阅分组创建/编辑弹窗的“所属组织”（`components/admin/group/GroupOrganizationScopeField.vue`）在分组保存成功后另调 `api/admin/groupOrganizationScopes.ts`。归属读取只经 `composables/useGroupOrganizationScopes.ts`：只接收最新请求，`status` 区分加载中/就绪/失败，未知归属不得显示为“未设置所属组织”。编辑快照必须来自弹窗打开后发起并成功的读取（`mark()` < `generation`），之前或失败时禁用该项并提供重试，不能用列表缓存。两步保存只在都成功后提示成功：编辑时归属失败保留弹窗与选择，再次保存重提两步；新建时归属失败关闭弹窗、不重复创建。批量弹窗超过 `GROUP_ORGANIZATION_SCOPE_BATCH_LIMIT`（500，与后端一致）禁止提交，不自动拆批。文案在 `i18n/locales/*/admin/departments.ts` 的 `groupOrganizationScope`。分配弹窗对组织负责人无可分配分组时提示联系管理员，`SUBSCRIPTION_GROUP_SCOPE_DENIED` 映射在 `utils/departmentErrors.ts`。规则见设计 K24–K26，回归在 `GroupsView.organizationScope.spec.ts`。
- 归属列表只在页面加载、刷新按钮（`refreshGroups`）、编辑/批量弹窗打开与归属保存后读取，翻页/筛选/排序不读取。订阅页 `loadGroups` 用 `Promise.allSettled` 让筛选分组与可分配分组各自失败；`assignableGroupsStatus` 为 loading/error 时显示加载/错误与重试，仅 ready 且为空才提示联系管理员（K29）。恢复失败按 `departmentErrorKey` 显示，`SUBSCRIPTION_GROUP_DELETED` → `groupDeleted`。
- `SubscriptionsView.vue` 的 `canAssignSubscriptions` 允许完整管理员、`admin.subscriptions` 子管理员与组织负责人分配（单人/批量）。组织负责人的延期、撤销、恢复按 `canWriteRow` 与服务端 `can_manage` 显示；普通部门负责人只可范围内全量/仅日限重置。选中行批量管理仍仅完整管理员可见。
- 子管理员分配弹窗通过 `/admin/subscriptions/search-users?purpose=assign` 查询 active 未删除的可写对象，通过 `/admin/subscriptions/assignable-groups` 加载启用的订阅分组；只使用 compact DTO，不调用完整用户/分组管理接口。订阅筛选搜索不带 `purpose`，范围负责人仍按可重置对象查询，全站历史筛选使用 usage search（可含已删除用户）。
- `UsageView.vue` 对子管理员隐藏清理和用户余额详情入口, 保留查询、统计、排行、错误详情和导出; `UsageFilters.vue` 只调用 usage compact 账号/分组筛选接口。
- `TokenAnalysisView.vue` 对子管理员隐藏“立即索引”, 保留只读统计、项目、请求输入和索引状态。
- API client 收到 `ADMIN_PERMISSION_DENIED` 会触发用户信息刷新，再由 `resolveAdminPermissionDeniedRecovery` 和 `getAdminLandingPath` 选择仍可访问的默认页；仅部门权限账号可保留在对应管理页。backend 模式无剩余权限时先 logout 再回 `/login`。

## 渠道监控、注册与模型审计 UI

- `/monitor` 仍由 `ChannelStatusView.vue` 承载, 它通过 `utils/featureFlags.ts` 读取 public settings 的 `channel_monitor_enabled` 和 `channel_monitor_mode`。只有功能开启且 mode 为 `v2` 时渲染 `ChannelStatusV2View.vue`; 缺失、非法或 `v1` 都回落 `ChannelStatusV1View.vue`。
- 管理端 `/admin/channels/monitor` 在 `ChannelMonitorView.vue` 同时保留 V2 配置和 legacy V1 页签; 当前 mode 决定默认页签, 但管理员可在 V1 正在运行时先用 `features/channel-monitor-v2/MonitorSettingsPanel.vue` 预配 V2。V2 API client 集中在 `frontend/src/api/channelMonitorV2.ts`, admin 走 `/admin/channel-monitor-v2`, user 走 `/channel-monitor-v2`。
- `ChannelStatusV2View.vue` 不得通过前端重组恢复后端已脱敏的绝对请求/Token/样本/attempt 数。普通用户遵循 `channel_monitor_hide_throughput`, 管理员始终可见 RPM/TPM; 用户排行中只有本人可展示 identity 和 drilldown, 其他行必须使用匿名 label。
- `SettingsView.vue` 的 `channel_monitor_mode`、`channel_monitor_hide_throughput`、`registration_email_domain_quota_enabled` 和 `grok_cross_client_model_map_enabled` 都是 GET→form→PUT 的保真字段。后端 Grok 跨客户端映射默认 true, 而前端本地 form 初值可为 false; 必须等 GET 值覆盖初值后再保存, 并用 settings round-trip 测试防止与本次编辑无关的 true 被静默写成 false。
- `UsageView.vue` 和 CSV 导出同时展示 requested/model、`upstream_model`、`upstream_response_model` 及 mismatch。`upstream_model_mismatch` 筛选是 true/false/不筛选三态; 记录值为 `null` 时展示空白/未观测, 不得归入 false 的“一致”集合。Dashboard trend/models/groups 请求要传递同一筛选值。
- 注册和待完成 OAuth 邮箱页从 public settings 读取 `registration_email_suffix_whitelist` 与 `registration_email_domain_quota_enabled`。额度开启时前端可放行非白名单邮箱提交给后端做权威计数; 后端返回 `EMAIL_DOMAIN_REGISTRATION_LIMIT` 时统一映射为主域额度文案, 不在浏览器端猜测当前账户数。

## GPT 账号额度展示 UI

- 两页延续 Dashboard 风格：标题/说明由 `AppHeader` 按路由 meta 显示，顶部复用 `components/common/MetricTile.vue`。2026-10-28 用户页每组账号改为自适应网格，复用 `components/user/GPTQuotaMeter.vue` 的 `variant="ring"`：SVG 从 12 点固定起点，额度下降时末端逆时针回退，100% 完整无缝、0% 无残点；>30% 绿、≤30% 黄、≤10% 红，中心百分比与文字标签辅助判断，支持深色/减少动态效果。管理页默认 `bar` 保持紧凑条形；分级与窗口可见性仍在 `utils/gptQuota.ts`。5 小时窗口为 null 时隐藏，7 天缺失显示灰色空环/“未提供”，重置到点不假定额度恢复。该视觉修改已通过本地真实组件预览与前端 414 文件/3207 项测试，未部署。
- 管理页交互：设置卡（开关 + 间隔分段按钮）、手动刷新卡（批次进度条/失败分类）、账号表格支持全部/迅游/速宝/需处理筛选与搜索、一键移除失效账号；所有修改在底部固定操作栏统一"保存配置/放弃修改"，无修改时保存禁用，有未保存修改时离开页面或关闭标签页会确认。
- 用户页 `/gpt-quota` 为 `views/user/GPTQuotaView.vue` + `components/user/GPTQuotaColumn.vue`：`md` 以上左迅游右速宝，窄屏单列迅游在前；15 分钟只读轮询，隐藏标签页暂停、恢复可见且间隔已到才补读，卸载时清定时器并 abort 请求；重置倒计时本地 30 秒刷新，到点只显示"已到重置时间，待更新"，不改剩余比例。
- 管理页 `/admin/gpt-quota` 为 `views/admin/GPTQuotaDisplayView.vue`：已选条目（含失去资格条目，可直接移除）、别名、单条刷新、全量刷新与批次计数；候选账号在 `components/admin/gpt-quota/GPTQuotaAccountPickerDialog.vue` 弹窗中分页搜索勾选，打开时默认勾选当前本地选择（含未保存新增），顶部“已选”区列出全部勾选项（含已删除/非 OpenAI OAuth 等候选接口不返回的账号）可直接取消；勾选草稿跨页保留、取消即丢弃；每次打开清空旧列表，加载失败清空条目并显示错误与重试（保留总数和当前页），加载中禁用勾选；弹窗“保存”只改本地选择，点“保存配置”才提交，勾回本次移除的已保存账号恢复服务端别名；保存携带 `expected_version`，409 提示重新读取。批次轮询只刷新服务端条目状态和计数，不覆盖未保存编辑，也不更新编辑基线 `version`（否则会绕过乐观锁）。
- 菜单开关不走 public settings / `featureFlags.ts`：`composables/useGPTQuotaVisibility.ts` 调 `/gpt-quota/status`（`{enabled, iq_test_enabled}`），两个开关分开记录，任一为 true 显示 `/gpt-quota` 菜单；opt-in（未加载或失败隐藏），5 分钟缓存。写入方各写各的：额度页/额度管理保存只调 `setGPTQuotaDisplayVisibility`，降智结果读取/降智配置保存只调 `setGPTIQTestVisibility`；读取期间页面已写入的值不被迟到响应覆盖。文案在 `i18n/locales/{zh,en}/gptQuota.ts`，导航键 `nav.gptQuota` / `nav.gptQuotaDisplay`。

## GPT 降智测试 UI

- 设计：`docs/features/gpt-iq-test-design-cn.md`（§3、§8–§10、§12.1）。API：用户 `api/gptIQTest.ts`（`/gpt-quota/iq-tests`、`/gpt-quota/iq-tests/entries/:id?days=`），管理 `api/admin/gptIQTest.ts`（只用 `/admin/gpt-iq-test*`，组织负责人无权调 `/admin/gpt-quota`）。纯函数（判定配色/文案、原因拼接、趋势格、格式化）在 `utils/gptIQTest.ts`，文案 `i18n/locales/{zh,en}/gptIQTest.ts`。
- 用户侧：`GPTQuotaView.vue` 底部挂 `components/user/GPTIQTestSection.vue`（`GPTIQTestColumn`/`GPTIQTestCard`/`GPTIQTrendStrip`/`GPTIQTestRunsDrawer`）。与额度区共用 15 分钟计时器、隐藏暂停与卸载 abort，但各自请求、各自错误状态，一方失败不影响另一方；额度关闭而降智开启时额度区显示“未开启”，降智区照常显示；降智 `enabled=false` 时整区隐藏。列与卡片顺序、ID 与额度卡片一致。判定配色：normal/connected 绿、suspect 红、failed 橙、其余灰；原因全部由 i18n 拼出，错误类别代码先翻译。卡片点开抽屉按批次分组展示脚本同款表格（Run/回答预览/In/Out/思考/Time(s)/TPS/OK + 汇总行），可展开全文、折叠题面。
- 版本：每组结果的类型、模型、思考强度、次数与题面一律取 `set.revision`（实际执行的版本），不取当前测试项；`set.revision.id` 与当前版本不同时显示“第 N 版”。当前版本优先用公开测试项的 `revision_id`（接口提供时），否则取已加载结果中最新执行的版本（`utils/gptIQTest.ts#gptIQCurrentRevisionIds`，列表页按全部卡片算出后传给卡片与抽屉）。抽屉题面按版本去重；`prompt` 只在测试项当前公开题面时返回。
- 中断：run 状态 `cancelled`/`abandoned` 都显示为“中断”，用灰色说明而非失败色；CaseSet 与批次摘要的 `interrupted` 单独计数（`errors` 不含 abandoned），判定原因 `interrupted` 文案为“测试中断，样本不足”；跳过原因含 `quota_unknown`。趋势只来自定时批次（文案“近 14 天定时测试”），手动复测只在卡片上以“复测 HH:mm”标出。
- 模型输出（预览、全文、题面、错误摘要）一律 `{{ }}` 纯文本 + `whitespace-pre-wrap`，禁止 `v-html`；回归见 `components/user/__tests__/GPTIQTestCard.spec.ts`、`GPTIQTestRunsDrawer.spec.ts`。
- 管理侧 `/admin/gpt-iq-test`（`views/admin/GPTIQTestConfigView.vue`，路由名 `AdminGPTIQTestConfig`）：路由 `adminPermissionsAny: ['admin.gpt_iq_test', 'admin.organization_manage']`，子管理员侧栏同条件显示“降智测试配置”；`utils/adminPermissions.ts` 把 `admin.gpt_iq_test` 落地页放在列表最后（仅有该权限的子管理员在 backend 模式落到本页，组织负责人仍落部门页）。`scope.can_configure=false`（组织负责人未单独持有 `admin.gpt_iq_test`）时设置区整体 `fieldset disabled`、无保存栏，隐藏新建/模板/编辑/删除/重新判分（后端 `templates: []`，写接口 403），手动测试、最近批次与批次详情照常。设置卡保存带 `expected_version`，409 提示重新读取，后台刷新在有未保存修改时不覆盖编辑基线；`run_time` 前端先校验 05:00–11:00。测试项 `components/admin/gpt-iq-test/CaseEditorDialog.vue`（模板预填、题面不 trim、chat 强制 `scoring_mode=none`、PUT/DELETE 带 `expected_version`）；重新判分发送 `{revision_id: 当前版本}`，409 `GPT_IQ_TEST_CASE_CONFLICT` 提示重新读取。`RunPanel.vue` 在页面内选账号（仅 `runnable`）/测试项，空选择不发字段（服务端按范围解析）；执行中每 3 秒轮询 `GET /runs/:id`，`BatchResultTable.vue` 账号 × 测试项 × 第 i 次逐格显示，结束后停止并通知页面刷新；非 full_scope 只对自己发起的手动批次显示取消。批次 `failure_reason`（timeout/stopping/persist_failed）在状态旁显示“超过 90 分钟上限/服务停止/结果写入失败”，最近批次表增加“中断”列；组织负责人的批次元数据（entry_ids、total_calls、计数、triggered_by）由后端按范围投影，前端直接使用，进度分母优先 `visible_total_calls`。
- 前端回归：`composables/__tests__/useGPTQuotaVisibility.spec.ts`、`utils/__tests__/gptIQTest.spec.ts`、`components/user/__tests__/GPTIQTestCard.spec.ts`、`GPTIQTestRunsDrawer.spec.ts`（执行版本与版本标记）、`views/user/__tests__/GPTQuotaView.spec.ts`、`views/admin/__tests__/GPTIQTestConfigView.spec.ts`、`components/admin/gpt-iq-test/__tests__/RunPanel.spec.ts`、`components/layout/__tests__/AppSidebarGPTIQTest.spec.ts`、router `subAdminRoutes/feature-access`、`utils/__tests__/adminPermissions.spec.ts`。未做真实浏览器/后端联调验收。

## Grok 与 Codex 管理端 UI

- Grok 平台已加入前端 platform 类型: `frontend/src/types/index.ts`, `frontend/src/api/admin/settings.ts`, `frontend/src/api/admin/users.ts`, `frontend/src/utils/platformColors.ts`, `PlatformIcon.vue`, `PlatformTypeBadge.vue`。
- Grok OAuth 管理 API 在 `frontend/src/api/admin/grok.ts`, 组合逻辑在 `frontend/src/composables/useGrokOAuth.ts`; `CreateAccountModal.vue` 和 `ReAuthAccountModal.vue` 复用 OAuth 授权流, 支持授权码、refresh token 校验和 OAuth credentials 构建。
- 邮箱密码授权入口必须先请求 `/admin/grok/oauth/capabilities`; 只在 `password_auth_enabled=true` 时显示, capability 请求失败时 fail-closed。前端只把 `email----password` 传给当次授权 API, `buildCredentials` 不得保存密码或 raw SSO; 二次认证只可预填邮箱, 密码由管理员重新输入。
- `EditAccountModal.vue` 只为 Grok OAuth 账号显示“客户端工具缓存”开关, 持久化到 `extra.grok_client_tool_cache_enabled`; 缺失值在表单中显示为开启并在保存时显式落布尔值。后端只有已确认 Free OAuth 的缺失值默认开启, paid/API Key/unknown 保持 fail-closed；其他账号不显示也不提交该开关。
- Grok 账号配额展示在 `AccountUsageCell.vue`; `GrokQuotaProbeCell.vue` 提供主动 probe, 只对 `platform === "grok" && type === "oauth"` 显示。xAI 不支持 reset 时前端显示 reset unsupported。账号测试 modal 使用 `buildApiUrl` 请求 `/admin/accounts/:id/test`, Grok OAuth 测试会走 xAI Responses 流。
- `useModelWhitelist.ts` 为 Grok 维护模型候选和常用映射 preset; 修改 Grok 模型名时要同步白名单 selector、平台颜色和 i18n 文案。
- Grok media 已接入 images/videos 路由后, 前端平台图标、颜色、Grok quota unknown/reset unsupported 文案要与后端 `allow_image_generation` gate 保持一致; 旧 Grok group 由后端 migration 自动回填图片能力。
- `GroupsView.vue` 的 Grok media 定价把图片与视频控制分离: 视频支持独立倍率以及 480p/720p/1080p 每秒单价, 表单归一化集中在 `groupsImagePricing.ts`; 不要把视频价格回填为图片价格。
- `GroupsView.vue` 还维护 Grok 模型族视频价 `video_model_prices`、搜索价 `search_price_per_1k` 和 Voice 价 `audio_realtime_price_per_min` / `audio_tts_price_per_million_chars` / `audio_stt_price_per_hour`。这些可空字段必须区分 NULL（代码默认价）、0（显式免费）和正数（分组覆盖价）; 创建、编辑、复制和 API 类型需同步。
- OpenAI `codex_cli_only` 管理端新增全局 engine fingerprint signals 与 app-server 开关, 设置页入口在 `SettingsView.vue` + `codexFingerprintSignals.ts`; 账号创建/编辑/批量编辑里有账号级 `codex_cli_only_allow_app_server` 开关。
- OpenAI Fast/Flex policy 规则支持 `user_ids`; 设置页使用 `OpenAIFastPolicyUserSelector.vue` 按邮箱/ID 搜索并保留已删除用户的可识别标签, API 类型在 `frontend/src/api/admin/settings.ts`。新增文案必须同时补 `locales/en/admin/settings.ts` 与 `locales/zh/admin/settings.ts`, 并通过 `openaiFastPolicyLocales.spec.ts`。
- `VersionBadge.vue` 展示当前版本及最近 3 个历史版本, 管理员可通过 `frontend/src/api/admin/system.ts` 查询/触发在线回退; 回退按钮必须保留确认、运行状态和失败提示, 不能只改前端版本文本。
- Dashboard、Group/Model distribution 图表使用 `toFiniteNumber` 兜底, 避免后端返回字符串、null 或 NaN 时污染图表排序和格式化。`DataTable` sortable 表头使用双三角指示和 `aria-sort`, 修改排序 UI 时要保持可访问性语义。
- 日期筛选默认值必须通过 `frontend/src/utils/format.ts#formatDateLocalInput` 以本地年月日生成 `YYYY-MM-DD`, 不使用 UTC `toISOString().slice(0, 10)`; 用户 Dashboard 与 KeyUsageView 共用该 helper, 避免 UTC 正偏移时日期范围少一天。

## 测试与质量

`frontend/package.json`:

- `pnpm run build`: `vue-tsc -b && vite build`
- `pnpm run lint:check`: ESLint 检查。
- `pnpm run typecheck`: `vue-tsc --noEmit`
- `pnpm run test:run`: Vitest。
- locale message compile 测试直接使用 `@intlify/message-compiler@11.4.25`; 该依赖已在 `devDependencies` 和 `pnpm-lock.yaml` 显式声明。

`frontend/vitest.config.ts`:

- jsdom 环境。
- setup file: `src/__tests__/setup.ts`。
- include: `src/**/*.{test,spec}.{js,ts,jsx,tsx}`。
- 覆盖率阈值全局 80%。

根 Makefile 的 `test-frontend` 会运行 lint, typecheck 和 critical vitest 列表。

## 相关页面

- [[README]]
- [[backend]]
- [[frontend]]
- [[ops]]
- [[data-and-domain]]
- [[security-and-reliability]]
- [[ai-workflow]]
