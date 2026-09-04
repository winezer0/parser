package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

var flaskRouteRe = regexp.MustCompile(`([A-Za-z_]\w*)\.((?:route|get|post|put|delete|patch))\s*\(\s*['"](\/[^'"]*)['"]([^)]*)\)`)
var flaskMethodsRe = regexp.MustCompile(`\bmethods\s*=\s*[\[(]([^\])}]*)[\])]`)
var flaskHTTPMethodRe = regexp.MustCompile(`["']([A-Za-z]+)["']`)
var flaskBlueprintPrefixRe = regexp.MustCompile(`(?ms)\b([A-Za-z_]\w*)\s*=\s*Blueprint\s*\([^)]*?\burl_prefix\s*=\s*['"]([^'"]+)['"]`)
var flaskBlueprintMountRe = regexp.MustCompile(`(?ms)\b([A-Za-z_]\w*)\.register_blueprint\s*\(\s*([A-Za-z_]\w*)[^)]*?\burl_prefix\s*=\s*['"]([^'"]+)['"]`)

var flaskRouteMethods = map[string]bool{
	"route": true, "get": true, "post": true,
	"put": true, "delete": true, "patch": true,
}

type flaskRouteEvent struct {
	method  string
	path    string
	router  string
	handler string
	line    int
}

func (h *PyHandler) detectPyFlaskRoutes(index *basetypes.SyntaxFacts, src []byte) []flaskRouteEvent {
	prefixes := flaskBlueprintPrefixes(string(src))
	var events []flaskRouteEvent
	for _, n := range index.Nodes("decorator") {
		text := strings.TrimSpace(n.Content(src))
		text = strings.TrimPrefix(text, "@")
		m := flaskRouteRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		path := m[3]
		if prefix := prefixes[m[1]]; prefix != "" {
			path = strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(path, "/")
		}
		for _, method := range flaskRouteMethodsFromArgs(m[2], m[4]) {
			events = append(events, flaskRouteEvent{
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

func (h *PyHandler) emitPyFlaskRoutes(events []flaskRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)

		if _, ok := seen[e.method+":"+canonical]; ok {
			continue
		}
		seen[e.method+":"+canonical] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:       basetypes.EventKindRoute,
			basetypes.MetaPath:            canonical,
			basetypes.MetaHTTPMethod:      e.method,
			basetypes.MetaFramework:       basetypes.FrameworkFlask,
			basetypes.MetaContractID:      contractID,
			basetypes.MetaRouterOperation: basetypes.RouterOperationRoute,
			basetypes.MetaRouterSymbol:    e.router, basetypes.MetaRouterScopeID: em.FileID,
			basetypes.MetaRouterRawPath: e.path, basetypes.MetaRouterFrameworkProof: "flask_blueprint_route",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if e.handler != "" {
			meta[basetypes.MetaRouteHandlers] = []string{e.handler}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		routeNode := &basetypes.Node{
			Kind:      basetypes.KindEvent,
			Name:      canonical,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguagePython,
			StartLine: e.line,
			EndLine:   e.line,
			Meta:      meta,
		}
		em.PrepareNode(routeNode)
		em.Result.AddNode(em.PrepareNode(routeNode))
		edge := &basetypes.Edge{
			From:       em.FileID,
			To:         routeNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
			Meta:       map[string]any{basetypes.MetaContractID: contractID},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func flaskRouteMethodsFromArgs(routeMethod, args string) []string {
	if routeMethod != "route" {
		return []string{strings.ToUpper(routeMethod)}
	}
	match := flaskMethodsRe.FindStringSubmatch(args)
	if len(match) != 2 {
		return []string{"ANY"}
	}
	var methods []string
	for _, method := range flaskHTTPMethodRe.FindAllStringSubmatch(match[1], -1) {
		methods = append(methods, strings.ToUpper(method[1]))
	}
	if len(methods) == 0 {
		return []string{"ANY"}
	}
	return methods
}

func (h *PyHandler) minePyFlaskRoutes(src []byte, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	events := h.detectPyFlaskRoutes(index, src)
	h.emitPyFlaskRoutes(events, em)
	emitPyFlaskBlueprintFacts(string(src), em)
}

// flaskBlueprintPrefixes extracts same-file Blueprint URL prefixes.
func flaskBlueprintPrefixes(source string) map[string]string {
	prefixes := make(map[string]string)
	for _, match := range flaskBlueprintPrefixRe.FindAllStringSubmatch(source, -1) {
		prefixes[match[1]] = match[2]
	}
	return prefixes
}

// emitPyFlaskBlueprintFacts emits register_blueprint mount facts for resolver propagation.
func emitPyFlaskBlueprintFacts(source string, em *tsemitter.NodeEmitter) {
	searchFrom := 0
	for _, match := range flaskBlueprintMountRe.FindAllStringSubmatch(source, -1) {
		fact := basetypes.RouterFact{Framework: basetypes.FrameworkFlask, FrameworkProof: "register_blueprint_mount", RouterSymbol: match[2], ParentRouter: match[1], Operation: basetypes.RouterOperationMount, RawPath: match[3], NormalizedPath: match[3], ScopeID: em.FileID, Line: pyRouteMatchLine(source, match[0], &searchFrom), Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved}
		name := basetypes.EventKindRouterFact + ":mount:" + match[1] + ":" + match[2] + ":" + match[3]
		id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFlask, Name: name, FilePath: em.FilePath, IsResolved: true}, em.Context)
		node := &basetypes.Node{ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguagePython, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}
		em.Result.AddNode(em.PrepareNode(node))
		em.Result.AddEdge(em.PrepareEdge(&basetypes.Edge{From: em.FileID, To: id, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
	}
}

func pyRouteMatchLine(source, match string, searchFrom *int) int {
	start := 0
	if searchFrom != nil && *searchFrom >= 0 {
		start = *searchFrom
	}
	if start > len(source) {
		return 0
	}
	offset := strings.Index(source[start:], match)
	if offset < 0 {
		return 0
	}
	offset += start
	if searchFrom != nil {
		*searchFrom = offset + len(match)
	}
	return strings.Count(source[:offset], "\n") + 1
}
