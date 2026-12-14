package openai

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultModelsIncludeBareGPT56Alias(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-5.6")
}

func TestDefaultModelsIncludeGPT6Astra(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-6-astra")
	require.Contains(t, DefaultModelIDs(), "gpt-6")
	var displayName string
	for _, model := range DefaultModels {
		if model.ID == "gpt-6-astra" {
			displayName = model.DisplayName
			break
		}
	}
	require.Equal(t, "GPT-6 Astra", displayName)
}

func TestDefaultModelsPreferConcreteGPT56SolForAccountTests(t *testing.T) {
	require.NotEmpty(t, DefaultModels)
	require.Equal(t, "gpt-5.6-sol", DefaultModels[0].ID)
}

func TestDefaultModelsIncludeGPTImage25(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-image-2.5-flare")
	require.Contains(t, DefaultModelIDs(), "gpt-image-2.5-sunburst")
}

func TestGPT6SolLunaModelIdentity(t *testing.T) {
	for _, model := range []string{"gpt-6-sol", "gpt-6-luna"} {
		require.Contains(t, DefaultModelIDs(), model)
		require.True(t, IsGPT6SolOrLunaModelSpelling(model))
	}
	require.False(t, IsGPT6SolOrLunaModelSpelling("gpt-6-astra"))
	require.False(t, IsGPT6SolOrLunaModelSpelling("gpt-6-solitude"))
	require.False(t, IsGPT6SolOrLunaModelSpelling("gpt-6-luna-preview"))
}

func TestGPT63AstraIdentityAndEffort(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-6.3-astra")
	for _, model := range []string{"gpt-6.3-astra", "openai/gpt-6.3-astra", "gpt-6.3-astra-2026-12-11", "gpt-6.3-astra-max"} {
		require.Equal(t, "gpt-6.3-astra", GPT63ModelID(model))
		require.Equal(t, instructionsGPT63Astra, CodexBaseInstructionsForModel(model))
	}
	require.NotEmpty(t, instructionsGPT63Astra)
	for _, model := range []string{"gpt-6.3-astra-ultra", "gpt-6.3-astra-persistent", "gpt-6.3-astra-2026-1-1", "gpt-6-astra"} {
		require.Empty(t, GPT63ModelID(model))
	}
	for _, effort := range []string{"none", "minimal"} {
		require.Error(t, ValidateGPT63ReasoningEffort("gpt-6.3-astra", effort))
	}
	for _, effort := range []string{"low", "medium", "high", "xhigh", "max", "disabled"} {
		require.NoError(t, ValidateGPT63ReasoningEffort("gpt-6.3-astra", effort))
	}
}
