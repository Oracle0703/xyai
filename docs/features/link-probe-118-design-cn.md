# 118 双向链路探针

截至 2026-12-08 11:05（北京时间），118 的主采集器和 UDP 应答端均已停用；内网客户端仍在运行，124 采集器仍有新样本。三处安装包均为 `831fabe2db14`。各服务、观测窗口及源码版本见 §10。

## 1. 目标与范围

要回答的问题：某个时间窗口内请求变慢时，问题在哪一段、哪个方向、属于哪种机理。

- 段与方向：客户端 ⇄ 118、118 ⇄ 上游，各分两个方向，共四个（§3）。
- 机理：带宽饱和、路径拥塞、随机丢包、突发丢包、乱序、MTU、118 本机丢弃、对端接收慢、建连丢包，以及“链路正常，慢在上游服务”（§4）。带宽饱和只是其中一种，不能作为默认解释。
- 阶段 1（本轮实施）：独立采集器、主动探针、事件分类和日报。不改 sub2api 代码与配置，不重启任何现有服务。
- 阶段 2（未批准，不在本轮）：网关请求级埋点（§12）。

非目标：

- 不做生产链路吞吐压测。
- 不向 OpenAI 发送带凭据的探测请求。
- 不记录请求正文、API Key、Token。
- 不调整 sysctl、qdisc、拥塞算法、路由（探针只观测，调优另议）。

## 2. 已核实的现状

