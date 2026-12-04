package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRiskControlAllowlistSurvivesLocalRuntimeUpdates(t *testing.T) {
	svc := &ContentModerationService{}
	pr := DefaultPromptRiskConfig()
	svc.runtimeSnapshot.Store(&contentModerationRuntimeSnapshot{
		allowlistedUsers: map[int64]struct{}{12: {}},
		config:           defaultContentModerationConfig(),
		promptRiskConfig: &pr,
	})
	raw, err := json.Marshal(pr)
	require.NoError(t, err)
	svc.replaceRuntimePromptRiskConfig(&pr, raw)
	require.Contains(t, svc.runtimeSnapshot.Load().allowlistedUsers, int64(12))
	svc.replaceRuntimeRiskControlEnabled(true)
	require.True(t, svc.runtimeSnapshot.Load().riskControlEnabled)
	require.Contains(t, svc.runtimeSnapshot.Load().allowlistedUsers, int64(12))
}

// 上游 0.2.27 排除账户与本地 Prompt Risk 的交叉合同（docs/features/codex-prompt-risk-filter-design-cn.md §5.1）：
// 已选账户命中排除集时整条 Check 放行，Prompt Risk 不评估；账户未知或为普通账户时照常拦截。
func TestExcludedAccountAlsoExemptsPromptRisk(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.KeywordBlockingMode = ContentModerationKeywordModeKeywordOnly
	cfg.ExcludedAccountIDs = []int64{101}
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)
	repo := &contentModerationRuntimeSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(rawCfg),
		SettingKeyPromptRiskConfig:        runtimeCacheTestPromptRiskConfig(t, "prompt-risk-hit"),
	}}
	svc := runtimeCacheTestService(repo, time.Minute)
	t.Cleanup(svc.Stop)

	for _, tc := range []struct {
		accountID   int64
		wantBlocked bool
	}{{0, true}, {202, true}, {101, false}} {
		input := runtimeCacheTestInput("prompt-risk-hit")
		input.AccountID = tc.accountID
		decision, err := svc.Check(context.Background(), input)
		require.NoError(t, err)
		require.Equal(t, tc.wantBlocked, decision.Blocked, "account %d", tc.accountID)
		if tc.wantBlocked {
			require.Equal(t, ContentModerationActionPromptRiskBlock, decision.Action)
		}
	}
}
