//go:build unit

package service

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAstraSwitchHTTPWithoutRestart(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "off")
	t.Setenv(astraDisableFileEnv, marker)
	const request = `{"model":"gpt-6.3-astra","input":"hi","reasoning":{"effort":"max"}}`
	account := rawChatCompletionsTestAccount()
	upstream := &httpUpstreamRecorder{}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
	send := func(ctx context.Context, want string) {
		t.Helper()
		upstream.resp = grokAuditHTTPResponse("application/json", grokAuditResponsesJSON(astraEffortModel))
		body := []byte(request)
		got, err := svc.Forward(ctx, adaptiveProtocolTestContext("/v1/responses", body), account, body)
		require.NoError(t, err)
		require.Equal(t, want, gjson.GetBytes(upstream.lastBody, "reasoning.effort").Str)
		require.Equal(t, want, optionalStringValue(got.ReasoningEffort))
	}
	pin := func() context.Context {
		return WithAstraOriginalEffort(t.Context(), astraEffortModel, []byte(request), APIProtocolResponses)
	}
	before := pin()
	send(before, "medium")
	require.NoError(t, os.WriteFile(marker, nil, 0600))
	off := pin()
	send(off, "max")
	send(t.Context(), "max") // direct caller without a handler
	send(before, "medium")   // in-flight attempt still uses its own decision
	require.NoError(t, os.Remove(marker))
	send(off, "max")
	send(pin(), "medium")
}

func TestAstraSwitchOffRestoresHTTPBehavior(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "off")
	t.Setenv(astraDisableFileEnv, marker)
	require.NoError(t, os.WriteFile(marker, nil, 0600))

	// A local bypass must not disable the regular Chat default or remove the
	// model suffix. The pre-existing upstream validation must also run.
	account := rawChatCompletionsTestAccount()
	account.Extra = map[string]any{"openai_responses_supported": false}
	const model = "gpt-6.3-astra-max"
	recorder := &httpUpstreamRecorder{}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: recorder}
	svc.cfg.Gateway.OpenAIDefaultReasoningEffort = "high"
	for _, tc := range []struct{ model, want string }{{model, ""}, {astraEffortModel, "high"}} {
		recorder.resp = grokAuditHTTPResponse("application/json", grokAuditChatJSON(tc.model))
		body := []byte(`{"model":"` + tc.model + `","messages":[{"role":"user","content":"hi"}]}`)
		_, err := svc.ForwardAsChatCompletions(t.Context(), adaptiveProtocolTestContext("/v1/chat/completions", body), account, body, "", "")
		require.NoError(t, err)
		require.Equal(t, tc.model, gjson.GetBytes(recorder.lastBody, "model").Str)
		require.Equal(t, tc.want, gjson.GetBytes(recorder.lastBody, "reasoning_effort").Str)
	}
	body := []byte(`{"model":"gpt-6.3-astra-none","input":"hi"}`)
	c := adaptiveProtocolTestContext("/v1/responses", body)
	_, err := svc.Forward(t.Context(), c, account, body)
	require.ErrorContains(t, err, "does not support reasoning effort")
	require.Equal(t, http.StatusBadRequest, c.Writer.Status())
	require.Len(t, recorder.requests, 2)

	// Ordinary group ceilings continue to apply to the converted Messages body.
	account = rawGPT56ResponsesAPIKeyAccount(astraEffortModel, astraEffortModel)
	body = astraMessagesBody(`,"output_config":{"effort":"max"}`)
	ctx := WithAstraOriginalEffort(t.Context(), astraEffortModel, body, APIProtocolAnthropic)
	ctx = WithOpenAIReasoningEffortPolicyForMessages(ctx, body, "high", nil, "downgrade")
	recorder.resp = openAICompatSSECompletedResponse("resp_off", astraEffortModel)
	_, err = svc.ForwardAsAnthropic(ctx, adaptiveProtocolTestContext("/v1/messages", body), account, body, "", "")
	require.NoError(t, err)
	require.Equal(t, "high", gjson.GetBytes(recorder.lastBody, "reasoning.effort").Str)
}

func TestAstraSwitchInvalidMarkerBypasses(t *testing.T) {
	t.Setenv(astraDisableFileEnv, "relative-path")
	require.False(t, astraEffortEnabled())
}
