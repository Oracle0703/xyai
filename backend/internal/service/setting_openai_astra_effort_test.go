//go:build unit

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	"github.com/stretchr/testify/require"
)

type failingAstraSettingRepo struct {
	*gatewayTTLSettingRepo
	err       error
	getAllErr error
	hook      func()
}

func (r *failingAstraSettingRepo) GetAll(ctx context.Context) (map[string]string, error) {
	if r.getAllErr != nil {
		return nil, r.getAllErr
	}
	return r.gatewayTTLSettingRepo.GetAll(ctx)
}

func (r *failingAstraSettingRepo) GetValue(ctx context.Context, key string) (string, error) {
	value, err := r.gatewayTTLSettingRepo.GetValue(ctx, key)
	if r.hook != nil {
		r.hook()
	}
	if r.err != nil {
		return "", r.err
	}
	return value, err
}

func TestAstraLevelSetting(t *testing.T) {
	require.Equal(t, "medium", (*SettingService)(nil).GetOpenAIAstraReasoningEffort(t.Context()))
	for raw, want := range map[string]string{"": "medium", "low": "low", " HIGH ": "high", "x-high": "xhigh", "max": "max", "off": "off", " OFF ": "off", "minimal": "medium", "none": "medium", "bogus": "medium"} {
		require.Equal(t, want, astraLevelSettings(raw).GetOpenAIAstraReasoningEffort(t.Context()), raw)
	}
	for _, raw := range []string{"minimal", "none", "deny", "bogus"} {
		_, ok := NormalizeOpenAIAstraReasoningEffort(raw)
		require.False(t, ok, raw)
	}

	// Reading and saving settings also refresh process-wide caches. Leave them
	// expired so that later tests load their own values.
	grok := xai.RuntimeModelMappingOptions()
	t.Cleanup(func() {
		xai.SetRuntimeModelMappingOptions(grok)
		versionBoundsCache.Store(&cachedVersionBounds{})
		backendModeCache.Store(&cachedBackendMode{})
		gatewayForwardingCache.Store(&cachedGatewayForwardingSettings{})
		accountSchedulingThresholdsCache.Store(&cachedAccountSchedulingThresholds{})
		resetOpenAIAdvancedSchedulerSettingCacheForTest()
	})

	// Saving through the settings page applies on the next request.
	repo := &failingAstraSettingRepo{gatewayTTLSettingRepo: &gatewayTTLSettingRepo{data: map[string]string{}}}
	svc := NewSettingService(repo, &config.Config{})
	require.Equal(t, "medium", svc.GetOpenAIAstraReasoningEffort(t.Context()))
	settings, err := svc.GetAllSettings(t.Context())
	require.NoError(t, err)
	require.Equal(t, "medium", settings.OpenAIAstraReasoningEffort)
	settings.OpenAIAstraReasoningEffort = "xhigh"
	require.NoError(t, svc.UpdateSettings(t.Context(), settings))
	require.Equal(t, "xhigh", repo.data[SettingKeyOpenAIAstraReasoningEffort])
	require.Equal(t, "xhigh", svc.GetOpenAIAstraReasoningEffort(t.Context()))

	// The write landed but reading it back failed: the old level must not stay.
	repo.getAllErr = errors.New("db down")
	settings.OpenAIAstraReasoningEffort = "low"
	require.NoError(t, svc.UpdateSettingsOmitting(t.Context(), settings, OmittedSettingKeys{SettingKeySiteName: {}}))
	require.Equal(t, "low", repo.data[SettingKeyOpenAIAstraReasoningEffort])
	require.Equal(t, "low", svc.GetOpenAIAstraReasoningEffort(t.Context()))
	repo.getAllErr = nil
	settings.OpenAIAstraReasoningEffort = "xhigh"
	require.NoError(t, svc.UpdateSettings(t.Context(), settings))

	expire := func() {
		cached := *svc.openAIAstraEffortCache.Load()
		cached.expiresAt = time.Now().Add(-time.Second)
		svc.openAIAstraEffortCache.Store(&cached)
	}
	// Another instance's change arrives once the cache expires.
	repo.data[SettingKeyOpenAIAstraReasoningEffort] = "high"
	require.Equal(t, "xhigh", svc.GetOpenAIAstraReasoningEffort(t.Context()))
	expire()
	require.Equal(t, "high", svc.GetOpenAIAstraReasoningEffort(t.Context()))
	// A database error keeps the last level instead of falling back to medium.
	expire()
	repo.err = errors.New("db down")
	require.Equal(t, "high", svc.GetOpenAIAstraReasoningEffort(t.Context()))
	// A save during a refresh wins over the value read before it.
	expire()
	repo.err = nil
	repo.hook = func() { svc.storeOpenAIAstraReasoningEffort("low") }
	require.Equal(t, "low", svc.GetOpenAIAstraReasoningEffort(t.Context()))
	repo.hook = nil
	require.Equal(t, "low", svc.GetOpenAIAstraReasoningEffort(t.Context()))
}
