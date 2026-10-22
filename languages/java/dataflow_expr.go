package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *javaFlowWalker) javaExprSources(expr *sitter.Node) []string {
	if expr == nil {
		return nil
	}
	var out []string
	seen := map[uintptr]bool{}
	var collect func(n *sitter.Node)
	collect = func(n *sitter.Node) {
		if n == nil || seen[n.Id()] {
			return
		}
		seen[n.Id()] = true
		switch n.Type() {
		case "identifier":
			name := n.Content(w.src)
			if ids, ok := w.scope.bindings[name]; ok {
				out = append(out, ids...)
			}
			if ids, ok := w.scope.bindings["this."+name]; ok {
				out = append(out, ids...)
			}
		case "field_access":
			fieldID := w.javaResolveFieldAccess(n)
			if fieldID != "" {
				out = append(out, fieldID)
			}
		case "this":
			if w.ownerReceiver != "" {
				fieldIDs := w.javaFindAllFieldForReceiver(w.ownerReceiver)
				out = append(out, fieldIDs...)
			}
		case "method_invocation":
			name := javaCallMethodName(n, w.src)
			if name != "" {
				out = append(out, w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, IsResolved: false}))
			}
		case "object_creation_expression":
			typeName := inferTypeFromJavaNewExpr(n, w.src)
			if typeName != "" {
				out = append(out, w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, TypeName: typeName, IsResolved: false}))
			}
		case "string_literal":
			out = append(out, w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: javaStringLiteralText(n, w.src), Language: basetypes.LanguageJava, IsResolved: false}))
		case "decimal_integer_literal", "decimal_floating_point_literal", "hex_integer_literal", "octal_integer_literal", "binary_integer_literal":
			out = append(out, w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: n.Content(w.src), Language: basetypes.LanguageJava, IsResolved: false}))
		case "true", "false":
			out = append(out, w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: n.Content(w.src), Language: basetypes.LanguageJava, IsResolved: false}))
		case "null_literal":
			out = append(out, w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "null", Language: basetypes.LanguageJava, IsResolved: false}))
		case "parenthesized_expression":
			inner := n.NamedChild(0)
			if inner != nil {
				collect(inner)
			}
		case "binary_expression", "ternary_expression":
			for i := 0; i < int(n.NamedChildCount()); i++ {
				collect(n.NamedChild(i))
			}
		case "cast_expression":
			inner := n.ChildByFieldName("value")
			if inner != nil {
				collect(inner)
			}
		case "instanceof_expression":
			inner := n.ChildByFieldName("left")
			if inner != nil {
				collect(inner)
			}
		}
	}
	collect(expr)
	return out
}

// simpleJavaExprSources returns only direct sources supported by BaseValueFlow.
func (w *javaFlowWalker) simpleJavaExprSources(expr *sitter.Node) []string {
	if expr == nil {
		return nil
	}
	switch expr.Type() {
	case "identifier":
		if ids, ok := w.scope.bindings[expr.Content(w.src)]; ok {
			return append([]string(nil), ids...)
		}
	case "field_access":
		if javaReturnChainMeta(expr.ChildByFieldName("object"), w.src, w.em.Result, w.ownerID) != nil {
			return w.javaExprSources(expr)
		}
	case "string_literal":
		return w.javaExprSources(expr)
	case "decimal_integer_literal", "decimal_floating_point_literal", "hex_integer_literal", "octal_integer_literal", "binary_integer_literal", "true", "false", "null_literal":
		return w.javaExprSources(expr)
	case "parenthesized_expression":
		if inner := expr.NamedChild(0); inner != nil {
			return w.simpleJavaExprSources(inner)
		}
	}
	return nil
}

// flowSources returns sources owned by the active value-flow stage.
func (w *javaFlowWalker) flowSources(expr *sitter.Node) []string {
	if w.mode == javaFlowBase {
		return w.simpleJavaExprSources(expr)
	}
	if w.mode == javaFlowFull && w.facts != nil && w.facts.Collected && len(w.simpleJavaExprSources(expr)) > 0 {
		return nil
	}
	return w.javaExprSources(expr)
}

