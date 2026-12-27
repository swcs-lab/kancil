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
	ProviderOpenAICompatible ProviderType = "openai_compatible"
)

// ProviderSpec defines the Models and Chat endpoints for a supported AI provider.
// Offline embeddings are handled locally by hugot (ONNX), so external embedding URLs are not mapped here.
type ProviderSpec struct {
	Type           ProviderType `json:"type"`
	Label          string       `json:"label"`
	BaseURL        string       `json:"base_url"`
	ModelsEndpoint string       `json:"models_endpoint"`
	ChatEndpoint   string       `json:"chat_endpoint"`
	AuthStyle      string       `json:"auth_style"` // bearer | x-api-key | query-key
}

// ProviderCatalog maps every supported provider to its explicit Models and Chat endpoints.
var ProviderCatalog = map[ProviderType]ProviderSpec{
	ProviderOpenAI: {
		Type:           ProviderOpenAI,
		Label:          "OpenAI",
		BaseURL:        "https://api.openai.com/v1",
		ModelsEndpoint: "https://api.openai.com/v1/models",
		ChatEndpoint:   "https://api.openai.com/v1/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderAnthropic: {
		Type:           ProviderAnthropic,
		Label:          "Anthropic",
		BaseURL:        "https://api.anthropic.com/v1",
		ModelsEndpoint: "https://api.anthropic.com/v1/models",
		ChatEndpoint:   "https://api.anthropic.com/v1/messages",
		AuthStyle:      "x-api-key",
	},
	ProviderGemini: {
		Type:           ProviderGemini,
		Label:          "Gemini",
		BaseURL:        "https://generativelanguage.googleapis.com/v1beta",
		ModelsEndpoint: "https://generativelanguage.googleapis.com/v1beta/models",
		ChatEndpoint:   "https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent",
		AuthStyle:      "query-key",
	},
	ProviderDeepSeek: {
		Type:           ProviderDeepSeek,
		Label:          "DeepSeek",
		BaseURL:        "https://api.deepseek.com/v1",
		ModelsEndpoint: "https://api.deepseek.com/v1/models",
		ChatEndpoint:   "https://api.deepseek.com/v1/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderCommandCode: {
		Type:           ProviderCommandCode,
		Label:          "Command Code",
		BaseURL:        "https://api.commandcode.ai/provider/v1",
		ModelsEndpoint: "https://api.commandcode.ai/provider/v1/models",
		ChatEndpoint:   "https://api.commandcode.ai/provider/v1/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderGroq: {
		Type:           ProviderGroq,
		Label:          "Groq",
		BaseURL:        "https://api.groq.com/openai/v1",
		ModelsEndpoint: "https://api.groq.com/openai/v1/models",
		ChatEndpoint:   "https://api.groq.com/openai/v1/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderMistral: {
		Type:           ProviderMistral,
		Label:          "Mistral",
		BaseURL:        "https://api.mistral.ai/v1",
		ModelsEndpoint: "https://api.mistral.ai/v1/models",
		ChatEndpoint:   "https://api.mistral.ai/v1/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderXAI: {
		Type:           ProviderXAI,
		Label:          "xAI (Grok)",
		BaseURL:        "https://api.x.ai/v1",
		ModelsEndpoint: "https://api.x.ai/v1/models",
		ChatEndpoint:   "https://api.x.ai/v1/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderOpenRouter: {
		Type:           ProviderOpenRouter,
		Label:          "OpenRouter",
		BaseURL:        "https://openrouter.ai/api/v1",
		ModelsEndpoint: "https://openrouter.ai/api/v1/models",
		ChatEndpoint:   "https://openrouter.ai/api/v1/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderTogether: {
		Type:           ProviderTogether,
		Label:          "Together AI",
		BaseURL:        "https://api.together.xyz/v1",
		ModelsEndpoint: "https://api.together.xyz/v1/models",
		ChatEndpoint:   "https://api.together.xyz/v1/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderPerplexity: {
		Type:           ProviderPerplexity,
		Label:          "Perplexity",
		BaseURL:        "https://api.perplexity.ai",
		ModelsEndpoint: "", // Perplexity does not expose a public /models endpoint
		ChatEndpoint:   "https://api.perplexity.ai/chat/completions",
		AuthStyle:      "bearer",
	},
	ProviderOpenAICompatible: {
		Type:           ProviderOpenAICompatible,
		Label:          "OpenAI Compatible",
		BaseURL:        "",
		ModelsEndpoint: "{base_url}/models",
		ChatEndpoint:   "{base_url}/chat/completions",
		AuthStyle:      "bearer",
	},
}

