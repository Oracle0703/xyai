package service

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	astraDisableFileEnv     = "SUB2API_ASTRA_EFFORT_DISABLE_FILE"
	defaultAstraDisableFile = "/etc/sub2api-astra-effort.disabled"
)

// Local emergency bypass. Only the operator controls the path. No database,
// admin API, polling worker or cache is required to turn the rule off.
// The atomic state suppresses repeated log messages; it never caches decisions.
var astraSwitchLogState atomic.Int32

func astraEffortEnabled() bool {
	path := strings.TrimSpace(os.Getenv(astraDisableFileEnv))
	if path == "" {
		if runtime.GOOS == "windows" {
			return true
		}
		path = defaultAstraDisableFile
	}
	const (
		active int32 = iota + 1
		disabled
		unavailable
	)
	state := int32(unavailable)
	if filepath.IsAbs(path) {
		_, err := os.Lstat(path) //nolint:gosec // G703: fixed path or operator-only absolute startup setting. No request input, content read or symlink follow.
		switch {
		case errors.Is(err, fs.ErrNotExist):
			state = active
		case err == nil:
			state = disabled
		}
	}
	if previous := astraSwitchLogState.Load(); previous != state && astraSwitchLogState.CompareAndSwap(previous, state) {
		logger.LegacyPrintf("service.openai_gateway", "[Astra] local effort rule enabled=%t marker_check_failed=%t", state == active, state == unavailable)
	}
	return state == active
}

type astraHTTPSwitchKey struct{}

// Decide once before group rewriting, including direct calls without a handler.
// The same request keeps its decision across account switches and compact retries.
func withAstraHTTPSwitch(ctx context.Context, model string) context.Context {
	if ctx.Value(astraHTTPSwitchKey{}) != nil || !isAstraEffortModel(model) {
		return ctx
	}
	return context.WithValue(ctx, astraHTTPSwitchKey{}, astraEffortEnabled())
}

type astraDefaultEffortKey struct{}

// Entry point of every public HTTP forwarder. It pins the instance-wide level
// for this attempt. An unrestricted group, by its own level or by the global one
// being off, takes the same path as the switched-off rule, scoped to this attempt
// only: the caller's context keeps the pinned switch, so a later group decides
// for itself.
func (s *OpenAIGatewayService) beginAstraHTTPAttempt(ctx context.Context, body []byte) context.Context {
	model := astraHTTPClientModel(ctx, body)
	if !isAstraEffortModel(model) {
		return ctx
	}
	ctx = withAstraHTTPSwitch(ctx, model)
	global := s.astraDefaultEffort(ctx)
	if astraUnrestricted(openAIHTTPReasoningPolicy(ctx, true).mappings, global) && !astraSuffixOnly(model, body) {
		return context.WithValue(ctx, astraHTTPSwitchKey{}, false)
	}
	return context.WithValue(ctx, astraDefaultEffortKey{}, global)
}

func (s *OpenAIGatewayService) astraDefaultEffort(ctx context.Context) string {
	if s == nil {
		return DefaultOpenAIAstraReasoningEffort
	}
	return s.settingService.GetOpenAIAstraReasoningEffort(ctx)
}

func astraHTTPPolicy(ctx context.Context) openAIReasoningEffortPolicy {
	policy := openAIHTTPReasoningPolicy(ctx, true)
	policy.astraDefault, _ = ctx.Value(astraDefaultEffortKey{}).(string)
	return policy
}

// A group sets its own level with a mapping from max that names Astra itself:
// max -> xhigh pins xhigh, max -> max lifts the rule for the whole group.
// All-model rules, wider patterns and denials never set a level.
func astraGroupLevel(mappings []ReasoningEffortMapping) string {
	named := make([]ReasoningEffortMapping, 0, 1)
	for _, rule := range mappings {
		if strings.EqualFold(strings.TrimSpace(rule.Model), astraEffortModel) {
			named = append(named, rule)
		}
	}
	rule, ok := selectReasoningEffortMapping(named, "max", astraEffortModel)
	if !ok {
		return ""
	}
	level := NormalizeMaxReasoningEffort(rule.To)
	if level == "minimal" {
		return "" // below the model's lowest level
	}
	return level
}

// A group's own level decides first, so a pinned group stays limited while the
// global level is off.
func astraUnrestricted(mappings []ReasoningEffortMapping, global string) bool {
	if level := astraGroupLevel(mappings); level != "" {
		return level == "max"
	}
	return global == OpenAIAstraReasoningEffortOff
}

// The upstream never reads a level from the model name, while usage and billing
// do. When a suffix is the only choice, an unrestricted group therefore keeps
// the rule for that attempt: its level is max, so the suffix is sent unchanged
// as an explicit effort. A -none or -minimal suffix has no level to send.
func astraSuffixOnly(model string, body []byte) bool {
	suffix, _ := astraModelChoice(model)
	if suffix == "" || astraClientEffort(body, "reasoning.effort", "") != "" {
		return false
	}
	_, ok := NormalizeOpenAIAstraReasoningEffort(suffix)
	return ok
}

// The group's own level is independent of the instance-wide one. With the global
// level off, only a suffix choice gets here, and nothing may lower it.
func (p openAIReasoningEffortPolicy) astraLevel() string {
	level := firstNonEmpty(astraGroupLevel(p.mappings), p.astraDefault, DefaultOpenAIAstraReasoningEffort)
	if level == OpenAIAstraReasoningEffortOff {
		return "max"
	}
	return level
}
