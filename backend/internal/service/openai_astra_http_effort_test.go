//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAstraHTTPForwardedReasoningEffort(t *testing.T) {
	const (
		astra     = "gpt-6.3-astra"
		dated     = "gpt-6.3-astra-2026-12-11"
		responses = "/v1/responses"
		chat      = "/v1/chat/completions"
		messages  = "/v1/messages"
		prompt    = `"messages":[{"role":"user","content":"hi"}]`
	)
	for _, tc := range []struct {
		name, in, out, model, target, fields, want string
	}{
		{"native_missing", responses, responses, astra, astra, `"input":"hi"`, "medium"},
		{"stream_to_pinned_snapshot", responses, responses, astra, dated, `"input":"hi","stream":true,"reasoning":{"effort":"xhigh"}`, "medium"},
		{"passthrough_persistent", responses, responses, astra, astra, `"input":"hi","reasoning":{"summary":"auto","experimental":{"persistent":{"deadline":"24h"},"other":true}}`, "medium"},
		{"latest_update_low", responses, responses, astra, astra, `"reasoning":{"effort":"max"},"input":[{"type":"configuration_update","reasoning":{"effort":"high"}},{"type":"configuration_update","reasoning":{"effort":"low"}}]`, "low"},
		{"latest_update_disabled", responses, responses, astra, astra, `"reasoning":{"effort":"low"},"input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}}]`, "medium"},
		{"responses_to_chat_none", responses, chat, astra, astra, `"input":"hi","reasoning":{"effort":"none"}`, "medium"},
		{"raw_chat_default_low", chat, chat, astra, astra, prompt, "medium"},
		{"raw_chat_explicit_low", chat, chat, astra, astra, prompt + `,"reasoning_effort":"low"`, "low"},
		{"chat_low_over_foreign_max", chat, chat, astra, astra, prompt + `,"reasoning_effort":"low","output_config":{"effort":"max"}`, "low"},
		{"chat_high_over_foreign_low", chat, responses, astra, astra, prompt + `,"reasoning_effort":"high","output_config":{"effort":"low"}`, "medium"},
		{"raw_chat_persistent", chat, chat, astra, astra, prompt + `,"reasoning":{"experimental":{"persistent":{}}}`, "medium"},
		{"chat_to_responses_minimal", chat, responses, astra, astra, prompt + `,"reasoning_effort":"minimal"`, "medium"},
		{"chat_to_responses_default_low", chat, responses, astra, astra, prompt, "medium"},
		{"messages_to_responses", messages, responses, astra, astra, prompt + `,"max_tokens":64,"output_config":{"effort":"max"}`, "medium"},
		{"messages_to_chat", messages, chat, astra, astra, prompt + `,"max_tokens":64,"output_config":{"effort":"high"}`, "medium"},
		{"alias", responses, responses, "public", astra, `"input":"hi","reasoning":{"effort":"high"}`, "high"},
		{"snapshot", responses, responses, dated, dated, `"input":"hi","reasoning":{"effort":"max"}`, "max"},
		{"other_upstream", chat, chat, astra, "gpt-6.2-astra", prompt + `,"reasoning_effort":"high"`, "high"},
		{"underscore", responses, responses, "gpt_6.3_astra", "gpt_6.3_astra", `"input":"hi","reasoning":{"effort":"max"}`, "medium"},
		{"openai_prefix", chat, chat, "openai/gpt-6.3-astra", "openai/gpt-6.3-astra", prompt + `,"reasoning_effort":"high"`, "medium"},
		{"suffix_low", responses, responses, astra + "-low", astra, `"input":"hi"`, "low"},
		{"suffix_max", chat, responses, astra + "-max", astra, prompt, "medium"},
		{"suffix_low_explicit_max", chat, chat, astra + "-low", astra, prompt + `,"reasoning_effort":"max"`, "medium"},
		{"suffix_high_explicit_low", responses, chat, astra + "-high", astra, `"input":"hi","reasoning":{"effort":"low"}`, "low"},
		{"suffix_minimal", responses, responses, astra + "-minimal", astra, `"input":"hi"`, "medium"},
		{"suffix_none", messages, responses, astra + "-none", astra, prompt + `,"max_tokens":64`, "medium"},
		{"suffix_passthrough", responses, responses, "openai/gpt_6.3_astra_max", astra, `"input":"hi"`, "medium"},
		{"suffix_business_mapping", responses, responses, astra + "-high", "gpt-6.2-astra", `"input":"hi","reasoning":{"effort":"max"}`, "max"},
		{"foreign_namespace", responses, responses, "tenant/gpt-6.3-astra", astra, `"input":"hi","reasoning":{"effort":"high"}`, "high"},
		{"update_canonical_low", responses, responses, astra, astra, `"input":[{"type":"configuration_update","reasoning":{"effort":"l-ow"}}]`, "low"},
		{"update_canonical_xhigh", responses, responses, astra, astra, `"input":[{"type":"configuration_update","reasoning":{"effort":"x-high"}}]`, "medium"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := rawChatCompletionsTestAccount()
			account.Extra = map[string]any{"openai_responses_supported": tc.out == responses}
			if tc.model != tc.target && (tc.target != astra || tc.model == "public" || tc.name == "foreign_namespace") {
				account.Credentials["model_mapping"] = map[string]any{tc.model: tc.target}
			}
			switch tc.name {
			case "native_missing":
				account.Credentials["base_url"] = "https://api.openai.com"
			case "passthrough_persistent", "suffix_passthrough":
				account.Extra["openai_passthrough"] = true
			}

			raw := fmt.Sprintf(`{"model":%q,%s}`, tc.model, tc.fields)
			upstream := &httpUpstreamRecorder{}
			effort, other := "reasoning.effort", "reasoning_effort"
			switch {
			case tc.out == chat:
				effort, other = other, effort
				upstream.resp = grokAuditHTTPResponse("application/json", grokAuditChatJSON(tc.target))
			case tc.in == responses && !gjson.Get(raw, "stream").Bool():
				upstream.resp = grokAuditHTTPResponse("application/json", grokAuditResponsesJSON(tc.target))
			default:
				upstream.resp = grokAuditHTTPResponse("text/event-stream", grokAuditResponsesSSE("", tc.target))
			}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			svc.cfg.Gateway.OpenAIDefaultReasoningEffort = "low"
			body := []byte(raw)
			c := adaptiveProtocolTestContext(tc.in, body)
			ctx := context.Background()
			var result *OpenAIForwardResult
			var err error
			switch tc.in {
			case responses:
				result, err = svc.Forward(ctx, c, account, body)
			case chat:
				ctx = WithAstraOriginalEffort(ctx, tc.model, body, APIProtocolChatCompletions)
				result, err = svc.ForwardAsChatCompletions(ctx, c, account, body, "", "")
			case messages:
				result, err = svc.ForwardAsAnthropic(ctx, c, account, body, "", "")
			}
			require.NoError(t, err)
			require.Equal(t, raw, string(body))
			require.Len(t, upstream.requests, 1)
			require.Equal(t, tc.out, upstream.lastReq.URL.Path)
			sent := gjson.ParseBytes(upstream.lastBody)
			require.Equal(t, tc.target, sent.Get("model").String())
			require.Equal(t, tc.want, sent.Get(effort).String())
			require.False(t, sent.Get(other).Exists())
			require.False(t, sent.Get("reasoning.experimental.persistent").Exists())
			require.NotNil(t, result)
			require.Equal(t, tc.want, optionalStringValue(result.ReasoningEffort))
			switch tc.name {
			case "native_missing", "raw_chat_default_low", "chat_to_responses_default_low":
				require.Nil(t, result.RequestedReasoningEffort)
			case "stream_to_pinned_snapshot":
				require.Equal(t, "xhigh", optionalStringValue(result.RequestedReasoningEffort))
			case "messages_to_responses":
				require.Equal(t, "max", optionalStringValue(result.RequestedReasoningEffort))
			case "passthrough_persistent":
				require.Equal(t, "auto", sent.Get("reasoning.summary").String())
				require.True(t, sent.Get("reasoning.experimental.other").Bool())
			case "latest_update_low":
				require.Equal(t, "low", optionalStringValue(result.RequestedReasoningEffort))
				require.Equal(t, "high", sent.Get("input.0.reasoning.effort").String())
				require.Equal(t, "low", sent.Get("input.1.reasoning.effort").String())
			case "latest_update_disabled":
				require.Equal(t, "medium", sent.Get("input.0.reasoning.effort").String())
			case "update_canonical_low", "update_canonical_xhigh":
				require.Equal(t, tc.want, sent.Get("input.0.reasoning.effort").Str)
				require.Equal(t, normalizeReasoningEffortMappingSource(gjson.Get(raw, "input.0.reasoning.effort").Str), optionalStringValue(result.RequestedReasoningEffort))
			case "suffix_low", "suffix_max", "suffix_minimal", "suffix_none":
				require.Equal(t, tc.model[len(astra)+1:], optionalStringValue(result.RequestedReasoningEffort))
			}
		})
	}
}

