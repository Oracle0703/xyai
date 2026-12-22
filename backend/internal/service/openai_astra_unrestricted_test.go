//go:build unit

package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

var astraOptOutRule = ReasoningEffortMapping{From: "max", To: "max", MatchType: "exact", Model: astraEffortModel}

func astraTestGroup(id int64, max string, rules ...ReasoningEffortMapping) *Group {
	return &Group{
		ID: id, Hydrated: true, Status: StatusActive, Platform: PlatformOpenAI, SubscriptionType: SubscriptionTypeStandard,
		MaxReasoningEffort: max, ReasoningEffortMappings: rules,
	}
}

func TestAstraGroupLevelRule(t *testing.T) {
	rule := func(from, to, match, model string) ReasoningEffortMapping {
		return ReasoningEffortMapping{From: from, To: to, MatchType: match, Model: model}
	}
	for _, tc := range []struct {
		name  string
		rules []ReasoningEffortMapping
		want  string
	}{
		{"unrestricted", []ReasoningEffortMapping{astraOptOutRule}, "max"},
		{"pinned", []ReasoningEffortMapping{rule("max", "xhigh", "exact", astraEffortModel)}, "xhigh"},
		{"pinned low", []ReasoningEffortMapping{rule("max", "low", "exact", astraEffortModel)}, "low"},
		{"spacing and case", []ReasoningEffortMapping{rule(" MAX ", "X-High", "prefix", " GPT-6.3-Astra ")}, "xhigh"},
		{"exact wins", []ReasoningEffortMapping{rule("max", "max", "prefix", astraEffortModel), rule("max", "high", "exact", astraEffortModel)}, "high"},
		{"all models", []ReasoningEffortMapping{rule("max", "max", "", "")}, ""},
		{"broader prefix", []ReasoningEffortMapping{rule("max", "max", "prefix", "gpt-6.3")}, ""},
		{"other model", []ReasoningEffortMapping{rule("max", "max", "exact", "gpt-6.2-astra")}, ""},
		{"other source", []ReasoningEffortMapping{rule("high", "high", "exact", astraEffortModel)}, ""},
		{"deny", []ReasoningEffortMapping{rule("max", "deny", "exact", astraEffortModel)}, ""},
		{"below lowest", []ReasoningEffortMapping{rule("max", "minimal", "exact", astraEffortModel)}, ""},
	} {
		require.Equal(t, tc.want, astraGroupLevel(append([]ReasoningEffortMapping{{From: "low", To: "low"}}, tc.rules...)), tc.name)
		require.Equal(t, tc.want == "max", astraUnrestricted(tc.rules), tc.name)
	}
	// The admin API must be able to store the rule unchanged.
	for _, platform := range []string{PlatformOpenAI, PlatformComposite, PlatformAnthropic} {
		saved, err := NormalizeReasoningEffortMappings(platform, []ReasoningEffortMapping{astraOptOutRule})
		require.NoError(t, err)
		require.True(t, astraUnrestricted(saved))
	}
}

