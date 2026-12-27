package setup_test

import (
	"archive/zip"
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"kancil/server/config"
	"kancil/server/modules/setup/model"
	"kancil/server/modules/setup/service"
)

func newTestService(t *testing.T) *service.Service {
	t.Helper()
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory database: %v", err)
	}
	return service.New(db)
}

func TestSetupLifecycleAndPasswordVerification(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	status, err := svc.GetStatus(ctx)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}
	if status.Initialized {
		t.Fatalf("expected fresh DB to have initialized=false")
	}

	summaryRes := svc.GenerateSummary(ctx, model.GenerateSummaryRequest{
		ProviderType:    "gemini",
		ProviderLabel:   "Gemini",
		ModelName:       "gemini-2.0-flash",
		PersonaName:     "Kancil Helper",
		PasswordEnabled: true,
	})
	if summaryRes.Summary == "" {
		t.Fatalf("expected non-empty fallback summary")
	}

	// Mismatched passwords must fail.
	_, err = svc.CompleteSetup(ctx, model.CompleteSetupRequest{
		ProviderType:    "gemini",
		PasswordEnabled: true,
		NewPassword:     "secret123",
		ConfirmPassword: "wrong",
	})
	if err == nil {
		t.Fatalf("expected error on mismatched passwords")
	}

	completed, err := svc.CompleteSetup(ctx, model.CompleteSetupRequest{
		ProviderType:    "gemini",
		ProviderLabel:   "Gemini",
		APIKey:          "test-key",
		ModelName:       "gemini-2.0-flash",
		PersonaName:     "Kancil Helper",
		PersonaPrompt:   "Be concise.",
		PasswordEnabled: true,
		NewPassword:     "secret123",
		ConfirmPassword: "secret123",
		Summary:         summaryRes.Summary,
		ImportedItems: []model.ImportedItemDTO{
			{Kind: "skill", Name: "go-helper", Filename: "skills/go-helper/SKILL.md", Content: "# Go Helper"},
		},
	})
	if err != nil {
		t.Fatalf("CompleteSetup failed: %v", err)
	}
	if !completed.Initialized || !completed.PasswordRequired || completed.ImportedCount != 1 {
		t.Fatalf("unexpected completed status: %+v", completed)
	}
	if completed.ActiveProvider == nil || completed.ActiveProvider.ProviderType != "gemini" || !completed.ActiveProvider.HasAPIKey {
		t.Fatalf("unexpected active provider: %+v", completed.ActiveProvider)
	}

	ok, err := svc.VerifyPassword(ctx, "secret123")
	if err != nil || !ok {
		t.Fatalf("expected password verification to succeed, err=%v ok=%v", err, ok)
	}
	ok, err = svc.VerifyPassword(ctx, "badpass")
	if err != nil || ok {
		t.Fatalf("expected wrong password to fail, err=%v ok=%v", err, ok)
	}
}

func TestImportZipAndMarkdown(t *testing.T) {
	svc := newTestService(t)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	f1, err := zw.Create("skills/sqlite/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f1.Write([]byte("# SQLite Skill"))
	f2, err := zw.Create("rules/clean-code.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f2.Write([]byte("# Clean Code Rule"))
	_ = zw.Close()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("files", "bundle.zip")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(zipBuf.Bytes())
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/setup/import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if err := req.ParseMultipartForm(4 << 20); err != nil {
		t.Fatal(err)
	}

	items, err := svc.ImportFiles(req.MultipartForm.File["files"])
	if err != nil {
		t.Fatalf("ImportFiles failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 imported items, got %d", len(items))
	}
	if items[0].Kind != "skill" || items[0].Name != "sqlite" {
		t.Fatalf("unexpected first item: %+v", items[0])
	}
	if items[1].Kind != "rule" || items[1].Name != "clean-code" {
		t.Fatalf("unexpected second item: %+v", items[1])
	}
}

func TestProviderConnectionValidation(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	// Missing model_name must fail.
	resNoModel := svc.TestConnection(ctx, model.TestConnectionRequest{
		ProviderType: "command_code",
		APIKey:       "test-key",
		ModelName:    "",
	})
	if resNoModel.Connected {
		t.Fatalf("expected connected=false when model_name is empty")
	}

	// Missing api_key for non-local provider must fail.
	res := svc.TestConnection(ctx, model.TestConnectionRequest{
		ProviderType: "command_code",
		APIKey:       "",
		ModelName:    "claude-sonnet-4",
	})
	if res.Connected {
		t.Fatalf("expected connected=false when api_key is empty for command_code")
	}

	// OpenAI Compatible without Base URL must return empty models and an error.
	models, errMsg := svc.ListModels(ctx, model.TestConnectionRequest{
		ProviderType: "openai_compatible",
		BaseURL:      "",
	})
	if len(models) != 0 || errMsg == "" {
		t.Fatalf("expected empty models and error for openai_compatible without base_url, got models=%v err=%q", models, errMsg)
	}
}
