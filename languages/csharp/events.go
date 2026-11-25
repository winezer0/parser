package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

type csharpEventDecl struct {
	name     string
	line     int
	node     *tsitter.Node
	nameNode *tsitter.Node
}

type csharpIndexerDecl struct {
	typeName string
	line     int
	node     *tsitter.Node
}

func captureCSharpEvent(m prequery.QueryResult, src []byte) csharpEventDecl {
	name := ""
	if cap := m.Captures["event.name"]; cap != nil {
		name = cap.Text
	}
	line := 0
	if def := m.Captures["event.def"]; def != nil {
		line = basetypes.SourceLineFromZeroBased(def.StartLine)
	}
	event := csharpEventDecl{name: name, line: line}
	if def := m.Captures["event.def"]; def != nil {
		event.node = def.Node
	}
	if name := m.Captures["event.name"]; name != nil {
		event.nameNode = name.Node
	}
	return event
}

func captureCSharpIndexer(m prequery.QueryResult, src []byte) csharpIndexerDecl {
	typeName := ""
	if cap := m.Captures["indexer.type"]; cap != nil {
		typeName = cap.Text
	}
	line := 0
	if def := m.Captures["indexer.def"]; def != nil {
		line = basetypes.SourceLineFromZeroBased(def.StartLine)
	}
	indexer := csharpIndexerDecl{typeName: typeName, line: line}
	if def := m.Captures["indexer.def"]; def != nil {
		indexer.node = def.Node
	}
	return indexer
}

func (h *CSharpHandler) emitCSharpEvents(em *tsemitter.NodeEmitter, events []csharpEventDecl, src []byte) {
	result := em.Result
	if len(events) == 0 {
		return
	}
	for _, ev := range events {
		if ev.name == "" || ev.node == nil {
			continue
		}
		meta := map[string]any{basetypes.MetaIsEvent: true, basetypes.MetaReceiver: csharpContainerName(findEnclosingCSharpContainerNode(ev.node), src)}
		stampCSharpDeclaration(meta, ev.nameNode)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(ev.node.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(ev.node.EndPoint().Column),
			Kind: basetypes.KindField, Name: ev.name, StartLine: ev.line, EndLine: basetypes.SourceLineFromTreeSitterRow(ev.node.EndPoint().Row),
			Language: basetypes.LanguageCSharp, Meta: meta,
		})
		containerID := csharpContainerID(em.FilePath, findEnclosingCSharpContainerNode(ev.node), src, em.PkgName, em)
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
	}
}

func (h *CSharpHandler) emitCSharpIndexers(em *tsemitter.NodeEmitter, indexers []csharpIndexerDecl, src []byte) {
	result := em.Result
	if len(indexers) == 0 {
		return
	}
	for _, idx := range indexers {
		if idx.typeName == "" || idx.node == nil {
			continue
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(idx.node.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(idx.node.EndPoint().Column),
			Kind: basetypes.KindMethod, Name: ".indexer", StartLine: idx.line, EndLine: basetypes.SourceLineFromTreeSitterRow(idx.node.EndPoint().Row),
			Language: basetypes.LanguageCSharp,
			Meta:     map[string]any{basetypes.MetaReturnType: idx.typeName, basetypes.MetaIsIndexer: true},
		})
		containerID := csharpContainerID(em.FilePath, findEnclosingCSharpContainerNode(idx.node), src, em.PkgName, em)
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
