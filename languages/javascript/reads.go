package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type jsPropertyEmitter struct {
	em            *tsemitter.NodeEmitter
	index         *jsTypeIndex
	fields        jsFieldInfoIndex
	ownerReceiver string
	dynamicThis   bool
}

const jsDynamicThisReceiver = "<dynamic this>"

type jsPropertyOccurrence struct {
	node          *sitter.Node
	ownerID, name string
	kind          basetypes.EdgeKind
	dynamic       bool
}

// jsPropertyName returns a static property name without treating a dynamic key as a field.
func jsPropertyName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "member_expression":
		if property := node.ChildByFieldName("property"); property != nil {
			return property.Content(src)
		}
	case "subscript_expression":
		return jsStringLiteralFieldName(node.ChildByFieldName("index"), src)
	}
	return ""
}

// jsPropertyKey preserves dynamic subscript text without claiming a concrete field.
func jsPropertyKey(node *sitter.Node, src []byte) (string, bool) {
	if name := jsPropertyName(node, src); name != "" {
		return name, false
	}
	if node != nil && node.Type() == "subscript_expression" {
		if key := node.ChildByFieldName("index"); key != nil {
			return "[" + key.Content(src) + "]", true
		}
	}
	return "", false
}

// jsPropertyAccessKinds classifies a property occurrence as a read, write, or both.
func jsPropertyAccessKinds(node *sitter.Node) []basetypes.EdgeKind {
	if !jsIsMemberLikeAccess(node) {
		return nil
	}
	parent := node.Parent()
	if parent == nil {
		return []basetypes.EdgeKind{basetypes.EdgeReads}
	}
	if parent.Type() == "call_expression" {
		if target := parent.ChildByFieldName("function"); target != nil && target.Equal(node) {
			return nil
		}
	}
	if parent.Type() == "assignment_expression" || parent.Type() == "augmented_assignment_expression" {
		if left := parent.ChildByFieldName("left"); left != nil && left.Equal(node) {
			if parent.Type() == "augmented_assignment_expression" {
				return []basetypes.EdgeKind{basetypes.EdgeReads, basetypes.EdgeWrites}
			}
			return []basetypes.EdgeKind{basetypes.EdgeWrites}
		}
	}
	if parent.Type() == "update_expression" {
		if arg := parent.ChildByFieldName("argument"); arg != nil && arg.Equal(node) {
			return []basetypes.EdgeKind{basetypes.EdgeReads, basetypes.EdgeWrites}
		}
	}
	return []basetypes.EdgeKind{basetypes.EdgeReads}
}

// jsCallableBodyOwner locates the innermost parameter/body evaluation owner using AST byte ranges.
func jsCallableBodyOwner(bodies *functions.FunctionBodyIndex, use *sitter.Node) (string, *sitter.Node) {
	if bodies == nil || use == nil {
		return "", nil
	}
	position := use.StartByte()
	var ownerID string
	var declaration, closest *sitter.Node
	for _, candidateID := range bodies.Order {
		entry := bodies.ByID[candidateID]
		body := entry.Body
		start := body
		if entry.Declaration != nil {
			if params := entry.Declaration.ChildByFieldName("parameters"); params != nil {
				start = params
			}
		}
		if body == nil || start == nil || position < start.StartByte() || position >= body.EndByte() {
			continue
		}
		if closest == nil || body.EndByte()-body.StartByte() < closest.EndByte()-closest.StartByte() {
			ownerID, declaration, closest = candidateID, entry.Declaration, body
		}
	}
	for parent := use.Parent(); parent != nil; parent = parent.Parent() {
		if jsts.CallableOwnsEvaluation(parent, use) {
			if declaration == nil || !parent.Equal(declaration) {
				return "", nil
			}
			break
		}
	}
	return ownerID, declaration
}

// jsBuildFunctionBodies adds only function expressions with exact emitted identities.
func jsBuildFunctionBodies(em *tsemitter.NodeEmitter) *functions.FunctionBodyIndex {
	index := functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(em.Result), "function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "generator_function")
	walkJSNodes(em.Root, func(node *sitter.Node) bool {
		if node.Type() != "function_expression" {
			return true
		}
		id := jsEmittedFunctionExpressionID(em.Result, node)
		if id != "" {
			if body := node.ChildByFieldName("body"); body != nil {
				index.ByID[id] = functions.FunctionBody{Declaration: node, Body: body, StartLine: int(node.StartPoint().Row) + 1}
				index.Order = append(index.Order, id)
			}
		}
		return true
	})
	return index
}

// jsEmittedFunctionExpressionID matches syntax to a function node by full source span.
func jsEmittedFunctionExpressionID(result *basetypes.ExtractionResult, expression *sitter.Node) string {
	if result == nil || expression == nil {
		return ""
	}
	span := expression
	if parent := expression.Parent(); parent != nil && parent.Type() == "pair" {
		if value := parent.ChildByFieldName("value"); value != nil && value.Equal(expression) {
			span = parent
		}
	}
	return jsEmittedFunctionAtSpan(result, span)
}

