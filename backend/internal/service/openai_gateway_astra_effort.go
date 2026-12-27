package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const astraEffortModel = "gpt-6.3-astra"

var errAstraIncompatibleLimit = errors.New("gpt-6.3-astra requires at least low reasoning effort; this group's minimal limit is incompatible")

// Match only known public spellings, never arbitrary provider prefixes,
// dated snapshots, compact IDs or a business alias mapped to Astra.
func astraModelChoice(model string) (suffix string, matched bool) {
	if !strings.Contains(model, "6.3") {
		return "", false
	}
	if prefix, rest, ok := strings.Cut(strings.TrimSpace(model), "/"); ok &&
		(!strings.EqualFold(prefix, "openai") || strings.Contains(rest, "/")) {
		return "", false
	}
	canonical := openai.CanonicalizeOpenAIModelAliasSpelling(model)
	if canonical == astraEffortModel {
		return "", true
	}
	if suffix, ok := strings.CutPrefix(canonical, astraEffortModel+"-"); ok && isOpenAIGPT6EffortSuffix(suffix) {
		return suffix, true
	}
	return "", false
}

func isAstraEffortModel(model string) bool {
	_, ok := astraModelChoice(model)
	return ok
}

// Strip the effort suffix only after account mapping and policy checks.
func astraWireModel(model string) string {
	if suffix, _ := astraModelChoice(model); suffix != "" {
		return astraEffortModel
	}
	return model
}

// Routing must see the user's original name (including any suffix). Only
// after mapping do we consume that suffix and send an explicit wire effort.
func astraHTTPWire(ctx context.Context, account *Account, body []byte, model string) (string, []byte) {
	if openai.GPT63ModelID(model) == "" || !isAstraRequest(account, astraHTTPClientModel(ctx, body)) {
		return model, body
	}
	model = astraWireModel(model)
	// The raw validator also rejects -none/-minimal on unhandled aliases.
	// Validate the resolved choice without changing the input used for routing.
	if suffix, _ := astraModelChoice(gjson.GetBytes(body, "model").Str); suffix == "none" || suffix == "minimal" {
		return model, ReplaceModelInBody(body, model)
	}
	return model, body
}

func isAstraRequest(account *Account, clientModel string) bool {
	return account != nil && account.Platform == PlatformOpenAI && isAstraEffortModel(clientModel)
}

// Composite can rewrite the model before the handler, and channels can change
// it again before account selection. Prefer the original public ID. The
// bypass hides it only from this local policy, never from routing or usage.
func astraHTTPClientModel(ctx context.Context, body []byte) string {
	if enabled, pinned := ctx.Value(astraHTTPSwitchKey{}).(bool); pinned && !enabled {
		return ""
	}
	if model, ok := RequestedPublicModelFromContext(ctx); ok {
		return model
	}
	if model, _ := ctx.Value(ctxkey.Model).(string); model != "" {
		return model
	}
	return gjson.GetBytes(body, "model").String()
}

func (s *OpenAIGatewayService) astraHTTPUpstream(ctx context.Context, c *gin.Context, account *Account, body []byte, protocol, defaultMappedModel string) string {
	if !isAstraRequest(account, astraHTTPClientModel(ctx, body)) {
		return ""
	}
	model := gjson.GetBytes(body, "model").String()
	var upstream string
	switch protocol {
	case APIProtocolResponses:
		upstream = s.initialOpenAIResponsesModel(c, account, model)
	case APIProtocolAnthropic:
		req := apicompat.AnthropicRequest{Model: model}
		applyOpenAICompatModelNormalization(&req)
		upstream = normalizeOpenAIModelForUpstream(account, resolveOpenAIForwardModel(account, req.Model, defaultMappedModel))
	default:
		upstream = resolveMappedUpstreamModel(account, body, defaultMappedModel)
	}
	if openai.GPT63ModelID(upstream) != astraEffortModel {
		return ""
	}
	return upstream
}

