// Package typescript Fastify object route detection
package typescript

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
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
var fastifyRegisterPrefixRe = regexp.MustCompile(`(?ms)\b([A-Za-z_$][\w$]*)\.register\s*\([^)]*?\bprefix\s*:\s*['"]([^'"]+)['"]`)
var fastifyPluginMountRe = regexp.MustCompile(`(?ms)\b([A-Za-z_$][\w$]*)\.register\s*\(\s*([^,\s]+)[^)]*?\bprefix\s*:\s*['"]([^'"]+)['"]`)
var fastifyExportFunctionRe = regexp.MustCompile(`(?ms)(?:module\.exports|exports\.default)\s*=\s*(?:async\s+)?function(?:\s+([A-Za-z_$][\w$]*)?)\s*\(\s*([A-Za-z_$][\w$]*)`)
var fastifyESExportFunctionRe = regexp.MustCompile(`(?ms)export\s+default\s+(?:async\s+)?function(?:\s+([A-Za-z_$][\w$]*)?)\s*\(\s*([A-Za-z_$][\w$]*)`)
var fastifyExportArrowRe = regexp.MustCompile(`(?ms)(?:module\.exports|exports\.default)\s*=\s*(?:async\s*)?\(\s*([A-Za-z_$][\w$]*)\s*\)\s*=>`)

// emitFastifyRoutes scans indexed call expressions for Fastify object route patterns.
func (h *TSHandler) emitFastifyRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "fastify") {
		return
	}
	seen := make(map[string]struct{})
	receivers := tsFastifyReceivers(text)
	prefixes := tsFastifyRegisterPrefixes(text)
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
		rawPath := urlM[1]
		path := fastifyPathWithPrefix(prefixes[receiver], rawPath)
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
				basetypes.MetaRouterRawPath:         rawPath,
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
			line := int(call.StartPoint().Row) + 1
			node := &basetypes.Node{
				ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
				FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
				StartLine: line, EndLine: line,
				Meta: meta,
			}
			em.Result.AddNode(em.PrepareNode(node))
		}
	}
	searchFrom := 0
	for _, match := range fastifyCallRe.FindAllStringSubmatch(text, -1) {
		line := tsRouteMatchLine(text, match[0], &searchFrom)
		router, method, rawPath := match[1], strings.ToUpper(match[2]), match[3]
		if !receivers[router] {
			continue
		}
		path := fastifyPathWithPrefix(prefixes[router], rawPath)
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
			basetypes.MetaRouterRawPath: rawPath, basetypes.MetaRouterFrameworkProof: "fastify_import_constructor",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if len(match) > 4 && match[4] != "" {
			meta[basetypes.MetaRouteHandlers] = []string{match[4]}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFastify, Name: method + ":" + canonical, IsResolved: true}, em.Context)
		node := &basetypes.Node{ID: routeID, Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, StartLine: line, EndLine: line, Meta: meta}
		em.Result.AddNode(em.PrepareNode(node))
	}
	emitTSFastifyRouterFacts(text, em)
}

// tsFastifyRegisterPrefixes extracts unambiguous same-file register prefixes.
func tsFastifyRegisterPrefixes(source string) map[string]string {
	prefixes := make(map[string]string)
	for _, match := range fastifyRegisterPrefixRe.FindAllStringSubmatch(source, -1) {
		if previous, exists := prefixes[match[1]]; exists && previous != match[2] {
			prefixes[match[1]] = ""
			continue
		}
		prefixes[match[1]] = match[2]
	}
	return prefixes
}

// fastifyPathWithPrefix joins a known same-file Fastify registration prefix.
func fastifyPathWithPrefix(prefix, path string) string {
	if prefix == "" {
		return path
	}
	return strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(path, "/")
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
	for _, parameter := range tsFastifyExportParameters(source) {
		receivers[parameter] = true
	}
	return receivers
}

// tsFastifyExportParameters returns plugin parameters that represent Fastify receivers.
func tsFastifyExportParameters(source string) []string {
	var parameters []string
	for _, match := range fastifyExportFunctionRe.FindAllStringSubmatch(source, -1) {
		parameters = append(parameters, match[2])
	}
	for _, match := range fastifyESExportFunctionRe.FindAllStringSubmatch(source, -1) {
		parameters = append(parameters, match[2])
	}
	for _, match := range fastifyExportArrowRe.FindAllStringSubmatch(source, -1) {
		parameters = append(parameters, match[1])
	}
	return parameters
}

