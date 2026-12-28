package setup_test

import (
	"archive/zip"
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"kancil/server/config"
	"kancil/server/core/vector"
	"kancil/server/modules/setup/model"
	"kancil/server/modules/setup/service"
)

type mockSetupEmbedder struct {
	dim int
}

func (m *mockSetupEmbedder) IsReady() bool { return true }
func (m *mockSetupEmbedder) ModelID() string { return "mock-minilm" }
func (m *mockSetupEmbedder) ModelPath() string { return "storage/models/mock" }
func (m *mockSetupEmbedder) Dimensions() int { return m.dim }
func (m *mockSetupEmbedder) EmbedSingle(_ context.Context, _ string) ([]float32, error) {
	vec := make([]float32, m.dim)
	vec[0] = 1.0
	return vec, nil
}
func (m *mockSetupEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i := range texts {
		vec := make([]float32, m.dim)
		vec[0] = 1.0
		out[i] = vec
	}
	return out, nil
}
func (m *mockSetupEmbedder) SetDimensions(dim int)                       { m.dim = dim }
func (m *mockSetupEmbedder) IsModelDownloaded(_ string) bool           { return true }
func (m *mockSetupEmbedder) DownloadAndInit(_ context.Context) error   { return nil }
func (m *mockSetupEmbedder) DownloadAndInitModel(_ context.Context, _ string) error { return nil }
func (m *mockSetupEmbedder) Close() error { return nil }

func newTestService(t *testing.T) *service.Service {
	t.Helper()
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory database: %v", err)
	}
	svc := service.New(db, nil)
	svc.SetStorageDir(t.TempDir())
	return svc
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

	items, err := svc.ImportFiles(context.Background(), req.MultipartForm.File["files"])
	if err != nil {
		t.Fatalf("ImportFiles failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 imported items, got %d", len(items))
	}
	var gotRule, gotSkill bool
	for _, it := range items {
		if it.Kind == "skill" && it.Slug == "sqlite" {
			gotSkill = true
		}
		if it.Kind == "rule" && it.Slug == "clean-code" {
			gotRule = true
		}
	}
	if !gotSkill || !gotRule {
		t.Fatalf("unexpected imported items: %+v", items)
	}
}

