package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// returnUsageSpec drives classifyReturnUsage for each language.
type returnUsageSpec struct {
	goroutine             map[string]bool
	deferred              map[string]bool
	returns               map[string]bool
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

// ClassifyReturnUsage walks upward from a call node and returns the return-value usage label.
func ClassifyReturnUsage(call *sitter.Node, src []byte, spec *returnUsageSpec) string {
	if call == nil || spec == nil {
		return ""
	}
	child := call
	parent := call.Parent()
	for hops := 0; parent != nil && hops < returnUsageMaxHops; hops++ {
		kind := parent.Type()
		switch {
		case spec.goroutine[kind]:
			return basetypes.ReturnUsageGoroutine
		case spec.deferred[kind]:
			return basetypes.ReturnUsageDeferred
		case spec.returns[kind]:
			return basetypes.ReturnUsageReturned
		case spec.closures[kind]:
			return basetypes.ReturnUsageReturned
		default:
		}
		if field, ok := spec.assign[kind]; ok {
			return classifyAssign(parent, child, field, src, spec)
		}
		if spec.argument[kind] {
			owner := parent.Parent()
			if len(spec.argOwners) == 0 || (owner != nil && spec.argOwners[owner.Type()]) {
				return basetypes.ReturnUsageArgument
			}
			child, parent = parent, owner
			continue
		}
		if fields, ok := spec.condition[kind]; ok {
			if matchesConditionField(parent, child, fields, spec) {
				return basetypes.ReturnUsageCondition
			}
			child, parent = parent, parent.Parent()
			continue
		}
		if field, ok := spec.chain[kind]; ok {
			if c := parent.ChildByFieldName(field); c != nil && sameSpan(c, child) {
				return basetypes.ReturnUsageArgument
			}
			child, parent = parent, parent.Parent()
			continue
		}
		if spec.discard[kind] {
			return basetypes.ReturnUsageDiscarded
		}
		if spec.body[kind] {
			if isLastNamedChild(parent, child) {
				child, parent = parent, parent.Parent()
				continue
			}
			return basetypes.ReturnUsageDiscarded
		}
		if spec.transparent[kind] {
			child, parent = parent, parent.Parent()
			continue
		}
		return ""
	}
	return ""
}

func classifyAssign(parent, child *sitter.Node, sinkField string, src []byte, spec *returnUsageSpec) string {
	if sinkField == "" {
		return basetypes.ReturnUsageAssigned
	}
	total, blank := 0, 0
	for i := 0; i < int(parent.ChildCount()); i++ {
		if parent.FieldNameForChild(i) != sinkField {
			continue
		}
		c := parent.Child(i)
		if c == nil {
			continue
		}
		if sameSpan(c, child) || containsSpan(c, child) {
			return ""
		}
		t, b := countSinkLeaves(c, src, spec)
		total += t
		blank += b
	}
	switch {
	case total == 0:
		return basetypes.ReturnUsageDiscarded
	case blank == 0:
		return basetypes.ReturnUsageAssigned
	case blank == total:
		return basetypes.ReturnUsageDiscarded
	default:
		return basetypes.ReturnUsagePartiallyIgnored
	}
}

func countSinkLeaves(n *sitter.Node, src []byte, spec *returnUsageSpec) (total, blank int) {
	isBlank := func(c *sitter.Node) bool {
		return strings.TrimSpace(c.Content(src)) == "_"
	}
	if spec.sinkLists[n.Type()] {
		for i := 0; i < int(n.ChildCount()); i++ {
			c := n.Child(i)
			if c == nil {
				continue
			}
			if !c.IsNamed() && !isBlank(c) {
				continue
			}
			total++
			if isBlank(c) {
				blank++
			}
		}
		return total, blank
	}
	if isBlank(n) {
		return 1, 1
	}
	return 1, 0
}

func matchesConditionField(parent, child *sitter.Node, fields []string, spec *returnUsageSpec) bool {
	if len(fields) == 0 {
		ck := child.Type()
		return !spec.blocks[ck] && !spec.conditionExcludeKinds[ck]
	}
	for _, f := range fields {
		if c := parent.ChildByFieldName(f); c != nil && sameSpan(c, child) {
			return true
		}
	}
	return false
}

func sameSpan(a, b *sitter.Node) bool {
	return a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte()
}

func containsSpan(outer, inner *sitter.Node) bool {
	return outer.StartByte() <= inner.StartByte() && inner.EndByte() <= outer.EndByte() &&
		(outer.StartByte() != inner.StartByte() || outer.EndByte() != inner.EndByte())
}

func isLastNamedChild(parent, child *sitter.Node) bool {
	n := int(parent.NamedChildCount())
	if n == 0 {
		return false
	}
	last := parent.NamedChild(n - 1)
	return last != nil && sameSpan(last, child)
}

// StampReturnUsage records the return-value usage label on the call edge Meta.
func StampReturnUsage(e *basetypes.Edge, usage string) {
	if e == nil || usage == "" {
		return
	}
	if e.Meta == nil {
		e.Meta = map[string]any{}
	}
	e.Meta[basetypes.MetaReturnUsage] = usage
}

func kindSet(kinds ...string) map[string]bool {
	m := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		m[k] = true
	}
	return m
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
