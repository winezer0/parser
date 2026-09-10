package parserowned

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

type parserOwnedNodeMaterializer struct {
	em      *tsemitter.NodeEmitter
	seen    map[string]bool
	consts  map[string]bool
	created map[string]string
}

// MaterializeParserOwnedEndpoints Materializes the unresolved endpoints that the parser can provably own.
// Only single-file determinable facts such as built-in types/functions, standard library symbols, and literal constants are processed; cross-file and dynamic targets must remain unresolved and handed over to the resolver.
func MaterializeParserOwnedEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	m := newParserOwnedNodeMaterializer(em)
	for _, edge := range em.Result.Edges {
		if edge == nil || dynamicdispatch.IsEdge(edge) {
			continue
		}
		edge.From = m.materialize(edge, edge.From)
		edge.To = m.materialize(edge, edge.To)
	}
}

func newParserOwnedNodeMaterializer(em *tsemitter.NodeEmitter) *parserOwnedNodeMaterializer {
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
	tn := basetypes.ToNodeFromID(id)
	for _, rule := range parserOwnedRules {
		if rule.match(edge, tn, m.em.Language) {
			return rule.build(m, edge, tn)
		}
	}
	return id
}
