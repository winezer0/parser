package references

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// FnValueCandidate function value reference candidate
type FnValueCandidate struct {
	FromID   string
	Name     string
	FilePath string
	Line     int
	Node     *sitter.Node
}

// CaptureFnValueCandidates records functions as candidates for value references
func CaptureFnValueCandidates(em *tsemitter.NodeEmitter, src []byte, ownerResolvers ...func(*sitter.Node) string) {
	if em == nil || em.Root == nil || em.Result == nil {
		return
	}
	result, root, filePath := em.Result, em.Root, em.FilePath
	funcs := map[string]bool{}
	for _, n := range result.Nodes {
		if n == nil || n.FilePath != filePath {
			continue
		}
		if n.Kind == basetypes.KindFunction || n.Kind == basetypes.KindMethod {
			funcs[n.Name] = true
		}
	}
	if len(funcs) == 0 {
		return
	}
	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)
	if len(funcRangeIndex.Ranges()) == 0 {
		return
	}
	var cands []FnValueCandidate
	seen := map[string]bool{}
	walkNodes(root, func(n *sitter.Node) {
		if n.Type() != "identifier" {
			return
		}
		name := n.Content(src)
		if !funcs[name] {
			return
		}
		if byteAfterIdentStartsCall(src, int(n.EndByte())) {
			return
		}
		line := int(n.StartPoint().Row) + 1
		fromID := funcRangeIndex.FindEnclosingFunc(line)
		if len(ownerResolvers) > 0 && ownerResolvers[0] != nil {
			fromID = ownerResolvers[0](n)
		}
		if fromID == "" {
			return
		}
		key := fromID + "\x00" + name
		if seen[key] {
			return
		}
		seen[key] = true
		cands = append(cands, FnValueCandidate{FromID: fromID, Name: name, FilePath: filePath, Line: line, Node: n})
	})
	EmitFnValueCandidates(em, cands)
}

func byteAfterIdentStartsCall(src []byte, i int) bool {
	for i < len(src) {
		switch src[i] {
		case ' ', '\t', '\r', '\n':
			i++
		case '(', '`':
			return true
		default:
			return false
		}
	}
	return false
}

// EmitFnValueCandidates appends placeholder reference edges
func EmitFnValueCandidates(em *tsemitter.NodeEmitter, cands []FnValueCandidate) {
	if em == nil || em.Result == nil {
		return
	}
	for _, c := range cands {
		if c.FromID == "" || c.Name == "" {
			continue
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: c.FromID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.Name, IsResolved: false},
			Kind: basetypes.EdgeReferences, SourceFile: c.FilePath, Line: c.Line, SourceNode: c.Node,
			Origin: basetypes.OriginASTInferred, Vias: []string{basetypes.ViaCallbackCandidate},
			Meta: map[string]any{
				basetypes.MetaFnValueName: c.Name,
				basetypes.MetaRefContext:  basetypes.RefContextCallback,
			},
		}))
	}
}
