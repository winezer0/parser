package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type jsClosureEmission struct {
	functionIDs  map[string]string
	syntaxOwners map[uint32]string
	dynamicThis  map[string]bool
	entries      map[string]jsClosureEntry
	order        []string
	properties   jsPropertyEmitter
}

type jsClosureEntry struct {
	ownerID    string
	expression *sitter.Node
}

// walkJSNodes traverses AST nodes, and does not enter child nodes when fn returns false
func walkJSNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkJSNodes(node.NamedChild(i), fn)
	}
}

// emitJSClosureNodes traverses the arrow_function closure in the function body and emits KindClosure + EdgeMemberOf
func (h *JSHandler) emitJSClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, state *jsClosureEmission) {
	if body == nil {
		return
	}
	walkJSNodes(body, func(n *sitter.Node) bool {
		if jsTypeCallable(n) && n.Type() != "arrow_function" {
			return false
		}
		if n.Type() != "arrow_function" {
			return true
		}
		h.recordJSArrowClosure(ownerID, n, src, em, state)
		return false
	})
}

// recordJSArrowClosure binds one arrow syntax node to its canonical closure owner.
func (h *JSHandler) recordJSArrowClosure(ownerID string, arrow *sitter.Node, src []byte, em *tsemitter.NodeEmitter, state *jsClosureEmission) string {
	if existing := state.syntaxOwners[arrow.StartByte()]; existing != "" {
		return existing
	}
	closureID := h.emitJSClosureNode(ownerID, arrow, src, em)
	state.syntaxOwners[arrow.StartByte()] = closureID
	state.dynamicThis[closureID] = state.dynamicThis[ownerID]
	state.addEntry(closureID, ownerID, arrow)
	if functionID := jsEmittedArrowID(em.Result, arrow); functionID != "" {
		state.functionIDs[functionID] = closureID
		for _, node := range em.Result.Nodes {
			if node != nil && node.ID == functionID {
				if node.Meta == nil {
					node.Meta = make(map[string]any)
				}
				node.Meta[basetypes.MetaCanonicalCallableID] = closureID
				break
			}
		}
	}
	return closureID
}

// addEntry records one closure for deferred capture and property emission.
func (state *jsClosureEmission) addEntry(closureID, ownerID string, expression *sitter.Node) {
	if _, exists := state.entries[closureID]; exists {
		return
	}
	state.entries[closureID] = jsClosureEntry{ownerID: ownerID, expression: expression}
	state.order = append(state.order, closureID)
}

// emitJSClosureNode creates one closure and its structural ownership edge.
func (h *JSHandler) emitJSClosureNode(ownerID string, expression *sitter.Node, src []byte, em *tsemitter.NodeEmitter) string {
	startLine := int(expression.StartPoint().Row) + 1
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(startLine),
		StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(expression.StartPoint().Column),
		EndLine: int(expression.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(expression.EndPoint().Column),
		Language: basetypes.LanguageJavaScript, Meta: map[string]any{basetypes.MetaIsClosure: true},
	})
	em.Result.AddNode(node)
	if ownerID == em.FileID {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: ownerID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
			Kind: basetypes.EdgeDefines, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
	} else {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
	}
	return node.ID
}

