package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var flaskRouteRe = regexp.MustCompile(`\.((?:route|get|post|put|delete|patch))\s*\(\s*['"](\/[^'"]*)['"]`)

var flaskRouteMethods = map[string]bool{
	"route": true, "get": true, "post": true,
	"put": true, "delete": true, "patch": true,
}

type flaskRouteEvent struct {
	path    string
	handler string
	line    int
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
			path:    m[2],
			handler: pyDecoratorHandlerName(n, src),
			line:    int(n.StartPoint().Row) + 1,
		})
		return false
	})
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
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaFramework:  basetypes.FrameworkFlask,
			basetypes.MetaContractID: contractID,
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

func (h *PyHandler) minePyFlaskRoutes(src []byte, em *tsemitter.NodeEmitter) {
	events := h.detectPyFlaskRoutes(em.Root, src)
	h.emitPyFlaskRoutes(events, em)
}
