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

func detectPyDjangoRoutes(root *sitter.Node, src []byte) []djangoRouteEvent {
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

func emitPyDjangoRoutes(events []djangoRouteEvent, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		routeID := string(basetypes.MakeToNodeEVENT("django", e.pattern).ToNodeID())
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		routeNode := &basetypes.Node{
			ID:        basetypes.NodeString(routeID),
			Kind:      basetypes.KindEvent,
			Name:      e.pattern,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguagePython,
			StartLine: e.line,
			EndLine:   e.line,
			Meta: map[string]any{
				basetypes.MetaEventKind: "route",
				"pattern":               e.pattern,
				"view":                  e.view,
				basetypes.MetaFramework: "django",
			},
		}
		em.Result.Nodes = append(em.Result.Nodes, routeNode)
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From:       em.FileID,
			To:         routeNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
		})
	}
}

func minePyDjangoRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	events := detectPyDjangoRoutes(root, src)
	emitPyDjangoRoutes(events, em)
}
