package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// Interactions 的 input 官方形态：字符串、单个 content、content 数组、step 数组，以及旧版 role turns。
// 工具结果和模型输出不是用户意图，既不能触发 Prompt Risk，也不能触发请求拦截。
func TestGeminiInteractionUserTextForPromptRiskAndIntercept(t *testing.T) {
	for _, tc := range []struct {
		name       string
		input      string
		wantNewest string
		wantFull   string
	}{
		{"string", `"hello"`, "hello", "hello"},
		{"single content", `{"type":"text","text":"hello"}`, "hello", "hello"},
		{"content array", `[{"type":"text","text":"a"},{"type":"text","text":"b"}]`, "a\nb", "a\nb"},
		{"user_input steps", `[
			{"type":"user_input","content":[{"type":"text","text":"old"}]},
			{"type":"thought","summary":[{"type":"text","text":"thinking"}]},
			{"type":"model_output","content":[{"type":"text","text":"answer"}]},
			{"type":"user_input","content":[{"type":"text","text":"new"}]}]`, "new", "old\nnew"},
		{"role turns", `[
			{"role":"user","content":"old"},
			{"role":"model","content":[{"type":"text","text":"answer"}]},
			{"role":"user","content":[{"type":"text","text":"new"}]}]`, "new", "old\nnew"},
		{"trailing tool result", `[
			{"type":"user_input","content":[{"type":"text","text":"ask"}]},
			{"type":"function_call","name":"f","arguments":{"text":"call"}},
			{"type":"function_result","name":"f","result":"tool output"}]`, "ask", "ask"},
		{"no user text", `[{"type":"system_input","content":[{"type":"text","text":"rules"}]}]`, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(`{"model":"gemini-3.7-flash","input":` + tc.input + `}`)
			require.Equal(t, tc.wantNewest, NewestGeminiInteractionUserText(gjson.GetBytes(body, "input")))
			// Prompt Risk 会归一化空白，各段以空格相连。
			require.Equal(t, strings.ReplaceAll(tc.wantNewest, "\n", " "), extractPromptRiskInput(ContentModerationProtocolGemini, body, "newest").Text)
			require.Equal(t, strings.ReplaceAll(tc.wantFull, "\n", " "), extractPromptRiskInput(ContentModerationProtocolGemini, body, "full").Text)
		})
	}
}

func TestPromptRiskBlocksGeminiInteractions(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.KeywordBlockingMode = ContentModerationKeywordModeKeywordOnly
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)
	svc := runtimeCacheTestService(&contentModerationRuntimeSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(rawCfg),
		SettingKeyPromptRiskConfig:        runtimeCacheTestPromptRiskConfig(t, "prompt-risk-hit"),
	}}, time.Minute)
	t.Cleanup(svc.Stop)

	for _, tc := range []struct {
		input       string
		wantBlocked bool
	}{
		{`"prompt-risk-hit"`, true},
		{`[{"type":"user_input","content":[{"type":"text","text":"prompt-risk-hit"}]}]`, true},
		{`[{"type":"user_input","content":[{"type":"text","text":"ok"}]},{"type":"function_result","result":"prompt-risk-hit"}]`, false},
	} {
		decision, err := svc.Check(context.Background(), ContentModerationCheckInput{
			Protocol: ContentModerationProtocolGemini,
			Endpoint: "/v1beta/interactions",
			Model:    "gemini-3.7-flash",
			Body:     []byte(`{"model":"gemini-3.7-flash","input":` + tc.input + `}`),
		})
		require.NoError(t, err)
		require.Equal(t, tc.wantBlocked, decision.Blocked, tc.input)
		if tc.wantBlocked {
			require.Equal(t, ContentModerationActionPromptRiskBlock, decision.Action)
		}
	}
}

func TestRequestInterceptScopeForGeminiInteractions(t *testing.T) {
	require.Equal(t, RequestInterceptScopeGemini, requestInterceptScopeFromEndpoint("/v1beta/interactions"))
	require.Equal(t, RequestInterceptScopeGemini, requestInterceptScopeFromEndpoint("/v1beta/interactions/"))
}

func TestTokenAnalysisSummaryReadsGeminiInteractionsUserText(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{"string", `"hello"`, "hello"},
		{"content array", `[{"type":"text","text":"hello"}]`, "hello"},
		{"steps", `[{"type":"user_input","content":[{"type":"text","text":"hello"}]},{"type":"model_output","content":[{"type":"text","text":"answer"}]}]`, "hello"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			summary, err := SummarizeTokenAnalysisRequest("/v1beta/interactions", []byte(`{"model":"gemini-3.7-flash","input":`+tc.input+`}`), 200)
			require.NoError(t, err)
			require.Equal(t, tc.want, summary.LastUserPreview)
			require.Equal(t, len([]rune(tc.want)), summary.UserChars)
		})
	}
}

// 本地定制：风控日志摘要保留 12000 字且不脱敏，便于复核原文。上游合并曾把两者静默改回
// 240/4000 字与脱敏（v0.2.31），这里锁定本地合同。
func TestContentModerationLogKeepsLocalExcerptContract(t *testing.T) {
	require.False(t, contentModerationRedactSecrets)
	const secret = "api_key=sk-abcdefghijklmnopqrstuvwxyz0123456789"
	long := secret + strings.Repeat("字", maxModerationInputExcerptRunes)
	svc := &ContentModerationService{}
	cfg := defaultContentModerationConfig()

	var excerpts []string
	for _, flagged := range []bool{false, true} {
		log := svc.buildLog(ContentModerationCheckInput{}, cfg, ContentModerationActionAllow, flagged, "", 0, nil, long, nil, nil, "")
		excerpts = append(excerpts, log.InputExcerpt)
	}
	excerpts = append(excerpts, svc.buildPromptRiskLog(ContentModerationCheckInput{}, ContentModerationActionPromptRiskBlock, true, "", 0, long, nil).InputExcerpt)
	for _, excerpt := range excerpts {
		require.Contains(t, excerpt, secret)
		require.GreaterOrEqual(t, len([]rune(excerpt)), 12000)
		require.LessOrEqual(t, len([]rune(excerpt)), 12003)
	}
	// 上游规则保留备用：打开开关后即按此脱敏。
	require.NotContains(t, applyContentModerationSecretRedaction(secret), "sk-abcdefghijklmnopqrstuvwxyz0123456789")
}
