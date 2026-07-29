package basetypes

// === Constant definitions ===

// Language defines canonical language identifiers used across the graph.
const (
	LanguageGo         = "go"
	LanguagePython     = "python"
	LanguageJava       = "java"
	LanguageTypeScript = "typescript"
	LanguageJavaScript = "javascript"
	LanguageRust       = "rust"
	LanguageCpp        = "cpp"
	LanguageC          = "c"
	LanguageCSharp     = "csharp"
	LanguagePHP        = "php"
	LanguageKotlin     = "kotlin"
	LanguageRuby       = "ruby"
	LanguageSwift      = "swift"
	LanguageScala      = "scala"
	LanguageFSharp     = "fsharp"
	LanguageDart       = "dart"
	LanguageElixir     = "elixir"

	// Synthetic language identifiers for non-code nodes.
	LanguageContract = "contract" // Contract nodes ( KindContract / KindContractBridge ).
)