依据是 2026-11-24/25 在 118 上的一次性采集。采集器与分析报告在仓库外 `E:\tmp\xyai-network-workday-20261125\`（`monitor.py`、`analysis-report.md`），服务器原始证据在 `/var/tmp/xyai-netdiag-workday-20261125/data/`。

历史 PCAP 留存（2026-12-01 清理后）：11-25 工作日保留 10:50、16:50、17:00 开始的客户端和上游切片；11-26 保留 10:45–11:15、16:50–17:20 两个三路窗口及编号 079 的三路对照。其余已清理的时段可用原有指标和日志对比，逐包复核限于留存片段。11-24 的 IPv6 专项抓包仍保留。

拓扑：

- 客户端直连 sub2api 监听的 52997 端口（明文 HTTP，前面没有反向代理），走 `eth0`。
- sub2api 直连 `chatgpt.com`、`api.openai.com` 的 443 端口，路由经隧道接口 `looped-network`，外层走 `eth1`。中间没有应用层代理，118 上的上游 TCP 连接端到端到 OpenAI 边缘，RTT 约 130 ms。
- 隧道对端和公司出口由网络部管理，本项目登录不了，也没有它们的利用率、队列和丢弃数据。
- 主机存在策略路由（旧采集器读过路由表 2）。118 已装 Netdata。
- 具体地址、登录方式不写入仓库，由预检（§9）在服务器上读取。

11-25 工作时段（09:00–19:00）的数字：

| 方向 | 发送字节 | 重传字节占比 | RTT |
| --- | ---: | ---: | --- |
| 118 到上游（chatgpt.com） | 221.4 GB | 0.042% | 中位 130 ms，P95 136 ms，最大 272 ms |
| 118 到客户端 | 8.5 GB | 0.332% | 各样本最大值的中位 342 ms，P95 637 ms，最大 7.7 s |

- 重方向是请求体上行：118 发往上游的字节是发往客户端的约 26 倍。
- 上游发送队列在 23% 的样本中达到 1 MiB。
- 客户端 RTT 与接口发送速率的相关系数约 0.03。
- 网卡 errors、dropped 增量为 0；`TcpBacklogDrop`、`TCPReqQFullDrop`、`Ip.InDiscards`、`Ip.OutDiscards` 增量为 0。
- IPv6 新建连接有 SYN 无响应、约 300 ms 后回退 IPv4 的情况。
- 接口发送峰值：`looped-network` 302 Mbps，`eth1` 327 Mbps。额定带宽未知，算不出利用率。

旧采集器留下的缺口，本设计要补上：

1. 只有 118 作为发送方的证据（重传），两个入方向没有丢包证据。
2. 客户端组只记“所有活跃连接里的最大 RTT”，一个差客户端就能拉高整组，分不出单客户端还是多客户端。
3. 没有主动探针，没有按方向的丢包率和突发长度。
4. 没有额定容量，无法判定饱和。
5. 只运行一天，抓包不设上限（当天 18.8 GB）。

## 3. 方向命名

所有输出统一使用下列代号，不使用“上游”“下游”“上行”“下行”作字段名。

| 代号 | 方向 | 118 的角色 | 承载内容 |
| --- | --- | --- | --- |
| `c2s` | 客户端到 118 | 接收方 | 请求体 |
| `s2c` | 118 到客户端 | 发送方 | 响应与流式输出 |
| `s2u` | 118 到上游 | 发送方 | 转发的请求体（重方向） |
| `u2s` | 上游到 118 | 接收方 | 上游响应 |

118 是发送方时，内核有该方向的重传、拥塞窗口和交付速率。118 是接收方时，内核只有乱序到达计数，证据等级较低，需要双向探针或抓包补强。

旧版 `ss` 在 118 上不输出 `rcv_ooopack`。因此主采集器只有在采样得到接收侧乱序比例，或同一窗口已有 UDP 丢包结果时才生成 `c2s` / `u2s` 方向事件。内网机的 `peer_report.py` 目前是离线对照入口，未注入主采集器。eth0 的共享利用率单独记为 `shared` 观察项，不归因到任一客户端方向。

## 4. 判定模型

| 机理 | 特征 | 采集证据 |
| --- | --- | --- |
| 带宽饱和 | 吞吐顶到额定值，RTT 和重传随负载上升 | 接口利用率（需配置额定容量）、qdisc 积压与丢弃、重传占比 |
| 路径拥塞 | RTT 和抖动先升，随后丢包，有时段规律，多个连接同时受影响 | 活跃连接 `rtt/minrtt` 中位数、双向探针 RTT 与抖动、`mtr` |
| 随机丢包 | 丢包持续但 RTT 平稳，与负载无关 | 重传占比或探针丢包升高，同时 `rtt/minrtt` 接近 1 |
| 突发丢包 | 平均丢包很低，但出现秒级停顿 | 探针连续丢包长度、处于超时退避的连接数、`TCPTimeouts` 增量 |
| 乱序 | 多余的快速重传 | `TCPDSACKRecv`、`TCPSACKReorder`、连接的 `reord_seen`、探针迟到包 |
| MTU | 小包和握手正常，大请求体卡住 | 禁止分片的大包探测、连接的 `pmtu` 与 `mss` |
| 本机丢弃 | 与链路无关 | `ListenOverflows`、`ListenDrops`、`TCPBacklogDrop`、`TCPRcvQDrop`、softnet 丢弃、qdisc 丢弃、conntrack 占用 |
| 对端接收慢 | 118 被对端窗口限制 | 连接的 `rwnd_limited` 占 `busy` 的比例 |
| 建连丢包 | 新连接偶发慢 1 秒或更久 | 建连探针耗时达到 1000 ms、`TCPSynRetrans`，IPv4 与 IPv6 分开 |
| 慢在上游服务 | 链路指标正常，首字或生成阶段变慢 | 同窗口无链路事件，建连探针正常 |

每个方向的丢包证据：

| 方向 | 主证据 | 辅证据 |
| --- | --- | --- |
| `s2c` | 客户端连接的重传字节占比 | 双向探针该方向丢包率 |
| `c2s` | 同窗双向探针该方向丢包率 | 客户端连接的接收乱序比例、抓包；无这些证据时方向保持未知 |
| `s2u` | 上游连接的重传字节占比、`delivery_rate`、`busy` 与 `sndbuf_limited` | 建连探针、`mtr` |
| `u2s` | 上游连接的接收乱序比例 | 抓包；若网络部提供隧道对端应答端，则加双向探针；无证据时不生成方向事件 |

范围判定：同一窗口内受影响的客户端前缀只有一个（活跃前缀不少于 5 个）记为单客户端；受影响前缀占活跃前缀 30% 以上且不少于 3 个记为多客户端。前缀按 IPv4 /24、IPv6 /48 聚合。

## 5. 采集设计（阶段 1）

### 5.1 连接采样

沿用旧采集器的方式：`ss -HtinpeO state established '( dport = :443 or sport = :52997 )'`，只取 sub2api 进程的连接：systemd MainPID 加上它的同名直接子进程（`collector.py#service_pids`）。0.2.31 起 MainPID 默认是只持有监听端口的 Supervisor，业务连接都在子进程 Worker 上，热重载时新旧两个 Worker 并存；插件进程名不同，不计入。工作日 09:00–19:00 每 5 秒一次，其余时间每 30 秒一次。

分组：本地端口 52997 的归 `client`；对端地址属于配置的上游域名解析结果的按域名分组（默认 `chatgpt.com`、`api.openai.com`，解析结果每 15 分钟刷新）；其余 443 连接归 `other_upstream`。

在旧字段之外解析：`cwnd`、`ssthresh`、`rttvar`、`minrtt`、`mss`、`pmtu`、`lost`、`sacked`、`reord_seen`、`dsack_dups`、`delivery_rate`、`pacing_rate`、`busy`、`rwnd_limited`、`sndbuf_limited`、`notsent`、`backoff`、`app_limited`、`rcv_rtt`、`rcv_space`、`rcv_ooopack`、`data_segs_in`、拥塞算法名。

运行包 `831fabe2db14` 对 `ss` 省略的计数器区分零和未知。当前行显式含 `bytes_sent` 时，缺省的 `bytes_retrans` 取零；显式含 `busy` 时，缺省的两个限窗计数取零。采集进程也会记住本机已输出过的相关计数器，后续省略时补零。没有这些依据的字段保留 `null`，例如旧版 `ss` 从未输出的 `rcv_ooopack`。

