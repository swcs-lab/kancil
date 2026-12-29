package chat_test

import (
	"context"
	"testing"

	"kancil/server/config"
	"kancil/server/modules/chat/model"
	"kancil/server/modules/chat/service"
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
