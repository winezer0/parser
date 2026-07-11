package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

var flaskRouteRe = regexp.MustCompile(`\.((?:route|get|post|put|delete|patch))\s*\(\s*['"](\/[^'"]*)['"]`)

var flaskRouteMethods = map[string]bool{
	"route": true, "get": true, "post": true,
	"put": true, "delete": true, "patch": true,
}

type flaskRouteEvent struct {
	path string
	line int
}

func (h *PyHandler) detectPyFlaskRoutes(root *sitter.Node, src []byte) []flaskRouteEvent {
	var events []flaskRouteEvent
	walkPyNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "decorator" {
			return true
		}
		text := strings.TrimSpace(n.Content(src))
		text = strings.TrimPrefix(text, "@")
		m := flaskRouteRe.FindStringSubmatch(text)
		if m == nil {
			return true
		}
		events = append(events, flaskRouteEvent{
			path: m[2],
			line: int(n.StartPoint().Row) + 1,
		})
		return false
	})
	return events
}

func (h *PyHandler) emitPyFlaskRoutes(events []flaskRouteEvent, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		routeID := basetypes.MakeToNodeEVENT("flask", e.path).ToNodeID()
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		routeNode := &basetypes.Node{
			ID:        routeID,
			Kind:      basetypes.KindEvent,
			Name:      e.path,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguagePython,
			StartLine: e.line,
			EndLine:   e.line,
			Meta: map[string]any{
				basetypes.MetaEventKind: "route",
				basetypes.MetaPath:      e.path,
				basetypes.MetaFramework: "flask",
			},
		}
		em.Result.AddNode(routeNode)
		edge := &basetypes.Edge{
			From:       em.FileID,
			To:         routeNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(edge)
	}
}

func (h *PyHandler) minePyFlaskRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	events := h.detectPyFlaskRoutes(root, src)
	h.emitPyFlaskRoutes(events, em)
}
