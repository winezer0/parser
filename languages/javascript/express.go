package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

var expressRouteMethods = map[string]bool{
	"get": true, "post": true, "put": true, "delete": true,
	"patch": true, "options": true, "head": true, "all": true,
	"route": true,
}

type expressRouteEvent struct {
	method string
	path   string
	line   int
}

func detectJSRouteExpr(callExpr *sitter.Node, src []byte) (string, bool) {
	fn := callExpr.ChildByFieldName("function")
	if fn == nil || fn.Type() != "member_expression" {
		return "", false
	}
	prop := fn.ChildByFieldName("property")
	if prop == nil {
		return "", false
	}
	method := prop.Content(src)
	if !expressRouteMethods[method] {
		return "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() == 0 {
		return "", false
	}
	firstArg := args.NamedChild(0)
	if firstArg == nil {
		return "", false
	}
	if firstArg.Type() != "string" && firstArg.Type() != "template_string" {
		return "", false
	}
	path := strings.Trim(firstArg.Content(src), "\"'`")
	if path == "" || !strings.HasPrefix(path, "/") {
		return "", false
	}
	return path, true
}

func detectJSExpressRoutes(root *sitter.Node, src []byte) []expressRouteEvent {
	var events []expressRouteEvent
	walkJSNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "call_expression" {
			return true
		}
		path, ok := detectJSRouteExpr(n, src)
		if !ok {
			return true
		}
		fn := n.ChildByFieldName("function")
		prop := fn.ChildByFieldName("property")
		method := prop.Content(src)
		events = append(events, expressRouteEvent{
			method: method,
			path:   path,
			line:   int(n.StartPoint().Row) + 1,
		})
		return true
	})
	return events
}

func (h *JSHandler) emitJSExpressRoutes(events []expressRouteEvent, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		routeID := basetypes.MakeToNodeEVENT("express", e.method+":"+e.path).ToNodeID()
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		routeNode := &basetypes.Node{
			ID:        routeID,
			Kind:      basetypes.KindEvent,
			Name:      e.method + " " + e.path,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguageJavaScript,
			StartLine: e.line,
			StartCol:  0,
			EndLine:   e.line,
			EndCol:    0,
			Meta: map[string]any{
				basetypes.MetaEventKind:  "route",
				basetypes.MetaPath:       e.path,
				basetypes.MetaHTTPMethod: e.method,
				basetypes.MetaFramework:  "express",
			},
		}
		em.Result.AddNode(routeNode)
		edge := &basetypes.Edge{
			From:       em.FileID,
			To:         routeNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(edge)
	}
}

func (h *JSHandler) mineJSExpressRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	events := detectJSExpressRoutes(root, src)
	h.emitJSExpressRoutes(events, em)
}