func TestAstraCompactFallbackEffort(t *testing.T) {
	const astra, other, gpt56 = "gpt-6.3-astra", "gpt-6.2-astra", "gpt-5.6"
	const high = `"reasoning":{"effort":"high"},`
	for _, route := range []string{"native", "passthrough"} {
		passthrough := route == "passthrough"
		minimal := "none"
		if passthrough {
			minimal = "minimal"
		}
		for _, tc := range []struct {
			name, fields, requested, retryModel, actual string
		}{
			{"restore_high", high, "high", other, "high"},
			{"restore_missing", "", "", other, ""},
			{"retry_on_astra", high, "high", astra, "medium"},
			{"thinking_on", `"thinking":{"type":"enabled"},`, "", gpt56, ""},
			{"thinking_off", `"thinking":{"type":"disabled"},`, "none", gpt56, ""},
			{"minimal", `"reasoning":{"effort":"minimal"},`, "minimal", gpt56, minimal},
			{"pro", `"reasoning":{"mode":"pro","summary":"auto"},`, "", gpt56, "max"},
			{"latest_update", `"reasoning":{"effort":"low"},`, "high", gpt56, "high"},
			{"disabled", `"reasoning":{"effort":"disabled"},`, "disabled", gpt56, ""},
			{"persistent", `"reasoning":{"summary":"auto","experimental":{"persistent":{"deadline":"24h"},"other":true}},`, "persistent", gpt56, ""},
		} {
			// Passthrough ignores account model_mapping on the first attempt.
			if passthrough && tc.retryModel == astra {
				continue
			}
			t.Run(route+"_"+tc.name, func(t *testing.T) {
				wireModel := tc.retryModel
				if !passthrough && wireModel == gpt56 {
					wireModel = "gpt-5.6-sol"
				}
				account := newOpenAIOAuthNamespaceTestAccount()
				account.Extra = map[string]any{"openai_passthrough": passthrough}
				firstModel, firstEffort := astra, "medium"
				if tc.retryModel == astra {
					firstModel, firstEffort = other, "high"
					account.Credentials["model_mapping"] = map[string]any{astra: other}
					account.Credentials["compact_model_mapping"] = map[string]any{astra: astra}
				}
				updates := ""
				if tc.name == "latest_update" {
					updates = `{"type":"configuration_update","reasoning":{"effort":"max"}},{"type":"configuration_update","reasoning":{"effort":"high"}},`
				}
				raw := fmt.Sprintf(`{"model":%q,%s"stream":true,"instructions":"compact-test","metadata":{"audit":"strip"},"input":[{"type":"message","role":"user","content":"hi"},%s{"type":"compaction_trigger"}]}`, astra, tc.fields, updates)
				body := []byte(raw)
				c := adaptiveProtocolTestContext("/v1/responses", body)
				MarkOpenAINativeCompactionV2(c)
				failure := `{"error":{"code":"context_length_exceeded","message":"context window exceeded"}}`
				if tc.retryModel == gpt56 {
					failure = `{"error":{"code":"model_not_found","message":"model not found"}}`
				}
				upstream := &httpUpstreamRecorder{responses: []*http.Response{
					newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, failure),
					grokAuditHTTPResponse("text/event-stream", grokAuditResponsesSSE("", wireModel)),
				}}
				svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
				svc.cfg.Gateway.OpenAICompactModel = tc.retryModel

				result, err := svc.Forward(t.Context(), c, account, body)
				require.NoError(t, err)
				require.Equal(t, raw, string(body))
				require.Len(t, upstream.bodies, 2)
				for i, model := range []string{firstModel, wireModel} {
					sent := gjson.ParseBytes(upstream.bodies[i])
					require.Equal(t, model, sent.Get("model").String())
					require.True(t, sent.Get("stream").Bool())
					require.True(t, HasCompactionTriggerInInput(upstream.bodies[i]))
					for _, key := range []string{"thinking", "metadata", "reasoning_effort"} {
						require.False(t, sent.Get(key).Exists(), "attempt %d leaked %s", i, key)
					}
				}
				first, retry := gjson.ParseBytes(upstream.bodies[0]), gjson.ParseBytes(upstream.bodies[1])
				require.Equal(t, firstEffort, first.Get("reasoning.effort").String())
				require.False(t, first.Get("reasoning.experimental.persistent").Exists())
				switch tc.name {
				case "latest_update":
					// The top-level cache prefix is stale. Only the last update is active.
					const path = `input.#(type=="configuration_update")#.reasoning.effort`
					require.Equal(t, []any{"max", "medium"}, first.Get(path).Value())
					require.Equal(t, []any{"max", "high"}, retry.Get(path).Value())
					require.Equal(t, "low", retry.Get("reasoning.effort").String())
				case "disabled", "persistent":
					require.False(t, retry.Get("reasoning.effort").Exists())
					require.False(t, retry.Get("reasoning.experimental.persistent").Exists())
				default:
					require.Equal(t, tc.actual != "", retry.Get("reasoning.effort").Exists())
					require.Equal(t, tc.actual, retry.Get("reasoning.effort").String())
				}
				if tc.name == "pro" || tc.name == "persistent" {
					require.Equal(t, "auto", retry.Get("reasoning.summary").String())
					require.False(t, retry.Get("reasoning.mode").Exists())
				}
				if tc.name == "persistent" {
					require.True(t, retry.Get("reasoning.experimental.other").Bool())
				}
				require.NotNil(t, result)
				require.Equal(t, optionalTrimmedStringPtr(tc.actual), result.ReasoningEffort)
				require.Equal(t, optionalTrimmedStringPtr(tc.requested), result.RequestedReasoningEffort)
			})
		}
	}
}

