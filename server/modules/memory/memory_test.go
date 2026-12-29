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

func TestMemoryGraphMappingAndCounts(t *testing.T) {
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
	bankID := banks[0].ID

	w1, err := svc.Retain(ctx, model.RetainMemoryRequest{
		BankID:  bankID,
		Content: "GoFiber v2 HTTP router serves embedded SPA assets efficiently.",
		Kind:    "world",
		Tags:    "gofiber,backend",
		Context: "architecture-session",
	})
	if err != nil {
		t.Fatalf("retain world 1: %v", err)
	}
	if _, err := svc.Retain(ctx, model.RetainMemoryRequest{
		BankID:  bankID,
		Content: "GoFiber v2 middleware handles JWT authentication and embedded SPA routes.",
		Kind:    "world",
		Tags:    "gofiber,security",
		Context: "architecture-session",
	}); err != nil {
		t.Fatalf("retain world 2: %v", err)
	}
	if _, err := svc.Retain(ctx, model.RetainMemoryRequest{
		BankID:  bankID,
		Content: "Executed go test across all backend modules without errors.",
		Kind:    "experience",
		Tags:    "testing",
	}); err != nil {
		t.Fatalf("retain experience: %v", err)
	}
	if _, err := svc.Retain(ctx, model.RetainMemoryRequest{
		BankID:        bankID,
		Content:       "User prefers GoFiber v2 and Pure-Go SQLite across services.",
		Kind:          "observation",
		Tags:          "preference,gofiber",
		Scope:         "architecture",
		SourceFactIDs: "1,2",
	}); err != nil {
		t.Fatalf("retain observation: %v", err)
	}

	worldGraph, err := svc.GetMemoryGraph(ctx, model.MemoryGraphQuery{
		BankID: bankID,
		Kind:   "world",
	})
	if err != nil {
		t.Fatalf("GetMemoryGraph world failed: %v", err)
	}
	if worldGraph.Counts.World != 2 || worldGraph.Counts.Experience != 1 || worldGraph.Counts.Observation != 1 {
		t.Fatalf("unexpected section counts: %+v", worldGraph.Counts)
	}
	if len(worldGraph.Nodes) != 2 || len(worldGraph.Links) == 0 {
		t.Fatalf("expected 2 world nodes with computed links, got nodes=%d links=%d", len(worldGraph.Nodes), len(worldGraph.Links))
	}
	_ = w1

	obsGraph, err := svc.GetMemoryGraph(ctx, model.MemoryGraphQuery{
		BankID: bankID,
		Kind:   "observation",
	})
	if err != nil {
		t.Fatalf("GetMemoryGraph observation failed: %v", err)
	}
	if len(obsGraph.Scopes) != 1 || obsGraph.Scopes[0] != "architecture" {
		t.Fatalf("expected observation scope 'architecture', got %+v", obsGraph.Scopes)
	}
	if len(obsGraph.Nodes) != 1 || obsGraph.Nodes[0].SourceFactCount != 2 {
		t.Fatalf("expected 1 observation node with SourceFactCount=2, got %+v", obsGraph.Nodes)
	}
}
