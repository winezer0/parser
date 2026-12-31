package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *cppFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		selected := w.declarations.lookup(node, node.Content(w.src), "")
		if selected.State != basetypes.LexicalBound {
			return w.cppOpaqueContentReads(node)
		}
		if selected.Binding.Kind == basetypes.LexicalFunction && !selected.Dynamic {
			return endpoints.CallableValueAt(w.em.Result, w.filePath, selected.Binding.Declaration)
		}
		return append(append([]string(nil), w.scope.bindings[selected.Binding.Declaration]...), w.cppOpaqueContentReads(node)...)
	case "field_expression":
		if access, ok := w.memberLocation(node); ok {
			return append([]string{w.locationValues().Read(access)}, w.cppOpaqueContentReads(cppFieldExpressionReceiverNode(node))...)
		}
		field, _ := w.resolveFieldAccess(node)
		if field.id != "" {
			return []string{field.id}
		}
	case operationSyntaxSubscriptExpression:
		if access, ok := w.memberLocation(node); ok {
			return append([]string{w.locationValues().Read(access)}, w.cppOpaqueContentReads(node.ChildByFieldName(sourceAccessArgument))...)
		}
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "call_expression":
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			callee := w.cppFlowCallTarget(node)
			if callee.Name != "" || callee.Method != "" || callee.ID != "" {
				return []string{w.em.ToNodeID(callee)}
			}
		}
	case "binary_expression":
		var sources []string
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		sources = append(sources, w.exprSources(left)...)
		sources = append(sources, w.exprSources(right)...)
		return dedupeStrings(sources)
	case "conditional_expression":
		var sources []string
		consequence := node.ChildByFieldName("consequence")
		alternative := node.ChildByFieldName("alternative")
		sources = append(sources, w.exprSources(consequence)...)
		sources = append(sources, w.exprSources(alternative)...)
		return dedupeStrings(sources)
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeStrings(sources)
}

// simpleExprSources returns only direct sources supported by BaseValueFlow.
func (w *cppFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "field_expression", "number_literal", "string_literal", "char_literal", "true", "false", "null":
		return w.exprSources(node)
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	}
	return nil
}

// flowSources returns sources owned by the active value-flow stage.
func (w *cppFlowWalker) flowSources(node *sitter.Node) []string {
	if node != nil && node.Type() == cppLocationLambda {
		return nil
	}
	if w.mode == cppFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == cppFlowFull && w.facts != nil && w.facts.Collected && len(w.simpleExprSources(node)) > 0 {
		return w.cppOpaqueContentReads(node)
	}
	return w.exprSources(node)
}

func (w *cppFlowWalker) resolveFieldAccess(node *sitter.Node) (cppFieldInfo, string) {
	if node == nil {
		return cppFieldInfo{}, ""
	}
	var receiverNode *sitter.Node
	var fieldName string
	switch node.Type() {
	case "field_expression":
		receiverNode = cppFieldExpressionReceiverNode(node)
		fieldName = cppFieldExpressionFieldName(node, w.src)
	}
	if receiverNode == nil || fieldName == "" {
		return cppFieldInfo{}, ""
	}
	receiverType := w.resolveExprType(receiverNode)
	if receiverType == "" {
		return cppFieldInfo{}, ""
	}
	field := w.fieldIndex[receiverType+"::"+fieldName]
	return field, receiverType
}

// resolveExprType uses the same declaration adapter as structural facts.
func (w *cppFlowWalker) resolveExprType(node *sitter.Node) string {
	if w.declarations == nil {
		return ""
	}
	return w.declarations.valueType(node, 0)
}

// ensureParamNode reuses the declared parameter when its signature has already been emitted.
func (w *cppFlowWalker) ensureParamNode(name string, line, col, position int) string {
	node := w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindParam, Name: name,
		FilePath: w.filePath, StartLine: line, StartCol: col,
		EndLine: line, EndCol: col + len(name), Language: basetypes.LanguageCpp,
		Meta: map[string]any{basetypes.MetaPosition: position},
	})
	if w.em.Result.NodeByID(node.ID) != nil {
		return node.ID
	}
	w.em.Result.AddNode(node)

	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode, Kind: basetypes.EdgeParamOf, Line: line})
	w.em.Result.AddEdge(edge)
	return node.ID
}

func (w *cppFlowWalker) ensureLocalNode(name string, line, col int) string {
	id := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: w.filePath, IsResolved: false})
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, StartCol: col,
		EndLine: line, EndCol: col + len(name), Language: basetypes.LanguageCpp,
	}))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})
	w.em.Result.AddEdge(edge)
	return id
}

func (w *cppFlowWalker) emitValueFlow(fromID, toID string, line, col int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeValueFlow, Line: line, SourceCol: col})
	w.em.Result.AddEdge(edge)
}

