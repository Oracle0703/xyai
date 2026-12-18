# 多站点独立部署与组织用量跨站汇总设计方案

> **文档状态**：设计定稿（2026-12-04，待审核实施）。
> **核心架构**：保持 **118 与 124 为两套完全独立的 Sub2API 站点**（独立公网入口、独立 PG、独立 Redis、独立账号池、独立出口 IP 与独立归档磁盘）；**118 为唯一人员注册与部门治理主站，124 关闭全部注册/找回密码与负责人权限、仅留指定站点管理员并经 `SECURITY DEFINER` 函数按差集接收单向人员同步**；在 118 新增纯本地外站日汇总表 `external_usage_user_daily_rollups`，每日凌晨 **01:00（北京时间）** 经私网受限只读导出函数拉取 124 已封账自然日汇总，仅在 118 组织用量报表（`/admin/organization-usage`）合并展示，并在页面与 Excel 中显式标明外站同步水位（**固定 T+1 口径**）。

---

## 1. 背景、已确认需求边界与非目标

### 1.1 背景

公司 Sub2API（线上 `0.2.26`，`main@2dca63e95`）原单机部署于 **118**（16 vCPU / 30 GiB / 985 GB，库体积 61 GB）。按既有链路探针基线（`docs/features/link-probe-118-design-cn.md`），118 公网 `eth0` 额定上下行合计 **2000 Mbps**（实测 `eth0 RX ≈ 99 Mbps`），但承担全部上游流量的单一美国出口隧道 `looped-network`（出口 IP `38.45.137.119`）实测常在 **122 Mbps** 左右、历史发送峰值已达 **302 Mbps**（外层 `eth1` 峰值 **327 Mbps**）且隧道容量未知；同时账号池与员工规模持续增长，全部人员绑定在单站点带来单一出口 IP 风控、单站归档磁盘压力与单站维护/故障波及全员的风险。

2026-12-02 新增独立站点 **124**（4 vCPU / 7.4 GiB / 99 GB，独立公网入口与独立美国出口 IP `38.45.137.84`），迁入存量用户/组织/分组/API Key/订阅/配置（**未迁入 `usage_logs`**，124 首条真实记录始于 `2026-12-02 16:51:07+08`）及 `c-02`（`id=3`）、`c-03`（`id=6`）、`公司的2`（`id=60`）三个上游账号，并已在 118 后台将 `c-02`、`c-03` 禁用与取消勾选。当前 124 已有 5 名员工试跑，需要将 124（及未来 125/126…）的个人与组织用量准确汇入 118 组织用量报表。

### 1.2 已确认的业务规则

1. **两套完全独立站点（物理与故障隔离）**：118 与 124 各自运行独立 Sub2API、PG、Redis、账号池与公网入口，互不单点依赖（118 重启、升级或波动不影响 124 正常服务）；124 后续业务稳定后自行扩盘并启用本机请求归档与每日清理脚本。
2. **按部门/分组分流与唯一归属站点额度**：不同部门或分组的员工分配对应站点（118 或 124）的 Base URL；**每名员工仅在唯一归属站点持有有效订阅**，推广分流前清理非归属站点的存量订阅，堵住跨站双份额度。
3. **118 唯一注册与部门治理主站，124 仅登录且由站点管理员集中管理**：
   - 关闭 124 全部自助注册、找回密码（`password_reset_enabled=false`）与第三方自动注册入口，新员工只在 118 注册/创建，改密统一在 118 完成；
   - 124 **不启用**部门负责人 / 组织负责人功能，清空 124 残留授权表并将非白名单管理员/子管理员一律降为 `user`；
   - 124 上的订阅分配、额度调整、账号池与分组运维**全部由指定的 124 站点管理员统一操作**；部门/组织负责人只在 118 查看合算报表与维护部门归属。
4. **公司邮箱唯一对齐（邮箱密码账号前提）**：公司统一使用企业邮箱注册（每人仅有一个固定邮箱，实查 118 全站 155 名活跃用户 100% 为邮箱密码登录、无钉钉/OIDC/微信等第三方身份）。两站统一按 `LOWER(BTRIM(email))` 对齐人员；账号、分组、API Key 与自增 ID 各自独立演进。接受极少数改邮箱场景下的人工迁移处置（见 §7.4）。
5. **固定 T+1 跨站汇总口径**：每天凌晨 **01:00**（`Asia/Shanghai`）拉取已封账自然日汇总；由于前端报表每次查询均携带 `as_of` 且整日外站数据按 `< calendarDay(as_of)` 裁剪，**T+1 是本设计的结构性属性**，并非调高调度频率即可变为实时。
6. **汇总范围严格限定**：只合入 118 的 **组织用量报表（`/admin/organization-usage`）**（含总览、组织汇总、部门明细、平台明细、日/周/月周期、趋势图、峰值冠军与 Excel 导出），并在页面和导出中显式展示各外站“已同步至哪天”及延迟/失败警示。

### 1.3 明确非目标与边界

- **不合并 `usage_logs` 及其他下游链路**：118 的 `usage_logs`、个人实时使用记录、管理总览实时看板、Ops 指标采集、Channel Monitor V2、Token Analysis 与账号调度窗口限流均保持仅统计 118 本站流量。
- **不支持跨站实时共用一份余额或订阅限额**：两站独立计费，通过“每名员工仅在唯一归属站点持有有效订阅”确保额度不翻倍。
- **不覆盖第三方 OAuth/OIDC 登录同步**：当前 118 仅使用邮箱密码认证；若未来在 118 启用钉钉/OIDC 登录，须单独设计第三方 `auth_identities` 同步后再对 124 开放。
- **不提供跨站故障自动切换高可用**：任一站点停服不影响另一站点服务本站点用户，但不自动接管对方流量。
- **当天外站用量为 0 属预期口径**：分流至 124 的部门在 118 报表查看“今天”时，当天外站部分结构性为 0，次日 01:00 汇总后完整补齐；页面与导出均标明外站同步水位以避免误读。

---

## 2. 双站点环境与运行现状（2026-12-03/04 实机取证）

| 维度 | 118 主站（报表汇总中心 + 注册与组织主站） | 124 分流站点 |
| --- | --- | --- |
| 主机名 / OS | `xy-ai-118-25-112-30` · Ubuntu 20.04 LTS (`5.4.0-216-generic`) | `xy-124-223-222-6` · Ubuntu 20.04 LTS (`5.4.0-216-generic`) |
| 公网 / 私网 | `118.25.112.30` / `eth0 192.168.164.52/24` | `124.223.222.6` / `eth0 192.168.164.237/24` |
| 私网互通与 RTT | 双向 `:32333` 可达 | `124 ↔ 118` Ping RTT **`0.204 ms`（0% 丢包）** |
| 带宽基线 | 公网 `eth0` 额定上下行合计 2000 Mbps（实测 `RX ≈ 99 Mbps`）；`looped-network` 实测 ~122 Mbps、历史峰值 **302 Mbps**（`eth1` 327 Mbps），隧道容量未知 | 独立公网入口与独立美国出口隧道，当前轻载 |
| 上游出口 IPv4 | `looped-network` → **`38.45.137.119`** (`US / PDX`) | `looped-network` → **`38.45.137.84`** (`US / PDX`) |
| IPv6 状态 | `net.ipv6.conf.all.disable_ipv6=1`（已禁用） | 已持久化禁用非回环网卡 IPv6（`/etc/sysctl.d/99-disable-ipv6-egress.conf`），已消除 300 ms 建连回退 |
| 硬件规格 | 16 vCPU / 30 GiB RAM / 985 GB 磁盘 | 4 vCPU / 7.4 GiB RAM / 99 GB 磁盘（后续扩盘后开启归档） |
| 时区与校时 | `Asia/Shanghai`，`/etc/cron.d/ntpdate` 每日 08:00 | `Asia/Shanghai`，`/etc/cron.d/ntpdate` 每日 08:00 |
| PG 15.13 / Redis 8.0.6 | **均只监听 `127.0.0.1`（零外部暴露）** | **均只监听 `127.0.0.1`（零外部暴露）** |
| 用户与认证现状 | 155 名活跃用户，100% `signup_source='email'` 且 `auth_identities` 全为 `email`（OIDC/微信/钉钉均关闭）；已配置 `smtp_host=smtp.263.net` | 建站未迁入 `usage_logs`（首条记录 `2026-12-02 16:51:07+08`，绝无 118 历史行） |
| 请求归档 | 已开启，由本机每日定时脚本清理 | 试跑期暂关；扩盘后开启并配同类每日清理脚本 |
| 上游账号池 | 已禁用并取消勾选 `c-02`、`c-03` | 独占运行 `c-02`、`c-03` 及后续分给 124 的账号（`公司的2` 为静态 API Key） |
| 124 待清理残留基线 | — | 调研时含 `registration_enabled=true`、`password_reset_enabled=true`、4 名 `admin`、7 名 `sub_admin`、5 条 `department_access_grants`、1 条 `organization_access_grants`、306 条活跃 `user_subscriptions`（`default_subscriptions=[]`，`default_platform_quotas` 全 `null`）。权限、注册与找回密码已于 2026-12-04 清理（§10），活跃订阅当日为 231 条、待归属站点清单后清退 |

---

## 3. 方案选型与已否决路线

