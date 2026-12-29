package complete

import "kancil/server/modules/workspace/model"

var sqlCatalog = Catalog{
	Members: map[string][]model.CompletionItemDTO{
		"JSON": {
			{Label: "OBJECT", Kind: "function", Detail: "JSON_OBJECT(...)"},
			{Label: "EXTRACT", Kind: "function", Detail: "JSON_EXTRACT(doc, path)"},
		},
	},
	Keywords: kwList(
		"SELECT", "FROM", "WHERE", "INSERT", "INTO", "VALUES", "UPDATE", "SET", "DELETE",
		"JOIN", "LEFT JOIN", "INNER JOIN", "ON", "GROUP BY", "HAVING", "ORDER BY", "LIMIT",
		"OFFSET", "AS", "DISTINCT", "COUNT", "SUM", "AVG", "MIN", "MAX", "COALESCE",
		"CASE", "WHEN", "THEN", "ELSE", "END", "CREATE TABLE", "ALTER TABLE", "INDEX", "WITH",
	),
}

func init() {
	Register([]string{".sql", ".psql", ".mysql", ".cql"}, StaticCatalogCompleter(sqlCatalog, true))
}