func (s *OpenAIGatewayService) prepareOpenAIHTTPEffort(ctx context.Context, c *gin.Context, account *Account, body []byte, protocol, defaultMappedModel string) ([]byte, *string, error) {
	if s.astraHTTPUpstream(ctx, c, account, body, protocol, defaultMappedModel) == "" {
		return s.prepareGrokAutoHTTPEffort(ctx, c, account, body, protocol, defaultMappedModel)
	}
	path := "reasoning.effort"
	if protocol == APIProtocolChatCompletions && (gjson.GetBytes(body, "messages").Exists() || !gjson.GetBytes(body, "input").Exists()) {
		path = "reasoning_effort"
	}
	raw, policy := astraOriginalEffort(ctx, body, path), astraHTTPPolicy(ctx)
	if err := checkAstraAliasPolicy(astraHTTPClientModel(ctx, body), raw, policy); err != nil {
		writeOpenAIReasoningEffortPolicyDeniedResponse(c, err)
		return body, nil, err
	}
	out, requested, err := normalizeAstraEffort(body, path, raw, policy)
	if IsReasoningEffortPolicyDenied(err) {
		writeOpenAIReasoningEffortPolicyDeniedResponse(c, err)
	}
	return out, requested, err
}

// The ordinary ingress policy checks explicit fields, not model suffixes.
// A spelling of the public ID also observes denials scoped to its base ID.
func checkAstraAliasPolicy(model, raw string, policy openAIReasoningEffortPolicy) error {
	if raw == "" || strings.EqualFold(strings.TrimSpace(model), astraEffortModel) {
		return nil
	}
	return checkAstraDeclaration(raw, policy, model, astraEffortModel)
}

// Evaluate limits in the protocol's normal scope. Additional names contribute
// scoped denials only: never chain mappings or reapply a global default.
func checkAstraDeclaration(raw string, policy openAIReasoningEffortPolicy, model string, aliases ...string) error {
	if raw == "" {
		return nil
	}
	for _, alias := range aliases {
		if alias == model {
			continue
		}
		rule, ok := selectReasoningEffortMapping(policy.mappings, raw, alias)
		if ok && rule.Model != "" && isReasoningEffortMappingDeny(rule.To) {
			return &ReasoningEffortMappingDeniedError{Requested: raw}
		}
	}
	max := NormalizeMaxReasoningEffort(policy.maxEffort)
	rank, _ := reasoningEffortRank(max)
	deny := NormalizeMaxReasoningEffortOverLimit(policy.overLimit) == ReasoningEffortOverLimitDeny
	_, err := evaluateReasoningEffort(raw, model, policy.mappings, max, rank, deny)
	return err
}

// Messages normally checks the converted model. After a group switch, preserve
// denials on both the incoming declaration and the original client choice.
func prepareAstraMessagesEffort(ctx context.Context, body []byte, upstreamModel string) ([]byte, *string, error) {
	policy := astraHTTPPolicy(ctx)
	const path = "output_config.effort"
	raw := astraOriginalEffort(ctx, body, path)
	declared := astraRequestedEffort(body, path)
	client := astraHTTPClientModel(ctx, body)
	check := func(choice string) error {
		return checkAstraDeclaration(choice, policy, upstreamModel, client, astraEffortModel)
	}
	err := check(raw)
	if declared != raw {
		// A mapping denial takes precedence over a generic ceiling message.
		var mappingDenied *ReasoningEffortMappingDeniedError
		if current := check(declared); err == nil || errors.As(current, &mappingDenied) {
			err = current
		}
	}
	if err != nil {
		return body, nil, err
	}
	return normalizeAstraEffort(body, path, raw, policy)
}

func (s *OpenAIGatewayService) forwardAstraMessages(ctx context.Context, c *gin.Context, account *Account, body []byte, promptCacheKey, defaultMappedModel, upstreamModel string) (*OpenAIForwardResult, error) {
	out, requested, err := prepareAstraMessagesEffort(ctx, body, upstreamModel)
	if err != nil {
		if IsReasoningEffortPolicyDenied(err) {
			MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
			writeAnthropicError(c, http.StatusForbidden, "forbidden_error", err.Error())
		}
		return nil, err
	}
	ctx = WithOpenAIReasoningEffortPolicy(ctx, "", nil, "")
	result, err := s.forwardAsAnthropic(ctx, c, account, out, promptCacheKey, defaultMappedModel)
	if result != nil {
		result.RequestedReasoningEffort = requested
	}
	return result, err
}

