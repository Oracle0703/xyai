package service

import (
	"context"
	"fmt"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// astraCodexCatalog carries what decides the Astra default level that a group's
// Codex catalog advertises.
type astraCodexCatalog struct {
	group    *Group
	accounts []Account
	settings *SettingService
	channels *ChannelService
	// target resolves a composite route to the model an OpenAI account receives.
	// Nil keeps the public name.
	target func(slug string) (string, bool)
}

func (s *OpenAIGatewayService) astraCodexCatalog(group *Group, accounts []Account) astraCodexCatalog {
	catalog := astraCodexCatalog{group: group, accounts: accounts}
	if s != nil {
		catalog.settings, catalog.channels = s.settingService, s.channelService
	}
	return catalog
}

// apply sets default_reasoning_level of GPT-6.3 Astra to the level the gateway
// fills in for a request without one. Codex sends the catalog default as an
// explicit choice when the user never picked a level, so forwarding alone
// cannot make those users follow the configured level. Call it before the ETag
// is computed. An entry whose requests the Astra rule would not handle keeps
// its bytes.
func (a astraCodexCatalog) apply(ctx context.Context, body []byte) ([]byte, bool, error) {
	if a.group == nil || (a.group.Platform != PlatformOpenAI && a.group.Platform != PlatformComposite) {
		return body, false, nil
	}
	changed := false
	for i, entry := range gjson.GetBytes(body, "models").Array() {
		slug := entry.Get("slug").Str
		// A spelling with its own effort suffix already states a choice.
		if suffix, ok := astraModelChoice(slug); !ok || suffix != "" {
			continue
		}
		if !astraEffortEnabled() || !a.reachesAstra(ctx, slug) {
			continue
		}
		level := astraCatalogLevel(a.group, slug, a.settings.GetOpenAIAstraReasoningEffort(ctx))
		if level == "" || entry.Get("default_reasoning_level").Str == level || !catalogEntrySupportsEffort(entry, level) {
			continue
		}
		out, err := sjson.SetBytes(body, fmt.Sprintf("models.%d.default_reasoning_level", i), level)
		if err != nil {
			return nil, false, fmt.Errorf("set Astra default reasoning level: %w", err)
		}
		body, changed = out, true
	}
	return body, changed, nil
}

// reachesAstra reports whether every OpenAI account that can serve slug sends it
// to GPT-6.3 Astra. A default meant for Astra must not reach another model.
func (a astraCodexCatalog) reachesAstra(ctx context.Context, slug string) bool {
	model := slug
	if a.target != nil {
		var ok bool
		if model, ok = a.target(slug); !ok {
			return false
		}
	}
	if a.channels != nil {
		if lk, err := a.channels.lookupGroupChannel(ctx, a.group.ID); err == nil && lk != nil {
			model = resolveMappingForPlatform(lk, a.group.ID, PlatformOpenAI, model).MappedModel
		}
	}
	reached := false
	for i := range a.accounts {
		account := &a.accounts[i]
		if account.Platform != PlatformOpenAI || !account.IsModelSupported(model) {
			continue
		}
		if openai.GPT63ModelID(resolveOpenAIAccountUpstreamModelForRequest(account, model, false)) != astraEffortModel {
			return false
		}
		reached = true
	}
	return reached
}

// astraCatalogLevel returns "" when the catalog must keep its own default: the
// rule is lifted for the group, no level fits its ceiling, or the group would
// reject the level. A request without an effort is never rejected, but the same
// level advertised as a default comes back as an explicit choice.
func astraCatalogLevel(group *Group, slug, global string) string {
	policy := openAIReasoningEffortPolicy{
		maxEffort: group.MaxReasoningEffort, overLimit: group.MaxReasoningEffortOverLimit,
		mappings: group.ReasoningEffortMappings, astraDefault: global,
	}
	max := NormalizeMaxReasoningEffort(policy.maxEffort)
	if max == "minimal" || astraUnrestricted(policy.mappings, global) {
		return ""
	}
	level := policy.astraLevel()
	if max != "" {
		level = lowerReasoningEffort(level, max)
	}
	if checkAstraDeclaration(level, policy, slug, astraEffortModel) != nil {
		return ""
	}
	return level
}

func catalogEntrySupportsEffort(entry gjson.Result, level string) bool {
	for _, supported := range entry.Get("supported_reasoning_levels").Array() {
		if supported.Get("effort").Str == level {
			return true
		}
	}
	return false
}
