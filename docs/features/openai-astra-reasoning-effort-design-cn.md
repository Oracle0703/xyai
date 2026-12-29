# GPT-6.3 Astra 推理强度限制

## 线上紧急回退

以下命令用于已部署本版本的 Linux 主机。118 和 124 各自生效，先处理受影响的实例。没有部署本版本时，创建标记不会改变现有服务。

| 情况 | 在目标主机执行 | 验证 |
| --- | --- | --- |
| 服务可用，Astra 请求异常 | `sudo touch /etc/sub2api-astra-effort.disabled` | 无需重启。下一次请求或已有 WS 的下一轮恢复原网关策略 |
| 确认恢复后重新启用 | `sudo unlink /etc/sub2api-astra-effort.disabled` | 只移除本功能的标记。新请求再次执行本地档位规则 |
| 应用无法启动，或关闭规则仍不正常 | `sudo /usr/local/sbin/xyai-astra-release rollback` | 要求已通过下文工具备份并发布。仅重启 `sub2api.service`，回读运行中二进制哈希与本机健康状态 |
| 核对发布和备份 | `sudo /usr/local/sbin/xyai-astra-release status` | 对比旧版、候选、磁盘和运行进程的 SHA-256。该命令不切换版本 |

默认启用。每个命中的 HTTP 请求、每个 WS `response.create` 各检查一次本地标记，当前请求、同轮重试和历史重放复用同一决定。已经发送的请求和历史内容不追溯修改。关闭时同时停用本地档位注入、后缀移除、Astra 专属模型继承、回放同步和压缩换模处理。原有分组映射与拒绝、Chat 默认档位、Grok 逻辑和模型兼容校验继续生效。

标记只看路径是否存在，不读文件内容。路径只能由运维控制，放在服务进程可访问的本地文件系统。自定义位置可在启动环境指定 `SUB2API_ASTRA_EFFORT_DISABLE_FILE` 的绝对路径，之后在该路径创建或移除文件即可。使用自定义路径时不得再用上表默认路径。相对路径或权限等检查异常会停用本地规则。Windows 本地开发未指定路径时保持启用。首次判断及状态变化会记录 `[Astra] local effort rule enabled=...`，`marker_check_failed=true` 表示标记检查异常。该记录在下一次命中时产生。

**回退验收** 先确认本机 `/health` 返回 HTTP 200 且 `status=ok`，再验证真实转发。选择允许 max 且没有额外映射的专用测试分组，比较同一请求的用户档位和实际出站档位。请求 max 时，开启应为 max / 当前全局档位（默认 medium），关闭应为 max / max。另测未传档位、已有 WS 续轮及其他模型。仅有健康通过不能证明推理档位正常。

## 首次发布与备份

推荐先写入禁用标记，在一台主机上完成替换，确认关闭状态与旧版一致，再移除标记启用。验证后再处理另一台。发布工具不操作标记。先确认旧版与本次候选使用兼容的数据库结构和配置。此功能没有新增迁移，应用重启仍会按项目原有流程检查其他待执行迁移。

