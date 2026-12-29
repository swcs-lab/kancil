package complete

var webCatalog = Catalog{
	Keywords: kwList(
		"div", "section", "article", "header", "footer", "main", "nav", "button",
		"form", "input", "label", "select", "textarea", "table", "thead", "tbody",
		"display", "flex", "grid", "grid-template-columns", "justify-content", "align-items",
		"gap", "padding", "margin", "border-radius", "background-color", "@media", "@import",
	),
}

func init() {
	Register([]string{".html", ".htm", ".css", ".scss", ".sass", ".less", ".xml", ".svg"}, StaticCatalogCompleter(webCatalog, false))
}