| 方案 | 结论 | 核心依据 |
| --- | --- | --- |
| **独立双站 + 118 独立外站日汇总表 + 124 受限只读函数导出 + 组织用量报表合并（显式 T+1 水位）+ 118 唯一注册主站差集同步（`SECURITY DEFINER`）+ 推广前订阅/权限清理** | **采纳** | 同时实现多出口 IP/隧道分流、双公网入口与两站故障/维护/归档完全隔离、单账号出口 IP 固定不漂移；**零上游代码改动**（只改纯本地组织用量仓储/前端展示与 1 个本地表迁移）；不碰 `usage_logs` 与 `usage_user_daily_rollups`，零污染 25 处下游；以 `LOWER(BTRIM(email))` + 预计算 `platform` 彻底消灭跨库 ID 撞号；两库 PG/Redis 维持 `127.0.0.1`；扩至 125/126 只需加 `site_id`。 |
| **已否决：118 单中心 + 124 私网 SOCKS5 出口代理池** | 否决 | 原因：虽然 118 公网 `eth0` 额定容量为 2000 Mbps、出口代理可分散单一美国出口 IP 与隧道负载且无需人员同步和 T+1，但全部员工入口、应用进程、数据库与归档仍集中于 118 单点（118 维护/故障即全员中断，且无法复用已建成的 124 独立站点做双站隔离与独立扩盘归档）。 |
| **已否决：同步 124 `usage_logs` 到 118 `usage_logs`** | 否决 | 原因：① 非测试代码共 25 个文件读 `usage_logs`，会稀释 Ops 错误率、拉低 Token Analysis 覆盖率并导致时序关联错配、混算渠道监控 V2、误触发 `gateway_scheduling` 账号窗口限流；② 124 新建账号/Key 会与 118 ID 撞号或外键阻塞；③ 跨午夜未提交事务需复杂水位游标。 |
| **已否决：直接写入 118 `usage_user_daily_rollups`** | 否决 | 原因：`OrganizationUsageRollupService` 每小时对账会以 118 本库 `usage_logs` 为准标脏并重建日桶，外部写入会被自动抹除。 |
| **已否决：124 无状态共享 118 PG + Redis** | 否决 | 原因：① 118 需暴露 PG/Redis 并承担公网 EIP 1:1 NAT 防护与 Redis TLS 运维成本；② 118 停库则 124 同步停服，丧失独立站点故障隔离；③ 需改上游并发槽按节点清理且双机版本须锁步升级；④ 同一 OAuth 账号会在两个出口 IP 间横跳。保留为未来若必须跨站实时共享同一份额度时的演进选项。 |
| **已否决：`postgres_fdw` 跨库联查** | 否决 | 原因：124 网络抖动或维护直接拖慢/打挂 118 报表，且无法脱离网络暴露。 |

---

## 4. 数据模型、SQL 迁移与受限数据库函数

### 4.1 118 迁移文件：`backend/migrations/266_external_usage_user_daily_rollups.sql`

与既有本地组织用量日汇总迁移 `246_organization_usage_daily_rollups.sql` 保持一致：仅新增纯本地聚合与同步审计表，不改动 Ent schema（组织用量仓储直接走 `database/sql`）。124 升到同一版本时也会建出这两张表，保持为空即可，不影响 124。

```sql
-- 外部独立站点的组织用量日汇总表（仅供 /admin/organization-usage 报表合并查询）。
-- 不写入 usage_logs，不干扰 usage_user_daily_rollups 的本库触发器与每小时对账。

CREATE TABLE IF NOT EXISTS external_usage_user_daily_rollups (
    site_id               TEXT NOT NULL,
    bucket_date           DATE NOT NULL,
    user_email            TEXT NOT NULL,
    platform              TEXT NOT NULL,
    requests              BIGINT NOT NULL,
    input_tokens          BIGINT NOT NULL,
    output_tokens         BIGINT NOT NULL,
    cache_creation_tokens BIGINT NOT NULL,
    cache_read_tokens     BIGINT NOT NULL,
    actual_cost           DECIMAL(24, 10) NOT NULL,
    synced_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (site_id, bucket_date, user_email, platform),
    CHECK (site_id <> '' AND site_id = BTRIM(site_id)),
    CHECK (user_email <> '' AND user_email = LOWER(BTRIM(user_email))),
    CHECK (platform <> '' AND platform = BTRIM(platform)),
    CHECK (requests > 0),
    CHECK (input_tokens >= 0 AND output_tokens >= 0 AND cache_creation_tokens >= 0 AND cache_read_tokens >= 0),
    CHECK (actual_cost >= 0)
);

CREATE INDEX IF NOT EXISTS idx_external_usage_daily_date_email
    ON external_usage_user_daily_rollups (bucket_date, user_email);

COMMENT ON TABLE external_usage_user_daily_rollups IS '外部独立站点的北京时间自然日 × 规范化邮箱 × 有效平台用量汇总，供组织用量报表合并统计。';
COMMENT ON COLUMN external_usage_user_daily_rollups.site_id IS '外部站点唯一标识，如 site-124。';
COMMENT ON COLUMN external_usage_user_daily_rollups.bucket_date IS 'Asia/Shanghai 自然日。';
COMMENT ON COLUMN external_usage_user_daily_rollups.user_email IS 'LOWER(BTRIM(email)) 规范化后的用户邮箱。';
COMMENT ON COLUMN external_usage_user_daily_rollups.platform IS '外部站点按 usageLogEffectivePlatformExpr 预计算的有效平台名，空值规范为 unknown。';

CREATE TABLE IF NOT EXISTS external_usage_sync_runs (
    id                 BIGSERIAL PRIMARY KEY,
    site_id            TEXT NOT NULL,
    window_start       DATE NOT NULL,
    window_end         DATE NOT NULL,
    row_count          INTEGER NOT NULL DEFAULT 0,
    total_requests     BIGINT NOT NULL DEFAULT 0,
    total_actual_cost  DECIMAL(24, 10) NOT NULL DEFAULT 0,
    unmatched_emails   INTEGER NOT NULL DEFAULT 0,
    status             TEXT NOT NULL CHECK (status IN ('success', 'failed')),
    error_message      TEXT NOT NULL DEFAULT '',
    started_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_external_usage_sync_runs_site_started
    ON external_usage_sync_runs (site_id, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_external_usage_sync_runs_site_success_end
    ON external_usage_sync_runs (site_id, window_end DESC)
    WHERE status = 'success';

COMMENT ON TABLE external_usage_sync_runs IS '外部站点用量定时汇总任务执行审计、动态续传水位与报表同步状态来源。';
```

### 4.2 124 侧最小权限导出函数：`backend/internal/repository/sql/external_usage_export_func.sql`

124 侧不向导出角色开放 `users` / `accounts` / `groups` / `usage_logs` 原表 `SELECT` 权限，而是在 124 上创建 **`SECURITY DEFINER` 表值函数** `export_external_usage_daily(p_start DATE, p_end DATE)`。相比普通 `GROUP BY` 视图，带日期参数的表值函数既实现同样的最小脱敏列隔离，又能把日期条件精确下推为 `usage_logs.created_at` 范围索引扫描。DDL 纳入仓库并由 Go 单测断言其中的平台表达式与 `usageLogEffectivePlatformExpr` 源码常量字节一致：

```sql
CREATE OR REPLACE FUNCTION export_external_usage_daily(p_start DATE, p_end DATE)
RETURNS TABLE (
    bucket_date           DATE,
    user_email            TEXT,
    platform              TEXT,
    requests              BIGINT,
    input_tokens          BIGINT,
    output_tokens         BIGINT,
    cache_creation_tokens BIGINT,
    cache_read_tokens     BIGINT,
    actual_cost           DECIMAL(24, 10)
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT
        (ul.created_at AT TIME ZONE 'Asia/Shanghai')::date AS bucket_date,
        LOWER(BTRIM(u.email)) AS user_email,
        COALESCE(
            NULLIF(
                CASE WHEN g.platform = 'composite' THEN a.platform ELSE COALESCE(NULLIF(g.platform,''), a.platform) END,
                ''
            ),
            'unknown'
        ) AS platform,
        COUNT(*)::bigint AS requests,
        COALESCE(SUM(ul.input_tokens), 0)::bigint AS input_tokens,
        COALESCE(SUM(ul.output_tokens), 0)::bigint AS output_tokens,
        COALESCE(SUM(ul.cache_creation_tokens), 0)::bigint AS cache_creation_tokens,
        COALESCE(SUM(ul.cache_read_tokens), 0)::bigint AS cache_read_tokens,
        COALESCE(SUM(ul.actual_cost), 0)::numeric(24, 10) AS actual_cost
    FROM usage_logs ul
    JOIN users u ON u.id = ul.user_id
    LEFT JOIN groups g ON g.id = ul.group_id
    LEFT JOIN accounts a ON a.id = ul.account_id
    WHERE p_start IS NOT NULL
      AND p_end IS NOT NULL
      AND p_start <= p_end
      AND ul.created_at >= (p_start::timestamp AT TIME ZONE 'Asia/Shanghai')
      AND ul.created_at < ((p_end + 1)::timestamp AT TIME ZONE 'Asia/Shanghai')
    GROUP BY 1, 2, 3
    ORDER BY 1, 2, 3;
$$;

REVOKE ALL ON FUNCTION export_external_usage_daily(DATE, DATE) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION export_external_usage_daily(DATE, DATE) TO usage_exporter;
```

- **最小权限验证**：`usage_exporter`（`NOSUPERUSER NOCREATEDB NOCREATEROLE`）仅持有该函数的 `EXECUTE` 权限，对 `users`、`accounts`、`groups`、`usage_logs` 原表零权限，物理上无法读取 `password_hash`、`totp_secret_encrypted` 或 `accounts.credentials`。

### 4.3 124 侧最小权限人员同步函数：`backend/internal/repository/sql/external_user_sync_func.sql`