每个样本按组、并在 `client` 组内按前缀输出：

- 连接数、活跃连接数（本区间有收发字节）。
- 发送、接收、重传字节增量与重传占比。
- 活跃连接的 RTT 分布（P50、P90、最大），`rtt/minrtt` 的 P50 与 P90。
- 处于超时退避的连接数（有未确认数据且 `backoff` 大于 0）。
- `rwnd_limited`、`sndbuf_limited` 增量占 `busy` 增量的比例。
- `rcv_ooopack` 增量与 `data_segs_in` 增量。
- `s2u` 方向正在发送的连接的 `delivery_rate` 分布。

原始 `ss` 行继续保留，供复核。

### 5.2 主机计数器

每个样本读取：`/proc/net/snmp`、`/proc/net/netstat`（全量）、`/proc/net/dev`、`/proc/net/softnet_stat`、`/proc/stat`、`/proc/loadavg`。

每 30 秒：`tc -s qdisc show` 三个接口的积压、丢弃、超限；conntrack 当前数与上限（文件存在时）。

每 5 分钟：时钟同步状态与偏移（`chronyc tracking`，没有则 `timedatectl`）。

启动时和每小时：接口与路由快照、`ethtool -S`、下列 sysctl 的当前值（只读）：`tcp_congestion_control`、`tcp_slow_start_after_idle`、`tcp_rmem`、`tcp_wmem`、`tcp_mtu_probing`、`tcp_notsent_lowat`、`default_qdisc`、`somaxconn`。

### 5.3 主动探针

| 探针 | 路径 | 频率 | 输出 |
| --- | --- | --- | --- |
| 建连与 TLS | 118 到每个上游域名的每个解析地址，IPv4 与 IPv6 分开 | 每 30 秒 | 建连耗时、TLS 握手耗时、错误类型、本地出口地址 |
| 双向 UDP（irtt） | 118 与客户端侧探针机之间 | 连续，每 100 ms 一包，60 秒一个会话 | 两个方向各自的丢包率、最长连续丢包数、单向抖动，RTT 最小值、中位、P95 |
| 探针机到 118 | 探针机到 `118:52997` | 每 10 秒 | 新建连接耗时，`GET /health` 首字节与总耗时 |
| 隧道下一跳 | 118 到隧道下一跳地址（如有应答） | 每 10 秒 10 个 ICMP 包 | 往返丢包与 RTT，只用于区分“隧道段”和“隧道以外” |
| PMTU | 118 经隧道到下一跳和一个上游地址 | 启动时和每小时 | 禁止分片下能通过的最大包长 |

约束：

- 建连探针完成 TLS 握手后立即关闭，不发 HTTP 请求，不带任何凭据。每次记录探针连接的本地地址，并与 sub2api 上游连接的本地地址比对；不一致说明策略路由让探针走了另一条路，该次结果标记为无效。
- irtt 两种部署方式，由预检结果决定：
  - 方式 A（首选）：服务端在探针机，客户端在 118。118 不新增入站端口，结果直接落在 118。
  - 方式 B：服务端在 118，客户端在探针机。需要在 118 新增一条仅允许探针机来源地址的入站 UDP 规则，结果落在探针机。
- irtt 报告的 upstream、downstream 是相对客户端一侧的，两种方式下含义相反。采集器写盘前必须换算成 `c2s`、`s2c`。
- irtt 启用 HMAC，服务端限制最小发包间隔、最大包长和会话时长。命令行参数和 JSON 字段名以所装版本的 `-h` 与实际输出为准。
- 一个探针机只代表它所在的网络。真实客户端的覆盖靠 §5.1 的按前缀统计。
- 既有 Smokeping（ICMP）保留，用于长期趋势，不作为方向或带宽判定依据。

### 5.4 事件取证

抓包只保留包头：

- `eth0`：`ip and tcp port 52997`，截取 54 字节。
- `looped-network`：`tcp port 443` 且限定本机上游地址，按 Ethernet 类型区分 IPv4 / IPv6，分别最多截取 54 / 74 字节，仅 IPv6 基本头后直接接 TCP 的包入选。该长度以最短头部为上限，避免写入 TLS 载荷；有扩展头、TCP 选项的包可能缺少部分字段。

工作时段保持一个最近 10 分钟的环形缓冲。事件触发时把事件前 5 分钟到事件后 2 分钟的文件固定到该事件的证据目录，其余滚动覆盖。非工作时段不抓包。冒烟阶段若 tcpdump 在高峰占用超过一个核的 30%，改为仅事件触发后抓 120 秒。

每路每段按 64 MiB 折算包数上限。某路达到上限时在段记录中标记 `at_packet_cap`，仅续开该路；每路每分钟最多 4 段，达到上限后等下一分钟再采。

事件触发时同时运行 `mtr`（同类目标 10 分钟内只跑一次，同时最多 3 个）：

- 到受影响的上游地址，TCP 443 模式。
- 到隧道外层对端地址。
- 到受影响最重的一个客户端前缀中的一个地址，ICMP 模式。

