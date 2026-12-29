//go:build unit

package service

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func astraLevelSettings(level string) *SettingService {
	return NewSettingService(&gatewayTTLSettingRepo{data: map[string]string{SettingKeyOpenAIAstraReasoningEffort: level}}, &config.Config{})
}

func normalizeAstraForTest(t *testing.T, raw string, policy openAIReasoningEffortPolicy) (string, error) {
	t.Helper()
	out, _, err := normalizeAstraEffort([]byte(`{"model":"gpt-6.3-astra","input":"hi"}`), "reasoning.effort", raw, policy)
	return gjson.GetBytes(out, "reasoning.effort").Str, err
}

func TestAstraLevelTable(t *testing.T) {
	raws := []string{"", "none", "minimal", "low", "medium", "high", "xhigh", "max", "persistent", "disabled"}
	for level, want := range map[string][]string{
		"low":    {"low", "low", "low", "low", "low", "low", "low", "low", "low", "low"},
		"medium": {"medium", "medium", "medium", "low", "medium", "medium", "medium", "medium", "medium", "medium"},
		"high":   {"high", "medium", "medium", "low", "medium", "high", "high", "high", "high", "high"},
		"xhigh":  {"xhigh", "medium", "medium", "low", "medium", "high", "xhigh", "xhigh", "xhigh", "xhigh"},
		"max":    {"max", "medium", "medium", "low", "medium", "high", "xhigh", "max", "max", "max"},
	} {
		for i, raw := range raws {
			got, err := normalizeAstraForTest(t, raw, openAIReasoningEffortPolicy{astraDefault: level})
			require.NoError(t, err)
			require.Equal(t, want[i], got, "global %s, choice %q", level, raw)
			// A group's own level gives the same table and ignores the global one.
			for _, global := range []string{"", "low", "high", "max"} {
				got, err = normalizeAstraForTest(t, raw, openAIReasoningEffortPolicy{astraDefault: global, mappings: []ReasoningEffortMapping{
					{From: "max", To: level, MatchType: "exact", Model: astraEffortModel},
				}})
				require.NoError(t, err)
				require.Equal(t, want[i], got, "group %s, global %q, choice %q", level, global, raw)
			}
		}
	}
}

// With the setting untouched, every choice and ceiling must behave as before
// the level became configurable.
func TestAstraLevelDefaultKeepsPreviousRule(t *testing.T) {
	previous := func(raw, max string, deny bool) (string, bool) {
		effort := "medium"
		if raw == "low" || (max == "low" && (raw == "" || raw == "none" || raw == "minimal")) {
			effort = "low"
		}
		rank, _ := reasoningEffortRank(max)
		if rank > 0 && deny && (raw == "disabled" || raw == "persistent") {
			return "", false
		}
		effort, err := evaluateReasoningEffort(effort, astraEffortModel, nil, max, rank, deny)
		return effort, err == nil
	}
	for _, raw := range []string{"", "none", "minimal", "low", "medium", "high", "xhigh", "max", "persistent", "disabled"} {
		for _, max := range []string{"", "low", "medium", "high", "xhigh", "max"} {
			for _, action := range []string{"downgrade", "deny"} {
				want, ok := previous(raw, max, action == "deny")
				got, err := normalizeAstraForTest(t, raw, openAIReasoningEffortPolicy{maxEffort: max, overLimit: action})
				require.Equal(t, ok, err == nil, "%q %q %s", raw, max, action)
				require.Equal(t, want, got, "%q %q %s", raw, max, action)
			}
		}
	}
}

// Raising the global level must never turn a request without a choice into a
// denial, nor push any request above the group ceiling.
func TestAstraLevelRespectsGroupCeiling(t *testing.T) {
	for _, action := range []string{"downgrade", "deny"} {
		policy := openAIReasoningEffortPolicy{maxEffort: "medium", overLimit: action, astraDefault: "xhigh"}
		for _, raw := range []string{"", "none", "minimal", "medium"} {
			got, err := normalizeAstraForTest(t, raw, policy)
			require.NoError(t, err)
			require.Equal(t, "medium", got)
		}
		got, err := normalizeAstraForTest(t, "max", policy)
		if action == "deny" {
			require.True(t, IsReasoningEffortPolicyDenied(err))
		} else {
			require.NoError(t, err)
			require.Equal(t, "medium", got)
		}
	}
}