migration `184_auth_cache_invalidation_outbox.sql` 的触发器函数 `enqueue_user_auth_cache_invalidation` **不是 `SECURITY DEFINER`**，它以执行 `UPDATE users` 的数据库角色权限运行，内部需要读取 `api_keys.key` 并写入 `auth_cache_invalidation_outbox`。如果直接给 `user_syncer` 授表权限，要么停用时报 `permission denied for table api_keys`，要么被迫把明文 API Key 暴露给同步角色。

因此与 §4.2 对称，在 124 上建立同步辅助状态表与 **`SECURITY DEFINER` 函数 `apply_user_sync(p_active_users JSONB, p_whitelist_emails TEXT[], p_force BOOLEAN DEFAULT FALSE)`**（`SET search_path = public, pg_temp`，DDL 纳入仓库并用隔离 PG 集成测试锁定）：

- **同步状态表 `external_user_sync_state`**（记录哪些账号由同步停用，避免覆盖 124 管理员本地手工停用）：
  ```sql
  CREATE TABLE IF NOT EXISTS external_user_sync_state (
      user_id          BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
      disabled_by_sync BOOLEAN NOT NULL DEFAULT FALSE,
      updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
  );
  ```
- **函数职责（单事务内执行，返回 `inserted_count`、`disabled_count`、`reactivated_count`、`updated_count` 四个计数，以及 `disabled_emails`、`reactivated_emails` 两个邮箱数组供演练核对和告警邮件列明细）**：
  1. 规范化输入 `p_active_users`（数组元素含 `norm_email`、`email`、`password_hash`、`username`，按 `LOWER(BTRIM(email))` 去重）与 `p_whitelist_emails`（`LOWER(BTRIM(...))`，空数组直接报错拒执行以防误停管理员；白名单中任一邮箱在 124 没有未删除账号也报错拒执行——写错一个字符会让真正的管理员失去保护）；整个函数先取事务级 advisory lock，两轮并发执行不会各自按旧数据算差集；**批量停用保护**：`p_active_users` 为空直接报错；本轮待停用人数超过 `GREATEST(1, FLOOR(124 活跃非白名单人数 × 10%))` 且 `p_force` 不为 `TRUE` 时整轮报错回滚、不做任何变更（下限取 1 而不是固定人数：124 试跑期只有个位数账号，固定下限会让全员停用也放行；不足 20 人时一轮最多停用 1 人，首轮同步后约 155 人时为 15 人。118 侧快照为空或被截断时，差集会把 124 全员停用并让其 Key 全部失效；确认属实的大批量停用由运维带 `p_force` 手工执行一次）；
  2. **差集停用**：对 124 上 `deleted_at IS NULL AND status = 'active'`、非白名单且 `LOWER(BTRIM(email))` 不在 `p_active_users` 中的账号，执行 `UPDATE users SET status = 'disabled', updated_at = NOW()`（以函数所有者身份安全触发 `trg_users_auth_cache_invalidation` 与 `users_disabled_source_guard`，自动将全部有效 Key 的 SHA-256 入队失效并补齐 `disabled_source='other'`），同时在 `external_user_sync_state` 置 `disabled_by_sync = TRUE`；每轮开始先把“标记仍为真但账号已不是停用状态”的标记清掉（124 管理员手工重新启用过），否则之后的本地手工停用会被下一轮同步恢复；
  3. **受控恢复**：仅对 `external_user_sync_state.disabled_by_sync = TRUE` 且重新出现在 `p_active_users` 中的非白名单账号，恢复 `status = 'active'` 并将 `disabled_by_sync` 置为 `FALSE`；**绝不自动恢复 124 管理员本地手工停用的账号**（`disabled_by_sync = FALSE` 或无状态行）；
  4. **新增补齐**：对 `p_active_users` 中按 `LOWER(BTRIM(email))` 在 124 未删除用户中不存在的员工（已存在的账号即使处于停用状态也不重建、不改动），按 `userRepository.create` 完整契约写入 `users`（固定 `role = 'user'`、`admin_permissions = '[]'::jsonb`、`status = 'active'`、`signup_source = 'email'`、`balance = 0`、`concurrency` 取 124 `settings.default_concurrency`（缺省 5）），并同步写入配套的 `auth_identities`（`provider_type = 'email'`、`provider_key = 'email'`、`provider_subject = norm_email`、`verified_at = NOW()`、`metadata = '{"source":"user_sync"}'::jsonb`，`ON CONFLICT (provider_type, provider_key, provider_subject) DO NOTHING`；冲突行若属于其他用户则报错回滚，与应用层 `ErrAuthIdentityOwnershipConflict` 一致）；
  5. **改密与用户名同步**：对命中的非白名单活跃用户，若 `password_hash` 或 `username` 与 118 不一致则同步更新（124 旧登录态因 token 版本由邮箱与密码哈希推导会自动失效）。
- **最小权限验证**：`REVOKE ALL ON FUNCTION apply_user_sync(JSONB, TEXT[], BOOLEAN) FROM PUBLIC; GRANT EXECUTE ON FUNCTION apply_user_sync(JSONB, TEXT[], BOOLEAN) TO user_syncer;`。`user_syncer` 对 `users`、`api_keys`、`auth_identities`、`auth_cache_invalidation_outbox`、`accounts`、`settings` 全部零直连表权限。

---

## 5. 组织用量报表合并规则、前端水位展示与代码地图

### 5.1 日期窗口边界规则（固定 T+1，兼容 `as_of` 与 `rollup_enabled=false`）

118 组织用量查询由 `normalizedOrganizationUsageQuery.repositoryRange` 产生 `[StartTime, EndTime)`。在 `organizationUsageRollupPlan` 中增加独立字段 `extStart` / `extEnd`（占位槽 `{{ext_start}}` / `{{ext_end}}`，**不依赖 `rollupDisabled` 与 `closedBefore`**）：

- `extStart = organizationUsageCalendarDay(startDate)`
- 若 `endTime.After(startTime)`，取 `endDay = organizationUsageCalendarDay(endTime.In(organizationUsageRollupLocation))`，当 `endDay.After(extStart)` 时 `extEnd = endDay`，否则 `extEnd = extStart`（空区间）。
- 查询条件固定为：`e.bucket_date >= {{ext_start}}::date AND e.bucket_date < {{ext_end}}::date`。

**边界验证矩阵**：

| 查询输入（北京时间） | `StartTime` → `EndTime` | `[extStart, extEnd)` | 纳入的外站日期 | 说明 |
| --- | --- | --- | --- | --- |
| `12-01 ~ 12-03`，无 `as_of` | `12-01 00:00` → `12-04 00:00` | `[12-01, 12-04)` | `12-01, 12-02, 12-03` | 仅在 API 不带 `as_of` 时涵盖结束日 |
| `12-01 ~ 12-02`，`as_of = 12-03 17:30` | `12-01 00:00` → `12-03 00:00` | `[12-01, 12-03)` | `12-01, 12-02` | 历史封账区间完整命中 |
| `12-01 ~ 12-03`，`as_of = 12-03 17:30` | `12-01 00:00` → `12-03 17:30` | `[12-01, 12-03)` | `12-01, 12-02` | 页面常态查询与导出：已封账日全部纳入、今日外站结构性排除（T+1） |
| `12-03 ~ 12-03`，`as_of = 12-03 17:30` | `12-03 00:00` → `12-03 17:30` | `[12-03, 12-03)` | 空 | 当天仅统计 118 实时用量 |
| `12-01 ~ 12-03`，`as_of = 12-02 14:00` | `12-01 00:00` → `12-02 14:00` | `[12-01, 12-02)` | `12-01` | 严格不泄露 `12-02 14:00` 之后的外站整日数据 |
| `12-01 ~ 12-02`，`rollup_enabled = false` | `12-01 00:00` → `12-03 00:00` | `[12-01, 12-03)` | `12-01, 12-02` | 关闭本地 rollup 排障时外站用量不丢失 |

### 5.2 邮箱对齐、防双计与权限隔离规则

全链路统一使用 **`LOWER(BTRIM(...))`** 规范化邮箱。由于 `users_email_unique_active`（migration `016`）区分大小写，为在 SQL 层彻底杜绝大小写重复邮箱双计，并严守部门/组织负责人数据权限，统一使用 `external_email_owner` CTE：

```sql
external_email_owner AS (
    SELECT DISTINCT ON (LOWER(BTRIM(u.email)))
        u.id AS user_id,
        LOWER(BTRIM(u.email)) AS normalized_email
    FROM users u
    WHERE u.deleted_at IS NULL
      AND u.status = 'active'
    ORDER BY LOWER(BTRIM(u.email)), u.id ASC
)
```

- **唯一归属**：外站每行全站至多映射 1 个 118 活跃用户，保证各部门之和 = 组织总计 = 全站总览。
- **权限隔离**：再与 `active_users`（含 `/* department_members */` 与搜索词 `$3`）或 `breakdowns` 的 `r.scopeIDs`（`= ANY($1::bigint[])`）求交，部门/组织负责人只能看到授权成员的外站用量。
- **单一合并点与平台统一过滤**：外站行只在 `organizationUsageDaysCTE` 的 `usage_days` 中 `UNION ALL` 一次，`usage_rows`（概览、人员、峰值、趋势、明细）与 `breakdowns`（组织/部门/平台汇总）都读这同一个 CTE，两处不会各合并一遍而出现合计不一致。本地两个分支输出 `ext_platform = NULL`，外站分支输出 `COALESCE(NULLIF(e.platform, ''), 'unknown')` 且 `group_id`/`account_id` 为 `NULL`；平台筛选（`/* department_platform */`）与平台拆分统一使用常量 `organizationUsagePlatformExpr = COALESCE(d.ext_platform, NULLIF(<usageLogEffectivePlatformExpr>, ''), 'unknown')`，外站行取已存平台，本地行仍按分组/账号现算。

