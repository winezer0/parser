package typescript

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *tsFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier":
		name := strings.TrimSpace(node.Content(w.src))
		return append([]string(nil), w.scope.bindings[name]...)
	case "member_expression", "subscript_expression":
		if sources, ok := w.locationFlow().Read(node, w.controlDepth > 0); ok {
			return sources
		}
		field, _ := w.resolveFieldAccess(node)
		if field.id != "" {
			return []string{field.id}
		}
	case "parenthesized_expression", "await_expression", "non_null_expression", "yield_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "as_expression", "satisfies_expression", "type_assertion":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "type", "type_arguments":
				continue
			default:
				return w.exprSources(child)
			}
		}
	case "instantiation_expression":
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			return w.exprSources(functionNode)
		}
	case "spread_element", "template_substitution":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "sequence_expression":
		if count := node.NamedChildCount(); count > 0 {
			return w.exprSources(node.NamedChild(int(count) - 1))
		}
	case "pair":
		value := node.ChildByFieldName("value")
		if value != nil {
			return w.exprSources(value)
		}
	case "array", "object", "template_string":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "unary_expression":
		if !tsUnaryOperatorAllowsValueFlow(node, w.src) {
			return nil
		}
		argument := node.ChildByFieldName("argument")
		if argument != nil {
			return w.exprSources(argument)
		}
	case "binary_expression":
		if !tsBinaryOperatorAllowsValueFlow(node, w.src) {
			return nil
		}
		var sources []string
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		sources = append(sources, w.exprSources(left)...)
		sources = append(sources, w.exprSources(right)...)
		return dedupeStrings(sources)
	case "ternary_expression":
		var sources []string
		consequence := node.ChildByFieldName("consequence")
		alternative := node.ChildByFieldName("alternative")
		sources = append(sources, w.exprSources(consequence)...)
		sources = append(sources, w.exprSources(alternative)...)
		return dedupeStrings(sources)
	case "call_expression":
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			callee := tsCallTarget(functionNode, w.src)
			if callee.Name != "" {
				return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false})}
			}
		}
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeStrings(sources)
}

// flowSources selects the expression sources permitted by the active flow mode.
func (w *tsFlowWalker) flowSources(node *sitter.Node) []string {
	if node != nil && (node.Type() == operationSyntaxArrowFunction || node.Type() == operationSyntaxFunctionExpression) {
		return endpoints.CallableValueAt(w.em.Result, w.em.FilePath, basetypes.LexicalPosition{
			Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)})
	}
	if w.mode == tsFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == tsFlowFull && w.facts != nil && w.facts.Collected && w.isSimpleFlowRoot(node) {
		return nil
	}
	return w.exprSources(node)
}

// simpleExprSources returns bounded TypeScript sources for BaseValueFlow.
func (w *tsFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression":
		return w.exprSources(node)
	case "parenthesized_expression", "await_expression", "non_null_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	}
	return nil
}

// isSimpleFlowRoot reports roots whose direct propagation is owned by BaseValueFlow.
func (w *tsFlowWalker) isSimpleFlowRoot(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression":
		return true
	case "parenthesized_expression", "await_expression", "non_null_expression":
		if node.NamedChildCount() == 0 {
			return false
		}
		return w.isSimpleFlowRoot(node.NamedChild(0))
	default:
		return false
	}
}

func (w *tsFlowWalker) resolveFieldAccess(node *sitter.Node) (tsFieldInfo, string) {
	if node != nil {
		if object := node.ChildByFieldName("object"); object != nil && (object.Type() == "identifier" || object.Type() == "member_expression") && tsReceiverMayBeReassigned(node, object.Content(w.src), w.src) {
			return tsFieldInfo{}, ""
		}
	}
	receiverType, name := w.resolveFieldReference(node)
	if receiverType == "" || name == "" {
		return tsFieldInfo{}, ""
	}
	if object := node.ChildByFieldName("object"); object != nil && object.Type() == "this" && w.ownerTypeID != "" {
		if field := w.fieldIndex["@"+w.ownerTypeID+"::"+name]; field.id != "" {
			return field, receiverType
		}
	}
	if object := node.ChildByFieldName("object"); object != nil && object.Type() == "identifier" {
		if owner := tsVisibleClassID(node, receiverType, w.src, w.em.Result); owner != "" {
			if field := w.fieldIndex["@"+owner+"::"+name]; field.id != "" {
				return field, receiverType
			}
		}
	}
	field := w.fieldIndex[receiverType+"::"+name]
	return field, receiverType
}