// emitCppAssignment records or emits a direct C++ assignment.
func (w *cppFlowWalker) emitCppAssignment(source, target string, node *sitter.Node) {
	if node == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == cppFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line, SourceCol: col})
		}
		return
	}
	w.emitValueFlow(source, target, line, col)
}

// recordCppCallResult records a direct C++ call-result binding.
func (w *cppFlowWalker) recordCppCallResult(node *sitter.Node, target string, line int) {
	if node == nil {
		return
	}
	call := cppUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return
	}
	callee := w.cppFlowCallTarget(call)
	if callee.Name == "" && callee.Method == "" && callee.ID == "" {
		return
	}
	calleeID := w.em.ToNodeID(callee)
	line = basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	meta := w.callMetadata(call)
	meta[basetypes.MetaCallReceiverValues] = w.exprSources(fn.ChildByFieldName(sourceAccessArgument))
	meta[basetypes.MetaCalleeTarget] = calleeID
	meta[basetypes.MetaReturnsToCall] = true
	if w.mode == cppFlowBase {
		if w.facts != nil {
			w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: callee, CallLine: line, CallCol: col, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: meta}}})
		}
		return
	}
	w.cppAttachReceiverContent(calleeID, target, line, col, meta[basetypes.MetaCallReceiverValues])
	if w.facts != nil && w.facts.Collected {
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: calleeID, To: w.em.Result.EndpointIdentity(target), Kind: basetypes.EdgeReturnsTo, Line: line, SourceCol: col, Meta: meta}))
}

// cppAttachReceiverContent supplements the base result with full-flow receiver state.
func (w *cppFlowWalker) cppAttachReceiverContent(callee, target string, line, col int, receiver any) {
	values, ok := receiver.([]string)
	if !ok || len(values) == 0 {
		return
	}
	targetNode := w.em.Result.EndpointIdentity(target)
	if targetNode.Language == "" {
		targetNode.Language = w.em.Language
	}
	target = w.em.ToNodeID(targetNode)
	site := basetypes.CallFact{Caller: w.ownerID, Callee: callee, CallLine: line, CallCol: col}
	endpoints.RefineCallReceiverValues(w.em.Result, site, values)
	endpoints.RefineCallResultReceiverValues(w.em.Result, site, target, values)
}

func cppUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "call_expression" {
		return node
	}
	if node.Type() == "parenthesized_expression" && node.NamedChildCount() > 0 {
		return cppUnderlyingCallExpression(node.NamedChild(0))
	}
	return nil
}

// cppFlowCallTarget reuses the structural call target at the same source occurrence.
func (w *cppFlowWalker) cppFlowCallTarget(call *sitter.Node) basetypes.ToNode {
	if call == nil {
		return basetypes.ToNode{}
	}
	key := cppCallSiteKey{
		owner: w.ownerID,
		line:  int(call.StartPoint().Row) + 1,
		col:   basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column),
	}
	if target := w.callTargets[key]; target != "" {
		return w.em.Result.EndpointIdentity(target)
	}
	return basetypes.ToNode{}
}

// callMetadata preserves the structural call's exact lexical and owner evidence.
func (w *cppFlowWalker) callMetadata(call *sitter.Node) map[string]any {
	meta := map[string]any{basetypes.MetaCallerCallable: w.ownerID}
	if call == nil || w.em == nil {
		return meta
	}
	line := basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	for _, edge := range w.em.Result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.From != w.ownerID || edge.Line != line || edge.SourceCol != column {
			continue
		}
		for key, value := range edge.Meta {
			meta[key] = value
		}
		meta[basetypes.MetaCalleeTarget] = edge.To
		break
	}
	return meta
}

// cppCallTarget builds only structured callable targets supported by syntax evidence.
func cppCallTarget(node *sitter.Node, src []byte) basetypes.ToNode {
	if node == nil {
		return basetypes.ToNode{}
	}
	kind := basetypes.KindFunction
	name := ""
	switch node.Type() {
	case "identifier":
		name = node.Content(src)
	case "qualified_identifier":
		name, kind = cppQualifiedCallName(node, src), basetypes.KindMethod
	case "field_expression":
		name, kind = cppFieldExpressionFieldName(node, src), basetypes.KindMethod
	}
	if name == "" {
		return basetypes.ToNode{}
	}
	if kind == basetypes.KindMethod {
		return basetypes.ToNode{NodeKind: kind, Method: name, TypeName: "*", Language: basetypes.LanguageCpp}
	}
	return basetypes.ToNode{NodeKind: kind, Name: name, Language: basetypes.LanguageCpp}
}

func dedupeStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
