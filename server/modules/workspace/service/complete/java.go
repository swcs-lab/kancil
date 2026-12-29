package complete

import "kancil/server/modules/workspace/model"

var jvmCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"System": {
			{Label: "out", Kind: "field", Detail: "PrintStream"},
			{Label: "err", Kind: "field", Detail: "PrintStream"},
			{Label: "currentTimeMillis", Kind: "function", Detail: "long"},
			{Label: "exit", Kind: "function", Detail: "(int status) -> void"},
		},
		"out": {
			{Label: "println", Kind: "method", Detail: "(Object x) -> void"},
			{Label: "print", Kind: "method", Detail: "(Object x) -> void"},
			{Label: "printf", Kind: "method", Detail: "(String format, Object... args)"},
		},
		"Collections": {
			{Label: "sort", Kind: "function", Detail: "(List<T> list)"},
			{Label: "emptyList", Kind: "function", Detail: "<T>() -> List<T>"},
			{Label: "unmodifiableList", Kind: "function", Detail: "(List<T> list)"},
		},
		"Optional": {
			{Label: "of", Kind: "function", Detail: "<T>(T value) -> Optional<T>"},
			{Label: "ofNullable", Kind: "function", Detail: "<T>(T value) -> Optional<T>"},
			{Label: "empty", Kind: "function", Detail: "<T>() -> Optional<T>"},
			{Label: "orElse", Kind: "method", Detail: "(T other) -> T"},
		},
	},
	Keywords: kwList(
		"public", "private", "protected", "class", "interface", "record", "enum",
		"static", "final", "void", "return", "new", "var", "val", "fun", "data",
		"suspend", "override", "implements", "extends", "List", "Map", "Set", "Stream",
	),
}

func init() {
	Register([]string{".java", ".kt", ".kts", ".scala", ".groovy"}, StaticCatalogCompleter(jvmCatalog, true))
}
