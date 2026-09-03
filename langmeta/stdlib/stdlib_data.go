package stdlib

// stdlibEntry defines one language's standard-library package rules.
type stdlibEntry struct {
	Language string
	Prefixes []string
}

var stdlibSeparators = []string{"/", ":", ".", "\\"}
var stdlibTable []stdlibEntry

func registerStdlib(language string, prefixes ...string) {
	stdlibTable = append(stdlibTable, stdlibEntry{Language: language, Prefixes: prefixes})
}
