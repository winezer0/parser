package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

var fastapiRouteRe = regexp.MustCompile(`([A-Za-z_]\w*)\.((?:get|post|put|delete|patch|options|head|trace))\s*\(\s*['"](\/[^'"]*)['"]`)
var fastapiAPIRouteRe = regexp.MustCompile(`([A-Za-z_]\w*)\.api_route\s*\(\s*['"]([^'"]*)['"]([^)]*)\)`)
var fastapiMethodsRe = regexp.MustCompile(`\bmethods\s*=\s*[\[(]([^\])}]*)[\])]`)
var fastapiHTTPMethodRe = regexp.MustCompile(`["']([A-Za-z]+)["']`)
var fastapiRouterPrefixRe = regexp.MustCompile(`(?ms)\b([A-Za-z_]\w*)\s*=\s*APIRouter\s*\([^)]*?\bprefix\s*=\s*['"]([^'"]+)['"]`)
var fastapiIncludeRouterRe = regexp.MustCompile(`(?ms)\b([A-Za-z_]\w*)\.include_router\s*\(\s*([A-Za-z_]\w*)\s*,[^)]*?\bprefix\s*=\s*['"]([^'"]+)['"]`)

var fastapiRouteMethods = map[string]bool{
	"get": true, "post": true, "put": true,
	"delete": true, "patch": true, "options": true,
	"head": true, "trace": true,
}

type fastapiRouteEvent struct {
	method  string
	path    string
	router  string
	handler string
	line    int
}

// detectPyFastAPIRoutes extracts route decorators unless receiver evidence proves a different framework.
func (h *PyHandler) detectPyFastAPIRoutes(index *basetypes.SyntaxFacts, src []byte, imports []basetypes.ImportBindingFact) []fastapiRouteEvent {
	prefixes := fastapiRouterPrefixes(string(src))
	var events []fastapiRouteEvent
	for _, n := range index.Nodes("decorator") {
		if pyRouteFrameworkConflicts(n, src, imports, basetypes.FrameworkFastAPI) {
			continue
		}
		text := strings.TrimSpace(n.Content(src))
		text = strings.TrimPrefix(text, "@")
		m := fastapiRouteRe.FindStringSubmatch(text)
		if m != nil {
			path := m[3]
			if prefix := prefixes[m[1]]; prefix != "" {
				path = strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(path, "/")
			}
			events = append(events, fastapiRouteEvent{
				method:  m[2],
				path:    path,
				router:  m[1],
				handler: pyDecoratorHandlerName(n, src),
				line:    int(n.StartPoint().Row) + 1,
			})
			continue
		}
		m = fastapiAPIRouteRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		methods := fastapiRouteMethodsFromArgs(m[3])
		path := m[2]
		if prefix := prefixes[m[1]]; prefix != "" {
			path = strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(path, "/")
		}
		for _, method := range methods {
			events = append(events, fastapiRouteEvent{
				method:  method,
				path:    path,
				router:  m[1],
				handler: pyDecoratorHandlerName(n, src),
				line:    int(n.StartPoint().Row) + 1,
			})
		}
	}
	return events
}

func (h *PyHandler) emitPyFastAPIRoutes(events []fastapiRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", strings.ToUpper(e.method), canonical)

		if _, ok := seen[e.method+":"+canonical]; ok {
			continue
		}
		seen[e.method+":"+canonical] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:       basetypes.EventKindRoute,
			basetypes.MetaPath:            canonical,
			basetypes.MetaHTTPMethod:      strings.ToUpper(e.method),
			basetypes.MetaFramework:       basetypes.FrameworkFastAPI,
			basetypes.MetaContractID:      contractID,
			basetypes.MetaRouterOperation: basetypes.RouterOperationRoute,
			basetypes.MetaRouterSymbol:    e.router, basetypes.MetaRouterScopeID: em.FileID,
			basetypes.MetaRouterRawPath: e.path, basetypes.MetaRouterFrameworkProof: "fastapi_router_decorator",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if e.handler != "" {
			meta[basetypes.MetaRouteHandlers] = []string{e.handler}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		routeNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath,
			Language: basetypes.LanguagePython, StartLine: e.line, EndLine: e.line, Meta: meta,
		})
		em.Result.AddNode(routeNode)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: em.FileID, To: basetypes.ToNodeFromID(routeNode.ID), Kind: basetypes.EdgeDefines,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaContractID: contractID},
		}))
	}
}

func (h *PyHandler) minePyFastAPIRoutes(src []byte, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	events := h.detectPyFastAPIRoutes(index, src, em.Result.ImportBindingFacts)
	h.emitPyFastAPIRoutes(events, em)
	emitPyFastAPIRouterFacts(string(src), em)
}

// fastapiRouterPrefixes extracts same-file APIRouter prefixes.
func fastapiRouterPrefixes(source string) map[string]string {
	prefixes := make(map[string]string)
	for _, match := range fastapiRouterPrefixRe.FindAllStringSubmatch(source, -1) {
		prefixes[match[1]] = match[2]
	}
	return prefixes
}

func fastapiRouteMethodsFromArgs(args string) []string {
	match := fastapiMethodsRe.FindStringSubmatch(args)
	if len(match) != 2 {
		return []string{"GET"}
	}
	var methods []string
	for _, method := range fastapiHTTPMethodRe.FindAllStringSubmatch(match[1], -1) {
		name := strings.ToUpper(method[1])
		if fastapiRouteMethods[strings.ToLower(name)] {
			methods = append(methods, name)
		}
	}
	if len(methods) == 0 {
		return []string{"GET"}
	}
	return methods
}

// emitPyFastAPIRouterFacts emits include_router mount facts for resolver propagation.
func emitPyFastAPIRouterFacts(source string, em *tsemitter.NodeEmitter) {
	searchFrom := 0
	for _, match := range fastapiIncludeRouterRe.FindAllStringSubmatch(source, -1) {
		fact := basetypes.RouterFact{Framework: basetypes.FrameworkFastAPI, FrameworkProof: "include_router_mount", RouterSymbol: match[2], ParentRouter: match[1], Operation: basetypes.RouterOperationMount, RawPath: match[3], NormalizedPath: match[3], ScopeID: em.FileID, Line: pyRouteMatchLine(source, match[0], &searchFrom), Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved}
		name := basetypes.EventKindRouterFact + ":mount:" + match[1] + ":" + match[2] + ":" + match[3]
		id := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFastAPI, Name: name, FilePath: em.FilePath, IsResolved: true})
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguagePython, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
	}
}
