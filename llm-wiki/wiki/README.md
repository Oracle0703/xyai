# Sub2API llm-wiki 基线

## 上游同步 0.2.33

非生图安全拒绝计次与密码找回见 [安全](security-and-reliability.md)，独立搜索并发与 Antigravity 传输变化见 [运维](ops.md)，签名思考与 Persistent 见 [后端](backend.md)，Gemini 查询计费及 8K 迁移见 [计费](data-and-domain.md)，后台变化见 [前端](frontend.md)。[合并审核](../../docs/upstream-sync/2026-12-27-v0.2.33/review.md)

## 上游同步 0.2.32

Claude 5.6、组合分组选号失败响应与 OpenAI 透传见 [backend](backend.md)，兜底价格变化见 [计费](data-and-domain.md)，MiniMax 国内站见 [ops](ops.md)，错误规则范围见 [security](security-and-reliability.md)，用量分页与登录会话见 [frontend](frontend.md)。[合并审核](../../docs/upstream-sync/2026-12-22-v0.2.32/review.md)

## 上游同步 0.2.31

Unix 热重载及生图结果有效期见 [ops](ops.md)，Gemini Interactions、视频中继与错误码见 [backend](backend.md)，风控日志原文与摘要长度见 [security](security-and-reliability.md)，8K 与倍率变化见 [计费](data-and-domain.md)，管理界面见 [frontend](frontend.md)。[合并审核](../../docs/upstream-sync/2026-12-21-v0.2.31/review.md)

## OpenAI 视频文件与 Codex 缓存

