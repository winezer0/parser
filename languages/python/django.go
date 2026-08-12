package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var djangoURLPatternRe = regexp.MustCompile(`(?:path|re_path|url)\s*\(\s*['"]?([^'",)]+)['"]?\s*,\s*(\w+)`)

type djangoRouteEvent struct {
	pattern string
	view    string
	line    int
}

func (h *PyHandler) detectPyDjangoRoutes(root *sitter.Node, src []byte) []djangoRouteEvent {
	var events []djangoRouteEvent
	walkPyNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "call" {
			return true
		}
		fn := n.ChildByFieldName("function")
		if fn == nil {
			return true
		}
		fnText := fn.Content(src)
		if fnText != "path" && fnText != "re_path" && fnText != "url" {
			return true
		}
		text := n.Content(src)
		m := djangoURLPatternRe.FindStringSubmatch(text)
		if m == nil {
			return true
		}
		pattern := strings.Trim(m[1], "'\"")
		view := m[2]
		events = append(events, djangoRouteEvent{
			pattern: pattern,
			view:    view,
			line:    int(n.StartPoint().Row) + 1,
		})
		return true
	})
	return events
}

func (h *PyHandler) emitPyDjangoRoutes(events []djangoRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.pattern)
		contractID := graphrelations.BuildContractID("http", "ANY", canonical)

		if _, ok := seen[canonical]; ok {
			continue
		}
		seen[canonical] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaFramework:  basetypes.FrameworkDjango,
			basetypes.MetaContractID: contractID,
			basetypes.MetaRouteHandlers: []string{e.view},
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

func (h *PyHandler) minePyDjangoRoutes(src []byte, em *tsemitter.NodeEmitter) {
	events := h.detectPyDjangoRoutes(em.Root, src)
	h.emitPyDjangoRoutes(events, em)
}