### 5.5 事件分类与日报

按 1 分钟窗口、分方向计算特征并打标签，一个窗口可以有多个标签。接收方向先检查乱序或同窗 UDP 证据，缺少时只保留 `shared` 或 `host` 观察，不生成 `c2s` / `u2s` 根因事件。标签与 §4 的机理一一对应，另加范围标签（单客户端、多客户端）。每个事件写入：起止时间、方向、标签、特征值、证据位置（指标文件与时间范围、抓包目录、`mtr` 文件）。

日报固定包含：

1. 已确认的事实（计数器与探针数值）。
2. 有证据支持的初步归因（事件标签及依据）。
3. 无法确认的部分（缺少的数据，例如未配置额定容量、无对端数据）。
4. 采集质量：同一时段内，已采业务连接重传段增量与全机 TCP 重传段增量之比（`socket_to_host_retrans_ratio`）、探针缺失时段、时钟偏移、抓包内核丢包数。连接数和字节数的采样覆盖率仍未知。

与请求对齐（不改网关）：操作者用只读 SQL 从 `usage_logs` 导出 `created_at`、`duration_ms`、`first_token_ms`、`ip_address`、`model`、`upstream_model`、`stream`、`account_id`、`request_id` 为 CSV，`report.py --usage-csv` 把慢请求与同时间窗、同客户端前缀的链路事件并排列出。请求时间窗按“`created_at` 为结束时刻，向前 `duration_ms`”近似，实施时核对 usage 记录的写入时机。采集器自身不连接数据库。

在 Python 3.8 下可直接读取 psql 输出的 `+08` 时区和省略末尾零的小数秒。带分钟的时区偏移应写为 `+05:30`。

## 6. 数据与目录

| 位置 | 内容 |
| --- | --- |
| `/opt/xyai-netprobe/` | 代码，来自仓库 `tools/netprobe/`，记录所用提交 |
| `/etc/xyai-netprobe/config.json` | 配置，root 只读；HMAC 密钥单独文件，不入库 |
| `/var/lib/xyai-netprobe/data/metrics-YYYYMMDD-HH.jsonl.gz` | 连接采样与主机计数器 |
| `/var/lib/xyai-netprobe/data/probes-YYYYMMDD.jsonl` | 主动探针结果 |
| `/var/lib/xyai-netprobe/data/events.jsonl` | 事件 |
| `/var/lib/xyai-netprobe/data/evidence/<事件编号>/` | 固定下来的抓包与 `mtr` |
| `/var/lib/xyai-netprobe/data/daily/YYYYMMDD.{json,md}` | 日报 |
| `/var/lib/xyai-netprobe/data/summary.json` | 每分钟更新的运行状态 |

目录权限 0700。证据只留在服务器，需要时再下载。旧目录 `/var/tmp/xyai-netdiag-workday-20261125/` 不动。

## 7. 配置与起始阈值

配置项：采样间隔、工作时段、上游域名列表、接口名、各接口各方向额定容量（未知时留空）、irtt 方式与对端、探针开关、抓包模式（环形、仅触发、关闭）、保留期、磁盘下限、下表阈值。

PMTU 判定优先使用配置的 `tunnel_mtu`，未配置时取该条探针记录的 `interface_mtu`。仅当探测成功、结果精确且确认值低于有效参考值时，标记 `possible_mtu_below_reference`；没有参考值的旧记录跳过此判定。

| 阈值 | 起始值 |
| --- | --- |
| 重传字节占比（1 分钟，且重传不少于 32 KiB、发送不少于 64 KiB） | 预警 0.5%，严重 2% |
| 双向探针单方向丢包率（5 分钟） | 预警 0.5%，严重 2% |
| 探针连续丢包 | 3 个包（约 300 ms） |
| 活跃连接 `rtt/minrtt` 中位数（持续 60 秒） | 1.5 |
| 同一窗口处于超时退避的连接数 | 3 |
| 乱序到达占比（`rcv_ooopack` 增量与 `data_segs_in` 增量之比） | 0.5% |
| 建连耗时 | 1000 ms |
| `rwnd_limited` 占 `busy` 的比例 | 30% |
| 接口利用率（需额定容量，持续 60 秒） | 预警 80%，严重 90% |

这些是起始值，运行一周后按基线调整。阈值只用来圈出待查窗口，不等于根因。

采集器运行期间，原始指标、探针与事件证据默认滚动保留 3 天。小时指标和每日探针文件从最后写入算起，事件证据另设 20 GiB 上限，日报长期保留。遇到慢请求立即记下北京时间和请求 ID，在证据滚动前分析。首轮观察目标为 48–72 小时，覆盖至少两个完整工作日和实际异常。可用磁盘低于 10 GiB 时停止采集并写入事件，不做保留期之外的删除。

## 8. 资源与安全约束

