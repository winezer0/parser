package rust

import (
	"fmt"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func (w *rsFlowWalker) ensureRsLocalNode(name string, line, col int) string {
	id := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: w.filePath, IsResolved: false})
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	node := w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, EndLine: line, Language: basetypes.LanguageRust,
		StartCol: col, EndCol: col + len(name),
		Meta: map[string]any{basetypes.MetaLexicalDeclaration: fmt.Sprintf("%d:%d", line, col)},
	})
	w.em.Result.AddNode(node)
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: id, To: basetypes.ToNode{ID: w.ownerID, IsResolved: true},
		Kind: basetypes.EdgeMemberOf, Line: line,
	})
	w.em.Result.AddEdge(edge)
	return id
}

func (w *rsFlowWalker) emitRsValueFlow(fromID, toID string, line, col int) {
	if fromID == "" || toID == "" {
		return
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: basetypes.ToNode{ID: toID, IsResolved: true},
		Kind: basetypes.EdgeValueFlow, Line: line, SourceCol: col,
	})
	w.em.Result.AddEdge(edge)
}

func dedupeRsStrings(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, s := range list {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
