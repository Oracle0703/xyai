package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestRequestArchiveCapturesGeminiInteractionsUsage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name        string
		contentType string
		response    string
	}{
		{"json", "application/json", `{"id":"i1","object":"interaction","status":"completed","usage":{"total_input_tokens":7,"total_output_tokens":3,"total_tokens":10}}`},
		{"sse", "text/event-stream", "event: interaction.created\ndata: {\"event_type\":\"interaction.created\",\"interaction\":{\"id\":\"i1\"}}\n\n" +
			"event: interaction.completed\ndata: {\"event_type\":\"interaction.completed\",\"interaction\":{\"id\":\"i1\",\"usage\":{\"total_input_tokens\":7,\"total_output_tokens\":3,\"total_tokens\":10}}}\n\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			router := gin.New()
			router.Use(useRequestArchive(t, config.GatewayRequestArchiveConfig{
				Enabled:              true,
				Dir:                  dir,
				MaxRequestBodyBytes:  1024,
				MaxResponseBodyBytes: 1024,
				CaptureResponse:      true,
			}))
			router.POST("/v1beta/interactions", func(c *gin.Context) {
				c.Data(http.StatusOK, tc.contentType, []byte(tc.response))
			})

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1beta/interactions", strings.NewReader(`{"model":"gemini-3.7-flash","input":"hello"}`)))

			require.Equal(t, http.StatusOK, w.Code)
			records := readArchiveRecords(t, dir, 2)
			require.Equal(t, "request", records[0]["event"])
			usage, ok := records[1]["usage"].(map[string]any)
			require.True(t, ok, "%v", records[1])
			require.Equal(t, float64(7), usage["total_input_tokens"])
			require.Equal(t, float64(3), usage["total_output_tokens"])
		})
	}
}

func newInteractionsInterceptRouter(t *testing.T, called *bool) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestIntercept(config.GatewayRequestInterceptConfig{
		Enabled: true,
		RulesFile: writeInterceptRules(t, `
version: 1
rules:
  - id: interactions
    match: contains
    keywords: ["intercept-test"]
    reply: "interactions intercepted"
`),
	}))
	router.POST("/v1beta/interactions", func(c *gin.Context) {
		*called = true
		c.JSON(http.StatusOK, gin.H{"upstream": true})
	})
	return router
}

func TestRequestInterceptGeminiInteractionsReturnsInteraction(t *testing.T) {
	called := false
	router := newInteractionsInterceptRouter(t, &called)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1beta/interactions",
		strings.NewReader(`{"model":"models/gemini-3.7-flash","input":[{"type":"user_input","content":[{"type":"text","text":"please intercept-test"}]}]}`)))

	require.False(t, called)
	require.Equal(t, http.StatusOK, w.Code)
	body := gjson.ParseBytes(w.Body.Bytes())
	require.Equal(t, "interaction", body.Get("object").String())
	require.Equal(t, "completed", body.Get("status").String())
	require.Equal(t, "gemini-3.7-flash", body.Get("model").String())
	require.Equal(t, "model_output", body.Get("steps.0.type").String())
	require.Equal(t, "interactions intercepted", body.Get("steps.0.content.0.text").String())
	require.True(t, body.Get("usage.total_tokens").Exists())
}

func TestRequestInterceptGeminiInteractionsStreamEvents(t *testing.T) {
	called := false
	router := newInteractionsInterceptRouter(t, &called)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1beta/interactions",
		strings.NewReader(`{"model":"gemini-3.7-flash","input":"intercept-test","stream":true}`)))

	require.False(t, called)
	require.Contains(t, w.Header().Get("Content-Type"), "text/event-stream")
	var events []string
	text, name := "", ""
	for _, line := range strings.Split(w.Body.String(), "\n") {
		if v, ok := strings.CutPrefix(line, "event: "); ok {
			name = v
			events = append(events, v)
		}
		if v, ok := strings.CutPrefix(line, "data: "); ok {
			require.True(t, json.Valid([]byte(v)), v)
			require.Equal(t, name, gjson.Get(v, "event_type").String())
			text += gjson.Get(v, "delta.text").String()
		}
	}
	require.Equal(t, []string{"interaction.created", "step.start", "step.delta", "step.stop", "interaction.completed"}, events)
	require.Equal(t, "interactions intercepted", text)
	require.NotContains(t, w.Body.String(), "[DONE]")
}

// 只有最新一轮用户输入参与匹配：历史轮次、模型输出和工具结果里出现关键词都要放行。
func TestRequestInterceptGeminiInteractionsIgnoresNonUserText(t *testing.T) {
	for _, input := range []string{
		`"hello"`,
		`[{"type":"user_input","content":[{"type":"text","text":"ok"}]},{"type":"function_result","result":"intercept-test"}]`,
		`[{"type":"user_input","content":[{"type":"text","text":"intercept-test"}]},{"type":"model_output","content":[{"type":"text","text":"intercept-test"}]},{"type":"user_input","content":[{"type":"text","text":"ok"}]}]`,
	} {
		called := false
		router := newInteractionsInterceptRouter(t, &called)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1beta/interactions", strings.NewReader(`{"model":"gemini-3.7-flash","input":`+input+`}`)))
		require.True(t, called, input)
	}
}