// Keep the pre-policy selection when the group downgrades persistent mode
// before the actual account is known. Do not alter other models' usage fields.
type astraOriginalEffortKey struct{}
type astraMessagesPolicyKey struct{}

func WithAstraOriginalEffort(ctx context.Context, model string, body []byte, protocol string) context.Context {
	if public, ok := RequestedPublicModelFromContext(ctx); ok {
		model = public
	}
	ctx = withAstraHTTPSwitch(ctx, model)
	if enabled, _ := ctx.Value(astraHTTPSwitchKey{}).(bool); !enabled || ctx.Value(astraOriginalEffortKey{}) != nil {
		return ctx
	}
	path := "reasoning.effort"
	if protocol == APIProtocolAnthropic {
		path = "output_config.effort"
	} else if protocol == APIProtocolChatCompletions && gjson.GetBytes(body, "messages").Exists() {
		path = "reasoning_effort"
	}
	return context.WithValue(ctx, astraOriginalEffortKey{}, astraClientEffort(body, path, model))
}

func astraOriginalEffort(ctx context.Context, body []byte, path string) string {
	if raw, ok := ctx.Value(astraOriginalEffortKey{}).(string); ok {
		return raw
	}
	if requested := RequestedReasoningEffortFromContext(ctx); requested != nil && path != "output_config.effort" {
		return *requested
	}
	return astraClientEffort(body, path, astraHTTPClientModel(ctx, body))
}

func astraRequestedEffort(body []byte, path string) string {
	return astraClientEffort(body, path, gjson.GetBytes(body, "model").Str)
}

// Return canonical constants, not slices of possibly large replay buffers.
func canonicalAstraChoice(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "disabled") {
		return "disabled"
	}
	return normalizeReasoningEffortMappingSource(raw)
}

func astraClientEffort(body []byte, path, clientModel string) string {
	root := parseRawJSONView(body)
	if path == "output_config.effort" {
		if root.Get("thinking.type").Str == "disabled" {
			return "none"
		}
		if raw := strings.TrimSpace(root.Get(path).Str); raw != "" {
			return canonicalAstraChoice(raw)
		}
	}
	if _, update := latestReasoningEffortUpdate(body, astraEffortModel); update != "" {
		return canonicalAstraChoice(update)
	}
	if root.Get("reasoning.experimental.persistent").IsObject() {
		return "persistent"
	}
	if root.Get("thinking.type").Str == "disabled" {
		return "none"
	}
	if raw := firstNonEmpty(root.Get(path).Str, root.Get("reasoning.effort").Str, root.Get("reasoning_effort").Str, root.Get("output_config.effort").Str); raw != "" {
		return canonicalAstraChoice(raw)
	}
	suffix, _ := astraModelChoice(clientModel)
	return canonicalAstraChoice(suffix)
}

func normalizeAstraEffort(payload []byte, path, raw string, policy openAIReasoningEffortPolicy) ([]byte, *string, error) {
	max := NormalizeMaxReasoningEffort(policy.maxEffort)
	if max == "minimal" {
		return payload, nil, errAstraIncompatibleLimit
	}
	// The configured level fills a missing choice and caps an explicit one. A
	// below-low choice keeps medium at most: it never asked for more reasoning.
	level := policy.astraLevel()
	effort := level
	switch raw {
	case "low", "medium", "high", "xhigh", "max":
		effort = lowerReasoningEffort(raw, level)
	case "none", "minimal":
		effort = lowerReasoningEffort("medium", level)
	}
	rank, _ := reasoningEffortRank(max)
	// These choices never exceed the group ceiling themselves, so even deny
	// mode must follow the ceiling instead of rejecting what the gateway adds.
	if rank > 0 && (raw == "" || raw == "none" || raw == "minimal") {
		effort = lowerReasoningEffort(effort, max)
	}
	deny := NormalizeMaxReasoningEffortOverLimit(policy.overLimit) == ReasoningEffortOverLimitDeny
	if rank > 0 && deny && (raw == "disabled" || raw == "persistent") {
		return payload, nil, &ReasoningEffortOverLimitError{Requested: raw, Max: max}
	}
	effort, err := evaluateReasoningEffort(effort, astraEffortModel, nil, max, rank, deny)
	if err != nil {
		return payload, nil, err
	}
	out, err := writeAstraEffort(payload, path, effort)
	return out, optionalTrimmedStringPtr(raw), err
}