### 5.3 外站同步水位透出与 `stale` 宽限规则（接口 + 页面 + Excel）

为避免页面“数据截至 `<当前时间>`”误导读者以为 124 当天数据也在内，或在同步失败时静默少算，在报表返回与展示层显式透出各外站同步水位：

1. **后端响应扩展**（`OrganizationUsageSummaryResponse` 新增可选字段 `external_sites`，无外站同步记录时省略以完全向后兼容）：
   - `site_id`：外站标识（如 `site-124`）；
   - `synced_through`：该站点最近一次 `status='success'` 覆盖的最大 `window_end`（`YYYY-MM-DD`，空串表示从未成功）；
   - `last_sync_at`：最近一次成功同步时间（RFC3339）；
   - `last_status`：最近一次运行状态（`success` / `failed`）；
   - `stale`：**带 01:30 宽限窗口，避免每日 00:00–01:30 误报**——以服务当前北京时间 `now` 推导应覆盖日期 `expectedSyncedThrough`：
     - `00:00:00 ~ 01:29:59`：`expectedSyncedThrough = 前天（now - 2 天）`；
     - `01:30:00 ~ 23:59:59`：`expectedSyncedThrough = 昨天（now - 1 天）`；
     - `stale = (last_status == 'failed') || (synced_through == "") || (synced_through < expectedSyncedThrough)`。
   - 失败原因不随接口返回：部门/组织负责人也能调用该接口，而失败文本来自 SSH 与远端报错，可能带内网地址、端口和脚本路径。详情只留在 `external_usage_sync_runs.error_message` 与运维告警邮件。
   - 数据在 `scopedSummary` 同一只读 `REPEATABLE READ` 事务内查 `external_usage_sync_runs` 组装。
2. **前端页面展示**：
   - `OrganizationUsageOverview.vue` 在既有 `asOfLabel` 旁渲染外站水位提示：正常时显示「外站 `<site_id>` 已汇总至 `<synced_through>`（T+1）」；当 `stale=true` 时显示醒目告警徽标（提示“外站汇总延迟或失败，当前报表可能缺少外站最新日期数据”）。
3. **Excel 导出一致**：
   - `organizationUsageReport.ts` 的 `buildOverviewRows` 在「数据截至」行下追加「外站汇总截至」元信息行（记录各外站 `site_id`、`synced_through` 与延迟/失败状态），保证导出文件口径完整可追溯。

### 5.4 代码地图（全部纯本地文件 + `tools/` 脚本与测试，零上游冲突）

| 文件 | 涉及函数 / 符号 | 职责 |
| --- | --- | --- |
| `backend/migrations/266_external_usage_user_daily_rollups.sql` | 新增迁移 | 在 118 创建 `external_usage_user_daily_rollups`、`external_usage_sync_runs` 及索引与约束 |
| `backend/internal/repository/sql/external_usage_export_func.sql` | `export_external_usage_daily` | 124 侧 `SECURITY DEFINER` 导出函数 DDL，受 Go 单测锁定与 `usageLogEffectivePlatformExpr` 一致 |
| `backend/internal/repository/sql/external_user_sync_func.sql` | `external_user_sync_state`、`apply_user_sync` | 124 侧 `SECURITY DEFINER` 人员差集同步函数与同步停用状态表 DDL，受隔离 PG 集成测试锁定 |
| `backend/internal/repository/organization_usage_rollup_plan.go` | `organizationUsageRollupPlan`、`organizationUsageRollupPlanTokens`、`buildOrganizationUsageRollupPlan`、`withRollupPlan` | 新增独立于 `rollupDisabled`/`closedBefore` 的 `extStart`/`extEnd` 绑定槽 `{{ext_start}}`/`{{ext_end}}` |
| `backend/internal/repository/organization_usage_repo.go` | `organizationUsageDaysCTE`、`organizationUsagePlatformExpr`、`queryExternalSiteStatuses` | 在 `usage_days` 中 `UNION ALL` 外站汇总表（`external_email_owner` 按 `LOWER(BTRIM(email))` 归属）、定义统一平台表达式并查询 `external_usage_sync_runs` 水位 |
| `backend/internal/repository/organization_usage_department_repo.go` | `scopedQuery`、`breakdowns` | `/* department_platform */` 筛选与平台拆分改用 `organizationUsagePlatformExpr`；外站行经共用的 `organizationUsageDaysCTE` 进入，不在此处另写 `UNION ALL` |
| `backend/internal/service/organization_usage_service.go` | `OrganizationUsageExternalSiteStatus`、`organizationUsageExternalSiteStale`、`OrganizationUsageSummaryResponse`、`OrganizationUsageSummaryRepositoryResult` | 实现 `01:30` 宽限窗口 `stale` 计算并透传 `external_sites` 字段 |
| `frontend/src/api/admin/organizationUsage.ts` | `OrganizationUsageExternalSiteStatus`、`OrganizationUsageSummaryResponse` | 声明 `external_sites` 类型 |
| `frontend/src/components/admin/organization-usage/OrganizationUsageOverview.vue` | `asOfLabel`、`externalSiteLabels` | 展示外站同步水位与 `stale` 告警 |
| `frontend/src/utils/organizationUsageReport.ts` | `buildOverviewRows` | 在 Excel 报表概览 Sheet 写入「外站汇总截至」元信息 |
| `tools/multi-site-sync/sync_external_usage.py`、`sync_users.py`、`sync_common.py`、`remote/export_usage_daily.sh`、`remote/apply_user_sync.sh`、`config.example.json`、`remote/site.conf.example`、`test_sync.py` | 同步脚本、配置示例与单元测试 | 仓库托管的用量汇总、人员差集同步、远端受限入口脚本及自动化测试（部署至 `/opt/sub2api/ops/` 仅作为仓库安装副本） |
| `backend/internal/repository/organization_usage_rollup_plan_test.go`、`external_usage_sync_sql_test.go`、`backend/internal/service/organization_usage_service_test.go` | Go 单测 | 6 类 `as_of` 边界、外站范围不随本地水位/脏日期变化、平台表达式与 `usageLogEffectivePlatformExpr` 一致、两份 SQL 只授 `EXECUTE` 且固定 `search_path`、00:30/01:30 `stale` 宽限 |
| `backend/internal/repository/organization_usage_external_integration_test.go` | 隔离 PG 集成测试（`-tags=integration`） | 外站行在概览/组织/平台/人员/峰值/明细/趋势各面一致、大小写重复邮箱不双计、停用与未知邮箱不计入、`as_of` 当天不取外站整日、关闭本地日汇总结果相同、平台筛选、负责人只见授权成员；同步水位与失败状态；`usage_exporter` / `user_syncer` 以 `SET ROLE` 验证对原表零权限（按 SQLSTATE `42501` 判定）、导出按北京日分桶且费用为精确小数、`184` 触发器入队、不恢复本地停用、空快照/空白名单/白名单无账号/超阈值停用被拒 |

---

## 6. 每日 01:00 跨站用量汇总链路

### 6.1 总体数据流与最小权限通道

```mermaid
flowchart LR
    CRON["118 定时任务\n每日 01:00 Asia/Shanghai\ntools/multi-site-sync/sync_external_usage.py"]
    SSH1["私网 SSH 密钥 1（用量导出专用）\n192.168.164.52 → 192.168.164.237:32333\nauthorized_keys command=export_usage_daily.sh"]
    PG124[("124 PostgreSQL 15\n仅监听 127.0.0.1\nusage_exporter 仅 EXECUTE export_external_usage_daily\n单 REPEATABLE READ 快照输出明细+合计")]
    PG118[("118 PostgreSQL 15\n仅监听 127.0.0.1\n单事务替换 external_usage_user_daily_rollups\n写 external_usage_sync_runs")]
    ALERT["邮件告警\nsmtp.263.net（失败/未匹配/冲突）"]
    RPT["118 组织用量报表\n/admin/organization-usage\n显式展示外站同步水位（01:30 宽限）"]

    CRON --> SSH1 --> PG124
    PG124 -- "含明细与合计的 JSON 负载" --> CRON
    CRON -- "十进制校验一致后原子替换" --> PG118
    CRON -. "异常或未匹配邮箱" .-> ALERT
    PG118 --> RPT
```

分工：118 侧 `sync_external_usage.py` 负责窗口推导、合计的十进制比对与原子替换；124 侧强制命令脚本只校验参数并调用受限函数。

### 6.2 动态续传窗口与防漏机制

每次运行从 118 `external_usage_sync_runs` 动态推导窗口（支持 `--from` / `--to` 手工覆盖）：
- `window_end = 昨天（Asia/Shanghai）`；
- 查询 `SELECT MAX(window_end) FROM external_usage_sync_runs WHERE site_id = :site_id AND status = 'success'` 得到 `last_synced`；
- `window_start = LEAST(昨天 - 2 天, COALESCE(last_synced, 该站点配置的 first_date))`（`site-124` 的 `first_date = 2026-12-02`，即其首条记录日期；新增站点各配各的）；
- **效果**：日常连续成功时自动重刷近 3 天；即使连续失败超过 3 天，恢复后首轮自动从上次成功日期一路补齐到昨天，绝不永久漏日。
- **手工窗口不留缺口**：`--from` 晚于 `last_synced + 1 天`、或 `--to` 晚于昨天时拒绝执行。水位取成功记录的最大 `window_end`，被跳过的日期不会再自动补齐，页面也看不出缺口。

### 6.3 单快照“明细 + 合计”校验（正确区分合法 0 用量与传输失败）

