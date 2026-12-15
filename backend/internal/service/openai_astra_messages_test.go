//go:build unit

package service

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func astraMessagesBody(fields string) []byte {
	return []byte(fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"hi"}],"max_tokens":32%s}`, astraEffortModel, fields))
}

func TestAstraMessagesDeclaredPolicy(t *testing.T) {
	const (
		dated  = "gpt-6.3-astra-2026-12-11"
		high   = `,"output_config":{"effort":"high"}`
		low    = `,"output_config":{"effort":"low"}`
		medium = `,"output_config":{"effort":"medium"}`
		mixed  = `,"reasoning":{"experimental":{"persistent":{}}}`
		config = `,"input":[{"type":"configuration_update","reasoning":{"effort":"low"}}]`
	)
	for _, tc := range []struct {
		name, original, current, max, denyFrom, refused string
	}{
		{"cap_names_declared_high", high, high, " LOW ", "", "high"},
		{"cap_normalizes_action", high, high, " MEDIUM ", "", "high"},
		{"mapping_before_cap", high, high, "low", "high", "high"},
		{"declared_before_foreign_fields", high + mixed + config, high + mixed + config, "low", "high", "high"},
		{"switch_keeps_current_deny", low, high, "", "high", "high"},
		{"switch_keeps_original_deny", high, low, "", "high", "high"},
		{"switch_names_original_high", high, medium, "low", "", "high"},
		{"switch_mapping_before_cap", high, medium, "low", "medium", "medium"},
		{"omitted_incompatible_ceiling", "", "", "minimal", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := astraMessagesBody(tc.current)
			var mappings []ReasoningEffortMapping
			if tc.denyFrom != "" {
				mappings = []ReasoningEffortMapping{{From: tc.denyFrom, To: "deny", MatchType: "exact", Model: dated}}
			}
			action := " Deny "
			if tc.max == "minimal" {
				action = ReasoningEffortOverLimitDowngrade
			}
			group := &Group{ID: 1, Platform: PlatformOpenAI, Status: StatusActive, Hydrated: true, MaxReasoningEffort: tc.max, MaxReasoningEffortOverLimit: action}
			ctx := context.WithValue(t.Context(), ctxkey.Group, group)
			ctx = WithAstraOriginalEffort(ctx, astraEffortModel, astraMessagesBody(tc.original), APIProtocolAnthropic)
			ctx = WithOpenAIReasoningEffortPolicyForMessages(ctx, body, tc.max, mappings, action)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/messages", bytes.NewReader(body))
			upstream := &httpUpstreamRecorder{err: fmt.Errorf("denied request reached upstream")}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			_, err := svc.ForwardAsAnthropic(ctx, c, rawGPT56ResponsesAPIKeyAccount(astraEffortModel, dated), body, "", "")
			require.True(t, IsReasoningEffortPolicyDenied(err))
			require.Empty(t, upstream.requests)
			require.Equal(t, http.StatusForbidden, rec.Code)
			require.Equal(t, "forbidden_error", gjson.GetBytes(rec.Body.Bytes(), "error.type").Str)
			want := (&ReasoningEffortOverLimitError{Requested: tc.refused, Max: NormalizeMaxReasoningEffort(tc.max)}).Error()
			if tc.denyFrom != "" {
				want = (&ReasoningEffortMappingDeniedError{Requested: tc.refused}).Error()
			} else if tc.max == "minimal" {
				want = errAstraIncompatibleLimit.Error()
			}
			require.Equal(t, want, gjson.GetBytes(rec.Body.Bytes(), "error.message").Str)
		})
	}
}

func TestAstraMessagesSuffixDeny(t *testing.T) {
	const dated = "gpt-6.3-astra-2026-12-11"
	for _, model := range []string{"openai/gpt-6.3-astra-max", "openai/gpt-6.3-astra", astraEffortModel} {
		fields := `,"output_config":{"effort":"max"}`
		if model == "openai/gpt-6.3-astra-max" {
			fields = ""
		}
		body := ReplaceModelInBody(astraMessagesBody(fields), model)
		scopes := []string{astraEffortModel, dated}
		if model != astraEffortModel {
			scopes = append(scopes, model)
		}
		for _, scope := range scopes {
			t.Run(model+"/"+scope, func(t *testing.T) {
				ctx := WithAstraOriginalEffort(t.Context(), model, body, APIProtocolAnthropic)
				ctx = WithOpenAIReasoningEffortPolicyForMessages(ctx, body, "", []ReasoningEffortMapping{
					{From: "max", To: "deny", MatchType: "exact", Model: scope},
				}, "")
				c := adaptiveProtocolTestContext("/v1/messages", body)
				upstream := &httpUpstreamRecorder{err: fmt.Errorf("denied request reached upstream")}
				svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
				account := rawGPT56ResponsesAPIKeyAccount(astraEffortModel, dated)
				account.Credentials["model_mapping"].(map[string]any)[model] = dated
				_, err := svc.ForwardAsAnthropic(ctx, c, account, body, "", "")
				require.ErrorAs(t, err, new(*ReasoningEffortMappingDeniedError))
				require.Equal(t, http.StatusForbidden, c.Writer.Status())
				require.Empty(t, upstream.requests)
			})
		}
	}
}

func TestAstraMessagesModelSpellingsAndUsage(t *testing.T) {
	for _, tc := range []struct{ model, fields, requested, sent string }{
		{"gpt-6.3-astra-max", "", "max", "medium"},
		{"gpt-6.3-astra-low", "", "low", "low"},
		{"gpt-6.3-astra-none", "", "none", "medium"},
		{"gpt-6.3-astra-minimal", "", "minimal", "medium"},
		{"openai/gpt-6.3-astra-max", `,"output_config":{"effort":"low"}`, "low", "low"},
		{"GPT_6.3_ASTRA", `,"output_config":{"effort":"high"}`, "high", "medium"},
	} {
		t.Run(tc.model, func(t *testing.T) {
			body := ReplaceModelInBody(astraMessagesBody(tc.fields), tc.model)
			ctx := WithAstraOriginalEffort(t.Context(), tc.model, body, APIProtocolAnthropic)
			c := adaptiveProtocolTestContext("/v1/messages", body)
			account := rawGPT56ResponsesAPIKeyAccount(tc.model, astraEffortModel)
			upstream := &httpUpstreamRecorder{resp: openAICompatSSECompletedResponse("resp_astra", astraEffortModel)}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			result, err := svc.ForwardAsAnthropic(ctx, c, account, body, "", "")
			require.NoError(t, err)
			require.Equal(t, astraEffortModel, gjson.GetBytes(upstream.lastBody, "model").Str)
			require.Equal(t, tc.sent, gjson.GetBytes(upstream.lastBody, "reasoning.effort").Str)
			logs := &openAIRecordUsageLogRepoStub{inserted: true}
			billing := &openAIRecordUsageBillingRepoStub{result: &UsageBillingApplyResult{Applied: true}}
			usage := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, billing, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
			require.NoError(t, usage.RecordUsage(ctx, &OpenAIRecordUsageInput{
				Result: result, Account: account, User: &User{ID: 21}, APIKey: &APIKey{ID: 22, Group: &Group{RateMultiplier: 1}},
			}))
			require.NotNil(t, logs.lastLog)
			require.Equal(t, tc.requested, optionalStringValue(logs.lastLog.RequestedReasoningEffort))
			require.Equal(t, tc.sent, optionalStringValue(logs.lastLog.ReasoningEffort))
		})
	}
}

func TestAstraMessagesContinuationRetry(t *testing.T) {
	for _, tc := range []struct{ name, fields, limit, requested, sent string }{
		{"native_low", `,"output_config":{"effort":"low"},"reasoning_effort":"max"`, "", "low", "low"},
		{"native_high", `,"output_config":{"effort":"high"},"reasoning_effort":"low"`, "", "high", "medium"},
		{"disabled", `,"thinking":{"type":"disabled"},"output_config":{"effort":"low"}`, "", "none", "medium"},
		{"omitted_low_ceiling", "", "low", "", "low"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := astraMessagesBody(tc.fields)
			group := &Group{ID: 1, Platform: PlatformOpenAI, Status: StatusActive, Hydrated: true, MaxReasoningEffort: tc.limit, MaxReasoningEffortOverLimit: "deny"}
			ctx := context.WithValue(t.Context(), ctxkey.Group, group)
			ctx = WithAstraOriginalEffort(ctx, astraEffortModel, body, APIProtocolAnthropic)
			ctx = WithOpenAIReasoningEffortPolicyForMessages(ctx, body, tc.limit, []ReasoningEffortMapping{{From: "medium", To: "deny"}}, "deny")
			account := rawGPT56ResponsesAPIKeyAccount(astraEffortModel, astraEffortModel)
			upstream := &httpUpstreamRecorder{responses: []*http.Response{
				newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"message":"previous_response_id is not available for this user"}}`),
				openAICompatSSECompletedResponse("resp_retry", astraEffortModel),
			}}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			c := adaptiveProtocolTestContext("/v1/messages", body)
			svc.bindOpenAICompatSessionResponseID(ctx, c, account, "astra-session", "resp_first")
			result, err := svc.ForwardAsAnthropic(ctx, c, account, body, "astra-session", "")
			require.NoError(t, err)
			require.Len(t, upstream.bodies, 2)
			require.Equal(t, "resp_first", gjson.GetBytes(upstream.bodies[0], "previous_response_id").Str)
			require.False(t, gjson.GetBytes(upstream.bodies[1], "previous_response_id").Exists())
			for _, sent := range upstream.bodies {
				require.Equal(t, tc.sent, gjson.GetBytes(sent, "reasoning.effort").Str)
			}
			require.NotNil(t, result)
			require.Equal(t, tc.requested, optionalStringValue(result.RequestedReasoningEffort))
			require.Equal(t, tc.sent, optionalStringValue(result.ReasoningEffort))
		})
	}
}
