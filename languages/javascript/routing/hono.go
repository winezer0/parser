package routing

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

var honoImportRe = regexp.MustCompile(`(?m)(?:from|require\s*\()\s*['"]hono(?:/[^'"]*)?['"]`)
var honoConstructorRe = regexp.MustCompile(`(?m)\bnew\s+Hono\s*\(`)

// hasHonoIdentity reports whether source contains explicit Hono framework evidence.
func hasHonoIdentity(source string) bool {
	return honoImportRe.MatchString(source) || honoConstructorRe.MatchString(source)
}

var honoRouteMethods = map[string]bool{
	"get": true, "post": true, "put": true, "delete": true,
	"patch": true, "options": true, "head": true, "all": true,
	"on": true, "route": true,
}

func detectJSHonoRoutes(index *basetypes.SyntaxFacts, src []byte) []expressRouteEvent {
	if !hasHonoIdentity(string(src)) {
		return nil
	}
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
		objText := obj.Content(src)
		if objText != "app" && !strings.HasPrefix(objText, "app.") && objText != "router" && objText != "r" {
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
			method: method, path: path, handlers: jsRouteHandlers(n, src),
			line: int(n.StartPoint().Row) + 1,
			col:  basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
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
		routeID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "hono", Name: e.method + ":" + canonical, IsResolved: true})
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
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath,
			Language: basetypes.LanguageJavaScript, StartLine: e.line, StartCol: e.col, EndLine: e.line, Meta: meta,
		}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: em.FileID, To: basetypes.ToNodeFromID(routeID), Kind: basetypes.EdgeDefines,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
		}))
	}
}

func mineJSHonoRoutes(src []byte, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	events := detectJSHonoRoutes(index, src)
	emitJSHonoRoutes(events, em)
}
