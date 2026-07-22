package forest

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func classifyKind(language, t string) basetypes.NodeKind {
	if t == "" {
		return ""
	}
	if perLang, ok := languageKindMap[language]; ok {
		if k, ok := perLang[t]; ok {
			return k
		}
	}

	// Prioritize method-related rules first.
	// Reason: method_* rules are more specific than function_* rules and take higher priority
	// to prevent method declarations from being misclassified as ordinary functions.
	switch {
	case hasAnySuffix(t, "method_definition", "method_declaration", "method_signature", "method_spec"):
		return basetypes.KindMethod
	case hasAnySuffix(t, "function_definition", "function_declaration", "function_signature", "function_spec", "function_item"):
		return basetypes.KindFunction
	case hasAnySuffix(t, "class_definition", "class_declaration", "class_specifier"):
		return basetypes.KindType
	case hasAnySuffix(t, "interface_definition", "interface_declaration"):
		return basetypes.KindInterface
	case hasAnySuffix(t, "trait_definition", "trait_declaration"):
		return basetypes.KindInterface
	case hasAnySuffix(t, "struct_definition", "struct_declaration", "struct_specifier", "struct_item"):
		return basetypes.KindType
	case hasAnySuffix(t, "enum_definition", "enum_declaration", "enum_specifier", "enum_item"):
		return basetypes.KindType
	case hasAnySuffix(t, "union_definition", "union_declaration", "union_specifier"):
		return basetypes.KindType
	case hasAnySuffix(t, "type_definition", "type_declaration", "type_alias_declaration", "type_alias", "type_item"):
		return basetypes.KindType
	case hasAnySuffix(t, "module_definition", "module_declaration", "namespace_definition", "namespace_declaration"):
		return basetypes.KindPackage
	case hasAnySuffix(t, "constant_declaration", "const_declaration", "const_item"):
		return basetypes.KindConstant
	case hasAnySuffix(t, "variable_declaration", "var_declaration"):
		return basetypes.KindVariable
	case hasAnySuffix(t, "field_declaration", "field_definition"):
		return basetypes.KindField
	case hasAnySuffix(t, "macro_definition", "macro_declaration"):
		return basetypes.KindFunction
	}

	// Third layer: wildcard keyword matching (fallback).
	// Covers node types with non-standard naming in the Tree-sitter ecosystem,
	// e.g. fn_item (legacy Rust syntax), defn (Clojure), trait_definition (matched individually).
	lower := strings.ToLower(t)
	switch {
	case containsAnyWord(lower, "function", "fn_", "def", "sub"):
		return basetypes.KindFunction
	case containsAnyWord(lower, "class", "struct", "record", "type_", "contract"):
		return basetypes.KindType
	case containsAnyWord(lower, "interface", "trait"):
		return basetypes.KindInterface
	case containsAnyWord(lower, "method", "procedure"):
		return basetypes.KindMethod
	case containsAnyWord(lower, "import", "include", "use_"):
		return basetypes.KindImport
	case containsAnyWord(lower, "module", "namespace"):
		return basetypes.KindPackage
	case containsAnyWord(lower, "const", "constant"):
		return basetypes.KindConstant
	case containsAnyWord(lower, "var_", "variable"):
		return basetypes.KindVariable
	case containsAnyWord(lower, "field", "member"):
		return basetypes.KindField
	}
	return ""
}