func TestAstraOriginalSelectionAndScope(t *testing.T) {
	account := rawChatCompletionsTestAccount()
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig()}
	const incoming = `{"model":"gpt-6.3-astra","input":"hi","reasoning":{"effort":"high"}}`
	for _, ctx := range []context.Context{
		context.WithValue(t.Context(), ctxkey.Model, "public"),
		WithCompositeRouteDecision(context.WithValue(t.Context(), ctxkey.Model, astraEffortModel), CompositeRouteDecision{
			Matched: true, PublicModel: "other", UpstreamModel: astraEffortModel, TargetPlatform: PlatformOpenAI,
		}),
	} {
		c := adaptiveProtocolTestContext("/v1/responses", []byte(incoming))
		got, requested, err := svc.prepareOpenAIHTTPEffort(ctx, c, account, []byte(incoming), APIProtocolResponses, "")
		require.NoError(t, err)
		require.Nil(t, requested)
		require.Equal(t, incoming, string(got))
	}

	for _, tc := range []struct{ fields, original, want string }{
		{`"effort":"low"`, "low", "low"},
		{`"effort":"max"`, "max", "medium"},
		{`"effort":"disabled"`, "disabled", "medium"},
		{`"effort":"low","experimental":{"persistent":{}}`, "persistent", "medium"},
	} {
		body := []byte(fmt.Sprintf(`{"model":"gpt-6.3-astra","input":"hi","reasoning":{%s}}`, tc.fields))
		ctx := WithAstraOriginalEffort(t.Context(), astraEffortModel, body, APIProtocolResponses)
		mapped, changed, err := ApplyReasoningEffortPolicy(body, "high", []ReasoningEffortMapping{
			{From: "low", To: "high"}, {From: "max", To: "low"},
		}, "downgrade")
		require.NoError(t, err)
		require.True(t, changed)
		c := adaptiveProtocolTestContext("/v1/responses", mapped)
		out, requested, err := svc.prepareOpenAIHTTPEffort(ctx, c, account, mapped, APIProtocolResponses, "")
		require.NoError(t, err)
		require.Equal(t, tc.original, optionalStringValue(requested))
		require.Equal(t, tc.want, gjson.GetBytes(out, "reasoning.effort").String())
	}
}

