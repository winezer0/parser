package typescript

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
	receivers, proven := tsExpressReceivers(em.Root, src)
	callStarts := map[int]*sitter.Node{}
	walkTSNodes(em.Root, func(node *sitter.Node) bool {
		if node.Type() == "call_expression" {
			callStarts[int(node.StartByte())] = node
			fact, ok := jsts.RouterMiddlewareFact(node, src, basetypes.FrameworkExpress)
			if ok && receivers[fact.RouterSymbol] && !tsFastifyBindingShadowed(node, fact.RouterSymbol, src, proven, false) {
				jsts.EmitRouterMiddlewareFact(fact, em, basetypes.LanguageTypeScript)
			}
		}
		return true
	})
	for _, match := range expressRouteRe.FindAllStringSubmatchIndex(text, -1) {
		call := callStarts[match[0]]
		if call == nil {
			continue
		}
		group := func(index int) string {
			start, end := match[index*2], match[index*2+1]
			if start < 0 || end < 0 {
				return ""
			}
			return text[start:end]
		}
		if !receivers[group(1)] || tsFastifyBindingShadowed(call, group(1), src, proven, false) {
			continue
		}
		line := strings.Count(text[:match[0]], "\n") + 1
		method := strings.ToUpper(group(2))
		if method == "ALL" {
			method = "ANY"
		}
		rawPath := group(3)
		args := call.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() == 0 || tsWSStaticPath(args.NamedChild(0), src) != rawPath {
			continue
		}
		canonical, paramNames := graphrelations.NormalizeRoutePath(rawPath)
		contractID := graphrelations.BuildContractID("http", method, canonical)

		meta := map[string]any{
			basetypes.MetaEventKind:             basetypes.EventKindRoute,
			basetypes.MetaPath:                  canonical,
			basetypes.MetaHTTPMethod:            method,
			basetypes.MetaFramework:             basetypes.FrameworkExpress,
			basetypes.MetaContractID:            contractID,
			basetypes.MetaRouterOperation:       basetypes.RouterOperationRoute,
			basetypes.MetaRouterSymbol:          group(1),
			basetypes.MetaRouterScopeID:         em.FileID,
			basetypes.MetaRouterRawPath:         rawPath,
			basetypes.MetaRouterFrameworkProof:  "express_import_constructor",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if handler := group(4); handler != "" {
			meta[basetypes.MetaRouteHandlers] = []string{handler}
		}
		meta[basetypes.MetaRouteParticipants] = jsts.RouteArguments(call, src)
		meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindEvent, Name: canonical, Ecosys: "express",
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column),
			EndLine: line, EndCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), Meta: meta,
		}))
	}
	emitTSExpressRouterFacts(text, em, receivers, proven)
}

// tsExpressReceivers resolves variables created by executable Express factories.
func tsExpressReceivers(root *sitter.Node, src []byte) (map[string]bool, map[uint32]bool) {
	receivers := map[string]bool{}
	proven := map[uint32]bool{}
	walkTSNodes(root, func(node *sitter.Node) bool {
		if node.Type() != "variable_declarator" {
			return true
		}
		name := node.ChildByFieldName("name")
		value := node.ChildByFieldName("value")
		if name == nil || name.Type() != "identifier" || value == nil || value.Type() != "call_expression" {
			return true
		}
		fn := value.ChildByFieldName("function")
		if fn == nil {
			return true
		}
		if fn.Type() == "identifier" && fn.Content(src) == "express" {
			receivers[name.Content(src)] = true
			proven[node.StartByte()] = true
		}
		if fn.Type() == "member_expression" {
			object := fn.ChildByFieldName("object")
			property := fn.ChildByFieldName("property")
			if object != nil && property != nil && object.Content(src) == "express" && property.Content(src) == "Router" {
				receivers[name.Content(src)] = true
				proven[node.StartByte()] = true
			}
		}
		if fn.Type() == "call_expression" {
			inner := fn.ChildByFieldName("function")
			args := fn.ChildByFieldName("arguments")
			if inner != nil && inner.Type() == "identifier" && inner.Content(src) == "require" && tsRuntimeNameVisibleAtCall(fn, "require", src) && args != nil && args.NamedChildCount() == 1 && tsWSStaticPath(args.NamedChild(0), src) == "express" {
				receivers[name.Content(src)] = true
				proven[node.StartByte()] = true
			}
		}
		return true
	})
	return receivers, proven
}

// emitTSExpressRouterFacts emits local export and mount facts for cross-file resolution.
func emitTSExpressRouterFacts(source string, em *tsemitter.NodeEmitter, receivers map[string]bool, proven map[uint32]bool) {
	facts := tsExpressExportFacts(source, em.FilePath, em.Root)
	callStarts := map[int]*sitter.Node{}
	walkTSNodes(em.Root, func(node *sitter.Node) bool {
		if node.Type() == "call_expression" {
			callStarts[int(node.StartByte())] = node
		}
		return true
	})
	for _, match := range tsExpressMountRe.FindAllStringSubmatchIndex(source, -1) {
		call := callStarts[match[0]]
		if call == nil {
			continue
		}
		group := func(index int) string {
			return source[match[index*2]:match[index*2+1]]
		}
		parent := group(1)
		path := group(2)
		if !receivers[parent] || tsFastifyBindingShadowed(call, parent, []byte(source), proven, false) {
			continue
		}
		args := call.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() < 2 || tsWSStaticPath(args.NamedChild(0), []byte(source)) != path {
			continue
		}
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "use_mount", RouterSymbol: group(3), ParentRouter: parent, Operation: basetypes.RouterOperationMount, RawPath: path, NormalizedPath: path, Line: strings.Count(source[:match[0]], "\n") + 1, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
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
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
	}
}

