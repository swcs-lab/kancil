package chat_test

import (
	"context"
	"testing"

	"github.com/tmc/langchaingo/llms"

	"kancil/server/config"
	"kancil/server/modules/chat/model"
	"kancil/server/modules/chat/service"
	modelsModel "kancil/server/modules/models/model"
	setupModel "kancil/server/modules/setup/model"
)

func TestChatSessionScopingAndTitleFallback(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	ctx := context.Background()
	svc := service.New(db)

	noProj, err := svc.CreateSession(ctx, model.CreateSessionRequest{
		ID:        "chat-free-1",
		Title:     "Free Chat",
		ProjectID: nil,
	})
	if err != nil {
		t.Fatalf("create no-project session: %v", err)
	}

	projID := "01940000-0000-7000-8000-000000000001"
	_, err = svc.CreateSession(ctx, model.CreateSessionRequest{
		ID:        "chat-proj-1",
		Title:     "Project Chat",
		ProjectID: &projID,
	})
	if err != nil {
		t.Fatalf("create project session: %v", err)
	}

	freeList, err := svc.ListSessions(ctx, "")
	if err != nil || len(freeList) != 1 || freeList[0].ID != noProj.ID {
		t.Fatalf("expected 1 no-project session, got %+v (err=%v)", freeList, err)
	}

	title, err := svc.GenerateTitle(ctx, noProj.ID, model.GenerateTitleRequest{
		Prompt: "How do I configure SQLite WAL mode in Go?",
	})
	if err != nil || title == "" {
		t.Fatalf("expected generated fallback title, got %q (err=%v)", title, err)
	}
}

func TestSessionLanguagePersistenceAndSwitch(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	ctx := context.Background()
	svc := service.New(db)

	sess, err := svc.CreateSession(ctx, model.CreateSessionRequest{
		Title: "Lang Test",
	})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	// Turn 1: starts in Settings language ("en")
	if _, err := svc.SendMessage(ctx, sess.ID, model.SendMessageRequest{
		Content:  "hello there",
		Language: "en",
	}); err != nil {
		t.Fatalf("send turn 1: %v", err)
	}

	var stored model.ChatSession
	if err := db.First(&stored, "id = ?", sess.ID).Error; err != nil || stored.Language != "en" {
		t.Fatalf("expected session language 'en', got %q (err=%v)", stored.Language, err)
	}

	// Turn 2: user asks to speak Indonesian -> switches session language to "id"
	if _, err := svc.SendMessage(ctx, sess.ID, model.SendMessageRequest{
		Content:  "kamu bisa bahasa indonesia?",
		Language: "en",
	}); err != nil {
		t.Fatalf("send turn 2: %v", err)
	}

	if err := db.First(&stored, "id = ?", sess.ID).Error; err != nil || stored.Language != "id" {
		t.Fatalf("expected switched session language 'id', got %q (err=%v)", stored.Language, err)
	}

	// Turn 3: global setting/request still passes "en", session stays "id"
	if _, err := svc.SendMessage(ctx, sess.ID, model.SendMessageRequest{
		Content:  "lanjutkan sekarang",
		Language: "en",
	}); err != nil {
		t.Fatalf("send turn 3: %v", err)
	}

	if err := db.First(&stored, "id = ?", sess.ID).Error; err != nil || stored.Language != "id" {
		t.Fatalf("expected session language to remain 'id', got %q (err=%v)", stored.Language, err)
	}
}

type mockOrchestratorLLM struct {
	reply string
}

func (m *mockOrchestratorLLM) GenerateContent(_ context.Context, _ []llms.MessageContent, _ ...llms.CallOption) (*llms.ContentResponse, error) {
	return &llms.ContentResponse{
		Choices: []*llms.ContentChoice{{Content: m.reply}},
	}, nil
}

func (m *mockOrchestratorLLM) Call(_ context.Context, _ string, _ ...llms.CallOption) (string, error) {
	return m.reply, nil
}

