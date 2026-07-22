package decl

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

// ProjectConfigFiles returns the list of known project-root marker files.
func ProjectConfigFiles() []string {
	return []string{
		"go.mod",                  // Go
		"go.sum",                  // Go
		"Cargo.toml",              // Rust
		"package.json",            // TypeScript / JavaScript
		"pyproject.toml",          // Python
		"setup.py",                // Python
		"pom.xml",                 // Java / Kotlin
		"build.gradle",            // Gradle (Java/Kotlin)
		"build.gradle.kts",        // Gradle (Java/Kotlin)
		"Gemfile",                 // Ruby
		"mix.exs",                 // Elixir
		"Directory.Build.props",   // C# / .NET
		"Directory.Build.targets", // C# / .NET
		"packages.config",         // C# / .NET
	}
}
