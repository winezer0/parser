package java

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *javaFlowWalker) handleLocalVarDecl(node *sitter.Node) {
	typeName := ""
	if ty := node.ChildByFieldName("type"); ty != nil {
		typeName = normalizeJavaTypeName(ty.Content(w.src))
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		d := node.NamedChild(i)
		if d == nil || d.Type() != "variable_declarator" {
			continue
		}
		nameNode := d.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(w.src)
		if name == "" || name == "_" {
			continue
		}
		line := int(d.StartPoint().Row) + 1
		localID := w.javaEnsureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(d.StartPoint().Column), typeName)
		w.scope.bindings[name] = []string{localID}
		if typeName != "" {
			w.scope.types[name] = typeName
		}
		val := d.ChildByFieldName("value")
		if val != nil {
			if w.skipJavaBaseCallResult(val, line) {
				w.scope.bindings[name] = []string{localID}
				continue
			}
			sources := w.flowSources(val)
			for _, source := range sources {
				w.emitJavaAssignment(source, localID, line)
			}
			w.recordJavaCallResult(val, localID, line)
		}
	}
}

func (w *javaFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	sources := w.flowSources(right)
	if left.Type() == "identifier" {
		name := left.Content(w.src)
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			targetID := ids[0]
			for _, source := range sources {
				w.emitJavaAssignment(source, targetID, line)
			}
			if w.skipJavaBaseCallResult(right, line) {
				w.scope.bindings[name] = []string{targetID}
				return
			}
			w.recordJavaCallResult(right, targetID, line)
			for _, s := range sources {
				if s != "" {
					w.scope.bindings[name] = append(w.scope.bindings[name], s)
				}
			}
		}
	} else if left.Type() == "field_access" {
		fieldID := w.javaResolveFieldAccess(left)
		if fieldID != "" {
			w.emitJavaValueFlow(sources, fieldID, line)
		}
	}
}

func (w *javaFlowWalker) handleCall(node *sitter.Node) {
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	name := javaCallMethodName(node, w.src)
	if name == "" {
		return
	}
	// semantic classification
	fn := node.ChildByFieldName("function")
	if fn == nil {
		fn = node
	}
	cs := classifyJavaCall(fn, w.src)
	lineNum := int(node.StartPoint().Row) + 1
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageJava, IsResolved: false}
	calleeNode.ArgCount = javaCallArgCount(node)
	calleeID := w.em.ToNodeID(calleeNode)
	if w.mode == javaFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeID, lineNum) {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: lineNum, CallCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), BaseComplete: true}
	fact.Semantic = basetypes.FlowSemanticFact{Category: cs.category, Helper: cs.helper}
	argIndex := 0
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		sources := w.flowSources(arg)
		for _, source := range sources {
			meta := map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(argIndex)}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
			}
			if w.mode == javaFlowBase {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: source, Position: basetypes.ParameterIndexFromZeroBased(argIndex), Meta: meta})
				continue
			}
			w.emitJavaArgOf([]string{source}, name, argIndex, lineNum, basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column))
		}
		if w.mode == javaFlowBase && len(sources) == 0 && !isJavaBaseSource(arg) {
			fact.BaseComplete = false
		}
		argIndex++
	}
	if w.mode == javaFlowBase && w.facts != nil {
		w.facts.AddCall(fact)
	}
}

// skipJavaBaseCallResult reports whether BaseValueFlow already owns a direct call result.
func (w *javaFlowWalker) skipJavaBaseCallResult(expr *sitter.Node, line int) bool {
	if w.mode != javaFlowFull || w.facts == nil || expr == nil || expr.Type() != "method_invocation" {
		return false
	}
	name := javaCallMethodName(expr, w.src)
	if name == "" {
		return false
	}
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageJava, IsResolved: false}
	calleeID := w.em.ToNodeID(callee)
	return w.facts.HasBaseCompleteCall(w.ownerID, calleeID, line)
}

func (w *javaFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() != ";" {
				expr = c
				break
			}
		}
	}
	if expr == nil {
		return
	}
	sources := w.flowSources(expr)
	line := int(node.StartPoint().Row) + 1
	if w.mode == javaFlowBase && len(sources) == 0 && expr.Type() == "method_invocation" {
		if name := javaCallMethodName(expr, w.src); name != "" {
			callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageJava, IsResolved: false}
			callee.ArgCount = javaCallArgCount(expr)
			sources = []string{w.em.ToNodeID(callee)}
		}
	}
	for _, source := range sources {
		if w.mode == javaFlowBase && w.facts != nil {
			kind := basetypes.EdgeValueFlow
			if expr.Type() == "method_invocation" {
				kind = basetypes.EdgeReturnsTo
			}
			w.facts.AddReturn(basetypes.ReturnFact{Source: source, Target: w.ownerID, Line: line, Kind: kind})
			continue
		}
		if expr.Type() == "method_invocation" {
			w.emitJavaReturnsTo([]string{source}, line)
		} else {
			w.emitJavaValueFlow([]string{source}, w.ownerID, line)
		}
	}
}