func TestAstraHTTPGroupDefaultsAndReplay(t *testing.T) {
	for _, tc := range []struct{ model, field, max, want string }{
		{astraEffortModel, "", "low", "low"},
		{"openai/gpt_6.3_astra", "", " LOW ", "low"},
		{astraEffortModel, "", "high", "medium"},
		{astraEffortModel, "", "minimal", ""},
		{astraEffortModel, `,"reasoning":{"effort":"none"}`, "low", "low"},
		{astraEffortModel, `,"reasoning":{"effort":"minimal"}`, "low", "low"},
		{astraEffortModel + "-none", "", "low", "low"},
		{astraEffortModel, `,"reasoning":{"effort":"none"}`, "high", "medium"},
		{astraEffortModel + "-max", "", "medium", ""},
		{astraEffortModel + "-max", `,"reasoning":{"effort":"low"}`, "low", "low"},
		{astraEffortModel, `,"reasoning":{"effort":"disabled"}`, "high", ""},
	} {
		body := []byte(fmt.Sprintf(`{"model":%q,"input":"hi"%s}`, tc.model, tc.field))
		ctx := WithOpenAIReasoningEffortPolicy(t.Context(), tc.max, nil, " Deny ")
		c := adaptiveProtocolTestContext("/v1/responses", body)
		svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig()}
		out, _, err := svc.prepareOpenAIHTTPEffort(ctx, c, rawChatCompletionsTestAccount(), body, APIProtocolResponses, "")
		if tc.want == "" {
			require.True(t, IsReasoningEffortPolicyDenied(err))
			require.Equal(t, http.StatusForbidden, c.Writer.Status())
			if tc.max == "minimal" {
				require.ErrorIs(t, err, errAstraIncompatibleLimit)
			}
		} else {
			require.NoError(t, err)
			require.Equal(t, tc.want, gjson.GetBytes(out, "reasoning.effort").Str)
		}
	}
	frame := []byte(`{"model":"gpt-6.3-astra","input":[{"type":"configuration_update","reasoning":{"effort":"low"}}]}`)
	out, err := syncAstraReplayEffort(rawChatCompletionsTestAccount(), astraEffortModel, frame)
	require.NoError(t, err)
	require.Equal(t, frame, out)

	// Messages: disabled thinking is a below-low choice, not a request for medium.
	messages := []byte(`{"model":"gpt-6.3-astra","thinking":{"type":"disabled"},"messages":[{"role":"user","content":"hi"}]}`)
	ctx := WithOpenAIReasoningEffortPolicyForMessages(t.Context(), messages, "low", nil, "deny")
	out, requested, err := prepareAstraMessagesEffort(ctx, messages, astraEffortModel)
	require.NoError(t, err)
	require.Equal(t, "none", optionalStringValue(requested))
	require.Equal(t, "low", gjson.GetBytes(out, "output_config.effort").Str)
}

