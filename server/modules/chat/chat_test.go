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
		ID:          "chat-free-1",
		Title:       "Free Chat",
		ProjectPath: "",
	})
	if err != nil {
		t.Fatalf("create no-project session: %v", err)
	}

	_, err = svc.CreateSession(ctx, model.CreateSessionRequest{
		ID:          "chat-proj-1",
		Title:       "Project Chat",
		ProjectPath: "/tmp/demo",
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