func TestImportSkillZipSavesStorageDBAndVector(t *testing.T) {
	ctx := context.Background()
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	vs, err := vector.NewSQLiteVectorStore(filepath.Join(t.TempDir(), "vector.db"), 384, "mock-minilm")
	if err != nil {
		t.Fatalf("open vector store: %v", err)
	}
	defer func() { _ = vs.Close() }()

	tmpStorage := t.TempDir()
	svc := service.New(db, &mockSetupEmbedder{dim: 384}, vs)
	svc.SetStorageDir(tmpStorage)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	files := map[string]string{
		"skills/planning-with-files/SKILL.md":           "---\nname: planning-with-files\ndescription: Persistent markdown planning for agents.\n---\n# Planning\nUse task_plan.md.",
		"skills/planning-with-files/examples.md":        "# Examples",
		"skills/planning-with-files/references/ref.md":  "# Ref",
	}
	for name, content := range files {
		fw, cErr := zw.Create(name)
		if cErr != nil {
			t.Fatal(cErr)
		}
		_, _ = fw.Write([]byte(content))
	}
	_ = zw.Close()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("files", "skills.zip")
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

	items, err := svc.ImportFiles(ctx, req.MultipartForm.File["files"])
	if err != nil {
		t.Fatalf("ImportFiles failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 grouped skill package, got %d: %+v", len(items), items)
	}
	it := items[0]
	if it.Slug != "planning-with-files" || it.FileCount != 3 || !it.VectorSynced {
		t.Fatalf("unexpected skill item: %+v", it)
	}

	// Verify files on disk under <tmpStorage>/skills/planning-with-files/
	for _, rel := range []string{"SKILL.md", "examples.md", filepath.Join("references", "ref.md")} {
		p := filepath.Join(tmpStorage, "skills", "planning-with-files", rel)
		if _, statErr := os.Stat(p); statErr != nil {
			t.Fatalf("expected saved file %s: %v", p, statErr)
		}
	}

	// Verify skills table in master.db
	var skillRow model.Skill
	if err := db.Where("slug = ?", "planning-with-files").First(&skillRow).Error; err != nil {
		t.Fatalf("expected skill row in SQLite: %v", err)
	}
	if !skillRow.VectorSynced || skillRow.FileCount != 3 {
		t.Fatalf("unexpected skill row: %+v", skillRow)
	}

	// Verify vector.db search returns the skill
	qVec := make([]float32, 384)
	qVec[0] = 1.0
	hits, err := vs.Search(ctx, "skills", qVec, 3)
	if err != nil || len(hits) != 1 || hits[0].Document.SourceID != "skill:planning-with-files" {
		t.Fatalf("expected vector search hit for skill:planning-with-files, got hits=%+v err=%v", hits, err)
	}

	// Verify DeleteImportedItem cleans up disk, DB, and vector store
	if err := svc.DeleteImportedItem(ctx, "planning-with-files"); err != nil {
		t.Fatalf("DeleteImportedItem failed: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(tmpStorage, "skills", "planning-with-files")); !os.IsNotExist(statErr) {
		t.Fatalf("expected skill dir removed")
	}
	var count int64
	db.Model(&model.Skill{}).Where("slug = ?", "planning-with-files").Count(&count)
	if count != 0 {
		t.Fatalf("expected skill row deleted, got count=%d", count)
	}
}

func TestImportOverwriteRemovesStaleSkillFiles(t *testing.T) {
	ctx := context.Background()
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	vs, err := vector.NewSQLiteVectorStore(filepath.Join(t.TempDir(), "vector.db"), 384, "mock-minilm")
	if err != nil {
		t.Fatalf("open vector store: %v", err)
	}
	defer func() { _ = vs.Close() }()

	tmpStorage := t.TempDir()
	svc := service.New(db, &mockSetupEmbedder{dim: 384}, vs)
	svc.SetStorageDir(tmpStorage)

	makeZipReq := func(files map[string]string) *http.Request {
		var zipBuf bytes.Buffer
		zw := zip.NewWriter(&zipBuf)
		for name, content := range files {
			fw, cErr := zw.Create(name)
			if cErr != nil {
				t.Fatal(cErr)
			}
			_, _ = fw.Write([]byte(content))
		}
		_ = zw.Close()

		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		part, pErr := mw.CreateFormFile("files", "skills.zip")
		if pErr != nil {
			t.Fatal(pErr)
		}
		_, _ = part.Write(zipBuf.Bytes())
		_ = mw.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/v1/setup/import", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		if parseErr := req.ParseMultipartForm(4 << 20); parseErr != nil {
			t.Fatal(parseErr)
		}
		return req
	}

	// First upload with nested wrapper path and an extra stale.md file
	req1 := makeZipReq(map[string]string{
		"bundle/nested/my-skill/SKILL.md":  "---\nname: My Skill\ndescription: v1 description\n---\n# v1",
		"bundle/nested/my-skill/stale.md":  "# old file",
	})
	items1, err := svc.ImportFiles(ctx, req1.MultipartForm.File["files"])
	if err != nil || len(items1) != 1 || items1[0].Slug != "my-skill" {
		t.Fatalf("first import failed: items=%+v err=%v", items1, err)
	}

	// Second upload with same slug, updated description, and stale.md removed
	req2 := makeZipReq(map[string]string{
		"my-skill/SKILL.md": "---\nname: My Skill\ndescription: v2 updated description\n---\n# v2",
	})
	items2, err := svc.ImportFiles(ctx, req2.MultipartForm.File["files"])
	if err != nil || len(items2) != 1 {
		t.Fatalf("second import failed: items=%+v err=%v", items2, err)
	}
	if items2[0].Description != "v2 updated description" || items2[0].FileCount != 1 {
		t.Fatalf("expected updated metadata on overwrite, got %+v", items2[0])
	}
	if _, statErr := os.Stat(filepath.Join(tmpStorage, "skills", "my-skill", "stale.md")); !os.IsNotExist(statErr) {
		t.Fatalf("expected stale.md to be removed when skill is overwritten")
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
