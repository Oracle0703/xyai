# 管理端账号组件

## 0.2.24

账号操作菜单的手动刷新 token 按钮显示频繁刷新提示，并沿用本地 `canManageAccounts` 权限。

- `AccountActionMenu.vue` 使用 `supportsAccountQuota` 为 apikey/bedrock/service_account 判断配额重置能力；菜单仍经过本地 `useAccountOperatorAccess`，子管理员只能执行已授权动作。能力判断不替代后端权限校验。
- 0.2.18 仅同步上游 Vertex 配额判断，本地子管理员限制保留；验证入口为账号操作权限相关 Vitest 与完整前端测试。

ReAuthAccountModal 的 Google 重授权使用专用接口保留模型映射。Antigravity 切换身份时显式清空未返回的 project_id、email 和 plan_type，避免沿用旧身份。
