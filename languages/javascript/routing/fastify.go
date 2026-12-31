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

var jsFastifyObjectMethodValueRe = regexp.MustCompile(`(?i)method\s*:\s*(\[[^\]]+\]|['"][^'"]+['"])`)
var jsFastifyObjectMethodTokenRe = regexp.MustCompile(`['"]([A-Za-z]+)['"]`)
var jsFastifyObjectURLRe = regexp.MustCompile(`url\s*:\s*['"]([^'"]+)['"]`)
var jsFastifyObjectHandlerRe = regexp.MustCompile(`handler\s*:\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*)`)
var jsFastifyDirectReceiverRe = regexp.MustCompile(`(?m)(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*require\s*\(\s*['"]fastify['"]\s*\)\s*\(`)
var jsFastifyImportRe = regexp.MustCompile(`(?m)import\s+([A-Za-z_$][\w$]*)\s+from\s+['"]fastify['"]`)
var jsFastifyRegisterPrefixRe = regexp.MustCompile(`(?ms)\b([A-Za-z_$][\w$]*)\.register\s*\([^)]*?\bprefix\s*:\s*['"]([^'"]+)['"]`)
var jsFastifyPluginMountRe = regexp.MustCompile(`(?ms)\b([A-Za-z_$][\w$]*)\.register\s*\(\s*([^,\s]+)[^)]*?\bprefix\s*:\s*['"]([^'"]+)['"]`)
var jsFastifyExportFunctionRe = regexp.MustCompile(`(?ms)(?:module\.exports|exports\.default)\s*=\s*(?:async\s+)?function(?:\s+([A-Za-z_$][\w$]*))?\s*\(\s*([A-Za-z_$][\w$]*)`)
var jsFastifyESExportFunctionRe = regexp.MustCompile(`(?ms)export\s+default\s+(?:async\s+)?function(?:\s+([A-Za-z_$][\w$]*))?\s*\(\s*([A-Za-z_$][\w$]*)`)
var jsFastifyExportArrowRe = regexp.MustCompile(`(?ms)(?:module\.exports|exports\.default)\s*=\s*(?:async\s*)?\(\s*([A-Za-z_$][\w$]*)\s*\)\s*=>`)

// emitJSFastifyRoutes emits Fastify method and object registrations with explicit framework evidence.
func emitJSFastifyRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "fastify") {
		return
	}
	receivers := jsFastifyReceivers(text)
	prefixes := jsFastifyRegisterPrefixes(text)
	var events []expressRouteEvent
	for _, call := range index.Nodes("call_expression") {
		if fact, ok := jsts.RouterMiddlewareFact(call, src, basetypes.FrameworkFastify); ok && receivers[fact.RouterSymbol] {
			jsts.EmitRouterMiddlewareFact(fact, em, basetypes.LanguageJavaScript)
		}
		function := call.ChildByFieldName("function")
		if function == nil || function.Type() != "member_expression" {
			continue
		}
		property := function.ChildByFieldName("property")
		arguments := call.ChildByFieldName("arguments")
		if property == nil || arguments == nil {
			continue
		}
		method := strings.ToUpper(property.Content(src))
		objectNode := function.ChildByFieldName("object")
		router := ""
		if objectNode != nil {
			router = objectNode.Content(src)
		}
		if !receivers[router] {
			continue
		}
		if method == "ROUTE" {
			if object := firstJSObjectArgument(arguments); object != nil {
				text := object.Content(src)
				urlMatch := jsFastifyObjectURLRe.FindStringSubmatch(text)
				if urlMatch != nil {
					handlers := []string(nil)
					if match := jsFastifyObjectHandlerRe.FindStringSubmatch(text); match != nil {
						handlers = []string{match[1]}
					}
					for _, objectMethod := range jsFastifyObjectMethods(text) {
						rawPath := urlMatch[1]
						events = append(events, expressRouteEvent{method: objectMethod, path: jsFastifyPathWithPrefix(prefixes[router], rawPath), rawPath: rawPath, handlers: handlers, participants: jsts.FastifyRouteParticipants(call, src), line: int(call.StartPoint().Row) + 1, col: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), router: router})
					}
				}
			}
			continue
		}
		if !expressRouteMethods[strings.ToLower(method)] {
			continue
		}
		if path, ok := detectJSRouteExpr(call, src); ok {
			rawPath := path
			events = append(events, expressRouteEvent{method: method, path: jsFastifyPathWithPrefix(prefixes[router], rawPath), rawPath: rawPath, handlers: jsRouteHandlers(call, src), participants: jsts.FastifyRouteParticipants(call, src), line: int(call.StartPoint().Row) + 1, col: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), router: router})
		}
	}
	emitJSFrameworkRoutes(events, basetypes.FrameworkFastify, em)
	emitJSFastifyRouterFacts(text, em)
}