124 受限脚本 `remote/export_usage_daily.sh`（由 `authorized_keys` 强制命令调用；两个日期只从 `SSH_ORIGINAL_COMMAND` 读取，必须严格是 `YYYY-MM-DD YYYY-MM-DD`，不接受命令行参数，单次窗口不超过 `site.conf` 的 `MAX_WINDOW_DAYS`）在**单个只读事务 `BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY`** 内调用 `export_external_usage_daily(p_start, p_end)`，输出单个 JSON 对象到 stdout（含 `site_id`、`window_start`、`window_end`、`row_count`、`total_requests`、`total_actual_cost` 与 `rows`）：

- **校验规则**（`sync_external_usage.py` 使用 Python `Decimal` 精确十进制比对）：
  - SSH 退出码为 `0` 且 JSON 结构完整、`site_id`/`window_start`/`window_end` 与请求一致；
  - `len(rows) == row_count`、`SUM(rows.requests) == total_requests`、`SUM(Decimal(rows.actual_cost)) == Decimal(total_actual_cost)`；
  - **合法零用量**：当 124 在该窗口确无请求时，`row_count == 0`、`total_requests == 0`、`total_actual_cost == "0"` 且 JSON 完整，判定为**合法成功**——不插新行、记 `status = 'success'`；库内该窗口原本有行时按下一条处理；
  - **只增不减**：已封账日的原始日志只会迟到追加。替换前按 `bucket_date` 比较新负载与库内现有行的请求数合计，任一天变少即说明 124 侧数据被清理、还原或连错了库，整轮回滚、保留旧行并告警；确属有意清理时带 `--allow-shrink` 并显式给出 `--from`/`--to` 手工执行一次。只比请求数：清理、还原或连错库必然让请求数下降，不另比 Token 与费用；
  - **落库后复核**：替换与写成功记录在同一事务内；插入后再按窗口统计行数、请求数与金额，与负载合计不一致即回滚；
  - **真正失败**：SSH 中断、超时、JSON 截断、校验和不匹配时，**直接回滚不删旧数据**，在 `external_usage_sync_runs` 记 `status = 'failed'` 与 `error_message` 并触发告警；连本机水位都读不到时写不进失败记录，只告警。
- **装载方式**：负载经 stdin 用 `\copy ... from pstdin` 进临时表再展开，不拼进 SQL 文本，语句报错时不会把整份数据带进 PostgreSQL 日志（118 的同步库用户因此需要数据库的 `TEMP` 权限，默认经 `PUBLIC` 已有）。
- **命令行**：`--site`、`--from`/`--to`（必须带 `--site`）、`--allow-shrink`（必须同时带 `--site`、`--from` 和 `--to`：放行范围由操作者逐日写明，不落在自动推导的窗口上）、`--dry-run`（只拉取、校验和比对，不写库、不记失败、不告警）。手工窗口不合规属于操作者输入错误，退出码 2，不记失败、不告警。退出码：0 成功，1 有站点失败，2 参数或配置错误，3 另一轮在跑。

### 6.4 同步后自动核查与现有通知渠道告警

每次落库完成后执行 2 项自动审计，任一触发异常或同步失败即经 118 现有 **`smtp.263.net`** 发邮件给运维收件人（同时报表页面通过 `external_usage_sync_runs` 自动显示 `stale` 警示）：
1. **未匹配 / 非活跃邮箱检查**：检查窗口内 `external_usage_user_daily_rollups` 中是否存在 118 非活跃或不存在的 `user_email`，写入 `unmatched_emails` 并邮件列出明细；
2. **118 大小写重复邮箱检查**：检查 118 `users`（`deleted_at IS NULL`）是否存在 `LOWER(BTRIM(email))` 冲突。

新增 125/126 时，在新站点安装同一导出函数与受限密钥，并在 118 同步配置清单增加一条（`site_id`、SSH 目标、`first_date`），不改代码。

---

## 7. 推广分流前治理与人员一致保障

### 7.1 推广分流前必做的两项存量清理（堵住额度翻倍与残留越权）

在向更多部门推广 124 之前，必须在 118 与 124 完成以下一次性清理：

1. **124 管理权限清零与治理分工**：
   - 书面确定 **124 站点管理员白名单**（仅保留 1–2 个运维/站长 `admin` 邮箱，写入 124 本机的人员同步白名单配置）；
   - 在 124 执行权限清理：清空 `department_access_grants`（当前 5 条）与 `organization_access_grants`（当前 1 条），并将白名单外的所有 `admin`（当前共 4 人）及全部 `sub_admin`（当前 7 人）降级为 `role = 'user'`、`admin_permissions = '[]'::jsonb`（自动触发 `trg_users_auth_cache_invalidation`）；
   - **明确权责**：124 停用全部部门/组织负责人能力，124 的订阅分配、额度重置、账号池与分组维护统一由 124 站点管理员操作；118 继续作为全公司部门/组织负责人唯一后台。
2. **双站存量订阅按归属站点清理（彻底堵住额度翻倍）**：
   - 按 1:A 分流清单明确每名员工的唯一归属站点（118 或 124）；
   - 在 124 上将**非 124 归属员工**的存量活跃 `user_subscriptions`（调研时 306 条，2026-12-04 为 231 条）全部撤销/清退（必要时一并停用其迁入的 124 存量 `api_keys`）；
   - 对已切至 124 的员工，切换完成后撤销其在 118 上对应的重叠订阅；
   - 核对 124 `settings` 中 `default_subscriptions = []`、`default_platform_quotas` 全 `null` 且新建用户 `balance = 0`，确保同步过去的新用户不会自动获发额度。

### 7.2 124 注册、找回密码与改密收口清单

1. 将 124 `settings.registration_enabled` 设为 `'false'`（2026-12-04 已改）；
2. 将 124 `settings.password_reset_enabled` 设为 `'false'`（2026-12-04 已改；避免用户在 124 自助重置密码后被下轮同步覆盖）；
3. 核查并确认全部第三方自动注册 / 绕过注册开关关闭（`dingtalk_connect_bypass_registration=false` 及 OIDC / LinuxDo / WeChat / GitHub / Google 均关闭）；
4. 自助换绑登录邮箱的接口存在且没有开关：`POST /api/v1/user/account-bindings/email`（`BindEmailIdentity`）凭当前密码和发往新邮箱的验证码即可替换主邮箱，只受 `registration_email_suffix_whitelist` 与邮箱黑名单限制，不受 `registration_enabled` 控制。须核查两站该白名单已限定为公司域名；公司每人仅一个邮箱、收不到另一个公司邮箱的验证码，实际难以触发。一旦发生：在 124 换绑的账号会被下轮同步停用并按原邮箱新建空账号，在 118 换绑按 §7.4 处置。个人中心改密 `PUT /api/v1/user/password` 同样无全局关闭开关，员工接入说明明确约定**改密统一在 118 操作**（若在 124 误改密码，下轮同步会在 10 分钟内以 118 为准覆盖）；
5. 运维约定：不在 124 后台手工新建普通用户，常规员工离职/停用统一优先在 118 操作。

### 7.3 118 → 124 人员单向同步（`SECURITY DEFINER` 差集规则 + 双密钥隔离）

使用**独立的第二把私网 SSH 密钥**（`authorized_keys` 强制绑定 `restrict,from="192.168.164.52",command="/opt/xyai-multi-site-sync/apply_user_sync.sh"`；`restrict` 关闭转发、pty 等全部可选能力，以后 OpenSSH 新增的能力也默认关闭）与 124 独立角色 `user_syncer`（仅具 `EXECUTE ON FUNCTION apply_user_sync(JSONB, TEXT[], BOOLEAN)` 权限），由 `tools/multi-site-sync/sync_users.py` 默认每 10 分钟执行一次（管理员可手工立即触发，01:00 用量汇总前兜底执行一次）：

1. 118 导出活跃用户 JSON 快照：`{ (LOWER(BTRIM(email)) AS norm_email, email, password_hash, username) | deleted_at IS NULL AND status = 'active' }`；
2. 经密钥 2 传给 124 `apply_user_sync` 在单事务内完成差集停用（自动经 `184` 触发器失效全部有效 Key 缓存并记 `disabled_by_sync=TRUE`）、仅恢复 `disabled_by_sync=TRUE` 的回归用户（**不覆盖 124 管理员本地手工停用**）、新增 `users` + `auth_identities`、以及改密/用户名同步；
3. 部门/组织变更不同步 124，118 报表按当前归属实时归类；
4. 执行失败、白名单异常或触发批量停用保护时，经 `smtp.263.net` 发告警邮件（带退避去重）。

通道约束：

- **118 只能送快照**：经密钥 2 只通过 stdin 传活跃用户快照。白名单与 `p_force` 只取自 124 本机配置和 124 本机手工执行，强制命令脚本忽略 SSH 传入的任何参数。白名单若由 118 传入，118 一旦失陷即可改写它，再用快照里的密码哈希覆盖 124 站点管理员的密码。
- **快照不落盘**：快照含 `password_hash`，两端都不写文件、不写日志。
- **传输校验**：stdin 第 1 行是第 2 行（单行 JSON 快照）的 SHA-256，124 侧在连接数据库之前核对，传输截断直接拒绝；快照经 `\copy ... from pstdin` 进会话级临时表，不出现在 SQL 文本和进程参数里（`user_syncer` 需要数据库的 `TEMP` 权限）。
- **演练与上线开关在 124**：124 `site.conf` 的 `USER_SYNC_MODE` 缺省为 `dry-run`——脚本在事务内调用函数后 `ROLLBACK`，返回四个计数与两个邮箱数组；核对无误后改为 `apply`。118 侧脚本没有对应参数（只有不连外站的 `--export-only`）。
- **一次性 force**：运维在 124 本机 `touch` `FORCE_FLAG_FILE`，下一轮 `apply` 用掉并删除；超过 `FORCE_MAX_AGE_SECONDS`（缺省 3600）的旧标志删除且不生效，`dry-run` 只预览不消耗。输入校验未通过或另一轮在跑时不消耗；标志在调用数据库之前删除，保证最多生效一次，此后函数拒绝或数据库失败都不恢复，失败结果带 `force_consumed=true`，118 的告警会注明需在 124 重新 `touch`。
- **拒绝与失败分开报**：函数主动拒绝一律是不带 `ERRCODE` 的 `RAISE EXCEPTION`（SQLSTATE `P0001`，消息以 `apply_user_sync refused:` 开头、纯 ASCII），脚本把这条消息带回 118 进告警；其他数据库错误只回通用文案，原文留在 124 的 PostgreSQL 日志，避免报错上下文带出快照片段。

