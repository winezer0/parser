package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

type csharpEventDecl struct {
	name string
	line int
}

type csharpIndexerDecl struct {
	typeName string
	line     int
}

func captureCSharpEvent(m prequery.QueryResult, src []byte) csharpEventDecl {
	name := ""
	if cap := m.Captures["event.name"]; cap != nil {
		name = cap.Text
	}
	line := 0
	if def := m.Captures["event.def"]; def != nil {
		line = def.StartLine + 1
	}
	return csharpEventDecl{name: name, line: line}
}

func captureCSharpIndexer(m prequery.QueryResult, src []byte) csharpIndexerDecl {
	typeName := ""
	if cap := m.Captures["indexer.type"]; cap != nil {
		typeName = cap.Text
	}
	line := 0
	if def := m.Captures["indexer.def"]; def != nil {
		line = def.StartLine + 1
	}
	return csharpIndexerDecl{typeName: typeName, line: line}
}

func (h *CSharpHandler) emitCSharpEvents(em *tsemitter.NodeEmitter, events []csharpEventDecl) {
	result := em.Result
	if len(events) == 0 {
		return
	}
	funcRanges := buildFuncRanges(result)
	for _, ev := range events {
		if ev.name == "" {
			continue
		}
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindField, Name: ev.name, StartLine: ev.line, EndLine: ev.line,
			Language: basetypes.LanguageCSharp, Meta: map[string]any{basetypes.MetaIsEvent: true},
		})
		containerID := findContainerIDAtLine(result, ev.line)
		if containerID != "" {
			toNode := basetypes.ToNode{ID: containerID, IsResolved: true}
			edge := em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: ev.line})
			result.AddEdge(edge)
		}
		var existing *basetypes.Node
		for _, n := range result.Nodes {
			if n.ID == node.ID {
				existing = n
				break
			}
		}
		if existing == nil {
			result.AddNode(node)
		} else {
			existing.Meta[basetypes.MetaIsEvent] = true
		}
		callerID := findEnclosingFunc(funcRanges, ev.line)
		if callerID != "" {
			result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: callerID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
				Kind: basetypes.EdgeEmits, Line: ev.line,
			}))
		}
	}
}

func (h *CSharpHandler) emitCSharpIndexers(em *tsemitter.NodeEmitter, indexers []csharpIndexerDecl) {
	result := em.Result
	if len(indexers) == 0 {
		return
	}
	for _, idx := range indexers {
		if idx.typeName == "" {
			continue
		}
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindMethod, Name: ".indexer", StartLine: idx.line, EndLine: idx.line,
			Language: basetypes.LanguageCSharp,
			Meta:     map[string]any{basetypes.MetaReturnType: idx.typeName, basetypes.MetaIsIndexer: true},
		})
		containerID := findContainerIDAtLine(result, idx.line)
		if containerID != "" {
			toNode := basetypes.ToNode{ID: containerID, IsResolved: true}
			edge := em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: idx.line})
			result.AddEdge(edge)
		}
		var existing *basetypes.Node
		for _, n := range result.Nodes {
			if n.ID == node.ID {
				existing = n
				break
			}
		}
		if existing == nil {
			result.AddNode(node)
		} else {
			existing.Meta[basetypes.MetaIsIndexer] = true
		}
	}
}

func findContainerIDAtLine(result *basetypes.ExtractionResult, line int) string {
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType || n.Kind == basetypes.KindInterface {
			if line >= n.StartLine && line <= n.EndLine {
				return n.ID
			}
		}
	}
	return ""
}
