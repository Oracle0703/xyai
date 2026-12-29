//go:build unit

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const astraCatalogGroupID int64 = 6301

func astraCatalogAccount(id int64, mapping map[string]any) Account {
	account := newCodexFallbackAPIKeyAccount(mapping)
	account.ID = id
	return account
}

func astraCatalogDefaults(body []byte) map[string]string {
	defaults := map[string]string{}
	for _, entry := range gjson.GetBytes(body, "models").Array() {
		defaults[entry.Get("slug").Str] = entry.Get("default_reasoning_level").Str
	}
	return defaults
}

// The advertised default comes back as an explicit choice. It must be accepted
// by the group and forwarded exactly like a request without an effort.
func TestAstraCatalogLevelMatchesUnspecified(t *testing.T) {
	levels := []string{"low", "medium", "high", "xhigh", "max"}
	rules := map[string][]ReasoningEffortMapping{
		"none":          nil,
		"group xhigh":   {{From: "max", To: "xhigh", MatchType: "exact", Model: astraEffortModel}},
		"deny high":     {{From: "high", To: "deny"}},
		"raise high":    {{From: "high", To: "max"}},
		"scoped denial": {{From: "medium", To: "deny", MatchType: "prefix", Model: "gpt-6.3"}},
	}
	for _, global := range levels {
		for _, ceiling := range append([]string{""}, levels...) {
			for _, action := range []string{"downgrade", "deny"} {
				for name, mappings := range rules {
					group := astraTestGroup(1, ceiling, mappings...)
					group.MaxReasoningEffortOverLimit = action
					level := astraCatalogLevel(group, astraEffortModel, global)
					if level == "" {
						require.NotContains(t, []string{"none", "group xhigh"}, name)
						continue
					}
					body := []byte(fmt.Sprintf(`{"model":%q,"reasoning":{"effort":%q}}`, astraEffortModel, level))
					_, _, err := ApplyOpenAIReasoningEffortPolicy(body, ceiling, mappings, action)
					require.NoError(t, err, "%s: global %s, ceiling %q, %s", name, global, ceiling, action)
					policy := openAIReasoningEffortPolicy{maxEffort: ceiling, overLimit: action, mappings: mappings, astraDefault: global}
					unspecified, err := normalizeAstraForTest(t, "", policy)
					require.NoError(t, err)
					explicit, err := normalizeAstraForTest(t, level, policy)
					require.NoError(t, err)
					require.Equal(t, unspecified, explicit, "%s: global %s, ceiling %q, %s", name, global, ceiling, action)
				}
			}
		}
	}
	require.Empty(t, astraCatalogLevel(astraTestGroup(1, "", astraOptOutRule), astraEffortModel, "high"))
	require.Empty(t, astraCatalogLevel(astraTestGroup(1, "minimal"), astraEffortModel, "high"))
	require.Empty(t, astraCatalogLevel(astraTestGroup(1, "", rules["deny high"]...), astraEffortModel, "high"))
}

