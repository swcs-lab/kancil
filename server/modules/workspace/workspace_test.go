package workspace_test

import (
	"os"
	"path/filepath"
	"testing"

	"kancil/server/modules/workspace/service"
)

func TestWorkspaceTreeAndPathTraversalGuard(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "server"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "README.md"), []byte("# Kancil"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "server", "main.go"), []byte("package main"), 0o640); err != nil {
		t.Fatal(err)
	}

	svc := service.NewWithRoot(nil, tmp)

	entries, err := svc.ListTree("")
	if err != nil {
		t.Fatalf("ListTree root failed: %v", err)
	}
	if len(entries) != 2 || !entries[0].IsDir || entries[0].Name != "server" || entries[1].Name != "README.md" {
		t.Fatalf("unexpected root entries: %+v", entries)
	}

	// Path traversal attempts clean to root inside sandbox, never escaping tmp
	fileDTO, err := svc.ReadFile("../../README.md")
	if err != nil || fileDTO.Content != "# Kancil" {
		t.Fatalf("expected sandboxed read of README.md, got dto=%+v err=%v", fileDTO, err)
	}
}

func TestParsePorcelainAndNumstat(t *testing.T) {
	numstat := service.ParseNumstat("14\t3\tweb/src/App.vue\n2\t0\tmain.go\n")
	if numstat["web/src/App.vue"] != [2]int{14, 3} {
		t.Fatalf("unexpected numstat: %+v", numstat)
	}

	porcelain := "## main...origin/main [ahead 2]\n M web/src/App.vue\n?? newfile.txt\n"
	dto := service.ParsePorcelainStatus(porcelain, numstat)
	if dto.Branch != "main" || dto.Ahead != 2 || len(dto.Changes) != 2 {
		t.Fatalf("unexpected git status dto: %+v", dto)
	}
	if dto.Changes[0].Status != "M" || dto.Changes[0].Additions != 14 || dto.Changes[0].Deletions != 3 {
		t.Fatalf("unexpected first change: %+v", dto.Changes[0])
	}
	if dto.Changes[1].Status != "U" || dto.Changes[1].Name != "newfile.txt" {
		t.Fatalf("unexpected second change: %+v", dto.Changes[1])
	}
}
