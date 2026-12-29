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
		require.Equal(t, tc.want == "max", astraUnrestricted(tc.rules, ""), tc.name)
		require.Equal(t, tc.want == "max", astraUnrestricted(tc.rules, "max"), tc.name)
		// Off opens every group that has no level of its own.
		require.Equal(t, tc.want == "max" || tc.want == "", astraUnrestricted(tc.rules, OpenAIAstraReasoningEffortOff), tc.name)
	}
	// The admin API must be able to store the rule unchanged.
	for _, platform := range []string{PlatformOpenAI, PlatformComposite, PlatformAnthropic} {
		saved, err := NormalizeReasoningEffortMappings(platform, []ReasoningEffortMapping{astraOptOutRule})
		require.NoError(t, err)
		require.True(t, astraUnrestricted(saved, ""))
	}
}

// An unrestricted group, and every ordinary group while the global level is off,
// must be indistinguishable from the switched-off rule,
// while a sibling group on the same instance stays limited. The one exception is
// a level chosen only by model suffix: it is sent as an explicit effort, because
// usage and billing already count it.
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
	settings := astraLevelSettings("medium")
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
		svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream, settingService: settings}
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
		suffix               bool
	}{
		{"responses max", responses, false, false, astraEffortModel, `"input":"hi","reasoning":{"effort":"max"}`, "max", "medium", false},
		{"responses high", responses, false, false, astraEffortModel, `"input":"hi","reasoning":{"effort":"high"}`, "high", "medium", false},
		{"responses low", responses, false, false, astraEffortModel, `"input":"hi","reasoning":{"effort":"low"}`, "low", "low", false},
		{"responses missing", responses, false, false, astraEffortModel, `"input":"hi"`, "", "medium", false},
		{"responses update", responses, false, false, astraEffortModel, `"input":[{"type":"configuration_update","reasoning":{"effort":"xhigh"}}],"reasoning":{"effort":"xhigh"}`, "xhigh", "medium", false},
		{"responses spelling", responses, false, false, "openai/gpt_6.3_astra", `"input":"hi","reasoning":{"effort":"max"}`, "max", "medium", false},
		{"passthrough xhigh", responses, false, true, astraEffortModel, `"input":"hi","reasoning":{"effort":"xhigh"}`, "xhigh", "medium", false},
		{"responses to chat", responses, true, false, astraEffortModel, `"input":"hi","reasoning":{"effort":"high"}`, "high", "medium", false},
		{"chat max", chat, true, false, astraEffortModel, prompt + `,"reasoning_effort":"max"`, "max", "medium", false},
		{"chat to responses", chat, false, false, astraEffortModel, prompt + `,"reasoning_effort":"xhigh"`, "xhigh", "medium", false},
		{"messages max", messages, false, false, astraEffortModel, prompt + `,"max_tokens":64,"output_config":{"effort":"max"}`, "max", "medium", false},
		{"messages to chat", messages, true, false, astraEffortModel, prompt + `,"max_tokens":64,"output_config":{"effort":"high"}`, "high", "medium", false},
		{"suffix", responses, false, false, astraEffortModel + "-max", `"input":"hi"`, "max", "medium", true},
		{"suffix high", responses, false, false, "openai/gpt_6.3_astra-high", `"input":"hi"`, "high", "medium", true},
		{"suffix low", responses, false, false, astraEffortModel + "-low", `"input":"hi"`, "low", "low", true},
		{"suffix passthrough", responses, false, true, astraEffortModel + "-max", `"input":"hi"`, "max", "medium", true},
		{"suffix responses to chat", responses, true, false, astraEffortModel + "-max", `"input":"hi"`, "max", "medium", true},
		{"suffix chat", chat, true, false, astraEffortModel + "-xhigh", prompt, "xhigh", "medium", true},
		{"suffix chat to responses", chat, false, false, astraEffortModel + "-max", prompt, "max", "medium", true},
		{"suffix messages", messages, false, false, astraEffortModel + "-max", prompt + `,"max_tokens":64`, "max", "medium", true},
		{"suffix messages to chat", messages, true, false, astraEffortModel + "-max", prompt + `,"max_tokens":64`, "max", "medium", true},
		{"field beats suffix", responses, false, false, astraEffortModel + "-max", `"input":"hi","reasoning":{"effort":"low"}`, "low", "low", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := send(t, open, tc.in, tc.viaChat, tc.passthrough, tc.model, tc.fields)
			require.Empty(t, got.err)
			require.Equal(t, tc.open, got.effort)
			if tc.suffix {
				require.Equal(t, astraEffortModel, got.model)
				require.Equal(t, tc.open, got.usage)
				require.Equal(t, tc.open, got.requested)
			} else {
				require.NoError(t, os.WriteFile(marker, nil, 0600))
				off := send(t, limited, tc.in, tc.viaChat, tc.passthrough, tc.model, tc.fields)
				require.NoError(t, os.Remove(marker))
				require.Equal(t, off, got)
			}
			// The global off changes nothing else, and applies at runtime.
			settings.storeOpenAIAstraReasoningEffort(OpenAIAstraReasoningEffortOff)
			require.Equal(t, got, send(t, limited, tc.in, tc.viaChat, tc.passthrough, tc.model, tc.fields))
			settings.storeOpenAIAstraReasoningEffort("medium")
			got = send(t, limited, tc.in, tc.viaChat, tc.passthrough, tc.model, tc.fields)
			require.Empty(t, got.err)
			require.Equal(t, tc.limited, got.effort)
			require.Equal(t, tc.limited, got.usage)
		})
	}

	// The group's own ceiling still wins over the opt-out.
	capped := send(t, astraTestGroup(3, "high", astraOptOutRule), messages, false, false, astraEffortModel, prompt+`,"max_tokens":64,"output_config":{"effort":"max"}`)
	require.Equal(t, "high", capped.effort)
	capped = send(t, astraTestGroup(3, "high", astraOptOutRule), responses, false, false, astraEffortModel+"-max", `"input":"hi"`)
	require.Equal(t, "high", capped.effort)
	require.Equal(t, "high", capped.usage)
	require.Equal(t, "max", capped.requested)
	// So do the ceiling and a group's own level while the global level is off.
	settings.storeOpenAIAstraReasoningEffort(OpenAIAstraReasoningEffortOff)
	capped = send(t, astraTestGroup(3, "high"), messages, false, false, astraEffortModel, prompt+`,"max_tokens":64,"output_config":{"effort":"max"}`)
	require.Equal(t, "high", capped.effort)
	capped = send(t, astraTestGroup(3, "high"), responses, false, false, astraEffortModel+"-max", `"input":"hi"`)
	require.Equal(t, "high", capped.effort)
	pinned := astraTestGroup(4, "", ReasoningEffortMapping{From: "max", To: "medium", MatchType: "exact", Model: astraEffortModel})
	for _, fields := range []string{`"input":"hi"`, `"input":"hi","reasoning":{"effort":"xhigh"}`} {
		require.Equal(t, "medium", send(t, pinned, responses, false, false, astraEffortModel, fields).effort)
	}
	// Neither suffix names a level that Astra can run.
	for _, suffix := range []string{"-none", "-minimal"} {
		require.False(t, astraSuffixOnly(astraEffortModel+suffix, []byte(`{"input":"hi"}`)), suffix)
	}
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
	require.Empty(t, svc.beginAstraWSTurn(t.Context(), c, hooks, astraEffortModel, nil, true))
	require.Equal(t, "medium", svc.beginAstraWSTurn(t.Context(), c, &OpenAIWSIngressHooks{}, astraEffortModel, nil, true))
	require.Empty(t, svc.beginAstraWSTurn(t.Context(), c, hooks, astraEffortModel, nil, true))
}

