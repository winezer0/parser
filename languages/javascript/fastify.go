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

var jsFastifyObjectMethodValueRe = regexp.MustCompile(`(?i)method\s*:\s*(\[[^\]]+\]|['"][^'"]+['"])`)
var jsFastifyObjectMethodTokenRe = regexp.MustCompile(`['"]([A-Za-z]+)['"]`)
var jsFastifyObjectURLRe = regexp.MustCompile(`url\s*:\s*['"]([^'"]+)['"]`)
var jsFastifyObjectHandlerRe = regexp.MustCompile(`handler\s*:\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*)`)
var jsFastifyDirectReceiverRe = regexp.MustCompile(`(?m)(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*require\s*\(\s*['"]fastify['"]\s*\)\s*\(`)
var jsFastifyImportRe = regexp.MustCompile(`(?m)import\s+([A-Za-z_$][\w$]*)\s+from\s+['"]fastify['"]`)

// emitJSFastifyRoutes emits Fastify method and object registrations with explicit framework evidence.
func (h *JSHandler) emitJSFastifyRoutes(index *langutils.SyntaxNodeIndex, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "fastify") {
		return
	}
	receivers := jsFastifyReceivers(text)
	var events []expressRouteEvent
	for _, call := range index.Nodes("call_expression") {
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
						events = append(events, expressRouteEvent{method: objectMethod, path: urlMatch[1], handlers: handlers, line: int(call.StartPoint().Row) + 1, router: router})
					}
				}
			}
			continue
		}
		if !expressRouteMethods[strings.ToLower(method)] {
			continue
		}
		if path, ok := detectJSRouteExpr(call, src); ok {
			events = append(events, expressRouteEvent{method: method, path: path, handlers: jsRouteHandlers(call, src), line: int(call.StartPoint().Row) + 1, router: router})
		}
	}
	emitJSFrameworkRoutes(events, basetypes.FrameworkFastify, em)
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
	return receivers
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
		if _, exists := seen[contractID]; exists {
			continue
		}
		seen[contractID] = struct{}{}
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
		if len(params) > 0 {
			meta[basetypes.MetaPathParams] = params
		}
		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: framework, Name: method + ":" + canonical, IsResolved: true}, em.Context)
		node := &basetypes.Node{ID: routeID, Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath, Language: basetypes.LanguageJavaScript, StartLine: event.line, EndLine: event.line, Meta: meta}
		em.Result.AddNode(em.PrepareNode(node))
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
