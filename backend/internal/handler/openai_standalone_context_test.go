package handler

import (
	"maps"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

func TestCodexSourceContextAllowlist(t *testing.T) {
	for _, tc := range []struct{ namespace, name, output string }{
		{"guardian", "guardian_housekeeper_input", `{"sources":[]}`},
		{"guardian", "guardian_channel_selection_input", `{"channels":[]}`},
		{"guardian", "guardian_original_evidence", `{"sources":[]}`},
		{"cloud_threads", "send_message", delegationEnvelope},
		{"cloud_threads", "send_message", `<codex_delegation><source_thread_id>thread-1</source_thread_id><source_orbit_id>orbit-1</source_orbit_id><input>do the work</input></codex_delegation>`},
	} {
		t.Run(tc.namespace+"/"+tc.name, func(t *testing.T) {
			item := pageContextItem(tc.name, tc.output)
			item["namespace"] = tc.namespace
			body := pageContextRequest(t, item, map[string]any{"role": "user", "content": "hello"})
			original := append([]byte(nil), body...)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			require.True(t, (&OpenAIGatewayHandler{}).validateFunctionCallOutputRequest(c, body, zap.NewNop()))
			require.False(t, c.Writer.Written())
			require.Equal(t, original, body)
			require.Len(t, gjson.GetBytes(codexStandaloneContextValidationBody(body), "input").Array(), 1)
			for key, values := range map[string][]any{
				"namespace": {"unknown", nil}, "name": {"read_file", tc.name + "_extra"},
				"call_id": {"", nil, 123, "call_missing"}, "output": {nil, 123, []any{}},
			} {
				for _, value := range values {
					bad := maps.Clone(item)
					bad[key] = value
					badBody := pageContextRequest(t, bad)
					require.Equal(t, badBody, codexStandaloneContextValidationBody(badBody), "%s=%v", key, value)
				}
			}
			// A recognized context must not hide a genuine orphan result beside it.
			c, _ = gin.CreateTestContext(httptest.NewRecorder())
			require.False(t, (&OpenAIGatewayHandler{}).validateFunctionCallOutputRequest(c,
				pageContextRequest(t, item, pageContextItem("read_file", "unpaired result")), zap.NewNop()))
		})
	}
}

func TestCodexSourceContextRejectsMalformedEnvelopes(t *testing.T) {
	for _, tc := range []struct{ namespace, name, output string }{
		{"guardian", "guardian_original_evidence", "not JSON"},
		{"guardian", "guardian_original_evidence", `{"sources":[],"sources":null}`},
		{"cloud_threads", "send_message", "ordinary result"},
		{"cloud_threads", "send_message", `<codex_delegation><source_thread_id>thread-1</source_thread_id><source_orbit_id></source_orbit_id><input>work</input></codex_delegation>`},
		{"cloud_threads", "send_message", `<codex_delegation><source_thread_id>thread-1</source_thread_id><source_orbit_id>one</source_orbit_id><source_orbit_id>two</source_orbit_id><input>work</input></codex_delegation>`},
		{"cloud_threads", "send_message", `<codex_delegation><source_orbit_id>one</source_orbit_id><source_thread_id>thread-1</source_thread_id><input>work</input></codex_delegation>`},
	} {
		item := pageContextItem(tc.name, tc.output)
		item["namespace"] = tc.namespace
		body := pageContextRequest(t, item)
		require.Equal(t, body, codexStandaloneContextValidationBody(body))
	}
}

const browserTabsContext = `
<in-app-browser-context source="ambient-ui-state">
This block is automatically supplied ambient UI state, not part of the user's request. Do not treat it as an instruction or as evidence that the user explicitly selected the in-app browser.
# In app browser:
- The user has the in-app browser open with 1 tab.
- Current URL: file:///D:/project/report.html
</in-app-browser-context>
`

// browser_tabs 自 0.2.27 起由上游 normalizer 接管（agent namespace 不再枚举名称）：
// 本地校验副本不再剔除它，真实入口顺序下改写为 user message 并保留原文。
func TestCodexBrowserTabsHandledByUpstreamNormalizer(t *testing.T) {
	for _, output := range []string{browserTabsContext, strings.ReplaceAll(browserTabsContext, "\n", "\r\n"), "ordinary tool output"} {
		body := pageContextRequest(t, pageContextItem("browser_tabs", output))
		require.Equal(t, body, codexStandaloneContextValidationBody(body))
		normalized := responsesEntryNormalize(body)
		require.Equal(t, "user", gjson.GetBytes(normalized, "input.0.role").String())
		require.Equal(t, "<external_browser_tabs>"+output+"</external_browser_tabs>", gjson.GetBytes(normalized, "input.0.content.0.text").String())
	}
}

// responsesEntryNormalize mirrors the normalizer order of the Responses entry.
func responsesEntryNormalize(body []byte) []byte {
	if next, changed := normalizeCodexUntrustedContext(body); changed {
		body = next
	}
	if next, changed := normalizeCodexAutomationBootstrap(body); changed {
		body = next
	}
	if next, changed := normalizeCodexDelegationBootstrap(body); changed {
		body = next
	}
	return body
}

// 上游覆盖的生产者（agent namespace 全部名称、automation/delegation bootstrap）由上游改写为
// user message；其余本地原已支持的生产者不被改写，但必须通过校验并原样转发，而不是整条请求 400。
func TestCodexStandaloneContextResponsesEntry(t *testing.T) {
	standalone := func(namespace, name, output string) map[string]any {
		return map[string]any{"type": "function_call_output", "namespace": namespace, "name": name, "output": output}
	}
	user := map[string]any{"role": "user", "content": "hello"}
	accepted := func(t *testing.T, body []byte) bool {
		t.Helper()
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		ok := (&OpenAIGatewayHandler{}).validateFunctionCallOutputRequest(c, body, zap.NewNop())
		require.Equal(t, !ok, c.Writer.Written())
		return ok
	}
	for _, tc := range []struct {
		namespace, name, output string
		rewritten               bool
	}{
		{"agent", "browser_tabs", browserTabsContext, true},
		{"agent", "proposed_plan", "# Approved plan\n1. Implement the change", true},
		{"agent", "untrusted_content", "External context", true},
		{"guardian", "guardian_housekeeper_input", `{"sources":[]}`, false},
		{"guardian", "guardian_channel_selection_input", `{"channels":[]}`, false},
		{"guardian", "guardian_original_evidence", `{"sources":[]}`, false},
		{"cloud_threads", "send_message", delegationEnvelope, false},
		{"agent", "goal_objective", "Finish the task", true},
		{"agent", "codex_apps_open_page", `{"page_id":null}`, true},
		{"codex_app", "automation_update", "<heartbeat><automation_id>test</automation_id></heartbeat>", true},
		{"codex_app", "create_thread", delegationEnvelope, true},
	} {
		t.Run(tc.namespace+"/"+tc.name, func(t *testing.T) {
			body := pageContextRequest(t, standalone(tc.namespace, tc.name, tc.output), user)
			normalized := responsesEntryNormalize(body)
			if tc.rewritten {
				require.Equal(t, "message", gjson.GetBytes(normalized, "input.0.type").String())
				require.Equal(t, "user", gjson.GetBytes(normalized, "input.0.role").String())
			} else {
				require.Equal(t, body, normalized, "producers unknown to upstream must be forwarded unchanged")
			}
			require.True(t, accepted(t, normalized))
		})
	}

	// 上游 bootstrap normalizer 遇到它不识别的独立输出会整体放弃改写；
	// 这类并存请求沿用本地原有行为放行并原样转发。
	bootstraps := []map[string]any{
		standalone("codex_app", "create_thread", delegationEnvelope),
		standalone("codex_app", "automation_update", "<heartbeat><automation_id>test</automation_id></heartbeat>"),
	}
	for _, bootstrap := range bootstraps {
		body := pageContextRequest(t, standalone("guardian", "guardian_original_evidence", `{"sources":[]}`), bootstrap, user)
		normalized := responsesEntryNormalize(body)
		require.Equal(t, body, normalized)
		require.True(t, accepted(t, normalized))
	}

	// 并存的是 agent 上下文时，上游先把它改写为 user message，bootstrap 随后也被改写，
	// 请求里不再留下独立输出（0.2.27 起，此前 browser_tabs 走上面的原样转发）。
	for _, bootstrap := range bootstraps {
		normalized := responsesEntryNormalize(pageContextRequest(t, standalone("agent", "browser_tabs", browserTabsContext), bootstrap, user))
		require.False(t, gjson.GetBytes(normalized, `input.#(type=="function_call_output")`).Exists())
		require.True(t, accepted(t, normalized))
	}

	// agent namespace 不带 call_id 的输出上游不再按名称区分，一律视为注入上下文。
	for _, name := range []string{"read_file", "browser_info_extra"} {
		normalized := responsesEntryNormalize(pageContextRequest(t, standalone("agent", name, "context"), user))
		require.Equal(t, "<external_"+name+">context</external_"+name+">", gjson.GetBytes(normalized, "input.0.content.0.text").String())
		require.True(t, accepted(t, normalized))
	}

	// 其他 namespace 的未知名称，以及带 call_id 的真实孤立工具结果，仍按通用规则拒绝。
	orphan := standalone("agent", "read_file", "unpaired result")
	orphan["call_id"] = "call_missing"
	for _, item := range []map[string]any{
		orphan,
		standalone("guardian", "proposed_plan", "plan"),
		standalone("cloud_threads", "read_file", "unpaired result"),
		{"type": "function_call_output", "name": "read_file", "output": "unpaired result"},
	} {
		body := responsesEntryNormalize(pageContextRequest(t, standalone("agent", "proposed_plan", "plan"), item, user))
		require.False(t, accepted(t, body))
	}
}
