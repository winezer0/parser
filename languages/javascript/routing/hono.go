package routing

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

var honoRouteMethods = map[string]bool{
	"get": true, "post": true, "put": true, "delete": true,
	"patch": true, "options": true, "head": true, "all": true,
	"on": true, "route": true,
}

func detectJSHonoRoutes(index *basetypes.SyntaxFacts, src []byte, result *basetypes.ExtractionResult) []expressRouteEvent {
	bindings := newHonoBindings(index, src, result)
	var events []expressRouteEvent
	for _, n := range index.Nodes("call_expression") {
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Type() != "member_expression" {
			continue
		}
		prop := fn.ChildByFieldName("property")
		if prop == nil {
			continue
		}
		method := prop.Content(src)
		if !honoRouteMethods[method] {
			continue
		}
		obj := fn.ChildByFieldName("object")
		if obj == nil {
			continue
		}
		if !bindings.receiver(obj, 0) {
			continue
		}
		args := n.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() == 0 {
			continue
		}
		firstArg := args.NamedChild(0)
		if firstArg == nil {
			continue
		}
		if firstArg.Type() != "string" && firstArg.Type() != "template_string" {
			continue
		}
		if jsRouteTemplateIsDynamic(firstArg) {
			continue
		}
		path := strings.Trim(firstArg.Content(src), "\"'`")
		if path == "" || !strings.HasPrefix(path, "/") {
			continue
		}
		events = append(events, expressRouteEvent{
			method: method, path: path, handlers: jsRouteHandlers(n, src), participants: jsRouteParticipants(n, src),
			line:   int(n.StartPoint().Row) + 1,
			col:    basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
			router: obj.Content(src),
		})
	}
	return events
}

func emitJSHonoRoutes(events []expressRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)
		routeID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkHono, Name: canonical, QualName: contractID, FilePath: em.FilePath, StartLine: e.line, StartCol: e.col, Language: basetypes.LanguageJavaScript, IsResolved: true})
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:             basetypes.EventKindRoute,
			basetypes.MetaPath:                  canonical,
			basetypes.MetaHTTPMethod:            e.method,
			basetypes.MetaFramework:             basetypes.FrameworkHono,
			basetypes.MetaContractID:            contractID,
			basetypes.MetaRouterSymbol:          e.router,
			basetypes.MetaRouterScopeID:         em.FileID,
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if len(e.handlers) > 0 {
			meta[basetypes.MetaRouteHandlers] = e.handlers
		}
		if len(e.participants) > 0 {
			meta[basetypes.MetaRouteParticipants] = e.participants
			meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath,
			Language: basetypes.LanguageJavaScript, StartLine: e.line, StartCol: e.col, EndLine: e.line, Meta: meta,
		}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: em.FileID, To: basetypes.ToNode{ID: routeID, IsResolved: true}, Kind: basetypes.EdgeDefines,
			SourceFile: em.FilePath, Line: e.line, SourceCol: e.col, Origin: basetypes.OriginASTInferred,
		}))
	}
}

func mineJSHonoRoutes(src []byte, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	events := detectJSHonoRoutes(index, src, em.Result)
	emitJSHonoRoutes(events, em)
}
