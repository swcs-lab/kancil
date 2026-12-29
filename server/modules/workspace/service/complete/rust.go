package complete

import "kancil/server/modules/workspace/model"

var rustCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"Vec": {
			{Label: "new", Kind: "function", Detail: "fn() -> Vec<T>"},
			{Label: "with_capacity", Kind: "function", Detail: "fn(capacity: usize) -> Vec<T>"},
			{Label: "push", Kind: "method", Detail: "fn(&mut self, value: T)"},
			{Label: "pop", Kind: "method", Detail: "fn(&mut self) -> Option<T>"},
			{Label: "len", Kind: "method", Detail: "fn(&self) -> usize"},
			{Label: "iter", Kind: "method", Detail: "fn(&self) -> Iter<'_, T>"},
		},
		"Option": {
			{Label: "Some", Kind: "constant", Detail: "Option<T>"},
			{Label: "None", Kind: "constant", Detail: "Option<T>"},
			{Label: "unwrap", Kind: "method", Detail: "fn(self) -> T"},
			{Label: "unwrap_or", Kind: "method", Detail: "fn(self, default: T) -> T"},
			{Label: "map", Kind: "method", Detail: "fn(self, f) -> Option<U>"},
		},
		"Result": {
			{Label: "Ok", Kind: "constant", Detail: "Result<T, E>"},
			{Label: "Err", Kind: "constant", Detail: "Result<T, E>"},
			{Label: "unwrap", Kind: "method", Detail: "fn(self) -> T"},
			{Label: "expect", Kind: "method", Detail: "fn(self, msg: &str) -> T"},
			{Label: "map_err", Kind: "method", Detail: "fn(self, op) -> Result<T, F>"},
		},
		"std": {
			{Label: "io", Kind: "namespace"},
			{Label: "fs", Kind: "namespace"},
			{Label: "path", Kind: "namespace"},
			{Label: "sync", Kind: "namespace"},
			{Label: "collections", Kind: "namespace"},
		},
	},
	Keywords: kwList(
		"fn", "let", "mut", "const", "struct", "enum", "impl", "trait", "pub", "use",
		"mod", "match", "if", "else", "for", "in", "while", "loop", "return", "async",
		"await", "println!", "format!", "vec!", "String", "HashMap", "Box", "Arc",
	),
}

func init() {
	Register([]string{".rs"}, StaticCatalogCompleter(rustCatalog, true))
}