// tsExpressExportFacts extracts direct router exports from executable statements.
func tsExpressExportFacts(source, filePath string, root *sitter.Node) []basetypes.RouterFact {
	var facts []basetypes.RouterFact
	alias := filepath.Base(filePath)
	alias = strings.TrimSuffix(alias, filepath.Ext(alias))
	exports, assignments := map[int]bool{}, map[int]bool{}
	defaultLine := 0
	walkTSNodes(root, func(node *sitter.Node) bool {
		if node.Type() == "export_statement" {
			exports[int(node.StartByte())] = true
			if defaultLine == 0 && strings.HasPrefix(strings.TrimSpace(node.Content([]byte(source))), "export default") {
				defaultLine = int(node.StartPoint().Row) + 1
			}
		}
		if node.Type() == "assignment_expression" {
			assignments[int(node.StartByte())] = true
		}
		return true
	})
	for _, match := range tsExpressExportRe.FindAllStringSubmatchIndex(source, -1) {
		if !assignments[match[0]] {
			continue
		}
		parent := source[match[2]:match[3]]
		if parent == "async" || parent == "function" {
			continue
		}
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "export_router", RouterSymbol: alias, ParentRouter: parent, Operation: basetypes.RouterOperationExport, Line: strings.Count(source[:match[0]], "\n") + 1, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	for _, match := range tsExpressESExportRe.FindAllStringSubmatchIndex(source, -1) {
		if !exports[match[0]] {
			continue
		}
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "export_router", RouterSymbol: alias, ParentRouter: source[match[2]:match[3]], Operation: basetypes.RouterOperationExport, Line: strings.Count(source[:match[0]], "\n") + 1, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	if len(facts) == 0 && defaultLine > 0 {
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkExpress, FrameworkProof: "export_router", RouterSymbol: alias, ParentRouter: alias, Operation: basetypes.RouterOperationExport, Line: defaultLine, Origin: basetypes.OriginASTInferredFallback, ResolutionState: basetypes.RouterResolutionCandidate})
	}
	return facts
}

// --- NestJS ---

type nestRouteEvent struct {
	method  string
	path    string
	handler string
	line    int
	col     int
}

type nestControllerPrefix struct {
	path      string
	confirmed bool
}

func (h *TSHandler) emitNestJSRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	// collect controller prefixes
	controllerPrefixes := detectNestControllerPrefixes(index, src, em.Result)

	events := detectNestRouteDecorators(index, src, em.Result)
	if len(events) == 0 {
		return
	}
	for _, e := range events {
		path := e.path
		// append controller prefix (if any)
		if prefix, ok := controllerPrefixes[e.line]; ok {
			if !prefix.confirmed {
				continue
			}
			if prefix.path != "" {
				path = strings.TrimRight(prefix.path, "/") + "/" + strings.TrimLeft(path, "/")
			}
		}
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)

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
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindEvent, Name: canonical, Ecosys: "nestjs",
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: e.line, StartCol: e.col, EndLine: e.line, EndCol: e.col, Meta: meta,
		}))
	}
}

// detectNestControllerPrefixes scans @Controller('prefix') decorators
func detectNestControllerPrefixes(index *basetypes.SyntaxFacts, src []byte, result *basetypes.ExtractionResult) map[int]nestControllerPrefix {
	prefixes := make(map[int]nestControllerPrefix)
	for _, n := range index.Nodes("decorator") {
		if !tsNestDecoratorImported(n, "Controller", "@nestjs/common", src, result) {
			continue
		}
		// find the first class definition after Controller
		sibling := n.NextNamedSibling()
		if parent := n.Parent(); parent != nil && parent.Type() == "class_declaration" {
			sibling = parent
		}
		if sibling == nil || sibling.Type() != "class_declaration" {
			continue
		}
		classLine := int(sibling.StartPoint().Row) + 1
		args, confirmed := tsNestStaticRouteArg(tsNestDecoratorArgument(n), src)
		if confirmed && args != "" && !strings.HasPrefix(args, "/") {
			args = "/" + args
		}
		// Associate the prefix only with decorators inside this class.
		endLine := int(sibling.EndPoint().Row) + 1
		for i := classLine; i <= endLine; i++ {
			prefixes[i] = nestControllerPrefix{path: args, confirmed: confirmed}
		}
	}
	return prefixes
}

// detectNestRouteDecorators scans @Get('/path'), @Post('/path') and similar decorators
func detectNestRouteDecorators(index *basetypes.SyntaxFacts, src []byte, result *basetypes.ExtractionResult) []nestRouteEvent {
	var events []nestRouteEvent
	for _, n := range index.Nodes("decorator") {
		httpMethod := ""
		for importedName, method := range nestRouteMethods {
			if tsNestDecoratorImported(n, importedName, "@nestjs/common", src, result) {
				httpMethod = method
				break
			}
		}
		if httpMethod == "" {
			continue
		}
		arg := tsNestDecoratorArgument(n)
		args, confirmed := tsNestStaticRouteArg(arg, src)
		if arg == nil || !confirmed {
			continue
		}
		events = append(events, nestRouteEvent{
			method:  httpMethod,
			path:    args,
			handler: tsDecoratorHandlerName(n, src),
			line:    int(n.StartPoint().Row) + 1,
			col:     basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
		})
	}
	return events
}

// tsNestStaticRouteArg accepts literal decorator paths, including an empty root.
func tsNestStaticRouteArg(arg *sitter.Node, src []byte) (string, bool) {
	if arg == nil {
		return "", true
	}
	path := tsWSStaticPath(arg, src)
	if path != "" {
		return path, true
	}
	raw := arg.Content(src)
	return "", raw == "''" || raw == `""` || raw == "``"
}