### 7.4 极少数 118 改邮箱场景的人工处置步骤

公司采用企业邮箱注册（每人唯一邮箱、基本不变更），故不引入跨站用户 ID 强耦合。若极少数情况确需修改某员工登录邮箱，**首选先改 124 再改 118**：124 站点管理员先在 124 后台把该账号邮箱改为新邮箱，随后在 118 修改；期间该 124 账号可能被同步短暂停用，118 改完后的下一轮自动恢复（`disabled_by_sync=TRUE`）。这样 124 的 Key、订阅和账号都保留，再用 `--from` 回刷受影响日期即可让历史外站行改记到新邮箱。

如果已经先在 118 改了（124 新邮箱空账号已被同步建出），按以下 3 步处置：
1. 下轮人员同步自动停用 124 旧邮箱账号并按新邮箱新建空账号；
2. 124 站点管理员为该员工新邮箱重新分配订阅，并通知员工用新邮箱登录 124 重建 API Key；
3. 若需保留超过 3 天重刷窗口前的历史 124 报表数据，运维在 118 单事务内将 `external_usage_user_daily_rollups` 中旧邮箱历史行按 `(site_id, bucket_date, new_email, platform)` 累加合入新邮箱并删除旧邮箱行。须等旧邮箱最后一个有用量的日期移出 3 天重刷窗口后再做，否则次日重刷会按 124 旧账号的邮箱把这些行写回。

---

## 8. 关键约束与易错点

| 编号 | 规则 | 依据 |
| --- | --- | --- |
| **E1** | **绝不向 118 `usage_logs` 或 `usage_user_daily_rollups` 写外站数据** | `usage_logs` 有 25 处非测试消费者；`usage_user_daily_rollups` 会被 `ReconcileOrganizationUsageRollups` 每小时对账重建抹除。 |
| **E2** | **外站时间边界 `extStart`/`extEnd` 必须独立于 `rollupDisabled` 与 `closedBefore`** | 若复用 `rollupEnd`，当 118 关闭 `organization_usage.rollup_enabled` 或重建水位时，外站用量会静默消失。 |
| **E3** | **全链路邮箱规范化统一使用 `LOWER(BTRIM(...))`，并用 `external_email_owner` 防双计** | `users_email_unique_active` 区分大小写；若 CTE 用 `LOWER` 而表约束用 `LOWER(BTRIM)` 会出现首尾空格失配。 |
| **E4** | **外站行只在 `organizationUsageDaysCTE` 合并一次；平台筛选与平台拆分一律用 `organizationUsagePlatformExpr`** | 主表/组织/趋势/周期（`usage_rows`）与部门/平台卡片（`breakdowns`）共用该 CTE；在别处另写一遍合并，或对外站行直接用 `usageLogEffectivePlatformExpr`（外站行没有分组和账号，会全部落到 `unknown`），卡片与主表数字就不平。 |
| **E5** | **124 导出函数与人员同步函数均必须采用 `SECURITY DEFINER` 且 DDL 入库受测** | `export_external_usage_daily` 兼顾最小脱敏列与索引下推，且单测锁定平台表达式与 `usageLogEffectivePlatformExpr` 一致；`apply_user_sync` 规避 migration 184 触发器非 `SECURITY DEFINER` 导致 `user_syncer` 读 `api_keys` 报错或明文 Key 泄露。 |
| **E6** | **T+1 是结构性属性，页面与 Excel 必须显式展示外站水位，且 `stale` 判定带 `01:30` 宽限** | 前端每次请求必带 `as_of`，当天外站行按 `< calendarDay(as_of)` 裁剪；若无 `01:30` 宽限，每日 `00:00–01:00` 必然误报 `stale`。 |
| **E7** | **推广分流前必须清退非归属站点订阅、124 残留管理权限，并关闭注册与找回密码** | 124 调研时残留 306 条活跃订阅、4 名 `admin`、7 名 `sub_admin`、5 条部门授权、1 条组织授权且 `registration_enabled=true`、`password_reset_enabled=true`；除订阅外已于 2026-12-04 清理。 |
| **E8** | **人员同步必须按差集停用、仅恢复 `disabled_by_sync=TRUE` 账号、新增须同步写 `auth_identities`，空快照与超阈值批量停用必须拒绝** | 差集覆盖 118 改邮箱/停用/删除；`external_user_sync_state` 防止覆盖 124 本地手工停用；`userRepository.create` 配套写入 `auth_identities`；118 侧快照为空或被截断时，无保护的差集会停用 124 全员。 |
| **E9** | **两站 OAuth 上游账号必须严格互斥，且若上线前曾向 118 临时补录 `tmp124:` 日志须先清账再回刷** | OAuth 同号双活会互踢 refresh token；不先清临时补录行会导致 `12-02`~补录日数据在 `usage_logs` 与 `external_usage_user_daily_rollups` 重复计算。 |
| **E10** | **用量导出与人员同步拆分两把受限 SSH 密钥与两个 `EXECUTE`-only 角色，脚本与测试入库 `tools/multi-site-sync/`** | 避免只读通道混入写权限、连续失败超 3 天漏补、合法 0 用量误报，以及脚本脱离仓库版本控制与测试覆盖。 |
| **E11** | **外站已同步日的请求数只增不减；手工窗口不得在水位之后留缺口；白名单与 `p_force` 只在 124 本机给出** | 已封账日变少说明 124 数据被清理、还原或连错库，照常替换会抹掉 118 已有历史；水位取最大 `window_end`，跳过的日期不会自动补；白名单若由 118 传入，118 失陷即可覆盖 124 站点管理员密码。 |
| **E12** | **124 的 `/etc/hosts.allow` 会被开机与定时 Puppet 覆盖，必须保留 `xyai-ensure-hosts-allow` 自愈守护** | 2026-12-09 10:42 重启 124 时，`xunyou-runpuppet.service`（及 `*/10` 的 `/etc/cron.d/run-puppet`）用公司基线重写 `/etc/hosts.allow`，抹掉了 `sshd:192.168.164.52`，导致 118 同步报 `kex_exchange_identification: read: Connection reset by peer`；必须由开机服务与错峰 cron 双重自愈（见 §9.4）。 |
| **E13** | **124 承载的双站多出口 SOCKS5 池必须按端口段 + 公网尾号物理分池，且私网段必须配 `nftables` 入站白名单** | 118 与 124 库独立、代理绑定数互不可见，124 用 `127.0.0.1:30001-30030`、118 用 `192.168.164.237:30101-30140` 且公网尾号严格互斥才能防跨站撞出口 IP；124 `eth0` 同时承接公网 EIP 1:1 NAT，必须由 `nftables` 仅放行 `192.168.164.52` 入站并禁访私网/回环（见 §9.4）。 |

---

## 9. 实施步骤、回滚与验证清单

### 9.1 实施顺序（零业务中断）

1. **阶段 1 — 代码、前端水位展示、同步脚本与测试开发（本地仓库）**
   - 新增 migration `266`、`external_usage_export_func.sql`、`external_user_sync_func.sql`；
   - 修改组织用量后端仓储/服务及前端水位与 Excel 导出；
   - 在 `tools/multi-site-sync/` 实现用量汇总脚本、人员同步脚本、远端受限命令脚本及自动化测试；
   - 跑齐 Go 单测、隔离 PG 集成测试（含低权限角色 `usage_exporter` / `user_syncer` 实测）、EXPLAIN 核查、Python 单测与前端测试/构建。
2. **阶段 2 — 118 发布升级（无外站数据时零回归）**
   - 118 发版自动执行 migration 266；
   - 验证 `external_usage_user_daily_rollups` / `external_usage_sync_runs` 为空时，118 `/admin/organization-usage` 全部接口与导出和升级前完全一致。
3. **阶段 3 — 124 推广前治理与人员同步上线（推广分流前必做）**
   - 确定 124 站点管理员白名单，清空 124 两张授权表并降级非白名单 `admin`/`sub_admin`；
   - 按 1:A 归属站点清单清退非归属用户的 124 存量订阅（并按需回收其 124 存量 Key）；
   - 关闭 124 `registration_enabled`、`password_reset_enabled` 与全部第三方自动注册开关；
   - 安装 `external_user_sync_func.sql`、`user_syncer` 角色、受限 SSH 密钥 2 及仓库内 `apply_user_sync.sh` / `sync_users.py`；124 `site.conf` 先保持 `USER_SYNC_MODE=dry-run` 手工跑一轮，核对计数与两个邮箱数组后改为 `apply`，再开启 10 分钟定时同步。
