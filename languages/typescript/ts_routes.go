package typescript

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

// NestJS HTTP method decorator name -> HTTP method
var nestRouteMethods = map[string]string{
	"Get":     "GET",
	"Post":    "POST",
	"Put":     "PUT",
	"Delete":  "DELETE",
	"Patch":   "PATCH",
	"Options": "OPTIONS",
	"Head":    "HEAD",
	"All":     "ANY",
}

// Express route pattern: app.get('/path', ...) or router.post('/path', ...)
var expressRouteRe = regexp.MustCompile(`([A-Za-z_$][\w$]*)\.(get|post|put|delete|patch|options|head|all)\s*\(\s*['"\x60](/[^'"\x60]*)['"\x60](?:\s*,\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*))?`)
var tsExpressExportRe = regexp.MustCompile(`(?m)(?:module\.exports|exports\.default)\s*=\s*([A-Za-z_$][\w$]*)`)
var tsExpressESExportRe = regexp.MustCompile(`(?m)export\s+default\s+([A-Za-z_$][\w$]*)`)
var tsExpressMountRe = regexp.MustCompile(`(?m)\b([A-Za-z_$][\w$]*)\.use\s*\(\s*['"]([^'"]+)['"]\s*,\s*([A-Za-z_$][\w$]*)`)

// emitExpressRoutes detects Express routes (called by ProcessRoutes)

