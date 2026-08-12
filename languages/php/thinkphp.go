package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var thinkphpRouteVerbs = map[string]struct{}{
	"get": {}, "post": {}, "put": {}, "patch": {}, "delete": {}, "options": {},
	"any": {}, "rule": {}, "rest": {}, "group": {}, "resource": {},
}

func (h *PhpHandler) emitThinkPHPRoutes(src []byte, filePath string, em *tsemitter.NodeEmitter) {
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
			if _, ok := thinkphpRouteVerbs[method]; !ok {
				return
			}
			if !phpIsThinkPHPScope(scope) {
				return
			}
			args := phpCallArgs(node)
			line := int(node.StartPoint().Row) + 1
			h.thinkphpEmitRouteEdges(node, args, src, filePath, line, em, funcRanges, method)
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
}

func phpIsThinkPHPScope(scope string) bool {
	s := strings.TrimLeft(scope, "\\")
	return s == "think\\Route" || s == "think\\facade\\Route" ||
		strings.HasPrefix(s, "think\\")
}

func (h *PhpHandler) thinkphpEmitRouteEdges(node *sitter.Node, args *sitter.Node, src []byte, filePath string, line int, em *tsemitter.NodeEmitter, funcRanges []langutils.FuncRange, method string) {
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
	// For resource routes with a bare class name (without @action), try to extract the controller name from the identifier argument.
	if handler == "" {
		for i := 0; i < int(args.NamedChildCount()); i++ {
			arg := args.NamedChild(i)
			if arg == nil || i == 0 {
				continue
			}
			handler = thinkphpExtractBareController(arg, src)
			if handler != "" {
				break
			}
		}
	}
	if handler == "" {
		return
	}
	parts := strings.SplitN(handler, "@", 2)
	controller := strings.TrimSpace(parts[0])
	if controller == "" {
		return
	}
	action := "handle"
	if len(parts) == 2 {
		action = parts[1]
	}
	toNode := basetypes.ToNode{TypeName: controller, Method: action, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
	callerID := langutils.FindEnclosingFunc(funcRanges, line)
	if callerID == "" {
		callerID = filePath
	}
	if method == "resource" || method == "rest" {
		for _, resourceAction := range []string{"index", "create", "store", "show", "edit", "update", "destroy"} {
			actionNode := basetypes.ToNode{TypeName: controller, Method: resourceAction, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
			meta := map[string]any{
				basetypes.MetaRouteMethod: method,
				basetypes.MetaRoutePath:   phpExtractRoutePath(args, src),
				basetypes.MetaController:  controller,
			}
			edge := basetypes.MakeEdgeWithMeta(callerID, actionNode, basetypes.EdgeCalls, filePath, line, meta)
			edge.Via = basetypes.ViaThinkPHPRoute
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		return
	}
	if callerID != "" {
		routePath := phpExtractRoutePath(args, src)
		meta := map[string]any{
			basetypes.MetaRouteMethod: method,
			basetypes.MetaRoutePath:   routePath,
			basetypes.MetaController:  controller,
			basetypes.MetaAction:      action,
		}
		edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, line, meta)
		edge.Via = basetypes.ViaThinkPHPRoute
		em.Result.AddEdge(em.PrepareEdge(edge))
		if routePath != "" {
			h.emitPhpRouteEvent(method, routePath, callerID, line, basetypes.FrameworkThinkPHP, []string{action}, em)
		}
	}
}

func thinkphpExtractBareController(arg *sitter.Node, src []byte) string {
	if arg == nil {
		return ""
	}
	switch arg.Type() {
	case "argument":
		if arg.NamedChildCount() > 0 {
			return thinkphpExtractBareController(arg.NamedChild(0), src)
		}
	case "name", "simple_identifier", "qualified_name":
		return arg.Content(src)
	}
	return ""
}