4. **阶段 4 — 定时用量汇总上线与历史回刷**
   - 在 124 安装 `external_usage_export_func.sql`、`usage_exporter` 角色、受限 SSH 密钥 1 与 `export_usage_daily.sh`；
   - 若此前曾向 118 临时补录过 `tmp124:` 应急日志，先在 118 执行 `DELETE FROM usage_logs WHERE request_id LIKE 'tmp124:%'` 清账并等待日桶重算（分组与组织日汇总由 `usage_logs` 触发器标脏后自动重建；管理总览的预聚合没有触发器，清账后核对受影响日期，仍偏高时调用一次 `POST /api/v1/admin/dashboard/aggregation/backfill`）；
   - 在 118 部署仓库内 `sync_external_usage.py`（接入 `smtp.263.net` 告警）并配置 `01:00` cron；
   - 手工执行一次 `2026-12-02` 至昨天的历史回刷，核对 118 `/admin/organization-usage` 页面、水位提示、Excel 导出与 `118 + 124` 手工聚合完全一致。
5. **阶段 5 — 按部门/分组推广分流与 124 扩盘**
   - 按 1:A 规则逐步将目标部门切至 124 Base URL，切换完成即由管理员同步回收其在 118 的重叠订阅、在 124 分配订阅；
   - 124 扩盘后启用本机请求归档与每日清理脚本。

部署要点（脚本只用 Python 3.8 标准库、`psql` 与 `ssh`，文件头有完整说明）：

- **安装目录**：两站都用 root 所有的 `/opt/xyai-multi-site-sync/`，不放进 `/opt/sub2api`。118 的 `/opt/sub2api` 是必须保持干净的发布工作树；两站的应用目录都归应用用户所有，强制命令脚本放在里面，应用用户就能替换它。
- **118**：`sync_common.py`、`sync_external_usage.py`、`sync_users.py` 放安装目录；配置 `multi-site-sync.json`（`root:xyai-sync` 0640，不含密码，示例 `tools/multi-site-sync/config.example.json`：本机 `psql` 命令、各站点 `site_id`/`first_date`/SSH 目标与两把私钥路径、SMTP 告警、状态文件与锁目录），数据库与 SMTP 密码分别放 `PGPASSFILE` 和 `smtp_password_file`（0600，属运行用户），两把私钥在 `keys/`（0700）。运行用户 `xyai-sync` 没有登录 shell，主目录 `/var/lib/xyai-multi-site-sync` 放告警状态、进程锁与 `known_hosts`。`known_hosts` 预先写入 124 的**全部类型**主机密钥（脚本使用 `BatchMode` 与 `StrictHostKeyChecking=yes`；只写一种时客户端可能协商到另一种，报 `Host key verification failed`），密钥从 124 本机读取，不用 `ssh-keyscan` 盲信。同步库用户 `multi_site_sync` 只需：`users` 的 `id, email, password_hash, username, status, deleted_at` 六列只读；`external_usage_user_daily_rollups` 查、删、插；`external_usage_sync_runs` 查、插、改及其序列（后两张表在 migration 266 之后才能授权）。
- **124**：`export_usage_daily.sh`、`apply_user_sync.sh` 与 `site.conf`（示例 `tools/multi-site-sync/remote/site.conf.example`）同放安装目录，root 所有；`site.conf` 为 `root:xyai-sync` 0640，`.pgpass` 属登录用户 0600；`run/` 子目录对登录用户可写，放进程锁与 force 标志。两把密钥共用一个登录用户 `xyai-sync`（密码锁定），靠各自的强制命令和两个数据库角色隔离；该用户的主目录和 `authorized_keys` 归 root，账号自己放宽不了限制。密钥 1 的 `authorized_keys` 行与 §7.3 密钥 2 同构，`command=` 换成 `export_usage_daily.sh`。124 的 sshd 另有 TCP wrappers（`/etc/hosts.deny` 为 `sshd:ALL`），`/etc/hosts.allow` 必须有 118 的私网地址（`sshd:192.168.164.52`），否则连接在密钥交换前被重置（`kex_exchange_identification: Connection reset by peer`）。依赖 `flock`、`sha256sum` 与 GNU coreutils。两份函数 SQL 用应用表属主（非超级用户）执行。
- **cron（118，`/etc/cron.d/xyai-multi-site-sync`，以 `xyai-sync` 运行；服务器时区不是北京时间时加 `CRON_TZ=Asia/Shanghai`）**：`5-55/10 * * * *` 跑 `sync_users.py`；`0 1 * * *` 先跑一次 `sync_users.py` 再跑 `sync_external_usage.py`。十分钟任务错开到 5 分，避免与 01:00 的兜底执行抢进程锁（抢不到的一方退出码 3）。输出追加到 `/var/log/xyai-multi-site-sync/{users,usage}.log`，按周轮转。

后续变更：两份函数 DDL 改动后随发版在 124 重新执行（`CREATE OR REPLACE`，幂等；签名变化时先 `DROP FUNCTION` 旧签名，否则会留下重载）；`tools/multi-site-sync/` 脚本同样从仓库重新安装，不在服务器上直接改。

### 9.2 回滚方案

- **停用跨站汇总（秒级）**：注释 118 用量汇总 cron 并清空 `external_usage_user_daily_rollups` 与 `external_usage_sync_runs`，立即恢复纯 118 单站口径与原界面展示，无需重启 118。
- **回退代码**：回滚组织用量仓储/服务/前端改动并重部署；migration 266 新增表不干扰任何既有逻辑，可保留或事后清理。
- **回退人员同步**：停用人员同步 cron 即可，不删除 124 已有用户记录。

### 9.3 验证命令（实现阶段执行）

- 后端单元测试（含平台表达式锁定、计划边界、`01:30` 宽限 `stale` 判定）：
  ```powershell
  cd backend
  go test -count=1 ./internal/repository -run 'TestOrganizationUsage|TestExternalUsageExportFuncPlatformExpr|TestExternalSiteFunctions'
  go test -count=1 ./internal/service -run 'TestOrganizationUsage'
  ```
- 隔离 PostgreSQL 集成测试与 EXPLAIN 核查（`SUB2API_POSTGRES_ONLY_INTEGRATION_DSN` 指向独立测试库，覆盖 `usage_exporter` / `user_syncer` 最小权限、`apply_user_sync` 触发 migration 184 outbox 入队与不覆盖本地停用；EXPLAIN 用例需另设 `ORGANIZATION_USAGE_RUN_EXPLAIN=1`，否则跳过）：
  ```powershell
  cd backend
  go test -tags=integration -p 1 -count=1 ./internal/repository -run 'TestOrganizationUsage|TestDepartmentQueryCountIntegration|TestExternalUsageSyncSQL' -v
  ```
- 同步脚本测试（`ApplyUserSyncScriptTests` 需要 `flock`，Windows 的 Git Bash 没有时会跳过，改 `remote/*.sh` 后须在 Linux 上或补一个 `flock` 再跑）：
  ```powershell
  python -m unittest discover -s tools/multi-site-sync -p "test_*.py" -v
  ```
- 前端测试、类型检查与构建：
  ```powershell
  cd frontend
  pnpm.cmd run typecheck
  pnpm.cmd exec vitest run src/components/admin/organization-usage src/utils/__tests__/organizationUsageWorkbook.spec.ts src/views/admin/__tests__/OrganizationUsageView.spec.ts src/i18n
  pnpm.cmd run build
  ```
- 后端编译检查：
  ```powershell
  cd backend
  go build ./...
  ```
- 生产上线验收：
  1. 校验 124 `usage_exporter` 与 `user_syncer` 直查 `users` / `accounts` / `api_keys` 均报权限拒绝，各自仅能执行对应的 `SECURITY DEFINER` 函数；经密钥 2 附带任何参数都不改变白名单与 `p_force`；
  2. 校验 118 停用测试用户后，下轮同步停用 124 对应账号、`auth_cache_invalidation_outbox` 入队失效、旧 Key 秒级被拒；校验 124 管理员本地手工停用账号不会被下轮同步误恢复；
  3. 校验 124 零用量窗口（库内原本无行）同步返回 `status='success'`；库内已有行而新负载某天请求数变少时整轮被拒并告警，带 `--allow-shrink` 与显式 `--from`/`--to` 才替换；`--from` 在水位之后留缺口时被拒；模拟连续失败后恢复，自动从 `last_synced` 续传补齐；空快照与超阈值批量停用被 `apply_user_sync` 拒绝；
  4. 校验每日 `00:30` 不误报 `stale`、`01:35` 未覆盖昨天时标红 `stale`；对比 118 网页与 Excel 导出合计与 `118 + 124` 实库合计数，误差为 `0`。

### 9.4 124 重启断同问题自愈与双站共享多出口 SOCKS5 池（118 ⇄ 124 跨站网络共管）

118 与 124 之间当前存在两条跨站私网依赖（`192.168.164.52 ↔ 192.168.164.237`）：一条是 **118 → 124 SSH 同步通道（`:32333`）**，另一条是 **118/124 共用 124 `socks5` 网卡的多出口代理池（`xyai-socks-pool`）**。两者与 124 重启及 Puppet 基线的关系集中记录于此：

1. **上次 124 重启导致不能同步的根因与自愈机制（2026-12-09 故障复盘）**
   - **故障现象与根因**：124 启用了 TCP wrappers（`/etc/hosts.deny` 为 `sshd:ALL`）。2026-12-09 10:42 重启 124 后，公司基线服务 `xunyou-runpuppet.service`（开机执行 `/opt/xunyou/init/bin/run-puppet`，且 `/etc/cron.d/run-puppet` 每 `*/10` 分钟检查更新）用基线模板重写了 `/etc/hosts.allow`，抹掉了手工添加的 `sshd:192.168.164.52`，导致 118 在 `10:45`、`10:55` 同步人员时报 `kex_exchange_identification: read: Connection reset by peer`。
   - **线上自愈三件套（均位于 124，2026-12-09 11:08 上线）**：
     - 幂等修复脚本：`/opt/xyai-multi-site-sync/ensure_hosts_allow.sh`（带 `/run/xyai-ensure-hosts-allow.lock` 文件锁，检查 `/etc/hosts.allow` 缺失 `sshd:192.168.164.52` 时自动补回并写 syslog `xyai-hosts-allow: restored sshd:192.168.164.52 in /etc/hosts.allow`）；
     - 开机自愈服务：`/etc/systemd/system/xyai-ensure-hosts-allow.service`（`After=network.target xunyou-runpuppet.service`，确保开机 Puppet 跑完后立即补回）；
     - 定时错峰守护：`/etc/cron.d/xyai-ensure-hosts-allow`（`3-59/10 * * * *` 与 `58 0 * * *`，卡在 `*/10` Puppet 之后 3 分钟、118 `5-55/10` 人员同步与 `01:00` 用量同步之前 2 分钟执行；2026-12-16 14:00 运维更新 Puppet 后已于 `14:03:01` 自动触发补回，同步零中断）。

