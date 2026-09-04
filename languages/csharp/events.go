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
	filePath := em.FilePath
	result := em.Result
	if len(events) == 0 {
		return
	}
	funcRanges := buildFuncRanges(result)
	for _, ev := range events {
		if ev.name == "" {
			continue
		}
		node := &basetypes.Node{
			Kind:      basetypes.KindField,
			Name:      ev.name,
			FilePath:  filePath,
			StartLine: ev.line,
			EndLine:   ev.line,
			Language:  basetypes.LanguageCSharp,
			Meta:      map[string]any{basetypes.MetaIsEvent: true},
		}
		node = em.PrepareNode(node)
		containerID := findContainerIDAtLine(result, ev.line)
		if containerID != "" {
			toNode := basetypes.ToNode{ID: containerID, IsResolved: true}
			edge := em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: ev.line})
			result.AddEdge(em.PrepareEdge(edge))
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
			edge := &basetypes.Edge{
				From: callerID, To: node.ID,
				Kind: basetypes.EdgeEmits, SourceFile: filePath, Line: ev.line,
			}
			result.AddEdge(em.PrepareEdge(edge))
		}
	}
}

func (h *CSharpHandler) emitCSharpIndexers(em *tsemitter.NodeEmitter, indexers []csharpIndexerDecl) {
	filePath := em.FilePath
	result := em.Result
	if len(indexers) == 0 {
		return
	}
	for _, idx := range indexers {
		if idx.typeName == "" {
			continue
		}
		node := &basetypes.Node{
			Kind:      basetypes.KindMethod,
			Name:      ".indexer",
			FilePath:  filePath,
			StartLine: idx.line,
			EndLine:   idx.line,
			Language:  basetypes.LanguageCSharp,
			Meta:      map[string]any{basetypes.MetaReturnType: idx.typeName, basetypes.MetaIsIndexer: true},
		}
		node = em.PrepareNode(node)
		containerID := findContainerIDAtLine(result, idx.line)
		if containerID != "" {
			toNode := basetypes.ToNode{ID: containerID, IsResolved: true}
			edge := em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: idx.line})
			result.AddEdge(em.PrepareEdge(edge))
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
