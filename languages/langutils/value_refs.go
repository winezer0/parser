package langutils

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// CaptureValueRefCandidates records candidate value-reference reads.
func CaptureValueRefCandidates(result *basetypes.ExtractionResult, root *sitter.Node, filePath string, src []byte, pc *basetypes.ParserContext) {
	if root == nil || result == nil {
		return
	}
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
	funcRanges := buildFuncRanges(result)
	if len(funcRanges) == 0 {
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
		fromID := findEnclosingFunc(funcRanges, line)
		if fromID == "" || fromID == filePath {
			return
		}
		key := fromID + "\x00" + name
		if seen[key] {
			return
		}
		seen[key] = true
		toNode := basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: name, IsResolved: false}
		edge := &basetypes.Edge{
			From: fromID, To: basetypes.ToNodeIDWithContext(toNode, pc), Kind: basetypes.EdgeReads,
			SourceFile: filePath, Line: line, Origin: basetypes.OriginSpeculative,
			Via:  basetypes.ViaValueRefCandidate,
			Meta: map[string]any{basetypes.MetaName: name},
		}
		result.AddEdge(edge)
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

// FuncRange is a line-range helper type used to find the function containing a given line number.
type FuncRange struct {
	ID        string
	StartLine int
	EndLine   int
}

// BuildFuncRanges builds a list of function/method line ranges.
func BuildFuncRanges(result *basetypes.ExtractionResult) []FuncRange {
	var ranges []FuncRange
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction || n.Kind == basetypes.KindMethod {
			ranges = append(ranges, FuncRange{
				ID: n.ID, StartLine: n.StartLine, EndLine: n.EndLine,
			})
		}
	}
	return ranges
}

// FindEnclosingFunc finds the function containing the given line number.
// If multiple functions contain the line (nested functions), it returns the one with the smallest range (the innermost function).
func FindEnclosingFunc(ranges []FuncRange, line int) string {
	var bestID string
	bestSize := int(^uint(0) >> 1) // MaxInt
	for _, r := range ranges {
		if line >= r.StartLine && line <= r.EndLine {
			size := r.EndLine - r.StartLine
			if size < bestSize {
				bestSize = size
				bestID = r.ID
			}
		}
	}
	return bestID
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

// buildFuncRanges is the internal version for langutils use.
func buildFuncRanges(result *basetypes.ExtractionResult) []FuncRange {
	return BuildFuncRanges(result)
}

// findEnclosingFunc is the internal version for langutils use.
func findEnclosingFunc(ranges []FuncRange, line int) string {
	return FindEnclosingFunc(ranges, line)
}
