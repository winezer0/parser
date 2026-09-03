package declare

// allDeclPrefixes is the union of declaration prefixes across all languages.
var allDeclPrefixes = []string{
	// Go
	"func ", "type ", "var ", "const ",
	// Python
	"def ", "class ", "async def ",
	// TypeScript / JavaScript
	"function ", "async function ", "interface ", "enum ",
	// Java / C#
	"public ", "private ", "protected ", "internal ",
	// Rust
	"fn ", "struct ", "trait ", "impl ",
	// Swift
	"protocol ", "extension ",
}

// nonDeclKeywords are control-flow keywords that contain '(' but are not declarations.
var nonDeclKeywords = []string{
	"if ", "for ", "switch ", "while ", "return ", "catch ", "else if ",
}
