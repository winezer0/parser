package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *rsFlowWalker) handleRsLetDecl(node *sitter.Node) {
	if node.Type() != "let_declaration" {
		return
	}
	pattern := node.ChildByFieldName("pattern")
	if pattern == nil || pattern.Type() != "identifier" {
		return
	}
	name := strings.TrimSpace(pattern.Content(w.src))
	key := w.bindingKey(pattern, true)
	if name == "" || name == "_" {
		return
	}
	line := int(pattern.StartPoint().Row) + 1
	valueNode := node.ChildByFieldName("value")
	localID := w.ensureRsLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(pattern.StartPoint().Column))
	if valueNode == nil {
		w.scope.bindings[key] = nil
		return
	}
	sources := w.flowSources(valueNode)
	if rsUnderlyingCallExpression(valueNode) != nil {
		sources = nil
	}
	for _, srcID := range sources {
		w.emitRsAssignment(srcID, localID, pattern)
	}
	w.recordRsCallResult(valueNode, localID, line)
	w.scope.bindings[key] = []string{localID}
	w.bindLocationObject(localID, valueNode, true)
}

// handleRsAssignment separates definite writes while retaining conditional alternatives.
func (w *rsFlowWalker) handleRsAssignment(node *sitter.Node) {
	if node.Type() != "assignment_expression" {
		return
	}
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if access, ok := w.memberLocation(left); ok {
		w.writeLocationValue(access, right)
		return
	}
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		key := w.bindingKey(left, false)
		if key == "" {
			return
		}
		if name == "" || name == "_" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[key]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			lookup := w.expressions.lookup(name, "", left)
			localID = w.expressions.graphDeclaration(lookup.Binding)
			if localID == "" {
				return
			}
		}
		if w.controlDepth == 0 {
			localID = w.ensureRsLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		sources := w.flowSources(right)
		if rsUnderlyingCallExpression(right) != nil {
			sources = nil
		}
		for _, srcID := range sources {
			w.emitRsAssignment(srcID, localID, left)
		}
		w.bindLocationObject(localID, right, false)
		w.recordRsCallResult(right, localID, line)
		w.scope.bindings[key] = []string{localID}
		return
	}
}

func (w *rsFlowWalker) handleRsCall(node *sitter.Node) {
	w.refineRsCallReceiver(node)
	if node.Type() != "call_expression" {
		return
	}
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	// Semantic classification
	fn := rustCallFunction(node)
	cs := classifyRustCall(fn, w.src)
	calleeNode := w.flowCallTarget(node)
	w.recordRsMutableCall(node, calleeNode)
	calleeTo := w.em.ToNodeID(calleeNode)
	line := int(node.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == rsFlowFull && w.facts != nil && w.facts.HasBaseCompleteCallAt(w.ownerID, calleeTo, line, col) {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		position := basetypes.ParameterIndexFromZeroBased(i)
		if fn.Type() == "field_expression" {
			position++
		}
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		sources := w.flowSources(arg)
		uncertain := w.uncertainStorageArgument(arg)
		if len(sources) == 0 && uncertain != "" && w.mode == rsFlowFull {
			sources = []string{uncertain}
		}
		for _, srcID := range sources {
			meta := map[string]any{basetypes.MetaArgIndex: position, basetypes.MetaCallerCallable: w.ownerID}
			if uncertain != "" {
				meta[basetypes.MetaCandidate] = true
				meta[basetypes.MetaValueProof] = basetypes.ValueProofCandidate
				meta[basetypes.MetaValueAssumption] = basetypes.ValueAssumptionMayAlias
			}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
			}
			if w.mode == rsFlowBase {
				if w.facts != nil {
					w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: col, BaseComplete: true, ArgumentFacts: []basetypes.CallArgumentFact{{Source: srcID, Position: position, Meta: meta}}})
				}
				continue
			}
			materializeRsCallFact(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: col, ArgumentFacts: []basetypes.CallArgumentFact{{Source: srcID, Position: position, Meta: meta}}}, w.em)
		}
		if w.mode == rsFlowBase && len(sources) == 0 && (!w.isRsBaseSource(arg) || uncertain != "") && w.facts != nil {
			w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: col, BaseComplete: false})
		}
	}
}

func (w *rsFlowWalker) handleRsReturn(node *sitter.Node) {
	if node.Type() != "return_expression" {
		return
	}
	var expr *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c != nil {
			expr = c
			break
		}
	}
	if expr == nil {
		return
	}
	w.emitRsReturnSources(expr)
}

// handleRsTailReturn records an expression-bodied Rust function return.
func (w *rsFlowWalker) handleRsTailReturn(body *sitter.Node) {
	tail := rustTailExpression(body, w.src)
	if tail == nil {
		return
	}
	w.emitRsReturnSources(tail)
}

// rustTailExpression finds a value-bearing expression at the end of a block.
func rustTailExpression(body *sitter.Node, src []byte) *sitter.Node {
	if body == nil || body.NamedChildCount() == 0 {
		return nil
	}
	tail := body.NamedChild(int(body.NamedChildCount()) - 1)
	if tail == nil {
		return nil
	}
	if tail.Type() == "expression_statement" {
		if strings.HasSuffix(strings.TrimSpace(tail.Content(src)), ";") || tail.NamedChildCount() != 1 {
			return nil
		}
		tail = tail.NamedChild(0)
	}
	switch tail.Type() {
	case operationSyntaxFieldExpression:
		return tail
	case "identifier", "call_expression", "binary_expression", "unary_expression", "if_expression", "match_expression", "block", "tuple_expression", "array_expression", "struct_expression", "await_expression", "try_expression", "reference_expression", "deref_expression", "parenthesized_expression", "integer_literal", "float_literal", "boolean_literal", "char_literal", "string_literal":
		return tail
	}
	return nil
}

// emitRsReturnSources records sources for explicit and implicit returns.
func (w *rsFlowWalker) emitRsReturnSources(expr *sitter.Node) {
	if expr == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(expr.StartPoint().Column)
	if call := rsUnderlyingCallExpression(expr); call != nil && w.mode == rsFlowBase && w.facts != nil {
		w.recordRsCallResult(call, w.ownerID, line)
		return
	}
	if call := rsUnderlyingCallExpression(expr); call != nil {
		target := w.flowCallTarget(call)
		id := w.em.ToNodeID(target)
		if w.facts != nil && w.facts.Collected && w.facts.HasBaseCompleteCallAt(w.ownerID, id, rustPosition(call).Line, rustPosition(call).Column) {
			return
		}
		meta := map[string]any{basetypes.MetaReturnsToCall: true, basetypes.MetaCalleeTarget: id, basetypes.MetaCallerCallable: w.ownerID}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: w.ownerID, IsResolved: true}, Kind: basetypes.EdgeReturnsTo, Line: rustPosition(call).Line, SourceNode: call, Meta: meta}))
		return
	}
	sources := w.returnSources(expr)
	kind := basetypes.EdgeValueFlow
	if rsUnderlyingCallExpression(expr) != nil {
		kind = basetypes.EdgeReturnsTo
	}
	for _, srcID := range sources {
		if srcID == "" {
			continue
		}
		if w.mode == rsFlowBase && w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: kind})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: basetypes.ToNode{ID: w.ownerID, IsResolved: true}, Kind: kind, Line: line, SourceCol: col,
		}))
	}
}
