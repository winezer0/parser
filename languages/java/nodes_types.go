package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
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
			if idx := strings.LastIndex(text, "."); idx > 0 {
				text = text[idx+1:]
			}
			return text
		}
	}
	return ""
}

func (h *JavaHandler) emitClass(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool, importsByName map[string]string) {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: extractJavaVisibility(def.Node, src)}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil))
	if tp := m.Captures["class.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	if parent := extractJavaParentClass(def.Node, src); parent != "" {
		meta[basetypes.MetaScopeParent] = parent
		var toNode basetypes.ToNode
		edgeSource := basetypes.SourceUnknown
		if imp, ok := importsByName[parent]; ok && imp != "" {
			toNode = basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: imp, Name: "", ImportType: basetypes.ImportTypeClass, IsResolved: true}
			toNode.PkgName = imp
			edgeSource = basetypes.SourceImport
		} else {
			toNode = basetypes.ToNode{NodeKind: basetypes.KindType, Name: parent, Language: basetypes.LanguageJava, IsResolved: false}
		}
		edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeExtends, em.FilePath, def.StartLine+1)
		edge.Source = edgeSource
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
	h.extractJavaImplements(def.Node, src, em.FilePath, id, importsByName, em.Result)
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitJavaORMEdges(def.Node, src, id, name, em.FilePath, em.Result)
}

func (h *JavaHandler) emitInterface(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["iface.name"].Text
	def := m.Captures["iface.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: extractJavaVisibility(def.Node, src)}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindInterface, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil))
	if tp := m.Captures["iface.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

func (h *JavaHandler) emitEnum(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaKind:       "enum",
		basetypes.MetaVisibility: extractJavaVisibility(def.Node, src),
	}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil))
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
}