// jsFastifyRegisterPrefixes extracts unambiguous same-file register prefixes.
func jsFastifyRegisterPrefixes(source string) map[string]string {
	prefixes := make(map[string]string)
	for _, match := range jsFastifyRegisterPrefixRe.FindAllStringSubmatch(source, -1) {
		if previous, exists := prefixes[match[1]]; exists && previous != match[2] {
			prefixes[match[1]] = ""
			continue
		}
		prefixes[match[1]] = match[2]
	}
	return prefixes
}

// jsFastifyPathWithPrefix joins a known same-file Fastify registration prefix.
func jsFastifyPathWithPrefix(prefix, path string) string {
	if prefix == "" {
		return path
	}
	return strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(path, "/")
}

// jsFastifyReceivers resolves variables constructed from an imported Fastify factory.
func jsFastifyReceivers(source string) map[string]bool {
	receivers := map[string]bool{}
	for _, match := range jsFastifyDirectReceiverRe.FindAllStringSubmatch(source, -1) {
		receivers[match[1]] = true
	}
	for _, imported := range jsFastifyImportRe.FindAllStringSubmatch(source, -1) {
		constructor := regexp.MustCompile(`(?m)(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*` + regexp.QuoteMeta(imported[1]) + `\s*\(`)
		for _, match := range constructor.FindAllStringSubmatch(source, -1) {
			receivers[match[1]] = true
		}
	}
	for _, parameter := range jsFastifyExportParameters(source) {
		receivers[parameter] = true
	}
	return receivers
}

// jsFastifyExportParameters returns plugin parameters that represent Fastify receivers.
func jsFastifyExportParameters(source string) []string {
	var parameters []string
	for _, match := range jsFastifyExportFunctionRe.FindAllStringSubmatch(source, -1) {
		parameters = append(parameters, match[2])
	}
	for _, match := range jsFastifyESExportFunctionRe.FindAllStringSubmatch(source, -1) {
		parameters = append(parameters, match[2])
	}
	for _, match := range jsFastifyExportArrowRe.FindAllStringSubmatch(source, -1) {
		parameters = append(parameters, match[1])
	}
	return parameters
}

// emitJSFastifyRouterFacts emits export and register facts for resolver propagation.
func emitJSFastifyRouterFacts(source string, em *tsemitter.NodeEmitter) {
	facts := append(jsFastifyExportFacts(source, em.FilePath), jsFastifyMountFacts(source)...) //nolint: gocritic
	seen := map[string]bool{}
	for _, fact := range facts {
		fact.ScopeID = em.FileID
		name := basetypes.EventKindRouterFact + ":" + fact.Operation + ":" + fact.ParentRouter + ":" + fact.RouterSymbol + ":" + fact.NormalizedPath
		if seen[name] {
			continue
		}
		seen[name] = true
		id := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFastify, Name: name, FilePath: em.FilePath, IsResolved: true})
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguageJavaScript, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
	}
}

// jsFastifyExportFacts extracts exported plugin receiver aliases from one file.
func jsFastifyExportFacts(source, filePath string) []basetypes.RouterFact {
	name := jsFastifyModuleName(filePath)
	var facts []basetypes.RouterFact
	searchFrom := 0
	for _, match := range jsFastifyExportFunctionRe.FindAllStringSubmatch(source, -1) {
		if match[1] != "" {
			name = match[1]
		}
		facts = append(facts, jsFastifyExportFact(name, match[2], jsRouteMatchLine(source, match[0], &searchFrom)))
	}
	searchFrom = 0
	for _, match := range jsFastifyESExportFunctionRe.FindAllStringSubmatch(source, -1) {
		alias := name
		if match[1] != "" {
			alias = match[1]
		}
		facts = append(facts, jsFastifyExportFact(alias, match[2], jsRouteMatchLine(source, match[0], &searchFrom)))
	}
	searchFrom = 0
	for _, match := range jsFastifyExportArrowRe.FindAllStringSubmatch(source, -1) {
		facts = append(facts, jsFastifyExportFact(name, match[1], jsRouteMatchLine(source, match[0], &searchFrom)))
	}
	return facts
}

