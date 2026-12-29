//go:build unit

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// The pool writes JSON while passthrough writes frames. Capture both with the
// same staged upstream so every response is released only after its request.
type astraWSPoolConn struct{ *stagedPassthroughConn }

func (c *astraWSPoolConn) WriteJSON(ctx context.Context, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.WriteFrame(ctx, coderws.MessageText, data)
}

type astraWSTurn struct{ body, model, requested, sent string }

func TestAstraWSTurnEffort(t *testing.T) {
	const astra = "gpt-6.3-astra"
	runAstraWSTurns(t, []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"high"},"input":"first"}`, astra, "high", "medium"},
		{`{"type":"response.create","input":"omitted"}`, astra, "", "medium"},
		{`{"type":"response.create","reasoning":{"effort":"max"},"input":[{"type":"configuration_update","reasoning":{"effort":"low"}}]}`, astra, "low", "low"},
		{`{"type":"response.create","previous_response_id":"resp_2","input":[{"role":"user","content":"continue"}]}`, astra, "", "medium"},
		{`{"type":"response.create","reasoning":{"experimental":{"persistent":{}}},"input":"persistent"}`, astra, "persistent", "medium"},
		{`{"type":"response.create","reasoning":{"effort":"low"},"input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}}]}`, astra, "disabled", "medium"},
		{`{"type":"response.create","store":false,"input":[{"type":"reasoning","id":"rs_1"},{"type":"configuration_update","reasoning":{"effort":"max"}},{"type":"message","role":"user","content":"keep"}]}`, astra, "max", "medium"},
		{`{"type":"response.create","model":"public","reasoning":{"effort":"high"},"input":"alias"}`, astra, "high", "high"},
		{`{"type":"response.create","model":"gpt-6.3-astra-2026-12-11","reasoning":{"effort":"high"},"input":"snapshot"}`, "gpt-6.3-astra-2026-12-11", "high", "high"},
		{`{"type":"response.create","model":"gpt-6.2-astra","reasoning":{"effort":"max"},"input":[{"type":"configuration_update","reasoning":{"effort":"max"}}]}`, "gpt-6.2-astra", "max", "max"},
		{`{"type":"response.create","model":"gpt-6.3-astra","previous_response_id":"resp_9","input":[{"role":"user","content":"switch"}]}`, astra, "", "medium"},
		{`{"type":"response.create","input":[{"type":"configuration_update","reasoning":{"effort":"l-ow"}}]}`, astra, "low", "low"},
		{`{"type":"response.create","input":[{"type":"configuration_update","reasoning":{"effort":"x-high"}}]}`, astra, "xhigh", "medium"},
	})
}

func TestAstraWSModelEffortAndInheritance(t *testing.T) {
	const astra = "gpt-6.3-astra"
	runAstraWSTurns(t, []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra-low","input":"first"}`, astra, "low", "low"},
		{`{"type":"response.create","input":"inherited"}`, astra, "low", "low"},
		{`{"type":"response.create","reasoning":{"effort":"high"},"input":"override"}`, astra, "high", "medium"},
		{`{"type":"response.create","model":"gpt-6.3-astra","input":"clear suffix"}`, astra, "", "medium"},
		{`{"type":"response.create","model":"gpt-6.3-astra-max","input":"max"}`, astra, "max", "medium"},
		{`{"type":"response.create","model":"gpt-6.3-astra-none","input":"none"}`, astra, "none", "medium"},
		{`{"type":"response.create","model":"gpt-6.3-astra-minimal","input":"minimal"}`, astra, "minimal", "medium"},
		{`{"type":"response.create","model":"openai/gpt-6.3-astra","reasoning":{"effort":"max"}}`, "openai/gpt-6.3-astra", "max", "medium"},
		{`{"type":"response.create","model":"GPT_6.3_ASTRA","reasoning":{"effort":"max"}}`, "GPT_6.3_ASTRA", "max", "medium"},
		{`{"type":"response.create","model":"openai/gpt-6.3-astra-max","reasoning":{"effort":"low"}}`, astra, "low", "low"},
		{`{"type":"response.create","model":"gpt-6.3-astra-high","reasoning":{"effort":"high"}}`, "gpt-6.2-astra", "high", "high"},
	})
}

func runAstraWSTurns(t *testing.T, turns []astraWSTurn) {
	t.Helper()
	runAstraWSSession(t, turns, nil, nil)
}

