package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitAxumEdges 扫描 Rust 源码中的 Axum 框架语义
func (h *RustHandler) emitAxumEdges(src []byte, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	hasAxumImport := false

	walkRustNodes(em.Root, func(n *sitter.Node) bool {
		if n.Type() == "use_declaration" || n.Type() == "use_as_clause" {
			text := n.Content(src)
			if strings.Contains(text, "axum") {
				hasAxumImport = true
				return false
			}
		}
		return true
	})
	if !hasAxumImport {
		return
	}
	walkRustNodes(em.Root, func(n *sitter.Node) bool {
		if n.Type() == "call_expression" {
			h.emitAxumRouteEdge(n, src, filePath, result, funcRanges)
		}
		return true
	})
}

// emitAxumRouteEdge 检测 `.route("/path", get(handler))` 调用
func (h *RustHandler) emitAxumRouteEdge(node *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []rustFuncRange) {
	methodName := ""
	if function := node.ChildByFieldName("function"); function != nil {
		methodName = function.Content(src)
		if strings.HasSuffix(methodName, ".route") || strings.HasSuffix(methodName, ".route_with") {
			methodName = methodName[strings.LastIndex(methodName, ".")+1:]
		}
	}
	if methodName != "route" && methodName != "route_with" {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() < 2 {
		return
	}
	path := extractRustStringArg(args.NamedChild(0), src)
	if path == "" {
		return
	}
	handler := extractRustHandlerArg(args.NamedChild(1), src)
	line := int(node.StartPoint().Row) + 1
	callerID := findEnclosingRustFunc(funcRanges, line)
	if callerID == "" {
		return
	}
	canonical, paramNames := basetypes.NormalizeRoutePath(path)
	contractID := basetypes.BuildContractID("http", "ANY", canonical)
	meta := map[string]any{
		basetypes.MetaVia:        "axum.route",
		basetypes.MetaRoutePath:  canonical,
		basetypes.MetaContractID: contractID,
	}
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	if handler != "" {
		meta[basetypes.MetaHandler] = handler
	}
	toNode := basetypes.ToNode{Name: methodName, Language: basetypes.LanguageRust, NodeKind: basetypes.KindMethod, IsResolved: false}
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, line)
	edge.Meta = meta
	result.AddEdge(edge)
	// 发射路由事件节点
	emitRustRouteEvent(canonical, "ANY", contractID, callerID, line, "axum", filePath, result)
}

// emitRustRouteEvent 发射 Rust 路由事件 KindEvent 节点
func emitRustRouteEvent(path, method, contractID, callerID string, line int, framework, filePath string, result *basetypes.ExtractionResult) {
	eventID := basetypes.ToNode{
		NodeKind: basetypes.KindEvent, Name: path,
		Method: method, FilePath: filePath, Language: basetypes.LanguageRust, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: eventID, Kind: basetypes.KindEvent, Name: path,
		FilePath: filePath, Language: basetypes.LanguageRust,
		StartLine: line, EndLine: line,
		Meta: map[string]any{
			basetypes.MetaEventKind:   "route",
			basetypes.MetaPath:        path,
			basetypes.MetaHTTPMethod:  method,
			basetypes.MetaFramework:   framework,
			basetypes.MetaContractID:  contractID,
		},
	})
	result.AddEdge(&basetypes.Edge{
		From: callerID, To: eventID, Kind: basetypes.EdgeEmits,
		SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
	})
}

// extractRustStringArg 提取 Rust 字符串字面量参数
func extractRustStringArg(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	text = strings.TrimSpace(text)
	if len(text) >= 2 && (text[0] == '"' && text[len(text)-1] == '"') {
		return text[1 : len(text)-1]
	}
	return ""
}

// extractRustHandlerArg 提取 handler 参数名
func extractRustHandlerArg(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "call_expression" {
		fn := node.ChildByFieldName("function")
		if fn != nil {
			return fn.Content(src)
		}
	}
	return node.Content(src)
}

// walkRustNodes 遍历 AST 所有子节点
func walkRustNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !visit(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkRustNodes(node.NamedChild(i), visit)
	}
}