// containsAnyWord checks whether the string contains any of the given keywords
// (case-insensitive; the caller has already lowercased the input).
func containsAnyWord(lower string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// languageKindMap is the per-language node-type mapping table.
// Stores custom mapping rules between each language's Tree-sitter native node types and the
// project's standard graph node types.
// Use case: when a language's grammar node naming does not follow the *_definition / *_declaration
// generic suffix convention and the generic tree walker cannot recognize any code definitions,
// per-language mapping entries must be added here.
// Configuration: run the accompanying dump_kinds_test tool to scan the language's grammar and
// extract the real node names to complete the mapping.
var languageKindMap = map[string]map[string]basetypes.NodeKind{
	"erlang": {
		"fun_decl": basetypes.KindFunction,
		// Example: `-module(Name)` syntax corresponds to the native node type module_attribute.
		// Its name text lives inside the child atom node, which the generic name extractor nodeName
		// cannot recognize. Therefore this case is not handled here and is instead delegated to the
		// erlang.go internal regex fallback rules for separate parsing.
	},
	"haskell": {
		"function": basetypes.KindFunction,
		// signature removed: type signatures and function definitions are separate, independent
		// nodes in the Haskell AST. Mapping signature to KindFunction would produce duplicate nodes
		// (one for the signature line, one for the definition line) and misclassify type names like
		// Int as function names. The function definition line is normally emitted via the function node type.
		"data_type":    basetypes.KindType,
		"newtype":      basetypes.KindType,
		"type_synonym": basetypes.KindType,
		// In the upstream tree-sitter-haskell grammar, this rule's node name is spelled
		// type_synomym (the grammar itself contains a typo). The code tolerates both spellings
		// and does not depend on the grammar fixing this issue.
		"type_synomym": basetypes.KindType,
		"class":        basetypes.KindInterface,
		"instance":     basetypes.KindType,
	},
	"crystal": {
		"class_def":  basetypes.KindType,
		"module_def": basetypes.KindType,
		"struct_def": basetypes.KindType,
		"method_def": basetypes.KindMethod,
		"property":   basetypes.KindField,
		// type_declaration in Crystal syntax represents a type-annotated variable/field declaration
		// (e.g. `name : String` inside `property name : String`), not an actual type definition.
		// If not disabled, the generic suffix match `*_declaration` would incorrectly classify it
		// as KindType, causing the field identifier `name` to be wrongly categorized as a type node.
		// Mapping to an empty string makes classifyKind return "" → walker skips this node.
		"type_declaration": "",
	},
	"nim": {
		"proc_declaration": basetypes.KindFunction,
		"func_declaration": basetypes.KindFunction,
		"type_declaration": basetypes.KindType,
		// object_declaration and enum_declaration nodes are nested inside type_declaration nodes.
		// Only parse the outer wrapping node to avoid creating duplicate/redundant nodes.
	},
	"ada": {
		"function_specification":  basetypes.KindFunction,
		"procedure_specification": basetypes.KindFunction,
	},
	"fortran": {
		"function":           basetypes.KindFunction,
		"function_statement": basetypes.KindFunction,
		"module":             basetypes.KindPackage,
		"module_statement":   basetypes.KindPackage,
	},
	"perl": {
		"function":                         basetypes.KindFunction,
		"subroutine_declaration_statement": basetypes.KindFunction,
	},
	"powershell": {
		"function_statement": basetypes.KindFunction,
		"class_statement":    basetypes.KindType,
	},
	"odin": {
		"procedure_declaration": basetypes.KindFunction,
		"struct_declaration":    basetypes.KindType,
		"package_declaration":   basetypes.KindPackage,
	},
	"cmake": {
		"function_def": basetypes.KindFunction,
		"macro_def":    basetypes.KindFunction,
	},
	"apex": {
		"class_declaration":   basetypes.KindType,
		"method_declaration":  basetypes.KindMethod,
		"trigger_declaration": basetypes.KindFunction,
	},
	"solidity": {
		"contract_declaration":  basetypes.KindType,
		"interface_declaration": basetypes.KindInterface,
		"modifier_definition":   basetypes.KindFunction,
		"event_definition":      basetypes.KindFunction,
		"enum_declaration":      basetypes.KindType,
		"struct_declaration":    basetypes.KindType,
		"import_directive":      basetypes.KindImport,
		// function_definition mapped to KindMethod (instead of the default KindFunction):
		// in Solidity, function definitions always live inside contracts or interfaces and are
		// semantically methods. Mapping to KindMethod allows isMemberKindWalker to correctly
		// generate EdgeMemberOf membership edges.
		"function_definition": basetypes.KindMethod,
	},
	"tact": {
		"trait":            basetypes.KindInterface,
		"contract":         basetypes.KindType,
		"init_function":    basetypes.KindFunction,
		"receive_function": basetypes.KindFunction,
		"storage_function": basetypes.KindFunction,
	},
	"fsharp": {
		"function_or_value_defn": basetypes.KindFunction,
		"named_module":           basetypes.KindPackage,
		"record_type_defn":       basetypes.KindType,
		// type_definition nodes are handled uniformly by the generic suffix rules above.
	},
	"gdscript": {
		"class_name_statement": basetypes.KindType,
	},
	"jinja": {
		"macro_statement": basetypes.KindFunction,
	},
	"twig": {
		"macro_statement": basetypes.KindFunction,
	},
	"rescript": {
		"let_declaration":    basetypes.KindFunction,
		"module_declaration": basetypes.KindPackage,
		"type_declaration":   basetypes.KindType,
	},
	"objc": {
		"class_interface":           basetypes.KindType,
		"class_implementation":      basetypes.KindType,
		"method_declaration":        basetypes.KindMethod,
		"method_definition":         basetypes.KindMethod,
		"implementation_definition": basetypes.KindFunction,
	},
	"al": {
		"codeunit_declaration": basetypes.KindType,
		"table_declaration":    basetypes.KindType,
		"page_declaration":     basetypes.KindType,
		"procedure":            basetypes.KindMethod,
		// AL language procedure nodes: the name resides in the child identifier node.
		// Tests also show an attributed_procedure wrapping node; both structures ultimately
		// resolve to the same identifier name and are handled uniformly.
	},
}

// hasAnySuffix checks whether the string exactly equals or ends with any of the given suffixes.
// Iterates over all provided suffix rules; returns true on the first match, false if none match.
func hasAnySuffix(s string, suffixes ...string) bool {
	for _, suf := range suffixes {
		if s == suf || strings.HasSuffix(s, suf) {
			return true
		}
	}
	return false
}

// nodeName extracts the identifier name corresponding to a syntax node.
// Prefers the standard name field; if that fails, searches for an identifier-like child node
// within a maximum depth of 3 child levels. Returns an empty string when no valid name is found
// (covers anonymous functions, unnamed structs, etc.).
//
// Only recurses up to 3 levels deep to accommodate mainstream nested naming structures:
// Example 1: Erlang fun_decl → function_clause → atom
// Example 2: Nim proc_declaration → symbol_declaration → exported_symbol → identifier
// Limiting recursion depth prevents edge cases from incorrectly capturing function parameter names,
// ensuring parsing accuracy.
//
// Identifier-like node scope: includes generic standard nodes plus per-language name nodes,
// e.g. constant (Ruby/Crystal class names), atom (Erlang), variable (Haskell binding names),
// lower_case_identifier / upper_case_identifier (Elm case-sensitive identifiers), etc.
// trimNodeName cleans up interfering characters such as quotes from the name.
func trimNodeName(s string) string {
	return strings.Trim(strings.TrimSpace(s), "\"'`")
}

func nodeName(n *sitter.Node, src []byte) string {
	if name := n.ChildByFieldName("name"); name != nil {
		return trimNodeName(name.Content(src))
	}
	return findFirstNameIn(n, src, 3)
}

// findFirstNameIn searches for the first valid identifier node within the given maximum
// recursion depth and returns its text content. Depth decreases by one each level;
// search terminates and returns an empty string when depth is exhausted or the node is nil.
func findFirstNameIn(n *sitter.Node, src []byte, depth int) string {
	if n == nil || depth < 0 {
		return ""
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c == nil {
			continue
		}
		if isIdentifierKind(c.Type()) {
			return trimNodeName(c.Content(src))
		}
		if name := findFirstNameIn(c, src, depth-1); name != "" {
			return name
		}
	}
	return ""
}

// isIdentifierKind determines whether the current node type is a valid identifier/name node.
// Matches generic identifiers, dedicated name nodes, and language-specific name types.
func isIdentifierKind(t string) bool {
	return strings.Contains(t, "identifier") ||
		t == "name" ||
		t == "type_identifier" ||
		t == "constant" ||
		t == "variable" ||
		t == "atom"
}
