package mcp_test

import (
	"context"
	"testing"

	"kancil/server/config"
	"kancil/server/modules/mcp"
	"kancil/server/modules/mcp/model"
	"kancil/server/modules/mcp/service"
)

func TestMCPCRUDAndValidation(t *testing.T) {
	db, err := config.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	if err := mcp.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	svc := service.New(db)
	created, err := svc.Create(model.SaveMCPServerRequest{
		Name:       "filesystem",
		Transport:  "stdio",
		Command:    "npx",
		Args:       []string{"-y", "@modelcontextprotocol/server-filesystem", "/tmp"},
		Tools:      []model.MCPToolInfo{{Name: "read_file", Description: "Read a file"}},
		LastStatus: "connected",
	})
	if err != nil {
		t.Fatalf("create mcp: %v", err)
	}
	if created.ToolsCount != 1 || len(created.Tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", created.ToolsCount)
	}

	list, err := svc.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 server in list, got %d (err=%v)", len(list), err)
	}

	res, err := svc.Test(context.Background(), model.TestMCPRequest{
		Transport: "http",
		URL:       "",
	})
	if err != nil {
		t.Fatalf("test validation err: %v", err)
	}
	if res.Connected || res.Error == "" {
		t.Fatalf("expected error for empty HTTP URL, got %+v", res)
	}

	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("delete mcp: %v", err)
	}
	after, _ := svc.List()
	if len(after) != 0 {
		t.Fatalf("expected empty list after delete, got %d", len(after))
	}
}
