package memory_test

import (
	"context"
	"testing"

	"kancil/server/config"
	"kancil/server/modules/memory/model"
	"kancil/server/modules/memory/service"
)

func TestMemoryBankRetainRecallAndMentalModels(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}

	ctx := context.Background()
	svc := service.New(db, nil, nil)

	banks, err := svc.ListBanks(ctx)
	if err != nil || len(banks) == 0 {
		t.Fatalf("expected default bank, got %d (err=%v)", len(banks), err)
	}

	item, err := svc.Retain(ctx, model.RetainMemoryRequest{
		BankID:  banks[0].ID,
		Content: "Kancil uses Pure-Go SQLite with WAL mode",
		Kind:    "world",
		Tags:    "sqlite,architecture",
	})
	if err != nil {
		t.Fatalf("retain failed: %v", err)
	}

	recalled, err := svc.Recall(ctx, model.RecallMemoryRequest{
		BankID: banks[0].ID,
		Query:  "SQLite",
	})
	if err != nil || len(recalled) != 1 || recalled[0].ID != item.ID {
		t.Fatalf("expected 1 recalled memory, got %+v (err=%v)", recalled, err)
	}

	mm, err := svc.CreateMentalModel(ctx, model.CreateMentalModelRequest{
		BankID:      banks[0].ID,
		Name:        "Storage",
		SourceQuery: "SQLite",
	})
	if err != nil {
		t.Fatalf("create mental model failed: %v", err)
	}
	refreshed, err := svc.RefreshMentalModel(ctx, mm.ID)
	if err != nil || refreshed.Content == "" {
		t.Fatalf("expected refreshed mental model content, got %+v (err=%v)", refreshed, err)
	}
}