// An unrestricted group must be indistinguishable from the switched-off rule,
// while a sibling group on the same instance stays limited.
func TestAstraUnrestrictedGroupHTTP(t *testing.T) {
	const (
		responses = "/v1/responses"
		chat      = "/v1/chat/completions"
		messages  = "/v1/messages"
		prompt    = `"messages":[{"role":"user","content":"hi"}]`
	)
	marker := filepath.Join(t.TempDir(), "off")
	t.Setenv(astraDisableFileEnv, marker)
	type outcome struct{ model, effort, wire, usage, requested, err string }
	send := func(t *testing.T, group *Group, in string, viaChat, passthrough bool, model, fields string) outcome {
		t.Helper()
		account := rawChatCompletionsTestAccount()
		account.Extra = map[string]any{"openai_responses_supported": !viaChat, "openai_passthrough": passthrough}
		body := []byte(fmt.Sprintf(`{"model":%q,%s}`, model, fields))
		upstream := &httpUpstreamRecorder{}
		switch {
		case viaChat:
			upstream.resp = grokAuditHTTPResponse("application/json", grokAuditChatJSON(astraEffortModel))
		case in == responses:
			upstream.resp = grokAuditHTTPResponse("application/json", grokAuditResponsesJSON(astraEffortModel))
		default:
			upstream.resp = grokAuditHTTPResponse("text/event-stream", grokAuditResponsesSSE("", astraEffortModel))
		}
		svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
		c := adaptiveProtocolTestContext(in, body)
		ctx := context.WithValue(t.Context(), ctxkey.Group, group)
		var result *OpenAIForwardResult
		var err error
		switch in {
		case responses:
			result, err = svc.Forward(WithAstraOriginalEffort(ctx, model, body, APIProtocolResponses), c, account, body)
		case chat:
			result, err = svc.ForwardAsChatCompletions(WithAstraOriginalEffort(ctx, model, body, APIProtocolChatCompletions), c, account, body, "", "")
		case messages:
			ctx = WithAstraOriginalEffort(ctx, model, body, APIProtocolAnthropic)
			ctx = WithOpenAIReasoningEffortPolicyForMessages(ctx, body, group.MaxReasoningEffort, group.ReasoningEffortMappings, "")
			result, err = svc.ForwardAsAnthropic(ctx, c, account, body, "", "")
		}
		sent := gjson.ParseBytes(upstream.lastBody)
		got := outcome{
			model: sent.Get("model").Str, effort: firstNonEmpty(sent.Get("reasoning.effort").Str, sent.Get("reasoning_effort").Str),
			wire: sent.Get("reasoning").Raw + sent.Get("input").Raw,
		}
		if err != nil {
			got.err = err.Error()
		}
		if result != nil {
			got.usage, got.requested = optionalStringValue(result.ReasoningEffort), optionalStringValue(result.RequestedReasoningEffort)
		}
		return got
	}

	open, limited := astraTestGroup(1, "", astraOptOutRule), astraTestGroup(2, "")
	for _, tc := range []struct {
		name, in             string
		viaChat, passthrough bool
		model, fields        string
		open, limited        string
	}{
		{"responses max", responses, false, false, astraEffortModel, `"input":"hi","reasoning":{"effort":"max"}`, "max", "medium"},
		{"responses high", responses, false, false, astraEffortModel, `"input":"hi","reasoning":{"effort":"high"}`, "high", "medium"},
		{"responses low", responses, false, false, astraEffortModel, `"input":"hi","reasoning":{"effort":"low"}`, "low", "low"},
		{"responses missing", responses, false, false, astraEffortModel, `"input":"hi"`, "", "medium"},
		{"responses update", responses, false, false, astraEffortModel, `"input":[{"type":"configuration_update","reasoning":{"effort":"xhigh"}}],"reasoning":{"effort":"xhigh"}`, "xhigh", "medium"},
		{"responses suffix", responses, false, false, astraEffortModel + "-max", `"input":"hi"`, "", "medium"},
		{"responses spelling", responses, false, false, "openai/gpt_6.3_astra", `"input":"hi","reasoning":{"effort":"max"}`, "max", "medium"},
		{"passthrough xhigh", responses, false, true, astraEffortModel, `"input":"hi","reasoning":{"effort":"xhigh"}`, "xhigh", "medium"},
		{"responses to chat", responses, true, false, astraEffortModel, `"input":"hi","reasoning":{"effort":"high"}`, "high", "medium"},
		{"chat max", chat, true, false, astraEffortModel, prompt + `,"reasoning_effort":"max"`, "max", "medium"},
		{"chat to responses", chat, false, false, astraEffortModel, prompt + `,"reasoning_effort":"xhigh"`, "xhigh", "medium"},
		{"messages max", messages, false, false, astraEffortModel, prompt + `,"max_tokens":64,"output_config":{"effort":"max"}`, "max", "medium"},
		{"messages to chat", messages, true, false, astraEffortModel, prompt + `,"max_tokens":64,"output_config":{"effort":"high"}`, "high", "medium"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := send(t, open, tc.in, tc.viaChat, tc.passthrough, tc.model, tc.fields)
			require.Empty(t, got.err)
			require.Equal(t, tc.open, got.effort)
			require.NoError(t, os.WriteFile(marker, nil, 0600))
			off := send(t, limited, tc.in, tc.viaChat, tc.passthrough, tc.model, tc.fields)
			require.NoError(t, os.Remove(marker))
			require.Equal(t, off, got)
			got = send(t, limited, tc.in, tc.viaChat, tc.passthrough, tc.model, tc.fields)
			require.Empty(t, got.err)
			require.Equal(t, tc.limited, got.effort)
			require.Equal(t, tc.limited, got.usage)
		})
	}

	// The group's own ceiling still wins over the opt-out.
	capped := send(t, astraTestGroup(3, "high", astraOptOutRule), messages, false, false, astraEffortModel, prompt+`,"max_tokens":64,"output_config":{"effort":"max"}`)
	require.Equal(t, "high", capped.effort)
}

