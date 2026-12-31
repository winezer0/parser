package declarations

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// emitClass emits Java declaration facts.
func (ctx *Context) emitClass(m prequery.QueryResult) {
	em := ctx.Emitter
	src := ctx.Source
	importsByName := ctx.ImportsByName
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: javasyntax.Visibility(def.Node, src)}
	if doc := javasyntax.Documentation(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto52 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto52)
	ctx.rememberContainer(def.Node, nodeAuto52)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto52.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto52.ID
	if tp := m.Captures["class.type_params"]; tp != nil {
		declare.EmitGenericParams(id, tp.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine), "type_parameter")
	}
	if parent := javasyntax.ParentClass(def.Node, src); parent != "" {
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
		edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeExtends, Line: basetypes.SourceLineFromZeroBased(def.StartLine), Classification: classification})

		em.Result.AddEdge(edge)
	}
	ctx.extractJavaImplements(def.Node, id)
	ctx.emitJavaAnnotationEdges(javasyntax.Annotations(def.Node, src), id)
	ctx.emitJavaGenericParamNodes(id, def.Node, basetypes.SourceLineFromZeroBased(def.StartLine))
	if ctx.OnClass != nil {
		ctx.OnClass(def.Node, id, name)
	}
}

// emitInterface emits Java declaration facts.
func (ctx *Context) emitInterface(m prequery.QueryResult) {
	em := ctx.Emitter
	src := ctx.Source
	name := m.Captures["iface.name"].Text
	def := m.Captures["iface.def"]
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: javasyntax.Visibility(def.Node, src)}
	if doc := javasyntax.Documentation(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto87 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindInterface, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto87)
	ctx.rememberContainer(def.Node, nodeAuto87)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto87.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto87.ID
	if tp := m.Captures["iface.type_params"]; tp != nil {
		declare.EmitGenericParams(id, tp.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine), "type_parameter")
	}
	ctx.emitJavaAnnotationEdges(javasyntax.Annotations(def.Node, src), id)
	ctx.emitJavaGenericParamNodes(id, def.Node, basetypes.SourceLineFromZeroBased(def.StartLine))
}

// emitEnum emits Java declaration facts.
func (ctx *Context) emitEnum(m prequery.QueryResult) {
	em := ctx.Emitter
	src := ctx.Source
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaKind:       basetypes.SubKindEnum,
		basetypes.MetaVisibility: javasyntax.Visibility(def.Node, src),
	}
	if doc := javasyntax.Documentation(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto108 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto108)
	ctx.rememberContainer(def.Node, nodeAuto108)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto108.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto108.ID
	ctx.emitJavaAnnotationEdges(javasyntax.Annotations(def.Node, src), id)
}
