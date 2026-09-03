package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageRuby,
		"English", "Set", "Date", "JSON", "URI", "ERB", "FileUtils", "Pathname", "Tempfile", "StringIO",
		"YAML", "OpenSSL", "Socket", "WEBrick", "Rake", "RDoc", "RbConfig", "CGI", "Benchmark", "Logger",
		"Monitor", "OptionParser", "OStruct", "PP", "PrettyPrint", "PStore", "Readline", "Resolv", "Rinda",
		"Ripper", "Timeout", "Tracer", "WeakRef", "Marshal", "Open3", "IO", "File")
}
