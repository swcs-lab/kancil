package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/anthropic"
	"github.com/tmc/langchaingo/llms/googleai"
	"github.com/tmc/langchaingo/llms/openai"
)

// ProviderType identifies the supported LLM provider backends.
type ProviderType string

const (
	ProviderOpenAI           ProviderType = "openai"
	ProviderAnthropic        ProviderType = "anthropic"
	ProviderGemini           ProviderType = "gemini"
	ProviderDeepSeek         ProviderType = "deepseek"
	ProviderCommandCode      ProviderType = "command_code"
	ProviderOpenAICompatible ProviderType = "openai_compatible"
)

// ProviderConfig holds credentials and endpoint settings for creating a LangChainGo llms.Model.
type ProviderConfig struct {
	ProviderType string
	APIKey       string
	BaseURL      string
	ModelName    string
}

// DefaultModelForProvider returns a sensible default model ID for each supported provider.
func DefaultModelForProvider(providerType string) string {
	switch ProviderType(strings.ToLower(strings.TrimSpace(providerType))) {
	case ProviderOpenAI:
		return "gpt-4o-mini"
	case ProviderAnthropic:
		return "claude-3-5-sonnet-latest"
	case ProviderGemini:
		return "gemini-2.0-flash"
	case ProviderDeepSeek:
		return "deepseek-chat"
	case ProviderCommandCode:
		return "command-r-plus"
	case ProviderOpenAICompatible:
		return "llama3.2"
	default:
		return "gpt-4o-mini"
	}
}

// DefaultBaseURLForProvider returns the default API base URL where applicable.
func DefaultBaseURLForProvider(providerType string) string {
	switch ProviderType(strings.ToLower(strings.TrimSpace(providerType))) {
	case ProviderDeepSeek:
		return "https://api.deepseek.com/v1"
	case ProviderCommandCode:
		return "https://api.cohere.ai/compatibility/v1"
	case ProviderOpenAICompatible:
		return "http://localhost:11434/v1"
	default:
		return ""
	}
}

// NewLLM instantiates a LangChainGo llms.Model for the given provider configuration.
func NewLLM(ctx context.Context, cfg ProviderConfig) (llms.Model, error) {
	pType := ProviderType(strings.ToLower(strings.TrimSpace(cfg.ProviderType)))
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, fmt.Errorf("api_key is required for provider %s", pType)
	}

	modelName := strings.TrimSpace(cfg.ModelName)
	if modelName == "" {
		modelName = DefaultModelForProvider(string(pType))
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURLForProvider(string(pType))
	}

	switch pType {
	case ProviderOpenAI, ProviderDeepSeek, ProviderCommandCode, ProviderOpenAICompatible:
		opts := []openai.Option{
			openai.WithToken(apiKey),
			openai.WithModel(modelName),
		}
		if baseURL != "" {
			opts = append(opts, openai.WithBaseURL(baseURL))
		}
		return openai.New(opts...)

	case ProviderAnthropic:
		opts := []anthropic.Option{
			anthropic.WithToken(apiKey),
			anthropic.WithModel(modelName),
		}
		if baseURL != "" {
			opts = append(opts, anthropic.WithBaseURL(baseURL))
		}
		return anthropic.New(opts...)

	case ProviderGemini:
		return googleai.New(
			ctx,
			googleai.WithAPIKey(apiKey),
			googleai.WithDefaultModel(modelName),
		)

	default:
		return nil, fmt.Errorf("unsupported provider type: %s", cfg.ProviderType)
	}
}
