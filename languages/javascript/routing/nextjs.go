package routing

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// detectJSNextJSRoute supports both repository-relative and absolute app route paths.
func detectJSNextJSRoute(index *basetypes.SyntaxFacts, src []byte, filePath string) []expressRouteEvent {
	base := "/" + strings.TrimPrefix(filepath.ToSlash(filePath), "/")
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
		var nameNode *sitter.Node
		switch n.Type() {
		case "function_declaration":
			if parent := n.Parent(); parent != nil && parent.Type() == "export_statement" {
				nameNode = n.ChildByFieldName("name")
			}
		case "arrow_function":
			declarator := n.Parent()
			if declarator != nil && declarator.Type() == "variable_declarator" {
				declaration := declarator.Parent()
				if declaration != nil && declaration.Parent() != nil && declaration.Parent().Type() == "export_statement" {
					nameNode = declarator.ChildByFieldName("name")
				}
			}
		}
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

func emitJSNextJSRoutes(events []expressRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)
		routeID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "nextjs", Name: e.method + ":" + canonical, IsResolved: true})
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
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath,
			Language: basetypes.LanguageJavaScript, StartLine: e.line, EndLine: e.line, Meta: meta,
		}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: em.FileID, To: basetypes.ToNode{ID: routeID, IsResolved: true}, Kind: basetypes.EdgeDefines,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
		}))
	}
}

func mineJSNextJSRoutes(src []byte, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	events := detectJSNextJSRoute(index, src, em.FilePath)
	emitJSNextJSRoutes(events, em)
}