func TestAstraCatalogDefaultFollowsLevelOnEveryPath(t *testing.T) {
	t.Setenv(astraDisableFileEnv, filepath.Join(t.TempDir(), "absent"))
	const other = "gpt-6.2-astra"
	live, err := json.Marshal(map[string]any{"models": []json.RawMessage{openai.CodexGPT63AstraMetadata, openai.CodexGPT62AstraMetadata}})
	require.NoError(t, err)
	mapped := []Account{astraCatalogAccount(1, map[string]any{astraEffortModel: astraEffortModel, other: other})}
	direct := []Account{astraCatalogAccount(1, nil)}

	type served struct {
		body []byte
		etag string
		hit  bool
	}
	fromResponse := func(response *OpenAIModelsResponse) served {
		return served{response.Body, response.ETag, response.NotModified}
	}
	gateway := func(settings *SettingService, accounts []Account) *OpenAIGatewayService {
		return &OpenAIGatewayService{settingService: settings, accountRepo: codexModelsVisibilityAccountRepo{
			byGroup: map[int64][]Account{astraCatalogGroupID: accounts},
		}}
	}
	merge := func(t *testing.T, settings *SettingService, group *Group, etag string) served {
		response := &OpenAIModelsResponse{Body: append([]byte(nil), live...), ETag: `"upstream"`, upstreamETag: `"upstream"`}
		require.NoError(t, gateway(settings, direct).MergeGroupConfiguredCodexModels(t.Context(), group, response, etag))
		return fromResponse(response)
	}
	paths := map[string]func(*testing.T, *SettingService, *Group, string) served{
		"live": merge,
		"pinned": func(t *testing.T, settings *SettingService, group *Group, etag string) served {
			group.CodexModelsManifestConfig = GroupCodexModelsManifestConfig{Enabled: true, AccountIDs: []int64{1}}
			return merge(t, settings, group, etag)
		},
		"configured": func(t *testing.T, settings *SettingService, group *Group, etag string) served {
			response, ok, err := gateway(settings, mapped).BuildGroupConfiguredCodexModelsManifest(t.Context(), group, etag)
			require.NoError(t, err)
			require.True(t, ok)
			return fromResponse(response)
		},
		"local fallback": func(t *testing.T, settings *SettingService, group *Group, etag string) served {
			response, ok, err := gateway(settings, mapped).BuildLocalCodexModelsFallbackManifest(t.Context(), group, etag)
			require.NoError(t, err)
			require.True(t, ok)
			return fromResponse(response)
		},
		"composite": func(t *testing.T, settings *SettingService, group *Group, etag string) served {
			group.Platform = PlatformComposite
			svc := &GatewayService{settingService: settings, accountRepo: gateway(nil, mapped).accountRepo}
			body, err := svc.BuildCodexModelsManifestForGroup(t.Context(), group, "", []string{astraEffortModel, other})
			require.NoError(t, err)
			tag := CodexModelsManifestETag(body)
			return served{body, tag, CodexModelsManifestETagMatches(etag, tag)}
		},
	}
	for name, serve := range paths {
		t.Run(name, func(t *testing.T) {
			medium := serve(t, astraLevelSettings("medium"), astraTestGroup(astraCatalogGroupID, ""), "")
			require.Equal(t, map[string]string{astraEffortModel: "medium", other: "low"}, pickAstraDefaults(medium.body, other))

			// Raising the global level changes the catalog and its ETag, so a
			// client holding the old one downloads it again.
			high := serve(t, astraLevelSettings("high"), astraTestGroup(astraCatalogGroupID, ""), medium.etag)
			require.False(t, high.hit)
			require.Equal(t, map[string]string{astraEffortModel: "high", other: "low"}, pickAstraDefaults(high.body, other))
			require.Equal(t, CodexModelsManifestETag(high.body), high.etag)
			require.True(t, serve(t, astraLevelSettings("high"), astraTestGroup(astraCatalogGroupID, ""), high.etag).hit)

			// A group with its own level ignores the global one. Its ceiling wins.
			rule := ReasoningEffortMapping{From: "max", To: "xhigh", MatchType: "exact", Model: astraEffortModel}
			for ceiling, want := range map[string]string{"": "xhigh", "medium": "medium"} {
				for _, global := range []string{"medium", "high"} {
					got := serve(t, astraLevelSettings(global), astraTestGroup(astraCatalogGroupID, ceiling, rule), "")
					require.Equal(t, want, pickAstraDefaults(got.body, other)[astraEffortModel])
				}
			}
			// Unrestricted groups keep the catalog's own default.
			got := serve(t, astraLevelSettings("high"), astraTestGroup(astraCatalogGroupID, "", astraOptOutRule), "")
			require.Equal(t, "low", pickAstraDefaults(got.body, other)[astraEffortModel])
			// So does every group without its own level while the global one is off.
			off := serve(t, astraLevelSettings("off"), astraTestGroup(astraCatalogGroupID, ""), medium.etag)
			require.False(t, off.hit)
			require.Equal(t, map[string]string{astraEffortModel: "low", other: "low"}, pickAstraDefaults(off.body, other))
			got = serve(t, astraLevelSettings("off"), astraTestGroup(astraCatalogGroupID, "", rule), "")
			require.Equal(t, "xhigh", pickAstraDefaults(got.body, other)[astraEffortModel])
		})
	}
	// A catalog that already carries the level keeps the upstream bytes and ETag.
	low := merge(t, astraLevelSettings("low"), astraTestGroup(astraCatalogGroupID, ""), "")
	require.Equal(t, live, low.body)
	require.Equal(t, `"upstream"`, low.etag)
}

func pickAstraDefaults(body []byte, other string) map[string]string {
	defaults := astraCatalogDefaults(body)
	return map[string]string{astraEffortModel: defaults[astraEffortModel], other: defaults[other]}
}