// jsEmittedArrowID matches only syntax spans that the JavaScript query emits as functions.
func jsEmittedArrowID(result *basetypes.ExtractionResult, arrow *sitter.Node) string {
	if arrow == nil {
		return ""
	}
	if id := jsEmittedFunctionAtSpan(result, arrow); id != "" {
		return id
	}
	parent := arrow.Parent()
	if parent == nil {
		return ""
	}
	if parent.Type() == "pair" || parent.Type() == "field_definition" {
		return jsEmittedFunctionAtSpan(result, parent)
	}
	if parent.Type() == "variable_declarator" {
		if declaration := parent.Parent(); declaration != nil && declaration.Type() == "lexical_declaration" {
			return jsEmittedFunctionAtSpan(result, declaration)
		}
	}
	return ""
}

// jsEmittedFunctionAtSpan finds a function whose complete range matches syntax.
func jsEmittedFunctionAtSpan(result *basetypes.ExtractionResult, span *sitter.Node) string {
	if result == nil || span == nil {
		return ""
	}
	start, end := span.StartPoint(), span.EndPoint()
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindFunction {
			continue
		}
		if node.StartLine == int(start.Row)+1 && node.EndLine == int(end.Row)+1 &&
			node.StartCol == basetypes.SourceColumnFromTreeSitterColumn(start.Column) &&
			node.EndCol == basetypes.SourceColumnFromTreeSitterColumn(end.Column) {
			return node.ID
		}
	}
	return ""
}

// jsEmitPropertyAccesses emits structural property facts once per AST occurrence.
func (h *JSHandler) jsEmitPropertyAccesses(em *tsemitter.NodeEmitter, bodies *functions.FunctionBodyIndex, index *jsTypeIndex) {
	if em == nil || em.Root == nil || index == nil {
		return
	}
	emitter := jsPropertyEmitter{em: em, index: index, fields: buildJSFieldInfoIndex(em.Result)}
	walkJSNodes(em.Root, func(node *sitter.Node) bool {
		if node.Type() == "arrow_function" {
			return false
		}
		if !jsIsMemberLikeAccess(node) {
			return true
		}
		ownerID, declaration := jsCallableBodyOwner(bodies, node)
		if ownerID == "" || declaration == nil {
			return true
		}
		owned := emitter
		owned.dynamicThis = declaration.Type() == "function_expression"
		owned.emitNode(ownerID, node)
		return true
	})
}

// emitNode classifies one access and emits its structural read or write facts.
func (p jsPropertyEmitter) emitNode(ownerID string, node *sitter.Node) {
	if p.index == nil || !jsIsMemberLikeAccess(node) {
		return
	}
	name, dynamic := jsPropertyKey(node, p.index.src)
	if name == "" {
		return
	}
	for _, kind := range jsPropertyAccessKinds(node) {
		p.emit(jsPropertyOccurrence{node: node, ownerID: ownerID, name: name, kind: kind, dynamic: dynamic})
	}
}

// emit emits a canonical field target when AST type evidence is sufficient.
func (p jsPropertyEmitter) emit(access jsPropertyOccurrence) {
	object := access.node.ChildByFieldName("object")
	ownerReceiver := p.ownerReceiver
	if ownerReceiver == "" {
		ownerReceiver = findJSOwnerReceiver(p.em.Result, access.ownerID)
	}
	receiver := p.index.exprType(object, ownerReceiver, p.fields)
	to := basetypes.ToNode{NodeKind: basetypes.KindField, Name: access.name, IsResolved: false}
	meta := map[string]any(nil)
	if receiver != "" {
		to.TypeName = receiver
		meta = map[string]any{basetypes.MetaReceiverType: receiver}
		if field := p.fields[receiver+"::"+access.name]; !access.dynamic && field.id != "" {
			to = p.em.Result.EndpointIdentity(field.id)
			if field.isStatic {
				meta[basetypes.MetaIsStaticAccess] = true
			}
		}
	} else if object != nil {
		to.TypeName = object.Content(p.index.src)
		if p.dynamicThis && object.Type() == "this" {
			to.TypeName = jsDynamicThisReceiver
		}
	}
	if access.dynamic {
		if meta == nil {
			meta = make(map[string]any)
		}
		meta[basetypes.MetaDynKey] = access.node.ChildByFieldName("index").Content(p.index.src)
		meta[basetypes.MetaDynamicKeyKind] = string(basetypes.DynamicKeyUnknown)
	}
	p.em.Result.AddEdge(p.em.Edge(tsemitter.EdgeSpec{
		From: access.ownerID, To: to, Kind: access.kind, SourceFile: p.em.FilePath,
		SourceNode: access.node, Line: int(access.node.StartPoint().Row) + 1, Meta: meta,
	}))
}
