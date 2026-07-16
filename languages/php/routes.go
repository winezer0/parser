package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// laravelRouteVerbs 是 Laravel 支持的 HTTP 方法名列表
var laravelRouteVerbs = map[string]struct{}{
	"get": {}, "post": {}, "put": {}, "patch": {}, "delete": {}, "options": {},
	"any": {}, "match": {}, "resource": {}, "apiResource": {},
	"group": {}, "redirect": {}, "permanentRedirect": {}, "view": {},
}

// emitLaravelRoutes 扫描源码中的 Laravel 路由定义并发射调用边
func (h *PhpHandler) emitLaravelRoutes(src []byte, filePath string, em *basetypes.NodeEmitter) {
	root := em.Root
	funcRanges := langutils.BuildFuncRanges(em.Result)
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
			h.phpEmitRouteEdges(node, args, src, filePath, line, em, funcRanges, method)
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
func (h *PhpHandler) phpEmitRouteEdges(node *sitter.Node, args *sitter.Node, src []byte, filePath string, line int, em *basetypes.NodeEmitter, funcRanges []langutils.FuncRange, method string) {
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
	toNode := basetypes.ToNode{TypeName: controller, Method: action, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
	callerID := langutils.FindEnclosingFunc(funcRanges, line)
	routeMethod := method
	if callerID == "" {
		callerID = filePath
	}
	if routeMethod == "resource" || routeMethod == "apiResource" {
		routePath := phpExtractRoutePath(args, src)
		for _, resourceAction := range []string{"index", "create", "store", "show", "edit", "update", "destroy"} {
			actionNode := basetypes.ToNode{TypeName: controller, Method: resourceAction, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
			meta := map[string]any{
				basetypes.MetaVia:         "laravel.route",
				basetypes.MetaRouteMethod: method,
				basetypes.MetaRoutePath:   routePath,
				"controller":              controller,
			}
			edge := basetypes.MakeEdgeWithMeta(callerID, actionNode, basetypes.EdgeCalls, filePath, line, meta)
			em.AddEdgeObj(edge)
		}
		// 发射 resource 路由事件
		if routePath != "" {
			for range []string{"index", "create", "store", "show", "edit", "update", "destroy"} {
				h.emitPhpRouteEvent(routeMethod, routePath, callerID, line, "laravel", em)
			}
		}
		return
	}
	if callerID != "" {
		routePath := phpExtractRoutePath(args, src)
		meta := map[string]any{
			basetypes.MetaVia:         "laravel.route",
			basetypes.MetaRouteMethod: routeMethod,
			basetypes.MetaRoutePath:   routePath,
			"controller":              controller,
			"action":                  action,
		}
		edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, line, meta)
		em.AddEdgeObj(edge)

		// 发射路由事件节点
		if routePath != "" {
			h.emitPhpRouteEvent(routeMethod, routePath, callerID, line, "laravel", em)
		}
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

// emitPhpRouteEvent 发射 PHP 路由事件节点（KindEvent）
func (h *PhpHandler) emitPhpRouteEvent(method, rawPath, callerID string, line int, framework string, em *basetypes.NodeEmitter) {
	canonical, paramNames := basetypes.NormalizeRoutePath(rawPath)
	contractID := basetypes.BuildContractID("http", strings.ToUpper(method), canonical)

	eventID := basetypes.ToNode{
		NodeKind: basetypes.KindEvent, Name: canonical,
		Method: strings.ToUpper(method), FilePath: em.FilePath, Language: basetypes.LanguagePHP, IsResolved: true,
	}.ToNodeID()
	meta := map[string]any{
		basetypes.MetaEventKind:   "route",
		basetypes.MetaPath:        canonical,
		basetypes.MetaHTTPMethod:  strings.ToUpper(method),
		basetypes.MetaFramework:   framework,
		basetypes.MetaContractID:  contractID,
	}
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	node := &basetypes.Node{
		ID: eventID, Kind: basetypes.KindEvent, Name: canonical,
		FilePath: em.FilePath, Language: basetypes.LanguagePHP,
		StartLine: line, EndLine: line, Meta: meta,
	}
	em.AddNodeObj(node)
	em.AddEdgeObj(&basetypes.Edge{
		From: callerID, To: eventID, Kind: basetypes.EdgeEmits,
		SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
	})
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
