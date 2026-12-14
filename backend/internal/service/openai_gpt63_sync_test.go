package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGPT63AstraCatalogAndSnapshot(t *testing.T) {
	descriptor := newConfiguredCodexModelDescriptor("gpt-6.3-astra")
	require.Equal(t, 1, descriptor.Priority)
	require.Equal(t, "low", *descriptor.DefaultReasoningLevel)
	require.Equal(t, "gpt-6.3-astra", normalizeKnownOpenAICodexModel("gpt-6.3-astra-2026-12-11"))
	require.Equal(t, "gpt-6.3-astra-2026-12-11", NormalizeOpenAICompatRequestedModel("gpt-6.3-astra-2026-12-11"))
	require.Equal(t, "gpt-6.3-astra", NormalizeOpenAICompatRequestedModel("gpt-6.3-astra-max"))
	require.True(t, shouldAutoInjectPromptCacheKeyForCompat("gpt-6.3-astra"))
	require.Equal(t, 2.0, openAIModelFastPricingRatio("gpt-6.3-astra"))
	require.Contains(t, apiKeyCodexModelsWithoutResponsesLite, "gpt-6.3-astra")
	var persistent bool
	for _, level := range descriptor.SupportedReasoningLevels {
		persistent = persistent || level.Effort == "persistent"
	}
	require.True(t, persistent)
}

func TestGPT63AstraSamplingAndValidation(t *testing.T) {
	body := []byte(`{"model":"gpt-6.3-astra","reasoning":{"effort":"max"},"temperature":0.5,"top_p":0.9,"logprobs":true,"input":"hi"}`)
	normalized, err := normalizeGPT63ResponsesRequest(body, "gpt-6.3-astra")
	require.NoError(t, err)
	for _, key := range []string{"temperature", "top_p", "logprobs"} {
		require.False(t, gjson.GetBytes(normalized, key).Exists())
	}
	require.Equal(t, "max", gjson.GetBytes(normalized, "reasoning.effort").String())
	for _, effort := range []string{"none", "minimal"} {
		_, err := normalizeGPT63ResponsesRequest([]byte(`{"reasoning":{"effort":"`+effort+`"}}`), "gpt-6.3-astra")
		require.Error(t, err)
	}
	_, err = normalizeGPT63ResponsesRequest([]byte(`{"model":"gpt-6.3-astra-none"}`), "gpt-6.3-astra-none")
	require.Error(t, err)
}

func TestGPT63AstraPersistentCeiling(t *testing.T) {
	for _, original := range []string{
		`{"model":"gpt-6.3-astra","reasoning":{"effort":"disabled"}}`,
		`{"model":"gpt-6.3-astra","reasoning":{"experimental":{"persistent":{"enabled":true}}}}`,
		`{"model":"gpt-6.3-astra","input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}}]}`,
	} {
		capped, changed, err := ApplyReasoningEffortPolicy([]byte(original), "high", nil, ReasoningEffortOverLimitDowngrade)
		require.NoError(t, err)
		require.True(t, changed)
		require.Contains(t, string(capped), `"high"`)
		_, _, err = ApplyReasoningEffortPolicy([]byte(original), "high", nil, ReasoningEffortOverLimitDeny)
		require.Error(t, err)
	}
}

func TestGPT63AstraPricingFallback(t *testing.T) {
	billing := NewBillingService(nil, nil)
	for _, model := range []string{"gpt-6.3-astra", "gpt-6.3-astra-2026-12-11"} {
		pricing, err := billing.GetModelPricing(model)
		require.NoError(t, err)
		require.InDelta(t, 8e-6, pricing.InputPricePerToken, 1e-12)
		require.InDelta(t, 40e-6, pricing.OutputPricePerToken, 1e-12)
		require.InDelta(t, 0.4e-6, pricing.CacheReadPricePerToken, 1e-12)
		require.InDelta(t, 10e-6, pricing.CacheCreationPricePerToken, 1e-12)
		require.Equal(t, 272_000, pricing.LongContextInputThreshold)
	}
	pricing := &PricingService{pricingData: map[string]*LiteLLMModelPricing{}}
	require.InDelta(t, 8e-6, pricing.matchOpenAIModel("gpt-6.3-astra-2026-12-11").InputCostPerToken, 1e-12)
}

func TestGPT63AstraOfficialCatalogAudioAndTier(t *testing.T) {
	account := &Account{
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://api.openai.com/v1",
		},
	}
	require.True(t, accountCodexModelSupportsAudioInput(account, "gpt-6.3-astra", nil))
	require.False(t, accountCodexModelSupportsAudioInput(account, "gpt-6.3-astra", []string{"text", "image"}))
	require.False(t, accountCodexModelSupportsAudioInput(account, "gpt-6-astra", nil))
	account.Credentials["base_url"] = "https://relay.example.com/v1"
	require.False(t, accountCodexModelSupportsAudioInput(account, "gpt-6.3-astra", nil))
	require.False(t, accountCodexModelSupportsAudioInput(account, "gpt-6.3-astra", []string{"text", "audio"}))
	account.Credentials["base_url"] = "https://api.openai.com/v1"

	manifest, err := completeAPIKeyCodexModelsManifestMetadata([]byte(`{"models":[{"slug":"gpt-6.3-astra","model_messages":{"instructions_template":""}}]}`), true, account)
	require.NoError(t, err)
	model := gjson.GetBytes(manifest, "models.0")
	require.Equal(t, "gpt-6.3-astra", model.Get("slug").String())
	require.Equal(t, "false", model.Get("use_responses_lite").Raw)
	require.Equal(t, "audio", model.Get("input_modalities.2").String())
	require.NotEmpty(t, model.Get("model_messages.instructions_template").String())
	var tiers []configuredCodexServiceTier
	require.NoError(t, json.Unmarshal([]byte(model.Get("service_tiers").Raw), &tiers))
	for _, tier := range tiers {
		require.NotEqual(t, OpenAIFastTierUltrafast, tier.ID)
	}
}

func TestGPT63AstraMappedPersistentPolicy(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI}
	body := []byte(`{"model":"custom-astra","reasoning":{"effort":"disabled"}}`)
	ctx := context.WithValue(context.Background(), openAIReasoningEffortPolicyContextKey{}, openAIReasoningEffortPolicy{
		maxEffort: "high",
		overLimit: ReasoningEffortOverLimitDeny,
	})
	_, changed, err := enforceOpenAIGPT63PersistentCeilingFromContext(ctx, account, "gpt-6.3-astra", body)
	require.False(t, changed)
	require.Error(t, err)
	ctx = context.WithValue(ctx, openAIReasoningEffortPolicyContextKey{}, openAIReasoningEffortPolicy{
		maxEffort: "high",
		overLimit: ReasoningEffortOverLimitDowngrade,
	})
	capped, changed, err := enforceOpenAIGPT63PersistentCeilingFromContext(ctx, account, "gpt-6.3-astra", body)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "high", gjson.GetBytes(capped, "reasoning.effort").String())
}

func TestGPT63AstraSubscriptionLongContextExemption(t *testing.T) {
	result := &OpenAIForwardResult{Model: "customer-alias", UpstreamModel: "gpt-6.3-astra-2026-12-11"}
	require.True(t, openAISubscriptionLongContextExempt(&Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}, result))
	require.False(t, openAISubscriptionLongContextExempt(&Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey}, result))
	result.UpstreamModel = "gpt-6-astra"
	require.False(t, openAISubscriptionLongContextExempt(&Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}, result))
}
