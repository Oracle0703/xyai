package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// Losing the handler mapping in a merge would keep every save successful while
// the level never changes.
func TestAstraLevelSettingHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &settingHandlerRepoStub{values: map[string]string{service.SettingKeyPromoCodeEnabled: "true"}}
	svc := service.NewSettingService(repo, &config.Config{Default: config.DefaultConfig{UserConcurrency: 5}})
	handler := NewSettingHandler(svc, nil, nil, nil, nil, nil, nil)
	for _, tc := range []struct {
		body, want string
		status     int
	}{
		{body: `{"openai_astra_reasoning_effort":"high"}`, want: "high", status: http.StatusOK},
		{body: `{"site_name":"x"}`, want: "high", status: http.StatusOK},
		{body: `{"openai_astra_reasoning_effort":"minimal"}`, want: "high", status: http.StatusBadRequest},
		{body: `{"openai_astra_reasoning_effort":"off"}`, want: "off", status: http.StatusOK},
		{body: `{"site_name":"y"}`, want: "off", status: http.StatusOK},
		{body: `{"openai_astra_reasoning_effort":""}`, want: "medium", status: http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings", strings.NewReader(tc.body))
		c.Request.Header.Set("Content-Type", "application/json")
		handler.UpdateSettings(c)
		require.Equal(t, tc.status, rec.Code, tc.body)
		require.Equal(t, tc.want, repo.values[service.SettingKeyOpenAIAstraReasoningEffort], tc.body)
		require.Equal(t, tc.want, svc.GetOpenAIAstraReasoningEffort(t.Context()), tc.body)
		if tc.status == http.StatusOK {
			require.Equal(t, tc.want, gjson.Get(rec.Body.String(), "data.openai_astra_reasoning_effort").String(), tc.body)
		}
	}
}
