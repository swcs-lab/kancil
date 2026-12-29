package workspace_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"kancil/server/modules/workspace/model"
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

	entries, err := svc.ListTree("", "")
	if err != nil {
		t.Fatalf("ListTree root failed: %v", err)
	}
	if len(entries) != 2 || !entries[0].IsDir || entries[0].Name != "server" || entries[1].Name != "README.md" {
		t.Fatalf("unexpected root entries: %+v", entries)
	}

	// Path traversal attempts clean to root inside sandbox, never escaping tmp
	fileDTO, err := svc.ReadFile("", "../../README.md")
	if err != nil || fileDTO.Content != "# Kancil" {
		t.Fatalf("expected sandboxed read of README.md, got dto=%+v err=%v", fileDTO, err)
	}

	// BrowseDirs lists subdirectories only
	browsed, err := svc.BrowseDirs(tmp)
	if err != nil || len(browsed.Entries) != 1 || browsed.Entries[0].Name != "server" {
		t.Fatalf("unexpected browse result: %+v err=%v", browsed, err)
	}
}

func TestParsePorcelainAndGraphLog(t *testing.T) {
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

	graphRaw := "__KANCIL_COMMIT__23c01d1000|23c01d1|1111111|jefripunza|j@example.com|Dec 28, 2026 at 2:25 PM|16 hours ago|HEAD -> main|ci: replace AI release notes\n 2 files changed, 157 insertions(+), 253 deletions(-)\n"
	commits := service.ParseGitGraphLog(graphRaw)
	if len(commits) != 1 || commits[0].ShortHash != "23c01d1" || commits[0].FilesChanged != 2 || commits[0].Additions != 157 || commits[0].Deletions != 253 {
		t.Fatalf("unexpected parsed graph commits: %+v", commits)
	}
}

func TestDiagnoseGoCode(t *testing.T) {
	tmp := t.TempDir()
	svc := service.NewWithRoot(nil, tmp)
	ctx := context.Background()

	okDiags := svc.DiagnoseCode(ctx, tmp, "main.go", "package main\nfunc main() {}\n")
	if len(okDiags) != 0 {
		t.Fatalf("expected 0 diagnostics for valid go code, got %+v", okDiags)
	}

	// Syntax error: trailing dot before brace
	errDiags := svc.DiagnoseCode(ctx, tmp, "main.go", "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.\n}\n")
	if len(errDiags) == 0 || errDiags[0].Severity != "error" {
		t.Fatalf("expected syntax error for broken go code, got %+v", errDiags)
	}

	// Type error: undefined fmt.P
	typeErrDiags := svc.DiagnoseCode(ctx, tmp, "main.go", "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.P\n}\n")
	if len(typeErrDiags) == 0 || typeErrDiags[0].Source != "go/types" {
		t.Fatalf("expected go/types undefined fmt.P error, got %+v", typeErrDiags)
	}

	// JSON syntax error
	jsonDiags := svc.DiagnoseCode(ctx, tmp, "config.json", "{\n  \"a\": \n}")
	if len(jsonDiags) == 0 || jsonDiags[0].Source != "json" {
		t.Fatalf("expected json diagnostic error, got %+v", jsonDiags)
	}

	// XML well-formedness error
	xmlDiags := svc.DiagnoseCode(ctx, tmp, "layout.xml", "<root><unclosed></root>")
	if len(xmlDiags) == 0 || xmlDiags[0].Source != "xml" {
		t.Fatalf("expected xml diagnostic error, got %+v", xmlDiags)
	}

	// Rust / TS balanced delimiter error
	rustDiags := svc.DiagnoseCode(ctx, tmp, "lib.rs", "fn main() {\n    let v = vec![1, 2;\n}")
	if len(rustDiags) == 0 || rustDiags[0].Severity != "error" {
		t.Fatalf("expected rust delimiter error, got %+v", rustDiags)
	}
}

func TestCompleteGoCode(t *testing.T) {
	tmp := t.TempDir()
	svc := service.NewWithRoot(nil, tmp)
	ctx := context.Background()

	src := "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.P\n}\n"
	items := svc.CompleteCode(ctx, model.CompleteCodeRequest{
		Root:     tmp,
		FilePath: "main.go",
		Content:  src,
		Line:     4,
		Column:   7,
	})
	foundPrintln := false
	for _, it := range items {
		if it.Label == "Println" {
			foundPrintln = true
			break
		}
	}
	if !foundPrintln {
		t.Fatalf("expected Println completion from fmt., got %+v", items)
	}

	rustItems := svc.CompleteCode(ctx, model.CompleteCodeRequest{
		Root:     tmp,
		FilePath: "main.rs",
		Content:  "fn main() { Vec::",
		Line:     1,
		Column:   18,
	})
	if len(rustItems) == 0 {
		t.Fatalf("expected Rust Vec:: completions")
	}

	sqlItems := svc.CompleteCode(ctx, model.CompleteCodeRequest{
		Root:     tmp,
		FilePath: "query.sql",
		Content:  "SEL",
		Line:     1,
		Column:   4,
	})
	if len(sqlItems) == 0 || sqlItems[0].Label != "SELECT" {
		t.Fatalf("expected SQL SELECT completion, got %+v", sqlItems)
	}

	tsItems := svc.CompleteCode(ctx, model.CompleteCodeRequest{
		Root:     tmp,
		FilePath: "app.ts",
		Content:  "console.l",
		Line:     1,
		Column:   10,
	})
	if len(tsItems) == 0 || tsItems[0].Label != "log" {
		t.Fatalf("expected TS console.log completion, got %+v", tsItems)
	}
}

func TestHoverMultiLanguage(t *testing.T) {
	tmp := t.TempDir()
	svc := service.NewWithRoot(nil, tmp)
	ctx := context.Background()

	// Sibling file with documented Go helper
	if err := os.WriteFile(filepath.Join(tmp, "greet.go"), []byte("package main\n\n// greet builds a friendly greeting.\nfunc greet(name string) string { return \"Hello, \" + name }\n"), 0o640); err != nil {
		t.Fatal(err)
	}

	mainSrc := "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.Println(greet(\"World\"))\n}\n"

	// Hovering Println in fmt.Println(...)
	printlnHover := svc.HoverCode(ctx, model.HoverCodeRequest{
		Root:     tmp,
		FilePath: "main.go",
		Content:  mainSrc,
		Line:     4,
		Column:   8,
	})
	if printlnHover.Symbol != "Println" || printlnHover.Signature == "" || printlnHover.Documentation == "" {
		t.Fatalf("expected rich Println hover signature and Go stdlib doc, got %+v", printlnHover)
	}

	// Hovering sibling greet(...)
	greetHover := svc.HoverCode(ctx, model.HoverCodeRequest{
		Root:     tmp,
		FilePath: "main.go",
		Content:  mainSrc,
		Line:     4,
		Column:   15,
	})
	if greetHover.Symbol != "greet" || greetHover.Signature == "" || greetHover.Documentation == "" {
		t.Fatalf("expected sibling greet hover signature and doc comment, got %+v", greetHover)
	}

	// Hovering TS console.log
	tsHover := svc.HoverCode(ctx, model.HoverCodeRequest{
		Root:     tmp,
		FilePath: "app.ts",
		Content:  "console.log('hi')",
		Line:     1,
		Column:   10,
	})
	if tsHover.Symbol != "log" || tsHover.Signature == "" {
		t.Fatalf("expected TS console.log hover info, got %+v", tsHover)
	}
}
