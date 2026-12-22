//go:build unit

package handler

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// The primary Anthropic group maps the body before a non-Claude client falls
// back to Composite. Astra must use the original Messages preference.
func TestAstraMessagesGroupSwitch(t *testing.T) {
	const model = "gpt-6.3-astra"
	for _, tc := range []struct {
		name, original, mapped, want string
		pool                         bool
	}{
		{"single_preserve_low", "low", "high", "low", false},
		{"single_primary_opt_out", "max", "max", "medium", false},
		{"pool_primary_opt_out", "max", "max", "medium", true},
		{"single_ignore_mapped_low", "max", "low", "medium", false},
		{"pool_preserve_low", "low", "high", "low", true},
		{"pool_ignore_mapped_low", "high", "low", "medium", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ownership := service.CompositeModelOwnership{
				Matched: true, RequiredClaimStrength: service.CompositeClaimExplicit,
				TargetPlatform: service.PlatformOpenAI,
			}
			if tc.pool {
				ownership.TargetPlatform = ""
				ownership.CandidatePlatforms = []string{service.PlatformOpenAI, service.PlatformAnthropic}
			}
			account := poolOpenAIAccount(7301, 7102, 1)
			account.Credentials["model_mapping"] = map[string]any{model: model}
			account.Extra = map[string]any{"openai_responses_supported": false}
			h, primary, upstream, other := buildClaudeCodeFallbackCompositeHandler(t, true, ownership, []*service.Account{account})
			primary.ReasoningEffortMappings = []service.ReasoningEffortMapping{{From: tc.original, To: tc.mapped}}
			if tc.original == tc.mapped {
				primary.ReasoningEffortMappings[0].MatchType, primary.ReasoningEffortMappings[0].Model = "exact", model
			}
			body := fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"hi"}],"max_tokens":32,"output_config":{"effort":%q},"reasoning_effort":%q}`, model, tc.original, tc.mapped)
			c, rec := (&compositePoolMessagesHarness{group: primary}).newRequest(t, EndpointMessages, body)
			c.Request.Header.Set("User-Agent", "curl/8.0")
			h.Messages(c)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Empty(t, other.snapshot())
			calls := upstream.snapshot()
			require.Len(t, calls, 1)
			require.Equal(t, model, gjson.GetBytes(calls[0].Body, "model").Str)
			require.Equal(t, tc.want, gjson.GetBytes(calls[0].Body, "reasoning_effort").Str)
		})
	}
}
