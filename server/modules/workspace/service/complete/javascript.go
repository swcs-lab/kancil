package complete

import "kancil/server/modules/workspace/model"

var jsCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"console": {
			{Label: "log", Kind: "function", Detail: "(...data: any[]) => void"},
			{Label: "error", Kind: "function", Detail: "(...data: any[]) => void"},
			{Label: "warn", Kind: "function", Detail: "(...data: any[]) => void"},
			{Label: "info", Kind: "function", Detail: "(...data: any[]) => void"},
			{Label: "table", Kind: "function", Detail: "(tabularData: any) => void"},
		},
		"Math": {
			{Label: "abs", Kind: "function", Detail: "(x: number) => number"},
			{Label: "floor", Kind: "function", Detail: "(x: number) => number"},
			{Label: "ceil", Kind: "function", Detail: "(x: number) => number"},
			{Label: "round", Kind: "function", Detail: "(x: number) => number"},
			{Label: "max", Kind: "function", Detail: "(...values: number[]) => number"},
			{Label: "min", Kind: "function", Detail: "(...values: number[]) => number"},
			{Label: "random", Kind: "function", Detail: "() => number"},
			{Label: "PI", Kind: "constant", Detail: "number"},
		},
		"JSON": {
			{Label: "parse", Kind: "function", Detail: "(text: string) => any"},
			{Label: "stringify", Kind: "function", Detail: "(value: any, replacer?, space?) => string"},
		},
		"Object": {
			{Label: "keys", Kind: "function", Detail: "(o: object) => string[]"},
			{Label: "values", Kind: "function", Detail: "(o: object) => any[]"},
			{Label: "entries", Kind: "function", Detail: "(o: object) => [string, any][]"},
			{Label: "assign", Kind: "function", Detail: "(target: object, ...sources: any[]) => any"},
		},
		"Array": {
			{Label: "isArray", Kind: "function", Detail: "(arg: any) => boolean"},
			{Label: "from", Kind: "function", Detail: "(iterable: any) => any[]"},
		},
		"Promise": {
			{Label: "all", Kind: "function", Detail: "(values: Iterable) => Promise<any[]>"},
			{Label: "allSettled", Kind: "function", Detail: "(values: Iterable) => Promise<any[]>"},
			{Label: "resolve", Kind: "function", Detail: "(value?: any) => Promise<any>"},
			{Label: "reject", Kind: "function", Detail: "(reason?: any) => Promise<never>"},
		},
		"process": {
			{Label: "env", Kind: "property", Detail: "NodeJS.ProcessEnv"},
			{Label: "argv", Kind: "property", Detail: "string[]"},
			{Label: "cwd", Kind: "function", Detail: "() => string"},
			{Label: "exit", Kind: "function", Detail: "(code?: number) => never"},
		},
	},
	Keywords: kwList(
		"const", "let", "function", "async", "await", "return", "export", "import",
		"interface", "type", "class", "extends", "implements", "computed", "ref", "reactive",
		"watch", "onMounted", "try", "catch", "finally", "throw", "fetch", "Promise",
	),
}

func init() {
	Register([]string{".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".vue", ".svelte"}, StaticCatalogCompleter(jsCatalog, true))
}
