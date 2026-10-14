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
	if name == "" || name == "_" {
		return
	}
	line := int(pattern.StartPoint().Row) + 1
	valueNode := node.ChildByFieldName("value")
	if valueNode == nil {
		w.scope.bindings[name] = nil
		return
	}
	localID := w.ensureRsLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(pattern.StartPoint().Column))
	sources := w.flowSources(valueNode)
	for _, srcID := range sources {
		w.emitRsAssignment(srcID, localID, line)
	}
	if w.mode == rsFlowBase {
		w.recordRsCallResult(valueNode, localID, line)
	}
	w.scope.bindings[name] = []string{localID}
}

func (w *rsFlowWalker) handleRsAssignment(node *sitter.Node) {
	if node.Type() != "assignment_expression" {
		return
	}
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		if name == "" || name == "_" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensureRsLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		sources := w.flowSources(right)
		for _, srcID := range sources {
			w.emitRsAssignment(srcID, localID, line)
		}
		if w.mode == rsFlowBase {
			w.recordRsCallResult(right, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
}

func (w *rsFlowWalker) handleRsCall(node *sitter.Node) {
	if node.Type() != "call_expression" {
		return
	}
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	// Semantic classification
	fn := node.ChildByFieldName("function")
	cs := classifyRustCall(fn, w.src)
	calleeTo := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false})
	line := int(node.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == rsFlowFull && w.facts != nil && w.facts.HasBaseCompleteCallAt(w.ownerID, calleeTo, line, col) {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		sources := w.flowSources(arg)
		for _, srcID := range sources {
			meta := map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
			}
			if w.mode == rsFlowBase {
				if w.facts != nil {
					w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: col, BaseComplete: true, ArgumentFacts: []basetypes.CallArgumentFact{{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: meta}}})
				}
				continue
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: calleeNode,
				Kind: basetypes.EdgeArgOf, Line: line, SourceCol: col, Meta: meta,
			}))
		}
		if w.mode == rsFlowBase && len(sources) == 0 && !w.isRsBaseSource(arg) && w.facts != nil {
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
	w.emitRsReturnSources(expr, int(node.StartPoint().Row)+1)
}

// handleRsTailReturn records an expression-bodied Rust function return.
func (w *rsFlowWalker) handleRsTailReturn(body *sitter.Node) {
	tail := rustTailExpression(body, w.src)
	if tail == nil {
		return
	}
	w.emitRsReturnSources(tail, int(tail.StartPoint().Row)+1)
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
	case "identifier", "call_expression", "binary_expression", "unary_expression", "if_expression", "match_expression", "block", "tuple_expression", "array_expression", "struct_expression", "await_expression", "try_expression", "reference_expression", "deref_expression", "parenthesized_expression", "integer_literal", "float_literal", "boolean_literal", "char_literal", "string_literal":
		return tail
	}
	return nil
}

// emitRsReturnSources records sources for explicit and implicit returns.
func (w *rsFlowWalker) emitRsReturnSources(expr *sitter.Node, line int) {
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
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: kind})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: basetypes.ToNode{ID: w.ownerID, IsResolved: true}, Kind: kind, Line: line,
		}))
	}
}
