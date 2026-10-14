package references

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// CaptureValueRefCandidates records candidate value-reference reads.
func CaptureValueRefCandidates(em *tsemitter.NodeEmitter, src []byte, ownerResolvers ...func(*sitter.Node) string) {
	if em == nil || em.Root == nil || em.Result == nil {
		return
	}
	result, root, filePath := em.Result, em.Root, em.FilePath
	consts := map[string]bool{}
	for _, n := range result.Nodes {
		if n == nil || n.FilePath != filePath {
			continue
		}
		if n.Kind != basetypes.KindConstant && n.Kind != basetypes.KindVariable {
			continue
		}
		if IsDistinctiveConstName(n.Name) {
			consts[n.Name] = true
		}
	}
	if len(consts) == 0 {
		return
	}
	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)
	if len(funcRangeIndex.Ranges()) == 0 {
		return
	}
	seen := map[string]bool{}
	walkNodes(root, func(n *sitter.Node) {
		if n.Type() != "identifier" {
			return
		}
		name := n.Content(src)
		if !consts[name] {
			return
		}
		line := int(n.StartPoint().Row) + 1
		fromID := funcRangeIndex.FindEnclosingFunc(line)
		if len(ownerResolvers) > 0 && ownerResolvers[0] != nil {
			fromID = ownerResolvers[0](n)
		}
		if fromID == "" || fromID == filePath {
			return
		}
		key := fromID + "\x00" + name
		if seen[key] {
			return
		}
		seen[key] = true
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: fromID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: name, IsResolved: false},
			Kind: basetypes.EdgeReads, SourceFile: filePath, Line: line, SourceNode: n, Origin: basetypes.OriginSpeculative,
			Vias: []string{basetypes.ViaValueRefCandidate}, Meta: map[string]any{basetypes.MetaName: name},
		}))
	})
}

// IsDistinctiveConstName reports whether a constant name is distinctive.
func IsDistinctiveConstName(name string) bool {
	if len(name) < 3 {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '_' || (c >= 'A' && c <= 'Z') {
			return true
		}
	}
	return false
}

// WalkNodes performs a generic preorder traversal of tree-sitter nodes.
func WalkNodes(n *sitter.Node, visit func(*sitter.Node)) {
	if n == nil {
		return
	}
	visit(n)
	for i := 0; i < int(n.NamedChildCount()); i++ {
		WalkNodes(n.NamedChild(i), visit)
	}
}

// walkNodes is the internal version for langutils use.
func walkNodes(n *sitter.Node, visit func(*sitter.Node)) {
	WalkNodes(n, visit)
}
