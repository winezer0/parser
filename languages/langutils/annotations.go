package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// annotationArgsMaxLen 限制注解参数元数据长度，避免大响应膨胀。
const annotationArgsMaxLen = 200

// AnnotationNodeIDWithContext 返回带 ParserContext 的规范注解节点 ID。
func AnnotationNodeIDWithContext(lang, name string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{
			NodeKind:   basetypes.KindType,
			Name:       name,
			Language:   lang,
			QualName:   "annotation",
			IsResolved: true,
		},
		pc,
	)
}

// EmitAnnotationEdge 追加合成注解节点和 fromID 到注解节点的 annotated 边。
func EmitAnnotationEdge(
	fromID, lang, name, args string,
	line int,
	em *basetypes.NodeEmitter,
	seen map[string]bool,
) {
	if name == "" || fromID == "" || em == nil || em.Result == nil {
		return
	}
	if seen == nil {
		seen = make(map[string]bool)
	}
	annoID := AnnotationNodeIDWithContext(lang, name, em.Context)
	if !seen[annoID] {
		seen[annoID] = true
		node := &basetypes.Node{
			ID:        annoID,
			Kind:      basetypes.KindType,
			Name:      name,
			FilePath:  em.FilePath,
			StartLine: line,
			EndLine:   line,
			Language:  lang,
			Meta: map[string]any{
				basetypes.MetaKind:      "annotation",
				basetypes.MetaSynthetic: true,
			},
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
	edge := &basetypes.Edge{
		From:       fromID,
		To:         annoID,
		Kind:       basetypes.EdgeAnnotated,
		SourceFile: em.FilePath,
		Line:       line,
		Origin:     basetypes.OriginASTResolved,
	}
	if trimmed := truncateAnnotationArgs(args); trimmed != "" {
		edge.Meta = map[string]any{basetypes.MetaArgs: trimmed}
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
}

func truncateAnnotationArgs(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if len(s) <= annotationArgsMaxLen {
		return s
	}
	cut := annotationArgsMaxLen
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "..."
}

// ExtractParenArgs 返回最外层平衡括号之间的子字符串。
func ExtractParenArgs(s string) string {
	open := strings.IndexByte(s, '(')
	if open < 0 {
		return ""
	}
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[open+1 : i]
			}
		}
	}
	return ""
}