// GetProviderSpec returns the registered ProviderSpec for a given provider type.
func GetProviderSpec(providerType string) (ProviderSpec, bool) {
	spec, ok := ProviderCatalog[ProviderType(strings.ToLower(strings.TrimSpace(providerType)))]
	return spec, ok
}

// ProviderConfig holds credentials and endpoint settings for creating a LangChainGo llms.Model.
type ProviderConfig struct {
	ProviderType string
	APIKey       string
	BaseURL      string
	ModelName    string
}

// ConnectionTestResult reports the outcome of testing a provider with a short prompt.
type ConnectionTestResult struct {
	Connected bool   `json:"connected"`
	Message   string `json:"message"`
	Reply     string `json:"reply,omitempty"`
}

// DefaultBaseURLForProvider returns the built-in API base URL for each provider.
func DefaultBaseURLForProvider(providerType string) string {
	if spec, ok := GetProviderSpec(providerType); ok {
		return spec.BaseURL
	}
	return ""
}

// ResolveBaseURL returns the custom BaseURL for OpenAI Compatible, or the built-in default URL otherwise.
func ResolveBaseURL(providerType, customBaseURL string) string {
	pType := ProviderType(strings.ToLower(strings.TrimSpace(providerType)))
	if pType == ProviderOpenAICompatible {
		return strings.TrimRight(strings.TrimSpace(customBaseURL), "/")
	}
	if trimmed := strings.TrimRight(strings.TrimSpace(customBaseURL), "/"); trimmed != "" {
		return trimmed
	}
	return DefaultBaseURLForProvider(providerType)
}

