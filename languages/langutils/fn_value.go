package langutils

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// FnValueCandidate function value reference candidate
type FnValueCandidate struct {
	FromID   string
	Name     string
	FilePath string
	Line     int
}

// CaptureFnValueCandidates records functions as candidates for value references
func CaptureFnValueCandidates(result *basetypes.ExtractionResult, root *sitter.Node, filePath string, src []byte, pc *basetypes.ParserContext) {
	if root == nil || result == nil {
		return
	}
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
		if fromID == "" {
			return
		}
		key := fromID + "\x00" + name
		if seen[key] {
			return
		}
		seen[key] = true
		cands = append(cands, FnValueCandidate{FromID: fromID, Name: name, FilePath: filePath, Line: line})
	})
	EmitFnValueCandidates(result, cands, pc)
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
func EmitFnValueCandidates(result *basetypes.ExtractionResult, cands []FnValueCandidate, pc *basetypes.ParserContext) {
	for _, c := range cands {
		if c.FromID == "" || c.Name == "" {
			continue
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.Name, IsResolved: false}
		edge := &basetypes.Edge{
			From:       c.FromID,
			To:         basetypes.ToNodeIDWithContext(toNode, pc),
			Kind:       basetypes.EdgeReferences,
			SourceFile: c.FilePath,
			Line:       c.Line,
			Origin:     basetypes.OriginASTInferred,
			Vias:       []string{basetypes.ViaCallbackCandidate},
			Meta: map[string]any{
				basetypes.MetaFnValueName: c.Name,
				basetypes.MetaRefContext:  basetypes.RefContextCallback,
			},
		}
		result.AddEdge(edge)
	}
}
