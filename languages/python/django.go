package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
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

func (h *PyHandler) emitPyDjangoRoutes(events []djangoRouteEvent, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := basetypes.NormalizeRoutePath(e.pattern)
		contractID := basetypes.BuildContractID("http", "ANY", canonical)

		routeID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Language: "django", Name: canonical, IsResolved: true}.ToNodeID()
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  "route",
			basetypes.MetaPath:       canonical,
			basetypes.MetaFramework:  "django",
			basetypes.MetaContractID: contractID,
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		routeNode := &basetypes.Node{
			ID:        routeID,
			Kind:      basetypes.KindEvent,
			Name:      canonical,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguagePython,
			StartLine: e.line,
			EndLine:   e.line,
			Meta:      meta,
		}
		em.AddNodeObj(routeNode)
		edge := &basetypes.Edge{
			From:       em.FileID,
			To:         routeNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
			Meta:       map[string]any{basetypes.MetaContractID: contractID},
		}
		em.AddEdgeObj(edge)
	}
}

func (h *PyHandler) minePyDjangoRoutes(src []byte, em *basetypes.NodeEmitter) {
	events := h.detectPyDjangoRoutes(em.Root, src)
	h.emitPyDjangoRoutes(events, em)
}