2. **124 多出口 SOCKS5 地址池（124 本机 + 118 跨站复用，2026-12-16 上线，零代码改动）**
   - **底层网络**：运维在 124 新建虚拟网桥 `socks5`（`/etc/netplan/51-socks5.yaml`），绑定 `11.69.180.1/22`～`11.69.183.254/22` 共 1022 个源 IP，经 FRRouting（`/etc/frr/frr.conf`）注入 OSPF Area 0 走 `looped-network`（`10.16.118.253 → 10.16.118.1`）出站，映射到美国 PDX 公网出口 `38.45.137.<N>` / `38.45.139.<N>`（单源 IP 尾号 `<N>` 固定，在 `.137` 与 `.139` 两 C 段双网关间 ECMP 轮转；公网池小于 1022 个，选源 IP 必须先实测去重并排除 124 默认 `.84` 与 118 默认 `.119`）。
   - **服务与双站物理分池**：在 124 部署独立 systemd 服务 `xyai-socks-pool-filter.service` + `xyai-socks-pool.service`（低权限用户 `xyai_socks`，程序 `/opt/xyai-socks-pool/sing-box`，配置 `/etc/xyai-socks-pool/config.json`，清单 `/etc/xyai-socks-pool/pool-manifest.json`，开机自启，不与 Puppet 托管项冲突）：
     - **124 本机专属池（30 个去重出口）**：监听 `127.0.0.1:30001`～`30030`（独立随机账密，124 后台导入备份 `/etc/xyai-socks-pool/sub2api-proxies-import.json`）；
     - **118 跨站专属池（40 个去重出口，与 124 池公网尾号零重叠）**：监听 `192.168.164.237:30101`～`30140`（独立随机账密，118 后台导入备份保存在 124 `/etc/xyai-socks-pool/sub2api-118-proxies-import.json`）。两站后台协议均统一采用 **`socks5h`**（确保 HTTP 网关与 `openai_ws_client.go` WebSocket 拨号器一致走代理端 DNS）、`fallback_mode=none`（故障不静默退回直连）。
   - **安全边界（`nftables` 独立表 `inet xyai_socks_pool`，`/etc/xyai-socks-pool/outbound.nft`）**：
     - 入站 `inbound_guard`：`30101-30140` **仅放行 `eth0` 上源 IP 为 `192.168.164.52`（118 私网）** 的连接，经公网 EIP `124.223.222.6` 1:1 NAT 进来的流量及其他内网来源一律 `drop`；`30001-30030` 非 `lo` 一律 `drop`；
     - 出站 `output_only`（按 `skuid "xyai_socks"` 过滤）：仅放行 `eth1` VXLAN `4789`、`lo` `30001-30030` 与 `eth0` `192.168.164.52` `30101-30140` 的 `ct direction reply` 应答包、`looped-network` 公网 TCP 及 `8.8.8.8`/`1.1.1.1` DNS，联合 `sing-box` `ip_is_private` 拒绝访问一切回环、RFC1918 私网、`11.69.180.0/22`、元数据与两站公网 IP。
   - **跨站运维注意**：118 绑定 `192.168.164.237:30101-30140` 的账号依赖 124 在线；**维护或重启 124 会短暂中断 118 上绑定了这批代理的账号请求**（未绑代理的账号不受影响）。124 重启后统一执行下方两条联动核查：
     ```bash
     # 1) 核查跨站同步白名单自愈与服务状态（在 124 执行）
     grep -qxF 'sshd:192.168.164.52' /etc/hosts.allow && echo "hosts.allow OK"
     # 2) 核查双站 SOCKS5 池与防火墙表（在 124 执行）
     systemctl is-active xyai-socks-pool-filter xyai-socks-pool && nft list table inet xyai_socks_pool
     ```

---

## 10. 状态与待办

- **已完成**：
  - 118 与 124 实机网络、带宽（对齐 `link-probe-118-design-cn.md` 2000 Mbps 入口基线与 302 Mbps 隧道峰值）、出口 IP、118 全员邮箱认证现状（155/155）、124 `usage_logs` 零旧行及残留权限/订阅基线核查；
  - 124 非回环网卡故障 IPv6 已持久化禁用（`/etc/sysctl.d/99-disable-ipv6-egress.conf`）；
  - 118 后台已禁用并取消勾选 `c-02`、`c-03`，两站 OAuth 账号池已互斥；
  - 完成架构、双 `SECURITY DEFINER` 最小权限函数、`01:30` 水位宽限、脚本入库与治理细节定稿。
  - **阶段 1 已实现（2026-12-04，分支 `feature/hy/10245_multi_site_usage_sync`）**：migration `266`、两份函数 SQL、组织用量后端合并与水位、前端水位与 Excel、`tools/multi-site-sync/` 脚本与测试。§9.3 各项本地通过；另在本机用 PG16 的两个库分别充当 118 与 124、真实 `psql` 14 端到端实跑：导出、人员同步（演练/落库/幂等/批量停用被拒/force 标志/恢复同步停用且不恢复本地停用/白名单为空或写错被拒/角色直连原表被拒）、用量同步（演练/落库/幂等替换/变少被拒与 `--allow-shrink`/缺口与当天被拒/零用量窗口/未匹配邮箱计数/远端失败保留旧数据并记失败），最后 118 报表合计与手工计算一致、水位与 `stale` 正确。实跑中 SSH 用本机脚本代替，两个强制命令脚本只把进程替换改成临时文件（Windows 版 `psql` 打不开 `/dev/fd`）。
  - **阶段 3 已上线（2026-12-04）**：124 清空两张授权表，角色收敛为 4 名 `admin`（即站点管理员白名单，名单只写在 124 `site.conf`）加 151 名普通用户，`registration_enabled`、`password_reset_enabled` 改为 `false`；第三方登录与绕过注册开关核查均为关闭，`registration_email_suffix_whitelist` 只有公司域名。人员同步演练结果与预检一致（新增 2、停用 0）后切到 `apply`，118 每 10 分钟定时执行，第二轮起无变更。变更前的授权行、被降级账号的角色与两项设置备份在 124 `/root/ms10245-governance-backup-20261204145359.sql`。
  - **阶段 2 已发版（2026-12-04 15:49）**：118 由 main `2dca63e95`（0.2.26）升到 `a75736f04`（0.2.27 与本功能），只重启 sub2api，约 6 秒恢复；migration 266 自动执行，两张外站表建成时为空，新进程启动日志无报错。
  - **阶段 4 已上线（2026-12-04）**：124 装好导出函数、`usage_exporter`、密钥 1 与 `export_usage_daily.sh`；118 给 `multi_site_sync` 授权两张外站表，回刷 `2026-12-02`~`2026-12-03` 成功（7 行、4310 次请求、费用 187.0790874200，无未匹配邮箱），按日与 124 `usage_logs` 直接聚合逐项相等；01:00 定时已加上 `sync_external_usage.py`。
  - 上线演练已确认：两个角色直查任何表都被拒且不能执行对方的函数；真实 SSH 强制命令（密钥 1 的非法参数退出码 2；密钥 2 附带的参数被忽略，仍只按 stdin 校验）；Python 3.8.10 实机运行；真实 `flock`（单轮）；SMTP 实际发信。上线前 118 没有 `tmp124:` 补录行，无需清账。
  - 仍未验证：`from=` 的反向用例（124 公网入口先被 TCP wrappers 重置，测不到这一层）、`flock` 并发互斥、§9.3 验收第 2 条（118 停用测试用户后 124 跟随停用、本地手工停用不被恢复——需要专用测试账号）。
  - **2026-12-09 重启断同修复**：124 重启后 `xunyou-runpuppet.service` 覆盖 `/etc/hosts.allow` 导致 `10:45`/`10:55` 同步失败；同日 `11:08` 在 124 部署 `ensure_hosts_allow.sh` + `xyai-ensure-hosts-allow.service` + `/etc/cron.d/xyai-ensure-hosts-allow` 闭环（2026-12-16 Puppet 变更后已自动自愈验证）。
  - **2026-12-16 双站多出口 SOCKS5 池上线**：基于 124 `socks5` 网卡（`11.69.180.0/22`）部署 `xyai-socks-pool` 与 `nftables` `inet xyai_socks_pool`，124 本机池 `127.0.0.1:30001-30030`（30/30 通过）与 118 跨站私网池 `192.168.164.237:30101-30140`（40/40 通过，公网尾号零重叠、公网 EIP 入站与内网 SSRF 拦截全部通过）均已就绪。
- **待办**：
  1. 管理员在 118 `/admin/organization-usage` 页面与 Excel 核对合并后的合计和外站水位（数据库层面已对平），并观察首个 01:00 定时汇总与次日 `stale` 提示；
  2. 拿到 1:A 归属站点清单后清退 124 非归属订阅（当前 231 条活跃订阅未动）；
  3. 用专用测试账号补做验收第 2 条。
