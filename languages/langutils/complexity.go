package langutils

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// CyclomaticComplexity returns the McCabe cyclomatic complexity of the function body
func CyclomaticComplexity(body *sitter.Node, decisionTypes map[string]bool, skipDescent map[string]bool) int {
	score := 1
	if body == nil || len(decisionTypes) == 0 {
		return score
	}
	walkComplexity(body, decisionTypes, skipDescent, &score)
	return score
}

func walkComplexity(n *sitter.Node, decisionTypes, skipDescent map[string]bool, score *int) {
	if n == nil {
		return
	}
	t := n.Type()
	if decisionTypes[t] {
		*score++
	}
	if skipDescent != nil && skipDescent[t] {
		return
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		walkComplexity(n.NamedChild(i), decisionTypes, skipDescent, score)
	}
}

// Cross-language decision point table
var goComplexityNodes = map[string]bool{
	"if_statement": true, "for_statement": true,
	"expression_switch_statement": true, "type_switch_statement": true,
	"select_statement": true, "case_clause": true,
	"communication_case": true, "type_case": true,
}

var goComplexitySkip = map[string]bool{
	"func_literal": true, "function_declaration": true, "method_declaration": true,
}

var tsComplexityNodes = map[string]bool{
	"if_statement": true, "for_statement": true, "for_in_statement": true,
	"for_of_statement": true, "while_statement": true, "do_statement": true,
	"switch_case": true, "switch_default": true, "catch_clause": true,
	"ternary_expression": true, "conditional_expression": true,
}

var tsComplexitySkip = map[string]bool{
	"function_declaration": true, "function_expression": true,
	"arrow_function": true, "method_definition": true, "class_declaration": true,
}

var pyComplexityNodes = map[string]bool{
	"if_statement": true, "elif_clause": true, "for_statement": true,
	"while_statement": true, "except_clause": true, "match_statement": true,
	"case_clause": true, "conditional_expression": true,
	"list_comprehension": true, "dictionary_comprehension": true,
	"set_comprehension": true, "generator_expression": true,
}

var pyComplexitySkip = map[string]bool{
	"function_definition": true, "class_definition": true,
	"lambda": true, "decorated_definition": true,
}

var rustComplexityNodes = map[string]bool{
	"if_expression": true, "if_let_expression": true,
	"for_expression": true, "while_expression": true,
	"loop_expression": true, "match_arm": true, "match_expression": true,
}

var rustComplexitySkip = map[string]bool{
	"function_item": true, "closure_expression": true,
}

var javaComplexityNodes = map[string]bool{
	"if_statement": true, "for_statement": true,
	"enhanced_for_statement": true, "while_statement": true,
	"do_statement": true, "switch_label": true,
	"switch_block_statement_group": true, "catch_clause": true,
	"ternary_expression": true,
}

var javaComplexitySkip = map[string]bool{
	"method_declaration": true, "constructor_declaration": true,
	"lambda_expression": true, "class_declaration": true,
}

// Convenience wrapper
func GoComplexity(body *sitter.Node) int {
	return CyclomaticComplexity(body, goComplexityNodes, goComplexitySkip)
}

func TSComplexity(body *sitter.Node) int {
	return CyclomaticComplexity(body, tsComplexityNodes, tsComplexitySkip)
}

func PyComplexity(body *sitter.Node) int {
	return CyclomaticComplexity(body, pyComplexityNodes, pyComplexitySkip)
}

func RustComplexity(body *sitter.Node) int {
	return CyclomaticComplexity(body, rustComplexityNodes, rustComplexitySkip)
}

func JavaComplexity(body *sitter.Node) int {
	return CyclomaticComplexity(body, javaComplexityNodes, javaComplexitySkip)
}

// --- Cognitive complexity and loop depth ---

var goNestingTypes = map[string]bool{
	"if_statement": true, "for_statement": true,
	"expression_switch_statement": true, "type_switch_statement": true,
	"select_statement": true,
}

var tsNestingTypes = map[string]bool{
	"if_statement": true, "for_statement": true, "for_in_statement": true,
	"for_of_statement": true, "while_statement": true, "do_statement": true,
	"switch_statement": true, "catch_clause": true,
}

var pyNestingTypes = map[string]bool{
	"if_statement": true, "for_statement": true, "while_statement": true,
	"try_statement": true, "match_statement": true,
}

var rustNestingTypes = map[string]bool{
	"if_expression": true, "if_let_expression": true, "for_expression": true,
	"while_expression": true, "loop_expression": true, "match_expression": true,
}

var javaNestingTypes = map[string]bool{
	"if_statement": true, "for_statement": true, "enhanced_for_statement": true,
	"while_statement": true, "do_statement": true, "switch_statement": true,
	"switch_expression": true, "catch_clause": true, "try_statement": true,
}