func TestAstraWSSwitchBetweenTurns(t *testing.T) {
	const model = "gpt-6.3-astra"
	turns := []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra-low","input":[{"type":"configuration_update","reasoning":{"effort":"low"}}]}`, model, "low", "low"},
		{`{"type":"response.create","previous_response_id":"resp_0","reasoning":{"effort":"high"},"input":[{"role":"user","content":"continued"}]}`, model + "-low", "high", "high"},
		{`{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"max"}}`, model, "max", "high"},
		{`{"type":"response.create","model":"gpt-6.3-astra-max","input":"enabled again"}`, model, "max", "medium"},
	}
	runAstraWSSession(t, turns, func(t *testing.T, hooks *OpenAIWSIngressHooks) {
		marker := filepath.Join(t.TempDir(), "astra.disabled")
		t.Setenv(astraDisableFileEnv, marker)
		hooks.ReasoningEffortMappings = []ReasoningEffortMapping{
			{From: "high", To: "deny", Model: model + "-low", MatchType: "exact"},
			{From: "max", To: "high"},
		}
		// Flip after the current turn starts. No mapped model is returned, so
		// the next frame must inherit the original session suffix by itself.
		hooks.MapRequestModel = func(turn int, _ string) (string, error) {
			switch turn {
			case 1:
				return "", os.WriteFile(marker, nil, 0600)
			case 3:
				return "", os.Remove(marker)
			}
			return "", nil
		}
	}, map[int]string{1: "low"}) // disabled replay preserves the preceding update
}

func TestAstraWSRetryKeepsTurnDecision(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "astra.disabled")
	t.Setenv(astraDisableFileEnv, marker)
	c, svc := &gin.Context{}, &OpenAIGatewayService{}
	require.Equal(t, "medium", svc.beginAstraWSTurn(t.Context(), c, nil, astraEffortModel, nil, true))
	require.NoError(t, os.WriteFile(marker, nil, 0600))
	require.Equal(t, "medium", svc.beginAstraWSTurn(t.Context(), c, nil, astraEffortModel, nil, true))
	require.Empty(t, svc.beginAstraWSTurn(t.Context(), c, nil, astraEffortModel, nil, false))
	require.NoError(t, os.Remove(marker))
	require.Empty(t, svc.beginAstraWSTurn(t.Context(), c, nil, astraEffortModel, nil, true))
	require.Equal(t, "medium", svc.beginAstraWSTurn(t.Context(), c, nil, astraEffortModel, nil, false))
}

