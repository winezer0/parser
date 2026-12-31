package references

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsemitter"
)

type captureBinding struct {
	id        string
	name      string
	startLine int
}

// ResolveFileCaptureEndpoints binds closure captures to visible declarations in the file.
func ResolveFileCaptureEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	bindings := collectCaptureBindings(em)
	index, err := lexical.New(em.Result.LexicalSnapshot)
	if err != nil {
		return
	}
	for _, edge := range em.Result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCaptures {
			continue
		}
		if target, authoritative := lexicalCaptureEndpoint(em, index, edge); authoritative {
			if target != "" {
				edge.SetTargetID(target)
			}
			continue
		}
		edge.SetTargetID(resolveCaptureEndpoint(edge, bindings))
	}
}

// lexicalCaptureEndpoint selects the exact captured declaration across repeated local names.
func lexicalCaptureEndpoint(em *tsemitter.NodeEmitter, index *lexical.Index, edge *basetypes.Edge) (string, bool) {
	if index == nil || em.Result.LexicalSnapshot == nil || !em.Result.LexicalSnapshot.Complete {
		return "", false
	}
	var owner *basetypes.Node
	for _, node := range em.Result.Nodes {
		if node.ID == edge.From {
			owner = node
			break
		}
	}
	if owner == nil || owner.StartCol <= 0 {
		return "", false
	}
	name := captureName(em.Result.EdgeTargetIdentity(edge), edge)
	at := basetypes.LexicalPosition{Line: edge.Line, Column: edge.SourceCol}
	if at.Line <= 0 || at.Column <= 0 {
		at = basetypes.LexicalPosition{Line: owner.StartLine, Column: owner.StartCol}
	}
	lookup := index.Lookup(name, at)
	if lookup.Dynamic || lookup.Binding.Name == "" {
		return "", true
	}
	var selected *basetypes.Node
	for _, node := range em.Result.Nodes {
		if !isCaptureBindingNode(node, em.FilePath) || node.Name != name || !lexical.ContainsDeclaration(node, []basetypes.LexicalPosition{lookup.Binding.Declaration}) {
			continue
		}
		if selected == nil || node.Kind == basetypes.KindLocal {
			selected = node
		}
	}
	if selected != nil {
		return selected.ID, true
	}
	return "", true
}

func collectCaptureBindings(em *tsemitter.NodeEmitter) []captureBinding {
	var bindings []captureBinding
	for _, node := range em.Result.Nodes {
		if !isCaptureBindingNode(node, em.FilePath) {
			continue
		}
		bindings = append(bindings, captureBinding{
			id:        node.ID,
			name:      node.Name,
			startLine: node.StartLine,
		})
	}
	return bindings
}

func isCaptureBindingNode(node *basetypes.Node, filePath string) bool {
	if node == nil || node.FilePath != filePath || node.Name == "" || node.ID == "" {
		return false
	}
	switch node.Kind {
	case basetypes.KindLocal, basetypes.KindParam, basetypes.KindVariable:
		return true
	}
	return false
}

// resolveCaptureEndpoint resolves a named virtual capture when no lexical snapshot is available.
func resolveCaptureEndpoint(edge *basetypes.Edge, bindings []captureBinding) string {
	target, unresolved := edge.UnresolvedTargetInfo()
	if !unresolved {
		return edge.To
	}
	name := captureName(target, edge)
	if name == "" {
		return edge.To
	}
	if next := nearestCaptureBinding(name, edge.Line, bindings); next != "" {
		return next
	}
	return edge.To
}

// captureName reads the explicitly captured symbol or the prepared target name.
func captureName(target basetypes.ToNode, edge *basetypes.Edge) string {
	if edge != nil && edge.Meta != nil {
		if name, ok := edge.Meta[basetypes.MetaName].(string); ok && name != "" {
			return name
		}
		if name, ok := edge.Meta[basetypes.MetaCapturedVar].(string); ok && name != "" {
			return name
		}
	}
	return target.Name
}

func nearestCaptureBinding(name string, line int, bindings []captureBinding) string {
	var best captureBinding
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
