package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKtorEdges 扫描 Kotlin 源码中的 Ktor 框架语义并发射关联边
func (h *KtHandler) emitKtorEdges(src []byte, em *basetypes.NodeEmitter) {
	root := em.Root
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildFuncRanges(result)
	walkKtorNodes(root, func(node *sitter.Node) bool {
		if node.Type() == "call_expression" {
			h.emitKtorRouteCall(node, src, filePath, result, funcRanges)
		}
		return true
	})
}

// walkKtorNodes 遍历 AST 所有子节点（含未命名节点，以覆盖 Kotlin function_body）
func walkKtorNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !visit(node) {
		return
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		walkKtorNodes(node.Child(i), visit)
	}
}

// ktorHTTPMethods 是 Ktor 支持的 HTTP 方法名列表
var ktorHTTPMethods = map[string]string{
	"get":     "GET",
	"post":    "POST",
	"put":     "PUT",
	"delete":  "DELETE",
	"patch":   "PATCH",
	"head":    "HEAD",
	"options": "OPTIONS",
}

// emitKtorRouteCall 检测 Ktor 路由调用并发射边
func (h *KtHandler) emitKtorRouteCall(node *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []funcRange) {
	if node == nil {
		return
	}
	methodName := ""
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "simple_identifier" && methodName == "" {
			methodName = c.Content(src)
		}
	}
	if methodName == "" {
		return
	}
	httpMethod, isRoute := ktorHTTPMethods[methodName]
	if !isRoute {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	routePath := extractKtorRoutePath(args, src)
	line := int(node.StartPoint().Row) + 1
	callerID := findEnclosingFunc(funcRanges, line)
	if callerID == "" {
		return
	}
	toNode := basetypes.ToNode{Name: methodName, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindMethod, IsResolved: false}
	meta := map[string]any{
		basetypes.MetaVia:        "ktor.route",
		basetypes.MetaHTTPMethod: httpMethod,
		basetypes.MetaRoutePath:  routePath,
		basetypes.MetaHandler:    methodName,
	}
	edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, line, meta)
	result.AddEdge(edge)
	// 发射路由事件节点
	if routePath != "" {
		emitKotlinRouteEvent(routePath, httpMethod, callerID, line, "ktor", filePath, result)
	}
}

// extractKtorRoutePath 从 Ktor 路由调用的参数中提取路径
func extractKtorRoutePath(args *sitter.Node, src []byte) string {
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		if arg.Type() == "string" || arg.Type() == "string_literal" {
			for j := 0; j < int(arg.NamedChildCount()); j++ {
				frag := arg.NamedChild(j)
				if frag != nil {
					text := strings.TrimSpace(frag.Content(src))
					if text != "" {
						return text
					}
				}
			}
			return strings.TrimSpace(arg.Content(src))
		}
	}
	return ""
}
