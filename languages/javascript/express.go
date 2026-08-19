package javascript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var expressRouteMethods = map[string]bool{
	"get": true, "post": true, "put": true, "delete": true,
	"patch": true, "options": true, "head": true, "all": true,
	"route": true,
}

type expressRouteEvent struct {
	method   string
	path     string
	handlers []string
	line     int
	router   string
}

func detectJSRouteExpr(callExpr *sitter.Node, src []byte) (string, bool) {
	fn := callExpr.ChildByFieldName("function")
	if fn == nil || fn.Type() != "member_expression" {
		return "", false
	}
	prop := fn.ChildByFieldName("property")
	if prop == nil {
		return "", false
	}
	method := prop.Content(src)
	if !expressRouteMethods[method] {
		return "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() == 0 {
		return "", false
	}
	firstArg := args.NamedChild(0)
	if firstArg == nil {
		return "", false
	}
	if firstArg.Type() != "string" && firstArg.Type() != "template_string" {
		return "", false
	}
	path := strings.Trim(firstArg.Content(src), "\"'`")
	if path == "" || !strings.HasPrefix(path, "/") {
		return "", false
	}
	return path, true
}

func detectJSExpressRoutes(index *langutils.SyntaxNodeIndex, src []byte) []expressRouteEvent {
	text := string(src)
	if !strings.Contains(text, "express") {
		return nil
	}
	receivers := jsExpressReceivers(text)
	var events []expressRouteEvent
	for _, n := range index.Nodes("call_expression") {
		path, ok := detectJSRouteExpr(n, src)
		if !ok {
			continue
		}
		fn := n.ChildByFieldName("function")
		prop := fn.ChildByFieldName("property")
		method := prop.Content(src)
		object := fn.ChildByFieldName("object")
		router := ""
		if object != nil {
			router = object.Content(src)
		}
		if !receivers[router] {
			continue
		}
		events = append(events, expressRouteEvent{
			method:   method,
			path:     path,
			handlers: jsRouteHandlers(n, src),
			line:     int(n.StartPoint().Row) + 1,
			router:   router,
		})
	}
	return events
}

// jsExpressReceivers resolves variables created by Express and Express.Router factories.
func jsExpressReceivers(source string) map[string]bool {
	receivers := map[string]bool{}
	factory := regexp.MustCompile(`(?m)(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:express\s*\(|express\.Router\s*\(|require\s*\(\s*['"]express['"]\s*\)\s*\()`)
	for _, match := range factory.FindAllStringSubmatch(source, -1) {
		receivers[match[1]] = true
	}
	return receivers
}

func (h *JSHandler) emitJSExpressRoutes(events []expressRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)
		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "express", Name: e.method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:             basetypes.EventKindRoute,
			basetypes.MetaPath:                  canonical,
			basetypes.MetaHTTPMethod:            e.method,
			basetypes.MetaFramework:             basetypes.FrameworkExpress,
			basetypes.MetaContractID:            contractID,
			basetypes.MetaRouterOperation:       basetypes.RouterOperationRoute,
			basetypes.MetaRouterSymbol:          e.router,
			basetypes.MetaRouterScopeID:         em.FileID,
			basetypes.MetaRouterRawPath:         e.path,
			basetypes.MetaRouterFrameworkProof:  "express_import_constructor",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if len(e.handlers) > 0 {
			meta[basetypes.MetaRouteHandlers] = e.handlers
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

func (h *JSHandler) mineJSExpressRoutes(src []byte, em *tsemitter.NodeEmitter, index *langutils.SyntaxNodeIndex) {
	events := detectJSExpressRoutes(index, src)
	h.emitJSExpressRoutes(events, em)
}
