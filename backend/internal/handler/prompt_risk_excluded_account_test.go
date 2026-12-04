package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/securityaudit"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newPromptRiskExcludedAccountSuite(t *testing.T, excluded []int64) (*service.ContentModerationService, *securityaudit.Coordinator) {
	t.Helper()
	cfg := map[string]any{
		"enabled": true, "mode": "pre_block", "keyword_blocking_mode": "keyword_only",
		"all_groups": false, "group_ids": []int64{7},
	}
	if len(excluded) > 0 {
		cfg["excluded_account_ids"] = excluded
	}
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	pr := service.DefaultPromptRiskConfig()
	pr.Enabled = true
	pr.Mode = service.PromptRiskModeBlock
	pr.AllGroups = true
	pr.KeywordSets = []service.PromptRiskKeywordSet{{
		Level: service.PromptRiskLevelHigh, MatchMode: service.PromptRiskMatchContains, Score: 1.0,
		Keywords: []string{"prompt-risk-hit"},
	}}
	rawPR, err := json.Marshal(pr)
	require.NoError(t, err)

	settingRepo := &contentModerationHandlerSettingRepo{values: map[string]string{
		service.SettingKeyRiskControlEnabled:      "true",
		service.SettingKeyContentModerationConfig: string(rawCfg),
		service.SettingKeyPromptRiskConfig:        string(rawPR),
	}}
	modSvc := service.NewContentModerationService(settingRepo, &contentModerationHandlerTestRepo{}, nil, nil, nil, nil, nil, nil)
	t.Cleanup(modSvc.Stop)
	return modSvc, securityaudit.NewCoordinator(securityaudit.NewLegacyModerationAdapter(modSvc), nil)
}

// 上游 0.2.27 的排除账户把审计推迟到选号后；本地 Prompt Risk 随同一入口执行：
// 排除账户整条豁免，普通账户照常拦截，HTTP 与已绑定账户的 WS 后续轮结果一致。
func TestPromptRiskFollowsExcludedAccountGate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	groupID := int64(7)
	apiKey := &service.APIKey{ID: 11, GroupID: &groupID, Group: &service.Group{ID: groupID, Name: "OpenAI-VIP", Platform: "openai"}}
	subject := middleware2.AuthSubject{UserID: 99}
	chatBody := []byte(`{"messages":[{"role":"user","content":"please do prompt-risk-hit now"}]}`)
	wsBody := []byte(`{"type":"response.create","input":[{"role":"user","content":[{"type":"input_text","text":"please do prompt-risk-hit now"}]}]}`)
	writeErr := (&OpenAIGatewayHandler{}).openAISecurityAuditError
	newCtx := func() *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		return c
	}
	admit := func(c *gin.Context, svc *service.ContentModerationService, coord *securityaudit.Coordinator) bool {
		d := runSecurityAudit(c, nil, coord, svc, apiKey, subject, service.ContentModerationProtocolOpenAIChat, "gpt-5.4", chatBody, "http")
		return d == nil || d.AllowNextStage
	}

	// 未配置排除账户：不推迟，Prompt Risk 在选号前拦截。
	svc, coord := newPromptRiskExcludedAccountSuite(t, nil)
	require.False(t, admit(newCtx(), svc, coord))

	svc, coord = newPromptRiskExcludedAccountSuite(t, []int64{101})

	// 选中排除账户：放行；随后切到普通账户时补做并拦截。
	c := newCtx()
	require.True(t, admit(c, svc, coord), "存在排除账户且请求在审计范围内时推迟到选号后")
	require.False(t, rejectSelectedAccountIfModerated(c, 101, nil, writeErr))
	require.True(t, rejectSelectedAccountIfModerated(c, 202, nil, writeErr))

	// 直接选中普通账户：选号后拦截。
	c = newCtx()
	require.True(t, admit(c, svc, coord))
	require.True(t, rejectSelectedAccountIfModerated(c, 202, nil, writeErr))

	// WS 后续轮已绑定账户，不走推迟路径，结果必须与 HTTP 一致。
	wsTurn := func(accountID int64) bool {
		c := newCtx()
		c.Set(opsAccountIDKey, accountID)
		d := runSecurityAudit(c, nil, coord, svc, apiKey, subject, service.ContentModerationProtocolOpenAIResponses, "gpt-5.4", wsBody, "subsequent_turn")
		return d == nil || d.AllowNextStage
	}
	require.True(t, wsTurn(101))
	require.False(t, wsTurn(202))

	// 内容审核范围之外的分组不推迟（上游 ShouldDeferForAccountExclusion），Prompt Risk 仍在选号前执行。
	otherGroupID := int64(8)
	otherKey := &service.APIKey{ID: 12, GroupID: &otherGroupID, Group: &service.Group{ID: otherGroupID, Name: "Other", Platform: "openai"}}
	d := runSecurityAudit(newCtx(), nil, coord, svc, otherKey, subject, service.ContentModerationProtocolOpenAIChat, "gpt-5.4", chatBody, "http")
	require.NotNil(t, d)
	require.False(t, d.AllowNextStage)
}
