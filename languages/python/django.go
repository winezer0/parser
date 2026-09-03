package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

var djangoURLPatternRe = regexp.MustCompile(`(?:path|re_path|url)\s*\(\s*['"]?([^'",)]+)['"]?\s*,\s*(\w+)`)

type djangoRouteEvent struct {
	pattern string
	view    string
	method  string
	line    int
}

func (h *PyHandler) detectPyDjangoRoutes(index *basetypes.SyntaxFacts, src []byte) []djangoRouteEvent {
	var events []djangoRouteEvent
	for _, n := range index.Nodes("call") {
		fn := n.ChildByFieldName("function")
		if fn == nil {
			continue
		}
		fnText := fn.Content(src)
		if fnText != "path" && fnText != "re_path" && fnText != "url" {
			continue
		}
		text := n.Content(src)
		m := djangoURLPatternRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		pattern := strings.Trim(m[1], "'\"")
		view := m[2]
		events = append(events, djangoRouteEvent{
			pattern: pattern, view: view, method: "ANY", line: int(n.StartPoint().Row) + 1,
		})
	}
	events = append(events, detectPyDRFRoutes(src)...)
	return events
}

func (h *PyHandler) emitPyDjangoRoutes(events []djangoRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		method := strings.ToUpper(e.method)
		if method == "" {
			method = "ANY"
		}
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.pattern)
		contractID := graphrelations.BuildContractID("http", method, canonical)

		if _, ok := seen[method+":"+canonical]; ok {
			continue
		}
		seen[method+":"+canonical] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:             basetypes.EventKindRoute,
			basetypes.MetaPath:                  canonical,
			basetypes.MetaHTTPMethod:            method,
			basetypes.MetaFramework:             basetypes.FrameworkDjango,
			basetypes.MetaContractID:            contractID,
			basetypes.MetaRouteHandlers:         []string{e.view},
			basetypes.MetaRouterOperation:       basetypes.RouterOperationRoute,
			basetypes.MetaRouterRawPath:         e.pattern,
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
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

func (h *PyHandler) minePyDjangoRoutes(src []byte, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	events := h.detectPyDjangoRoutes(index, src)
	h.emitPyDjangoRoutes(events, em)
}
