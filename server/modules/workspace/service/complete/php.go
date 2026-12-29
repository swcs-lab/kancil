package complete

import "kancil/server/modules/workspace/model"

var phpCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"PDO": {
			{Label: "prepare", Kind: "method", Detail: "(string $query) -> PDOStatement"},
			{Label: "query", Kind: "method", Detail: "(string $query) -> PDOStatement"},
			{Label: "lastInsertId", Kind: "method", Detail: "() -> string"},
		},
	},
	Keywords: kwList(
		"function", "class", "interface", "trait", "enum", "public", "private", "protected",
		"static", "readonly", "namespace", "use", "return", "match", "echo", "array_map",
		"array_filter", "array_merge", "json_encode", "json_decode", "str_contains", "preg_match",
	),
}

func init() {
	Register([]string{".php"}, StaticCatalogCompleter(phpCatalog, true))
}
