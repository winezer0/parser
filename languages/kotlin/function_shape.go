package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKotlinFunctionShapeSubGraph 发射 Kotlin 函数签名的子图节点和边：
//   - KindParam 节点 + EdgeParamOf + EdgeTypedAs（形参）
//   - EdgeReturns（返回值类型）
//
// 与 emitKotlinFunctionShape（元数据填充）独立运行
func (h *KtHandler) emitKotlinFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult) {
	if declNode == nil {
		return
	}
	params := kotlinParamNames(declNode, src)
	if len(params) == 0 {
		return
	}
	pos := 0
	for _, name := range params {
		paramID := basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: filePath, StartLine: declLine, IsResolved: false}.ToNodeID()
		startLine := declLine
		paramNode := &basetypes.Node{
			ID:        paramID,
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			StartCol:  int(declNode.StartPoint().Column),
			EndLine:   startLine,
			EndCol:    int(declNode.StartPoint().Column) + len(name),
			Language:  basetypes.LanguageKotlin,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
		}
		result.AddNode(paramNode)
		edgeParamOf := &basetypes.Edge{
			From:       paramID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(edgeParamOf)
		// 提取参数类型并发射 typed_as 边
		typeName := kotlinParamType(declNode, name, src)
		if typeName != "" {
			edgeTypedAs := &basetypes.Edge{
				From:       paramID,
				To:         basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: typeName, IsResolved: false}.ToNodeID(),
				Kind:       basetypes.EdgeTypedAs,
				SourceFile: filePath,
				Line:       startLine,
				Origin:     basetypes.OriginASTInferred,
			}
			result.AddEdge(edgeTypedAs)
		}
		pos++
	}
	// 发射返回类型边
	if ret := kotlinReturnType(declNode, src); ret != "" {
		edgeReturns := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: ret, IsResolved: false}.ToNodeID(),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       declLine,
			Origin:     basetypes.OriginASTInferred,
		}
		result.AddEdge(edgeReturns)
	}
}

// kotlinParamType 提取指定参数名的类型
func kotlinParamType(declNode *sitter.Node, paramName string, src []byte) string {
	text := strings.TrimSpace(declNode.Content(src))
	start := strings.Index(text, "(")
	end := strings.Index(text, ")")
	if start < 0 || end <= start {
		return ""
	}
	body := strings.TrimSpace(text[start+1 : end])
	if body == "" {
		return ""
	}
	parts := strings.Split(body, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		fields := strings.SplitN(part, ":", 2)
		if len(fields) != 2 {
			continue
		}
		name := strings.TrimSpace(fields[0])
		if name == paramName {
			return strings.TrimSpace(fields[1])
		}
	}
	return ""
}

// emitKotlinFunctionShape 提取 Kotlin 函数参数与返回类型元数据。
func (h *KtHandler) emitKotlinFunctionShape(node *sitter.Node, src []byte, target *basetypes.Node) {
	if node == nil || target == nil {
		return
	}
	meta := target.Meta
	if meta == nil {
		meta = map[string]any{}
		target.Meta = meta
	}
	if params := kotlinParamNames(node, src); len(params) > 0 {
		meta["params"] = params
	}
	target.ArgCount = kotlinArgCount(node, src)
	if ret := kotlinReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

func kotlinArgCount(node *sitter.Node, src []byte) *int {
	if node == nil {
		return nil
	}
	if paramsNode := kotlinFindChild(node, "function_value_parameters"); paramsNode != nil {
		return langutils.CountNamedChildren(paramsNode)
	}
	return kotlinArgCountFromText(node, src)
}

func kotlinArgCountFromText(node *sitter.Node, src []byte) *int {
	params := kotlinParamNames(node, src)
	if len(params) == 0 {
		zero := 0
		text := strings.TrimSpace(node.Content(src))
		if strings.Contains(text, "()") {
			return &zero
		}
		return nil
	}
	count := len(params)
	return &count
}

func kotlinParamNames(node *sitter.Node, src []byte) []string {
	text := strings.TrimSpace(node.Content(src))
	start := strings.Index(text, "(")
	end := strings.Index(text, ")")
	if start < 0 || end <= start {
		return nil
	}
	body := strings.TrimSpace(text[start+1 : end])
	if body == "" {
		return nil
	}
	parts := strings.Split(body, ",")
	params := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		fields := strings.Split(part, ":")
		name := strings.TrimSpace(fields[0])
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func kotlinReturnType(node *sitter.Node, src []byte) string {
	text := strings.TrimSpace(node.Content(src))
	closeIdx := strings.Index(text, ")")
	if closeIdx < 0 {
		return ""
	}
	rest := strings.TrimSpace(text[closeIdx+1:])
	if !strings.HasPrefix(rest, ":") {
		return ""
	}
	rest = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
	for _, sep := range []string{"{", "="} {
		if idx := strings.Index(rest, sep); idx >= 0 {
			rest = rest[:idx]
		}
	}
	return strings.TrimSpace(rest)
}
