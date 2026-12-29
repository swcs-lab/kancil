package complete

import "kancil/server/modules/workspace/model"

var dartCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"Future": {
			{Label: "value", Kind: "function", Detail: "Future<T>.value(T)"},
			{Label: "wait", Kind: "function", Detail: "Future.wait(Iterable<Future>)"},
			{Label: "delayed", Kind: "function", Detail: "Future.delayed(Duration)"},
		},
		"json": {
			{Label: "decode", Kind: "function", Detail: "(String source) -> dynamic"},
			{Label: "encode", Kind: "function", Detail: "(Object? object) -> String"},
		},
	},
	Keywords: kwList(
		"void", "final", "const", "var", "late", "class", "extends", "implements",
		"mixin", "async", "await", "Future", "Stream", "print", "Widget",
		"StatelessWidget", "StatefulWidget", "BuildContext", "jsonDecode", "jsonEncode",
	),
}

func init() {
	Register([]string{".dart"}, StaticCatalogCompleter(dartCatalog, true))
}
