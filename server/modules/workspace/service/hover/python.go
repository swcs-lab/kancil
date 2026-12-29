package hover

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

var pyHoverImportRe = regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*)(?:\s+as\s+([A-Za-z_][A-Za-z0-9_]*))?`)

func init() {
	Register([]string{".py", ".pyw"}, hoverPython)
}

func hoverPython(ctx context.Context, req Request) (model.HoverInfoDTO, bool) {
	if req.Qualifier != "" {
		mod := resolvePyModule(req.Content, req.Qualifier)
		if info, ok := inspectPythonHover(ctx, mod, req.Symbol); ok {
			return info, true
		}
	}
	if info, ok := inspectPythonHover(ctx, "builtins", req.Symbol); ok {
		return info, true
	}
	return resolveGenericHover(ctx, req)
}

func resolvePyModule(content, qual string) string {
	for _, ln := range strings.Split(content, "\n") {
		if m := pyHoverImportRe.FindStringSubmatch(ln); len(m) >= 2 {
			mod, alias := m[1], m[2]
			if alias == "" {
				parts := strings.Split(mod, ".")
				alias = parts[len(parts)-1]
			}
			if alias == qual {
				return mod
			}
		}
	}
	return qual
}

func inspectPythonHover(ctx context.Context, moduleName, sym string) (model.HoverInfoDTO, bool) {
	for _, part := range []string{moduleName, sym} {
		for _, r := range part {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '.' {
				return model.HoverInfoDTO{}, false
			}
		}
	}
	script := `import importlib, inspect, json, sys
mod = importlib.import_module(sys.argv[1])
obj = getattr(mod, sys.argv[2], None)
if obj is None:
    sys.exit(1)
try:
    sig = f"{sys.argv[2]}{inspect.signature(obj)}"
except Exception:
    sig = f"{sys.argv[2]}: {type(obj).__name__}"
kind = 'class' if inspect.isclass(obj) else ('function' if callable(obj) else 'variable')
doc = inspect.getdoc(obj) or ''
print(json.dumps({'symbol': sys.argv[2], 'signature': sig, 'documentation': doc[:600], 'kind': kind, 'source': sys.argv[1]}))`
	rawOut, err := langutil.RunStdinCheck(ctx, "python3", []string{"-c", script, moduleName, sym}, "")
	if err != nil {
		return model.HoverInfoDTO{}, false
	}
	var out model.HoverInfoDTO
	if json.Unmarshal([]byte(strings.TrimSpace(rawOut)), &out) != nil || out.Signature == "" {
		return model.HoverInfoDTO{}, false
	}
	return out, true
}