func TestOrchestratorSelectionAndFailoverChain(t *testing.T) {
	ctx := context.Background()

	provOpenAI := setupModel.AIProvider{ID: 1, ProviderType: "openai", ModelName: "gpt-4o", IsActive: true}
	provDeepSeek := setupModel.AIProvider{ID: 2, ProviderType: "command_code", ModelName: "deepseek/deepseek-v4.1-flash", IsActive: true}
	providers := []setupModel.AIProvider{provOpenAI, provDeepSeek}

	codingRouter := modelsModel.ModelRouter{
		ID:               "r-coding",
		Name:             "Coding",
		SystemPrompt:     "Handle code tasks.",
		FallbackMode:     "router",
		FallbackRouterID: "r-research",
		Entries: []modelsModel.ModelRouterEntry{
			{ID: "e1", RouterID: "r-coding", ProviderID: 2, ProviderType: "command_code", ModelName: "deepseek/deepseek-v4.1-flash", EffortLevel: "high"},
			{ID: "e2", RouterID: "r-coding", ProviderID: 1, ProviderType: "openai", ModelName: "gpt-4o", EffortLevel: "medium"},
		},
	}
	researchRouter := modelsModel.ModelRouter{
		ID:               "r-research",
		Name:             "Research",
		SystemPrompt:     "Handle research tasks.",
		FallbackMode:     "router",
		FallbackRouterID: "r-coding", // circular check
		Entries: []modelsModel.ModelRouterEntry{
			{ID: "e3", RouterID: "r-research", ProviderID: 1, ProviderType: "openai", ModelName: "o3-mini", EffortLevel: "low"},
		},
	}
	allRouters := []modelsModel.ModelRouter{codingRouter, researchRouter}

	// 1. Orchestrator replies NONE -> bypass routers and use Orchestrator directly
	matchedNone, err := service.SelectRouterWithOrchestrator(ctx, &mockOrchestratorLLM{reply: "NONE"}, allRouters, "halo apa kabar?", "low")
	if err != nil || matchedNone != nil {
		t.Fatalf("expected nil matched router for NONE, got %+v (err=%v)", matchedNone, err)
	}
	directCands := service.BuildExecutionCandidates(providers, allRouters, matchedNone, &provOpenAI, "gpt-4o-mini", "low")
	if len(directCands) != 1 || directCands[0].RouterName != "Orchestrator" || directCands[0].ModelName != "gpt-4o-mini" {
		t.Fatalf("expected direct Orchestrator candidate, got %+v", directCands)
	}

	// 2. Orchestrator picks Coding -> builds #1 -> #2 -> Research (#3) without infinite loop
	matchedCoding, err := service.SelectRouterWithOrchestrator(ctx, &mockOrchestratorLLM{reply: "Coding"}, allRouters, "fix go bug", "low")
	if err != nil || matchedCoding == nil || matchedCoding.ID != "r-coding" {
		t.Fatalf("expected Coding router, got %+v (err=%v)", matchedCoding, err)
	}
	chainCands := service.BuildExecutionCandidates(providers, allRouters, matchedCoding, &provOpenAI, "gpt-4o-mini", "low")
	if len(chainCands) != 3 {
		t.Fatalf("expected 3 deduplicated chain candidates (#1, #2, fallback router), got %d: %+v", len(chainCands), chainCands)
	}
	if chainCands[0].RouterName != "Coding" || chainCands[1].RouterName != "Coding" || chainCands[2].RouterName != "Research" {
		t.Fatalf("unexpected per-candidate RouterName attribution: %+v", chainCands)
	}
	if chainCands[2].RouterPrompt != "Handle research tasks." {
		t.Fatalf("expected fallback candidate to carry target router prompt, got %q", chainCands[2].RouterPrompt)
	}

	// 3. Orchestrator picks General for greeting when prompt specifies General
	matchedGeneral, err := service.SelectRouterWithOrchestrator(ctx, &mockOrchestratorLLM{reply: "General"}, []modelsModel.ModelRouter{codingRouter, {
		ID:           "r-general",
		Name:         "General",
		SystemPrompt: "Everyday conversation and broad questions.",
		Entries:      []modelsModel.ModelRouterEntry{{ID: "eg", RouterID: "r-general", ProviderID: 2, ProviderType: "command_code", ModelName: "stealth/crux-alpha:free", EffortLevel: "xhigh"}},
	}}, "halo", "low")
	if err != nil || matchedGeneral == nil || matchedGeneral.Name != "General" {
		t.Fatalf("expected General router for greeting, got %+v (err=%v)", matchedGeneral, err)
	}

	// 4. Cascade orchestrator resolution works even when settings & ai_providers.model_name are both blank
	provBlank := setupModel.AIProvider{ID: 8, ProviderType: "command_code", ModelName: "", IsActive: true}
	generalRouter := modelsModel.ModelRouter{
		ID:           "r-general",
		Name:         "General",
		SystemPrompt: "Everyday conversation",
		Entries:      []modelsModel.ModelRouterEntry{{ID: "eg", RouterID: "r-general", ProviderID: 8, ProviderType: "command_code", ModelName: "stealth/crux-alpha:free", EffortLevel: "xhigh"}},
	}
	codingBlank := modelsModel.ModelRouter{
		ID:           "r-coding",
		Name:         "Coding",
		SystemPrompt: "Coding",
		Entries:      []modelsModel.ModelRouterEntry{{ID: "ec", RouterID: "r-coding", ProviderID: 8, ProviderType: "command_code", ModelName: "deepseek/deepseek-v4.1-flash", EffortLevel: "high"}},
	}
	orchProv, orchModel, orchEff := service.ResolveOrchestratorFromData(
		[]setupModel.AIProvider{provBlank},
		[]modelsModel.ModelRouter{codingBlank, generalRouter},
		0, "", "", "",
	)
	if orchProv == nil || orchModel != "stealth/crux-alpha:free" || orchEff != "low" {
		t.Fatalf("expected cascaded orchestrator stealth/crux-alpha:free with low effort, got prov=%+v model=%q eff=%q", orchProv, orchModel, orchEff)
	}
	if fb := service.FindFallbackGeneralRouter([]modelsModel.ModelRouter{codingBlank, generalRouter}); fb == nil || fb.Name != "General" {
		t.Fatalf("expected fallback general router 'General', got %+v", fb)
	}
}

