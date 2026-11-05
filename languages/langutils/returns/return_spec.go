package returns

import "github.com/winezer0/parser/basetypes"

// returnUsageSpec drives classifyReturnUsage for each language.
type returnUsageSpec struct {
	goroutine             map[string]bool
	deferred              map[string]bool
	returns               map[string]bool
	returnKeywords        map[string]string
	assign                map[string]string
	sinkLists             map[string]bool
	argument              map[string]bool
	argOwners             map[string]bool
	condition             map[string][]string
	conditionExcludeKinds map[string]bool
	chain                 map[string]string
	discard               map[string]bool
	body                  map[string]bool
	closures              map[string]bool
	transparent           map[string]bool
	blocks                map[string]bool
}

const returnUsageMaxHops = 32

const (
	explicitReturnStatement   = "return_statement"
	explicitReturnParentheses = "parenthesized_expression"
	kotlinReturnJump          = "jump_expression"
	kotlinReturnKeyword       = "return"
)

// ExplicitReturnUsageSpec proves only explicit returns; other use contexts remain unknown.
var ExplicitReturnUsageSpec = &returnUsageSpec{
	returns:     kindSet(explicitReturnStatement),
	transparent: kindSet(explicitReturnParentheses),
}

// KotlinReturnUsageSpec distinguishes return jumps from throw, break, and continue.
var KotlinReturnUsageSpec = &returnUsageSpec{
	returnKeywords: map[string]string{kotlinReturnJump: kotlinReturnKeyword},
	transparent:    kindSet(explicitReturnParentheses),
}

// --- Per-language tables --------------------------------------------

var GoReturnUsageSpec = &returnUsageSpec{
	goroutine: kindSet("go_statement"),
	deferred:  kindSet("defer_statement"),
	returns:   kindSet("return_statement"),
	assign: map[string]string{
		"assignment_statement":  "left",
		"short_var_declaration": "left",
		"var_spec":              "name",
		"range_clause":          "left",
		"send_statement":        "",
	},
	sinkLists: kindSet("expression_list"),
	argument:  kindSet("argument_list", "special_argument_list"),
	argOwners: kindSet("call_expression"),
	condition: map[string][]string{
		"if_statement":                {"condition"},
		"for_statement":               {},
		"for_clause":                  {"condition"},
		"expression_switch_statement": {"value"},
		"type_switch_statement":       {"value"},
	},
	chain: map[string]string{
		"selector_expression": "operand",
		"call_expression":     "function",
	},
	discard: kindSet("expression_statement"),
	transparent: kindSet(
		"expression_list", "parenthesized_expression", "binary_expression",
		"unary_expression", "index_expression", "slice_expression",
		"type_assertion_expression", "type_conversion_expression",
		"literal_element", "keyed_element", "literal_value", "composite_literal",
	),
	blocks: kindSet("block"),
}

var PyReturnUsageSpec = &returnUsageSpec{
	returns: kindSet("return_statement", "lambda"),
	assign: map[string]string{
		"assignment":           "left",
		"augmented_assignment": "left",
	},
	sinkLists: kindSet("pattern_list", "tuple_pattern"),
	argument:  kindSet("argument_list"),
	argOwners: kindSet("call"),
	condition: map[string][]string{
		"if_statement":    {"condition"},
		"elif_clause":     {"condition"},
		"while_statement": {"condition"},
		"for_statement":   {"right"},
	},
	chain: map[string]string{
		basetypes.MetaAttribute: "object",
		"call":                  "function",
	},
	discard: kindSet("expression_statement"),
	transparent: kindSet(
		"await", "parenthesized_expression", "binary_operator",
		"boolean_operator", "comparison_operator", "not_operator",
		"unary_operator", "conditional_expression", "subscript",
		"expression_list", "tuple", "list", "set", "dictionary", "pair",
	),
	blocks: kindSet("block"),
}

