package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// laravelRouteVerbs 是 Laravel 支持的 HTTP 方法名列表
var laravelRouteVerbs = map[string]struct{}{
	"get": {}, "post": {}, "put": {}, "patch": {}, "delete": {}, "options": {},
	"any": {}, "match": {}, "resource": {}, "apiResource": {},
	"group": {}, "redirect": {}, "permanentRedirect": {}, "view": {},
}

// emitLaravelRoutes 扫描源码中的 Laravel 路由定义并发射调用边
func emitLaravelRoutes(root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	funcRanges := langutils2.BuildFuncRanges(result)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "scoped_call_expression" {
			scope, method := phpParseScopedCall(node, src)
			if scope == "" || method == "" {
				return
			}
			if _, ok := laravelRouteVerbs[method]; !ok && method != "match" {
				return
			}
			if !phpIsLaravelRouteScope(scope) {
				return
			}
			args := phpCallArgs(node)
			line := int(node.StartPoint().Row) + 1
			phpEmitRouteEdges(node, args, src, filePath, line, result, funcRanges, method)
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
}

// phpParseScopedCall 解析 Route::get(...) 返回 (scope, method)
func phpParseScopedCall(node *sitter.Node, src []byte) (scope, method string) {
	if node == nil {
		return "", ""
	}
	if scopeNode := node.ChildByFieldName("scope"); scopeNode != nil {
		scope = scopeNode.Content(src)
	}
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		method = nameNode.Content(src)
	}
	if scope != "" && method != "" {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		switch c.Type() {
		case "name", "qualified_name":
			if scope == "" {
				scope = c.Content(src)
			}
		case "simple_identifier":
			if method == "" {
				method = c.Content(src)
			}
		}
	}
	return
}

// phpIsLaravelRouteScope 判断作用域是否为 Laravel 路由相关
func phpIsLaravelRouteScope(scope string) bool {
	return strings.TrimLeft(scope, "\\") == "Route"
}

// phpEmitRouteEdges 解析路由定义中的控制器@方法并发射调用边
func phpEmitRouteEdges(node *sitter.Node, args *sitter.Node, src []byte, filePath string, line int, result *basetypes.ExtractionResult, funcRanges []langutils2.FuncRange, method string) {
	if args == nil {
		return
	}
	var handler string
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		if i == 0 {
			continue
		}
		handler = phpExtractRouteHandler(arg, src)
		if handler != "" {
			break
		}
	}
	if handler == "" {
		return
	}
	parts := strings.SplitN(handler, "@", 2)
	controller := parts[0]
	if controller == "" {
		return
	}
	action := "handle"
	if len(parts) == 2 {
		action = parts[1]
	}
	toNode := langutils2.BuildMemberToNode(controller, action, basetypes.LanguagePHP)
	toNode.NodeKind = basetypes.KindMethod
	callerID := langutils2.FindEnclosingFunc(funcRanges, line)
	routeMethod := method
	if callerID == "" {
		callerID = filePath
	}
	if routeMethod == "resource" || routeMethod == "apiResource" {
		for _, resourceAction := range []string{"index", "create", "store", "show", "edit", "update", "destroy"} {
			actionNode := langutils2.BuildMemberToNode(controller, resourceAction, basetypes.LanguagePHP)
			actionNode.NodeKind = basetypes.KindMethod
			result.Edges = append(result.Edges, basetypes.MakeEdgeWithMeta(
				basetypes.NodeString(callerID), actionNode, basetypes.EdgeCalls, filePath, line,
				map[string]any{
					"via":                     "laravel.route",
					basetypes.MetaRouteMethod: method,
					basetypes.MetaRoutePath:   phpExtractRoutePath(args, src),
					"controller":              controller,
				},
			))
		}
		return
	}
	if callerID != "" {
		result.Edges = append(result.Edges, basetypes.MakeEdgeWithMeta(
			basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, line,
			map[string]any{
				"via":                     "laravel.route",
				basetypes.MetaRouteMethod: routeMethod,
				basetypes.MetaRoutePath:   phpExtractRoutePath(args, src),
				"controller":              controller,
				"action":                  action,
			},
		))
	}
}

// phpExtractRouteHandler 从参数中提取控制器@方法字符串
func phpExtractRouteHandler(arg *sitter.Node, src []byte) string {
	if arg == nil {
		return ""
	}
	switch arg.Type() {
	case "argument":
		if arg.NamedChildCount() > 0 {
			return phpExtractRouteHandler(arg.NamedChild(0), src)
		}
	case "string":
		for i := 0; i < int(arg.NamedChildCount()); i++ {
			c := arg.NamedChild(i)
			if c != nil && c.Type() == "string_content" {
				return c.Content(src)
			}
		}
	case "array_creation_expression":
		for i := 0; i < int(arg.NamedChildCount()); i++ {
			el := arg.NamedChild(i)
			if el == nil {
				continue
			}
			if el.Type() == "array_element_initializer" {
				if el.NamedChildCount() > 0 {
					el = el.NamedChild(0)
				}
			}
			if h := phpExtractRouteHandler(el, src); h != "" {
				return h
			}
		}
	}
	return ""
}

// phpExtractRoutePath 从路由调用中提取路径字符串
func phpExtractRoutePath(args *sitter.Node, src []byte) string {
	if args == nil {
		return ""
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		if i > 0 {
			break
		}
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		switch arg.Type() {
		case "argument":
			if arg.NamedChildCount() > 0 {
				inner := arg.NamedChild(0)
				if inner != nil && inner.Type() == "string" {
					for j := 0; j < int(inner.NamedChildCount()); j++ {
						c := inner.NamedChild(j)
						if c != nil && c.Type() == "string_content" {
							return c.Content(src)
						}
					}
				}
			}
		}
		break
	}
	return ""
}
