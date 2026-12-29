package complete

import "kancil/server/modules/workspace/model"

var csharpCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"Console": {
			{Label: "WriteLine", Kind: "function", Detail: "(string? value) -> void"},
			{Label: "Write", Kind: "function", Detail: "(string? value) -> void"},
			{Label: "ReadLine", Kind: "function", Detail: "() -> string?"},
		},
		"Enumerable": {
			{Label: "Range", Kind: "function", Detail: "(int start, int count) -> IEnumerable<int>"},
			{Label: "Empty", Kind: "function", Detail: "<T>() -> IEnumerable<T>"},
		},
		"File": {
			{Label: "ReadAllTextAsync", Kind: "function", Detail: "(string path) -> Task<string>"},
			{Label: "WriteAllTextAsync", Kind: "function", Detail: "(string path, string contents) -> Task"},
			{Label: "Exists", Kind: "function", Detail: "(string? path) -> bool"},
		},
		"JsonSerializer": {
			{Label: "Serialize", Kind: "function", Detail: "<T>(T value) -> string"},
			{Label: "Deserialize", Kind: "function", Detail: "<T>(string json) -> T?"},
		},
	},
	Keywords: kwList(
		"public", "private", "class", "record", "interface", "struct", "async", "await",
		"Task", "var", "using", "namespace", "return", "List", "Dictionary", "IEnumerable",
	),
}

func init() {
	Register([]string{".cs"}, StaticCatalogCompleter(csharpCatalog, true))
}
