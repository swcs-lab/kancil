package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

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
	ProviderGroq             ProviderType = "groq"
	ProviderMistral          ProviderType = "mistral"
	ProviderXAI              ProviderType = "xai"
	ProviderOpenRouter       ProviderType = "openrouter"
	ProviderTogether         ProviderType = "together"
	ProviderPerplexity       ProviderType = "perplexity"
	ProviderOllama           ProviderType = "ollama"
	ProviderOpenAICompatible ProviderType = "openai_compatible"
)

// ProviderConfig holds credentials and endpoint settings for creating a LangChainGo llms.Model.
type ProviderConfig struct {
	ProviderType string
	APIKey       string
	BaseURL      string
	ModelName    string
}

// ConnectionTestResult reports the outcome of testing a provider connection and fetching models.
type ConnectionTestResult struct {
	Connected bool     `json:"connected"`
	Message   string   `json:"message"`
	Models    []string `json:"models"`
}

// DefaultModelForProvider returns a sensible default model ID for each supported provider.
func DefaultModelForProvider(providerType string) string {
	models := CuratedModelsForProvider(providerType)
	if len(models) > 0 {
		return models[0]
	}
	return "gpt-4o-mini"
}

// CuratedModelsForProvider returns curated default models for each supported provider.
func CuratedModelsForProvider(providerType string) []string {
	switch ProviderType(strings.ToLower(strings.TrimSpace(providerType))) {
	case ProviderOpenAI:
		return []string{"gpt-4o-mini", "gpt-4o", "gpt-4.1", "o3-mini"}
	case ProviderAnthropic:
		return []string{"claude-3-5-sonnet-latest", "claude-3-7-sonnet-latest", "claude-3-5-haiku-latest"}
	case ProviderGemini:
		return []string{"gemini-2.0-flash", "gemini-2.5-pro", "gemini-2.5-flash"}
	case ProviderDeepSeek:
		return []string{"deepseek-chat", "deepseek-reasoner"}
	case ProviderCommandCode:
		return []string{"claude-sonnet-4", "deepseek/deepseek-chat", "openai/gpt-4o-mini"}
	case ProviderGroq:
		return []string{"llama-3.3-70b-versatile", "llama-3.1-8b-instant", "mixtral-8x7b-32768"}
	case ProviderMistral:
		return []string{"mistral-small-latest", "mistral-large-latest", "codestral-latest"}
	case ProviderXAI:
		return []string{"grok-2-latest", "grok-2-mini"}
	case ProviderOpenRouter:
		return []string{"openai/gpt-4o-mini", "anthropic/claude-3.5-sonnet", "google/gemini-2.0-flash-001"}
	case ProviderTogether:
		return []string{"meta-llama/Llama-3.3-70B-Instruct-Turbo", "Qwen/Qwen2.5-72B-Instruct-Turbo"}
	case ProviderPerplexity:
		return []string{"sonar", "sonar-pro", "sonar-reasoning"}
	case ProviderOllama:
		return []string{"llama3.2", "qwen2.5-coder", "deepseek-r1"}
	case ProviderOpenAICompatible:
		return []string{"llama3.2", "gpt-4o-mini", "qwen2.5"}
	default:
		return []string{"gpt-4o-mini"}
	}
}

// DefaultBaseURLForProvider returns the built-in API base URL for each provider.
func DefaultBaseURLForProvider(providerType string) string {
	switch ProviderType(strings.ToLower(strings.TrimSpace(providerType))) {
	case ProviderOpenAI:
		return "https://api.openai.com/v1"
	case ProviderDeepSeek:
		return "https://api.deepseek.com/v1"
	case ProviderCommandCode:
		return "https://api.commandcode.ai/provider/v1"
	case ProviderGroq:
		return "https://api.groq.com/openai/v1"
	case ProviderMistral:
		return "https://api.mistral.ai/v1"
	case ProviderXAI:
		return "https://api.x.ai/v1"
	case ProviderOpenRouter:
		return "https://openrouter.ai/api/v1"
	case ProviderTogether:
		return "https://api.together.xyz/v1"
	case ProviderPerplexity:
		return "https://api.perplexity.ai"
	case ProviderOllama:
		return "http://localhost:11434/v1"
	default:
		return ""
	}
}

// ResolveBaseURL returns the custom BaseURL for OpenAI Compatible, or the built-in URL otherwise.
func ResolveBaseURL(providerType, customBaseURL string) string {
	pType := ProviderType(strings.ToLower(strings.TrimSpace(providerType)))
	if pType == ProviderOpenAICompatible {
		if trimmed := strings.TrimRight(strings.TrimSpace(customBaseURL), "/"); trimmed != "" {
			return trimmed
		}
		return "http://localhost:11434/v1"
	}
	return DefaultBaseURLForProvider(providerType)
}