func TestAstraLevelHTTP(t *testing.T) {
	t.Setenv(astraDisableFileEnv, filepath.Join(t.TempDir(), "absent"))
	const prompt = `"messages":[{"role":"user","content":"hi"}]`
	settings := astraLevelSettings("medium")
	send := func(t *testing.T, group *Group, protocol, fields string) string {
		t.Helper()
		account := rawChatCompletionsTestAccount()
		account.Extra = map[string]any{"openai_responses_supported": protocol != APIProtocolChatCompletions}
		body := []byte(fmt.Sprintf(`{"model":%q,%s}`, astraEffortModel, fields))
		upstream := &httpUpstreamRecorder{}
		svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream, settingService: settings}
		ctx := WithAstraOriginalEffort(context.WithValue(t.Context(), ctxkey.Group, group), astraEffortModel, body, protocol)
		var result *OpenAIForwardResult
		var err error
		switch protocol {
		case APIProtocolResponses:
			upstream.resp = grokAuditHTTPResponse("application/json", grokAuditResponsesJSON(astraEffortModel))
			result, err = svc.Forward(ctx, adaptiveProtocolTestContext("/v1/responses", body), account, body)
		case APIProtocolChatCompletions:
			upstream.resp = grokAuditHTTPResponse("application/json", grokAuditChatJSON(astraEffortModel))
			result, err = svc.ForwardAsChatCompletions(ctx, adaptiveProtocolTestContext("/v1/chat/completions", body), account, body, "", "")
		case APIProtocolAnthropic:
			upstream.resp = grokAuditHTTPResponse("text/event-stream", grokAuditResponsesSSE("", astraEffortModel))
			ctx = WithOpenAIReasoningEffortPolicyForMessages(ctx, body, group.MaxReasoningEffort, group.ReasoningEffortMappings, "")
			result, err = svc.ForwardAsAnthropic(ctx, adaptiveProtocolTestContext("/v1/messages", body), account, body, "", "")
		}
		require.NoError(t, err)
		sent := firstNonEmpty(gjson.GetBytes(upstream.lastBody, "reasoning.effort").Str, gjson.GetBytes(upstream.lastBody, "reasoning_effort").Str)
		require.Equal(t, sent, optionalStringValue(result.ReasoningEffort))
		return sent
	}
	ordinary := astraTestGroup(1, "")
	pinned := astraTestGroup(2, "", ReasoningEffortMapping{From: "max", To: "xhigh", MatchType: "exact", Model: astraEffortModel})
	open := astraTestGroup(3, "", astraOptOutRule)
	for _, level := range []string{"medium", "high"} { // the second pass changes it at runtime
		settings.storeOpenAIAstraReasoningEffort(level)
		for _, tc := range []struct{ protocol, missing, max string }{
			{APIProtocolResponses, `"input":"hi"`, `"input":"hi","reasoning":{"effort":"max"}`},
			{APIProtocolChatCompletions, prompt, prompt + `,"reasoning_effort":"max"`},
			{APIProtocolAnthropic, prompt + `,"max_tokens":64`, prompt + `,"max_tokens":64,"output_config":{"effort":"max"}`},
		} {
			t.Run(level+" "+tc.protocol, func(t *testing.T) {
				require.Equal(t, level, send(t, ordinary, tc.protocol, tc.missing))
				require.Equal(t, level, send(t, ordinary, tc.protocol, tc.max))
				require.Equal(t, "xhigh", send(t, pinned, tc.protocol, tc.missing))
				require.Equal(t, "xhigh", send(t, pinned, tc.protocol, tc.max))
				require.Equal(t, "max", send(t, open, tc.protocol, tc.max))
			})
		}
	}
}

func TestAstraLevelWSChangesBetweenTurns(t *testing.T) {
	const model = astraEffortModel
	settings := astraLevelSettings("medium")
	runAstraWSSession(t, []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"max"},"input":"first"}`, model, "max", "medium"},
		{`{"type":"response.create","reasoning":{"effort":"max"},"input":"raised"}`, model, "max", "high"},
		{`{"type":"response.create","input":"missing"}`, model, "", "high"},
		{`{"type":"response.create","reasoning":{"effort":"low"},"input":"low"}`, model, "low", "low"},
	}, func(t *testing.T, hooks *OpenAIWSIngressHooks) {
		t.Setenv(astraDisableFileEnv, filepath.Join(t.TempDir(), "absent"))
		settings.storeOpenAIAstraReasoningEffort("medium")
		hooks.MapRequestModel = func(turn int, name string) (string, error) {
			if turn == 1 { // lands after turn 1 began, so turn 2 is the first to use it
				settings.storeOpenAIAstraReasoningEffort("high")
			}
			return name, nil
		}
	}, nil, settings)
	runAstraWSSession(t, []astraWSTurn{
		{`{"type":"response.create","model":"gpt-6.3-astra","input":"missing"}`, model, "", "xhigh"},
		{`{"type":"response.create","reasoning":{"effort":"max"},"input":"max"}`, model, "max", "xhigh"},
	}, func(t *testing.T, hooks *OpenAIWSIngressHooks) {
		t.Setenv(astraDisableFileEnv, filepath.Join(t.TempDir(), "absent"))
		hooks.ReasoningEffortMappings = []ReasoningEffortMapping{{From: "max", To: "xhigh", MatchType: "exact", Model: model}}
	}, nil, astraLevelSettings("high"))
}

// Ingress applies the entry group's rule. If selection falls back to another
// group, that group's level and ceiling govern Astra from then on.
func TestAstraPolicyFollowsFallbackGroup(t *testing.T) {
	rule := func(to string) []ReasoningEffortMapping {
		return []ReasoningEffortMapping{{From: "max", To: to, MatchType: "exact", Model: astraEffortModel}}
	}
	group := func(id int64, ceiling, overLimit, level string) *Group {
		return &Group{ID: id, Platform: PlatformComposite, Status: StatusActive, Hydrated: true, SubscriptionType: SubscriptionTypeStandard,
			MaxReasoningEffort: ceiling, MaxReasoningEffortOverLimit: overLimit, ReasoningEffortMappings: rule(level)}
	}
	entry, fallback := group(1, "high", ReasoningEffortOverLimitDowngrade, "max"), group(2, "low", ReasoningEffortOverLimitDeny, "xhigh")
	require.True(t, IsGroupContextValid(entry))
	ctx := context.WithValue(t.Context(), ctxkey.Group, entry)
	ctx = WithOpenAIReasoningEffortPolicyForModel(ctx, entry.MaxReasoningEffort, entry.ReasoningEffortMappings, entry.MaxReasoningEffortOverLimit, astraEffortModel)
	ctx = WithAppliedOpenAIReasoningEffortPolicy(ctx)

	for _, serving := range []*Group{entry, fallback} {
		policy := astraHTTPPolicy(context.WithValue(ctx, ctxkey.Group, serving))
		require.Equal(t, serving.MaxReasoningEffort, policy.maxEffort)
		require.Equal(t, serving.MaxReasoningEffortOverLimit, policy.overLimit)
		require.Equal(t, serving.ReasoningEffortMappings, policy.mappings)
	}
}
