package declarations

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// emitAnonymousClass emits Java declaration facts.
func (ctx *Context) emitAnonymousClass(m prequery.QueryResult) {
	em := ctx.Emitter
	src := ctx.Source
	def := m.Captures["anon.def"]
	if def == nil || def.Node == nil {
		return
	}
	baseType := javasyntax.ConstructedType(def.Node, src)
	if baseType == "" {
		return
	}
	line := basetypes.SourceLineFromZeroBased(def.StartLine)
	name := fmt.Sprintf("%s$anon@%d", baseType, line)
	idNode := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindType,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}
	id := em.ToNodeID(idNode)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	nodeAuto397 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: line, StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: map[string]any{basetypes.MetaAnonymous: true, basetypes.MetaScopeParent: baseType}, ArgCount: nil})
	em.Result.AddNode(nodeAuto397)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto397.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: line}))
	id = nodeAuto397.ID
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: baseType, IsResolved: false}, Kind: basetypes.EdgeExtends, Line: line}))
}
