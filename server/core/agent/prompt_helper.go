package agent

import (
	"context"
	"strings"

	"github.com/tmc/langchaingo/llms"
)

// StripThinkingTags removes embedded <think>...</think> reasoning blocks from LLM outputs.
func StripThinkingTags(s string) string {
	for {
		start := strings.Index(s, "<think>")
		if start == -1 {
			break
		}
		end := strings.Index(s[start:], "</think>")
		if end == -1 {
			s = s[:start]
			break
		}
		s = s[:start] + s[start+end+len("</think>"):]
	}
	return strings.TrimSpace(s)
}

// FastCallOptions builds low-thinking call options suitable for short metadata/prompt tasks.
func FastCallOptions(maxTokens int, extra ...llms.CallOption) []llms.CallOption {
	opts := []llms.CallOption{
		llms.WithThinkingEffort(llms.ThinkingEffortLow),
		llms.WithReturnThinking(false),
		llms.WithMaxTokens(maxTokens),
	}
	return append(opts, extra...)
}

// GeneratePromptWithRetry executes a single prompt with thinking-safe options and falls back to plain options on failure/empty reply.
func GeneratePromptWithRetry(
	ctx context.Context,
	llm llms.Model,
	prompt string,
	primaryOpts []llms.CallOption,
	fallbackOpts []llms.CallOption,
) (string, error) {
	reply, err := llms.GenerateFromSinglePrompt(ctx, llm, prompt, primaryOpts...)
	if err == nil {
		if cleaned := StripThinkingTags(reply); cleaned != "" {
			return cleaned, nil
		}
	}
	if ctx.Err() != nil {
		if err != nil {
			return "", err
		}
		return "", ctx.Err()
	}

	retryReply, retryErr := llms.GenerateFromSinglePrompt(ctx, llm, prompt, fallbackOpts...)
	if retryErr != nil {
		if err != nil {
			return "", err
		}
		return "", retryErr
	}
	return StripThinkingTags(retryReply), nil
}

// ResolveLanguageName maps an ISO language code to its readable English language name for LLM instructions.
func ResolveLanguageName(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "id":
		return "Indonesian"
	case "zh":
		return "Chinese (Simplified)"
	case "ja":
		return "Japanese"
	case "ar":
		return "Arabic"
	case "ru":
		return "Russian"
	default:
		return "English"
	}
}
