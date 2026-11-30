package parserowned

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/system"
	"github.com/winezer0/parser/tsemitter"
)

// isImportedConstantEndpoint keeps explicitly imported values owned by the resolver.
// Import metadata must match this endpoint because source endpoints share target metadata.
func isImportedConstantEndpoint(edge *basetypes.Edge, tn basetypes.ToNode) bool {
	if tn.NodeKind != basetypes.KindConstant || tn.PkgName == "inline" || edge == nil {
		return false
	}
	for _, key := range []string{basetypes.MetaImportPath, basetypes.MetaImportLocalName} {
		identity := strings.TrimSpace(metaString(edge.Meta, key))
		if identity != "" && (tn.PkgName == identity || tn.QualName == system.CanonicalName(tn.Language, identity, tn.Name)) {
			return true
		}
	}
	return tn.ID == edge.To && tn.PkgName != "" && edge.ResolutionEvidence&basetypes.EvidenceExplicitImport != 0
}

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
		PkgName:    "inline",
		Language:   lang,
		IsResolved: true,
	}
	id := m.em.ToNodeID(toNode)
	m.created[key] = id
	if !m.seen[id] {
		m.addConstantNode(id, tn.Name, line, col, lang)
	}
	return id
}

func (m *parserOwnedNodeMaterializer) addConstantNode(id, name string, line, col int, lang string) {
	node := m.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindConstant, Name: name, FilePath: m.em.FilePath,
		StartLine: line, EndLine: line, StartCol: col, Language: lang, PkgName: "inline",
		DeclarationOrigin: basetypes.DeclarationInline, Meta: map[string]any{
			basetypes.MetaValue: name,
		},
	})
	m.em.Result.AddNode(node)
	m.seen[id] = true
	if !m.consts[id] {
		m.em.Result.AddConstValue(&basetypes.ConstValue{NodeID: id, FilePath: m.em.FilePath, Value: name})
		m.consts[id] = true
	}
}
