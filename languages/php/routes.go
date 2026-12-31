package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/functions"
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
func (h *PhpHandler) emitLaravelRoutes(src []byte, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts, bodies *functions.FunctionBodyIndex) {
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
		if !phpIsLaravelRouteScope(scope, em.Result.ImportBindingFacts) {
			continue
		}
		args := phpCallArgs(node)
		line := int(node.StartPoint().Row) + 1
		h.phpEmitRouteEdges(node, args, src, line, em, bodies, method)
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
	scopeNode := node.ChildByFieldName("scope")
	nameNode := node.ChildByFieldName("name")
	if scopeNode == nil || nameNode == nil {
		return "", ""
	}
	scope = scopeNode.Content(src)
	method = nameNode.Content(src)
	return
}

// phpIsLaravelRouteScope checks whether the scope is related to Laravel routes.
func phpIsLaravelRouteScope(scope string, imports []basetypes.ImportBindingFact) bool {
	resolved := phpImportedAttributeName(scope, imports)
	return resolved == "Route" || resolved == "Illuminate\\Support\\Facades\\Route"
}

// phpEmitRouteEdges parses controller@method from route definitions and emits call edges.
func (h *PhpHandler) phpEmitRouteEdges(node *sitter.Node, args *sitter.Node, src []byte, line int, em *tsemitter.NodeEmitter, bodies *functions.FunctionBodyIndex, method string) {
	if args == nil {
		return
	}
	methods := []string{method}
	pathIndex, handlerIndex := 0, 1
	if method == "match" {
		if args.NamedChildCount() < 3 {
			return
		}
		methodArg := args.NamedChild(0)
		if methodArg == nil || methodArg.NamedChildCount() != 1 {
			return
		}
		methods = phpSymfonyRouteMethods(methodArg.NamedChild(0), src)
		pathIndex, handlerIndex = 1, 2
	}
	if len(methods) == 0 || int(args.NamedChildCount()) <= handlerIndex {
		return
	}
	handler := phpExtractRouteHandler(args.NamedChild(handlerIndex), src)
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
	resolvedController := phpImportedAttributeName(controller, em.Result.ImportBindingFacts)
	handlerPrefix := strings.TrimPrefix(resolvedController, "\\") + "."
	handlerName := handlerPrefix + action
	callerID := bodies.FindEnclosingFuncAtByte(node.StartByte())
	if method == "resource" || method == "apiResource" {
		routePath := phpExtractRoutePath(args, src)
		// Emit resource route events.
		if routePath != "" {
			resourceHandlers := []string{"index", "create", "store", "show", "edit", "update", "destroy"}
			for i := range resourceHandlers {
				resourceHandlers[i] = handlerPrefix + resourceHandlers[i]
			}
			h.emitPhpRouteEvent(method, routePath, callerID, line, basetypes.FrameworkLaravel,
				resourceHandlers, em)
		}
		return
	}
	routePath := phpExtractRoutePathAt(args, src, pathIndex)
	for _, routeMethod := range methods {
		if routePath != "" {
			route := h.emitPhpRouteEvent(routeMethod, routePath, callerID, line, basetypes.FrameworkLaravel, []string{handlerName}, em)
			applyLaravelRouteMiddleware(route, node, src, em.Result.ImportBindingFacts)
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
		return phpExtractRouteArrayHandler(arg, src)
	}
	return ""
}

// phpExtractRouteArrayHandler reads [Controller::class, 'method'] without guessing.
func phpExtractRouteArrayHandler(array *sitter.Node, src []byte) string {
	if array == nil || array.NamedChildCount() != 2 {
		return ""
	}
	controller := array.NamedChild(0)
	action := array.NamedChild(1)
	if controller == nil || action == nil || controller.Type() != "array_element_initializer" || action.Type() != "array_element_initializer" || controller.NamedChildCount() != 1 || action.NamedChildCount() != 1 {
		return ""
	}
	classNode := controller.NamedChild(0)
	if classNode == nil || classNode.Type() != "class_constant_access_expression" {
		return ""
	}
	classText := strings.TrimSpace(classNode.Content(src))
	if !strings.HasSuffix(classText, "::class") {
		return ""
	}
	method := phpExtractRouteHandler(action.NamedChild(0), src)
	if method == "" {
		return ""
	}
	return strings.TrimSuffix(classText, "::class") + "@" + method
}

// emitPhpRouteEvent emits a PHP route event node (KindEvent).
func (h *PhpHandler) emitPhpRouteEvent(method, rawPath, callerID string, line int, framework string, handlers []string, em *tsemitter.NodeEmitter) *basetypes.Node {
	ownerID, ok := graphrelations.NormalizeRouteOwnerID(em.Result, callerID)
	if !ok {
		ownerID = em.FileID
	}
	callerID = ownerID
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
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID:   em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: contractID, FilePath: em.FilePath, StartLine: line, IsResolved: true}),
		Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath,
		Language: basetypes.LanguagePHP, StartLine: line, EndLine: line, Meta: meta,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: callerID, To: node.IdentityTarget(), Kind: basetypes.EdgeEmits,
		SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
	}))
	return node
}

// phpExtractRoutePath extracts the path string from a route call.
func phpExtractRoutePath(args *sitter.Node, src []byte) string {
	return phpExtractRoutePathAt(args, src, 0)
}

// phpExtractRoutePathAt reads one literal path argument at a known slot.
func phpExtractRoutePathAt(args *sitter.Node, src []byte, index int) string {
	if args == nil || index < 0 || index >= int(args.NamedChildCount()) {
		return ""
	}
	arg := args.NamedChild(index)
	if arg == nil || arg.Type() != "argument" || arg.NamedChildCount() != 1 {
		return ""
	}
	inner := arg.NamedChild(0)
	if inner == nil || inner.Type() != "string" || inner.NamedChildCount() != 1 || inner.NamedChild(0).Type() != "string_content" {
		return ""
	}
	return phpExtractStringContent(inner, src)
}
