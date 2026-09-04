package java

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

func (h *JavaHandler) emitAnonymousClass(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	def := m.Captures["anon.def"]
	if def == nil || def.Node == nil {
		return
	}
	baseType := inferTypeFromJavaNewExpr(def.Node, src)
	if baseType == "" {
		return
	}
	line := def.StartLine + 1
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
	id := basetypes.ToNodeIDWithContext(idNode, em.ContextSnapshot())
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	nodeAuto397 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: line, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: map[string]any{basetypes.MetaAnonymous: true, basetypes.MetaScopeParent: baseType}, ArgCount: nil})
	em.Result.AddNode(nodeAuto397)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto397.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: line}))
	id = nodeAuto397.ID
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: baseType, IsResolved: false}, Kind: basetypes.EdgeExtends, Line: line}))
}