// Entries whose requests the Astra rule would not handle keep their bytes.
func TestAstraCatalogDefaultScope(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "disabled")
	t.Setenv(astraDisableFileEnv, marker)
	entry := func(slug string, levels ...string) []byte {
		supported := make([]map[string]string, 0, len(levels))
		for _, level := range levels {
			supported = append(supported, map[string]string{"effort": level})
		}
		body, err := json.Marshal(map[string]any{"models": []any{map[string]any{
			"slug": slug, "default_reasoning_level": "low", "supported_reasoning_levels": supported,
		}}})
		require.NoError(t, err)
		return body
	}
	direct := astraCatalogAccount(1, nil)
	elsewhere := astraCatalogAccount(2, map[string]any{astraEffortModel: "gpt-6.2-astra"})
	snapshot := astraCatalogAccount(3, map[string]any{astraEffortModel: "gpt-6.3-astra-2026-12-01"})
	unrelated := astraCatalogAccount(4, map[string]any{"gpt-6-sol": "gpt-6-sol"})
	otherPlatform := Account{ID: 5, Platform: PlatformAnthropic}
	channel := newTestChannelServiceForStats(t, &Channel{ID: 1, Status: StatusActive}, astraCatalogGroupID, PlatformOpenAI)
	cache, ok := channel.cache.Load().(*channelCache)
	require.True(t, ok)
	cache.mappingByGroupModel[channelModelKey{groupID: astraCatalogGroupID, platform: PlatformOpenAI, model: astraEffortModel}] = "gpt-6.2-astra"

	all := []string{"low", "medium", "high"}
	for _, tc := range []struct {
		name     string
		slug     string
		levels   []string
		platform string
		accounts []Account
		channels *ChannelService
		target   func(string) (string, bool)
		want     string
	}{
		{name: "direct", accounts: []Account{direct}, want: "high"},
		{name: "equivalent spelling", slug: "openai/GPT_6.3_Astra", accounts: []Account{direct}, want: "high"},
		{name: "dated target", accounts: []Account{snapshot}, want: "high"},
		{name: "accounts that never serve it", accounts: []Account{direct, unrelated, otherPlatform}, want: "high"},
		{name: "no account serves it", accounts: []Account{unrelated, otherPlatform}, want: "low"},
		{name: "account maps it elsewhere", accounts: []Account{elsewhere}, want: "low"},
		{name: "one of two maps it elsewhere", accounts: []Account{direct, elsewhere}, want: "low"},
		{name: "channel maps it elsewhere", accounts: []Account{direct}, channels: channel, want: "low"},
		{name: "route to Astra", platform: PlatformComposite, accounts: []Account{direct}, want: "high",
			target: func(string) (string, bool) { return astraEffortModel, true }},
		{name: "route elsewhere", platform: PlatformComposite, accounts: []Account{direct}, want: "low",
			target: func(string) (string, bool) { return "gpt-6-sol", true }},
		{name: "unresolved route", platform: PlatformComposite, accounts: []Account{direct}, want: "low",
			target: func(string) (string, bool) { return astraEffortModel, false }},
		{name: "other group platform", platform: PlatformAnthropic, accounts: []Account{direct}, want: "low"},
		{name: "effort suffix", slug: "gpt-6.3-astra-xhigh", accounts: []Account{direct}, want: "low"},
		{name: "dated snapshot", slug: "gpt-6.3-astra-2026-12-01", accounts: []Account{direct}, want: "low"},
		{name: "business alias", slug: "my-astra", accounts: []Account{direct}, want: "low"},
		{name: "level not offered", levels: []string{"low", "medium"}, accounts: []Account{direct}, want: "low"},
		{name: "no levels offered", levels: []string{}, accounts: []Account{direct}, want: "low"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.levels == nil {
				tc.levels = all
			}
			group := astraTestGroup(astraCatalogGroupID, "")
			group.Platform = firstNonEmpty(tc.platform, PlatformOpenAI)
			body := entry(firstNonEmpty(tc.slug, astraEffortModel), tc.levels...)
			catalog := astraCodexCatalog{group: group, accounts: tc.accounts, settings: astraLevelSettings("high"), channels: tc.channels, target: tc.target}
			out, changed, err := catalog.apply(context.Background(), body)
			require.NoError(t, err)
			require.Equal(t, tc.want == "high", changed)
			require.Equal(t, tc.want, gjson.GetBytes(out, "models.0.default_reasoning_level").Str)
			if !changed {
				require.Equal(t, body, out)
			}
		})
	}

	// The emergency switch restores the catalog together with the rule.
	catalog := astraCodexCatalog{group: astraTestGroup(astraCatalogGroupID, ""), accounts: []Account{direct}, settings: astraLevelSettings("high")}
	require.NoError(t, os.WriteFile(marker, nil, 0o600))
	_, changed, err := catalog.apply(t.Context(), entry(astraEffortModel, all...))
	require.NoError(t, err)
	require.False(t, changed)
}
