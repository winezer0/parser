package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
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

func (h *CSharpHandler) emitCSharpEvents(filePath string, result *basetypes.ExtractionResult, events []csharpEventDecl) {
	if len(events) == 0 {
		return
	}
	funcRanges := buildFuncRanges(result)
	for _, ev := range events {
		if ev.name == "" {
			continue
		}
		id := basetypes.ToNode{
			FilePath:   filePath,
			Name:       ev.name,
			NodeKind:   basetypes.KindField,
			StartLine:  ev.line,
			StartCol:   0,
			PkgName:    "",
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID()
		containerID := findContainerIDAtLine(result, ev.line)
		if containerID != "" {
			toNode := basetypes.ToNode{ID: containerID, IsResolved: true}
			edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, filePath, ev.line)
			result.AddEdge(edge)
		}
		var existing *basetypes.Node
		for _, n := range result.Nodes {
			if n.ID == id {
				existing = n
				break
			}
		}
		if existing == nil {
			node := &basetypes.Node{
				ID: id, Kind: basetypes.KindField, Name: ev.name,
				FilePath: filePath, StartLine: ev.line, EndLine: ev.line,
				Language: basetypes.LanguageCSharp, Meta: map[string]any{basetypes.MetaIsEvent: true},
			}
			result.AddNode(node)
		} else {
			existing.Meta[basetypes.MetaIsEvent] = true
		}
		callerID := findEnclosingFunc(funcRanges, ev.line)
		if callerID != "" {
			edge := &basetypes.Edge{
				From: callerID, To: id,
				Kind: basetypes.EdgeEmits, SourceFile: filePath, Line: ev.line,
			}
			result.AddEdge(edge)
		}
	}
}

func (h *CSharpHandler) emitCSharpIndexers(filePath string, result *basetypes.ExtractionResult, indexers []csharpIndexerDecl) {
	if len(indexers) == 0 {
		return
	}
	for _, idx := range indexers {
		if idx.typeName == "" {
			continue
		}
		id := basetypes.ToNode{
			FilePath:   filePath,
			Name:       ".indexer",
			NodeKind:   basetypes.KindMethod,
			StartLine:  idx.line,
			StartCol:   0,
			PkgName:    "",
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID()
		containerID := findContainerIDAtLine(result, idx.line)
		if containerID != "" {
			toNode := basetypes.ToNode{ID: containerID, IsResolved: true}
			edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, filePath, idx.line)
			result.AddEdge(edge)
		}
		var existing *basetypes.Node
		for _, n := range result.Nodes {
			if n.ID == id {
				existing = n
				break
			}
		}
		if existing == nil {
			node := &basetypes.Node{
				ID: id, Kind: basetypes.KindMethod, Name: ".indexer",
				FilePath: filePath, StartLine: idx.line, EndLine: idx.line,
				Language: basetypes.LanguageCSharp, Meta: map[string]any{basetypes.MetaReturnType: idx.typeName, basetypes.MetaIsIndexer: true},
			}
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