func runAstraWSSession(t *testing.T, turns []astraWSTurn, configure func(*testing.T, *OpenAIWSIngressHooks), replayEfforts map[int]string, settings ...*SettingService) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	for _, mode := range []string{OpenAIWSIngressModeCtxPool, OpenAIWSIngressModePassthrough, OpenAIWSIngressModeHTTPBridge} {
		t.Run(mode, func(t *testing.T) {
			cfg := newOpenAIWSExecutionScopeTestConfig()
			cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
			account := passthroughLifecycleAccount()
			account.Extra["openai_apikey_responses_websockets_v2_mode"] = mode
			upstream := newStagedPassthroughConn()
			svc := newPassthroughLifecycleService(cfg, upstream)
			if len(settings) != 0 {
				svc.settingService = settings[0]
			}
			svc.openaiWSPool = newOpenAIWSConnPool(cfg)
			defer svc.openaiWSPool.Close()
			svc.openaiWSPool.setClientDialerForTest(&stagedPassthroughDialer{conn: &astraWSPoolConn{upstream}})
			bridge := &httpUpstreamRecorder{}
			for i, turn := range turns {
				bridge.responses = append(bridge.responses, openAICompatSSECompletedResponse(fmt.Sprintf("resp_%d", i), turn.model))
			}
			svc.httpUpstream = bridge

			results := make(chan *OpenAIForwardResult, len(turns))
			hooks := &OpenAIWSIngressHooks{
				InitialRequestModel: gjson.Get(turns[0].body, "model").String(),
				MapRequestModel: func(_ int, model string) (string, error) {
					switch model {
					case "public":
						return "gpt-6.3-astra", nil
					case "gpt-6.3-astra-high":
						return "gpt-6.2-astra", nil
					}
					return model, nil
				},
				AfterTurn: func(_ int, result *OpenAIForwardResult, _ error) { results <- result },
			}
			if configure != nil {
				configure(t, hooks)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			server, serverErr := startPassthroughHookRecordingServer(t, ctx, svc, account, hooks)
			defer server.Close()
			client := dialPassthroughLifecycleClientWithPayload(t, server, turns[0].body)
			defer client.CloseNow()
			for i, turn := range turns {
				if i != 0 {
					writeOpenAIWSExecutionScopeRequest(t, client, turn.body)
				}
				var sent []byte
				if mode != OpenAIWSIngressModeHTTPBridge {
					sent = requirePassthroughUpstreamWrite(t, upstream, 3*time.Second)
					upstream.Send(fmt.Sprintf(`{"type":"response.completed","response":{"id":"resp_%d","model":%q,"usage":{"input_tokens":1,"output_tokens":1}}}`, i, turn.model))
				}
				event, err := readPassthroughLifecycleFrame(t, client, 3*time.Second)
				require.NoError(t, err)
				require.Equal(t, "response.completed", gjson.GetBytes(event, "type").String())
				select {
				case result := <-results:
					require.NotNil(t, result)
					require.Equal(t, turn.requested, optionalStringValue(result.RequestedReasoningEffort), "turn %d", i)
					wantUsage := turn.sent
					if mode == OpenAIWSIngressModeHTTPBridge {
						// Usage follows the active replayed update, even when the top-level effort differs.
						wantUsage = firstNonEmpty(replayEfforts[i], turn.sent)
					}
					require.Equal(t, wantUsage, optionalStringValue(result.ReasoningEffort), "turn %d", i)
				case err := <-serverErr:
					t.Fatalf("turn %d proxy closed: %v", i, err)
				case <-time.After(3 * time.Second):
					t.Fatalf("turn %d usage missing", i)
				}
				if mode == OpenAIWSIngressModeHTTPBridge {
					require.Len(t, bridge.bodies, i+1)
					sent = bridge.bodies[i]
					if gjson.Get(turn.body, "previous_response_id").Exists() {
						_, latestEffort := latestResponsesInputEffort(sent, nil)
						require.Equal(t, firstNonEmpty(replayEfforts[i], turn.sent), latestEffort, "replayed update on turn %d", i)
					}
				}
				require.Equal(t, turn.model, gjson.GetBytes(sent, "model").String())
				require.Equal(t, turn.sent, gjson.GetBytes(sent, "reasoning.effort").String(), "turn %d", i)
				require.False(t, gjson.GetBytes(sent, "reasoning.experimental.persistent").Exists())
				if gjson.Get(turn.body, "input.0.type").String() == "configuration_update" {
					require.Equal(t, turn.sent, gjson.GetBytes(sent, "input.0.reasoning.effort").String())
				}
				if gjson.Get(turn.body, "input.0.type").String() == "reasoning" {
					// store=false removes the replay item before rewriting the active update.
					require.Equal(t, "configuration_update", gjson.GetBytes(sent, "input.0.type").String())
					require.Equal(t, "medium", gjson.GetBytes(sent, "input.0.reasoning.effort").String())
					require.JSONEq(t, `{"type":"message","role":"user","content":"keep"}`, gjson.GetBytes(sent, "input.1").Raw)
				}
			}
		})
	}
}

