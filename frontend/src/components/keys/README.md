# Key Components

## GPT-6.3 与 GPT-6.2 配置

- `UseKeyModal.vue` 的 OpenCode 模型 GPT-6.3 Astra 与 GPT-6.2 Sol/Astra 共用 `solAstraOptions`，context 1,050,000 / output 128,000，effort low/medium/high/xhigh/max，`store: false`。已有 GPT-6.1 Sol 沿用同一配置模板；配置不授予模型或 Ultrafast 账号资格。回归：`UseKeyModal.spec.ts`。

## Claude 5.2 配置

- UseKeyModal 的 Anthropic/OpenCode 模型清单加入 Fable/Mythos 5.2，支持 adaptive thinking 与 low/medium/high/xhigh/max effort。Mythos 仍要求上游账号资格；配置生成不扩大模型授权。回归：UseKeyModal.spec.ts。

## 0.2.19 模型清单

- UseKeyModal 的 OpenCode 配置加入 GPT-6.1 Terra，模型/工具协议与后端上游清单同步。既有 remote model catalog、Grok 配置和 API Key 内存边界保持；回归见 UseKeyModal.spec.ts。

## 0.2.15 Codex remote 模型目录

- 选择 remote model catalog 时，Codex/Codex WS 配置追加 `features.api_key_model_discovery=true`；文件模式保持已有配置，验证见 `UseKeyModal.spec.ts`。

## 0.2.11 Codex 模型目录

- Codex 和 Codex WS 默认输出 provider 内 `model_catalog_url` 指向网关 `/v1/models`；用户可选文件模式，使用顶层 `model_catalog_json`。预览使用带 `client_version` 的认证请求，原始响应超过 1 MiB 时自动采用文件模式。
- OpenCode 模型清单增加 GPT-6.1 Sol，context 1,050,000 / output 128,000，effort 提供 low/medium/high/xhigh/max。

本目录维护 API Key 的创建、编辑和使用指引。`UseKeyModal.vue` 根据分组平台生成客户端配置，配置内容必须使用当前网关地址和当前 API Key，不得写入固定凭据。

## `UseKeyModal.vue`

| 平台 | 默认客户端页签 | 生成内容 |
|---|---|---|
| Anthropic | Claude Code | macOS/Linux、CMD、PowerShell 环境变量与 OpenCode |
| OpenAI | Codex | Codex、Codex WebSocket、可选 Claude Code、OpenCode |
| Gemini | Gemini CLI | Gemini CLI 与 OpenCode |
| Antigravity | Claude Code | Claude/Gemini 两种配置与 OpenCode |
| Grok | Grok CLI | `~/.grok/config.toml` / `%userprofile%\.grok\config.toml` 与 OpenCode |

## Grok 配置契约

- Grok 页签使用网关 API base URL，不直写上游 xAI 地址。
- `generateGrokFiles` 生成 `grok` provider/model key，默认模型 `grok-4.5`、`api_backend = "responses"`，并启用 backend search。
- Windows 路径使用 `%userprofile%\.grok`，macOS/Linux 使用 `~/.grok`。
- Grok OpenCode 配置使用 `@ai-sdk/openai`，模型清单包含 `grok-4.5`、`grok-4.3`、`grok-build-0.1` 和 `grok-composer-2.5-fast`。
- 切换 platform 时必须同时重置 client tab 和 OS tab，避免复用上一平台的配置模板。
- 展示代码经过 HTML escape 后再添加高亮，API Key 和 URL 不能以未转义 HTML 注入。

## Codex 认证模式

- 普通 Codex 与 WebSocket v2 模板均使用 `OpenAI` provider；WebSocket 模板设置 `supports_websockets = true`。
- Legacy Login 输出 `requires_openai_auth = true`。API Key Mode 输出 `requires_openai_auth = false` 和 `x-openai-actor-authorization = "local-image-extension"`; 两种模式都生成 `auth.json`。
- provider 选择器测试按 `OpenAI` 定位，并以 `supports_websockets = true` 区分 WebSocket 模板。

## Claude/OpenCode 模型清单

- `generateOpenCodeConfig` 的 Claude 清单包含 `claude-fable-5-1` / `Claude Fable 5.1`，context 为 1,048,576，output 为 128,000，支持 text/image/pdf 输入和 adaptive thinking。
- 新增或重命名 Claude 模型时，要同步后端 `pkg/claude.DefaultModels`、白名单/preset、账号状态短标签与 `UseKeyModal.spec.ts`，避免配置生成器与模型列表分叉。

## 批量 Key 管理

- `BulkEditKeysModal.vue` 将所选 API Key 的更新字段按同一个确认批次发送；选择状态和服务端反馈需保留成功/失败项，不得把未确认的部分失败解释为全部成功。更改提交参数时同步 `BulkEditKeysModal.spec.ts` 与 `frontend/src/api/keys.ts`。

## 验证

```powershell
cmd.exe /c pnpm --dir frontend exec vitest run src/components/keys/__tests__/UseKeyModal.spec.ts
cmd.exe /c pnpm --dir frontend run typecheck
```

修改 provider 名、路径或模型清单时，必须同步 `UseKeyModal.spec.ts` 和对应 i18n key。
