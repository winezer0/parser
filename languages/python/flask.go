package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

var flaskRouteRe = regexp.MustCompile(`([A-Za-z_]\w*)\.((?:route|get|post|put|delete|patch))\s*\(\s*['"](\/[^'"]*)['"]`)
var flaskBlueprintPrefixRe = regexp.MustCompile(`(?ms)\b([A-Za-z_]\w*)\s*=\s*Blueprint\s*\([^)]*?\burl_prefix\s*=\s*['"]([^'"]+)['"]`)
var flaskBlueprintMountRe = regexp.MustCompile(`(?ms)\b([A-Za-z_]\w*)\.register_blueprint\s*\(\s*([A-Za-z_]\w*)[^)]*?\burl_prefix\s*=\s*['"]([^'"]+)['"]`)

var flaskRouteMethods = map[string]bool{
	"route": true, "get": true, "post": true,
	"put": true, "delete": true, "patch": true,
}

type flaskRouteEvent struct {
	path    string
	router  string
	handler string
	line    int
}

func (h *PyHandler) detectPyFlaskRoutes(index *langutils.SyntaxNodeIndex, src []byte) []flaskRouteEvent {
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
		events = append(events, flaskRouteEvent{
			path:    path,
			router:  m[1],
			handler: pyDecoratorHandlerName(n, src),
			line:    int(n.StartPoint().Row) + 1,
		})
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
		contractID := graphrelations.BuildContractID("http", "ANY", canonical)

		if _, ok := seen[canonical]; ok {
			continue
		}
		seen[canonical] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:       basetypes.EventKindRoute,
			basetypes.MetaPath:            canonical,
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

func (h *PyHandler) minePyFlaskRoutes(src []byte, em *tsemitter.NodeEmitter, index *langutils.SyntaxNodeIndex) {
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
	for _, match := range flaskBlueprintMountRe.FindAllStringSubmatch(source, -1) {
		fact := basetypes.RouterFact{Framework: basetypes.FrameworkFlask, FrameworkProof: "register_blueprint_mount", RouterSymbol: match[2], ParentRouter: match[1], Operation: basetypes.RouterOperationMount, RawPath: match[3], NormalizedPath: match[3], ScopeID: em.FileID, Confidence: 0.9, ResolutionState: basetypes.RouterResolutionResolved}
		name := basetypes.EventKindRouterFact + ":mount:" + match[1] + ":" + match[2] + ":" + match[3]
		id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFlask, Name: name, FilePath: em.FilePath, IsResolved: true}, em.Context)
		node := &basetypes.Node{ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguagePython, Meta: fact.Meta()}
		em.Result.AddNode(em.PrepareNode(node))
		em.Result.AddEdge(em.PrepareEdge(&basetypes.Edge{From: em.FileID, To: id, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Origin: basetypes.OriginASTInferred}))
	}
}
