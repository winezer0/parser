package javascript

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func detectJSNextJSRoute(root *sitter.Node, src []byte, filePath string) []expressRouteEvent {
	base := filepath.ToSlash(filePath)
	appIdx := strings.Index(base, "/app/")
	if appIdx < 0 {
		return nil
	}
	rel := base[appIdx+5:]
	rel = strings.TrimSuffix(rel, ".ts")
	rel = strings.TrimSuffix(rel, ".js")
	rel = strings.TrimSuffix(rel, ".tsx")
	rel = strings.TrimSuffix(rel, ".jsx")
	if !strings.HasSuffix(rel, "/route") {
		return nil
	}
	rel = strings.TrimSuffix(rel, "/route")
	if rel == "" {
		rel = "/"
	} else {
		rel = "/" + rel
	}
	dynamicRe := regexp.MustCompile(`\[([^\]]+)\]`)
	rel = dynamicRe.ReplaceAllString(rel, ":$1")

	var events []expressRouteEvent
	walkJSNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "function_declaration" && n.Type() != "arrow_function" {
			return true
		}
		nameNode := n.ChildByFieldName("name")
		if nameNode == nil {
			return true
		}
		method := nameNode.Content(src)
		if !expressRouteMethods[strings.ToLower(method)] {
			return true
		}
		events = append(events, expressRouteEvent{
			method: strings.ToUpper(method),
			path:   rel,
			line:   int(n.StartPoint().Row) + 1,
		})
		return true
	})
	return events
}

func emitJSNextJSRoutes(events []expressRouteEvent, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		routeID := string(basetypes.MakeToNodeEVENT("nextjs", e.method+":"+e.path).ToNodeID())
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		routeNode := &basetypes.Node{
			ID:        basetypes.NodeString(routeID),
			Kind:      basetypes.KindEvent,
			Name:      e.method + " " + e.path,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguageJavaScript,
			StartLine: e.line,
			EndLine:   e.line,
			Meta: map[string]any{
				basetypes.MetaEventKind:  "route",
				basetypes.MetaPath:       e.path,
				basetypes.MetaHTTPMethod: e.method,
				basetypes.MetaFramework:  "nextjs",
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

func mineJSNextJSRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	events := detectJSNextJSRoute(root, src, em.FilePath)
	emitJSNextJSRoutes(events, em)
}
