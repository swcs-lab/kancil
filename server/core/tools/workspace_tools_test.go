package tools_test

import (
	"context"
	"strings"
	"testing"

	"kancil/server/core/tools"
)

func TestWorkspaceToolsCRUDAndSandbox(t *testing.T) {
	root := t.TempDir()
	defs, execs := tools.BuildWorkspaceTools(root)
	if len(defs) != 8 {
		t.Fatalf("expected 8 tools, got %d", len(defs))
	}

	ctx := context.Background()

	if _, err := execs["create_folder"](ctx, `{"path":"sub"}`); err != nil {
		t.Fatalf("create_folder: %v", err)
	}
	if _, err := execs["write_file"](ctx, `{"path":"sub/hello.txt","content":"hello world"}`); err != nil {
		t.Fatalf("write_file: %v", err)
	}
	out, err := execs["read_file"](ctx, `{"path":"sub/hello.txt"}`)
	if err != nil || out != "hello world" {
		t.Fatalf("read_file got %q (err=%v)", out, err)
	}
	if _, err := execs["edit_file"](ctx, `{"path":"sub/hello.txt","target":"world","replacement":"kancil"}`); err != nil {
		t.Fatalf("edit_file: %v", err)
	}
	if _, err := execs["rename_or_move"](ctx, `{"source":"sub/hello.txt","destination":"sub/greet.txt"}`); err != nil {
		t.Fatalf("rename_or_move: %v", err)
	}
	searchOut, err := execs["search_files"](ctx, `{"query":"kancil"}`)
	if err != nil || !strings.Contains(searchOut, "greet.txt") {
		t.Fatalf("search_files got %q (err=%v)", searchOut, err)
	}
	if _, err := execs["read_file"](ctx, `{"path":"../../etc/passwd"}`); err == nil {
		t.Fatalf("expected path traversal error")
	}
	if _, err := execs["delete_path"](ctx, `{"path":"sub/greet.txt"}`); err != nil {
		t.Fatalf("delete_path: %v", err)
	}
}
