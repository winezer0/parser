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
	LanguageMyBatis    = "mybatis"
	LanguageRuby       = "ruby"
	LanguageSwift      = "swift"
	LanguageScala      = "scala"
	LanguageFSharp     = "fsharp"
	LanguageDart       = "dart"
	LanguageElixir     = "elixir"
)

// BuiltInLanguageNames lists the languages with built-in semantic extractors.
// Keep this collection in basetypes so registries and capability tests share
// one canonical language scope.
var BuiltInLanguageNames = []string{
	LanguageC, LanguageCpp, LanguageCSharp,
	LanguageGo, LanguageJava, LanguageJavaScript,
	LanguageKotlin, LanguageMyBatis, LanguagePHP,
	LanguagePython, LanguageRust, LanguageTypeScript,
}