func (h *TSHandler) emitExpressRoutes(src []byte, em *tsemitter.NodeEmitter) {
	if !strings.Contains(string(src), "express") {
		return
	}
	text := string(src)
	receivers := tsExpressReceivers(text)
	seen := make(map[string]struct{})
	searchFrom := 0
	for _, m := range expressRouteRe.FindAllStringSubmatch(text, -1) {
		line := tsRouteMatchLine(text, m[0], &searchFrom)
		if !receivers[m[1]] {
			continue
		}
		method := strings.ToUpper(m[2])
		if method == "ALL" {
			method = "ANY"
		}
		rawPath := m[3]
		canonical, paramNames := graphrelations.NormalizeRoutePath(rawPath)
		contractID := graphrelations.BuildContractID("http", method, canonical)

		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "express", Name: method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:             basetypes.EventKindRoute,
			basetypes.MetaPath:                  canonical,
			basetypes.MetaHTTPMethod:            method,
			basetypes.MetaFramework:             basetypes.FrameworkExpress,
			basetypes.MetaContractID:            contractID,
			basetypes.MetaRouterOperation:       basetypes.RouterOperationRoute,
			basetypes.MetaRouterSymbol:          m[1],
			basetypes.MetaRouterScopeID:         em.FileID,
			basetypes.MetaRouterRawPath:         rawPath,
			basetypes.MetaRouterFrameworkProof:  "express_import_constructor",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if len(m) > 4 && m[4] != "" {
			meta[basetypes.MetaRouteHandlers] = []string{m[4]}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		node := &basetypes.Node{
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: line, EndLine: line,
			Meta: meta,
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
	emitTSExpressRouterFacts(text, em)
}

// tsRouteMatchLine returns the one-based line for a regex match while preserving
// the scan order when identical route registrations occur more than once.
func tsRouteMatchLine(source, match string, searchFrom *int) int {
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

// tsExpressReceivers resolves variables created by Express and Express.Router factories.
func tsExpressReceivers(source string) map[string]bool {
	receivers := map[string]bool{}
	factory := regexp.MustCompile(`(?m)(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:express\s*\(|express\.Router\s*\(|require\s*\(\s*['"]express['"]\s*\)\s*\()`)
	for _, match := range factory.FindAllStringSubmatch(source, -1) {
		receivers[match[1]] = true
	}
	return receivers
}

// emitTSExpressRouterFacts emits local export and mount facts for cross-file resolution.
func emitTSExpressRouterFacts(source string, em *tsemitter.NodeEmitter) {
	facts := tsExpressExportFacts(source, em.FilePath)
	searchFrom := 0
	for _, match := range tsExpressMountRe.FindAllStringSubmatch(source, -1) {
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "use_mount", RouterSymbol: match[3], ParentRouter: match[1], Operation: basetypes.RouterOperationMount, RawPath: match[2], NormalizedPath: match[2], Line: tsRouteMatchLine(source, match[0], &searchFrom), Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	seen := map[string]bool{}
	for _, fact := range facts {
		fact.ScopeID = em.FileID
		name := basetypes.EventKindRouterFact + ":" + fact.Operation + ":" + fact.ParentRouter + ":" + fact.RouterSymbol + ":" + fact.NormalizedPath
		if seen[name] {
			continue
		}
		seen[name] = true
		id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkExpress, Name: name, FilePath: em.FilePath, IsResolved: true}, em.Context)
		node := &basetypes.Node{ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}
		em.Result.AddNode(em.PrepareNode(node))
		em.Result.AddEdge(em.PrepareEdge(&basetypes.Edge{From: em.FileID, To: id, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
	}
}

// tsExpressExportFacts extracts direct router exports from one file.
func tsExpressExportFacts(source, filePath string) []basetypes.RouterFact {
	var facts []basetypes.RouterFact
	alias := filepath.Base(filePath)
	alias = strings.TrimSuffix(alias, filepath.Ext(alias))
	searchFrom := 0
	for _, match := range tsExpressExportRe.FindAllStringSubmatch(source, -1) {
		line := tsRouteMatchLine(source, match[0], &searchFrom)
		if match[1] == "async" || match[1] == "function" {
			continue
		}
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "export_router", RouterSymbol: alias, ParentRouter: match[1], Operation: basetypes.RouterOperationExport, Line: line, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	searchFrom = 0
	for _, match := range tsExpressESExportRe.FindAllStringSubmatch(source, -1) {
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "export_router", RouterSymbol: alias, ParentRouter: match[1], Operation: basetypes.RouterOperationExport, Line: tsRouteMatchLine(source, match[0], &searchFrom), Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	if len(facts) == 0 && strings.Contains(source, "export default") {
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "export_router", RouterSymbol: alias, ParentRouter: alias, Operation: basetypes.RouterOperationExport, Line: strings.Count(source[:strings.Index(source, "export default")], "\n") + 1, Origin: basetypes.OriginASTInferredFallback, ResolutionState: basetypes.RouterResolutionCandidate})
	}
	return facts
}

// --- NestJS ---

type nestRouteEvent struct {
	method  string
	path    string
	handler string
	line    int
}

func (h *TSHandler) emitNestJSRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	// collect controller prefixes
	controllerPrefixes := detectNestControllerPrefixes(index, src)

	events := detectNestRouteDecorators(index, src)
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		path := e.path
		// append controller prefix (if any)
		if prefix, ok := controllerPrefixes[e.line]; ok && prefix != "" {
			path = prefix + path
		}
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)

		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "nestjs", Name: e.method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: e.method,
			basetypes.MetaFramework:  basetypes.FrameworkNestJS,
			basetypes.MetaContractID: contractID,
		}
		if e.handler != "" {
			meta[basetypes.MetaRouteHandlers] = []string{e.handler}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		node := &basetypes.Node{
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: e.line, EndLine: e.line, Meta: meta,
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

// detectNestControllerPrefixes scans @Controller('prefix') decorators
func detectNestControllerPrefixes(index *basetypes.SyntaxFacts, src []byte) map[int]string {
	prefixes := make(map[int]string)
	for _, n := range index.Nodes("decorator") {
		text := n.Content(src)
		if !strings.HasPrefix(text, "@Controller") {
			continue
		}
		// find the first class definition after Controller
		sibling := n.NextNamedSibling()
		if sibling == nil || sibling.Type() != "class_declaration" {
			continue
		}
		classLine := int(sibling.StartPoint().Row) + 1
		// extract path arguments
		args := decoratorArgs(text, "Controller")
		if args != "" {
			args = strings.Trim(args, `'"\x60`)
			if !strings.HasPrefix(args, "/") {
				args = "/" + args
			}
		}
		// associate the prefix with all decorator line numbers after this class definition
		endLine := int(sibling.EndPoint().Row) + 1
		for i := classLine; i <= endLine+50; i++ {
			prefixes[i] = args
		}
	}
	return prefixes
}

// detectNestRouteDecorators scans @Get('/path'), @Post('/path') and similar decorators
func detectNestRouteDecorators(index *basetypes.SyntaxFacts, src []byte) []nestRouteEvent {
	var events []nestRouteEvent
	for _, n := range index.Nodes("decorator") {
		text := n.Content(src)
		if !strings.HasPrefix(text, "@") {
			continue
		}
		// skip non-route decorators like @Controller, @Module, @Injectable
		paren := strings.IndexByte(text, '(')
		decoratorName := text[1:]
		if paren > 0 {
			decoratorName = text[1:paren]
		}
		httpMethod, ok := nestRouteMethods[decoratorName]
		if !ok {
			continue
		}
		args := decoratorArgs(text, decoratorName)
		if args == "" {
			continue
		}
		args = strings.Trim(args, `'"\x60`)
		events = append(events, nestRouteEvent{
			method:  httpMethod,
			path:    args,
			handler: tsDecoratorHandlerName(n, src),
			line:    int(n.StartPoint().Row) + 1,
		})
	}
	return events
}

// decoratorArgs extracts the args part from @Name(args)
func decoratorArgs(text, name string) string {
	prefix := "@" + name + "("
	idx := strings.Index(text, prefix)
	if idx < 0 {
		return ""
	}
	start := idx + len(prefix)
	end := strings.LastIndex(text, ")")
	if end <= start {
		return ""
	}
	return text[start:end]
}