var JSTSReturnUsageSpec = &returnUsageSpec{
	returns: kindSet("return_statement", "arrow_function"),
	assign: map[string]string{
		"variable_declarator":             "name",
		"assignment_expression":           "left",
		"augmented_assignment_expression": "left",
		"public_field_definition":         "name",
	},
	sinkLists: kindSet("array_pattern"),
	argument:  kindSet("arguments"),
	argOwners: kindSet("call_expression", "new_expression"),
	condition: map[string][]string{
		"if_statement":     {"condition"},
		"while_statement":  {"condition"},
		"do_statement":     {"condition"},
		"for_statement":    {"condition"},
		"for_in_statement": {"right"},
		"switch_statement": {"value"},
	},
	chain: map[string]string{
		"member_expression": "object",
		"call_expression":   "function",
	},
	discard: kindSet("expression_statement"),
	transparent: kindSet(
		"parenthesized_expression", "binary_expression", "unary_expression",
		"ternary_expression", "await_expression", "subscript_expression",
		"template_substitution", "spread_element", "object", "pair", "array",
		"sequence_expression",
		"as_expression", "satisfies_expression", "non_null_expression",
		"type_assertion",
	),
	blocks: kindSet("statement_block"),
}

var JavaReturnUsageSpec = &returnUsageSpec{
	returns: kindSet("return_statement", "lambda_expression"),
	assign: map[string]string{
		"variable_declarator":   "name",
		"assignment_expression": "left",
	},
	argument:  kindSet("argument_list"),
	argOwners: kindSet("method_invocation", "object_creation_expression", "explicit_constructor_invocation"),
	condition: map[string][]string{
		"if_statement":           {"condition"},
		"while_statement":        {"condition"},
		"do_statement":           {"condition"},
		"for_statement":          {"condition"},
		"enhanced_for_statement": {"value"},
		"switch_expression":      {"condition"},
	},
	chain: map[string]string{
		"method_invocation": "object",
		"field_access":      "object",
	},
	discard: kindSet("expression_statement"),
	transparent: kindSet(
		"parenthesized_expression", "binary_expression", "unary_expression",
		"ternary_expression", "cast_expression", "array_access",
		"array_initializer", "argument", "instanceof_expression",
	),
	blocks: kindSet("block"),
}

var RustReturnUsageSpec = &returnUsageSpec{
	returns: kindSet("return_expression", "function_item", "closure_expression"),
	assign: map[string]string{
		"let_declaration":       "pattern",
		"assignment_expression": "left",
	},
	sinkLists: kindSet("tuple_pattern"),
	argument:  kindSet("arguments"),
	argOwners: kindSet("call_expression"),
	condition: map[string][]string{
		"if_expression":    {"condition"},
		"while_expression": {"condition"},
		"match_expression": {"value"},
		"for_expression":   {"value"},
	},
	chain: map[string]string{
		"field_expression": "value",
		"call_expression":  "function",
	},
	discard: kindSet("expression_statement"),
	transparent: kindSet(
		"block", "parenthesized_expression", "binary_expression",
		"unary_expression", "reference_expression", "try_expression",
		"await_expression", "let_condition", "match_arm", "match_block",
		"else_clause", "tuple_expression", "array_expression",
		"struct_expression", "field_initializer", "field_initializer_list",
		"index_expression", "range_expression", "type_cast_expression",
	),
	blocks: kindSet("block"),
}

var CSharpReturnUsageSpec = &returnUsageSpec{
	returns: kindSet("return_statement", "lambda_expression", "arrow_expression_clause"),
	assign: map[string]string{
		"variable_declarator":   "name",
		"assignment_expression": "left",
	},
	argument:  kindSet("argument_list"),
	argOwners: kindSet("invocation_expression", "object_creation_expression", "implicit_object_creation_expression"),
	condition: map[string][]string{
		"if_statement":      {"condition"},
		"while_statement":   {"condition"},
		"do_statement":      {"condition"},
		"for_statement":     {"condition"},
		"foreach_statement": {"right"},
		"switch_statement":  {"value"},
		"switch_expression": {},
	},
	conditionExcludeKinds: kindSet("switch_expression_arm"),
	chain: map[string]string{
		"member_access_expression": "expression",
	},
	discard: kindSet("expression_statement"),
	transparent: kindSet(
		"argument", "parenthesized_expression", "binary_expression",
		"prefix_unary_expression", "postfix_unary_expression",
		"cast_expression", "conditional_expression", "await_expression",
		"element_access_expression", "interpolation",
		"conditional_access_expression",
	),
	blocks: kindSet("block"),
}
