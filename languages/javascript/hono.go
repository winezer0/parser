package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

var honoRouteMethods = map[string]bool{
	"get": true, "post": true, "put": true, "delete": true,
	"patch": true, "options": true, "head": true, "all": true,
	"on": true, "route": true,
}

func detectJSHonoRoutes(root *sitter.Node, src []byte) []expressRouteEvent {
	var events []expressRouteEvent
	walkJSNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "call_expression" {
			return true
		}
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Type() != "member_expression" {
			return true
		}
		prop := fn.ChildByFieldName("property")
		if prop == nil {
			return true
		}
		method := prop.Content(src)
		if !honoRouteMethods[method] {
			return true
		}
		obj := fn.ChildByFieldName("object")
		if obj == nil {
			return true
		}
		objText := obj.Content(src)
		if !strings.HasPrefix(objText, "app") && objText != "router" && objText != "r" {
			return true
		}
		args := n.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() == 0 {
			return true
		}
		firstArg := args.NamedChild(0)
		if firstArg == nil {
			return true
		}
		path := strings.Trim(firstArg.Content(src), "\"'`")
		if path == "" || !strings.HasPrefix(path, "/") {
			return true
		}
		events = append(events, expressRouteEvent{
			method: method,
			path:   path,
			line:   int(n.StartPoint().Row) + 1,
		})
		return true
	})
	return events
}

func (h *JSHandler) emitJSHonoRoutes(events []expressRouteEvent, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		routeID := basetypes.MakeToNodeEVENT("hono", e.method+":"+e.path).ToNodeID()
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
				basetypes.MetaFramework:  "hono",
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

func (h *JSHandler) mineJSHonoRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	events := detectJSHonoRoutes(root, src)
	h.emitJSHonoRoutes(events, em)
}
