package complete

import "kancil/server/modules/workspace/model"

var rubyCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"JSON": {
			{Label: "parse", Kind: "function", Detail: "(source) -> Object"},
			{Label: "generate", Kind: "function", Detail: "(obj) -> String"},
		},
		"File": {
			{Label: "read", Kind: "function", Detail: "(name) -> String"},
			{Label: "write", Kind: "function", Detail: "(name, string) -> Integer"},
			{Label: "exist?", Kind: "function", Detail: "(file_name) -> Boolean"},
		},
	},
	Keywords: kwList(
		"def", "end", "class", "module", "include", "extend", "attr_accessor",
		"puts", "print", "require", "require_relative", "each", "map", "select", "reduce",
	),
}

func init() {
	Register([]string{".rb", ".rake"}, StaticCatalogCompleter(rubyCatalog, true))
}