// NewLLM instantiates a LangChainGo llms.Model for the given provider configuration.
func NewLLM(ctx context.Context, cfg ProviderConfig) (llms.Model, error) {
	pType := ProviderType(strings.ToLower(strings.TrimSpace(cfg.ProviderType)))
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" && pType != ProviderOllama && pType != ProviderOpenAICompatible {
		return nil, fmt.Errorf("api_key is required for provider %s", pType)
	}
	if apiKey == "" {
		apiKey = "ollama"
	}

	modelName := strings.TrimSpace(cfg.ModelName)
	if modelName == "" {
		modelName = DefaultModelForProvider(string(pType))
	}

	baseURL := ResolveBaseURL(string(pType), cfg.BaseURL)

	switch pType {
	case ProviderAnthropic:
		return anthropic.New(
			anthropic.WithToken(apiKey),
			anthropic.WithModel(modelName),
		)

	case ProviderGemini:
		return googleai.New(
			ctx,
			googleai.WithAPIKey(apiKey),
			googleai.WithDefaultModel(modelName),
		)

	case ProviderOpenAI,
		ProviderDeepSeek,
		ProviderCommandCode,
		ProviderGroq,
		ProviderMistral,
		ProviderXAI,
		ProviderOpenRouter,
		ProviderTogether,
		ProviderPerplexity,
		ProviderOllama,
		ProviderOpenAICompatible:
		opts := []openai.Option{
			openai.WithToken(apiKey),
			openai.WithModel(modelName),
		}
		if baseURL != "" {
			opts = append(opts, openai.WithBaseURL(baseURL))
		}
		return openai.New(opts...)

	default:
		return nil, fmt.Errorf("unsupported provider type: %s", cfg.ProviderType)
	}
}

// TestProviderConnection verifies provider credentials/endpoint and fetches available models when supported.
func TestProviderConnection(ctx context.Context, cfg ProviderConfig) ConnectionTestResult {
	pType := ProviderType(strings.ToLower(strings.TrimSpace(cfg.ProviderType)))
	curated := CuratedModelsForProvider(string(pType))
	apiKey := strings.TrimSpace(cfg.APIKey)

	if apiKey == "" && pType != ProviderOllama && pType != ProviderOpenAICompatible {
		return ConnectionTestResult{
			Connected: false,
			Message:   "API key is required to test this provider.",
			Models:    curated,
		}
	}

	testCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	switch pType {
	case ProviderGemini:
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models?key=%s", apiKey)
		req, err := http.NewRequestWithContext(testCtx, http.MethodGet, url, nil)
		if err != nil {
			return ConnectionTestResult{Connected: false, Message: err.Error(), Models: curated}
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return ConnectionTestResult{Connected: false, Message: err.Error(), Models: curated}
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode >= 400 {
			return ConnectionTestResult{
				Connected: false,
				Message:   fmt.Sprintf("Gemini returned HTTP %d", resp.StatusCode),
				Models:    curated,
			}
		}
		var payload struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err == nil && len(payload.Models) > 0 {
			var list []string
			for _, m := range payload.Models {
				name := strings.TrimPrefix(m.Name, "models/")
				if strings.Contains(name, "gemini") {
					list = append(list, name)
				}
			}
			if len(list) > 0 {
				return ConnectionTestResult{
					Connected: true,
					Message:   fmt.Sprintf("Connected to Gemini (%d models loaded)", len(list)),
					Models:    list,
				}
			}
		}
		return ConnectionTestResult{Connected: true, Message: "Connected to Gemini", Models: curated}

	case ProviderAnthropic:
		req, err := http.NewRequestWithContext(testCtx, http.MethodGet, "https://api.anthropic.com/v1/models", nil)
		if err != nil {
			return ConnectionTestResult{Connected: false, Message: err.Error(), Models: curated}
		}
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return ConnectionTestResult{Connected: false, Message: err.Error(), Models: curated}
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode >= 400 {
			return ConnectionTestResult{
				Connected: false,
				Message:   fmt.Sprintf("Anthropic returned HTTP %d", resp.StatusCode),
				Models:    curated,
			}
		}
		list := parseOpenAIModelList(resp.Body)
		if len(list) == 0 {
			list = curated
		}
		return ConnectionTestResult{
			Connected: true,
			Message:   fmt.Sprintf("Connected to Anthropic (%d models loaded)", len(list)),
			Models:    list,
		}

	default:
		baseURL := ResolveBaseURL(string(pType), cfg.BaseURL)
		if baseURL == "" {
			return ConnectionTestResult{Connected: false, Message: "Base URL is required.", Models: curated}
		}
		url := strings.TrimRight(baseURL, "/") + "/models"
		req, err := http.NewRequestWithContext(testCtx, http.MethodGet, url, nil)
		if err != nil {
			return ConnectionTestResult{Connected: false, Message: err.Error(), Models: curated}
		}
		if apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return ConnectionTestResult{Connected: false, Message: err.Error(), Models: curated}
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode >= 400 {
			return ConnectionTestResult{
				Connected: false,
				Message:   fmt.Sprintf("Provider returned HTTP %d", resp.StatusCode),
				Models:    curated,
			}
		}
		list := parseOpenAIModelList(resp.Body)
		if len(list) == 0 {
			list = curated
		}
		return ConnectionTestResult{
			Connected: true,
			Message:   fmt.Sprintf("Connection successful (%d models loaded)", len(list)),
			Models:    list,
		}
	}
}

func parseOpenAIModelList(body io.Reader) []string {
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 2<<20)).Decode(&payload); err != nil {
		return nil
	}
	if len(payload.Data) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(payload.Data))
	out := make([]string, 0, len(payload.Data))
	for _, item := range payload.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			continue
		}
		if _, exists := seen[id]; !exists {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}