- 独立 systemd 服务 `xyai-netprobe.service`，`Nice=10`、`CPUQuota=100%`（含 tcpdump 子进程）、`MemoryMax=512M`、`Restart=on-failure`、`UMask=0077`。以 root 运行，因为要读其他进程的连接信息、抓包和发 ICMP。
- 探针机上的 `xyai-netprobe-client.service` 用普通用户运行。
- 不重启 sub2api、PostgreSQL、Redis、Nginx；不修改服务器上 Codex 的登录或认证配置（与 `llm-wiki/wiki/ops.md`「生产源码部署」一致）。
- 客户端侧抓包固定截取 54 字节。52997 是明文 HTTP，任何更大的固定截取长度都会把正文片段写进文件。
- 原始连接行含客户端地址和端口，只存服务器；日报与对外材料只出现前缀。
- 主动探针的总流量低于 50 kbps。

## 9. 部署步骤与审批点

1. 只读预检（`preflight.sh`，不改任何东西），结果存仓库外：
   - 系统、内核、Python、iproute2 版本；`ss` 的输出里有哪些字段。
   - `irtt`、`mtr`、`tcpdump`、`ping`、`tc`、`ethtool`、`chronyc` 是否已安装。
   - 接口、地址、路由与策略路由；隧道下一跳和外层对端地址。
   - §5.2 列出的 sysctl 当前值。
   - 防火墙现状、磁盘余量、Netdata 是否在运行。
   - sub2api、PostgreSQL、Redis、Nginx 的 PID 与启动时间。
2. 把预检结果和下列待批操作交给用户确认后再继续：
   - 安装缺少的软件包（预计 `irtt`、`mtr-tiny`）。
   - 新建 §6 的目录和 systemd 单元。
   - 方式 B 下的一条入站 UDP 规则。
   - 在探针机上部署客户端服务。
3. 冒烟：用临时配置和临时输出目录运行 90 秒，检查项见 §10。
4. 启用服务。10 分钟后复查资源占用和 `summary.json`。
5. 部署后核对：sub2api 的 PID 与 `NRestarts` 未变，PostgreSQL、Redis、Nginx 的 PID 与启动时间未变。
6. 把实际版本、所选 irtt 方式、路由核对结果、首日数据量回写本文开头的状态行与 §10「最近结果」，并把运行合同写入 `llm-wiki/wiki/ops.md`。

回退：`systemctl disable --now xyai-netprobe`，删除单元文件；方式 B 下删除入站规则；探针机同样处理。数据目录保留，由用户决定是否删除。

## 10. 验证

本地（仓库根目录）：

```bash
python -m unittest discover -s tools/netprobe/tests -v
for script in tools/netprobe/*.sh; do bash -n "$script" || exit 1; done
```

单元测试必须覆盖：

- `ss` 行解析：字段齐全、已知计数器省略时补零、无法判断的字段保留 null、IPv4 映射地址、`backoff` 与 `app_limited` 出现和不出现。夹具取自真实输出，地址替换为文档保留地址段。
- 增量计算：连接消失、计数器回绕、首个样本。
- 按前缀聚合与单客户端、多客户端判定。
- irtt 结果换算：方式 A、方式 B 下方向不反；连续丢包长度。
- §4 每种机理各一个命中样例和一个不命中样例；额定容量为空时不产生饱和标签。
- 保留期清理与磁盘下限。

服务器冒烟检查：

- 四个方向都有样本；`client` 组有按前缀的输出。
- 每种已启用的探针都有结果；建连探针的本地地址与业务连接一致。
- 抓包文件按时滚动，tcpdump 报告内核丢包为 0。
- 服务占用在 §8 上限内；到时自动退出。
- sub2api 的 PID 与 `NRestarts` 未变。

丢包、延迟的故障注入（`tc netem`）只在非生产主机的网络命名空间里做，不在 118 上做。

**现场状态（2026-12-08 11:03–11:05，北京时间）**

| 测点 | 服务与自启 | 现场数据与配置 |
| --- | --- | --- |
| 118 | `xyai-netprobe.service`、`xyai-netprobe-responder.service` 均为 `inactive/disabled`，主 PID 均为 0 | 12 月 7 日 17:47:51 停用。`/var/lib/xyai-netprobe/data/summary.json` 的最后更新时间与停用时间一致，状态为 `stopped`。应答端配置端口为 UDP 2112，本次核验无监听。 |
| 内网客户端 | `xyai-netprobe-client.service` 为 `active/enabled`，12 月 2 日 10:32:13 启动，重启 0 次 | 模式 B，目标为 118 的 UDP 2112 和 HTTP 52997 的 `/health`。12 月 8 日 10:54:06–11:04:06 的已有记录中，健康检查 60/60 返回 HTTP 200；10 次 irtt 会话均为 `session_failed`。该窗口无有效双向丢包率。 |
| 124 | `xyai-netprobe.service` 为 `active/enabled`，12 月 3 日 21:28:27 启动，重启 0 次。未安装 responder 或 client 单元 | 原计划对照至 12 月 4 日 21:28。12 月 8 日 11:04:16 的 `summary.json` 仍为 `running`，累计 26,275 个样本；11:04:36 有完整指标，11:05:20 有 ICMP 记录。 |

