package analysis

import "github.com/winezer0/parser/basetypes"

type nodeSet map[string]bool
type complexitySpec struct{ decisions, nesting, loops, skip nodeSet }

func set(values ...string) nodeSet {
	result := make(nodeSet, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}

var cLikeDecisions = set("if_statement", "for_statement", "while_statement", "do_statement", "case_statement", "catch_clause", "conditional_expression")
var cLikeNesting = set("if_statement", "for_statement", "while_statement", "do_statement", "switch_statement", "catch_clause")
var cLikeLoops = set("for_statement", "while_statement", "do_statement")

var jsSpec = complexitySpec{
	decisions: set("if_statement", "for_statement", "for_in_statement", "for_of_statement", "while_statement", "do_statement", "switch_case", "switch_default", "catch_clause", "ternary_expression", "conditional_expression"),
	nesting:   set("if_statement", "for_statement", "for_in_statement", "for_of_statement", "while_statement", "do_statement", "switch_statement", "catch_clause"),
	loops:     set("for_statement", "for_in_statement", "for_of_statement", "while_statement", "do_statement"),
	skip:      set("function_declaration", "generator_function_declaration", "function_expression", "arrow_function", "method_definition", "class_declaration"),
}

var languageSpecs = map[string]complexitySpec{
	basetypes.LanguageGo: {
		decisions: set("if_statement", "for_statement", "expression_switch_statement", "type_switch_statement", "select_statement", "case_clause", "communication_case", "type_case"),
		nesting:   set("if_statement", "for_statement", "expression_switch_statement", "type_switch_statement", "select_statement"), loops: set("for_statement"),
		skip: set("func_literal", "function_declaration", "method_declaration"),
	},
	basetypes.LanguageTypeScript: jsSpec,
	basetypes.LanguageJavaScript: jsSpec,
	basetypes.LanguagePython: {
		decisions: set("if_statement", "elif_clause", "for_statement", "while_statement", "except_clause", "match_statement", "case_clause", "conditional_expression", "list_comprehension", "dictionary_comprehension", "set_comprehension", "generator_expression"),
		nesting:   set("if_statement", "for_statement", "while_statement", "try_statement", "match_statement"), loops: set("for_statement", "while_statement"),
		skip: set("function_definition", "class_definition", "lambda", "decorated_definition"),
	},
	basetypes.LanguageRust: {
		decisions: set("if_expression", "if_let_expression", "for_expression", "while_expression", "loop_expression", "match_arm", "match_expression"),
		nesting:   set("if_expression", "if_let_expression", "for_expression", "while_expression", "loop_expression", "match_expression"), loops: set("for_expression", "while_expression", "loop_expression"),
		skip: set("function_item", "closure_expression"),
	},
	basetypes.LanguageJava: {
		decisions: set("if_statement", "for_statement", "enhanced_for_statement", "while_statement", "do_statement", "switch_label", "switch_block_statement_group", "catch_clause", "ternary_expression"),
		nesting:   set("if_statement", "for_statement", "enhanced_for_statement", "while_statement", "do_statement", "switch_expression", "catch_clause"), loops: set("for_statement", "enhanced_for_statement", "while_statement", "do_statement"),
		skip: set("method_declaration", "constructor_declaration", "lambda_expression", "class_declaration"),
	},
	basetypes.LanguageC:   {decisions: cLikeDecisions, nesting: cLikeNesting, loops: cLikeLoops, skip: set("function_definition")},
	basetypes.LanguageCpp: {decisions: cLikeDecisions, nesting: cLikeNesting, loops: cLikeLoops, skip: set("function_definition", "lambda_expression", "class_specifier")},
	basetypes.LanguageCSharp: {
		decisions: set("if_statement", "for_statement", "foreach_statement", "while_statement", "do_statement", "switch_section", "catch_clause", "conditional_expression"),
		nesting:   set("if_statement", "for_statement", "foreach_statement", "while_statement", "do_statement", "switch_statement", "catch_clause"), loops: set("for_statement", "foreach_statement", "while_statement", "do_statement"),
		skip: set("method_declaration", "constructor_declaration", "local_function_statement", "lambda_expression", "anonymous_method_expression", "class_declaration"),
	},
	basetypes.LanguageKotlin: {
		decisions: set("if_expression", "for_statement", "while_statement", "do_while_statement", "when_entry", "catch_block", "elvis_expression"),
		nesting:   set("if_expression", "for_statement", "while_statement", "do_while_statement", "when_expression", "catch_block"), loops: set("for_statement", "while_statement", "do_while_statement"),
		skip: set("function_declaration", "secondary_constructor", "lambda_literal", "class_declaration"),
	},
	basetypes.LanguagePHP: {
		decisions: set("if_statement", "else_if_clause", "for_statement", "foreach_statement", "while_statement", "do_statement", "case_statement", "catch_clause", "conditional_expression"),
		nesting:   set("if_statement", "for_statement", "foreach_statement", "while_statement", "do_statement", "switch_statement", "catch_clause"), loops: set("for_statement", "foreach_statement", "while_statement", "do_statement"),
		skip: set("function_definition", "method_declaration", "anonymous_function_creation_expression", "arrow_function"),
	},
}

var declarationTypes = map[string]nodeSet{
	basetypes.LanguageGo:         set("function_declaration", "method_declaration", "func_literal"),
	basetypes.LanguageTypeScript: set("function_declaration", "generator_function_declaration", "method_definition", "function_expression", "arrow_function"),
	basetypes.LanguageJavaScript: set("function_declaration", "generator_function_declaration", "method_definition", "function_expression", "arrow_function"),
	basetypes.LanguagePython:     set("function_definition", "lambda"),
	basetypes.LanguageRust:       set("function_item", "closure_expression"),
	basetypes.LanguageJava:       set("method_declaration", "constructor_declaration", "lambda_expression"),
	basetypes.LanguageC:          set("function_definition"),
	basetypes.LanguageCpp:        set("function_definition", "lambda_expression"),
	basetypes.LanguageCSharp:     set("method_declaration", "constructor_declaration", "local_function_statement", "lambda_expression", "anonymous_method_expression"),
	basetypes.LanguageKotlin:     set("function_declaration", "secondary_constructor", "lambda_literal"),
	basetypes.LanguagePHP:        set("function_definition", "method_declaration", "anonymous_function_creation_expression", "arrow_function"),
}