// emitJSFunctionExpressionClosures emits anonymous function-expression owners independently of value flow.
func (h *JSHandler) emitJSFunctionExpressionClosures(src []byte, em *tsemitter.NodeEmitter, bodies *functions.FunctionBodyIndex, state *jsClosureEmission) {
	indexed := make(map[uint32]string)
	for _, id := range bodies.Order {
		if declaration := bodies.ByID[id].Declaration; declaration != nil {
			indexed[declaration.StartByte()] = id
		}
	}
	var visit func(*sitter.Node, string)
	visit = func(node *sitter.Node, ownerID string) {
		if node == nil {
			return
		}
		if jsTypeCallable(node) {
			if id := indexed[node.StartByte()]; id != "" {
				ownerID = id
			}
		}
		if node.Type() == "arrow_function" {
			parentID := ownerID
			if parentID == "" {
				parentID = em.FileID
			}
			ownerID = h.recordJSArrowClosure(parentID, node, src, em, state)
		}
		if node.Type() == "function_expression" && indexed[node.StartByte()] == "" {
			parentID := ownerID
			if parentID == "" {
				parentID = em.FileID
			}
			ownerID = h.emitJSClosureNode(parentID, node, src, em)
			state.dynamicThis[ownerID] = true
			state.addEntry(ownerID, parentID, node)
			if body := node.ChildByFieldName("body"); body != nil {
				h.emitJSClosureNodes(ownerID, body, src, em, state)
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			visit(node.NamedChild(i), ownerID)
		}
	}
	visit(em.Root, "")
}

// jsIndexCallableClosures materializes closure identities before optional stages.
func (h *JSHandler) jsIndexCallableClosures(src []byte, em *tsemitter.NodeEmitter, bodies *functions.FunctionBodyIndex, typeIndex *jsTypeIndex) *jsClosureEmission {
	state := &jsClosureEmission{
		functionIDs:  make(map[string]string),
		syntaxOwners: make(map[uint32]string),
		dynamicThis:  make(map[string]bool),
		entries:      make(map[string]jsClosureEntry),
		properties:   jsPropertyEmitter{em: em, index: typeIndex, fields: buildJSFieldInfoIndex(em.Result)},
	}
	for _, id := range bodies.Order {
		entry := bodies.ByID[id]
		if entry.Declaration == nil || entry.Body == nil {
			continue
		}
		state.dynamicThis[id] = entry.Declaration.Type() == "function_expression"
		h.emitJSClosureNodes(id, entry.Body, src, em, state)
	}
	h.emitJSFunctionExpressionClosures(src, em, bodies, state)
	for _, id := range state.order {
		entry := state.entries[id]
		if jsIndexedDeclaration(bodies, entry.expression) {
			continue
		}
		if body := entry.expression.ChildByFieldName("body"); body != nil {
			bodies.ByID[id] = functions.FunctionBody{Declaration: entry.expression, Body: body, StartLine: int(entry.expression.StartPoint().Row) + 1}
			bodies.Order = append(bodies.Order, id)
		}
	}
	return state
}

// jsIndexedDeclaration reports whether a syntax callable already has an emitted function body.
func jsIndexedDeclaration(bodies *functions.FunctionBodyIndex, declaration *sitter.Node) bool {
	for _, id := range bodies.Order {
		if candidate := bodies.ByID[id].Declaration; candidate != nil && candidate.Equal(declaration) {
			return true
		}
	}
	return false
}

// emitPropertyAccesses assigns callable-body property facts to its closure node.
func (state *jsClosureEmission) emitPropertyAccesses(ownerID, closureID string, callable *sitter.Node, lexicalThis bool) {
	if state == nil || callable == nil || state.properties.index == nil {
		return
	}
	body := callable.ChildByFieldName("body")
	if body == nil {
		return
	}
	emitter := state.properties
	emitter.dynamicThis = !lexicalThis || state.dynamicThis[ownerID]
	if lexicalThis {
		emitter.ownerReceiver = findJSOwnerReceiver(emitter.em.Result, ownerID)
		if emitter.ownerReceiver == "" {
			if parentClosureID := state.functionIDs[ownerID]; parentClosureID != "" {
				emitter.ownerReceiver = findJSClosureReceiver(emitter.em.Result, parentClosureID)
			}
		}
	}
	walkJSNodes(body, func(node *sitter.Node) bool {
		if jsTypeCallable(node) {
			return false
		}
		emitter.emitNode(closureID, node)
		return true
	})
}

func (h *JSHandler) emitJSClosureCaptures(closureID string, arrowFn *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if arrowFn == nil {
		return
	}
	body := arrowFn.ChildByFieldName("body")
	if body == nil {
		return
	}
	locals := map[string]bool{}
	collect := func(root *sitter.Node) {
		walkJSNodes(root, func(node *sitter.Node) bool {
			if node == nil {
				return false
			}
			if jsTypeCallable(node) {
				return false
			}
			if node.Type() == "identifier" {
				locals[strings.TrimSpace(node.Content(src))] = true
			}
			return true
		})
	}
	collect(arrowFn.ChildByFieldName("parameters"))
	collect(arrowFn.ChildByFieldName("parameter"))
	walkJSNodes(body, func(node *sitter.Node) bool {
		if jsTypeCallable(node) {
			return false
		}
		if node.Type() == "variable_declarator" {
			collect(node.ChildByFieldName("name"))
		}
		return true
	})

	seen := map[string]bool{}
	walkJSNodes(body, func(node *sitter.Node) bool {
		if jsTypeCallable(node) {
			return false
		}
		if node.Type() != "identifier" {
			return true
		}
		name := strings.TrimSpace(node.Content(src))
		if name == "" || locals[name] || jsClosureIgnoredName(name) || seen[name] {
			return true
		}
		parent := node.Parent()
		if parent != nil && parent.Type() == "member_expression" && parent.ChildByFieldName("property") != nil && parent.ChildByFieldName("property").Equal(node) {
			return true
		}
		seen[name] = true
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: closureID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: name, Language: basetypes.LanguageJavaScript, IsResolved: false},
			Kind: basetypes.EdgeCaptures, Line: int(node.StartPoint().Row) + 1,
			Origin: basetypes.OriginASTInferred,
			Meta:   map[string]any{basetypes.MetaCapturedVar: name, basetypes.MetaName: name},
		}))
		return true
	})
}

func jsClosureIgnoredName(name string) bool {
	switch name {
	case "this", "undefined", "null", "true", "false", "console", "Math", "JSON", "Promise", "Array", "Object", "String", "Number", "Boolean", "Date", "RegExp", "Error", "Set", "Map", "Symbol", "BigInt", "require", "module", "exports":
		return true
	default:
		return false
	}
}