118 与 124 的采集器配置均为工作日 09:00–19:00 每 5 秒、其余每 30 秒，隧道接口 `looped-network`，PMTU 配置参考值 1450。两台均配置 TLS、ICMP、PMTU 和工作时段环形抓包，保留 3 天、证据上限 20 GiB、可用空间下限 10 GiB。118 的这些参数是停用时保留的配置。两台采集器的 `irtt.mode=disabled` 仅表示采集器本身不发起 UDP 会话；方式 B 的发起方在内网。

三处 `BUILD` 均记录包号 `831fabe2db14`。118 的程序和 systemd 清单分别通过 10/10、2/2 项校验，内网客户端分别通过 2/2、1/1 项。124 的程序清单通过 10/10 项；该机没有 systemd 清单，已单独比对服务单元与 124 安装包中的文件，SHA-256 一致。

**运行包与源码。** 118 和 124 的 `BUILD` 记录了部署时的 Git 基线 `e777ad2cb`。部署时的工作区修复保存于 stash 快照 `5dbb17661`，现归档在探针提交 `01ff14957`。使用 §13 所列 SHA-256 的原 Linux amd64 二进制，按部署规则对 28 项文件复算，该提交得到现场包号 `831fabe2db14`；其父提交（GitHub `main` 基线 `51321e10d`）得到 `fc900f73fa68`。归档版本的 40 项探针测试在 CPython 3.8.20 和 3.11.0 上分别通过。

**0.2.31 兼容（2026-12-22，未部署）。** 包 `831fabe2db14` 只认 MainPID，sub2api 升到 0.2.31 后会采不到任何业务连接，且不报错。仓库源码已改为识别 Worker，包号随之变化，42 项探针测试在本机通过，未在真实 Supervisor 进程上验证。在运行采集器的机器（核验时为 124）升级 sub2api 前，先重新部署采集器，或给 sub2api 设 `SUB2API_NO_SUPERVISOR=1` 保持单进程。升级后确认 `summary.json` 的样本里有 `client` 组连接。

**历史验收（2026-12-02，北京时间）**

- 基线环境 Ubuntu 20.04、Python 3.8.10、iproute2 5.5.0。安装 irtt 0.9.0，沿用 mtr 0.93。连接按 sub2api.service 主 PID 筛选。IPv4 映射地址先还原，再按 /24 汇总。
- 2026-12-02 修复了省略的零重传计数、首次重传增量、11 个五秒采样的持续窗口、接收方向无证据时的方向事件、MTU 标签、Python 3.8 的 `+08` 时间解析、抓包包数上限标记和重复事件证据复用。完整本地测试 34 项通过，Ubuntu 20.04 临时包冒烟通过。
- 当时验收包 `ab376254b7f6` 的基线为 `2dca63e953a9f5f1c1e9210a92ebdf3d55b31bdb`。118 和内网机的程序、服务单元清单均通过。该次验收记录的 Linux amd64 `irtt-private` SHA-256 为 `73b59a092ab3bf928ca748121f86f2c86c9b9457fc947d237f767db980ed69cf`。
- 重新部署后，118 主采集器与受限 UDP 应答端、内网客户端均为 active，NRestarts=0。118 的四个业务服务 PID、启动时间和重启计数与部署前一致。内网机最新双向会话中 c2s、s2c 各发送 600 个包，当前会话均为 0 丢包，/health 返回 200。
- 初始部署阶段的 22 项单元测试在本地及 118 Python 3.8 下通过。正式包在临时目录运行约 92 秒后退出，18 个采样、每次 15–18 个客户端前缀、四个方向均有实际字节增量。9 段抓包内核丢弃为 0。IPv4 TLS 成功 12 次，7 次有相同远端、本地地址的业务连接佐证，5 次缺少同路由佐证；IPv6 的 12 次 TLS 探测未成功。该窗口只提供短时可达性与抓包质量证据。
- 初始部署阶段的内网侧首轮（15:21:30–15:22:31）c2s 发 600 个丢 1 个，s2c 发 599 个丢 0 个，方向未知 0 个，RTT P50 35.85 ms、P95 38.60 ms。首次导出窗口 /health 8/8 成功。以上只代表此探针机和这次窗口。含客户端对照工具和应答端在内的本地全量测试 28 项通过。
- 118 启用后 10 分钟复核（15:23:44）：120 个被动样本，30 个已结束抓包段的内核丢弃计数为 0；采集进程平均占单核约 3%，cgroup 内存约 381 MiB（含文件缓存），重启 0 次。四项业务服务的主 PID、启动时间及 NRestarts 均与启用前匹配。IPv6 组 TCP 建连 82 次超时，IPv4 TLS 84 次成功（61 次有同路由业务佐证）；需与实际 IPv4/IPv6 业务路径核对再判断影响。
- 当时已启用采集、TLS、隧道下一跳 ICMP、PMTU 和工作时段包头环形缓冲。内网端以专用普通用户运行 `xyai-netprobe-client.service`，访问业务入口的 /health 并向 118 发起 irtt。118 当时使用独立 `xyai-netprobe-responder.service`，仅绑定 eth0 对应地址，通过单条 IPv4 来源 /32 规则与 HMAC 限制应答端。软件包自带的 irtt.service 在部署时停止并禁用。MTR 仅向明确配置的目标运行，启动配置允许隧道外层对端。
- 该次验收使用的旧版 `ss` 未输出 `rcv_ooopack`，样本中对应值为 null。u2s 可用证据取决于该字段和事件抓包。时钟同步状态不确定时，用单机时长与包序号；跨机精确先后顺序留待验证。

