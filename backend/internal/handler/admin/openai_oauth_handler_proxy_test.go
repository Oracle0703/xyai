//go:build unit

package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type proxyLookupFailureAdminService struct{ *stubAdminService }

func (proxyLookupFailureAdminService) GetProxy(context.Context, int64) (*service.Proxy, error) {
	return nil, service.ErrProxyNotFound
}

// 添加或重新授权账号时指定的代理查不到，必须报错，不能改走直连刷新令牌。
// 未注入 OAuth 服务：一旦继续往下刷新就会 panic。
func TestOpenAIRefreshToken_UnresolvedProxyIsRejected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewOpenAIOAuthHandler(nil, proxyLookupFailureAdminService{newStubAdminService()}, nil, nil)
	router := gin.New()
	router.POST("/openai/refresh-token", handler.RefreshToken)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/openai/refresh-token", strings.NewReader(`{"refresh_token":"rt","proxy_id":5}`))
	request.Header.Set("Content-Type", "application/json")

	require.NotPanics(t, func() { router.ServeHTTP(recorder, request) })
	require.Equal(t, http.StatusNotFound, recorder.Code)
}
