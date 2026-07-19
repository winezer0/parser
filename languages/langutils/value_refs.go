package langutils

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// CaptureValueRefCandidates 记录值引用候选读取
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

// IsDistinctiveConstName 判断常量名称是否有区分性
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

// FuncRange 行范围辅助类型，用于查找包含给定行号的函数
type FuncRange struct {
	ID        string
	StartLine int
	EndLine   int
}

// BuildFuncRanges 构建函数/方法行范围列表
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

// FindEnclosingFunc 查找包含给定行号的函数。
// 如果有多个函数包含该行（嵌套函数），返回范围最小的那个（最内层函数）。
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

// WalkNodes 通用前序遍历 tree-sitter 节点
func WalkNodes(n *sitter.Node, visit func(*sitter.Node)) {
	if n == nil {
		return
	}
	visit(n)
	for i := 0; i < int(n.NamedChildCount()); i++ {
		WalkNodes(n.NamedChild(i), visit)
	}
}

// walkNodes 内部版本，供 langutils 自身使用
func walkNodes(n *sitter.Node, visit func(*sitter.Node)) {
	WalkNodes(n, visit)
}

// buildFuncRanges 内部版本，供 langutils 自身使用
func buildFuncRanges(result *basetypes.ExtractionResult) []FuncRange {
	return BuildFuncRanges(result)
}

// findEnclosingFunc 内部版本，供 langutils 自身使用
func findEnclosingFunc(ranges []FuncRange, line int) string {
	return FindEnclosingFunc(ranges, line)
}