// jsFastifyExportFact builds an exported plugin RouterFact.
func jsFastifyExportFact(name, receiver string, line int) basetypes.RouterFact {
	return basetypes.RouterFact{Framework: basetypes.FrameworkFastify, FrameworkProof: "export_function", RouterSymbol: name, ParentRouter: receiver, Operation: basetypes.RouterOperationExport, Line: line, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved}
}

// jsFastifyMountFacts extracts register prefix facts from one file.
func jsFastifyMountFacts(source string) []basetypes.RouterFact {
	var facts []basetypes.RouterFact
	searchFrom := 0
	for _, match := range jsFastifyPluginMountRe.FindAllStringSubmatch(source, -1) {
		plugin := jsFastifyPluginSymbol(match[2])
		if plugin == "" {
			continue
		}
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkFastify, FrameworkProof: "register_plugin_prefix", RouterSymbol: plugin, ParentRouter: match[1], Operation: basetypes.RouterOperationMount, RawPath: match[3], NormalizedPath: match[3], Line: jsRouteMatchLine(source, match[0], &searchFrom), Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	return facts
}

// jsFastifyPluginSymbol normalizes an identifier or require path to an export alias.
func jsFastifyPluginSymbol(value string) string {
	value = strings.TrimSpace(value)
	if regexp.MustCompile(`^[A-Za-z_$][\w$]*$`).MatchString(value) {
		return value
	}
	pathMatch := regexp.MustCompile(`['"]([^'"]+)['"]`).FindStringSubmatch(value)
	if len(pathMatch) == 2 {
		return jsFastifyModuleName(pathMatch[1])
	}
	return ""
}

// jsFastifyModuleName derives a stable default export alias from a module path.
func jsFastifyModuleName(filePath string) string {
	base := filepath.Base(filePath)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	if base == "index" {
		base = filepath.Base(filepath.Dir(filePath))
	}
	return base
}

// firstJSObjectArgument returns the first object literal argument.
func firstJSObjectArgument(arguments *sitter.Node) *sitter.Node {
	for index := 0; index < int(arguments.NamedChildCount()); index++ {
		argument := arguments.NamedChild(index)
		if argument != nil && argument.Type() == "object" {
			return argument
		}
	}
	return nil
}

// emitJSFrameworkRoutes materializes normalized JavaScript route events.
func emitJSFrameworkRoutes(events []expressRouteEvent, framework string, em *tsemitter.NodeEmitter) {
	seen := map[string]struct{}{}
	for _, event := range events {
		canonical, params := graphrelations.NormalizeRoutePath(event.path)
		method := strings.ToUpper(event.method)
		contractID := graphrelations.BuildContractID("http", method, canonical)
		routeID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: framework, Name: canonical, QualName: contractID, FilePath: em.FilePath, StartLine: event.line, StartCol: event.col, Language: basetypes.LanguageJavaScript, IsResolved: true})
		if _, exists := seen[routeID]; exists {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind: basetypes.EventKindRoute, basetypes.MetaPath: canonical,
			basetypes.MetaHTTPMethod: method, basetypes.MetaFramework: framework,
			basetypes.MetaContractID: contractID, basetypes.MetaRouterOperation: basetypes.RouterOperationRoute,
			basetypes.MetaRouterSymbol: event.router, basetypes.MetaRouterScopeID: em.FileID,
			basetypes.MetaRouterRawPath: event.path, basetypes.MetaRouterFrameworkProof: "fastify_import_constructor",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if len(event.handlers) > 0 {
			meta[basetypes.MetaRouteHandlers] = event.handlers
		}
		if len(event.participants) > 0 {
			meta[basetypes.MetaRouteParticipants] = event.participants
			meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
		}
		if len(params) > 0 {
			meta[basetypes.MetaPathParams] = params
		}
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, ID: routeID, Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath, Language: basetypes.LanguageJavaScript, StartLine: event.line, StartCol: event.col, EndLine: event.line, Meta: meta}))
	}
}

// jsFastifyObjectMethods returns every method declared by a Fastify object route.
func jsFastifyObjectMethods(objectText string) []string {
	value := jsFastifyObjectMethodValueRe.FindStringSubmatch(objectText)
	if len(value) != 2 {
		return nil
	}
	var methods []string
	for _, token := range jsFastifyObjectMethodTokenRe.FindAllStringSubmatch(value[1], -1) {
		method := strings.ToUpper(token[1])
		if method == "ALL" {
			method = "ANY"
		}
		methods = append(methods, method)
	}
	return methods
}
