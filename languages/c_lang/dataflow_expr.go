package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *cFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		return append([]string(nil), w.scope.bindings[name]...)
	case "field_expression":
		return nil
	case "call_expression":
		callee := cCallTargetName(node, w.src)
		if callee != "" {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}, w.em.ContextSnapshot())}
		}
	case "number_literal":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageC, IsResolved: false}, w.em.ContextSnapshot())}
	case "string_literal":
		text := node.Content(w.src)
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: text, Language: basetypes.LanguageC, IsResolved: false}, w.em.ContextSnapshot())}
	case "char_literal":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageC, IsResolved: false}, w.em.ContextSnapshot())}
	case "true":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "true", Language: basetypes.LanguageC, IsResolved: false}, w.em.ContextSnapshot())}
	case "false":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "false", Language: basetypes.LanguageC, IsResolved: false}, w.em.ContextSnapshot())}
	case "null":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "null", Language: basetypes.LanguageC, IsResolved: false}, w.em.ContextSnapshot())}
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "binary_expression":
		var sources []string
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		sources = append(sources, w.exprSources(left)...)
		sources = append(sources, w.exprSources(right)...)
		return dedupeCStrings(sources)
	case "conditional_expression":
		var sources []string
		if con := node.ChildByFieldName("consequence"); con != nil {
			sources = append(sources, w.exprSources(con)...)
		}
		if alt := node.ChildByFieldName("alternative"); alt != nil {
			sources = append(sources, w.exprSources(alt)...)
		}
		return dedupeCStrings(sources)
	case "unary_expression":
		arg := node.ChildByFieldName("argument")
		if arg != nil {
			return w.exprSources(arg)
		}
	case "cast_expression":
		val := cCastValue(node)
		if val != nil {
			return w.exprSources(val)
		}
	case "sizeof_expression":
		return nil
	case "subscript_expression":
		val := node.ChildByFieldName("argument")
		if val != nil {
			return w.exprSources(val)
		}
	case "argument_list":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeCStrings(sources)
	case "initializer_list":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeCStrings(sources)
	case "compound_statement":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeCStrings(sources)
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeCStrings(sources)
}

// simpleExprSources returns only direct sources supported by BaseValueFlow.
func (w *cFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "number_literal", "string_literal", "char_literal", "true", "false", "null":
		return w.exprSources(node)
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	}
	return nil
}

// flowSources returns sources owned by the active value-flow stage.
func (w *cFlowWalker) flowSources(node *sitter.Node) []string {
	if w.mode == cFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == cFlowFull && len(w.simpleExprSources(node)) > 0 {
		return nil
	}
	return w.exprSources(node)
}

// emitCAssignment records or emits a direct C assignment.
func (w *cFlowWalker) emitCAssignment(source, target string, line int) {
	if w.mode == cFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitCValueFlow(source, target, line)
}

// recordCCallResult records C's callee-to-local call-result relationship.
func (w *cFlowWalker) recordCCallResult(node *sitter.Node, target string, line int) {
	if w.mode != cFlowBase || w.facts == nil || node == nil || node.Type() != "call_expression" {
		return
	}
	callee := cCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
	calleeID := basetypes.ToNodeIDWithContext(calleeNode, w.em.ContextSnapshot())
	w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: line, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: callee}}}})
}

func cCallTargetName(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "call_expression" {
		return ""
	}
	fn := node.ChildByFieldName("function")
	if fn == nil {
		return ""
	}
	return strings.TrimSpace(fn.Content(src))
}

func cCastValue(node *sitter.Node) *sitter.Node {
	if node == nil || node.Type() != "cast_expression" {
		return nil
	}
	val := node.ChildByFieldName("value")
	if val != nil {
		return val
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c != nil && c.Type() != "type_descriptor" && c.Type() != "type" {
			return c
		}
	}
	return nil
}

func (w *cFlowWalker) ensureCLocalNode(name string, line, col int) string {
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, IsResolved: false}, w.em.ContextSnapshot())
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{
		ID: id, Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, EndLine: line, Language: basetypes.LanguageC,
		StartCol: col, EndCol: col + len(name),
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: id, To: basetypes.ToNodeFromID(w.ownerID),
		Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: line,
	}))
	return id
}

func (w *cFlowWalker) emitCValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: basetypes.ToNodeFromID(toID),
		Kind: basetypes.EdgeValueFlow, SourceFile: w.filePath, Line: line,
	}))
}

func (w *cFlowWalker) handleCReturnsToExpr(node *sitter.Node, localID string, line int) {
	if node == nil || localID == "" || node.Type() != "call_expression" {
		return
	}
	callee := cCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: basetypes.ToNodeIDWithContext(calleeNode, w.em.ContextSnapshot()), To: basetypes.ToNodeFromID(localID),
		Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		Meta: map[string]any{basetypes.MetaCalleeTarget: callee},
	}))
}

func dedupeCStrings(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, s := range list {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
