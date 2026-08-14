package javascript

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

func detectJSNextJSRoute(index *langutils.SyntaxNodeIndex, src []byte, filePath string) []expressRouteEvent {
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
	for _, n := range index.All() {
		if n.Type() != "function_declaration" && n.Type() != "arrow_function" {
			continue
		}
		nameNode := n.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		method := nameNode.Content(src)
		if !expressRouteMethods[strings.ToLower(method)] {
			continue
		}
		events = append(events, expressRouteEvent{
			method: strings.ToUpper(method),
			path:   rel,
			line:   int(n.StartPoint().Row) + 1,
		})
	}
	return events
}

func (h *JSHandler) emitJSNextJSRoutes(events []expressRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)
		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "nextjs", Name: e.method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: e.method,
			basetypes.MetaFramework:  basetypes.FrameworkNextJS,
			basetypes.MetaContractID: contractID,
		}
		if e.method != "" {
			meta[basetypes.MetaRouteHandlers] = []string{e.method}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		routeNode := &basetypes.Node{
			ID:        routeID,
			Kind:      basetypes.KindEvent,
			Name:      canonical,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguageJavaScript,
			StartLine: e.line,
			EndLine:   e.line,
			Meta:      meta,
		}
		em.Result.AddNode(em.PrepareNode(routeNode))
		edge := &basetypes.Edge{
			From:       em.FileID,
			To:         routeNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func (h *JSHandler) mineJSNextJSRoutes(src []byte, em *tsemitter.NodeEmitter, index *langutils.SyntaxNodeIndex) {
	events := detectJSNextJSRoute(index, src, em.FilePath)
	h.emitJSNextJSRoutes(events, em)
}
