package php

import (
	"regexp"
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

type thinkphpGroupRange struct {
	start, end int
	prefix     string
}

var thinkphpGroupStartRe = regexp.MustCompile(`(?i)(?:\\?think(?:\\facade)?\\Route)::group\s*\(\s*['"]([^'"]+)['"]\s*,\s*function[^\{]*\{`)
var thinkphpClassHandlerRe = regexp.MustCompile(`(?i)([\\A-Za-z_][\\\w]*)::class\s*,\s*['"]([A-Za-z_]\w*)['"]`)

func (h *PhpHandler) emitThinkPHPRoutes(src []byte, filePath string, em *tsemitter.NodeEmitter, index *langutils.SyntaxNodeIndex) {
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)
	groups := thinkphpGroupRanges(src)
	for _, node := range index.Nodes("scoped_call_expression") {
		scope, method := phpParseScopedCall(node, src)
		if scope == "" || method == "" {
			continue
		}
		if _, ok := thinkphpRouteVerbs[method]; !ok {
			continue
		}
		if !phpIsThinkPHPScope(scope) {
			continue
		}
		args := phpCallArgs(node)
		line := int(node.StartPoint().Row) + 1
		prefix := thinkphpPrefixAt(groups, int(node.StartByte()))
		h.thinkphpEmitRouteEdges(node, args, src, filePath, line, em, funcRangeIndex, method, prefix)
	}
}

func phpIsThinkPHPScope(scope string) bool {
	s := strings.TrimLeft(scope, "\\")
	return s == "think\\Route" || s == "think\\facade\\Route" ||
		strings.HasPrefix(s, "think\\")
}

func (h *PhpHandler) thinkphpEmitRouteEdges(node *sitter.Node, args *sitter.Node, src []byte, filePath string, line int, em *tsemitter.NodeEmitter, funcRangeIndex *basetypes.FuncRangeIndex, method, prefix string) {
	if args == nil {
		return
	}
	handler := thinkphpRouteHandler(args, src)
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
	callerID := funcRangeIndex.FindEnclosingFunc(line)
	if callerID == "" {
		callerID = filePath
	}
	routePath := joinThinkPHPPath(prefix, phpExtractRoutePath(args, src))
	if method == "resource" || method == "rest" {
		for _, resourceAction := range []string{"index", "create", "store", "show", "edit", "update", "destroy"} {
			actionNode := basetypes.ToNode{TypeName: controller, Method: resourceAction, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
			meta := map[string]any{
				basetypes.MetaRouteMethod: method,
				basetypes.MetaRoutePath:   routePath,
				basetypes.MetaController:  controller,
			}
			edge := basetypes.MakeEdgeWithMeta(callerID, actionNode, basetypes.EdgeCalls, filePath, line, meta)
			edge.Via = basetypes.ViaThinkPHPRoute
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		thinkphpEmitResourceEvents(routePath, controller, callerID, line, em, h)
		return
	}
	if callerID != "" {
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
			for _, httpMethod := range thinkphpHTTPMethods(method, args, src) {
				h.emitPhpRouteEvent(httpMethod, routePath, callerID, line, basetypes.FrameworkThinkPHP, []string{controller + "." + action}, em)
			}
		}
	}
}

// thinkphpRouteHandler normalizes string, slash, and class-array controller handlers.
func thinkphpRouteHandler(args *sitter.Node, src []byte) string {
	if args == nil || args.NamedChildCount() < 2 {
		return ""
	}
	value := strings.TrimSpace(args.NamedChild(1).Content(src))
	value = strings.Trim(value, "'\" ")
	if match := thinkphpClassHandlerRe.FindStringSubmatch(value); len(match) == 3 {
		return strings.TrimLeft(match[1], "\\") + "@" + match[2]
	}
	if strings.Contains(value, "@") {
		return value
	}
	if index := strings.LastIndexByte(value, '/'); index > 0 && index < len(value)-1 {
		return value[:index] + "@" + value[index+1:]
	}
	if value != "" {
		return value
	}
	return thinkphpExtractBareController(args.NamedChild(1), src)
}

// thinkphpHTTPMethods expands generic rule and any declarations.
func thinkphpHTTPMethods(method string, args *sitter.Node, src []byte) []string {
	if method == "any" {
		return []string{"ANY"}
	}
	if method != "rule" || args == nil || args.NamedChildCount() < 3 {
		return []string{strings.ToUpper(method)}
	}
	value := strings.Trim(args.NamedChild(2).Content(src), "'\" ")
	var methods []string
	for _, item := range strings.Split(value, "|") {
		if item = strings.ToUpper(strings.TrimSpace(item)); item != "" {
			methods = append(methods, item)
		}
	}
	if len(methods) == 0 {
		return []string{"ANY"}
	}
	return methods
}

// joinThinkPHPPath combines a group prefix and child route path.
func joinThinkPHPPath(prefix, path string) string {
	if prefix == "" {
		return path
	}
	return strings.Trim(prefix, "/") + "/" + strings.TrimLeft(path, "/")
}

// thinkphpGroupRanges finds closure bodies and preserves nested group prefixes.
func thinkphpGroupRanges(src []byte) []thinkphpGroupRange {
	text := string(src)
	var ranges []thinkphpGroupRange
	for _, match := range thinkphpGroupStartRe.FindAllStringSubmatchIndex(text, -1) {
		depth, end := 1, len(text)
		for index := match[1]; index < len(text); index++ {
			switch text[index] {
			case '{':
				depth++
			case '}':
				depth--
			}
			if depth == 0 {
				end = index
				break
			}
		}
		ranges = append(ranges, thinkphpGroupRange{start: match[1], end: end, prefix: text[match[2]:match[3]]})
	}
	return ranges
}

// thinkphpPrefixAt returns ordered prefixes containing one route call.
func thinkphpPrefixAt(groups []thinkphpGroupRange, offset int) string {
	prefix := ""
	for _, group := range groups {
		if offset >= group.start && offset < group.end {
			prefix = joinThinkPHPPath(prefix, group.prefix)
		}
	}
	return prefix
}

// thinkphpEmitResourceEvents expands conventional resource actions into HTTP events.
func thinkphpEmitResourceEvents(path, controller, callerID string, line int, em *tsemitter.NodeEmitter, h *PhpHandler) {
	routes := []struct{ method, suffix, action string }{{"GET", "", "index"}, {"GET", "/create", "create"}, {"POST", "", "store"}, {"GET", "/:id", "show"}, {"GET", "/:id/edit", "edit"}, {"PUT", "/:id", "update"}, {"DELETE", "/:id", "destroy"}}
	for _, route := range routes {
		h.emitPhpRouteEvent(route.method, strings.TrimRight(path, "/")+route.suffix, callerID, line, basetypes.FrameworkThinkPHP, []string{controller + "." + route.action}, em)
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
