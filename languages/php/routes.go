package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// laravelRouteVerbs is the list of HTTP method names supported by Laravel.
var laravelRouteVerbs = map[string]struct{}{
	"get": {}, "post": {}, "put": {}, "patch": {}, "delete": {}, "options": {},
	"any": {}, "match": {}, "resource": {}, "apiResource": {},
	"group": {}, "redirect": {}, "permanentRedirect": {}, "view": {},
}

// emitLaravelRoutes scans Laravel route definitions in source code and emits call edges.
func (h *PhpHandler) emitLaravelRoutes(src []byte, filePath string, em *tsemitter.NodeEmitter, index *langutils.SyntaxNodeIndex) {
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)
	for _, node := range index.Nodes("scoped_call_expression") {
		if phpHasScopedCallAncestor(node) {
			continue
		}
		scope, method := phpParseScopedCall(node, src)
		if scope == "" || method == "" {
			continue
		}
		if _, ok := laravelRouteVerbs[method]; !ok && method != "match" {
			continue
		}
		if !phpIsLaravelRouteScope(scope) {
			continue
		}
		args := phpCallArgs(node)
		line := int(node.StartPoint().Row) + 1
		h.phpEmitRouteEdges(node, args, src, filePath, line, em, funcRangeIndex, method)
	}
}

// phpHasScopedCallAncestor reports whether a scoped call is nested inside another call.
func phpHasScopedCallAncestor(node *sitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "scoped_call_expression" {
			return true
		}
	}
	return false
}

// phpParseScopedCall parses Route::get(...) and returns (scope, method).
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

// phpIsLaravelRouteScope checks whether the scope is related to Laravel routes.
func phpIsLaravelRouteScope(scope string) bool {
	return strings.TrimLeft(scope, "\\") == "Route"
}

// phpEmitRouteEdges parses controller@method from route definitions and emits call edges.
func (h *PhpHandler) phpEmitRouteEdges(node *sitter.Node, args *sitter.Node, src []byte, filePath string, line int, em *tsemitter.NodeEmitter, funcRangeIndex *basetypes.FuncRangeIndex, method string) {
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
	callerID := funcRangeIndex.FindEnclosingFunc(line)
	routeMethod := method
	if callerID == "" {
		callerID = filePath
	}
	if routeMethod == "resource" || routeMethod == "apiResource" {
		routePath := phpExtractRoutePath(args, src)
		for _, resourceAction := range []string{"index", "create", "store", "show", "edit", "update", "destroy"} {
			actionNode := basetypes.ToNode{TypeName: controller, Method: resourceAction, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
			meta := map[string]any{
				basetypes.MetaRouteMethod: method,
				basetypes.MetaRoutePath:   routePath,
				basetypes.MetaController:  controller,
			}
			edge := basetypes.MakeEdgeWithMeta(callerID, actionNode, basetypes.EdgeCalls, filePath, line, meta)
			edge.Via = basetypes.ViaLaravelRoute
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		// Emit resource route events.
		if routePath != "" {
			h.emitPhpRouteEvent(routeMethod, routePath, callerID, line, basetypes.FrameworkLaravel,
				[]string{"index", "create", "store", "show", "edit", "update", "destroy"}, em)
		}
		return
	}
	if callerID != "" {
		routePath := phpExtractRoutePath(args, src)
		meta := map[string]any{
			basetypes.MetaRouteMethod: routeMethod,
			basetypes.MetaRoutePath:   routePath,
			basetypes.MetaController:  controller,
			basetypes.MetaAction:      action,
		}
		edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, line, meta)
		edge.Via = basetypes.ViaLaravelRoute
		em.Result.AddEdge(em.PrepareEdge(edge))

		// Emit route event nodes.
		if routePath != "" {
			h.emitPhpRouteEvent(routeMethod, routePath, callerID, line, basetypes.FrameworkLaravel, []string{action}, em)
		}
	}
}

// phpExtractRouteHandler extracts the controller@method string from arguments.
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

// emitPhpRouteEvent emits a PHP route event node (KindEvent).
func (h *PhpHandler) emitPhpRouteEvent(method, rawPath, callerID string, line int, framework string, handlers []string, em *tsemitter.NodeEmitter) {
	canonical, paramNames := graphrelations.NormalizeRoutePath(rawPath)
	contractID := graphrelations.BuildContractID("http", strings.ToUpper(method), canonical)

	meta := map[string]any{
		basetypes.MetaEventKind:  basetypes.EventKindRoute,
		basetypes.MetaPath:       canonical,
		basetypes.MetaHTTPMethod: strings.ToUpper(method),
		basetypes.MetaFramework:  framework,
		basetypes.MetaContractID: contractID,
	}
	if len(handlers) > 0 {
		meta[basetypes.MetaRouteHandlers] = handlers
	}
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	node := &basetypes.Node{
		Kind:      basetypes.KindEvent,
		Name:      canonical,
		FilePath:  em.FilePath,
		Language:  basetypes.LanguagePHP,
		StartLine: line,
		EndLine:   line,
		Meta:      meta,
	}
	em.PrepareNode(node)
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: callerID, To: node.ID, Kind: basetypes.EdgeEmits,
		SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// phpExtractRoutePath extracts the path string from a route call.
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