var goLoopTypes = map[string]bool{"for_statement": true}
var tsLoopTypes = map[string]bool{
	"for_statement": true, "for_in_statement": true, "for_of_statement": true,
	"while_statement": true, "do_statement": true,
}
var pyLoopTypes = map[string]bool{
	"for_statement": true, "while_statement": true,
	"list_comprehension": true, "dictionary_comprehension": true,
	"set_comprehension": true, "generator_expression": true,
}
var rustLoopTypes = map[string]bool{
	"for_expression": true, "while_expression": true, "loop_expression": true,
}
var javaLoopTypes = map[string]bool{
	"for_statement": true, "enhanced_for_statement": true,
	"while_statement": true, "do_statement": true,
}

// CognitiveComplexity returns the nested weighted complexity score
func CognitiveComplexity(body *sitter.Node, decisionTypes, nestingTypes, skipDescent map[string]bool) int {
	score := 0
	if body == nil || len(decisionTypes) == 0 {
		return score
	}
	var walk func(n *sitter.Node, nesting int)
	walk = func(n *sitter.Node, nesting int) {
		if n == nil {
			return
		}
		t := n.Type()
		if decisionTypes[t] {
			score += 1 + nesting
		}
		if skipDescent != nil && skipDescent[t] {
			return
		}
		childNesting := nesting
		if nestingTypes[t] {
			childNesting++
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i), childNesting)
		}
	}
	walk(body, 0)
	return score
}

// MaxLoopDepth returns the maximum syntax nesting depth of loops in the function body
func MaxLoopDepth(body *sitter.Node, loopTypes, skipDescent map[string]bool) int {
	maxDepth := 0
	if body == nil || len(loopTypes) == 0 {
		return 0
	}
	var walk func(n *sitter.Node, depth int)
	walk = func(n *sitter.Node, depth int) {
		if n == nil {
			return
		}
		t := n.Type()
		d := depth
		if loopTypes[t] {
			d++
			if d > maxDepth {
				maxDepth = d
			}
		}
		if skipDescent != nil && skipDescent[t] {
			return
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i), d)
		}
	}
	walk(body, 0)
	return maxDepth
}

type complexityTables struct {
	decision map[string]bool
	nesting  map[string]bool
	loop     map[string]bool
	skip     map[string]bool
}

var langComplexityTables = map[string]complexityTables{
	"go":         {goComplexityNodes, goNestingTypes, goLoopTypes, goComplexitySkip},
	"typescript": {tsComplexityNodes, tsNestingTypes, tsLoopTypes, tsComplexitySkip},
	"tsx":        {tsComplexityNodes, tsNestingTypes, tsLoopTypes, tsComplexitySkip},
	"javascript": {tsComplexityNodes, tsNestingTypes, tsLoopTypes, tsComplexitySkip},
	"jsx":        {tsComplexityNodes, tsNestingTypes, tsLoopTypes, tsComplexitySkip},
	"python":     {pyComplexityNodes, pyNestingTypes, pyLoopTypes, pyComplexitySkip},
	"rust":       {rustComplexityNodes, rustNestingTypes, rustLoopTypes, rustComplexitySkip},
	"java":       {javaComplexityNodes, javaNestingTypes, javaLoopTypes, javaComplexitySkip},
}

// StampFunctionMetrics calculates the cyclomatic complexity, cognitive complexity, and maximum loop depth and tags them to the node Meta
func StampFunctionMetrics(node *basetypes.Node, body *sitter.Node, lang string) {
	if node == nil || body == nil {
		return
	}
	tbl, ok := langComplexityTables[lang]
	if !ok {
		return
	}
	cyc := CyclomaticComplexity(body, tbl.decision, tbl.skip)
	cog := CognitiveComplexity(body, tbl.decision, tbl.nesting, tbl.skip)
	loop := MaxLoopDepth(body, tbl.loop, tbl.skip)
	if cyc <= 1 && cog <= 1 && loop == 0 {
		return
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	ApplyComplexityMeta(node.Meta, cyc, cog, loop)
}

// BodyComplexityMetrics returns the complexity metrics of the function body
func BodyComplexityMetrics(body *sitter.Node, lang string) (cyc, cognitive, loopDepth int) {
	tbl, ok := langComplexityTables[lang]
	if !ok || body == nil {
		return 0, 0, 0
	}
	return CyclomaticComplexity(body, tbl.decision, tbl.skip),
		CognitiveComplexity(body, tbl.decision, tbl.nesting, tbl.skip),
		MaxLoopDepth(body, tbl.loop, tbl.skip)
}

// ApplyComplexityMeta tags three indicators to Meta mapping
func ApplyComplexityMeta(meta map[string]any, cyc, cognitive, loopDepth int) {
	if meta == nil {
		return
	}
	if cyc > 1 {
		meta[basetypes.MetaComplexity] = cyc
	}
	if cognitive > 1 {
		meta[basetypes.MetaCognitive] = cognitive
	}
	if loopDepth > 0 {
		meta[basetypes.MetaLoopDepth] = loopDepth
	}
}