// isJavaBaseSource reports whether an expression is supported by BaseValueFlow.
func isJavaBaseSource(expr *sitter.Node) bool {
	if expr == nil {
		return false
	}
	switch expr.Type() {
	case "identifier", "string_literal", "decimal_integer_literal", "decimal_floating_point_literal", "hex_integer_literal", "octal_integer_literal", "binary_integer_literal", "true", "false", "null_literal":
		return true
	case "parenthesized_expression":
		return isJavaBaseSource(expr.NamedChild(0))
	default:
		return false
	}
}

// emitJavaAssignment records or emits a direct Java assignment.
func (w *javaFlowWalker) emitJavaAssignment(source, target string, line int) {
	if w.mode == javaFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitJavaValueFlow([]string{source}, target, line)
}

// recordJavaCallResult records a direct call-result binding for BaseValueFlow.
func (w *javaFlowWalker) recordJavaCallResult(expr *sitter.Node, target string, line int) {
	if w.mode != javaFlowBase || w.facts == nil || target == "" || expr == nil {
		return
	}
	call := expr
	if call.Type() != "method_invocation" {
		return
	}
	name := javaCallMethodName(call, w.src)
	if name == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageJava, IsResolved: false}
	calleeNode.ArgCount = javaCallArgCount(call)
	w.facts.AddCall(basetypes.CallFact{
		Caller: w.ownerID, Callee: w.em.ToNodeID(calleeNode), CalleeNode: calleeNode,
		CallLine: line, CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), BaseComplete: true,
		ResultFacts: []basetypes.CallResultFact{{Target: target, Position: 0}},
	})
}

func javaCallMethodName(call *sitter.Node, src []byte) string {
	nameNode := call.ChildByFieldName("name")
	if nameNode != nil {
		return nameNode.Content(src)
	}
	return ""
}

func javaCallArgCount(call *sitter.Node) *basetypes.ArityRange {
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return nil
	}
	c := int(args.NamedChildCount())
	return basetypes.ArityPtr(basetypes.ExactArity(c))
}

func (w *javaFlowWalker) javaResolveFieldAccess(fa *sitter.Node) string {
	objNode := fa.ChildByFieldName("object")
	fieldNode := fa.ChildByFieldName("field")
	if objNode == nil || fieldNode == nil {
		return ""
	}
	fieldName := fieldNode.Content(w.src)
	if fieldName == "" {
		return ""
	}
	recvType := ""
	objText := objNode.Content(w.src)
	if objNode.Type() == "field_access" || objNode.Type() == "method_invocation" {
		recvType = javaChainedReceiverType(objNode, w.src, w.fieldIndex, func(base string) string {
			if base == "this" {
				return w.ownerReceiver
			}
			if t, ok := w.scope.types[base]; ok {
				return t
			}
			if ids := w.scope.bindings[base]; len(ids) > 0 {
				return javaResolveTypeFromResult(w.em.Result, ids[0])
			}
			return ""
		})
	} else if constructed := javaConstructedReceiverType(objNode, w.src); constructed != "" {
		recvType = constructed
	} else if objText == "this" && w.ownerReceiver != "" {
		if directID, found := javaDirectClassFieldID(fa, fieldName, w.src, w.em.Result); found {
			return directID
		}
		if inheritedID, found := javaInheritedClassFieldID(fa, fieldName, w.src, w.em.Result); found {
			return inheritedID
		}
		recvType = w.ownerReceiver
	} else if ids, ok := w.scope.bindings[objText]; ok && len(ids) > 0 {
		if t, ok := w.scope.types[objText]; ok {
			recvType = t
		} else {
			recvType = javaResolveTypeFromResult(w.em.Result, ids[0])
		}
	} else {
		recvType = objText
	}
	if recvType == "" {
		if javaReturnChainMeta(objNode, w.src, w.em.Result, w.ownerID) != nil {
			return w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindField, Name: fieldName, Language: basetypes.LanguageJava, IsResolved: false})
		}
		return ""
	}
	key := recvType + "::" + fieldName
	if fi, ok := w.fieldIndex[key]; ok {
		return fi.id
	}
	if objText == "this" {
		if parent := javaEnclosingSuperclass(fa, w.src); parent != "" {
			return w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindField, Name: fieldName, TypeName: parent, Language: basetypes.LanguageJava, IsResolved: false})
		}
	}
	if javaReturnChainMeta(objNode, w.src, w.em.Result, w.ownerID) != nil {
		return w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindField, Name: fieldName, Language: basetypes.LanguageJava, IsResolved: false})
	}
	return ""
}