// NewLLM instantiates a LangChainGo llms.Model for the given provider configuration.
func NewLLM(ctx context.Context, cfg ProviderConfig) (llms.Model, error) {
	pType := ProviderType(strings.ToLower(strings.TrimSpace(cfg.ProviderType)))
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" && pType != ProviderOpenAICompatible {
		return nil, fmt.Errorf("api_key is required for provider %s", pType)
	}
	if apiKey == "" {
		apiKey = "local"
	}

	modelName := strings.TrimSpace(cfg.ModelName)
	if modelName == "" {
		return nil, fmt.Errorf("model_name is required")
	}

	baseURL := ResolveBaseURL(string(pType), cfg.BaseURL)
	if pType == ProviderOpenAICompatible && baseURL == "" {
		return nil, fmt.Errorf("base_url is required for openai_compatible")
	}

	switch pType {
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

	case ProviderOpenAI,
		ProviderDeepSeek,
		ProviderCommandCode,
		ProviderGroq,
		ProviderMistral,
		ProviderXAI,
		ProviderOpenRouter,
		ProviderTogether,
		ProviderPerplexity,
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

// TestProviderConnection sends a short prompt to the selected model via LangChainGo and verifies a reply.
func TestProviderConnection(ctx context.Context, cfg ProviderConfig) ConnectionTestResult {
	if strings.TrimSpace(cfg.ModelName) == "" {
		return ConnectionTestResult{
			Connected: false,
			Message:   "Please select a model before testing.",
		}
	}

	testCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	llm, err := NewLLM(testCtx, cfg)
	if err != nil {
		return ConnectionTestResult{
			Connected: false,
			Message:   err.Error(),
		}
	}

	started := time.Now()
	reply, err := llms.GenerateFromSinglePrompt(testCtx, llm, "Reply with OK.")
	if err != nil {
		return ConnectionTestResult{
			Connected: false,
			Message:   fmt.Sprintf("Prompt test failed: %v", err),
		}
	}

	trimmed := strings.TrimSpace(reply)
	if trimmed == "" {
		return ConnectionTestResult{
			Connected: false,
			Message:   "Model returned an empty response.",
		}
	}
	if len(trimmed) > 60 {
		trimmed = trimmed[:60] + "..."
	}

	elapsedMs := time.Since(started).Milliseconds()
	return ConnectionTestResult{
		Connected: true,
		Message:   fmt.Sprintf("Connection OK (%d ms) — reply: %q", elapsedMs, trimmed),
		Reply:     trimmed,
	}
}

// ListProviderModels fetches live models from the provider's ModelsEndpoint.
// Returns an empty slice and explicit error message if credentials/endpoint fail (except Perplexity which has no /models endpoint).
func ListProviderModels(ctx context.Context, cfg ProviderConfig) ([]string, string) {
	pType := ProviderType(strings.ToLower(strings.TrimSpace(cfg.ProviderType)))
	spec, ok := GetProviderSpec(string(pType))
	if !ok {
		return []string{}, fmt.Sprintf("Unsupported provider: %s", cfg.ProviderType)
	}

	apiKey := strings.TrimSpace(cfg.APIKey)
	if pType == ProviderPerplexity {
		if apiKey == "" {
			return []string{}, "API key is required"
		}
		return []string{"sonar", "sonar-pro", "sonar-reasoning", "sonar-reasoning-pro", "sonar-deep-research"}, ""
	}

	if pType == ProviderOpenAICompatible {
		baseURL := ResolveBaseURL(string(pType), cfg.BaseURL)
		if baseURL == "" {
			return []string{}, "Base URL is required for OpenAI Compatible"
		}
		return fetchOpenAICompatibleModels(ctx, baseURL+"/models", apiKey)
	}

	if apiKey == "" {
		return []string{}, "API key is required"
	}

	switch pType {
	case ProviderGemini:
		fetchCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()

		url := fmt.Sprintf("%s?key=%s", spec.ModelsEndpoint, apiKey)
		req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, url, nil)
		if err != nil {
			return []string{}, err.Error()
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return []string{}, fmt.Sprintf("Failed to reach Gemini: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode >= 400 {
			return []string{}, fmt.Sprintf("Gemini returned HTTP %d — check your API key", resp.StatusCode)
		}
		var payload struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
			return []string{}, fmt.Sprintf("Failed to parse Gemini models: %v", err)
		}
		var list []string
		for _, m := range payload.Models {
			name := strings.TrimPrefix(m.Name, "models/")
			if name != "" {
				list = append(list, name)
			}
		}
		sort.Strings(list)
		return list, ""

	case ProviderAnthropic:
		fetchCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, spec.ModelsEndpoint, nil)
		if err != nil {
			return []string{}, err.Error()
		}
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return []string{}, fmt.Sprintf("Failed to reach Anthropic: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode >= 400 {
			return []string{}, fmt.Sprintf("Anthropic returned HTTP %d — check your API key", resp.StatusCode)
		}
		list := parseModelList(resp.Body)
		if len(list) == 0 {
			return []string{}, "Anthropic returned 0 models"
		}
		return list, ""

	default:
		return fetchOpenAICompatibleModels(ctx, spec.ModelsEndpoint, apiKey)
	}
}

func fetchOpenAICompatibleModels(ctx context.Context, modelsURL, apiKey string) ([]string, string) {
	fetchCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return []string{}, err.Error()
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return []string{}, fmt.Sprintf("Failed to reach %s: %v", modelsURL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return []string{}, fmt.Sprintf("Provider returned HTTP %d — check your API key or Base URL", resp.StatusCode)
	}

	list := parseModelList(resp.Body)
	if len(list) == 0 {
		return []string{}, "No models returned by provider"
	}
	return list, ""
}

// parseModelList supports both OpenAI's {"data":[{"id":"..."}]} and Together AI's top-level [{"id":"..."}] formats.
func parseModelList(body io.Reader) []string {
	raw, err := io.ReadAll(io.LimitReader(body, 4<<20))
	if err != nil || len(raw) == 0 {
		return nil
	}

	var obj struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && len(obj.Data) > 0 {
		return dedupeAndSort(obj.Data)
	}

	var arr []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &arr); err == nil && len(arr) > 0 {
		return dedupeAndSort(arr)
	}

	return nil
}

func dedupeAndSort(items []struct {
	ID string `json:"id"`
}) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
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
