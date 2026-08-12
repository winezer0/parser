package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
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
			method:   method,
			path:     path,
			handlers: jsRouteHandlers(n, src),
			line:     int(n.StartPoint().Row) + 1,
		})
		return true
	})
	return events
}

func (h *JSHandler) emitJSHonoRoutes(events []expressRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)
		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "hono", Name: e.method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: e.method,
			basetypes.MetaFramework:  basetypes.FrameworkHono,
			basetypes.MetaContractID: contractID,
		}
		if len(e.handlers) > 0 {
			meta[basetypes.MetaRouteHandlers] = e.handlers
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		routeNode := &basetypes.Node{
			ID:        routeID,
			Kind:      basetypes.KindEvent,
			Name:      canonical,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguageJavaScript,
			StartLine: e.line,
			EndLine:   e.line,
			Meta:      meta,
		}
		em.Result.AddNode(em.PrepareNode(routeNode))
		edge := &basetypes.Edge{
			From:       em.FileID,
			To:         routeNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func (h *JSHandler) mineJSHonoRoutes(src []byte, em *tsemitter.NodeEmitter) {
	events := detectJSHonoRoutes(em.Root, src)
	h.emitJSHonoRoutes(events, em)
}
