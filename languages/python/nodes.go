package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/docs"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// pyVisibilityByUnderscore returns "private" (leading underscore) or "public".
func pyVisibilityByUnderscore(name string) string {
	if name == "" {
		return ""
	}
	if name[0] == '_' {
		return basetypes.VisibilityPrivate
	}
	return basetypes.VisibilityPublic
}

func (h *PyHandler) emitFunction(
	defNode *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
	annotationSeen map[string]bool,
) string {
	nameNode := defNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	name := nameNode.Content(src)
	startLine := int(defNode.StartPoint().Row) + 1
	endLine := int(defNode.EndPoint().Row) + 1

	doc := extractPythonDoc(defNode, src)
	visibility := pyVisibilityByUnderscore(name)

	className, classLine := pyDirectClassParent(defNode, src)
	if className != "" {
		return h.emitMethodNode(name, className, classLine, doc, visibility,
			startLine, endLine, defNode, src, em, annotationSeen)
	}
	return h.emitFunctionNode(name, doc, visibility,
		startLine, endLine, defNode, src, em, annotationSeen)
}

func (h *PyHandler) emitMethodNode(
	name, className string, classLine int, doc, visibility string,
	startLine, endLine int,
	defNode *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
	annotationSeen map[string]bool,
) string {
	returnType := pyReturnTypeRaw(defNode, src)
	meta := map[string]any{
		basetypes.MetaReceiver:        className,
		basetypes.MetaReceiverBinding: pyMethodReceiverBinding(defNode, src),
		basetypes.MetaSignature:       "def " + name + "(...)",
		basetypes.MetaVisibility:      visibility,
	}
	if returnType != "" {
		meta[basetypes.MetaReturnType] = returnType
	}
	if doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto63 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(defNode.StartPoint().Column), EndLine: endLine, EndCol: basetypes.SourceColumnFromTreeSitterColumn(defNode.EndPoint().Column), TypeName: className, Meta: meta, ArgCount: countPyMethodArgs(defNode, src)})
	if !em.TryAdd(nodeAuto63.ID) {
		return ""
	}
	em.Result.AddNode(nodeAuto63)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto63.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	id := nodeAuto63.ID
	typeID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       className,
			NodeKind:   basetypes.KindType,
			StartLine:  classLine,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: startLine}))
	h.emitPyAnnotationEdges(defNode, id, startLine, src, em, annotationSeen)
	h.emitPyFunctionShape(id, defNode, src, em, startLine)
	body := defNode.ChildByFieldName("body")
	if body != nil {
		h.reportPyAsyncScheduling(id, body, src, em)
	}
	return id
}

func (h *PyHandler) emitFunctionNode(
	name, doc, visibility string,
	startLine, endLine int,
	defNode *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
	annotationSeen map[string]bool,
) string {
	if doc == "" && src != nil {
		doc = docs.ExtractDocAbove(src, int(defNode.StartPoint().Row), docs.DocLangHash)
	}
	returnType := pyReturnTypeRaw(defNode, src)
	meta := map[string]any{
		basetypes.MetaSignature:  "def " + name + "(...)",
		basetypes.MetaVisibility: visibility,
	}
	if returnType != "" {
		meta[basetypes.MetaReturnType] = returnType
	}
	if doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto115 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(defNode.StartPoint().Column), EndLine: endLine, EndCol: basetypes.SourceColumnFromTreeSitterColumn(defNode.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: arity.CountFieldParameters(defNode, "parameters", src, classifyPyParameter)})
	if !em.TryAdd(nodeAuto115.ID) {
		return ""
	}
	em.Result.AddNode(nodeAuto115)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto115.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	id := nodeAuto115.ID
	h.emitPyAnnotationEdges(defNode, id, startLine, src, em, annotationSeen)
	h.emitPyFunctionShape(id, defNode, src, em, startLine)
	body := defNode.ChildByFieldName("body")
	if body != nil {
		h.reportPyAsyncScheduling(id, body, src, em)
	}
	return id
}

// emitClass emits a class definition node and returns the class node ID; it returns an empty string for duplicates or invalid input.
func (h *PyHandler) emitClass(
	classNode *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
	annotationSeen map[string]bool,
) string {
	nameNode := classNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	name := nameNode.Content(src)
	startLine := int(classNode.StartPoint().Row) + 1
	endLine := int(classNode.EndPoint().Row) + 1
	if !em.TryAdd(em.DupeKey(name)) {
		id :=

			em.ToNodeID(basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       name,
				NodeKind:   basetypes.KindType,
				StartLine:  startLine,
				StartCol:   0,
				PkgName:    em.PkgName,
				TypeName:   "",
				ArgCount:   nil,
				IsResolved: true,
			})

		h.emitPyAnnotationEdges(classNode, id, startLine, src, em, annotationSeen)
		return ""
	}
	meta := map[string]any{basetypes.MetaVisibility: pyVisibilityByUnderscore(name)}
	if doc := extractPythonDoc(classNode, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto156 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(classNode.StartPoint().Column), EndLine: endLine, EndCol: basetypes.SourceColumnFromTreeSitterColumn(classNode.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto156)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto156.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	id := nodeAuto156.ID
	h.emitPyExtendsEdges(classNode, src, em.FilePath, id, em.Result, em)
	h.emitPyAnnotationEdges(classNode, id, startLine, src, em, annotationSeen)
	h.emitPyGenericParamNodes(id, classNode, src, em, startLine)

	return id
}

func (h *PyHandler) emitTopLevelVar(
	varNode *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
) {
	nameNode := varNode.ChildByFieldName("left")
	if nameNode == nil || nameNode.Type() != "identifier" {
		return
	}
	name := nameNode.Content(src)
	if name == "" || name[0] == '_' {
		return
	}
	startLine := int(varNode.StartPoint().Row) + 1
	endLine := int(varNode.EndPoint().Row) + 1
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: pyVisibilityByUnderscore(name)}
	nodeAuto192 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindVariable, Name: name, StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(varNode.StartPoint().Column), EndLine: endLine, EndCol: basetypes.SourceColumnFromTreeSitterColumn(varNode.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto192)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto192.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
}

func extractPythonDoc(defNode *sitter.Node, src []byte) string {
	body := defNode.ChildByFieldName("body")
	if body == nil {
		return ""
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		if child == nil || child.Type() != "expression_statement" {
			continue
		}
		for j := 0; j < int(child.NamedChildCount()); j++ {
			inner := child.NamedChild(j)
			if inner == nil {
				continue
			}
			innerType := inner.Type()
			if innerType == "string" || innerType == "concatenated_string" || innerType == "parenthesized_string" {
				return docs.ExtractPyDocstring(inner.Content(src))
			}
		}
	}
	return ""
}