func TestAstraWSMissingEffortHonorsStricterGroupLimit(t *testing.T) {
	for _, tc := range []struct {
		name, suffix, effort, max, action, want string
	}{
		{"no_hooks", "-max", "", "", "", "medium"},
		{"downgrade", "", "", "low", "downgrade", "low"},
		{"deny_missing", "", "", "low", "deny", "low"},
		{"deny_high", "", "high", "low", "deny", ""},
		{"deny_suffix", "-max", "", "low", "deny", ""},
		{"base_rule_denies_suffix", "-max", "", "", "", ""},
		{"explicit_low_beats_suffix", "-max", "low", "low", "deny", "low"},
		{"unsupported_limit", "", "", "minimal", "downgrade", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := newStagedPassthroughConn()
			svc := newPassthroughLifecycleService(passthroughLifecycleConfig(), upstream)
			var hooks *OpenAIWSIngressHooks
			if tc.name == "base_rule_denies_suffix" {
				hooks = &OpenAIWSIngressHooks{ReasoningEffortMappings: []ReasoningEffortMapping{{Model: "gpt-6.3-astra", MatchType: "exact", From: "max", To: "deny"}}}
			} else if tc.max != "" {
				hooks = &OpenAIWSIngressHooks{MaxReasoningEffort: tc.max, MaxReasoningEffortOverLimit: tc.action}
			}
			server, serverErr := startPassthroughHookRecordingServer(t, t.Context(), svc, passthroughLifecycleAccount(), hooks)
			defer server.Close()
			body := fmt.Sprintf(`{"type":"response.create","model":"gpt-6.3-astra%s","input":"test"}`, tc.suffix)
			if tc.effort != "" {
				body = fmt.Sprintf(`{"type":"response.create","model":"gpt-6.3-astra%s","reasoning":{"effort":%q}}`, tc.suffix, tc.effort)
			}
			client := dialPassthroughLifecycleClientWithPayload(t, server, body)
			defer client.CloseNow()
			select {
			case err := <-serverErr:
				require.Empty(t, tc.want)
				require.True(t, IsReasoningEffortPolicyDenied(err), "%v", err)
				require.Empty(t, upstream.writes)
			case sent := <-upstream.writes:
				require.NotEmpty(t, tc.want)
				require.Equal(t, tc.want, gjson.GetBytes(sent, "reasoning.effort").String())
				upstream.Send(`{"type":"response.completed","response":{"id":"resp_low","usage":{"input_tokens":1,"output_tokens":1}}}`)
				_, err := readPassthroughLifecycleFrame(t, client, 3*time.Second)
				require.NoError(t, err)
			case <-time.After(3 * time.Second):
				t.Fatal("no policy decision for the first frame")
			}
		})
	}
}

func TestAstraWSPassthroughSessionSwitchAndScopedDeny(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	upstream := newStagedPassthroughConn()
	svc := newPassthroughLifecycleService(passthroughLifecycleConfig(), upstream)
	hooks := &OpenAIWSIngressHooks{
		ReasoningEffortMappings: []ReasoningEffortMapping{{Model: "gpt-6.3-astra", MatchType: "exact", From: "max", To: "deny"}},
	}
	server, serverErr := startPassthroughHookRecordingServer(t, ctx, svc, passthroughLifecycleAccount(), hooks)
	defer server.Close()
	client := dialPassthroughLifecycleClientWithPayload(t, server, `{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"low"}}`)
	defer client.CloseNow()
	for i, turn := range []struct{ model, requested, wireModel, sent string }{
		{"gpt-6.3-astra", "low", "gpt-6.3-astra", "low"},
		{"gpt-6.2-astra", "max", "gpt-6.2-astra", "max"},
		{"openai/gpt-6.3-astra-low", "", "gpt-6.3-astra", "low"},
		{"gpt-6.3-astra", "high", "gpt-6.3-astra", "medium"},
	} {
		if i > 0 {
			writeOpenAIWSExecutionScopeRequest(t, client, fmt.Sprintf(`{"type":"session.update","session":{"model":%q}}`, turn.model))
			update := requirePassthroughUpstreamWrite(t, upstream, 3*time.Second)
			require.False(t, gjson.GetBytes(update, "reasoning").Exists())
			if turn.requested == "" {
				writeOpenAIWSExecutionScopeRequest(t, client, `{"type":"response.create","input":"inherited"}`)
			} else {
				writeOpenAIWSExecutionScopeRequest(t, client, fmt.Sprintf(`{"type":"response.create","reasoning":{"effort":%q}}`, turn.requested))
			}
		}
		sent := requirePassthroughUpstreamWrite(t, upstream, 3*time.Second)
		require.Equal(t, turn.wireModel, gjson.GetBytes(sent, "model").String())
		require.Equal(t, turn.sent, gjson.GetBytes(sent, "reasoning.effort").String())
		upstream.Send(fmt.Sprintf(`{"type":"response.completed","response":{"id":"resp_%d","usage":{"input_tokens":1,"output_tokens":1}}}`, i))
		_, err := readPassthroughLifecycleFrame(t, client, 3*time.Second)
		require.NoError(t, err)
	}
	writeOpenAIWSExecutionScopeRequest(t, client, `{"type":"response.create","reasoning":{"effort":"max"}}`)
	// Read the policy close so the peer can complete the WebSocket close handshake.
	_, closeErr := readPassthroughLifecycleFrame(t, client, 3*time.Second)
	require.Equal(t, coderws.StatusPolicyViolation, coderws.CloseStatus(closeErr))
	select {
	case err := <-serverErr:
		require.True(t, IsReasoningEffortPolicyDenied(err), "%v", err)
	case <-time.After(3 * time.Second):
		t.Fatal("expected a group policy denial")
	}
	require.Empty(t, upstream.writes)
}
