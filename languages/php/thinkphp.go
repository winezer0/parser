package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

var thinkphpRouteVerbs = map[string]struct{}{
	"get": {}, "post": {}, "put": {}, "patch": {}, "delete": {}, "options": {},
	"any": {}, "rule": {}, "rest": {}, "group": {}, "resource": {},
}

func emitThinkPHPRoutes(root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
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
			if _, ok := thinkphpRouteVerbs[method]; !ok {
				return
			}
			if !phpIsThinkPHPScope(scope) {
				return
			}
			args := phpCallArgs(node)
			line := int(node.StartPoint().Row) + 1
			thinkphpEmitRouteEdges(node, args, src, filePath, line, result, funcRanges, method)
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

func thinkphpEmitRouteEdges(node *sitter.Node, args *sitter.Node, src []byte, filePath string, line int, result *basetypes.ExtractionResult, funcRanges []langutils2.FuncRange, method string) {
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
	// 对于裸类名（无 @action）的资源路由，尝试从标识符参数提取控制器名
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
	toNode := langutils2.BuildMemberToNode(controller, action, basetypes.LanguagePHP)
	toNode.NodeKind = basetypes.KindMethod
	callerID := langutils2.FindEnclosingFunc(funcRanges, line)
	if callerID == "" {
		callerID = filePath
	}
	if method == "resource" || method == "rest" {
		for _, resourceAction := range []string{"index", "create", "store", "show", "edit", "update", "destroy"} {
			actionNode := langutils2.BuildMemberToNode(controller, resourceAction, basetypes.LanguagePHP)
			actionNode.NodeKind = basetypes.KindMethod
			result.Edges = append(result.Edges, basetypes.MakeEdgeWithMeta(
				basetypes.NodeString(callerID), actionNode, basetypes.EdgeCalls, filePath, line,
				map[string]any{
					"via":                     "thinkphp.route",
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
				"via":                     "thinkphp.route",
				basetypes.MetaRouteMethod: method,
				basetypes.MetaRoutePath:   phpExtractRoutePath(args, src),
				"controller":              controller,
				"action":                  action,
			},
		))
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