## 11. 易错点

1. 重传计数只说明 118 发出的方向。`c2s`、`u2s` 的丢包不会出现在 118 的重传里，不能用“重传很低”推断入方向正常。`ss` 省略 `bytes_retrans` 且存在 `bytes_sent` 时按已观测的零处理，首次非零样本可以形成增量。
2. 网卡丢弃为 0 不等于没有丢包。11-25 网卡 errors、dropped 增量为 0，同期 `s2c` 重传占比 0.33%。这些计数尚不足以定位丢包点或区分 ACK 路径、乱序与数据丢失。
3. 组内最大 RTT 会被单个最差客户端主导。11-25 的“555 个样本超过 500 ms”不能直接读成“多数客户端变慢”，必须看按前缀的分布。
4. 客户端方向的 RTT 含对端延迟确认，小包流式输出下会偏高。拥塞判定用 `rtt/minrtt`，并与双向探针的 RTT 互证。
5. 发送队列大不等于带宽已满。长上下文请求体、并发和拥塞控制都会造成排队；要结合 `busy`、`sndbuf_limited`、`delivery_rate` 判断是链路受限、本机缓冲受限还是应用没数据可发。
6. 额定容量未配置时不得判定饱和，也不得判定“未饱和”，日报写“无法确认”。
7. 丢包本身就限速，与带宽无关。按 Reno 模型近似，RTT 130 ms、丢包 0.04% 时单连接上限约 5 Mbps；实际取决于拥塞算法，以 `s2u` 连接的 `delivery_rate` 实测为准。
8. `tcp_slow_start_after_idle` 开启时，复用的上游连接空闲后拥塞窗口会重置。RTT 130 ms 下重新上传 1 MB 请求体约需 7 个往返，接近 1 秒。这是“上传慢”的一种既非丢包也非带宽的解释，本项目只记录该值，不修改。
9. IPv4 与 IPv6 必须分开统计。11-24 已确认 IPv6 新建连接存在 SYN 无响应后回退。
10. 在相邻两次采样之间建立并关闭的连接会漏采。日报中的重传段对账口径见 §5.5。运行包 `831fabe2db14` 若遇到缺少 TCP 信息的短行，补零可能使下次字节增量偏大；流量总量应查接口计数。
11. `usage_logs.first_token_ms` 包含转发准备和上游等待，不是链路指标（见 `llm-wiki/wiki/ops.md`「OpenAI 首字耗时排查」）。
12. `mtr` 中间某跳丢包而末跳不丢，是该跳对探测包限速，不是真实丢包。
13. 跨主机对齐依赖时钟。时钟偏移超过 1 秒时，日报必须标注，跨主机的先后顺序结论不可用。
14. 持续窗口按至少 55 秒的连续实际采样跨度判断，允许 11 个约五秒间隔进入分类。缺失间隔仍会重置窗口。

## 12. 阶段 2：网关请求级埋点（未批准，不在本轮）

阶段 1 的数据若显示需要逐请求的证据，再单独确认后实施。届时的约束：

- 现状：成功请求只落 `usage_logs.duration_ms` 与 `first_token_ms`；认证、路由、上游、响应分段耗时只随错误日志落库；上游调用没有建连、握手、复用埋点。
- 每个请求记录：收到请求头、请求体读完、每次上游尝试的开始、取得连接（是否复用）、请求写完、响应头、首个事件、首个输出、上游读完、下游写完；四个方向的字节数；流式数据块的最大间隔与超过 1 秒、5 秒的次数；客户端地址端口与上游本地地址端口（用于和阶段 1 的连接样本对齐）。
- 请求结束时读取客户端连接与上游连接的 `TCP_INFO`。“下游写完”只表示数据进入内核缓冲，不表示客户端已收到，必须配合 `TCP_INFO` 中的未确认与未发送字节。
- Responses WebSocket 是长连接多轮，按轮次记录。
- 账号切换重试时逐次尝试记录。
- 写入独立的 JSONL 文件，不加数据库迁移；总开关默认关闭；不记录正文、Key、Token。
- 相关入口：`OpenAIGatewayService.Forward`、`doOpenAIUpstreamReportingTransport`、`SetOpsLatencyMs`。