func (w *javaFlowWalker) javaFindAllFieldForReceiver(recvType string) []string {
	var out []string
	for key, fi := range w.fieldIndex {
		if len(key) > len(recvType)+2 && key[:len(recvType)] == recvType && key[len(recvType):len(recvType)+2] == "::" {
			out = append(out, fi.id)
		}
	}
	return out
}

func javaResolveTypeFromResult(result *basetypes.ExtractionResult, nodeID string) string {
	for _, n := range result.Nodes {
		if n.ID == nodeID {
			if t, ok := n.Meta[basetypes.MetaType].(string); ok && t != "" {
				return normalizeJavaTypeName(t)
			}
			return ""
		}
	}
	return ""
}

func (w *javaFlowWalker) javaEnsureLocalNode(name string, line, col int, typeName string) string {
	idStr := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: w.filePath, IsResolved: true})
	if _, ok := w.emittedLocals[idStr]; ok {
		return idStr
	}
	w.emittedLocals[idStr] = struct{}{}
	return javaEmitLocalNode(w.em, javaLocalBindingSpec{ownerID: w.ownerID, name: name, line: line, col: col, typeName: typeName})
}

type javaLocalBindingSpec struct {
	ownerID  string
	name     string
	line     int
	col      int
	typeName string
}

// javaEmitLocalNode materializes one lexical local for flow and capture edges.
func javaEmitLocalNode(em *tsemitter.NodeEmitter, spec javaLocalBindingSpec) string {
	idStr := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: spec.name, StartLine: spec.line, StartCol: spec.col, FilePath: em.FilePath, IsResolved: true})
	meta := map[string]any{}
	if spec.typeName != "" {
		meta[basetypes.MetaType] = spec.typeName //todo hardcoded type string
	}
	em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: idStr, Kind: basetypes.KindLocal, Name: spec.name, FilePath: em.FilePath,
		StartLine: spec.line, StartCol: spec.col, EndLine: spec.line, EndCol: spec.col + len(spec.name), Language: basetypes.LanguageJava, Meta: meta,
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: idStr, To: basetypes.ToNodeFromID(spec.ownerID), Kind: basetypes.EdgeMemberOf, Line: spec.line}))
	return idStr
}

func (w *javaFlowWalker) emitJavaValueFlow(fromNodes []string, toNodeID string, line int) {
	for _, from := range fromNodes {
		if from == "" {
			continue
		}
		toNode := basetypes.ToNode{ID: toNodeID, IsResolved: true}
		edge := w.em.Edge(tsemitter.EdgeSpec{From: from, To: toNode, Kind: basetypes.EdgeValueFlow, Line: line})
		w.em.Result.AddEdge(edge)
	}
}

func (w *javaFlowWalker) emitJavaArgOf(argSources []string, fact basetypes.CallFact, argIndex int, sourceMeta map[string]any) {
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fact.CalleeNode.Name, Language: basetypes.LanguageJava, IsResolved: false}
	calleeNode.ArgCount = nil
	for _, src := range argSources {
		if src == "" {
			continue
		}
		meta := map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(argIndex), basetypes.MetaCallerCallable: w.ownerID}
		for key, value := range sourceMeta {
			meta[key] = value
		}
		applyJavaSemanticMeta(meta, fact.Semantic)
		edge := w.em.Edge(tsemitter.EdgeSpec{From: src, To: calleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

		w.em.Result.AddEdge(edge)
	}
}

func (w *javaFlowWalker) emitJavaReturnsTo(fromNodes []string, line int) {
	ownerNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	for _, from := range fromNodes {
		if from == "" {
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: from, To: ownerNode, Kind: basetypes.EdgeReturnsTo, Line: line, Meta: map[string]any{basetypes.MetaCallerCallable: w.ownerID}}))
	}
}
