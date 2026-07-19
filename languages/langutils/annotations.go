package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// annotationArgsMaxLen caps the verbatim argument text stored on the
// edge. 200 chars covers route strings, dependency-injection tokens,
// and most decorator literals without bloating large response payloads.
const annotationArgsMaxLen = 200

// AnnotationNodeID 返回规范的合成注解节点 ID
// 对于（语言, 名称）对，相同的 ID 在每个应用注解的位置都会被重用
func AnnotationNodeID(lang, name string) string {
	return AnnotationNodeIDWithContext(lang, name, nil)
}

// AnnotationNodeIDWithContext 返回带 ParserContext 的规范注解节点 ID。
func AnnotationNodeIDWithContext(lang, name string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: lang, QualName: "annotation", IsResolved: false},
		pc,
	)
}

// EmitAnnotationEdge 追加一个合成注解节点（按 ID 幂等）以及从 fromID 到该节点的 EdgeAnnotated 边
// name 是注解的裸名称（无前导 @、#[ 或 [）
// args 是原始的内括号文本（例如 @Get("/users/:id") 的 "/users/:id"）——当注解无参数时传入 ""
// seen 在当前提取传递中对合成节点创建进行去重
func EmitAnnotationEdge(
	fromID, lang, name, args, filePath string,
	line int,
	result *basetypes.ExtractionResult,
	pc *basetypes.ParserContext,
	seen map[string]bool,
) {
	if name == "" || fromID == "" {
		return
	}
	annoID := AnnotationNodeIDWithContext(lang, name, pc)
	if !seen[annoID] {
		seen[annoID] = true
		node := &basetypes.Node{
			ID:        annoID,
			Kind:      basetypes.KindType,
			Name:      name,
			FilePath:  filePath,
			StartLine: line,
			EndLine:   line,
			Language:  lang,
			Meta: map[string]any{
				basetypes.MetaKind:      "annotation",
				basetypes.MetaSynthetic: true,
			},
		}
		basetypes.ApplyParserContextToNode(node, pc)
		result.AddNode(node)
	}
	edge := &basetypes.Edge{
		From:       fromID,
		To:         annoID,
		Kind:       basetypes.EdgeAnnotated,
		SourceFile: filePath,
		Line:       line,
		Origin:     basetypes.OriginASTResolved,
	}
	if trimmed := truncateAnnotationArgs(args); trimmed != "" {
		edge.Meta = map[string]any{basetypes.MetaArgs: trimmed}
	}
	basetypes.ApplyParserContextToEdge(edge, pc)
	result.AddEdge(edge)
}

// truncateAnnotationArgs 去除空白并限制参数文本长度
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
	return s[:cut] + "…"
}

// ExtractParenArgs 返回最外层平衡括号之间的子字符串
// 如果没有括号则返回 ""，结果不包含括号本身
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
