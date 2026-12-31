package routing

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var expressRouteMethods = map[string]bool{
	"get": true, "post": true, "put": true, "delete": true,
	"patch": true, "options": true, "head": true, "all": true,
	"route": true,
}

var jsExpressExportRe = regexp.MustCompile(`(?m)(?:module\.exports|exports\.default)\s*=\s*([A-Za-z_$][\w$]*)`)
var jsExpressMountRe = regexp.MustCompile(`(?m)\b([A-Za-z_$][\w$]*)\.use\s*\(\s*['"]([^'"]+)['"]\s*,\s*([A-Za-z_$][\w$]*)`)

type expressRouteEvent struct {
	method       string
	path         string
	rawPath      string
	handlers     []string
	participants []basetypes.RouteParticipant
	line         int
	col          int
	router       string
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
	if jsRouteTemplateIsDynamic(firstArg) {
		return "", false
	}
	path := strings.Trim(firstArg.Content(src), "\"'`")
	if path == "" || !strings.HasPrefix(path, "/") {
		return "", false
	}
	return path, true
}

// jsRouteTemplateIsDynamic reports whether a template contains an expression.
func jsRouteTemplateIsDynamic(node *sitter.Node) bool {
	if node == nil || node.Type() != "template_string" {
		return false
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if node.NamedChild(i).Type() == "template_substitution" {
			return true
		}
	}
	return false
}

func detectJSExpressRoutes(index *basetypes.SyntaxFacts, src []byte) []expressRouteEvent {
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
			method:       method,
			path:         path,
			handlers:     jsRouteHandlers(n, src),
			participants: jsRouteParticipants(n, src),
			line:         int(n.StartPoint().Row) + 1,
			col:          basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
			router:       router,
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

func emitJSExpressRoutes(events []expressRouteEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)
		routeID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkExpress, Name: canonical, QualName: contractID, FilePath: em.FilePath, StartLine: e.line, StartCol: e.col, Language: basetypes.LanguageJavaScript, IsResolved: true})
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
			basetypes.MetaRouterRawPath:         routeEventRawPath(e),
			basetypes.MetaRouterFrameworkProof:  "express_import_constructor",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if len(e.handlers) > 0 {
			meta[basetypes.MetaRouteHandlers] = e.handlers
		}
		if len(e.participants) > 0 {
			meta[basetypes.MetaRouteParticipants] = e.participants
			meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath,
			Language: basetypes.LanguageJavaScript, StartLine: e.line, StartCol: e.col, EndLine: e.line, Meta: meta,
		}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: em.FileID, To: basetypes.ToNode{ID: routeID, IsResolved: true}, Kind: basetypes.EdgeDefines,
			SourceFile: em.FilePath, Line: e.line, SourceCol: e.col, Origin: basetypes.OriginASTInferred,
		}))
	}
}

func routeEventRawPath(event expressRouteEvent) string {
	if event.rawPath != "" {
		return event.rawPath
	}
	return event.path
}

func mineJSExpressRoutes(src []byte, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	events := detectJSExpressRoutes(index, src)
	emitJSExpressRoutes(events, em)
	emitJSExpressRouterFacts(string(src), em)
	receivers := jsExpressReceivers(string(src))
	for _, call := range index.Nodes("call_expression") {
		if fact, ok := jsts.RouterMiddlewareFact(call, src, basetypes.FrameworkExpress); ok && receivers[fact.RouterSymbol] {
			jsts.EmitRouterMiddlewareFact(fact, em, basetypes.LanguageJavaScript)
		}
	}
}

// emitJSExpressRouterFacts emits local export and mount facts for cross-file resolution.
func emitJSExpressRouterFacts(source string, em *tsemitter.NodeEmitter) {
	facts := jsExpressExportFacts(source, em.FilePath)
	searchFrom := 0
	for _, match := range jsExpressMountRe.FindAllStringSubmatch(source, -1) {
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "use_mount", RouterSymbol: match[3], ParentRouter: match[1], Operation: basetypes.RouterOperationMount, RawPath: match[2], NormalizedPath: match[2], Line: jsRouteMatchLine(source, match[0], &searchFrom), Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	seen := map[string]bool{}
	for _, fact := range facts {
		fact.ScopeID = em.FileID
		name := basetypes.EventKindRouterFact + ":" + fact.Operation + ":" + fact.ParentRouter + ":" + fact.RouterSymbol + ":" + fact.NormalizedPath
		if seen[name] {
			continue
		}
		seen[name] = true
		id := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkExpress, Name: name, FilePath: em.FilePath, IsResolved: true})
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguageJavaScript, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
	}
}

// jsExpressExportFacts extracts direct router exports from one file.
func jsExpressExportFacts(source, filePath string) []basetypes.RouterFact {
	var facts []basetypes.RouterFact
	alias := filepath.Base(filePath)
	alias = strings.TrimSuffix(alias, filepath.Ext(alias))
	searchFrom := 0
	for _, match := range jsExpressExportRe.FindAllStringSubmatch(source, -1) {
		line := jsRouteMatchLine(source, match[0], &searchFrom)
		if match[1] == "async" || match[1] == "function" {
			continue
		}
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "export_router", RouterSymbol: alias, ParentRouter: match[1], Operation: basetypes.RouterOperationExport, Line: line, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	if len(facts) == 0 && strings.Contains(source, "export default") {
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "export_router", RouterSymbol: alias, ParentRouter: alias, Operation: basetypes.RouterOperationExport, Line: strings.Count(source[:strings.Index(source, "export default")], "\n") + 1, Origin: basetypes.OriginASTInferredFallback, ResolutionState: basetypes.RouterResolutionCandidate})
	}
	return facts
}

func jsRouteMatchLine(source, match string, searchFrom *int) int {
	start := 0
	if searchFrom != nil && *searchFrom >= 0 {
		start = *searchFrom
	}
	if start > len(source) {
		return 0
	}
	offset := strings.Index(source[start:], match)
	if offset < 0 {
		return 0
	}
	offset += start
	if searchFrom != nil {
		*searchFrom = offset + len(match)
	}
	return strings.Count(source[:offset], "\n") + 1
}
