package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

func (m *parserOwnedNodeMaterializer) constantNodeID(edge *basetypes.Edge, tn basetypes.ToNode) string {
	line := positiveOr(tn.StartLine, edgeLine(edge))
	col := positiveOr(tn.StartCol, 0)
	lang := nonEmptyString(tn.Language, m.em.Language)
	key := strings.Join([]string{m.em.FilePath, tn.Name, lang, intKey(line), intKey(col)}, "\x00")
	if id := m.created[key]; id != "" {
		return id
	}
	toNode := basetypes.ToNode{
		NodeKind:   basetypes.KindConstant,
		Name:       tn.Name,
		FilePath:   m.em.FilePath,
		StartLine:  line,
		StartCol:   col,
		PkgName:    basetypes.SourceInline,
		Language:   lang,
		IsResolved: true,
	}
	basetypes.ApplyParserContextToToNode(&toNode, m.em.Context)
	id := toNode.ToNodeID()
	m.created[key] = id
	if !m.seen[id] {
		m.addConstantNode(id, tn.Name, line, col, lang)
	}
	return id
}

func (m *parserOwnedNodeMaterializer) addConstantNode(id, name string, line, col int, lang string) {
	node := &basetypes.Node{
		ID:        id,
		Kind:      basetypes.KindConstant,
		Name:      name,
		FilePath:  m.em.FilePath,
		StartLine: line,
		StartCol:  col,
		Language:  lang,
		PkgName:   basetypes.SourceInline,
		Meta: map[string]any{
			basetypes.MetaSource: basetypes.SourceInline,
			basetypes.MetaValue:  name,
		},
	}
	basetypes.ApplyParserContextToNode(node, m.em.Context)
	node.UpdateQualName(name, basetypes.KindConstant)
	m.em.Result.AddNode(node)
	m.seen[id] = true
	if !m.consts[id] {
		m.em.Result.AddConstValue(&basetypes.ConstValue{NodeID: id, FilePath: m.em.FilePath, Value: name})
		m.consts[id] = true
	}
}
