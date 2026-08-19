// Package typescript Fastify object route detection
package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Fastify: server.route({ method: 'GET', url: '/path', handler: fn })
// or: fastify.get("/path", fn), fastify.post("/path", fn) - already covered by Express regex

var fastifyMethodValueRe = regexp.MustCompile(`method\s*:\s*(\[[^\]]+\]|['"][^'"]+['"])`)
var fastifyMethodTokenRe = regexp.MustCompile(`['"]([A-Za-z]+)['"]`)
var fastifyURLRe = regexp.MustCompile(`url\s*:\s*['"]([^'"]+)['"]`)
var fastifyHandlerRe = regexp.MustCompile(`handler\s*:\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*)`)
var fastifyCallRe = regexp.MustCompile(`([A-Za-z_$][\w$]*)\.(get|post|put|delete|patch|options|head|all)\s*\(\s*['"\x60](/[^'"\x60]*)['"\x60](?:\s*,\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*))?`)

// emitFastifyRoutes scans indexed call expressions for Fastify object route patterns.
func (h *TSHandler) emitFastifyRoutes(index *langutils.SyntaxNodeIndex, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "fastify") {
		return
	}
	seen := make(map[string]struct{})
	receivers := tsFastifyReceivers(text)
	for _, call := range index.Nodes("call_expression") {
		receiver := tsCallReceiver(call, src)
		if !receivers[receiver] {
			continue
		}
		object := routeObjectArgument(call, src)
		if object == nil {
			continue
		}
		objectText := object.Content(src)
		urlM := fastifyURLRe.FindStringSubmatch(objectText)
		if urlM == nil {
			continue
		}
		path := urlM[1]
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)

		for _, method := range fastifyObjectMethods(objectText) {
			if method == "ALL" {
				method = "ANY"
			}
			contractID := graphrelations.BuildContractID("http", method, canonical)
			routeKey := contractID
			if _, ok := seen[routeKey]; ok {
				continue
			}
			seen[routeKey] = struct{}{}
			meta := map[string]any{
				basetypes.MetaEventKind:             basetypes.EventKindRoute,
				basetypes.MetaPath:                  canonical,
				basetypes.MetaHTTPMethod:            method,
				basetypes.MetaFramework:             basetypes.FrameworkFastify,
				basetypes.MetaContractID:            contractID,
				basetypes.MetaRouterOperation:       basetypes.RouterOperationRoute,
				basetypes.MetaRouterSymbol:          receiver,
				basetypes.MetaRouterScopeID:         em.FileID,
				basetypes.MetaRouterRawPath:         path,
				basetypes.MetaRouterFrameworkProof:  "fastify_import_constructor",
				basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
			}
			if handler := routeHandlerFromLine(objectText, fastifyHandlerRe); handler != "" {
				meta[basetypes.MetaRouteHandlers] = []string{handler}
			}
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFastify, Name: method + ":" + canonical, IsResolved: true}, em.Context)
			node := &basetypes.Node{
				ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
				FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, Meta: meta,
			}
			em.Result.AddNode(em.PrepareNode(node))
		}
	}
	for _, match := range fastifyCallRe.FindAllStringSubmatch(text, -1) {
		router, method, path := match[1], strings.ToUpper(match[2]), match[3]
		if !receivers[router] {
			continue
		}
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)
		contractID := graphrelations.BuildContractID("http", method, canonical)
		if _, ok := seen[contractID]; ok {
			continue
		}
		seen[contractID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind: basetypes.EventKindRoute, basetypes.MetaPath: canonical,
			basetypes.MetaHTTPMethod: method, basetypes.MetaFramework: basetypes.FrameworkFastify,
			basetypes.MetaContractID: contractID, basetypes.MetaRouterOperation: basetypes.RouterOperationRoute,
			basetypes.MetaRouterSymbol: router, basetypes.MetaRouterScopeID: em.FileID,
			basetypes.MetaRouterRawPath: path, basetypes.MetaRouterFrameworkProof: "fastify_import_constructor",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if len(match) > 4 && match[4] != "" {
			meta[basetypes.MetaRouteHandlers] = []string{match[4]}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFastify, Name: method + ":" + canonical, IsResolved: true}, em.Context)
		node := &basetypes.Node{ID: routeID, Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, Meta: meta}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

// tsFastifyReceivers resolves variables constructed from a Fastify import.
func tsFastifyReceivers(source string) map[string]bool {
	return jsLikeFastifyReceivers(source)
}

// jsLikeFastifyReceivers extracts Fastify factory assignments from TypeScript source.
func jsLikeFastifyReceivers(source string) map[string]bool {
	receivers := map[string]bool{}
	importRe := regexp.MustCompile(`(?m)import\s+([A-Za-z_$][\w$]*)\s+from\s+['"]fastify['"]`)
	for _, imported := range importRe.FindAllStringSubmatch(source, -1) {
		constructor := regexp.MustCompile(`(?m)(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*` + regexp.QuoteMeta(imported[1]) + `\s*\(`)
		for _, match := range constructor.FindAllStringSubmatch(source, -1) {
			receivers[match[1]] = true
		}
	}
	return receivers
}

// fastifyObjectMethods returns every method declared by a Fastify object route.
func fastifyObjectMethods(objectText string) []string {
	value := fastifyMethodValueRe.FindStringSubmatch(objectText)
	if len(value) != 2 {
		return nil
	}
	var methods []string
	for _, token := range fastifyMethodTokenRe.FindAllStringSubmatch(value[1], -1) {
		method := strings.ToUpper(token[1])
		if method == "ALL" {
			method = "ANY"
		}
		methods = append(methods, method)
	}
	return methods
}

// tsCallReceiver returns the receiver expression of a member call.
func tsCallReceiver(call *sitter.Node, src []byte) string {
	function := call.ChildByFieldName("function")
	if function == nil {
		return ""
	}
	object := function.ChildByFieldName("object")
	if object == nil {
		return ""
	}
	return object.Content(src)
}

// routeObjectArgument returns the first object literal passed to a member route call.
func routeObjectArgument(call *sitter.Node, src []byte) *sitter.Node {
	if call == nil {
		return nil
	}
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != "member_expression" {
		return nil
	}
	property := function.ChildByFieldName("property")
	if property == nil || property.Content(src) != "route" {
		return nil
	}
	arguments := call.ChildByFieldName("arguments")
	if arguments == nil {
		return nil
	}
	for index := 0; index < int(arguments.NamedChildCount()); index++ {
		argument := arguments.NamedChild(index)
		if argument != nil && argument.Type() == "object" {
			return argument
		}
	}
	return nil
}
