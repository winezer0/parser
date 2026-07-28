package detect

// sniffPrefixCap is the maximum number of bytes read for content sniffing.
// Language identification usually relies only on the first few bytes of a file; setting an upper
// limit avoids scanning the entire large file, preserving identification efficiency.
const sniffPrefixCap = 64 * 1024

// extToLang is the static mapping from file extension (with leading dot) to language name.
// Used for fast-path detection in no-content scenarios (e.g. pre-filtering in Extract flows).
var extToLang = map[string]string{
	".go":      "go",
	".ts":      "typescript",
	".tsx":     "typescript",
	".mts":     "typescript",
	".cts":     "typescript",
	".js":      "javascript",
	".jsx":     "javascript",
	".mjs":     "javascript",
	".cjs":     "javascript",
	".py":      "python",
	".pyw":     "python",
	".java":    "java",
	".kt":      "kotlin",
	".kts":     "kotlin",
	".ktm":     "kotlin",
	".rs":      "rust",
	".rb":      "ruby",
	".rbw":     "ruby",
	".php":     "php",
	".phtml":   "php",
	".php3":    "php",
	".php4":    "php",
	".php5":    "php",
	".php7":    "php",
	".phps":    "php",
	".cs":      "csharp",
	".c":       "c",
	".h":       "c",
	".cpp":     "cpp",
	".cc":      "cpp",
	".cxx":     "cpp",
	".c++":     "cpp",
	".hpp":     "cpp",
	".hh":      "cpp",
	".hxx":     "cpp",
	".dart":    "dart",
	".scala":   "scala",
	".sc":      "scala",
	".groovy":  "groovy",
	".gvy":     "groovy",
	".gy":      "groovy",
	".gsh":     "groovy",
	".swift":   "swift",
	".zig":     "zig",
	".m":       "objc",
	".xml":     "xml",
	".graphql": "graphql",
	".thrift":  "thrift",
	".proto":   "protobuf",
	".yaml":    "yaml",
	".yml":     "yaml",
	".mod":     "go",
	".svelte":  "typescript",
}

// exactFileNames maps complete file names (not extensions) to language names.
var exactFileNames = map[string]string{
	"Makefile":                "make",
	"Dockerfile":              "dockerfile",
	"CMakeLists.txt":          "cm",
	"setup.py":                "python",
	"go.mod":                  "go",
	"go.sum":                  "go",
	"Cargo.toml":              "rust",
	"package.json":            "javascript",
	"pyproject.toml":          "python",
	"Gemfile":                 "ruby",
	"mix.exs":                 "elixir",
	"Directory.Build.props":   "csharp",
	"Directory.Build.targets": "csharp",
	"packages.config":         "csharp",
	"pom.xml":                 "java",
	"build.gradle":            "java",
	"build.gradle.kts":        "kotlin",
}

// shebangInterpreters maps interpreter names to programming languages.
// Maps the interpreter name from the #! directive at the start of a script file to the
// language identifier handled by the corresponding parser.
var shebangInterpreters = map[string]string{
	"sh":         "bash",
	"bash":       "bash",
	"zsh":        "bash",
	"ksh":        "bash",
	"dash":       "bash",
	"ash":        "bash",
	"python":     "python",
	"python2":    "python",
	"python3":    "python",
	"perl":       "perl",
	"ruby":       "ruby",
	"node":       "javascript",
	"nodejs":     "javascript",
	"deno":       "typescript",
	"bun":        "typescript",
	"php":        "php",
	"lua":        "lua",
	"tclsh":      "tcl",
	"wish":       "tcl",
	"pwsh":       "powershell",
	"powershell": "powershell",
	"groovy":     "groovy",
	"elixir":     "elixir",
	"julia":      "julia",
	"rscript":    "r",
}

// languageAliases Convert to the internal standard and standardized identifiers.
var languageAliases = map[string]string{
	"c#":          "csharp",
	"c++":         "cpp",
	"cplusplus":   "cpp",
	"cs":          "csharp",
	"golang":      "go",
	"js":          "javascript",
	"jsx":         "javascript",
	"kt":          "kotlin",
	"node":        "javascript",
	"nodejs":      "javascript",
	"objective-c": "objc",
	"py":          "python",
	"rb":          "ruby",
	"rs":          "rust",
	"sh":          "bash",
	"shell":       "bash",
	"ts":          "typescript",
	"tsx":         "typescript",
}

var sharedExtensions = map[string][]string{
	"cpp":    {".h"},
	"matlab": {".m"},
}
