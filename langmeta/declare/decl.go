// Package decl provides language-agnostic code-pattern detection utilities.
//
// Unlike builtin and stdlib, this package contains no standard-library domain knowledge.
// Instead, it offers cross-language heuristic detection (declaration-line recognition,
// project-config-file listing).
package declare

import "strings"

// IsTypeDeclLine reports whether a single line of text starts with a known declaration keyword.
// First checks against all languages' declaration-prefix tables; on miss, falls back to a
// bare-function-signature heuristic.
//
// This function is language-agnostic and checks keywords from all languages simultaneously.
// If the caller knows the language, using the language-specific prefix table is more precise.
// Parameter line is the single line of text; returns true if the line is a declaration.
func IsTypeDeclLine(line string) bool {
	for _, p := range allDeclPrefixes {
		if strings.HasPrefix(line, p) {
			return true
		}
	}
	return isBareSignature(line)
}

// isBareSignature is a fallback heuristic: a line containing '(' but neither '=' nor ';'
// is most likely a function signature or declaration. Explicitly excludes control-flow
// keywords such as if, for, switch, return, while, etc.
func isBareSignature(line string) bool {
	if !strings.Contains(line, "(") {
		return false
	}
	if strings.Contains(line, "=") || strings.Contains(line, ";") {
		return false
	}
	// Exclude control-flow keywords that contain '(' but are not declarations.
	for _, kw := range nonDeclKeywords {
		if strings.HasPrefix(line, kw) {
			return false
		}
	}
	return true
}
