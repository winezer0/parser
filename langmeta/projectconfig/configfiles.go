package projectconfig

// ConfigFiles returns the list of known project-root marker files.
func ConfigFiles() []string {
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
