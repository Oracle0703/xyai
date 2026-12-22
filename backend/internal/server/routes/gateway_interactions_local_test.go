package routes

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// 归档与拦截各有路径白名单，路由挂了中间件不等于生效；这里走完整路由确认 Interactions 真正接入。
func TestGatewayRoutesGeminiInteractionsArchivedAndIntercepted(t *testing.T) {
	dir := t.TempDir()
	t.Cleanup(servermiddleware.CloseRequestArchiveWritersForTest)
	rulesFile := filepath.Join(dir, "rules.yaml")
	require.NoError(t, os.WriteFile(rulesFile, []byte(`
version: 1
rules:
  - id: greeting
    match: exact
    keywords: ["hi"]
    reply: "intercepted"
`), 0o600))
	archiveDir := filepath.Join(dir, "archive")
	cfg := &config.Config{
		RunMode: config.RunModeSimple,
		Gateway: config.GatewayConfig{
			MaxBodySize: 1024 * 1024,
			RequestArchive: config.GatewayRequestArchiveConfig{
				Enabled:              true,
				Dir:                  archiveDir,
				MaxRequestBodyBytes:  1024,
				MaxResponseBodyBytes: 1024,
				CaptureResponse:      true,
			},
			RequestIntercept: config.GatewayRequestInterceptConfig{Enabled: true, RulesFile: rulesFile},
		},
	}
	group := &service.Group{ID: 42, Status: service.StatusActive, Hydrated: true, Platform: service.PlatformGemini}
	user := &service.User{ID: 7, Role: service.RoleUser, Status: service.StatusActive}
	apiKey := &service.APIKey{
		ID: 100, UserID: user.ID, Key: "gemini-interactions-route-test-key", Status: service.StatusActive,
		User: user, GroupID: &group.ID, Group: group,
	}
	apiKeyService := service.NewAPIKeyService(&gatewayRoutesAPIKeyRepo{apiKey: apiKey}, nil, nil, nil, nil, nil, cfg)
	router := gin.New()
	RegisterGatewayRoutes(
		router,
		&handler.Handlers{Gateway: &handler.GatewayHandler{}, OpenAIGateway: &handler.OpenAIGatewayHandler{}},
		servermiddleware.NewAPIKeyAuthMiddleware(apiKeyService, nil, cfg),
		apiKeyService,
		nil,
		nil,
		nil,
		nil,
		cfg,
	)

	req := httptest.NewRequest(http.MethodPost, "/v1beta/interactions", strings.NewReader(`{"model":"gemini-3.7-flash","input":"hi"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey.Key)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"object":"interaction"`)
	require.Contains(t, w.Body.String(), "intercepted")
	records := readGatewayRouteArchiveRecords(t, archiveDir)
	require.Len(t, records, 2)
	require.Equal(t, "request", records[0]["event"])
	require.Equal(t, "response", records[1]["event"])
}