func lowerReasoningEffort(a, b string) string {
	rankA, _ := reasoningEffortRank(a)
	rankB, _ := reasoningEffortRank(b)
	if rankB < rankA {
		return b
	}
	return a
}

// Replay filtering can shift indices. Rebuilt histories may also introduce an
// old configuration_update. Only synchronize the last active update on the wire.
func syncAstraUpdate(body []byte, effort string) ([]byte, error) {
	idx, previous := latestReasoningEffortUpdate(body, astraEffortModel)
	if idx < 0 || previous == effort {
		return body, nil
	}
	return sjson.SetBytes(body, fmt.Sprintf("input.%d.reasoning.effort", idx), effort)
}

func syncAstraReplayEffort(account *Account, clientModel string, body []byte) ([]byte, error) {
	if !isAstraRequest(account, clientModel) || openai.GPT63ModelID(gjson.GetBytes(body, "model").Str) != astraEffortModel {
		return body, nil
	}
	effort := strings.TrimSpace(gjson.GetBytes(body, "reasoning.effort").Str)
	if effort == "" {
		return body, nil
	}
	return syncAstraUpdate(body, effort)
}

func writeAstraEffort(body []byte, path, effort string) ([]byte, error) {
	out, err := syncAstraUpdate(body, effort)
	if err != nil {
		return body, err
	}
	// Keep siblings such as summary, experimental flags and output format.
	for _, key := range []string{"reasoning.experimental.persistent", "reasoning.effort", "reasoning_effort", "output_config.effort", "thinking"} {
		if key == path || (key == "thinking" && gjson.GetBytes(out, "thinking.type").Str != "disabled") {
			continue
		}
		for parseRawJSONView(out).Get(key).Exists() {
			out, err = sjson.DeleteBytes(out, key)
			if err != nil {
				return body, err
			}
			dot := strings.LastIndexByte(key, '.')
			if dot < 0 {
				break
			}
			key = key[:dot]
			if parent := parseRawJSONView(out).Get(key); !parent.IsObject() || len(parent.Map()) != 0 {
				break
			}
		}
	}
	if gjson.GetBytes(out, path).Str == effort {
		return out, nil
	}
	return sjson.SetBytes(out, path, effort)
}

const astraCompactEffortKey = "openai_astra_compact_effort"

// Only retain the post-group effort leaves. The first attempt may sanitize or
// replace their siblings and must never put the client's original objects back.
type astraCompactEffort struct {
	clientModel, requested string
	fixed, update          string
	retryTarget            string
	policy                 openAIReasoningEffortPolicy
}

func newAstraCompactEffort(ctx context.Context, body []byte, clientModel string) *astraCompactEffort {
	root := parseRawJSONView(body)
	fixed := firstNonEmpty(root.Get("reasoning.effort").Str, root.Get("reasoning_effort").Str)
	_, update := latestReasoningEffortUpdate(body, astraEffortModel)
	return &astraCompactEffort{
		clientModel: clientModel, requested: astraOriginalEffort(ctx, body, "reasoning.effort"),
		fixed: normalizeReasoningEffortMappingSource(fixed), update: canonicalAstraChoice(update),
		policy: astraHTTPPolicy(ctx),
	}
}

