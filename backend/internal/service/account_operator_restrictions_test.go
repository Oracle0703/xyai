package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSubAdminUsageReadsDoNotClearRecoverableErrors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		restricted bool
		batch      bool
		wantClears int
	}{
		{name: "sub admin single read", restricted: true, wantClears: 0},
		{name: "sub admin batch read", restricted: true, batch: true, wantClears: 0},
		{name: "full admin single read keeps existing recovery", wantClears: 1},
		{name: "full admin batch read keeps existing recovery", batch: true, wantClears: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &usageErrorAccountRepo{stubOpenAIAccountRepo: stubOpenAIAccountRepo{accounts: []Account{{
				ID:           9,
				Platform:     PlatformGemini,
				Type:         AccountTypeOAuth,
				Status:       StatusError,
				ErrorMessage: "Token refresh failed: invalid_client",
				Credentials:  map[string]any{"oauth_type": "code_assist", "project_id": "project-a"},
			}}}}
			svc := &AccountUsageService{accountRepo: repo, usageLogRepo: &usageBatchLogRepoStub{}, geminiQuotaService: NewGeminiQuotaService(nil, nil), cache: NewUsageCache()}
			ctx := context.Background()
			if tc.restricted {
				ctx = WithSubAdminAccountRestrictions(ctx)
			}

			var err error
			if tc.batch {
				_, _, err = svc.GetUsageBatch(ctx, []int64{9}, false)
			} else {
				_, err = svc.GetUsage(ctx, 9)
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantClears, repo.clearCalls)
		})
	}
}

type usageRateLimitRepo struct {
	stubOpenAIAccountRepo
	clears int
}

func (r *usageRateLimitRepo) UpdateExtra(context.Context, int64, map[string]any) error { return nil }

func (r *usageRateLimitRepo) ClearAnthropicOAuthRateLimitIfObserved(context.Context, int64, time.Time, time.Time) (bool, error) {
	r.clears++
	return true, nil
}

type recoveredClaudeUsageFetcher struct{ ClaudeUsageFetcher }

func (recoveredClaudeUsageFetcher) FetchUsageWithOptions(context.Context, *ClaudeUsageFetchOptions) (*ClaudeUsageResponse, error) {
	var response ClaudeUsageResponse
	err := json.Unmarshal([]byte(`{"five_hour":{"utilization":1},"seven_day":{"utilization":1}}`), &response)
	return &response, err
}

// 上游在额度重置后，会借查看用量撤销账号限流。子管理员只能查看，不能因此恢复调度。
func TestSubAdminUsageReadsDoNotClearClaudeRateLimit(t *testing.T) {
	for _, tc := range []struct {
		name       string
		restricted bool
		wantClears int
	}{
		{name: "sub admin", restricted: true},
		{name: "full admin keeps upstream recovery", wantClears: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			limitedAt, resetAt := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
			repo := &usageRateLimitRepo{stubOpenAIAccountRepo: stubOpenAIAccountRepo{accounts: []Account{{
				ID: 9, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Status: StatusActive,
				RateLimitedAt: &limitedAt, RateLimitResetAt: &resetAt,
				Credentials: map[string]any{"access_token": "token"},
			}}}}
			svc := &AccountUsageService{accountRepo: repo, usageLogRepo: &usageBatchLogRepoStub{}, usageFetcher: recoveredClaudeUsageFetcher{}, cache: NewUsageCache()}
			ctx := context.Background()
			if tc.restricted {
				ctx = WithSubAdminAccountRestrictions(ctx)
			}

			_, err := svc.GetUsage(ctx, 9)
			require.NoError(t, err)
			require.Equal(t, tc.wantClears, repo.clears)
		})
	}
}
