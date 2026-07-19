package langutils

import "github.com/winezer0/parser/basetypes"

type parserOwnedNodeMaterializer struct {
	em      *basetypes.NodeEmitter
	seen    map[string]bool
	consts  map[string]bool
	created map[string]string
}

// MaterializeParserOwnedEndpoints ? parser ????????????????
// ???em ??????????????????? result ??????
func MaterializeParserOwnedEndpoints(em *basetypes.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	m := newParserOwnedNodeMaterializer(em)
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		edge.From = m.materialize(edge, edge.From)
		edge.To = m.materialize(edge, edge.To)
	}
}

func newParserOwnedNodeMaterializer(em *basetypes.NodeEmitter) *parserOwnedNodeMaterializer {
	m := &parserOwnedNodeMaterializer{
		em:      em,
		seen:    map[string]bool{},
		consts:  map[string]bool{},
		created: map[string]string{},
	}
	for _, node := range em.Result.Nodes {
		if node != nil && node.ID != "" {
			m.seen[node.ID] = true
		}
	}
	for _, c := range em.Result.ConstValues {
		if c != nil && c.NodeID != "" {
			m.consts[c.NodeID] = true
		}
	}
	return m
}

func (m *parserOwnedNodeMaterializer) materialize(edge *basetypes.Edge, id string) string {
	if id == "" || !basetypes.IsUnresolvedTarget(id) {
		return id
	}
	tn := basetypes.ParseToNode(id)
	for _, rule := range parserOwnedRules {
		if rule.match(edge, tn, m.em.Language) {
			return rule.build(m, edge, tn)
		}
	}
	return id
}
