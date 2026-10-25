package cpp

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/tsitter"
)

var cppVisibilityReplacement = regexp.MustCompile(`^(?:__declspec\s*\(\s*(?:dllexport|dllimport)\s*\)|__attribute__\s*\(\(\s*visibility\s*\(\s*"(?:default|hidden|protected)"\s*\)\s*\)\))$`)

type cppExportMacro struct {
	first  uint32
	unsafe bool
}

// NormalizeSyntax masks only locally proven object-like visibility annotations.
// All conditional definitions must be safe; unknown macros and undefinitions remain untouched.
func (h *CppHandler) NormalizeSyntax(root *tsitter.Node, src []byte) []byte {
	macros := make(map[string]cppExportMacro)
	cppCollectExportMacros(root, src, macros)
	var normalized []byte
	cppMaskExportMacros(root, src, macros, &normalized)
	return normalized
}

// cppCollectExportMacros rejects every name with a non-annotation replacement.
func cppCollectExportMacros(node *tsitter.Node, src []byte, macros map[string]cppExportMacro) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "preproc_def", "preproc_function_def":
		name := node.ChildByFieldName("name")
		if name == nil {
			return
		}
		key := name.Content(src)
		fact, exists := macros[key]
		end := name.EndByte()
		for end < uint32(len(src)) && src[end] != '\n' {
			end++
		}
		if !exists {
			fact.first = end
		}
		value := strings.TrimSpace(string(src[name.EndByte():end]))
		if value == "" && node.EndByte() > end+1 {
			fact.unsafe = true
		}
		fact.unsafe = fact.unsafe || node.Type() != "preproc_def" || (value != "" && !cppVisibilityReplacement.MatchString(value))
		macros[key] = fact
	case "preproc_call":
		if directive := node.ChildByFieldName("directive"); directive != nil && directive.Content(src) == "#undef" {
			if argument := node.ChildByFieldName("argument"); argument != nil {
				key := strings.TrimSpace(argument.Content(src))
				fact := macros[key]
				fact.unsafe = true
				macros[key] = fact
			}
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		cppCollectExportMacros(node.NamedChild(i), src, macros)
	}
}

// cppMaskExportMacros keeps preprocessor directives, comments and literals intact.
func cppMaskExportMacros(node *tsitter.Node, src []byte, macros map[string]cppExportMacro, normalized *[]byte) {
	if node == nil {
		return
	}
	if node.Type() == "preproc_def" || node.Type() == "preproc_function_def" || node.Type() == "preproc_call" || node.Type() == "preproc_include" {
		return
	}
	if node.Type() == "identifier" || node.Type() == "type_identifier" {
		fact, exists := macros[node.Content(src)]
		if exists && !fact.unsafe && node.StartByte() >= fact.first && !cppInPreprocessorCondition(node) {
			if *normalized == nil {
				*normalized = append([]byte(nil), src...)
			}
			for i := node.StartByte(); i < node.EndByte(); i++ {
				(*normalized)[i] = ' '
			}
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		cppMaskExportMacros(node.NamedChild(i), src, macros, normalized)
	}
}

// cppInPreprocessorCondition retains branch expressions and defined-name tests verbatim.
func cppInPreprocessorCondition(node *tsitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if !strings.HasPrefix(parent.Type(), "preproc_") {
			continue
		}
		for _, field := range []string{"condition", "name"} {
			part := parent.ChildByFieldName(field)
			if part != nil && part.StartByte() <= node.StartByte() && node.EndByte() <= part.EndByte() {
				return true
			}
		}
	}
	return false
}
