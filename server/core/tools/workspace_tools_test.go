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
	if len(defs) != 9 {
		t.Fatalf("expected 9 tools, got %d", len(defs))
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
	cmdOut, err := execs["execute_command"](ctx, `{"command":"echo ok"}`)
	if err != nil || !strings.Contains(cmdOut, "ok") {
		t.Fatalf("execute_command got %q (err=%v)", cmdOut, err)
	}

	if req, _ := tools.RequiresApproval("review", "write_file", `{}`); !req {
		t.Fatalf("expected review mode to require approval for write_file")
	}
	if req, _ := tools.RequiresApproval("auto", "write_file", `{}`); req {
		t.Fatalf("expected auto mode to allow write_file")
	}
	if req, _ := tools.RequiresApproval("auto", "delete_path", `{}`); !req {
		t.Fatalf("expected auto mode to require approval for delete_path")
	}
	if req, _ := tools.RequiresApproval("auto", "execute_command", `{"command":"rm -rf foo"}`); !req {
		t.Fatalf("expected auto mode to require approval for rm command")
	}
	if req, _ := tools.RequiresApproval("turbo", "delete_path", `{}`); req {
		t.Fatalf("expected turbo mode to allow delete_path without approval")
	}
}

func TestFreeToolsUnrestrictedAndSearchRoot(t *testing.T) {
	dir := t.TempDir()
	defs, execs := tools.BuildFreeTools()
	if len(defs) != 9 {
		t.Fatalf("expected 9 free tools, got %d", len(defs))
	}
	ctx := context.Background()
	filePath := dir + "/sample.txt"
	if _, err := execs["write_file"](ctx, `{"path":"`+filePath+`","content":"free tool content"}`); err != nil {
		t.Fatalf("free write_file: %v", err)
	}
	out, err := execs["read_file"](ctx, `{"path":"`+filePath+`"}`)
	if err != nil || out != "free tool content" {
		t.Fatalf("free read_file got %q (err=%v)", out, err)
	}
	searchOut, err := execs["search_files"](ctx, `{"query":"free tool","root":"`+dir+`"}`)
	if err != nil || !strings.Contains(searchOut, "sample.txt") {
		t.Fatalf("free search_files got %q (err=%v)", searchOut, err)
	}
	cmdOut, err := execs["execute_command"](ctx, `{"command":"pwd","cwd":"`+dir+`"}`)
	if err != nil || strings.TrimSpace(cmdOut) == "" {
		t.Fatalf("free execute_command got %q (err=%v)", cmdOut, err)
	}
}
