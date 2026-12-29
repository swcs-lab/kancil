package complete

var shellCatalog = Catalog{
	Keywords: kwList(
		"echo", "printf", "export", "local", "readonly", "if", "then", "elif", "else", "fi",
		"for", "do", "done", "while", "case", "esac", "function", "return", "exit", "set",
		"cd", "grep", "sed", "awk", "curl", "jq", "find", "xargs", "git", "docker", "go",
	),
}

func init() {
	Register([]string{".sh", ".bash", ".zsh"}, StaticCatalogCompleter(shellCatalog, false))
}
