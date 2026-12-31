package tsemitter

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
)

// EmitRouterFact preserves file-scoped registration occurrence identity and source coordinates.
func (em *NodeEmitter) EmitRouterFact(fact basetypes.RouterFact) {
	if fact.ScopeID == "" {
		fact.ScopeID = em.FileID
	}
	for index := range fact.Participants {
		fact.Participants[index].SourceFile = em.FilePath
	}
	name := basetypes.EventKindRouterFact + ":" + fact.Operation + ":" + fact.RouterSymbol + ":" + fmt.Sprint(fact.Line)
	if len(fact.Participants) > 0 {
		name += ":" + fmt.Sprint(fact.Participants[0].Column)
	}
	id := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: fact.Framework, Name: name, FilePath: em.FilePath, IsResolved: true})
	em.Result.AddNode(em.Node(NodeSpec{OwnedByCurrentModule: true, ID: id, Kind: basetypes.KindEvent, Name: name,
		FilePath: em.FilePath, Language: em.Language, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}))
	em.Result.AddEdge(em.Edge(EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeEmits,
		SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
}