## 13. 代码地图

| 路径 | 职责 |
| --- | --- |
| `tools/netprobe/main.py` | 采样调度、小时文件、状态、分类和日报调度 |
| `tools/netprobe/collector.py`、`hoststats.py`、`evidence.py` | 服务进程套接字与前缀聚合、主机计数、包头环形取证、保留期与磁盘保护 |
| `tools/netprobe/probes.py` | 建连与 TLS、irtt 会话与方向换算、隧道下一跳、PMTU、探针机到 118 |
| `tools/netprobe/classify.py` | 窗口特征与标签 |
| `tools/netprobe/report.py` | 日报、与 usage CSV 对齐 |
| `tools/netprobe/config.example.json` | 配置样例，不含真实地址与密钥 |
| `tools/netprobe/preflight.sh`、`install.sh server|client|all`、`uninstall.sh server|client|all` | 只读预检、分角色安装、回退与配置/数据保留 |
| `tools/netprobe/responder.py`、`peer_report.py`、`irtt-private/` | 受限 UDP 应答、内网机离线对照和 HMAC 包装器 |
| `tools/netprobe/xyai-netprobe.service`、`xyai-netprobe-responder.service`、`xyai-netprobe-client.service` | systemd 单元 |
| `tools/netprobe/tests/` | 单元测试与夹具 |

Python 采集器只用标准库，兼容 Python 3.8。irtt-private 是独立的 Go 小程序，按同目录 go.mod、go.sum 固定依赖，用 irtt 0.9.0 库从私密文件读取 HMAC，系统进程参数只出现文件路径。`irtt-private/build.sh` 固定使用 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`。包 `831fabe2db14` 使用的二进制 SHA-256 为 `73b59a092ab3bf928ca748121f86f2c86c9b9457fc947d237f767db980ed69cf`；重新编译时，Go 工具链及嵌入的 Git 版本信息会影响散列值。可以参考仓库外的旧 `monitor.py`，但不照搬：它的结束时间是固定的、抓包不设上限、客户端组只取最大 RTT。

### 方式 B 的取数与回退

内网端原始数据位于 `/var/lib/xyai-netprobe-client/probes-YYYYMMDD.jsonl`。118 的 summary.json 只报告本机主动采集任务，其中 udp_mode=disabled 表示 118 主采集进程不发起 irtt。独立 responder 由 systemd 管理。双向丢包与 /health 的数据在内网端保存，118 的实时事件不会因仅出现在内网端的 UDP 异常自动触发。离线按分钟对照：`python tools/netprobe/peer_report.py --server-data <含events.jsonl的目录> --peer <内网探针文件> --day YYYYMMDD --out <独立输出目录>`。偏移未知时只按钟面时间并排。

停用内网端使用 `systemctl disable --now xyai-netprobe-client.service`；118 停用应答端使用 `systemctl disable --now xyai-netprobe-responder.service`，ExecStopPost 撤回本服务持有的限源规则。应答端配置 `/etc/xyai-netprobe/responder.json` 和内网端配置 `/etc/xyai-netprobe-client/config.json` 存放本机实际地址。网络出口变化时需复核 /32 后更新应答端配置。采集器和 Smokeping 各自独立。默认发行版 irtt.service 应保持 disabled。

## 14. 已否决

- 在生产链路上做 iperf3 吞吐压测：11-25 数据中异常与速率不相关，压测会挤占公司出口并需要网络部配合。只有在阶段 1 数据出现饱和特征、且网络部同意时再议。
- 用 ICMP 往返丢包判断方向或带宽：往返结果分不出方向，中间设备还会对 ICMP 限速。
- 加大客户端侧抓包截取长度以保留 TCP 选项：52997 是明文 HTTP，会带出正文片段。重传与乱序分析只需基础 TCP 头。
- 用带凭据的 HTTP 请求探测 OpenAI：有计费与账号风控风险，建连加 TLS 握手已足够反映链路。
- 用组内最大 RTT 代表客户端方向：见 §11 第 3 条。

## 15. 首轮部署条件（历史）

1. 客户端侧是 24 小时在线的内网 Smokeping 主机，已通过专用 SSH 公钥登录并实测 eth0 入站源地址，采用方式 B。本机专用私钥及两端的 irtt 共享密钥分别保管。
2. 用户确认公网额定容量为上下行合计 2000 Mbps。eth0 以同一采样间隔 (RX + TX) × 8 / 秒数 / 2,000,000,000 计算共享利用率。隧道、外层接口和公司出口容量未知。
3. 网络部目前没有隧道对端应答或出口队列数据。u2s 的乱序只能作为接收端线索，无法量出隧道以外的单向丢包率。
4. 本轮采用 3 天滚动保留、20 GiB 证据上限和工作时段包头环形缓冲。仅聚合日报长期保留。
5. 软件安装已获同意。118 复用已有完整版 mtr。时钟预检测得 NTPSynchronized=no，保留单机 RTT 和方向序号；跨机时间差需另核实偏移。
