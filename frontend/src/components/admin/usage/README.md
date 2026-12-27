# 管理端用量组件

## OpenAI cache-write 时长

- `UsageTable.vue` 接受 30m/12h 分项，仅展示后端实际报告的桶，并在存在 12h 写入时显示标记；不把它们改写为 Anthropic 5m/1h。用量列权限、用户账户列与管理端字段投影保持；回归见 UsageTable.spec.ts。

## 0.2.15 同步

- `UsageTable.vue` 显示输出 TPS、长上下文提示，倍率使用 `??` 保留显式 0；速率由 `utils/latencyHealth.ts` 计算。
- `UsageCleanupDialog.vue` 关闭/卸载/新请求时使旧任务列表响应失效；轮询结果只能更新当前请求。验证为 `UsageTable.spec.ts` 和 `UsageCleanupDialog.spec.ts`，清理权限仍仅完整管理员。

本目录维护管理端用量筛选、统计卡片、明细表、排行、导出进度和清理确认。子管理员只拥有只读 usage 能力, `allowCleanup=false` 时不得渲染清理入口。

## 主要合同

| 文件 | 约束 |
| --- | --- |
| `UsageFilters.vue` | 用户/API Key/账号/分组/模型/request type/计费筛选；子管理员使用 compact search API |
| `UsageTable.vue` | 用量明细、IP 地理信息、延迟健康与图片/视频计费展示 |
| `UsageStatsCards.vue` | input/output/cache creation/cache read 等互斥统计口径 |
| `UserTokenRanking.vue` | 按当前筛选条件展示用户 Token 排行并支持下钻 |
| `UsageCleanupDialog.vue` | 仅完整管理员可用的清理确认 |

`UsageFilters.vue` 对外暴露 `setUserKeyword(email)` 和 `getUserSearchRevision()`。路由 `user_id` 的异步邮箱 lookup 必须先记录 revision, 只在 user ID 与 revision 都未变化时回填；用户新输入、清空或程序化设置都不能被迟到响应覆盖。

`live` 与 `cyber` 是独立 request type, 不映射为 legacy stream。可选 `session_id` 只用于客户端会话关联；管理端后端 list 还支持 `request_id` 精确筛选。

## 验证

```powershell
cmd.exe /c pnpm --dir frontend exec vitest run src/components/admin/usage src/views/admin/__tests__/UsageView.spec.ts
cmd.exe /c pnpm --dir frontend run typecheck
```

# 0.2.5 用量表维护

- `UsageTable.vue` 与用户侧用量视图复用；新增 OpenCode Go 平台/图片缓存读取字段时继续以服务端 usage log 的分项为准，不由 UI 把缓存图片 token 重新并入普通图片输入。列设置和筛选调整需同步 `UsageTable.spec.ts`。

UsageTable 的缓存提示按 cache_creation_1h_tokens 是否大于零显示 R-1H 或 R-5m。
