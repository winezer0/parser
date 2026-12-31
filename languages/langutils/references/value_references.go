package references

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

type valueBinding struct {
	id        string
	name      string
	startLine int
}

// ResolveFileValueReferenceEndpoints binds definite local value references to their declarations.
func ResolveFileValueReferenceEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	bindings := collectValueBindings(em)
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		resolveValueReferenceEdge(em.Result, edge, bindings)
	}
}

// resolveValueReferenceEdge applies the binding rules for the corresponding edge role.
func resolveValueReferenceEdge(result *basetypes.ExtractionResult, edge *basetypes.Edge, bindings []valueBinding) {
	switch edge.Kind {
	case basetypes.EdgeReads, basetypes.EdgeSends, basetypes.EdgeRecvs:
		if id := resolveValueReferenceEndpoint(result.EdgeTargetIdentity(edge), edge.Line, bindings, valueReferenceToKinds()); id != "" {
			edge.SetTargetID(id)
		}
	case basetypes.EdgeValueFlow, basetypes.EdgeArgOf:
		if id := resolveValueReferenceEndpoint(result.EdgeSourceIdentity(edge), edge.Line, bindings, valueReferenceFromKinds()); id != "" {
			edge.SetSourceID(id)
		}
	}
}

func collectValueBindings(em *tsemitter.NodeEmitter) []valueBinding {
	var bindings []valueBinding
	for _, node := range em.Result.Nodes {
		if !isValueBindingNode(node, em.FilePath) {
			continue
		}
		bindings = append(bindings, valueBinding{
			id:        node.ID,
			name:      node.Name,
			startLine: node.StartLine,
		})
	}
	return bindings
}

func isValueBindingNode(node *basetypes.Node, filePath string) bool {
	if node == nil || node.ID == "" || node.Name == "" || node.FilePath != filePath {
		return false
	}
	switch node.Kind {
	case basetypes.KindLocal, basetypes.KindParam, basetypes.KindVariable:
		return true
	}
	return false
}

// resolveValueReferenceEndpoint selects a visible local declaration for a provisional name.
func resolveValueReferenceEndpoint(tn basetypes.ToNode, line int, bindings []valueBinding, kinds map[basetypes.NodeKind]bool) string {
	if tn.IsResolved || tn.Name == "" || !kinds[tn.NodeKind] {
		return ""
	}
	return nearestValueBinding(tn.Name, line, bindings)
}

func valueReferenceToKinds() map[basetypes.NodeKind]bool {
	return map[basetypes.NodeKind]bool{
		basetypes.KindType:     true,
		basetypes.KindVariable: true,
	}
}

func valueReferenceFromKinds() map[basetypes.NodeKind]bool {
	return map[basetypes.NodeKind]bool{
		basetypes.KindFunction: true,
		basetypes.KindType:     true,
		basetypes.KindVariable: true,
	}
}

func nearestValueBinding(name string, line int, bindings []valueBinding) string {
	var best valueBinding
	for _, binding := range bindings {
		if binding.name != name || binding.startLine > line {
			continue
		}
		if best.id == "" || binding.startLine > best.startLine {
			best = binding
		}
	}
	return best.id
}
