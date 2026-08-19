package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

var fastapiRouteRe = regexp.MustCompile(`([A-Za-z_]\w*)\.((?:get|post|put|delete|patch|options|head|trace))\s*\(\s*['"](\/[^'"]*)['"]`)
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

func (h *PyHandler) detectPyFastAPIRoutes(index *langutils.SyntaxNodeIndex, src []byte) []fastapiRouteEvent {
	prefixes := fastapiRouterPrefixes(string(src))
	var events []fastapiRouteEvent
	for _, n := range index.Nodes("decorator") {
		text := strings.TrimSpace(n.Content(src))
		text = strings.TrimPrefix(text, "@")
		m := fastapiRouteRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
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

func (h *PyHandler) minePyFastAPIRoutes(src []byte, em *tsemitter.NodeEmitter, index *langutils.SyntaxNodeIndex) {
	events := h.detectPyFastAPIRoutes(index, src)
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

// emitPyFastAPIRouterFacts emits include_router mount facts for resolver propagation.
func emitPyFastAPIRouterFacts(source string, em *tsemitter.NodeEmitter) {
	for _, match := range fastapiIncludeRouterRe.FindAllStringSubmatch(source, -1) {
		fact := basetypes.RouterFact{Framework: basetypes.FrameworkFastAPI, FrameworkProof: "include_router_mount", RouterSymbol: match[2], ParentRouter: match[1], Operation: basetypes.RouterOperationMount, RawPath: match[3], NormalizedPath: match[3], ScopeID: em.FileID, Confidence: 0.9, ResolutionState: basetypes.RouterResolutionResolved}
		name := basetypes.EventKindRouterFact + ":mount:" + match[1] + ":" + match[2] + ":" + match[3]
		id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFastAPI, Name: name, FilePath: em.FilePath, IsResolved: true}, em.Context)
		node := &basetypes.Node{ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguagePython, Meta: fact.Meta()}
		em.Result.AddNode(em.PrepareNode(node))
		em.Result.AddEdge(em.PrepareEdge(&basetypes.Edge{From: em.FileID, To: id, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Origin: basetypes.OriginASTInferred}))
	}
}
