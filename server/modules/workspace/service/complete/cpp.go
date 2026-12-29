package complete

import "kancil/server/modules/workspace/model"

var cppCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"std": {
			{Label: "vector", Kind: "type", Detail: "std::vector<T>"},
			{Label: "string", Kind: "type", Detail: "std::string"},
			{Label: "map", Kind: "type", Detail: "std::map<K, V>"},
			{Label: "unordered_map", Kind: "type", Detail: "std::unordered_map<K, V>"},
			{Label: "cout", Kind: "variable", Detail: "std::ostream"},
			{Label: "endl", Kind: "function", Detail: "std::endl"},
			{Label: "make_unique", Kind: "function", Detail: "std::unique_ptr<T>"},
			{Label: "make_shared", Kind: "function", Detail: "std::shared_ptr<T>"},
			{Label: "sort", Kind: "function", Detail: "(first, last)"},
		},
	},
	Keywords: kwList(
		"#include", "int", "void", "auto", "const", "constexpr", "struct", "class",
		"namespace", "template", "typename", "return", "sizeof", "printf", "malloc", "free",
		"nullptr", "std::vector", "std::string",
	),
}

func init() {
	Register([]string{".c", ".h", ".cpp", ".cc", ".cxx", ".hpp"}, StaticCatalogCompleter(cppCatalog, true))
}