// emitTSFastifyRouterFacts emits export and register facts for resolver propagation.
func emitTSFastifyRouterFacts(source string, em *tsemitter.NodeEmitter) {
	facts := append(tsFastifyExportFacts(source, em.FilePath), tsFastifyMountFacts(source)...) //nolint: gocritic
	seen := map[string]bool{}
	for _, fact := range facts {
		fact.ScopeID = em.FileID
		name := basetypes.EventKindRouterFact + ":" + fact.Operation + ":" + fact.ParentRouter + ":" + fact.RouterSymbol + ":" + fact.NormalizedPath
		if seen[name] {
			continue
		}
		seen[name] = true
		id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFastify, Name: name, FilePath: em.FilePath, IsResolved: true}, em.Context)
		node := &basetypes.Node{ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}
		em.Result.AddNode(em.PrepareNode(node))
		em.Result.AddEdge(em.PrepareEdge(&basetypes.Edge{From: em.FileID, To: id, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
	}
}

// tsFastifyExportFacts extracts exported plugin receiver aliases from one file.
func tsFastifyExportFacts(source, filePath string) []basetypes.RouterFact {
	name := tsFastifyModuleName(filePath)
	var facts []basetypes.RouterFact
	searchFrom := 0
	for _, match := range fastifyExportFunctionRe.FindAllStringSubmatch(source, -1) {
		alias := name
		if match[1] != "" {
			alias = match[1]
		}
		facts = append(facts, tsFastifyExportFact(alias, match[2], tsRouteMatchLine(source, match[0], &searchFrom)))
	}
	searchFrom = 0
	for _, match := range fastifyESExportFunctionRe.FindAllStringSubmatch(source, -1) {
		alias := name
		if match[1] != "" {
			alias = match[1]
		}
		facts = append(facts, tsFastifyExportFact(alias, match[2], tsRouteMatchLine(source, match[0], &searchFrom)))
	}
	searchFrom = 0
	for _, match := range fastifyExportArrowRe.FindAllStringSubmatch(source, -1) {
		facts = append(facts, tsFastifyExportFact(name, match[1], tsRouteMatchLine(source, match[0], &searchFrom)))
	}
	return facts
}

// tsFastifyExportFact builds an exported plugin RouterFact.
func tsFastifyExportFact(name, receiver string, line int) basetypes.RouterFact {
	return basetypes.RouterFact{Framework: basetypes.FrameworkFastify, FrameworkProof: "export_function", RouterSymbol: name, ParentRouter: receiver, Operation: basetypes.RouterOperationExport, Line: line, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved}
}

// tsFastifyMountFacts extracts register prefix facts from one file.
func tsFastifyMountFacts(source string) []basetypes.RouterFact {
	var facts []basetypes.RouterFact
	searchFrom := 0
	for _, match := range fastifyPluginMountRe.FindAllStringSubmatch(source, -1) {
		plugin := tsFastifyPluginSymbol(match[2])
		if plugin == "" {
			continue
		}
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkFastify, FrameworkProof: "register_plugin_prefix", RouterSymbol: plugin, ParentRouter: match[1], Operation: basetypes.RouterOperationMount, RawPath: match[3], NormalizedPath: match[3], Line: tsRouteMatchLine(source, match[0], &searchFrom), Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	return facts
}

// tsFastifyPluginSymbol normalizes an identifier or require path to an export alias.
func tsFastifyPluginSymbol(value string) string {
	value = strings.TrimSpace(value)
	if regexp.MustCompile(`^[A-Za-z_$][\w$]*$`).MatchString(value) {
		return value
	}
	pathMatch := regexp.MustCompile(`['"]([^'"]+)['"]`).FindStringSubmatch(value)
	if len(pathMatch) == 2 {
		return tsFastifyModuleName(pathMatch[1])
	}
	return ""
}

// tsFastifyModuleName derives a stable default export alias from a module path.
func tsFastifyModuleName(filePath string) string {
	base := filepath.Base(filePath)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	if base == "index" {
		base = filepath.Base(filepath.Dir(filePath))
	}
	return base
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
