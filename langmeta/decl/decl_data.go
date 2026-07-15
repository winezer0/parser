package decl

// allDeclPrefixes 所有语言声明前缀的合集。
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

// nonDeclKeywords 含 '(' 但不是声明的控制流关键字。
var nonDeclKeywords = []string{
	"if ", "for ", "switch ", "while ", "return ", "catch ", "else if ",
}

// ProjectConfigFiles 返回已知的项目根目录标记文件列表。
func ProjectConfigFiles() []string {
	return []string{
		"go.mod",                         // Go
		"go.sum",                         // Go
		"Cargo.toml",                     // Rust
		"package.json",                   // TypeScript / JavaScript
		"pyproject.toml",                 // Python
		"setup.py",                       // Python
		"pom.xml",                        // Java / Kotlin
		"build.gradle",                   // Gradle (Java/Kotlin)
		"build.gradle.kts",               // Gradle (Java/Kotlin)
		"Gemfile",                        // Ruby
		"mix.exs",                        // Elixir
		"Directory.Build.props",          // C# / .NET
		"Directory.Build.targets",        // C# / .NET
		"packages.config",                // C# / .NET
	}
}