视频读取的部署开关及实例亲和见 [ops](ops.md)，接口和缓存前缀见 [backend](backend.md)，逐轮结算见 [data-and-domain](data-and-domain.md)。同版本起非流式请求在客户端断开后默认续跑并计费，开关与并发占用见 [ops](ops.md#非流式请求断开后续跑)。[v0.2.30 合并审核](../../docs/upstream-sync/2026-12-17-v0.2.30/review.md)

## GPT-6.3 Astra 本地推理强度

用户请求 `gpt-6.3-astra` 或其等价拼写和已知档位后缀，且实际仍发往该型号时，未指定时使用当前档位，更高的降到该档，更低的保留（none、minimal 最高按 medium）。当前档位先取分组的 Astra 专属映射，再取后台全局设置，默认 medium，全局可选“关闭（不限制）”，见[全局档位与分组档位](../../docs/features/openai-astra-reasoning-effort-design-cn.md#全局档位与分组档位)。分组上限优先，minimal 上限不兼容。映射只约束用户明确写的档位，硬性限制要把分组上限设到想要的档位。默认配置上线也会让没选过档位的 Codex 用户从 low 升到 medium，上线前及调高全局档位前须做[分组检查](../../docs/features/openai-astra-reasoning-effort-design-cn.md#上线与调档前检查)。线上异常可[按实例立即停用或恢复旧程序](../../docs/features/openai-astra-reasoning-effort-design-cn.md#线上紧急回退)。详见 [backend](backend.md#gpt-63-astra-与推理等级)、[功能文档](../../docs/features/openai-astra-reasoning-effort-design-cn.md) 和 [上游合并检查](../../docs/upstream-sync/playbook.md#验证清单)。

## 上游同步 0.2.29（已随 `21a33d86c` 合入 main）

GPT-6.3 Astra 的请求转换、模型映射与分组策略见 [backend](backend.md)。中转账号计费和自动用卡窗口见 [data-and-domain](data-and-domain.md)，表单行为见 [frontend](frontend.md)，冷却与拒绝规则见 [security-and-reliability](security-and-reliability.md)，Go 工具链见 [ops](ops.md)。[本轮审核](../../docs/upstream-sync/2026-12-14-v0.2.29/review.md)

## 上游同步 0.2.28（已随 `fef7adf5c` 合入 main）

Composite 跨平台账号池与 Gemini 会话回放见 backend，Ollama Cloud 模式、定价与迁移见 data-and-domain，请求压缩与 Simple 分组隔离见 ops。自定义 Key 错误码、WebSocket 续链及 Claude 缓存计费的客户端变化见[本轮审核](../../docs/upstream-sync/2026-12-07-v0.2.28/review.md)。

## 上游同步 0.2.27（已随 `a800c3df1` 合入本地 main）

内容审核排除账户与 Prompt Risk 的入口顺序、Codex 独立上下文、`Retry-After` 下发规则见 security-and-reliability 与 backend，`gateway.retry_after_max_seconds` 见 ops。[本轮审核](../../docs/upstream-sync/2026-12-03-v0.2.27/review.md)

## 上游同步 0.2.26（已随 `2dca63e95` 合入本地 main）

Responses 工具请求的账号切换、风控队列和用量中显示的响应模型见 backend、security-and-reliability 与 data-and-domain。代理下拉框的角色边界见 frontend，Antigravity 流式摘要开关见 ops。[本轮审核](../../docs/upstream-sync/2026-11-28-v0.2.26/review.md)

## 上游同步 0.2.25（已合入本地 main）

账号分组同步、请求头身份变量和 OpenAI 结构化错误透传的运行约束见 backend、frontend、data-and-domain 与 security-and-reliability。基线、冲突裁决及验证见[本轮审核](../../docs/upstream-sync/2026-11-24-v0.2.25/review.md)。

## 上游同步 0.2.24（已随 `b1a869303` 合入本地 main）

- 本地 `main@80034d8eb`、上游 `Wei-Shaw/sub2api main@328db26f4`，分支 `feature/hy/10238_merge_sub2api_224`。冲突裁决、本地功能与测试结果见 [本轮审核](../../docs/upstream-sync/2026-11-23-v0.2.24/review.md)。
- 网关歧义检查、独立上下文和模型调度见 backend/security，搜索计费与默认配额见 data-and-domain，账号窗口与刷新见 frontend。
- 上轮 0.2.23 合并提交 `885472202` 已在本地 main 历史中。[0.2.23 审核](../../docs/upstream-sync/2026-11-18-v0.2.23/review.md)

## 0.2.22 同步（已合入本地 main）

- 2026-11-17 从本地 `main@be6d173ef` 创建 `feature/hy/10235_merge_sub2api_222`，`--no-commit` 固定合入 `Wei-Shaw/sub2api main@15871f904056f548dd874a1d069ffc6cdf777b78`（0.2.22），已由合并提交 `d8dab5fad236a73a22f9701094931c85f7d08ca0` 纳入本地 main。范围、冲突裁决与验证唯一入口：`docs/upstream-sync/2026-11-17-v0.2.22/review.md`。保留本地独有功能，功能重叠采用上游，仅解决冲突，不修上游 bug。
- 本地 cherry-pick 过的上游 PR：#8759 上游已合入，结果与上游一致；#8680 上游关闭未合入、改合 #8769，两者只部分重叠：上游识别的 Codex 独立上下文采用上游“改写为 user message”，上游未覆盖的生产者保留 #8680 的原样转发（`handler/openai_standalone_context.go`，0.2.22 时 7 个；`agent/browser_tabs` 于 0.2.27 交给上游，现行清单见 backend/security）；#8829、#8793 仍未合并，本地 Antigravity Dual-use 句删除与客户端身份改写保留。
- 现行合同：分组强制 Ultrafast、passthrough 按模型筛选、工具 schema Python `re` 规则见 backend；分组日汇总非阻塞重建、保留下界与本地组织日汇总分区标脏见 security/data；Go 1.27.4、两个 251 迁移与 `concurrency.ping_interval=0` 见 ops。

## 0.2.21 同步（已合入 main）

- 基于本地 main 创建 `feature/hy/10234_merge_sub2api_221`，固定合入用户指定的上游提交；合并提交 `57d88abbc` 已经 PR #52 合入 main。范围、冲突裁决与验证唯一入口：`docs/upstream-sync/2026-11-11-v0.2.21/review.md`。保留本地独有功能，采用上游新增行为，仅解决合并冲突，不独立修复上游 bug。
- 2026-11-15 在 0.2.21 之上单独 cherry-pick 上游当时未合并的 PR [#8759](https://github.com/Wei-Shaw/sub2api/pull/8759) head `8480cb0cd95710de66052dabf364f6e62d267f0f`（Antigravity/Gemini 工具 schema `items` 与所选 type 对齐，规则见 backend）。PR base `530c5e3a4` 比 0.2.21 多一个 README 赞助商提交，未带入；记录见 `docs/upstream-sync/merge-log.md`。 0.2.22 已由上游合入，内容一致。
- 同日同样方式 cherry-pick 上游 PR [#8680](https://github.com/Wei-Shaw/sub2api/pull/8680) 的 3 个提交（Codex 独立上下文原样转发）；上游 2026-11-16 关闭该 PR、改合 #8769，0.2.22 合并后重叠部分改用上游改写、其余保留，现行规则见 backend/security。
- 同日同样方式 cherry-pick 上游未合并 PR [#8829](https://github.com/Wei-Shaw/sub2api/pull/8829)（head `297a2122701c853602294fb4b524327514171404`，同一 base）：Antigravity system 文本删除会触发上游假 429 的 Dual-use 句，新增可选环境变量 `SUB2API_ANTIGRAVITY_STRIP_PATTERNS`，规则见 backend/ops。
- 同日在分支 `fix/antigravity-client-identity-429` cherry-pick 上游未合并 PR [#8793](https://github.com/Wei-Shaw/sub2api/pull/8793)（Pi 身份句，head `7478a34e7f660f855edf0f02b2a35b7f4073d59e`，同一 base），并新增本地通用客户端身份改写（Cline、OpenCode 等，可选环境变量 `SUB2API_ANTIGRAVITY_IDENTITY_NAMES`）。起因是部署 #8829 后生产 Cline 请求经 Antigravity 仍稳定 429，规则与实测依据见 backend/ops。
- 0.2.21 合同：缓存 30m/12h 分项与计费见 backend/data，刷新令牌原子消费与 WS 重放边界见 security，请求体自适应内存预算见 ops，账号刷新/设置保存/价格展示见 frontend。上一轮 0.2.20 已经 PR #49 合入 main，历史过程见其 review。

## 0.2.19 同步（已合入 main）

- 2026-10-29 在原仓库从本地 `main@eb34cc973ef99e9e20b9c6f8e7f4936a0551cd11` 创建 `feature/hy/10225_merge_sub2api_219`，固定合入 `Wei-Shaw/sub2api main@a9240d5016c226b341242a8c54a01a8605cbbc72`（0.2.19）。合并提交 `ecd61d8d0` 已经 `70e90d706` 合入 main（2026-10-30，2026-11-04 核对）。
- 71 commits / 259 上游路径，8 个文本冲突、46 个双方修改路径；保留本地独有功能，重叠 DeepSeek 缓存字段采用上游。仅解决文本和必要语义冲突，不修复上游 bug。审核、失败归属及验证边界见 `docs/upstream-sync/2026-10-29-v0.2.19/review.md`。

## 0.2.18 同步（已创建合并提交）

- 用户已确认提交与推送；合并提交 `93555b6290bba23c6d40547b47b539218a8f7a39` 位于 `feature/hy/10224_merge_sub2api_218`，现已包含于本地 main。测试失败与覆盖边界仍见本轮审核报告。
- 2026-10-28 从本地 `main@b3940712d7c7d6c1b7a7550fa661583363a3423f` 创建 `feature/hy/10224_merge_sub2api_218`，固定合入 `Wei-Shaw/sub2api main@5c185c5c5d4f5e409e2139806e0964ae944e03e8`（0.2.18）；不跟随其后的 upstream/main。
- 无文本冲突，重点复核双方改动的 19 个路径；本地功能保留，重叠的 PR #8139 已由上游正式纳入，不重复应用。仅做合并，不额外修复上游 bug。审核与验证入口：`docs/upstream-sync/2026-10-28-v0.2.18/review.md`。

## 多站点组织用量跨站汇总（2026-12-04 已上线）

- 118 与 124 是两套独立站点；124 的用量按日（T+1）汇总进 118 的外站日汇总表，只在组织用量报表合并展示，人员由 118 单向同步到 124。唯一设计与上线文档：`docs/features/multi-node-usage-sync-design-cn.md`。
- 合并 SQL 与水位见 backend“管理端组织用量报表”，表与口径见 data-and-domain，页面与 Excel 水位见 frontend，受限函数与信任边界见 security-and-reliability“多站点用量与人员同步边界”，脚本、定时任务与验证见 ops“多站点用量与人员同步”。

## 受限账号运维入口

- `feature/hy/10220_sub_admin_accounts` 新增子管理员权限 `admin.accounts_operator`：可全量查看 `/admin/accounts`，只能新增、测试连接、重新授权；在用户管理里给 `sub_admin` 勾选即可，可多人。子管理员造成的新增/重新授权/测试后状态变化会邮件通知固定收件人。设计与决策见 `docs/features/sub-admin-accounts-operator-design-cn.md`，运行合同见 security/backend/frontend 子管理员章节。
- 2026-10-25 两个 P1 修复已复核：子管理员导入命中已有账号一律跳过，单条/批量用量不直接清错误，Grok 额度探测不清限流；四包 Go 专项及 16 个独立角色/参数/并发场景通过。Gemini OAuth 类型变更的接口残留问题按用户决定暂缓，当前弹窗类型只读。记录见 `docs/features/sub-admin-accounts-operator-design-cn.md` §9–§10（审核已并入）；尚未完成生产/真实 SMTP/浏览器端到端验收。

## 部门功能入口

- `feature/hy/10207_department_usage` 已完成独立部门管理、多平台报表和受限额度重置；S1–S6 复核修正及 RV1–RV8 本机隔离验收完成。负责人仍不能分配订阅。
- `catalog_version`（目录）、`admin_access_version`（角色/权限/grant）、`scope_version`（实际查询范围）明确分离；统一 CAS、降级/软删除清授权、SQL 分页/批量统计及候选成员锁已实现。
- 唯一文档 `docs/features/organization-department-usage-design-cn.md`：设计、初始化/回退、实施要求（原 S1–S6 任务卡）、RV1–RV8 验收与性能（§11）、易错点（§14）、状态（§15）；原实施方案、审核与验收证据目录已并入并移出仓库。
- 2026-09-21 代码精简与复审见 `docs/features/organization-department-usage-design-cn.md` §14 K8–K12（审核已并入）：必需权限详情接口、统一查询校验、授权增量锁、顺序报表请求和严格导出快照。
- 同日实现审核见 `docs/features/organization-department-usage-design-cn.md` §11.2、§15（审核已并入）：无跨组织/跨部门越权或回退全站；剩余订阅进度错误改写、组织用量分页溢出、SetAccess 省略 department_ids 不清 grant，2026-11-03 已在 `hotfix/hy/0000_department_review_followups` 修复（同时收窄子管理员订阅字段、停用分组禁止新建订阅，按 2026-11-03 未合并分支复审的用户裁定）。
- 部门分支现已合入本地 main（`273b76c3558e2f3a63d35d851e0e9783f7a66adb`）；部署状态不在本轮验证范围。创建时间上界、SQL 内摘要两个备选未启用。运行合同见 backend/frontend/data/security，验证入口见 ops。
- 2026-10-29 `feature/hy/10226_department_member_management` 已实现独立权限 `admin.department_members` 与「我的部门」页：限授权部门的普通成员，可加入同组织未分配用户、移出、改用户名/负责人备注和启停用；无 grants 拒绝，只能恢复负责人停用的成员。migration 261 增加 `disabled_source`、独立 `department_note`（1000 Unicode 字符，归属变化清空并审计）；管理员备注不披露，负责人备注对管理员只读。设计：`docs/features/department-member-management-design-cn.md`；固定接口、分阶段门禁与锁定测试基线 `a058b81c6`：`docs/features/department-member-management-design-cn.md` §4.4、§9（任务卡已并入）。运行合同见 backend/frontend/data/security 部门章节，验证入口见 ops。2026-10-29 已通过实现复核（`8060a1e91`…`5e6c1ee55`，结论见设计第 13 节）；2026-11-03 已核对当前 `main@3c75444f1` 包含成员管理实现，历史“未合回 main”状态不再适用；本轮未核验部署。
- 组织负责人（2026-11-03 设计，D1–D8 用户确认；2026-11-04 设计两轮审核、实现两轮复核均通过）：`sub_admin` + `admin.organization_manage` + `organization_access_grants`（migration 262，仅 xunyou/wsdashi），范围按组织动态计算（含未分配），可建/维护本组织部门、任命/调整/撤销可托管部门负责人（撤销即降回 user），新增 `organization_manager` 停用等级；组织授权与部门授权互斥，范围按操作者类型二选一不取并集。首版已合入 main。2026-11-05 扩展 D9–D12 已在 `feature/hy/10229_organization_leader_powers` 实现（K19/P1 与 K20/P2 已独立复核通过；K21/P1 权限替换边界也已独立复核通过；未合入 main、未部署，浏览器验收未做），取代首版 D5：组织负责人可重置本组织所有人（含 admin 与本人）、部门负责人可重置本人与部门全部非 admin 成员；组织负责人可为本人/普通用户/可托管负责人分配、延期、撤销、恢复订阅，可重置本组织普通用户密码、删除普通用户（`/admin/organization/users/*`，不开放 `/admin/users*`）。唯一文档 `docs/features/organization-leader-design-cn.md`：规则、接口、代码地图、易错点（§14）、验证命令与结果（§15）都在其中，审核原文已并入、不再保留。2026-11-06 核对：扩展（10229）已合入 main。
- 分组归属组织（D13，2026-11-06 用户确认）：`feature/hy/10230_group_organization_scope` 新增 migration 263 `group_organization_scopes` 与 264（分组离开订阅型时清空归属），订阅分组可归属迅游/速宝一个或多个；组织负责人只能分配、延期、撤销、恢复归属其组织的分组，未设归属的存量分组默认只有管理员可分配；分组页支持创建/编辑时设置与批量设置。实施全量测试通过；2026-11-06 独立审核的 PG 81 + 3 个边界用例、前端专项与构建通过，审核提出的归属快照乱序/读取失败（K24）、部分保存失败反馈（K25）两个 P2 与批量超 500（K26）P3 已修复并补回归，修复未再独立复核。未合入 main。2026-11-08 代码审核的 7 项（K27–K29）已修复。规则与验证边界见设计 §1.2、§4.8、K22–K29、§15。

## 图片生成页入口

- 2026-11-02 `feature/hy/10227_image_gen_upgrade` 已实现 `/image-gen` 动态模型、手动模型、模型偏好与显式记住 Key；未改后端。唯一文档 `docs/features/image-gen-design-cn.md`（已并入首版整页工具、状态持久化/多图输入设计与交叉复核结论）：交互规则见 §7、§9，易错点（R1 错误回显 Key、R2 删除失败可重试、U1 自动填充风险等）见 §14，验证与未完成的浏览器/真实 Key/Grok/Gemini 兼容验证见 §16–§17。运行合同入口仍见 frontend/security/ops。

## OpenAI 请求时区改写入口

- `feature/hy/10212_sub4api_request_locale`（2026-09-30 提测）于 2026-11-06 合入 main：全局 `enable_openai_request_timezone_rewrite` 与账号 `extra.openai_request_timezone_rewrite_enabled` 同时开启才改写 OpenAI Responses/WS 请求中的时区，默认全关。合同见 backend「OpenAI 请求时区与语言」，界面见 frontend「OpenAI 请求时区」，上线/回退见 ops。开启灰度前须先修 `getGatewayForwardingSettingsCached` CAS 重试耗尽后仍返回读取结果的降级分支；真实上游未验收。

更新时间: 2026-11-04（docs 全量整理：每个功能只保留一份文档，见 `docs/README.md`）

本知识库面向后续 AI 开发前快速读取。进入任务后先读本页, 再按任务类型读取相关页面。若 wiki 与源码冲突, 以源码为准并修正 wiki。

## 项目一句话

Sub2API 是一个 AI API 网关和管理平台, 用 Go + Gin + Ent 提供后端服务, 用 Vue 3 + Vite + Pinia 提供管理与用户前端, 支持 Claude/OpenAI/Gemini/Antigravity/Grok 等上游账号调度, API Key 分发, 用量计费, 支付, 订阅, 运维监控和请求转发。


## 最近同步

- 同轮按用户指定叠加 PR [#8139](https://github.com/Wei-Shaw/sub2api/pull/8139) 的固定 head `e068c3d02ff8664c1142d5f7c51a05a82f75ad3d`；核验时 PR 仍 open，3 文件无冲突应用（+15/-1）。新增 `response.queued` / `response.metadata` 输出前分类，保持 overload 重试能力；当前仅纳入内容，MERGE_HEAD 仍是 0.2.17，未创建 PR 的合并父提交。统一审核见本轮 review。

- 2026-10-19 从本地 `main@ded494b6dbcd6841818e494d0f694d8a96dd2b90` 创建 `feature/hy/10217_merge_sub2api_217`，固定合入 `Wei-Shaw/sub2api main@b0a02a3304a0a78cdd003ddda1dd23ba02c03084`（0.2.17，merge base=`3a6fd1c9db07203ca308aaba69e502bc1f35b307`）。127 commits / 332 paths；4 个文本冲突、45 个双方修改路径按三方合同处理，29 份本地功能文档保留。0.2.17 部分仅解决冲突，额外修复仅限用户指定 PR #8139；未提交等待审核，验证见 `docs/upstream-sync/2026-10-19-v0.2.17/review.md`。

- 2026-10-09 从本地 `main@cdc5178d26f5b9a9300604bf09f74e5f3e1eb18a` 创建 `feature/hy/10216_merge_sub2api_215`，固定合入 `Wei-Shaw/sub2api main@3a6fd1c9db07203ca308aaba69e502bc1f35b307`（`0.2.15`，merge base=`b8dece9000c68815a5b867ca5a1e6f236e173905`）。154 commits / 301 paths；2 个文本冲突、31 个双方修改路径按三方合同处理，29 个 `docs/features` 文件及本地独有功能保留，重叠实现采用上游，不修上游 bug。已由 `ded494b6dbcd6841818e494d0f694d8a96dd2b90` 提交并进入本地 main，历史验证入口：`docs/upstream-sync/2026-10-09-v0.2.15/review.md`。

- 2026-10-03 从本地 `main@244b058680aa56b613a7cb0862e262ed028661ef` 创建 `feature/hy/10215_merge_sub2api_213`，固定合入 `Wei-Shaw/sub2api main@b8dece9000c68815a5b867ca5a1e6f236e173905`（`0.2.13`，merge base=`42bc7f6cffe24bcb471608e48e66b4a0afa1f882`）。上游增量 39 commits / 157 paths；3 个文本冲突与 33 个双方修改路径按三方合同处理，本地独有功能及 29 个 `docs/features` 文件保留，重叠行为采用上游，不修上游 bug。已由 `cdc5178d26f5b9a9300604bf09f74e5f3e1eb18a` 提交并进入本地 main；历史审核和验证见 `docs/upstream-sync/2026-10-03-v0.2.13/review.md`。

- 2026-09-30 从本地 `main@ba53ec78d557ba2aa08efa5e28f2dde869b011da` 创建 `feature/hy/10214_merge_sub2api_211`，固定合入 `Wei-Shaw/sub2api main@42bc7f6cffe24bcb471608e48e66b4a0afa1f882`（`0.2.11`，merge base=`a60a29549f488a854966aaec9541abbe006cac22`）。23 commits / 90 paths；2 个文本冲突与 19 个双方修改路径按三方合同处理。本地独有功能继续保留，重叠行为采用上游，不修上游 bug；已由 `244b058680aa56b613a7cb0862e262ed028661ef` 提交并进入本地 main，历史审核和验证见 `docs/upstream-sync/2026-09-30-v0.2.11/review.md`。

- 2026-09-30 从本地 `main@bdf31e87223058200c614a807e24169e12bb31ea` 创建 `feature/hy/10213_merge_sub2api_210`，固定合入 `Wei-Shaw/sub2api main@a60a29549f488a854966aaec9541abbe006cac22`（`VERSION=0.2.10`，merge base=`9a62841fd124d026cf3694fcf9b79e98addcdbdc`）。33 commits / 118 paths；15 个文本冲突与 37 个双方修改路径按三方合同合并，保留本地独有功能，重叠行为采用上游，不修上游 bug。已由 `87abb8a89` 提交并合入本地 main（`github/main` 已包含），验证与裁决见 `docs/upstream-sync/2026-09-30-v0.2.10/review.md`。

- 2026-09-29 从本地 `main@7373dc2674be8266cd048b7a79e0c184650a3f8b` 创建 `feature/hy/10211_merge_sub2api_209`，固定合入 `Wei-Shaw/sub2api main@9a62841fd124d026cf3694fcf9b79e98addcdbdc`（`VERSION=0.2.9`，merge base=`a3eb7ef302961cba716dc78b39b93b60c467db0e`）。70 commits / 117 paths，仅 Gemini 并发处理和并发测试两个文本冲突；采用上游统一映射并保留本地缓存故障 503，适配一个本地测试调用。12 个双方修改路径已核对，保留本地独有功能；本轮仅解决冲突，不修上游 bug。已由 `bdf31e872` 提交并合入本地 main，历史验证见 `docs/upstream-sync/2026-09-29-v0.2.9/review.md`。

- 2026-09-28 从本地 `main@abd369d942b55a1a3314f386b51269cdf8210ec8` 创建 `feature/hy/10210_merge_sub2api_208`，固定合入 `Wei-Shaw/sub2api main@a3eb7ef302961cba716dc78b39b93b60c467db0e`（`VERSION=0.2.8`，merge base=`fbb9006adef852c46f0c7f18b0a8a740722cfac7`）。上游增量 222 commits、439 paths（+25657/-1573）；仅 `.gitignore` 与 `backend/cmd/server/wire_gen.go` 发生文本冲突。冲突保留本地 features、组织用量、Token Analysis、并发预设、插件目录接线等能力，并接入上游 OpenCode Go 用量与 Claude Code 版本同步；重叠的 `ProvidePluginManager` 仅保留一个等价 provider。该轮 merge commit 为 `253496336`，已包含在本地 main 历史中；当轮上游 `backup_pg_dumper` 的 3 个测试因 Windows 缺少 `sh.exe` 失败，未修复。前端 lint/typecheck/Vitest 全部通过（364 files / 2718 tests）。详见 `docs/upstream-sync/merge-log.md`。

- 2026-09-20 从本地 `main@de5a3e383cd8eb197c1a83f12a71fb04d9e4e049` 创建 `feature/hy/10207_merge_sub2api_207`，固定合入 `Wei-Shaw/sub2api main@fbb9006adef852c46f0c7f18b0a8a740722cfac7`（`0.2.7`）。上游重写历史，共同祖先退至 `efe9aab1e4ec89a42ba45e8dac20e882c5409a6a`；按用户确认移除已撤下的 Codex ticket，保留 25 个 feature 文档和本地独有能力。合入 Seedance、TypeSafe 独立引擎、插件 HostService/KV/账号目录及网关兼容更新；解决 VERSION、ticket 移除和 Prompt Risk 抽取接口冲突，不修复上游自身问题。当前 `MERGE_HEAD` 固定为目标，等待提交前审核；详见 `docs/upstream-sync/2026-09-20-v0.2.7/review.md`。

- 2026-09-18 从本地 `main@5ec57e4fc51a9052e8812f4cb925565c984856cc` 创建 `feature/hy/10206_merge_sub2api_206`，固定合入 `Wei-Shaw/sub2api main@8b69738d782ccaa7fd26511e1cca26ba8d1b58db`（`0.2.6`，merge base `881f3202694c6bc932446931a30c27d9675178b9`）。60 commits / 132 paths，4 个文本冲突、31 个双方修改路径已按三方合同处理；保留 24 个 feature 文档及本地独有能力。新增默认关闭的 Codex ticket 后台生命周期/脱敏状态、Gemini 混合模型、兑换历史分页及分组用量 SQL 优化。该轮已由 `ee829b777` 创建 merge commit 并合入本地 main；ticket 能力在 0.2.7 同步时随目标上游移除。历史验收见 `docs/upstream-sync/2026-09-18-v0.2.6/review.md`。

- 2026-09-16 从本地 `main@4c3362577a3fb76f0b0f02ea9e62c53dfb8d69d3` 创建 `feature/hy/10205_merge_sub2api_205`，固定合入 `Wei-Shaw/sub2api main@881f3202694c6bc932446931a30c27d9675178b9`（版本 `0.2.5`，merge base `4e5632c3e32f9a8a5150c44e8a7f46efe7fc2688`）。本轮上游引入 OpenCode Go/Zen、按模型原生协议、单模型查询、站点充值/订阅模式、批量订阅动作、图片直转与图片缓存用量分项、WS 生命周期和无限额平台配额行清理。10 个文本冲突和双方修改的 66 个路径按三方合同处理，24 个本地 `docs/features` 文件保留；本地归档/拦截、组织用量、Token Analysis、子管理员、Prompt Metrics/Risk、兼容参数及并发预设仍独立存在。该轮已创建 merge commit `1ac03ae45` 并合入当前 main；上游/基线问题只记录不修复。

- 2026-09-10 在已完成并推送的 `feature/hy/10204_merge_sub2api_204@2398cc00df1eb15876e05504131775af13ba374e` 上，以未提交 merge 叠加 `Wei-Shaw/sub2api#6924` head `4e5632c3e32f9a8a5150c44e8a7f46efe7fc2688`；PR base 精确为已合入的上游 `0.2.4@98d86915becae9fe9491a91ffc6defd5235c8d2b`。PR 仅修改 4 个后端路径，为 Codex User-Agent identity 配对增加 trim 前的 HTTP header 字节校验，并让非法 canonical/candidate UA 统一回退官方默认身份；HTTP 与 WebSocket 继续复用原 identity 链。三方审查为 0 文本冲突、0 双方修改路径，4/4 结果 blob 与 PR head 一致，24 个 `docs/features` 文件零删除。专项测试、受影响 package 的 default/unit、normal/embed build 和 golangci-lint 均通过；仅一次完整 service 运行触发第一父既有 cyber-policy 1 秒时序波动，精确复跑通过，排除该用例后的完整 service 通过。当前 `MERGE_HEAD=4e5632c3e...` 等待 commit 审核，未 commit、未 push。

- 2026-09-09 在 `feature/hy/10204_merge_sub2api_204` 以本地 `main@f6bce5db1cda145f838bc8fa67b7c8dd90f6b0bd` 为第一父，固定合并 `Wei-Shaw/sub2api main@98d86915becae9fe9491a91ffc6defd5235c8d2b`，merge base 为 `270eac6973049fe1b50eb75560a74a029e82884c`，固定版本 `0.2.4`，merge commit 待用户审核后创建。本轮上游仅 3 commits、19 paths、`+336/-10`，增加 GPT Image 2.5、`2026-09-08` 日期快照、OAuth/Setup Token 生图主控模型与可选 `SUB2API_IMAGES_MAIN_MODEL`、图片输入 token 解析和 2.5 fallback 价格。自动合并无文本冲突；两个双方修改路径按三方语义保留双方独有增量，17 个仅上游路径与固定提交逐 blob 一致。24 个 `docs/features` 文件零删除，本地独有网关、审计、用量、权限和后台能力继续保留；重叠能力采用上游实现，不修复上游自身问题。专项 Go、integration、normal/embed build、golangci-lint、前端 lint/typecheck/专项/build 通过；default/unit 与完整 Vitest 仅复现第一父或 Windows 环境边界。Wiki 图谱刷新并返回 READY；当前保持未提交 `MERGE_HEAD`，未 commit、未 push、未创建 PR、未部署。

- 2026-09-09 在 `feature/hy/10203_merge_sub2api_203` 以本地 `main@f759315a8738c747f4e92970ed08698ead51be12` 为第一父，固定合并 `Wei-Shaw/sub2api main@270eac6973049fe1b50eb75560a74a029e82884c`，并叠加 PR #6869 `a0babc93dd17becdb66507e92ede18f5bde38d9c`（当前仍为 open，未使用 GitHub merge ref），merge base 为 `ab99d56e9626e6cd731592dae8553c9758a0efa2`，固定提交中的后端版本为 `0.2.3`，merge commit 待用户审核后创建。上游增量为 178 commits、491 paths、`+20305/-2743`；3 个文本冲突（handler Wire、gateway routes、GroupsView 列设置测试）已按三方语义解决，64 个双方修改路径完成审查。Wire 同时保留本地 Prompt Metrics、RequestArchive/RequestIntercept、Token Analysis、组织用量、用户并发预设和 quota flusher，并接入上游 Group simple mode/模型白名单、MiniMax 与 Channel cache provider；路由保留上游 allowlist/rootRoute 和本地归档、拦截、Responses input_tokens/subpath guard 顺序。24 个 `docs/features` 文件零删除，旧 models-list 配置与上游模型白名单功能重叠处采用上游实现；PR #6869 仅扩展 Codex heartbeat bootstrap envelope 校验，不修复其它上游问题。Go 除 3 个 `backup_pg_dumper` 用例因环境缺少 `sh.exe` 失败外其余包通过；前端 lint/typecheck/Vite build 通过，Vitest 为 292/296 files、2159/2165 tests，6 个上游新增 locale/MiniMax/Pinia 测试边界失败；PR #6869 handler 聚焦测试通过；未 commit、未 push、未创建 PR。
- 2026-09-07 在 `feature/hy/10201_merge_sub2api_201` 以本地 `main@cee4a36304180a41d2749bbfafb60b01ca9242e0` 为第一父，固定合并 `Wei-Shaw/sub2api main@ab99d56e9626e6cd731592dae8553c9758a0efa2`，merge base 为 `5097b31457e6dc9f49e5f5c9c72b925ce79543b3`，当前后端版本 `0.2.1`，merge commit 待用户审核后创建。上游增量为 82 commits、297 paths、`+12622/-1033`；3 个文本冲突（并发错误响应、Gemini 测试、创建账号弹窗）已按合同解决，50 个双方修改路径完成语义审查。保留 24 个 `docs/features` 文件及 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、large-request compaction、quota flusher 和 reasoning-only failover；重叠能力采用上游实现，不修复上游自身问题。
- 2026-09-02 在 `feature/hy/10200_merge_sub2api_200` 以最新 `main@ba4fdebb4b01c0088d387f2b649c46c38ef7b707`（与 `github/main` 一致）为第一父，固定合并 `Wei-Shaw/sub2api main@5097b31457e6dc9f49e5f5c9c72b925ce79543b3`（当时也是 `upstream/main`），merge base 为上游 `a2fb09260a955676f99cdc92f05469febee82a08`，当前后端版本 `0.2.0`，merge commit 待用户审核后创建。上游增量为 60 commits、148 files、`+4926/-543`，新增 OpenAI/Composite 分组强制 Fast 与 Fast 免费计费、按模型精确名/前缀/后缀限定的 reasoning effort 映射与超限降档/拒绝、渠道 1 小时 cache-write 价格、Kimi 原生 Responses、OpenAI API Key Chat 兼容路径的租户隔离 cache identity，并补充 Claude Fable 5.1 与多项网关边界修正。实际 merge 无文本冲突，26 个双方修改路径已做三方语义审查；本地 24 个 `docs/features` 文件和 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、large-request compaction、quota flusher 与 reasoning-only failover 继续保留；重叠能力采用上游实现，不修复上游自身问题。
- 2026-09-01 在 `feature/hy/10185_merge_sub2api_185` 以最新 `main@48b74c5d55ac4544cfef47411ac0cf1194c33859` 为第一父，固定合并 `Wei-Shaw/sub2api main@a2fb09260a955676f99cdc92f05469febee82a08`，merge base 为上游 `7634e3c23b5b9afc588c37b170820f63f1d41bbb`，当前后端版本 `0.1.185`，merge commit 待用户审核后创建。相对 v0.1.183 边界共 196 commits、370 files、`+22665/-1995`，引入按 API Key 分组生成的 Codex routed model catalog、请求/上游 reasoning effort 双口径与 native compaction 用量标记、用户级公开分组限制、数据驱动长上下文阶梯和 `pricing.override_file`，并为 PostgreSQL 短暂启动/连接错误增加有界重试。本轮只解决合并冲突和保留本地独有能力；RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、并发 preset、quota flusher 和 reasoning-only failover 继续保留，不修复上游自身问题。
- 2026-08-26 在 `feature/hy/10183_merge_sub2api_183` 以 `main@0747c896abf8202dff9935a30f020317ebdc91fc` 为第一父合并 `Wei-Shaw/sub2api main@7634e3c23b5b9afc588c37b170820f63f1d41bbb`，merge base 为上游 `baeac1f3de21d37b129405f092ef86c24b3f203d`，merge commit 为 `48b74c5d55ac4544cfef47411ac0cf1194c33859`，当时后端版本 `0.1.183`。固定目标包含 0.1.178-0.1.183 的 410 commits、771 paths、`+71087/-5334`，引入 Kimi/智谱/DeepSeek 与 adaptive protocol、Channel Monitor 配额模式、渠道分时及 Fast/Flex 倍率、OpenAI OAuth transport 插件、Responses input-tokens 和大量网关兼容加固；Go 基线升到 `1.27.0`。20 个文本冲突按语义解决：Wire 同时保留本地能力与上游 CN provider/Plugin/Model Plaza；Responses->Chat 和 Tool Schema 的重叠部分采用上游主实现，仅保留本地独有 options/schema 清洗；路由继续保证 Responses guard 位于 `RequestIntercept` 前。本地 24 个 `docs/features` 文件零删除，独有的 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、并发 preset、quota flusher 和 reasoning-only failover 均保留；仅记录、不修复上游独有问题。
- 2026-08-17 在 `feature/hy/10177_merge_sub2api_177` 以最新本地 `main@65bd97fe3b8e78888f544f26027081bec97f7177` 合并 `Wei-Shaw/sub2api main@baeac1f3de21d37b129405f092ef86c24b3f203d`, merge base 为上游 `0e82efe48951cb7da1f8554639afdeab05bf16b8`, merge commit 为 `a5ad8dfb3ec40b820d9b13f1e1257264f06618b2`, 当前后端版本 `0.1.177`。上游增量为 17 commits、76 paths、`+4522/-326`, 增加按配置时区维护的分组日用量汇总和昨日金额、OpenAI 原生 remote compaction v2、`x-codex-turn-state` 同回合转发与跨账号回放防护，并把 Codex 指纹收敛改为显式 opt-in 且覆盖 passthrough；Go 基线升到 `1.26.6`。本轮 0 个文本冲突，20 个双方修改路径完成三方语义审查；24 个 `docs/features` 文件及本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、并发 preset、quota flusher 和 reasoning-only failover 继续保留，不修复上游自身问题。
- 2026-08-13 在 `feature/hy/10176_merge_sub2api_176` 以本地第一父 `main@cf5b7ee5a15cd04bb6134a372d20e86534660b93` 合并 `Wei-Shaw/sub2api main@0e82efe48951cb7da1f8554639afdeab05bf16b8`, merge base 为上游 `48eb3766d2da817b171b45bb3036d42575e42b8f`, 后端版本 `0.1.176`; merge commit 为 `e2d3a4984087e69ae778b1237dfcc14bca9f1749`, 已通过 PR #40 合入 `main@65bd97fe3b8e78888f544f26027081bec97f7177`。上游增量为 107 commits、194 paths、`+10986/-667`, 增加分组逐模型定价与长上下文开关、Grok 4.6/JWT 订阅档位、原生 `/x_search`、上游响应模型安全计费、备份分卷与定时备份 leader lock、Codex 指纹收敛、OpenAI usage/failover 加固及管理用量 Request ID 列。本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset、quota flusher 和 reasoning-only failover 继续保留；重叠功能采用上游实现，本分支只解决合并冲突与必要语义适配，不修复上游自身问题。
- 2026-08-09 在 `feature/hy/10173_merge_sub2api_173` 以本地第一父 `main@ddbb0426bfaa5623e31d588977004a9f62bb4772` 合并 `Wei-Shaw/sub2api main@48eb3766d2da817b171b45bb3036d42575e42b8f`, merge base 为 `aac53afe0ef1ae850e2f18b5d2814ac67c835e7e`, 当前后端版本 `0.1.173`; merge commit 待用户审核后创建。本轮覆盖上游 `0.1.172` / `0.1.173`, 增加 Channel Monitor V2 被动聚合、Grok Voice/Realtime/Video/Web Search 及 OAuth 单次会话、上游响应模型审计、Gemini 生图按实际张数计费、非白名单邮箱主域单账户额度和 Grok 分组媒体/搜索定价。本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 继续保留；本分支只做语义合并和必要适配，上游 migration 206/220 的存量数据风险仅记录、本地未修。
- 2026-08-05 将 `feature/hy/10171_merge_sub2api_171@3547702ff54d324cff2f83ec75bd8d9a501ea68f` 合入已含 v0.1.170 的本地 `main@7a537cffbbb6455ce2f777e70f369a3912738ebd`, 固定上游边界 `Wei-Shaw/sub2api main@aac53afe0ef1ae850e2f18b5d2814ac67c835e7e`, 当前后端版本 `0.1.171`; merge commit 待用户审核后创建。相对 main 的文本冲突 9 个（gateway guard 顺序、judge 测试构造、ledger/wiki）按语义并集解决：`guardResponsesSubpath` 继续作为 middleware 且位于 `RequestIntercept` 前；功能分支上已解决的 captcha/Wire/proxy 等上游冲突随自动合并带入。本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、OpenAI-compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 继续保留；本分支只解决合并冲突及必要测试适配, 不修复上游自身问题。
- 2026-08-03 从本地 `main@12770bc5da8c0ef6a2dd02b0e80a37f6eb26d408` 创建 `feature/hy/10170_merge_upstream_v170`, 固定合入 `Wei-Shaw/sub2api main@7e2e9ba05026b7126318aa0754c1afa0ac00bc58`, merge base 为 `5a6143097db142b72a6fc848c214e97214470bdd`, 后端版本 `0.1.170`; 已通过 PR #33 合入 `main@7a537cff`。上游增量为 99 commits、294 files、`+16749/-1179`, 增加分组利润控制、跨平台 API Key 上游账单探测与倍率同步、账号跨页全选/批量删除、内容审核代理、上游 path allowlist、compact home、订阅配额窗口到期对齐和部署加固。6 个文本冲突按语义并集解决；Responses path guard 位于 `RequestIntercept` 前。
- 2026-07-29 从本地 `main@2b5b2d94245cc9f72ca3df5de3b1db98c3c60c7e` 创建 `feature/hy/10168_同步sub2api主线`, 固定合入 `Wei-Shaw/sub2api main@5a6143097db142b72a6fc848c214e97214470bdd`, 当前后端版本 `0.1.168`; merge commit 待用户审核后创建。上游增量为 170 个文件、`+7690/-344`, 增加 Passkey/WebAuthn 登录与凭据管理、可选 JWT 的模型广场、用户/API Key 字段掩码更新和原子余额调整, 并继续修正 OpenAI/Kimi/Live/Prompt Audit 等兼容边界。5 个文本冲突按语义并集解决；134 个仅上游路径中 133 个与固定提交逐 blob 一致, 唯一偏离是为本地子管理员权限补入上游 `UserUpdateFields` mask；冲突解决快照的 424 个仅本地路径均保持 `main` blob, 收尾时只按新接口补齐两个本地并发 preset 测试 adapter 并更新必需文档。23 个合并前 tracked `docs/features/` 文件零删除。本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 继续保留；本分支只解决合并冲突及其必需的接口兼容, 不修复上游自身问题。
- 2026-07-27 从本地 `main@c819b17fdd024a7a936a45b6d725022f4fd6af6c` 创建 `feature/hy/10166_合并1.166版本`, 固定合入 `Wei-Shaw/sub2api main@59ce11c78000bde5bdd74930b5885753037a5841`, 当前后端版本 `0.1.166`; merge commit 待用户审核后创建。上游增量为 142 个文件、`+7131/-512`, 新增默认开启的 Panel API 分层限流、显式 `CONFIG_FILE`、通用 settings PUT 的省略字段保留、管理用量 request ID 精确筛选、支付看板按币种隔离统计、OpenAI WS 每轮模型映射/计费归因、Antigravity 原生 OAuth 的 Chat/Responses 兼容转发和 Codex++ Responses/Anthropic 工具兼容, 并避免 Caddy 压缩缓冲 SSE。8 个文本冲突按语义并集解决；Prompt Metrics 独立管理路由同步接入上游 Panel 限流。110 个仅上游路径与固定提交逐 blob 一致, 425 个仅本地修改路径未被触碰, 32 个双方修改路径已审查, 23 个 tracked `docs/features/` 文件零删除。本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 继续保留；本分支只解决合并冲突, 不修复上游自身问题。
- 2026-07-26 从本地 `main@e3b10c17b960bcf92d3e5ca340e3d39056f56c13` 创建 `feature/hy/10165_合并1.165版本`, 固定合入 `Wei-Shaw/sub2api main@2730c1c43b29be003925b033f3f9e645e726bb8c`, 当前后端版本 `0.1.165`; merge commit 待用户审核后创建。本轮上游增加 OpenAI Live 网关与 macOS attestation、客户端 session ID 用量归因、注册邮箱别名去重、请求驱动的 Ollama Cloud 用量刷新、公告预览/共享富文本样式、Claude Opus 5 与 PostCSS 安全升级, 并修正多项 OpenAI/Gemini/Grok 转发边界。唯一文本冲突 `backend/internal/config/config.go` 按语义并集保留上游 Live 默认值和本地 RequestArchive/RequestIntercept；35 个双方修改文件已审查, 133 个仅上游路径与固定提交逐 blob 一致, 22 个 tracked `docs/features/` 文件零删除。本地 Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher 继续保留；本分支只解决合并冲突, 不修复上游自身问题。
- 2026-07-23 从本地 `main@ddbf5ab414991475e6ad6f81663d5eed5b7d7d3a` 创建 `feature/hy/10164_合并1.164版本`, 固定合入 `Wei-Shaw/sub2api main@cb24522dd53f8f363d008e3afdc8e4baf9788cab`, 当前后端版本 `0.1.164`; merge commit 待用户审核后创建。本轮上游增加 composite group/model route、Ollama Cloud 官方用量自动刷新、移动端支付宝 precreate 深链和 OpenAI 代理流断开进程内隔离。5 个文本冲突按语义并集解决, 继续保留本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher；本分支只解决合并冲突, 不修复上游自身问题。
- 2026-07-23 从本地 `main@e52b5c89d07ac058043de5adb983cad8750cab58` 创建 `feature/hy/10163_合并1.163版本`, 固定合入 `Wei-Shaw/sub2api main@60013c5f100be7b4f2e6caee415883d221d33e32`, 上游 merge commit 为 `3e4f4e3f1e987783298c3b28b60f01de80618ac2`, 当前后端版本 `0.1.163`；随后同步 `Oracle0703/xyai main@5cc963c6c4458121769ff4f18a1b53e4b29b523d`, 带入已合并的 0.1.162 记录。本轮上游增加 OpenAI 分组 reasoning effort 精确映射与上限、客户端 IP 自定义转发头和可信代理兼容模式、异步图片对象存储后台热配置、Grok 本地 count-tokens / compact / Codex client tools 兼容，以及 hosted image tool usage 计费提取。文档冲突按语义并集解决, 继续保留本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、子管理员、compatible cache usage、默认 reasoning effort、用户并发 preset 和 quota flusher；本分支只解决合并冲突, 不修复上游自身问题。
- 2026-07-20 从本地 `main@e52b5c89d07ac058043de5adb983cad8750cab58` 创建 `feature/hy/10162_合并1.162版本`, 固定合入 `Wei-Shaw/sub2api main@e625ce3b3b3b955b7c3afc93221f7c5f0ae55aa8`, merge commit 为 `ea26f2b0755323dcd750dbdb01cb35991a396be7`, 后端版本为 `0.1.162`。`v0.1.162` tag `27f094e09` 的 `VERSION` 仍为 `0.1.161`, 因而以随后 version-sync commit 为边界。本轮上游增加客户端 IP 兼容模式/自定义请求头、异步生图对象存储后台热配置、Grok 本地 count-tokens 与客户端工具缓存路由、Prompt Audit 阻断意图 fail-closed、Codex manifest 401 账号隔离、`UPDATE_GITHUB_TOKEN` 和 SVG branding；唯一文本冲突 `backend/internal/server/routes/gateway_test.go` 采用上游 helper 并迁入本地 RequestArchive/RequestIntercept 测试。45 个双方修改文件已做语义复核, 22 个 `docs/features/` 文件及本地 Prompt Metrics/Risk、Token Analysis、组织用量、图片生成、并发 preset、compatible 适配、默认 reasoning effort、quota flusher 和子管理员权限均保留。上游 rollback timeout 测试失配和本地既有 `/auth/me` contract mismatch 只记录, 未在合并分支修复。
- 2026-07-19 从本地 `main@332fdbd0b84619cfb1da6fcb57b65d4d9263b2e9` 创建 `feature/hy/10161_合并1.161版本`, 固定合入 `Wei-Shaw/sub2api main@d4b9797ff72024960a035cf22fdd8f213e149169`, merge commit 为 `e3e6b52da43a5be351cf59089976759eebc28376`, 当前后端版本 `0.1.161`。本轮上游增加 HTTP ingress 有界防护、拒绝聚合、跨实例 API Key 鉴权缓存失效 outbox、安全开关默认关闭、Grok 受保护视频同源代理、模型级临时隔离、OpenAI WS/Responses 流修复和初始 branding 注入；4 个文本冲突做语义并集, 继续保留本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、图片生成/支付、用户并发 preset、compatible 适配、默认 reasoning effort、quota flusher 和子管理员权限。
- 2026-07-17 从本地 `main@5d5f157854b9a88cc57da1600095bb404b78ed45` 创建 `feature/hy/10160_合并1.160版本`, 固定合入 `Wei-Shaw/sub2api main@57914967cbb127ff715719c3879d881c10d75274`, 当前后端版本 `0.1.160`。本轮上游增加 OpenAI-compatible Prompt Audit（默认关闭, 支持异步审计/同步阻断）、审计事件筛选删除、Grok media 账号资格隔离、S3 配置 step-up TOTP 和 locale compiler 直接依赖；冲突解决继续保留本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk 与 LLM judge、Token Analysis、组织用量、用户并发 preset、compatible 适配、默认 reasoning effort 和 quota flusher。上游 Prompt Audit Wire 源图缺少接口绑定的问题只记录, 未在本分支修复。
- 2026-07-15 新增账号级 `sub_admin` 角色与三项固定管理权限。管理接口使用数据库最新用户数据和 HTTP 方法 + Gin 路由模板白名单鉴权，未知路由默认拒绝；前端按服务端权限目录配置账号，并对订阅、使用记录和 Token 分析页面收口写操作。
- 2026-07-17 在 `feature/hy/10157_同步sub2api主线` 继续合并 `Wei-Shaw/sub2api main@c2c19a7cbe8486ebb5b56834d1a6e07b3f12cffc`, 当前后端版本 `0.1.159`。本轮上游增加异步图片任务与 S3 结果转存、操作审计/会话绑定/敏感操作 step-up 2FA、API Key 计费倍率自省与上游倍率探测、用户批量限额、账号/分组/监控复制、图片输入 token 独立计费及统一客户端 IP 信任策略；冲突解决保留本地 RequestArchive/RequestIntercept、Prompt Metrics/Risk、Token Analysis、组织用量、用户并发 preset、compatible 适配和 quota flusher。上游异步图片 URL 下载 SSRF、进程重启后 processing 任务恢复及批量限额 cache 终态风险只记录等待远端修复，本地未改写上游生产实现。
- 2026-07-16 从本地 `main` 创建 `feature/hy/10157_同步sub2api主线`, 固定合入 `Wei-Shaw/sub2api` `main@d515c3045ce838976ebedab87846aaaf893dbbf6`（包含 `v0.1.156` tag `12f991d` 和紧随其后的 `VERSION` 同步）, 当前后端版本 `0.1.156`。本次上游新增 Agent Identity、管理员安全复制账号、根级 `/models`、native Responses first-output timeout、WS 首消息 timeout、Grok OAuth pool/reconcile、token refresh provider 并发/QPS/熔断; 冲突解决继续保留本地 RequestArchive/RequestIntercept、Prompt Metrics、Token Analysis、组织报表、用户并发、默认 reasoning effort、Prompt Risk/LLM judge 和 quota flusher。
- 2026-07-14 从本地 `main` 创建 `feature/hy/10155_同步sub2api主线`, 合并 `Wei-Shaw/sub2api` `main` 到 `7c717365ef728e53cdcf6d639a4dd68226db03b2`, 当前后端版本 `0.1.155`。本次上游增加管理端 opt-in Server-Timing、OpenAI 账号级长上下文计费、Responses namespace 可逆摊平、图片非流式 keepalive/终态修正、Grok Web SSO 导入与渠道监控、Ops host 筛选、Codex manifest failover 和调度全量重建并发修复; 冲突解决继续保留本地 Redis 7+/Memurai 启动校验、Prompt Metrics、Prompt Risk/LLM judge 与内容审核配置, 并审查了 23 个双方同时修改的自动合并文件。
- 2026-07-13 基于 `feature/hy/10151_同步sub2api主线` 创建 `feature/hy/10153_同步sub2api主线`, 固定同步 `Wei-Shaw/sub2api` 到 `55ed0ab0da367183d97c15659e33ae9e83f6ff90`, 当前后端版本 `0.1.153`; 明确不包含其后的 `7d239d62e`。本次上游增加 OpenAI WS ingress 空闲/API Key 连接上限、Grok API Key 与视频编辑/扩展、alpha search 按次计费、API Key 最新 IP 索引、Responses `additional_tools`/Read 流式参数/stop reason 兼容、嵌入式静态资源长缓存、Apple container、账号 `plan_type` 和 DataTable 小列表非虚拟化等能力; 冲突解决继续保留本地 RequestArchive/RequestIntercept、Responses→Chat options adapter、`ConcurrencyCacheError` 和 OpenAI-compatible provider preset。
- 2026-07-13 同步 `Wei-Shaw/sub2api` `main` 到 `feature/hy/10151_同步sub2api主线`, 当前后端版本 `0.1.151`。本次上游引入 Responses/Chat 的 custom、namespace、tool_search 工具桥, Codex alpha search 与 identity 修复, 用户级 Fast/Flex 策略, Grok Free OAuth prompt cache/Chat bridge/quota recovery, compact keepalive 加固和 Responses/Anthropic cache creation 透传; 冲突解决继续保留 RequestArchive/RequestIntercept、Token Analysis、图片生成、敏感词过滤、用户并发、第三方 Responses->Chat options 过滤和 OpenAI-compatible cache usage。

## 文档地图

- [[backend]]
- [[frontend]]
- [[ops]]
- [[data-and-domain]]
- [[security-and-reliability]]
- [[ai-workflow]]

## 文档地图（路径说明）

- [[gpt-account-quota-display-design]]：GPT 账号额度共享展示，迅游/速宝双列；2026-09-28 已实施、待上线验收。读写隔离、只读上游、排程与接口合同见该页和 `docs/features/gpt-account-quota-display-design-cn.md` §8。
- GPT 降智测试（`feature/hy/10239_gpt_iq_test`，已随 `acc17da79` 合入本地 main）：唯一文档 `docs/features/gpt-iq-test-design-cn.md`。结果在 `/gpt-quota` 下方，配置页 `/admin/gpt-iq-test`；账号集合/展示名复用额度展示条目；执行器直连 Codex 上游、无账号副作用；糖果题答案 21（`final_line` 判分）；迁移 265。运行合同见 backend/data/security。

- `backend.md`: 后端入口, 路由, Wire 依赖注入, service/repository 分层, 网关路径。
- `frontend.md`: Vue 前端入口, 路由守卫, store, API client, 组件和样式约定。
- `ops.md`: 本地启动, 构建, 测试, CI, 配置和部署入口。
- `data-and-domain.md`: 核心领域对象, Ent schema, SQL migration, 支付/订阅/计费知识。
- `security-and-reliability.md`: 认证, 权限, 限流, 幂等, CSP, URL allowlist, 网关可靠性。
- `ai-workflow.md`: Codex/Copilot 日常如何读取和更新 llm-wiki。
- [[department-report-design]]: 已实现并完成隔离验收的部门管理、多平台报表及负责人授权方案，含完整设计入口与工作量估算。
- 仓库文档目录索引: `docs/README.md`（features/presentations/upstream-sync 分工与旧路径迁移表）；新增/修改文档或合并分支前必读，同时读取 [[ai-workflow]] 的归档规则。
- 给人读的完整架构/运维手册（新同事与值班）: `docs/ARCHITECTURE_AND_OPS_HANDBOOK.md`（2026-09-11 对照源码重写）。结构: 第 4–13 章运转过程（启动/配置/网关 13 步鉴权/调度并发/计费/管理面/settings/后台任务/数据层/关联图）, 第 14–17 章维护不变量与改动清单, 第 18–26 章运维逐项配置（默认/范围/影响/方向/生效）与排障树。wiki 仍是 AI 开发前入口；手册写流程、配置步骤、上线和排障，不替代本知识库。

## 知识图谱

- Wiki 图谱（可共享）: `llm-wiki/.understand-anything/knowledge-graph.json`
- 代码图谱（本机）: `.understand-anything/knowledge-graph.json`
- 启动: `tools\start-understand-dashboard.cmd`
- 状态: `tools\check-understand-status.cmd`
- 刷新 Wiki 图: `tools\refresh-understand-wiki.cmd`
- 详情见 [[ai-workflow]]

## 快速定位

| 任务 | 优先阅读 |
| --- | --- |
| 改后端接口或路由 | `backend.md`, `security-and-reliability.md` |
| 改网关转发, 模型映射, OpenAI/Claude/Gemini 兼容 | `backend.md`, `ops.md`, `security-and-reliability.md` |
| 改前端页面, store, API 调用 | `frontend.md`, 对应 `frontend/src/components/**/README.md` |
| 改数据库字段或索引 | `data-and-domain.md`, `backend/migrations/README.md` |
| 改支付, 订阅, 余额, 兑换码 | `data-and-domain.md`, `security-and-reliability.md` |
| 改启动, 配置, CI | `ops.md` |
| 新人上手 / 运维值班 / 逐项配置 | `docs/ARCHITECTURE_AND_OPS_HANDBOOK.md`，细节仍以本 wiki 与源码为准 |
| 还技术债 / 看已知基线红与上游只记不修项 | `docs/features/technical-debt-board-cn.md`（看板 TD-001+；细节仍以 wiki 与源码为准） |

## 高优先级维护约束

- 不修改业务代码来更新 wiki; wiki 只记录知识。
- 修改 `backend/ent/schema` 后必须运行 `go generate ./ent` 和 `go generate ./cmd/server`, 并提交生成代码。
- 新增 SQL migration 只能新增文件, 不修改已应用 migration; `_notx.sql` 只用于并发索引等非事务语句。
- 前端必须使用 pnpm, `package.json` 变更要同步 `pnpm-lock.yaml`。
- 修改 `frontend/src/components/` 下模块时, 同步更新该模块目录下 `README.md`。
- 修复缺陷先定位根因, 再实施和验证。

## 当前基线阅读范围

本基线根据以下项目内容整理:

- 根目录文档和构建文件: `README.md`, `README_CN.md`, `DEV_GUIDE.md`, `LOCAL_STARTUP_NOTES.md`, `Makefile`, `Dockerfile`。
- 后端入口和关键层: `backend/cmd/server`, `backend/internal/server`, `backend/internal/handler`, `backend/internal/service`, `backend/internal/repository`, `backend/internal/config`, `backend/migrations`, `backend/ent/schema`。
- 前端入口和关键层: `frontend/src/main.ts`, `frontend/src/App.vue`, `frontend/src/router`, `frontend/src/api`, `frontend/src/stores`, `frontend/src/components`, `frontend/vite.config.ts`, `frontend/package.json`。
- CI 和部署: `.github/workflows`, `deploy/config.example.yaml`, `deploy/*.yml`, `tools/start-local.ps1`。