func astraCompactEffortFromContext(c *gin.Context) *astraCompactEffort {
	if c == nil {
		return nil
	}
	value, _ := c.Get(astraCompactEffortKey)
	snapshot, _ := value.(*astraCompactEffort)
	return snapshot
}

func (a *astraCompactEffort) forRetry(account *Account, body []byte, current, fallback string) ([]byte, error) {
	if openai.GPT63ModelID(current) == openai.GPT63ModelID(fallback) {
		return body, nil
	}
	if openai.GPT63ModelID(fallback) == astraEffortModel {
		if err := checkAstraAliasPolicy(a.clientModel, a.requested, a.policy); err != nil {
			return body, err
		}
		out, _, err := normalizeAstraEffort(body, "reasoning.effort", a.requested, a.policy)
		return out, err
	}

	// Leaving Astra: restore supported fixed choices, not persistent/disabled
	// mode, top-level thinking or the old reasoning/output_config objects.
	out, err := restoreAstraRetryEffort(body, "reasoning.effort", a.fixed, fallback)
	if err != nil {
		return body, err
	}
	if a.update != "" {
		if idx, _ := latestReasoningEffortUpdate(out, astraEffortModel); idx >= 0 {
			// Keep the last override authoritative. If the target rejects it,
			// prefer a valid original fixed level over a superseded update.
			active := a.update
			if active == "disabled" || openai.ValidateGPT61ReasoningEffort(fallback, active) != nil {
				active = gjson.GetBytes(out, "reasoning.effort").Str
			}
			out, err = restoreAstraRetryEffort(out, fmt.Sprintf("input.%d.reasoning.effort", idx), active, fallback)
			if err != nil {
				return body, err
			}
		}
	}
	// Mirror the target's normal Responses path, including its ordering:
	// filter none first, normalize OAuth mode, then translate native minimal.
	out, err = filterOpenAIResponsesNoneReasoningEffortForAccount(account, out)
	if err != nil {
		return body, err
	}
	if account.IsOpenAIOAuthLike() {
		out, _, err = normalizeOpenAIResponsesReasoningMode(out, fallback)
		if err != nil {
			return body, err
		}
	}
	if !account.IsOpenAIPassthroughEnabled() && gjson.GetBytes(out, "reasoning.effort").Str == "minimal" {
		out, err = sjson.SetBytes(out, "reasoning.effort", "none")
		if err != nil {
			return body, err
		}
	}
	// Converting mode=pro can materialize a new max. Recheck the ceiling,
	// without applying the original mappings a second time.
	out, _, err = applyReasoningEffortPolicy(out, fallback, a.policy.maxEffort, nil, a.policy.overLimit, nil, false)
	return out, err
}

func restoreAstraRetryEffort(body []byte, path, value, target string) ([]byte, error) {
	if value != "" && value != "disabled" && openai.ValidateGPT61ReasoningEffort(target, value) == nil {
		return sjson.SetBytes(body, path, value)
	}
	out, err := deleteJSONPathIfPresent(body, path)
	if err == nil && path != "reasoning.effort" {
		// Removing an incompatible active update must not revive stale
		// instructions from a previous turn on the replacement model.
		if idx, _ := latestReasoningEffortUpdate(out, target); idx >= 0 {
			return body, fmt.Errorf("cannot safely replay reasoning update on %s", target)
		}
	}
	if err == nil && path == "reasoning.effort" {
		if obj := parseRawJSONView(out).Get("reasoning"); obj.IsObject() && !gjsonObjectHasMembers(obj) {
			return sjson.DeleteBytes(out, "reasoning")
		}
	}
	return out, err
}

// Usage and first-output timeout follow the successful target. A suffix on
// the previous model must not supply a preference to a different model.
func (a *astraCompactEffort) retryEffort(body []byte, model string) *string {
	if _, latest := latestReasoningEffortUpdate(body, model); latest != "" {
		return optionalTrimmedStringPtr(normalizeOpenAIReasoningEffortForModel(latest, model))
	}
	return ApplyThinkingEnabledFallback(extractOpenAIReasoningEffortFromBody(body, model, a.retryTarget), body, model)
}