func TestAstraUnrestrictedGroupWS(t *testing.T) {
	const model = astraEffortModel
	open := func(t *testing.T, hooks *OpenAIWSIngressHooks) {
		t.Setenv(astraDisableFileEnv, filepath.Join(t.TempDir(), "absent"))
		hooks.ReasoningEffortMappings = []ReasoningEffortMapping{astraOptOutRule}
	}
	enabled := func(t *testing.T, _ *OpenAIWSIngressHooks) {
		t.Setenv(astraDisableFileEnv, filepath.Join(t.TempDir(), "absent"))
	}
	off := astraLevelSettings(OpenAIAstraReasoningEffortOff)
	explicit := []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"max"},"input":"first"}`, model, "max", "max"},
		{`{"type":"response.create","reasoning":{"effort":"xhigh"},"input":"inherited"}`, model, "xhigh", "xhigh"},
		{`{"type":"response.create","reasoning":{"effort":"low"},"input":"low"}`, model, "low", "low"},
		{`{"type":"response.create","model":"gpt-6.3-astra","input":"no choice"}`, model, "", ""},
		{`{"type":"response.create","model":"gpt-6.2-astra","reasoning":{"effort":"max"},"input":"other model"}`, "gpt-6.2-astra", "max", "max"},
	}
	runAstraWSSession(t, explicit, open, nil)
	runAstraWSSession(t, explicit, enabled, nil, off)
	// A level chosen only by suffix is sent as an explicit effort.
	suffixes := []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra-max","input":"suffix"}`, model, "max", "max"},
		{`{"type":"response.create","input":"inherited suffix"}`, model, "max", "max"},
		{`{"type":"response.create","model":"gpt-6.3-astra-xhigh","input":"other suffix"}`, model, "xhigh", "xhigh"},
	}
	runAstraWSSession(t, suffixes, open, nil)
	runAstraWSSession(t, suffixes, enabled, nil, off)
	// While off, a group's ordinary mappings and ceiling apply again.
	runAstraWSSession(t, []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"max"},"input":"mapped"}`, model, "max", "high"},
		{`{"type":"response.create","model":"gpt-6.3-astra","input":"no choice"}`, model, "", ""},
	}, func(t *testing.T, hooks *OpenAIWSIngressHooks) {
		enabled(t, hooks)
		hooks.ReasoningEffortMappings = []ReasoningEffortMapping{{From: "max", To: "high"}}
	}, nil, off)
	// An open connection follows the switch from its next turn, both ways. The
	// save lands after the turn has begun and must not affect that turn.
	settings := astraLevelSettings("medium")
	runAstraWSSession(t, []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra","input":"limited"}`, model, "", "medium"},
		{`{"type":"response.create","model":"gpt-6.3-astra","input":"off"}`, model, "", ""},
		{`{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"max"},"input":"limited again"}`, model, "max", "medium"},
	}, func(t *testing.T, hooks *OpenAIWSIngressHooks) {
		enabled(t, hooks)
		settings.storeOpenAIAstraReasoningEffort("medium")
		hooks.MapRequestModel = func(turn int, name string) (string, error) {
			settings.storeOpenAIAstraReasoningEffort(map[int]string{1: OpenAIAstraReasoningEffortOff, 2: "medium", 3: "medium"}[turn])
			return name, nil
		}
	}, nil, settings)
}
