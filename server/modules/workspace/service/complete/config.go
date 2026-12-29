package complete

import "kancil/server/modules/workspace/model"

var (
	dockerCatalog = Catalog{
		Keywords: kwList("FROM", "WORKDIR", "COPY", "ADD", "RUN", "ENV", "ARG", "EXPOSE", "USER", "VOLUME", "ENTRYPOINT", "CMD"),
	}
	protoCatalog = Catalog{
		Keywords: kwList("syntax", "package", "import", "option", "message", "service", "rpc", "returns", "repeated", "optional", "enum", "map", "string", "int64", "bool"),
	}
	graphqlCatalog = Catalog{
		Keywords: kwList("type", "query", "mutation", "subscription", "input", "enum", "interface", "union", "scalar", "fragment", "ID", "String", "Int", "Float", "Boolean"),
	}
	luaCatalog = Catalog{
		Members: map[string][]model.CompletionItemDTO{
			"table":  {{Label: "insert", Kind: "function"}, {Label: "remove", Kind: "function"}, {Label: "sort", Kind: "function"}, {Label: "concat", Kind: "function"}},
			"string": {{Label: "sub", Kind: "function"}, {Label: "find", Kind: "function"}, {Label: "gmatch", Kind: "function"}, {Label: "format", Kind: "function"}},
			"math":   {{Label: "floor", Kind: "function"}, {Label: "ceil", Kind: "function"}, {Label: "abs", Kind: "function"}, {Label: "max", Kind: "function"}},
		},
		Keywords: kwList("local", "function", "end", "if", "then", "elseif", "else", "for", "in", "pairs", "ipairs", "return", "print", "require"),
	}
	zigCatalog = Catalog{
		Members: map[string][]model.CompletionItemDTO{
			"std": {{Label: "debug", Kind: "namespace"}, {Label: "mem", Kind: "namespace"}, {Label: "fs", Kind: "namespace"}, {Label: "heap", Kind: "namespace"}},
		},
		Keywords: kwList("const", "var", "fn", "pub", "struct", "enum", "union", "comptime", "return", "try", "catch", "defer", "errdefer", "std"),
	}
	elixirCatalog = Catalog{
		Members: map[string][]model.CompletionItemDTO{
			"Enum": {{Label: "map", Kind: "function"}, {Label: "filter", Kind: "function"}, {Label: "reduce", Kind: "function"}, {Label: "each", Kind: "function"}},
			"IO":   {{Label: "puts", Kind: "function"}, {Label: "inspect", Kind: "function"}},
			"Map":  {{Label: "get", Kind: "function"}, {Label: "put", Kind: "function"}, {Label: "merge", Kind: "function"}, {Label: "keys", Kind: "function"}},
		},
		Keywords: kwList("defmodule", "def", "defp", "do", "end", "fn", "case", "cond", "with", "alias", "import", "use"),
	}
)

func init() {
	Register([]string{"dockerfile", ".dockerfile"}, StaticCatalogCompleter(dockerCatalog, false))
	Register([]string{".proto"}, StaticCatalogCompleter(protoCatalog, true))
	Register([]string{".graphql", ".gql"}, StaticCatalogCompleter(graphqlCatalog, true))
	Register([]string{".lua"}, StaticCatalogCompleter(luaCatalog, true))
	Register([]string{".zig"}, StaticCatalogCompleter(zigCatalog, true))
	Register([]string{".ex", ".exs"}, StaticCatalogCompleter(elixirCatalog, true))
}
