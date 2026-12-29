package models_test

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tmc/langchaingo/llms"

	"kancil/server/config"
	"kancil/server/modules/models/model"
	"kancil/server/modules/models/service"
)

func TestModelsProvidersRoutersAndOrchestrator(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	svc := service.New(db)
	ctx := context.Background()

	// Save two active providers simultaneously
	if _, err := svc.SaveProvider(ctx, model.SaveProviderConfigRequest{
		ProviderType: "openai",
		Label:        "OpenAI",
		APIKey:       "sk-test-1",
		ModelName:    "gpt-4o",
		IsActive:     true,
	}); err != nil {
		t.Fatalf("save openai: %v", err)
	}
	if _, err := svc.SaveProvider(ctx, model.SaveProviderConfigRequest{
		ProviderType: "anthropic",
		Label:        "Anthropic",
		APIKey:       "sk-ant-1",
		ModelName:    "claude-3-7-sonnet",
		IsActive:     true,
	}); err != nil {
		t.Fatalf("save anthropic: %v", err)
	}

	providers, err := svc.ListProviders(ctx)
	if err != nil || len(providers) != 2 {
		t.Fatalf("expected 2 active providers, got %+v (err=%v)", providers, err)
	}

	// Create router & add ordered entries
	r, err := svc.CreateRouter(ctx, model.CreateRouterRequest{
		Name:         "Coding",
		SystemPrompt: "Focus on clean Go & Vue code.",
	})
	if err != nil {
		t.Fatalf("create router: %v", err)
	}

	e1, err := svc.AddRouterEntry(ctx, r.ID, model.AddRouterEntryRequest{
		ProviderType: "openai",
		ModelName:    "o3-mini",
		EffortLevel:  "high",
	})
	if err != nil {
		t.Fatalf("add entry 1: %v", err)
	}
	e2, err := svc.AddRouterEntry(ctx, r.ID, model.AddRouterEntryRequest{
		ProviderType: "anthropic",
		ModelName:    "claude-3-7-sonnet",
		EffortLevel:  "medium",
	})
	if err != nil {
		t.Fatalf("add entry 2: %v", err)
	}

	if err := svc.ReorderRouterEntries(ctx, r.ID, model.ReorderRouterEntriesRequest{
		EntryIDs: []string{e2.ID, e1.ID},
	}); err != nil {
		t.Fatalf("reorder entries: %v", err)
	}

	routers, err := svc.ListRouters(ctx)
	if err != nil || len(routers) != 1 || len(routers[0].Entries) != 2 || routers[0].Entries[0].ID != e2.ID {
		t.Fatalf("expected reordered entries, got %+v (err=%v)", routers, err)
	}

	// Save & read orchestrator setting
	if _, err := svc.SaveOrchestratorSetting(ctx, model.OrchestratorSettingDTO{
		ProviderType: "openai",
		ModelName:    "gpt-4o-mini",
		EffortLevel:  "low",
	}); err != nil {
		t.Fatalf("save orchestrator: %v", err)
	}
	orch, err := svc.GetOrchestratorSetting(ctx)
	if err != nil || orch.ModelName != "gpt-4o-mini" {
		t.Fatalf("expected orchestrator gpt-4o-mini, got %+v (err=%v)", orch, err)
	}

	// Verify router fallback strategy persistence
	rFallback, err := svc.CreateRouter(ctx, model.CreateRouterRequest{
		Name:         "Research",
		SystemPrompt: "Deep web research",
	})
	if err != nil {
		t.Fatalf("create fallback target router: %v", err)
	}
	updated, err := svc.UpdateRouter(ctx, r.ID, model.UpdateRouterRequest{
		Name:             r.Name,
		SystemPrompt:     r.SystemPrompt,
		FallbackMode:     "router",
		FallbackRouterID: rFallback.ID,
	})
	if err != nil || updated.FallbackMode != "router" || updated.FallbackRouterID != rFallback.ID {
		t.Fatalf("expected router fallback persistence, got %+v (err=%v)", updated, err)
	}
}

