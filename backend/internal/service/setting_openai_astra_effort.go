package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
)

// DefaultOpenAIAstraReasoningEffort is the level used until an administrator
// changes SettingKeyOpenAIAstraReasoningEffort.
const DefaultOpenAIAstraReasoningEffort = "medium"

// OpenAIAstraReasoningEffortOff lifts the local rule for every group without its
// own level. It is not a level: "max" still fills in requests without a choice.
const OpenAIAstraReasoningEffortOff = "off"

const (
	openAIAstraEffortCacheTTL  = 60 * time.Second
	openAIAstraEffortErrorTTL  = 5 * time.Second
	openAIAstraEffortDBTimeout = 5 * time.Second
)

type cachedOpenAIAstraEffort struct {
	value     string
	expiresAt time.Time
}

// NormalizeOpenAIAstraReasoningEffort resolves an empty value to the default.
// GPT-6.3 Astra has no level below low, so minimal and unknown values fail.
func NormalizeOpenAIAstraReasoningEffort(raw string) (string, bool) {
	if raw == "" {
		return DefaultOpenAIAstraReasoningEffort, true
	}
	if strings.EqualFold(strings.TrimSpace(raw), OpenAIAstraReasoningEffortOff) {
		return OpenAIAstraReasoningEffortOff, true
	}
	value := NormalizeMaxReasoningEffort(raw)
	return value, value != "" && value != "minimal"
}

func openAIAstraReasoningEffortOrDefault(raw string) string {
	if value, ok := NormalizeOpenAIAstraReasoningEffort(raw); ok {
		return value
	}
	return DefaultOpenAIAstraReasoningEffort
}

// GetOpenAIAstraReasoningEffort returns the instance-wide Astra level, or
// OpenAIAstraReasoningEffortOff. It is never empty. Saving
// applies at once on this instance and within the cache TTL on others.
func (s *SettingService) GetOpenAIAstraReasoningEffort(ctx context.Context) string {
	if s == nil || s.settingRepo == nil {
		return DefaultOpenAIAstraReasoningEffort
	}
	if cached := s.openAIAstraEffortCache.Load(); cached != nil && time.Now().Before(cached.expiresAt) {
		return cached.value
	}
	result, _, _ := s.openAIAstraEffortSF.Do(SettingKeyOpenAIAstraReasoningEffort, func() (any, error) {
		previous := s.openAIAstraEffortCache.Load()
		if previous != nil && time.Now().Before(previous.expiresAt) {
			return previous.value, nil
		}
		if ctx == nil {
			ctx = context.Background()
		}
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), openAIAstraEffortDBTimeout)
		defer cancel()
		raw, err := s.settingRepo.GetValue(dbCtx, SettingKeyOpenAIAstraReasoningEffort)
		next := &cachedOpenAIAstraEffort{value: openAIAstraReasoningEffortOrDefault(raw), expiresAt: time.Now().Add(openAIAstraEffortCacheTTL)}
		if err != nil && !errors.Is(err, ErrSettingNotFound) {
			slog.Warn("failed to get openai astra reasoning effort setting", "error", err)
			// Keep the last known level: a database blip must not change cost.
			next = &cachedOpenAIAstraEffort{value: DefaultOpenAIAstraReasoningEffort, expiresAt: time.Now().Add(openAIAstraEffortErrorTTL)}
			if previous != nil {
				next.value = previous.value
			}
		}
		// A save may land between the read and here. Never overwrite it.
		if !s.openAIAstraEffortCache.CompareAndSwap(previous, next) {
			if saved := s.openAIAstraEffortCache.Load(); saved != nil {
				return saved.value, nil
			}
		}
		return next.value, nil
	})
	if value, ok := result.(string); ok && value != "" {
		return value
	}
	return DefaultOpenAIAstraReasoningEffort
}

func (s *SettingService) storeOpenAIAstraReasoningEffort(value string) {
	s.openAIAstraEffortCache.Store(&cachedOpenAIAstraEffort{
		value: openAIAstraReasoningEffortOrDefault(value), expiresAt: time.Now().Add(openAIAstraEffortCacheTTL),
	})
}
