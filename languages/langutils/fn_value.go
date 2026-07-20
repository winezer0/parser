package langutils

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// FnValueCandidate 函数值引用候选
type FnValueCandidate struct {
	FromID   string
	Name     string
	FilePath string
	Line     int
}

// CaptureFnValueCandidates 记录函数作为值引用的候选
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
	funcRanges := buildFuncRanges(result)
	if len(funcRanges) == 0 {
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
		fromID := findEnclosingFunc(funcRanges, line)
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

// EmitFnValueCandidates 追加占位引用边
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
			Via:        basetypes.ViaCallbackCandidate,
			Meta: map[string]any{
				basetypes.MetaFnValueName: c.Name,
			},
		}
		result.AddEdge(edge)
	}
}