func TestAstraPolicyDenialIsNotAnAccountFailure(t *testing.T) {
	resetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer resetOpenAIAdvancedSchedulerSettingCacheForTest()
	svc := &OpenAIGatewayService{rateLimitService: newOpenAIAdvancedSchedulerRateLimitService("true")}
	account := &Account{ID: 63001, Platform: PlatformOpenAI, Type: AccountTypeOAuth}

	for _, denied := range []error{
		&ReasoningEffortOverLimitError{Requested: "max", Max: "high"},
		&ReasoningEffortMappingDeniedError{Requested: "max"},
		fmt.Errorf("forward: %w", errAstraIncompatibleLimit),
	} {
		require.False(t, svc.ReportOpenAIAccountScheduleResult(account, astraEffortModel, false, nil, denied))
	}
	errorRate, _, _ := svc.openaiAccountStats.snapshot(account.ID)
	require.Zero(t, errorRate)

	svc.ReportOpenAIAccountScheduleResult(account, astraEffortModel, false, nil, errors.New("upstream failed"))
	errorRate, _, _ = svc.openaiAccountStats.snapshot(account.ID)
	require.Positive(t, errorRate)
}

func TestAstraCompactRetryGuardrails(t *testing.T) {
	account := newOpenAIOAuthNamespaceTestAccount()
	snapshot := &astraCompactEffort{policy: openAIReasoningEffortPolicy{maxEffort: "medium", overLimit: "deny"}}
	body := []byte(`{"model":"gpt-5.6-sol","reasoning":{"mode":"pro","effort":"medium"}}`)
	_, err := snapshot.forRetry(account, body, astraEffortModel, "gpt-5.6-sol")
	require.True(t, IsReasoningEffortPolicyDenied(err))
	snapshot.policy.overLimit = "downgrade"
	out, err := snapshot.forRetry(account, body, astraEffortModel, "gpt-5.6-sol")
	require.NoError(t, err)
	require.Equal(t, "medium", gjson.GetBytes(out, "reasoning.effort").Str)
	require.False(t, gjson.GetBytes(out, "reasoning.mode").Exists())

	snapshot.update = "none"
	stale := []byte(`{"model":"gpt-6.2-astra","input":[{"type":"configuration_update","reasoning":{"effort":"max"}},{"type":"configuration_update","reasoning":{"effort":"medium"}}]}`)
	_, err = snapshot.forRetry(account, stale, astraEffortModel, "gpt-6.2-astra")
	require.ErrorContains(t, err, "cannot safely replay")
	snapshot.fixed = "low"
	out, err = snapshot.forRetry(account, stale, astraEffortModel, "gpt-6.2-astra")
	require.NoError(t, err)
	_, latestEffort := latestResponsesInputEffort(out, nil)
	require.Equal(t, "low", latestEffort)
	require.Equal(t, "max", gjson.GetBytes(out, "input.0.reasoning.effort").Str)

	snapshot.retryTarget = "gpt-5.6-high"
	require.Equal(t, "high", optionalStringValue(snapshot.retryEffort([]byte(`{}`), "gpt-5.6-sol")))
	require.Equal(t, "low", optionalStringValue(snapshot.retryEffort([]byte(`{"reasoning":{"effort":"low"}}`), "gpt-5.6-sol")))
}

