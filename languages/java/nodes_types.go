package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func extractJavaParentClass(classNode *sitter.Node, src []byte) string {
	if classNode == nil {
		return ""
	}
	superclass := classNode.ChildByFieldName("superclass")
	if superclass == nil {
		return ""
	}
	for i := 0; i < int(superclass.NamedChildCount()); i++ {
		child := superclass.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_identifier":
			return child.Content(src)
		case "generic_type", "scoped_type_identifier":
			text := strings.TrimSpace(child.Content(src))
			if idx := strings.IndexAny(text, "<"); idx > 0 {
				text = text[:idx]
			}
			return text
		}
	}
	return ""
}

func (h *JavaHandler) emitClass(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool, importsByName map[string]string) {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: extractJavaVisibility(def.Node, src)}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto52 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto52)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto52.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto52.ID
	if tp := m.Captures["class.type_params"]; tp != nil {
		declare.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	if parent := extractJavaParentClass(def.Node, src); parent != "" {
		meta[basetypes.MetaScopeParent] = parent
		var toNode basetypes.ToNode
		classification := basetypes.UnresolvedTargetClassification()
		if dot := strings.LastIndex(parent, "."); dot > 0 {
			toNode = basetypes.ToNode{NodeKind: basetypes.KindType, PkgName: parent, Name: parent[dot+1:], Language: basetypes.LanguageJava, IsResolved: false}
		} else if imp, ok := importsByName[parent]; ok && imp != "" {
			// Preserve the type meaning of the inheritance target; the package
			// remains available for cross-file resolution.
			toNode = basetypes.ToNode{NodeKind: basetypes.KindType, PkgName: imp, Name: parent, Language: basetypes.LanguageJava, IsResolved: false}
			classification = basetypes.ImportTargetClassification(basetypes.ModuleUnknown)
		} else {
			toNode = basetypes.ToNode{NodeKind: basetypes.KindType, Name: parent, Language: basetypes.LanguageJava, IsResolved: false}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeExtends, Line: def.StartLine + 1, Classification: classification})

		em.Result.AddEdge(edge)
	}
	h.extractJavaImplements(def.Node, src, em.FilePath, id, importsByName, em.Result, em)
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em, annotationSeen)
	h.emitJavaGenericParamNodes(id, def.Node, src, em, def.StartLine+1)
	h.emitJavaORMEdges(def.Node, src, id, name, em)
}

func (h *JavaHandler) emitInterface(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["iface.name"].Text
	def := m.Captures["iface.def"]
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: extractJavaVisibility(def.Node, src)}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto87 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindInterface, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto87)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto87.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto87.ID
	if tp := m.Captures["iface.type_params"]; tp != nil {
		declare.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em, annotationSeen)
	h.emitJavaGenericParamNodes(id, def.Node, src, em, def.StartLine+1)
}

func (h *JavaHandler) emitEnum(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaKind:       basetypes.SubKindEnum,
		basetypes.MetaVisibility: extractJavaVisibility(def.Node, src),
	}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto108 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto108)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto108.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto108.ID
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em, annotationSeen)
}