// A failover may move the same request to another group. Neither the opt-out
// nor the stored Messages policy may follow it there.
func TestAstraUnrestrictedDoesNotFollowGroupSwitch(t *testing.T) {
	t.Setenv(astraDisableFileEnv, filepath.Join(t.TempDir(), "absent"))
	svc := &OpenAIGatewayService{}
	for _, fields := range []string{"", `,"output_config":{"effort":"max"}`} {
		body := astraMessagesBody(fields)
		base := WithAstraOriginalEffort(t.Context(), astraEffortModel, body, APIProtocolAnthropic)
		open := WithOpenAIReasoningEffortPolicyForMessages(base, body, "", []ReasoningEffortMapping{astraOptOutRule}, "")
		require.Empty(t, astraHTTPClientModel(svc.beginAstraHTTPAttempt(open, body), body))
		require.Equal(t, astraEffortModel, astraHTTPClientModel(open, body))
		limited := WithOpenAIReasoningEffortPolicyForMessages(open, body, "", nil, "")
		require.Equal(t, astraEffortModel, astraHTTPClientModel(svc.beginAstraHTTPAttempt(limited, body), body))
	}
	c := &gin.Context{}
	hooks := &OpenAIWSIngressHooks{ReasoningEffortMappings: []ReasoningEffortMapping{astraOptOutRule}}
	require.False(t, beginAstraWSTurn(c, hooks, astraEffortModel, true))
	require.True(t, beginAstraWSTurn(c, &OpenAIWSIngressHooks{}, astraEffortModel, true))
	require.False(t, beginAstraWSTurn(c, hooks, astraEffortModel, true))
}

func TestAstraUnrestrictedGroupWS(t *testing.T) {
	const model = astraEffortModel
	runAstraWSSession(t, []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"max"},"input":"first"}`, model, "max", "max"},
		{`{"type":"response.create","reasoning":{"effort":"xhigh"},"input":"inherited"}`, model, "xhigh", "xhigh"},
		{`{"type":"response.create","reasoning":{"effort":"low"},"input":"low"}`, model, "low", "low"},
		{`{"type":"response.create","model":"gpt-6.2-astra","reasoning":{"effort":"max"},"input":"other model"}`, "gpt-6.2-astra", "max", "max"},
	}, func(t *testing.T, hooks *OpenAIWSIngressHooks) {
		t.Setenv(astraDisableFileEnv, filepath.Join(t.TempDir(), "absent"))
		hooks.ReasoningEffortMappings = []ReasoningEffortMapping{astraOptOutRule}
	}, nil)
}