func TestAstraLegacyCompactNeverRetriesSameModelWithSuffix(t *testing.T) {
	account := rawChatCompletionsTestAccount()
	account.Credentials["compact_model_mapping"] = map[string]any{astraEffortModel: astraEffortModel + "-max"}
	body := []byte(`{"model":"gpt-6.3-astra","input":[],"reasoning":{"effort":"max"}}`)
	c := adaptiveProtocolTestContext("/v1/responses/compact", body)
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"model_not_found","message":"model not found"}}`),
		newOpenAIRejectedFieldTestResponse(http.StatusOK, grokAuditResponsesJSON(astraEffortModel)),
	}}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
	_, err := svc.Forward(t.Context(), c, account, body)
	require.Error(t, err)
	require.Len(t, upstream.bodies, 1)
	require.Equal(t, astraEffortModel, gjson.GetBytes(upstream.lastBody, "model").Str)
	require.Equal(t, "medium", gjson.GetBytes(upstream.lastBody, "reasoning.effort").Str)
}

func TestAstraMessagesKeepsScopedDeny(t *testing.T) {
	const snapshot = "gpt-6.3-astra-2026-12-11"
	account := rawChatCompletionsTestAccount()
	account.Credentials["model_mapping"] = map[string]any{astraEffortModel: snapshot}
	for _, tc := range []struct{ field, from string }{
		{`"output_config":{"effort":"max"}`, "max"},
		{`"thinking":{"type":"disabled"}`, "none"},
		{`"output_config":{"effort":"max"},"reasoning":{"experimental":{"persistent":{}}}`, "max"},
		{`"thinking":{"type":"disabled"},"reasoning":{"experimental":{"persistent":{}}}`, "none"},
	} {
		body := []byte(fmt.Sprintf(`{"model":"gpt-6.3-astra","messages":[{"role":"user","content":"hi"}],"max_tokens":64,%s}`, tc.field))
		ctx := WithOpenAIReasoningEffortPolicyForMessages(t.Context(), body, "", []ReasoningEffortMapping{
			{From: tc.from, To: "deny", MatchType: "exact", Model: snapshot},
		}, "")
		recorder := &httpUpstreamRecorder{err: fmt.Errorf("denied request reached upstream")}
		svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: recorder}
		c := adaptiveProtocolTestContext("/v1/messages", body)
		_, err := svc.ForwardAsAnthropic(ctx, c, account, body, "", "")
		require.True(t, IsReasoningEffortPolicyDenied(err), "%v", err)
		require.Equal(t, http.StatusForbidden, c.Writer.Status())
		require.Empty(t, recorder.requests)
	}
}
