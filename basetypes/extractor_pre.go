package basetypes

// PreParser is an optional extractor extension that rewrites source code before tree-sitter parsing.
// It smooths out special syntax structures that interfere with parsing, such as C-family preprocessor conditionals splitting outer declarations, without dropping any source content.
//
// Required constraints for implementations:
// The byte offsets and line count must remain exactly unchanged.
// The returned byte slice must have the same length as the input, and all newline positions must stay unchanged so later node ranges, line numbers, and location logic remain byte-accurate.
// Returning nil means no source rewrite is needed.
//
// This hook is an independent, language-agnostic interface rather than private logic inside each language.
// Any extractor can enable it by implementing the interface, and the unified offset-preserving rewrite logic can be reused across languages.
type PreParser interface {
	PreParse(src []byte) []byte
}

// ApplyPreParse runs the pre-parse rewrite.
// If the extractor implements PreParser and the hook returns a non-nil rewritten buffer, it returns the rewritten source; otherwise it returns the original source unchanged.
// The default behavior is no rewrite. Extractors enable it only when needed by implementing the interface.
func ApplyPreParse(e Extractor, src []byte) []byte {
	if parser, ok := e.(PreParser); ok {
		if rewritten := parser.PreParse(src); rewritten != nil {
			return rewritten
		}
	}
	return src
}
