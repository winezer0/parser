package c_lang

import (
	"fmt"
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
		if function := cFunctionValue(w.em.Result, node, name); function != nil {
			return []string{function.ID}
		}
		binding := w.tenv.resolve(w.ownerID, name, node)
		if binding == nil {
			return nil
		}
		return append(append([]string(nil), w.scope.bindings[binding.key]...), w.cOpaqueContentReads(node)...)
	case "field_expression":
		if access, ok := w.memberLocation(node); ok {
			return append([]string{w.locationValues().Read(access)}, w.cOpaqueContentReads(node.ChildByFieldName(sourceAccessArgument))...)
		}
		return nil
	case "call_expression":
		callee := cCallTargetName(node, w.src)
		if callee != "" {
			to, _ := cCallBinding(w.em.Result, node, callee)
			return []string{w.em.ToNodeID(to)}
		}
	case "number_literal":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageC, IsResolved: false})}
	case "string_literal":
		text := node.Content(w.src)
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: text, Language: basetypes.LanguageC, IsResolved: false})}
	case "char_literal":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageC, IsResolved: false})}
	case "true":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "true", Language: basetypes.LanguageC, IsResolved: false})}
	case "false":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "false", Language: basetypes.LanguageC, IsResolved: false})}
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
		if access, ok := w.memberLocation(node); ok {
			return append([]string{w.locationValues().Read(access)}, w.cOpaqueContentReads(node.ChildByFieldName(sourceAccessArgument))...)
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
	case "identifier", "number_literal", "string_literal", "char_literal", "true", "false":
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
		return w.cOpaqueContentReads(node)
	}
	return w.exprSources(node)
}

// emitCAssignment records or emits a direct C assignment.
func (w *cFlowWalker) emitCAssignment(source, target string, node *sitter.Node, candidate bool) {
	if node == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	meta := cIndexedCandidateMeta(candidate)
	if w.mode == cFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line, SourceCol: col, Meta: meta})
		}
		return
	}
	w.emitCValueFlow(source, target, line, col, candidate)
}

func cIndexedCandidateMeta(candidate bool) map[string]any {
	if candidate {
		return map[string]any{basetypes.MetaCandidate: true}
	}
	return nil
}

// recordCCallResult records C's callee-to-local call-result relationship.
func (w *cFlowWalker) recordCCallResult(node *sitter.Node, target string, line int) {
	if node == nil || node.Type() != "call_expression" {
		return
	}
	callee := cCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	to, selected := cCallBinding(w.em.Result, node, callee)
	calleeID := w.em.ToNodeID(to)
	meta := cFlowCallMeta(selected, w.ownerID, calleeID)
	meta[basetypes.MetaReturnsToCall] = true
	at := cPosition(node)
	if w.mode == cFlowBase && w.facts != nil {
		w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: to, CallLine: at.Line, CallCol: at.Column, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Meta: meta}}})
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: calleeID, To: w.em.Result.EndpointIdentity(target), Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: at.Line, SourceCol: at.Column, Meta: meta}))
}

func cCallTargetName(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "call_expression" {
		return ""
	}
	fn := node.ChildByFieldName("function")
	if fn == nil {
		return ""
	}
	return cCalleeSlot(fn, src)
}

// cCalleeSlot preserves the base lexical slot for indirect syntax without proving its target.
func cCalleeSlot(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "identifier" {
		return node.Content(src)
	}
	if argument := node.ChildByFieldName("argument"); argument != nil {
		return cCalleeSlot(argument, src)
	}
	if node.Type() == "parenthesized_expression" && node.NamedChildCount() == 1 {
		return cCalleeSlot(node.NamedChild(0), src)
	}
	return strings.TrimSpace(node.Content(src))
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

// ensureCLocalNode emits a local once and retains its declaration spelling when available.
func (w *cFlowWalker) ensureCLocalNode(name string, line, col int, declaredType string) string {
	id := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: w.filePath, IsResolved: false})
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	meta := map[string]any{basetypes.MetaLexicalDeclaration: fmt.Sprintf("%d:%d", line, col)}
	if declaredType != "" {
		meta[basetypes.MetaFieldType] = declaredType
	}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, EndLine: line, Language: basetypes.LanguageC,
		StartCol: col, EndCol: col + len(name), Meta: meta,
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: id, To: w.em.Result.EndpointIdentity(w.ownerID),
		Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: line,
	}))
	return id
}

func (w *cFlowWalker) emitCValueFlow(fromID, toID string, line, col int, candidates ...bool) {
	if fromID == "" || toID == "" {
		return
	}
	candidate := len(candidates) > 0 && candidates[0]
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: w.em.Result.EndpointIdentity(toID),
		Kind: basetypes.EdgeValueFlow, SourceFile: w.filePath, Line: line, SourceCol: col, Meta: cIndexedCandidateMeta(candidate),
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
