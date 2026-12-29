package complete

import "kancil/server/modules/workspace/model"

var swiftCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"URLSession": {
			{Label: "shared", Kind: "property", Detail: "URLSession"},
			{Label: "data", Kind: "method", Detail: "async throws -> (Data, URLResponse)"},
		},
		"JSONDecoder": {
			{Label: "decode", Kind: "method", Detail: "<T: Decodable>(_ type: T.Type, from data: Data) throws -> T"},
		},
		"JSONEncoder": {
			{Label: "encode", Kind: "method", Detail: "<T: Encodable>(_ value: T) throws -> Data"},
		},
	},
	Keywords: kwList(
		"func", "let", "var", "struct", "class", "enum", "protocol", "extension",
		"import", "guard", "if", "switch", "return", "async", "await", "throws",
		"print", "Task", "URL", "String", "Array", "Dictionary", "View", "body",
	),
}

func init() {
	Register([]string{".swift"}, StaticCatalogCompleter(swiftCatalog, true))
}