1. 按 [生产源码部署](../../llm-wiki/wiki/ops.md#生产源码部署) 逐机核实 `systemctl show sub2api.service -p User -p Group -p ExecStart -p MainPID`、进程监听端口及健康路径。工具适用 Linux、Python 3.8+、`sub2api` 账号和直接执行绝对路径 `server` 的 systemd 服务。拒绝符号链接或目标不符。用受信任的已审核工具副本安装，不能让应用用户写入运维工具。
2. 先构建前端，再按现有嵌入式后端构建命令将输出改为 **同目录 `bin/server.next`**。不可预先覆盖正在运行的 `bin/server`。核对可信构建产物 SHA-256，保留足够空间存放新旧程序与临时文件。
3. 以下在仓库根目录运行。示例路径及端口来自 118 的历史部署，必须替换为目标机实测值。`EXPECTED_SHA256` 填本次可信候选的 SHA-256。

```bash
sudo install -o root -g root -m 0750 tools/astra_release.py /usr/local/sbin/xyai-astra-release
sudo touch /etc/sub2api-astra-effort.disabled
sudo /usr/local/sbin/xyai-astra-release status
sudo /usr/local/sbin/xyai-astra-release deploy \
  --candidate /opt/sub2api/backend/bin/server.next --port 52997 \
  --sha256 "${EXPECTED_SHA256:?请提供候选程序的可信 SHA-256}"
```

[发布工具](../../tools/astra_release.py) 先核对当前服务、运行文件、候选哈希及本机健康，将旧程序和清单保存在 root 专属的 `/var/lib/xyai-astra-release/saved/`，校验成功才在同目录原子替换。重启命令失败、运行哈希不符或重启后 60 秒健康检查窗口内未恢复，会尝试自动回退，发布命令以非零退出并报告回退是否确认。60 秒不包含 systemd 命令耗时。断电或进程被强制终止后可用手动回退命令。

**0.2.31 起的进程模型。** 工具核对的是 systemd MainPID 的程序。默认模式下 MainPID 是 Supervisor，请求由它的子进程 Worker 处理。本工具用 `systemctl restart` 替换，两者一起更新，流程不变。若中途用热重载（`SIGUSR2` 或后台重启按钮）换过程序，Supervisor 仍是旧程序，`status`、`deploy` 会因哈希不符拒绝执行，先 `systemctl restart sub2api` 再操作。

该工具只管理这一对版本，不会覆盖不同的备份或回退无关版本。已恢复且健康时再次执行不会再重启。回退不修改 Git、数据库、配置、Nginx 或 Redis。若备份未创建、损坏、服务指向其他程序或回退未确认，停止后续发布，检查 `status`、`journalctl -u sub2api` 和可信发布备份。二进制切换会中断当前连接，优先使用热开关。

## 适用范围

网关只对同时符合下列条件的用户请求执行本地规则。

- 客户端原始模型为 `gpt-6.3-astra` 或等价拼写。沿用 OpenAI 的大小写与分隔符归一化，允许一个 `openai/` 前缀，以及 `none`、`minimal`、`low`、`medium`、`high`、`xhigh`、`max` 档位后缀。
- 本次选中的账号属于 OpenAI，渠道和账号映射后的实际模型经 `openai.GPT63ModelID` 识别为同一型号。

例如，`gpt_6.3_astra`、`openai/gpt-6.3-astra`、`gpt-6.3-astra-max` 均命中。先按原名路由和映射，再消费强度后缀，不能让后缀覆盖实际档位。账号将标准名固定到 6.3 日期快照时生效并保留快照。

客户端直接请求日期快照、`-openai-compact`、其他命名空间、其他模型或映射到 Astra 的业务别名时不生效。用户请求 Astra 但实际转给其他型号时，沿用该型号的规则。HTTP 和 WebSocket 都按本次转发判断。

## 全局档位与分组档位

档位只有一个含义：**未指定时用它，请求更高时降到它，请求更低时不动**。唯一例外是 none、minimal：Astra 没有这两档，最高按 medium 处理，见[档位与优先级](#档位与优先级)。先看分组有没有自己的档位，没有才用全局档位。

| 配置 | 位置 | 说明 |
| --- | --- | --- |
| 全局档位 | 系统设置 → 网关 → “GPT-6.3 Astra 思考档位（全局）” | 可选关闭（不限制）、low、medium、high、xhigh、max，默认 medium。存于 `settings` 表的 `openai_astra_reasoning_effort`，关闭存为 `off` |
| 分组档位 | 该分组的“推理强度映射”，类型精确，模型 `gpt-6.3-astra`，请求值 `max`，转发值为该分组的档位 | 此后该分组不受全局档位影响。删除映射即恢复跟随全局。不增加数据库字段 |

例如全局为 medium，分组 A 配 `max` 转 `xhigh`。全局改为 high 后，其他分组变为 high，分组 A 仍是 xhigh。

- **生效时间。** 全局档位保存后本实例立即生效，共用数据库的其他实例最迟 60 秒。118 与 124 分别设置。已有 WS 连接从下一轮使用新值。分组的上限和映射保存后新请求生效，已有 WS 连接沿用建连时的分组设置，需重连。数据库读取失败时沿用上次读到的档位，从未读到时用 medium。
- **没选过档位的 Codex 用户靠模型目录跟随。** Codex 把目录的 `default_reasoning_level` 当作明确档位发出（`codex-rs/core/src/client.rs` 的 `build_reasoning`），转发时无法与用户主动选择区分。因此网关下发目录时，把 6.3 Astra 的默认档位改成该分组未指定时会补的档位，细节见[模型目录默认档位](#模型目录默认档位)。
- **`max` 转 `max` 表示不限制。** 等同只对该分组关闭本地规则，未指定档位、持久推理、回放和压缩重试都回到网关原有行为，未指定时不补档位。需要未指定时也有固定档位，应改用 `max` 转 `xhigh` 等具体档位。
- **不限制的分组也支持用后缀选档。** 只用后缀选了 low 至 max 的请求（如 `gpt-6.3-astra-max`，没有档位字段）仍走本地规则，按 max 为当前档位处理：去掉后缀，把所选档位写成明确的档位字段发出，实际发送、用量和计费一致。它与档位字段一样受分组上限和拒绝规则约束。`-none`、`-minimal` 后缀，以及同时带档位字段的请求，仍按上一条回到网关原有行为。
- **全局设为“关闭（不限制）”，等同给所有没有分组档位的分组配 `max` 转 `max`。** 网关不补也不降档位，后缀选档的处理与上一条相同，Codex 目录恢复原默认档位（内置目录为 low）。有分组档位的分组不变，要一起放开须删除或改掉它的映射。分组上限和全部映射（含对全部模型生效的改写类映射）按网关原有策略执行。none、minimal 不再转成 medium，由通用模型校验处理。已有 WS 连接从下一轮生效。日常放开用这一项，紧急开关留给后台不可用或规则本身异常时。旧版程序不认识 `off`，回退后按 medium 执行。
- **全局设为 max 与关闭不同。** 本地规则仍在执行，未指定时会补成 max。
- 只有模型名就是 `gpt-6.3-astra` 且请求值为 `max` 的映射才算分组档位，类型为前缀或后缀也识别，同时存在时精确优先。对全部模型生效的规则、更宽的前缀（如 `gpt-6.3`）、其他型号、其他请求值、转发值为拒绝或 minimal，都不算。模型名须写标准名 `gpt-6.3-astra`（不区分大小写），`gpt_6.3_astra`、`openai/gpt-6.3-astra` 等等价拼写不识别为分组档位。其他改写类映射对 Astra 仍不生效，拒绝类映射仍生效。
- 分组的推理强度上限优先于两种档位。未指定及 none、minimal 遇到更低的上限时取上限，超限策略为 `deny` 也不拒绝，因为用户没有请求更高档位。
- **映射管用户能要什么，上限管最终能发出什么。** 映射只检查用户明确写的档位，不检查网关补的档位，改写类映射对 Astra 本就不生效。例如分组对全部模型（或用 `gpt-6.3` 这类更宽的前缀）把 high、xhigh、max 都转 medium，全局调到 xhigh 后，未指定的请求按 xhigh 转发，明确的 high 也按 high 转发。若这三条映射的模型写的就是 `gpt-6.3-astra`，其中 `max` 转 medium 本身就是分组档位，该分组固定为 medium，不随全局变化。分组配 `high` 转拒绝、全局为 high 时，明确的 high 被拒绝，未指定的请求仍按 high 转发。要硬性限制 Astra，把分组的推理强度上限设到想要的档位，或给该分组配分组档位。上限对组内全部型号生效，Composite 分组里的 Claude 也受约束；分组档位只管 Astra，但紧急开关停用后只剩对明确 max 的改写（见本节最后一条）。调高全局档位前先做[上线与调档前检查](#上线与调档前检查)。
- 按处理本次请求的分组判断。请求回落到另一个分组时，以新分组的档位为准。
- 用量与计费使用实际档位，渠道的推理等级倍率、`OpenAIHighEffortFirstOutputTimeoutSeconds` 首包超时也随之变化。上调全局档位会提高所有跟随分组的消耗。已知偏差：池化 WS 在全局档位变化后补发整段历史的那一轮，用量档位取自历史里旧的 `configuration_update`，与实际出站档位不同。用户在会话中途自己改档位时同样发生，加入全局档位之前就存在。`sendAndRelay` 的用量取自同步前的请求，2026-12-23 用模拟上游复现：每次改档只错一轮，出站档位不受影响，渠道配置了推理等级倍率时该轮金额也按旧档位算。
- 紧急开关停用本地规则时，全局档位不再执行，分组档位的映射退回普通映射：只在请求的模型名按字面命中该映射、且档位写在字段里时，把明确的 `max` 改写成转发值，其他档位和未指定的请求不受它影响。例如分组档位为 low 时，对 `gpt-6.3-astra` 明确的 max 按 low 转发，xhigh 仍按 xhigh 转发。Responses 和 Chat 的等价拼写（`gpt_6.3_astra`、`openai/gpt-6.3-astra`）、`-max` 后缀，以及未带 `model` 的 WS 续轮不命中，max 原样转发；停用期间也要压住这些请求的分组须设上限。用户请求 Astra 但渠道或账号把它转给其他型号时同样按普通映射处理；Composite 路由改写模型名后，映射仍按客户端请求的公开模型名匹配（0.2.33 起沿用上游，此前按改写后的名字匹配）。

### 上线与调档前检查

- **默认配置上线也会改变 Codex 用户的档位。** 没选过档位的 Codex 用户会从 low 升到 medium，原因见[模型目录默认档位](#模型目录默认档位)。先上一个站点，观察一天 Astra 用量再上另一个。
- **上线前**在 118、124 各执行第一条查询。查到的分组已有模型为 `gpt-6.3-astra`、请求值为 `max`、转发值为 low 至 max 的映射，上线后会被当成分组档位，逐个确认转发值是否就是想要的档位。转发值为 max 的分组上线后不再执行本地规则。
- **每次调高或关闭全局档位前**在该站点执行第二条查询，查到的是有映射的分组。上限不为空且不高于当前全局档位的不受影响，已有分组档位的（第一条查询能查到）不跟随全局，都可跳过。其余分组逐个确认是否靠映射限制 Astra，是则先把上限设到想要的档位，或改配分组档位。关闭后映射会恢复执行，但仍管不到未指定的请求。
- **改完分组后等已有 WS 连接重连，再调全局档位。** 已有连接下一轮就用新的全局档位，分组设置却还是建连时的，刚设的上限或分组档位管不到它们。连接轮间空闲 300 秒（`gateway.openai_ws.ingress_inter_turn_idle_timeout_seconds`）才断开，持续使用的会话不会自己断，要立即生效须重启服务。

```sql
-- 上线前：已有的 Astra max 映射，上线后成为分组档位
SELECT id, name, max_reasoning_effort, reasoning_effort_mappings
FROM groups
WHERE deleted_at IS NULL
  AND EXISTS (
    SELECT 1
    FROM jsonb_array_elements(
      CASE WHEN jsonb_typeof(reasoning_effort_mappings) = 'array'
           THEN reasoning_effort_mappings ELSE '[]'::jsonb END
    ) m
    WHERE lower(trim(m->>'model')) = 'gpt-6.3-astra'
      AND lower(trim(m->>'from')) = 'max'
      AND lower(trim(m->>'to')) IN ('low', 'medium', 'high', 'xhigh', 'max')
  );

-- 调高全局档位前：有映射的分组，重点看上限为空或高于当前全局档位的
SELECT id, name, platform, max_reasoning_effort, reasoning_effort_mappings
FROM groups
WHERE deleted_at IS NULL
  AND platform IN ('openai', 'composite')
  AND jsonb_typeof(reasoning_effort_mappings) = 'array'
  AND reasoning_effort_mappings <> '[]'::jsonb;
```

## 模型目录默认档位

`astraCodexCatalog.apply` 在五条目录生成路径计算 ETag 之前改写 `default_reasoning_level`：固定账号、实时转发、按账号映射生成、本地兜底、Composite。目录里的其他字段和型号不动，默认值已相同则保留上游原文与 ETag。

- **取值。** 分组档位或全局档位（关闭时不改目录），再按分组上限取低。客户端会把它当明确选择发回，所以先用分组的映射拒绝和超限规则检查，会被拒绝就不改，避免没选过档位的用户收到 403。只靠 `high` 转拒绝的分组在全局为 high 时因此保持目录原值。
- **不改的情况。** 分组不限制、全局关闭且分组没有自己的档位、上限为 minimal、紧急开关停用、目录未提供该档位、名称带档位后缀、日期快照和业务别名。渠道、Composite 路由或任一可用账号把该名称映射到其他型号时也不改，以免把默认档位带给别的型号。
- **默认配置也会改。** 内置目录的 6.3 Astra 默认是 low，旧规则保留明确的 low，所以没选过档位的 Codex 用户原先实际按 low 转发。全局为默认 medium 时目录默认也会改成 medium，这批用户在目录刷新后升到 medium，用量随之上升。这是本功能的预期效果，没有哪个全局值能让接口未指定（medium）和 Codex 未选（low）同时保持原样。
- **生效时间。** 客户端重新下载目录后生效。Codex 缓存目录 5 分钟，网关的 ETag 对照表最长保留 10 分钟，在线客户端预计 15 分钟内更新。紧急开关停用后同样要等目录刷新，其间已缓存的默认档位会按明确选择转发，全局或分组设得较高时要留意。超限策略为拒绝的分组调低上限，或分组新增拒绝类映射后，已缓存旧默认档位的客户端在目录刷新前会被拒绝：HTTP 返回 403，WebSocket 以策略违规（1008）关闭。
- **不会跟随的客户端。** 用户在 `/model` 或配置文件中选过档位，使用本地 `model_catalog_json`，或不从网关下载目录。“使用密钥”弹窗生成的 Codex 配置不写 `model_reasoning_effort`，否则用户没有主动选过也会算作明确选择，而且对所有型号生效。0.2.32 之前在弹窗点过“获取目录”再复制的旧配置可能带有这一行，删掉才会跟随。

## 档位与优先级

下表的“当前档位”指[全局档位与分组档位](#全局档位与分组档位)得出的分组档位或全局档位，默认 medium。

| 用户本轮选择 | 网关目标档位 |
| --- | --- |
| 明确指定 `low` 至 `max` | 取用户选择与当前档位中较低的一个，先通过原有分组检查，仍受更严格上限约束 |
| 未指定，或无法识别的档位 | 当前档位，分组上限更低时取上限 |
| `none`、`minimal` | medium 与当前档位中较低的一个，分组上限更低时取上限。用户要的是少推理，不随档位上调 |
| Codex 的 `disabled` 或 Responses 的 `reasoning.experimental.persistent` 对象 | 移除持久推理设置，使用当前档位，保留同级配置 |

- Responses 和 WS 优先取本轮最后一条可识别的 `configuration_update`，再看持久推理及显式字段，最后才看模型后缀。Chat 优先用 `reasoning_effort`，Responses 优先用 `reasoning.effort`。例如 `-max` 配显式 low 按 low，`-low` 配显式 high 按 high 检查后再按当前档位处理，默认档位下转为 medium。动态更新使用规范值，`l-ow` 记 low，`x-high` 记 xhigh，保留 disabled。
- Messages 的原生声明优先。先看 `thinking.type=disabled`（对应 none），再看 `output_config.effort`。在首次分组改写前保存用户选择。切换分组后要检查原值和当前声明，映射拒绝优先。即使混入其他协议字段，也不能掩盖拒绝。先检查声明，再检查目标档位，403 应说明真实原因。
- 规范化上限及超限动作。显式超限仍按组策略降档或拒绝。若上限为 `minimal`，Astra 无可用档位，网关拒绝并说明最低档位为 low，既有前置拒绝仍可先行生效。不能用改写为 medium 绕过拒绝。
- 本地拒绝发生在选定账号之后，与账号无关。`ReportOpenAIAccountScheduleResult` 遇到策略拒绝直接返回，不计入账号健康与调度错误率。
- 不改变全局 Chat 默认配置、工具和 Fast 策略。兼容层删除回放项后重新定位当前更新，WS 池化和 HTTP 桥补回历史后只同步实际出站副本。缺少顶层档位时不向历史写入空值。
- 热开关仅由本机运维控制，不增加后台表单、数据库字段或管理 API（档位和“关闭（不限制）”另有后台设置，两者互不影响，任一放开即不限制没有分组档位的分组）。客户端无需修改。

## 代码地图

以下文件位于 `backend/internal/`。

| 位置 | 维护要点 |
| --- | --- |
| `service/openai_astra_switch.go` | `astraEffortEnabled` 检查本机文件，`withAstraHTTPSwitch` 固定 HTTP 请求决定。WS 由 `beginAstraWSTurn` 按轮读取。关闭时原始分组策略仍保留。`astraGroupLevel` 从映射识别分组档位，`astraUnrestricted` 表示该档位为 max，或没有分组档位且全局为 `off`，`astraSuffixOnly` 识别只用后缀选档的请求，这类请求在不限制的分组里仍走本地规则。`beginAstraHTTPAttempt` 是三个公开 HTTP 转发函数的统一入口，为本次尝试固定全局档位；不限制的分组只在本次尝试的 context 中改为关闭，不写回调用方，否则切组后会沿用。WS 的放开判断不进入按轮缓存，因为换账号时会重建 hooks。`beginAstraWSTurn` 返回本次固定的全局档位，空值表示不执行本地规则；后续步骤只用这个返回值，不能再读一次设置，否则处理途中保存 `off` 会把未指定的请求补成 max。 |
| `service/setting_openai_astra_effort.go` | 全局档位的校验、60 秒进程内缓存与保存后立即更新。刷新时用 CAS 写回，避免旧读数覆盖刚保存的值。`refreshCachedSettingsAfterWrite` 在写入成功但回读失败时也要更新该缓存。 |
| `handler/admin/setting_handler{,_update,_audit}.go`、`handler/dto/settings.go`、`service/setting_{parse,update}.go`、`service/settings_view.go`、`frontend/src/views/admin/SettingsView.vue` | 全局档位的读取、保存与审计链路。漏掉 `setting_handler_update.go` 的映射时保存仍返回成功，但档位不变，由 `TestAstraLevelSettingHandler` 锁定。 |
| `service/openai_astra_codex_catalog.go` | 改写 Codex 目录的默认档位。接入点为 `BuildGroupConfiguredCodexModelsManifest`、`MergeGroupConfiguredCodexModels`（固定账号与实时转发）、`BuildLocalCodexModelsFallbackManifest`、`BuildCodexModelsManifestForGroup`，新增目录出口时也要接入。 |
| `handler/composite_platform.go` | 在分组策略前通过 `WithAstraOriginalEffort` 保存用户本轮选择，区分持久推理和降档后的固定档位。 |
| `service/openai_gateway_astra_effort.go` | `astraModelChoice` 限制等价拼写范围，`normalizeAstraEffort` 按 `astraLevel` 判定档位，HTTP、三种 WS 路径和压缩重试共用。`astraHTTPPolicy` 与 `prepareOpenAIWSTurnEffort` 负责把已固定的全局档位带入策略。优先取 Composite 公开模型，再取渠道映射前模型，直接调用时回退请求体。 |
| `service/openai_gateway_forward.go`、`openai_gateway_chat_completions*.go`、`openai_gateway_messages*.go`、`openai_gateway_responses_chat_fallback.go` | 在协议转换前改写强度，保留原始路由名。`astraHTTPWire` 在映射后处理强度后缀。Messages 续链和身份恢复重试复用已处理的请求，不重复进入公开包装函数。 |
| `service/openai_reasoning_effort_policy.go`、`openai_gateway_request_body.go` | 输入扫描用上游的 `latestResponsesInputEffort`，可识别条件来自 `recognizedResponsesEffort`。本地 `latestReasoningEffortUpdate` 只封装这两者，供 Astra 调用。固定字段与更新指令共用映射和限档逻辑。`openAIHTTPReasoningPolicy` 区分分组原有行为和主动补值时的上限检查。 |
| `service/openai_ws_forwarder_ingress.go`、`openai_ws_v2_passthrough_adapter.go` | 池化、透传及 HTTP 桥逐轮处理。续轮可省略模型并继承会话模型，切换模型后重新判断。 |
| `service/openai_compact_fallback.go`、`openai_gateway_passthrough.go` | 原生压缩重试换模时，离开 Astra 要恢复分组处理后的原档位，回到 Astra 要重新计算并取回用户原始档位。计费以实际成功的请求为准。 |

## 压缩换模边界

原生 `/v1/responses` 的 `stream=true` 与 `compaction_trigger` 组合、旧版 `/responses/compact` 都要检查。剥离后缀后目标与首发相同就不再重试。

- 只保存分组处理后的固定值、最新有效更新和用户原始选择。沿用已经清洗过的重试请求，不整块写回 `reasoning`、`thinking` 或 `output_config`，不重放 Astra 专属持久推理。保留摘要和无关实验字段。
- 以回退账号和协议处理 none、OAuth 的 `reasoning.mode` 及 minimal。普通转发将适用的 minimal 改为 none，透传保持其既有做法。OAuth 将 pro 转换成 max 后再次检查上限，不重复执行映射。若移除不兼容的活动更新会暴露旧指令，优先使用合法的原固定档位；不能安全恢复时放弃这次重试。
- 重算实际强度时，当前有效更新优先于固定字段。后缀候选只来自回退目标，不能借用首发模型的高档后缀。流式首包超时也要随实际档位更新。两次实际目标均为其他型号时不执行 Astra 重算。

`OpenAIForwardResult.RequestedReasoningEffort` 保存原始档位，持久推理分别记录 `disabled` 或 `persistent`，未声明时可为空。`ReasoningEffort` 用于实际出站与计费。v0.2.30 起上游先取请求体中最后一条可识别的 `configuration_update`，没有才取固定字段。本地规则启用时顶层与活动更新已同步，两者一致。关闭时不做回放同步，HTTP 桥补回的旧更新与本轮顶层不同时，`ReasoningEffort` 记旧更新的值，`RequestedReasoningEffort` 仍记本轮顶层。例如顶层 high、回放 low，两列分别为 high 和 low。OpenAI 用量入库沿用 `coalesceRequestedReasoningEffort`，请求档位为空时用实际值回填。仅凭两列都为 medium 无法区分用户主动选择与网关补值。

## 合并验收

这是本地转发规则。上游仍可维护模型原生支持的档位和目录元数据。合并时按 [上游同步手册](../upstream-sync/playbook.md#验证清单) 保留上述调用点与行为测试，在 `backend` 目录执行以下命令。

```powershell
go test -tags=unit -count=1 -v ./internal/service ./internal/handler ./internal/handler/admin -run '^(TestAstra|TestForwardPreservesMaxInPayloadAndUsage|TestGPT63|TestOpenAIResponsesUsageReportsConfigurationUpdateEffort|TestForwardResponses_ChatFallbackRecordsSerializedReasoningEffort|TestResponsesCacheableCodexDefaults)'
```

| 必须实际运行的测试 | 核对内容 |
| --- | --- |
| `TestAstraSwitch*`、`TestAstraWSSwitchBetweenTurns`、`TestAstraWSRetryKeepsTurnDecision` | 运行中启停、同请求/同轮决定不变、已有 WS 下轮生效，以及关闭后恢复原校验、模型名和用量。关闭后 HTTP 桥回放的实际用量取回放更新的档位。 |
| `TestAstraLevel*`、`TestAstraGroupLevelRule` | 五种档位乘十种用户选择的完整对照、默认值与改造前逐项一致、分组档位不随全局变化、上限与拒绝、运行中调整（HTTP 与三种 WS）、设置保存（含 handler/admin）、缓存刷新、读取失败、写后回读失败和并发保存。 |
| `TestAstraCatalog*` | 五条目录路径随全局和分组档位变化、ETag 更新与 304、目录默认值被分组接受且与未指定时出站一致，以及不应改写的映射、别名和紧急开关。 |
| `TestAstraUnrestricted*`（service、handler） | `max` 转 `max` 或全局为 `off` 时，HTTP 与三种 WS 路径的出站档位和用量、与热关闭结果一致、已有 WS 连接下一轮启停、只用后缀选档时出站与用量同档且受分组上限约束、同实例其他分组仍受限、分组上限优先，以及切组后不沿用。 |
| `TestAstraHTTPForwardedReasoningEffort` | 真实转发函数与模拟上游，核对原生、透传、协议转换、流式、全局默认、更新指令和用量。 |
| `TestAstraOriginalSelectionAndScope`、`TestAstraHTTPGroupDefaultsAndReplay` | 渠道和 Composite 别名、缺省档位、low 上限下的 none / minimal、分组不兼容和空值防护。 |
| `TestAstraPolicyDenialIsNotAnAccountFailure` | 三类本地策略拒绝不改变账号错误率，真实上游失败仍计入。 |
| `TestAstraResponsesChatGroupSwitch`（handler）、`TestAstraPolicyFollowsFallbackGroup`（service） | Responses 和 Chat 切组后改用新分组的档位、上限和“不限制”，覆盖单目标和账号池。 |
| `TestAstraMessagesGroupSwitch`（handler）、`TestAstraMessages*`（service） | 切组前原值、普通和账号池分流、声明值拒绝、日期快照与主名精确拒绝、续链重试和用量。 |
| `TestAstraWSTurnEffort`、`TestAstraWSMissingEffortHonorsStricterGroupLimit`、`TestAstraWSPassthroughSessionSwitchAndScopedDeny` | 三种 WS 路径的逐轮请求与用量、继承、换模、输入下标变化、降档和拒绝。HTTP 桥还要确认历史回放后顶层字段与最后有效更新一致。 |
| `TestAstraWSModelEffortAndInheritance` | 不同模型名、强度后缀、显式覆盖和会话继承。 |
| `TestAstraCompactFallbackEffort`、`TestAstraCompactRetryGuardrails`、`TestAstraLegacyCompactNeverRetriesSameModelWithSuffix` | 真实流式压缩请求形状、普通与透传的清洗差异、动态更新、组上限及同名去重。 |
| `TestForwardPreservesMaxInPayloadAndUsage`、`TestGPT63*` | 保留流式和非流式的原始 max / 实际 medium 断言，同时保留旧型号、别名和模型原生能力的对照。 |
| `TestOpenAIResponsesUsageReportsConfigurationUpdateEffort`（handler）、`TestForwardResponses_ChatFallbackRecordsSerializedReasoningEffort`、`TestResponsesCacheableCodexDefaults` | 上游用例，v0.2.30 合并时加入本地预期。前两个按开关两态运行：关闭时保持上游原断言，开启时核对取最后可识别更新、保留 low、其余转 medium 的出站与用量。第三个核对 Astra 的活动更新被限到 medium 且缓存前缀位置不变。后续合并不能改回只测上游预期。 |

## 验证状态

2026-12-14 在 `feature/hy/10248_astra_reasoning_effort` 本地验证。上方合并验收命令通过 44 个顶层测试，无跳过（2026-12-15 补充 low 上限与账号统计用例后复跑）。包括 31 个 HTTP 转发场景、19 个流式压缩重试场景、三条 WebSocket 路径各 24 轮对话，以及 Messages 跨组选择、精确拒绝、内部重试与用量记录。2026-12-17 在 v0.2.30 合并分支 `feature/hy/10249_merge_sub2api_230` 复跑扩充后的命令，47 个顶层测试通过，无跳过。2026-12-22 在 0.2.31 上加入全局档位、分组档位与模型目录默认档位后复跑，61 个顶层测试通过，无跳过，`internal/service`、`internal/handler`、`internal/server` 全量单元测试与设置页测试通过。全局为 medium 且分组没有 Astra 的 `max` 映射时，请求规则与改造前逐项一致。已有该映射的分组上线后改按分组档位处理，见[上线与调档前检查](#上线与调档前检查)。目录默认档位也不在此列：没选过档位的 Codex 用户会从 low 升到 medium，见[模型目录默认档位](#模型目录默认档位)。两条[分组检查 SQL](#上线与调档前检查)同日在本机临时 PostgreSQL 上用样例分组验证，未在 118、124 执行。2026-12-23 并入 0.2.32 并加入不限制分组的后缀选档后，在 `feature/hy/10252_merge_sub2api_232` 复跑，62 个顶层测试通过，无跳过。2026-12-29 在 main（0.2.33）上加入全局“关闭（不限制）”后复跑，65 个顶层测试通过，无跳过，`internal/service`、`internal/handler`、`internal/server` 全量单元测试与设置页测试通过。尚未在线上实例实测，也未用真实 Codex 客户端验证目录刷新时间。

热关闭后与 `main@24b8b9f34` 对照 7,764 个 HTTP 场景和 10 个跨组 Messages 场景，观测的关键出站字段、错误和用量结果一致。该对照基于 0.2.29，未在 0.2.30 上重跑。0.2.30 起关闭状态对应上游的新用量口径，带 `configuration_update` 的请求其实际档位不再与该基线一致。另在同一进程和三种 WS 连接中验证开、关、再开，覆盖当轮决定不变和下一轮生效。仓库根目录运行 `python -B -m unittest discover -s tools -p test_astra_release.py`，9 个发布工具用例通过。文件替换和哈希核验使用临时文件，systemd、进程及本机健康响应使用模拟，尚未在真实 Linux 服务执行发布或回退。

引入热开关前，使用当时的修复前后快照对照 2,152 组模拟请求。1,920 组完全一致，232 组差异集中在 Astra 标准名与已知档位后缀。其他型号、直传日期快照、业务别名、渠道与 Composite 别名对照均无差异。该对照记录出站请求、转发结果和拒绝状态，单独的 WebSocket 回环测试覆盖会话与回放行为。

以下命令在 `backend` 执行通过。测试使用本机回环连接和模拟上游，尚未验证真实供应商或生产部署。

```powershell
go test -mod=readonly -p 2 -count=1 -tags=unit -timeout 25m ./internal/service ./internal/handler ./internal/pkg/apicompat ./internal/pkg/openai
go vet -mod=readonly -p 2 -tags=unit ./internal/service ./internal/handler ./internal/pkg/apicompat ./internal/pkg/openai
go build -mod=readonly -p 2 ./...
golangci-lint run --timeout 12m --concurrency 2 --max-same-issues=0 --max-issues-per-linter=0 ./internal/service ./internal/handler
```

工具链使用 Go 1.27.5 和同版 Go 构建的 golangci-lint 2.14.0，静态检查结果为 0 项。