// tsVisibleClassID resolves a local class declaration in the nearest lexical block.
func tsVisibleClassID(access *sitter.Node, name string, src []byte, result *basetypes.ExtractionResult) string {
	for scope := access.Parent(); scope != nil; scope = scope.Parent() {
		if scope.Type() != "statement_block" && scope.Type() != "program" && scope.Type() != "switch_body" {
			continue
		}
		var declaration *sitter.Node
		for i := 0; i < int(scope.NamedChildCount()); i++ {
			child := scope.NamedChild(i)
			if child == nil || child.Type() != "class_declaration" {
				continue
			}
			className := child.ChildByFieldName("name")
			if className == nil || className.Content(src) != name {
				continue
			}
			if declaration != nil || child.StartByte() > access.StartByte() {
				return ""
			}
			declaration = child
		}
		if declaration == nil {
			continue
		}
		line := int(declaration.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(declaration.StartPoint().Column)
		for _, node := range result.Nodes {
			if node != nil && node.Kind == basetypes.KindType && node.Name == name && node.StartLine == line && node.StartCol == col {
				return node.ID
			}
		}
		return ""
	}
	return ""
}

// fieldAccessTarget keeps computed keys unresolved while preserving their access facts.
func (w *tsFlowWalker) fieldAccessTarget(node *sitter.Node) (basetypes.ToNode, map[string]any, bool) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id != "" && receiverType != "" {
		meta := map[string]any{basetypes.MetaReceiverType: receiverType}
		if field.isStatic {
			meta[basetypes.MetaIsStaticAccess] = true
		}
		return basetypes.ToNode{ID: field.id, IsResolved: true}, meta, true
	}
	if node != nil && node.Type() == "member_expression" && receiverType != "" {
		property := node.ChildByFieldName("property")
		if property == nil || property.Content(w.src) == "" {
			return basetypes.ToNode{}, nil, false
		}
		meta := map[string]any{basetypes.MetaReceiverType: receiverType, basetypes.MetaReceiverEvidence: basetypes.ReceiverEvidenceTyped}
		object := node.ChildByFieldName("object")
		if receiverType == "any" || receiverType == "unknown" || object != nil && object.Type() == "identifier" && w.scope.types[object.Content(w.src)] == "" {
			delete(meta, basetypes.MetaReceiverType)
			meta[basetypes.MetaReceiverEvidence] = basetypes.ReceiverEvidenceNone
		}
		return basetypes.ToNode{
			NodeKind: basetypes.KindField, Name: property.Content(w.src), TypeName: receiverType,
			Language: basetypes.LanguageTypeScript, IsResolved: false,
		}, meta, true
	}
	if node == nil || node.Type() != "subscript_expression" {
		return basetypes.ToNode{}, nil, false
	}
	index := node.ChildByFieldName("index")
	if index == nil || tsStringLiteralFieldName(index, w.src) != "" {
		return basetypes.ToNode{}, nil, false
	}
	key := strings.TrimSpace(index.Content(w.src))
	if key == "" {
		return basetypes.ToNode{}, nil, false
	}
	receiverType = w.resolveExprType(node.ChildByFieldName("object"))
	target := basetypes.ToNode{
		NodeKind: basetypes.KindField, Name: "[" + key + "]", TypeName: receiverType,
		Language: basetypes.LanguageTypeScript, IsResolved: false,
	}
	meta := map[string]any{
		basetypes.MetaDynKey: key, basetypes.MetaDynamicKeyKind: string(basetypes.DynamicKeyUnknown),
	}
	if receiverType != "" {
		meta[basetypes.MetaReceiverType] = receiverType
	}
	return target, meta, true
}

func (w *tsFlowWalker) resolveFieldReference(node *sitter.Node) (string, string) {
	if node == nil {
		return "", ""
	}
	switch node.Type() {
	case "member_expression":
		objectNode := node.ChildByFieldName("object")
		propertyNode := node.ChildByFieldName("property")
		if objectNode == nil || propertyNode == nil {
			return "", ""
		}
		receiverType := w.resolveExprType(objectNode)
		if receiverType == "" {
			return "", ""
		}
		name := strings.TrimSpace(propertyNode.Content(w.src))
		if name == "" {
			return "", ""
		}
		return receiverType, name
	case "subscript_expression":
		objectNode := node.ChildByFieldName("object")
		indexNode := node.ChildByFieldName("index")
		if objectNode == nil || indexNode == nil {
			return "", ""
		}
		receiverType := w.resolveExprType(objectNode)
		if receiverType == "" {
			return "", ""
		}
		name := tsStringLiteralFieldName(indexNode, w.src)
		if name == "" {
			return "", ""
		}
		return receiverType, name
	default:
		return "", ""
	}
}

func (w *tsFlowWalker) resolveExprType(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "this":
		return w.ownerReceiver
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		if name == "" {
			return ""
		}
		if typeName := w.scope.types[name]; typeName != "" {
			return typeName
		}
		return name
	case "member_expression", "subscript_expression":
		field, _ := w.resolveFieldAccess(node)
		return field.fieldType
	case "new_expression":
		constructor := node.ChildByFieldName("constructor")
		if constructor == nil {
			return ""
		}
		return normalizeTypeName(strings.TrimSpace(constructor.Content(w.src)))
	default:
		return ""
	}
}

// ensureParamNode retains the declared argument slot on flow-created parameters.
func (w *tsFlowWalker) ensureParamNode(paramID, name string, line, col, position int) {
	for _, node := range w.em.Result.Nodes {
		// Destructured bindings may use a flow slot that differs from the formal slot.
		if node.ID == paramID || (node.Kind == basetypes.KindParam && node.Name == name && node.FilePath == w.filePath && node.StartLine == line && node.StartCol == col) {
			return
		}
	}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: paramID, Kind: basetypes.KindParam, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name),
		Language: basetypes.LanguageTypeScript, Meta: map[string]any{basetypes.MetaPosition: position},
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: paramID, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeParamOf, Line: line}))
}

// TODO improve column value passing in ensureLocalNode
func (w *tsFlowWalker) ensureLocalNode(name string, line, col int) string {
	id := tsLocalNodeID(name, line, col, w.filePath, w.em)
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindLocal, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name),
		Language: basetypes.LanguageTypeScript,
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeMemberOf, Line: line}))
	return id
}

func (w *tsFlowWalker) emitValueFlow(fromID, toID string, line, col int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeValueFlow, Line: line, SourceCol: col})
	w.em.Result.AddEdge(edge)
}

func (w *tsFlowWalker) emitReturnsToExpr(node *sitter.Node, localID string, line int) {
	for _, call := range tsReturnCallExpressions(node, w.src) {
		w.emitReturnsTo(call, localID, line)
	}
}

// emitReturnsTo delegates selected call results to the shared fact materializer.
func (w *tsFlowWalker) emitReturnsTo(call *sitter.Node, localID string, line int) {
	w.recordTSCallResult(call, localID, line)
}