func TestOrchestratorFallbackFromOnboardingProvider(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	svc := service.New(db)
	ctx := context.Background()

	saved, err := svc.SaveProvider(ctx, model.SaveProviderConfigRequest{
		ProviderType: "command_code",
		Label:        "Command Code",
		APIKey:       "cc-key",
		ModelName:    "deepseek/deepseek-v4.1-flash",
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("save provider: %v", err)
	}

	listed, err := svc.ListProviders(ctx)
	if err != nil || len(listed) != 1 || listed[0].Label != "From Onboarding" {
		t.Fatalf("expected normalized From Onboarding label, got %+v (err=%v)", listed, err)
	}

	orch, err := svc.GetOrchestratorSetting(ctx)
	if err != nil {
		t.Fatalf("get orchestrator: %v", err)
	}
	if orch.ProviderID != saved.ID || orch.ModelName != "deepseek/deepseek-v4.1-flash" || orch.EffortLevel != "low" {
		t.Fatalf("expected orchestrator fallback from onboarding provider, got %+v", orch)
	}
}

func TestTestProviderByIDValidation(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	svc := service.New(db)
	ctx := context.Background()

	if _, err := svc.TestProvider(ctx, 9999); err == nil {
		t.Fatalf("expected error for unknown provider id")
	}

	saved, err := svc.SaveProvider(ctx, model.SaveProviderConfigRequest{
		ProviderType: "unsupported_provider",
		Label:        "Invalid Test Account",
		APIKey:       "bad-key",
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("save provider: %v", err)
	}

	res, err := svc.TestProvider(ctx, saved.ID)
	if err != nil {
		t.Fatalf("unexpected error testing provider: %v", err)
	}
	if res.Connected || res.Error == "" {
		t.Fatalf("expected failed connection result for unsupported provider, got %+v", res)
	}

	draftRes := svc.TestDraftProvider(ctx, model.SaveProviderConfigRequest{
		ProviderType: "unsupported_provider",
		APIKey:       "bad-key",
	})
	if draftRes.Connected || draftRes.Error == "" {
		t.Fatalf("expected failed connection result for draft provider, got %+v", draftRes)
	}
}

func TestImproveRouterPromptValidationAndModelFallback(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	svc := service.New(db)
	ctx := context.Background()

	// Empty name + short prompt must be rejected
	if _, err := svc.ImproveRouterPrompt(ctx, model.RouterAIRequest{
		Name:         "  ",
		SystemPrompt: "short",
	}); err == nil {
		t.Fatalf("expected validation error when both name and prompt are insufficient")
	}

	// Non-empty name + empty prompt must pass validation and attempt provider resolution
	prov, err := svc.SaveProvider(ctx, model.SaveProviderConfigRequest{
		ProviderType: "unsupported_provider",
		Label:        "Test Key",
		APIKey:       "test-key",
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("save provider: %v", err)
	}
	router, err := svc.CreateRouter(ctx, model.CreateRouterRequest{
		Name:         "Search File",
		SystemPrompt: "",
	})
	if err != nil {
		t.Fatalf("create router: %v", err)
	}
	if _, err := svc.AddRouterEntry(ctx, router.ID, model.AddRouterEntryRequest{
		ProviderID:   prov.ID,
		ProviderType: prov.ProviderType,
		ModelName:    "deepseek/deepseek-v4.1-flash",
		EffortLevel:  "high",
	}); err != nil {
		t.Fatalf("add router entry: %v", err)
	}

	// Both ImproveRouterPrompt (empty prompt + Name) and GenerateRouterName resolve deepseek/deepseek-v4.1-flash
	// and reach NewLLM ("Unsupported AI provider" rather than "model_name is required").
	_, err = svc.ImproveRouterPrompt(ctx, model.RouterAIRequest{
		Name:         "Search File",
		SystemPrompt: "",
		Language:     "id",
	})
	if err == nil || err.Error() == "please enter a router name or at least 10 characters first" || err.Error() == "model_name is required" {
		t.Fatalf("expected ImproveRouterPrompt to pass validation and resolve router model entry, got err=%v", err)
	}

	_, err = svc.GenerateRouterName(ctx, model.RouterAIRequest{
		Name:         "Coding",
		SystemPrompt: "untuk hal-hal mengenai kodingan",
		Language:     "id",
	})
	if err == nil || err.Error() == "model_name is required" {
		t.Fatalf("expected GenerateRouterName to resolve model_name from router entry, got err=%v", err)
	}
}

func TestRouterPromptMaxLengthAndClamp(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	svc := service.New(db)
	ctx := context.Background()

	tooLong := strings.Repeat("a", 501)
	if _, err := svc.CreateRouter(ctx, model.CreateRouterRequest{
		Name:         "Too Long",
		SystemPrompt: tooLong,
	}); err == nil {
		t.Fatalf("expected CreateRouter to reject system prompt > 500 characters")
	}

	exact500 := strings.Repeat("a", 500)
	created, err := svc.CreateRouter(ctx, model.CreateRouterRequest{
		Name:         "Exact",
		SystemPrompt: exact500,
	})
	if err != nil {
		t.Fatalf("expected CreateRouter to allow 500 characters, got %v", err)
	}

	if _, err := svc.UpdateRouter(ctx, created.ID, model.UpdateRouterRequest{
		Name:         "Exact",
		SystemPrompt: tooLong,
	}); err == nil {
		t.Fatalf("expected UpdateRouter to reject system prompt > 500 characters")
	}

	if _, err := svc.UpdateRouter(ctx, created.ID, model.UpdateRouterRequest{
		Name:         "Exact",
		SystemPrompt: exact500,
	}); err != nil {
		t.Fatalf("expected UpdateRouter to allow 500 characters, got %v", err)
	}

	longGenerated := strings.Repeat("Route coding, debugging, refactoring, and test authoring tasks here cleanly. ", 12)
	clamped := service.ClampGeneratedRouterPrompt(longGenerated, 480)
	clampedLen := utf8.RuneCountInString(clamped)
	if clampedLen == 0 || clampedLen > 480 {
		t.Fatalf("expected clamped length in (0, 480], got %d (%q)", clampedLen, clamped)
	}
	if !strings.HasSuffix(clamped, ".") {
		t.Fatalf("expected sentence-boundary clamp ending with '.', got %q", clamped)
	}
}

type mockRouterPromptLLM struct {
	reply string
}

func (m *mockRouterPromptLLM) GenerateContent(_ context.Context, _ []llms.MessageContent, _ ...llms.CallOption) (*llms.ContentResponse, error) {
	return &llms.ContentResponse{
		Choices: []*llms.ContentChoice{
			{Content: m.reply},
		},
	}, nil
}

func (m *mockRouterPromptLLM) Call(_ context.Context, _ string, _ ...llms.CallOption) (string, error) {
	return m.reply, nil
}

func TestImprovePromptWithModelBehavior(t *testing.T) {
	ctx := context.Background()

	// 1. Unclosed <think> (token exhaustion) must return an error instead of echoing rawPrompt
	thinkOnly := &mockRouterPromptLLM{reply: "<think>analyzing user draft..."}
	if _, err := service.ImprovePromptWithModel(ctx, thinkOnly, "Coding", "untuk hal-hal mengenai kodingan", "en"); err == nil {
		t.Fatalf("expected error when LLM returns empty/unclosed thinking output")
	}

	// 2. Verbatim echo must fail rather than silently succeeding with unmodified draft
	echoLLM := &mockRouterPromptLLM{reply: "untuk hal-hal mengenai kodingan"}
	if _, err := service.ImprovePromptWithModel(ctx, echoLLM, "Coding", "untuk hal-hal mengenai kodingan", "en"); err == nil {
		t.Fatalf("expected error when LLM returns unchanged draft verbatim")
	}

	// 3. Genuine rewrite updates draft and clamps overly long output cleanly to <= 480 chars
	goodReply := strings.Repeat("Route software engineering, debugging, architecture review, and test generation queries to this coding specialist. ", 6)
	rewriteLLM := &mockRouterPromptLLM{reply: goodReply}
	got, err := service.ImprovePromptWithModel(ctx, rewriteLLM, "Coding", "untuk hal-hal mengenai kodingan", "en")
	if err != nil {
		t.Fatalf("expected ImprovePromptWithModel to succeed, got %v", err)
	}
	if got == "untuk hal-hal mengenai kodingan" {
		t.Fatalf("expected rewritten prompt, got original draft")
	}
	if utf8.RuneCountInString(got) > 480 {
		t.Fatalf("expected rewritten prompt <= 480 runes, got %d", utf8.RuneCountInString(got))
	}
}

func TestGenerateRouterNameUniqueness(t *testing.T) {
	ctx := context.Background()
	collidingLLM := &mockRouterPromptLLM{reply: "Coding"}
	got, err := service.GenerateRouterNameWithModel(
		ctx,
		collidingLLM,
		model.RouterAIRequest{
			Name:          "",
			SystemPrompt:  "Help with code review",
			Language:      "en",
			ExistingNames: []string{"Coding", "General"},
		},
		[]string{"Coding 2"},
	)
	if err != nil {
		t.Fatalf("unexpected error generating unique router name: %v", err)
	}
	if strings.EqualFold(got, "Coding") || strings.EqualFold(got, "Coding 2") || strings.EqualFold(got, "General") {
		t.Fatalf("expected unique router name avoiding existing list, got %q", got)
	}
	if got != "Coding 3" {
		t.Fatalf("expected fallback disambiguation 'Coding 3', got %q", got)
	}
}

func TestGetOrchestratorSettingCascadesFromRouterEntry(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	svc := service.New(db)
	ctx := context.Background()

	prov, err := svc.SaveProvider(ctx, model.SaveProviderConfigRequest{
		ProviderType: "command_code",
		Label:        "Command Code",
		APIKey:       "cc-key",
		ModelName:    "",
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("save provider: %v", err)
	}
	rt, err := svc.CreateRouter(ctx, model.CreateRouterRequest{
		Name:         "General",
		SystemPrompt: "Everyday chat",
	})
	if err != nil {
		t.Fatalf("create router: %v", err)
	}
	if _, err := svc.AddRouterEntry(ctx, rt.ID, model.AddRouterEntryRequest{
		ProviderID:   prov.ID,
		ProviderType: prov.ProviderType,
		ModelName:    "stealth/crux-alpha:free",
		EffortLevel:  "xhigh",
	}); err != nil {
		t.Fatalf("add router entry: %v", err)
	}

	orch, err := svc.GetOrchestratorSetting(ctx)
	if err != nil {
		t.Fatalf("get orchestrator: %v", err)
	}
	if orch.ModelName != "stealth/crux-alpha:free" || orch.EffortLevel != "low" {
		t.Fatalf("expected cascaded model stealth/crux-alpha:free and low effort, got %+v", orch)
	}
}