func TestEmptyRoutingAutoSelectsOrchestrator(t *testing.T) {
	ctx := context.Background()
	prov := setupModel.AIProvider{
		ID:           1,
		ProviderType: "command_code",
		ModelName:    "",
		IsActive:     true,
	}
	providers := []setupModel.AIProvider{prov}

	// 1. No routers exist + saved orchestrator setting -> executes directly on Orchestrator Model
	orchProv, orchModel, orchEff := service.ResolveOrchestratorFromData(
		providers, nil, 1, "command_code", "deepseek/deepseek-v4.1-flash", "low",
	)
	if orchProv == nil || orchModel != "deepseek/deepseek-v4.1-flash" || orchEff != "low" {
		t.Fatalf("expected saved orchestrator model, got prov=%+v model=%q eff=%q", orchProv, orchModel, orchEff)
	}
	candsEmpty := service.BuildExecutionCandidates(providers, nil, nil, orchProv, orchModel, orchEff)
	if len(candsEmpty) != 1 || candsEmpty[0].RouterName != "Orchestrator" || candsEmpty[0].ModelName != "deepseek/deepseek-v4.1-flash" {
		t.Fatalf("expected 1 Orchestrator candidate when routers are empty, got %+v", candsEmpty)
	}

	// 2. Router matched whose entries reference deleted/inactive provider -> auto-falls back to Orchestrator Model
	unbackedRouter := modelsModel.ModelRouter{
		ID:           "r-stale",
		Name:         "Stale",
		FallbackMode: "error",
		Entries: []modelsModel.ModelRouterEntry{
			{ID: "e-stale", RouterID: "r-stale", ProviderID: 999, ProviderType: "removed_provider", ModelName: "old-model", EffortLevel: "high"},
		},
	}
	candsStale := service.BuildExecutionCandidates(providers, []modelsModel.ModelRouter{unbackedRouter}, &unbackedRouter, orchProv, orchModel, orchEff)
	if len(candsStale) != 1 || candsStale[0].RouterName != "Orchestrator" || candsStale[0].ModelName != "deepseek/deepseek-v4.1-flash" {
		t.Fatalf("expected unbacked router fallback to Orchestrator candidate, got %+v", candsStale)
	}
	_ = ctx
}
