package complete

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

var pyImportAliasRe = regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*)(?:\s+as\s+([A-Za-z_][A-Za-z0-9_]*))?`)

var pythonCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"os": {
			{Label: "path", Kind: "namespace", Detail: "os.path"},
			{Label: "environ", Kind: "variable", Detail: "os._Environ"},
			{Label: "getcwd", Kind: "function", Detail: "() -> str"},
			{Label: "listdir", Kind: "function", Detail: "(path='.') -> list[str]"},
			{Label: "makedirs", Kind: "function", Detail: "(name, exist_ok=False)"},
			{Label: "getenv", Kind: "function", Detail: "(key, default=None)"},
		},
		"json": {
			{Label: "loads", Kind: "function", Detail: "(s: str) -> Any"},
			{Label: "dumps", Kind: "function", Detail: "(obj: Any) -> str"},
			{Label: "load", Kind: "function", Detail: "(fp) -> Any"},
			{Label: "dump", Kind: "function", Detail: "(obj, fp)"},
		},
		"sys": {
			{Label: "argv", Kind: "variable", Detail: "list[str]"},
			{Label: "exit", Kind: "function", Detail: "(status=0)"},
			{Label: "stdin", Kind: "variable"},
			{Label: "stdout", Kind: "variable"},
			{Label: "stderr", Kind: "variable"},
		},
		"math": {
			{Label: "sqrt", Kind: "function", Detail: "(x: float) -> float"},
			{Label: "floor", Kind: "function", Detail: "(x: float) -> int"},
			{Label: "ceil", Kind: "function", Detail: "(x: float) -> int"},
			{Label: "pi", Kind: "constant", Detail: "float"},
		},
	},
	Keywords: kwList(
		"def", "class", "import", "from", "as", "return", "if", "elif", "else",
		"for", "while", "in", "try", "except", "finally", "with", "async", "await",
		"yield", "lambda", "print", "len", "range", "enumerate", "zip", "isinstance",
		"True", "False", "None",
	),
}

func init() {
	Register([]string{".py", ".pyw"}, completePython)
}

func completePython(ctx context.Context, req Request) []model.CompletionItemDTO {
	if req.Qualifier != "" {
		if items := inspectPythonModule(ctx, req.Content, req.Qualifier); len(items) > 0 {
			return items
		}
	}
	return StaticCatalogCompleter(pythonCatalog, true)(ctx, req)
}

func inspectPythonModule(ctx context.Context, content, qual string) []model.CompletionItemDTO {
	moduleName := qual
	for _, ln := range strings.Split(content, "\n") {
		if m := pyImportAliasRe.FindStringSubmatch(ln); len(m) >= 2 {
			mod, alias := m[1], m[2]
			if alias == "" {
				parts := strings.Split(mod, ".")
				alias = parts[len(parts)-1]
			}
			if alias == qual {
				moduleName = mod
				break
			}
		}
	}
	for _, r := range moduleName {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '.' {
			return nil
		}
	}
	script := `import importlib, inspect, json, sys
mod = importlib.import_module(sys.argv[1])
out = []
for name in dir(mod):
    if name.startswith('_'):
        continue
    val = getattr(mod, name, None)
    kind = 'class' if inspect.isclass(val) else ('function' if callable(val) else 'variable')
    out.append({'label': name, 'kind': kind})
print(json.dumps(out[:100]))`
	rawOut, err := langutil.RunStdinCheck(ctx, "python3", []string{"-c", script, moduleName}, "")
	if err != nil {
		return nil
	}
	var parsed []model.CompletionItemDTO
	if json.Unmarshal([]byte(strings.TrimSpace(rawOut)), &parsed) != nil {
		return nil
	}
	return parsed
}
