// Package typescript Fastify object route detection
package typescript

import (
	"path/filepath"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Fastify: server.route({ method: 'GET', url: '/path', handler: fn })
// or: fastify.get("/path", fn), fastify.post("/path", fn) - already covered by Express regex

// emitFastifyRoutes scans indexed call expressions for Fastify object route patterns.
func (h *TSHandler) emitFastifyRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	receivers, proven := tsFastifyReceivers(index, src)
	for _, call := range index.Nodes("call_expression") {
		receiver := tsCallReceiver(call, src)
		if !receivers[receiver] || tsFastifyReceiverShadowed(call, receiver, src, proven) {
			continue
		}
		if fact, ok := jsts.RouterMiddlewareFact(call, src, basetypes.FrameworkFastify); ok {
			jsts.EmitRouterMiddlewareFact(fact, em, basetypes.LanguageTypeScript)
		}
		object := routeObjectArgument(call, src)
		if object == nil {
			continue
		}
		pathNode := tsRouteObjectField(object, src, "url")
		if pathNode == nil || (pathNode.Type() != "string" && pathNode.Type() != "template_string") {
			continue
		}
		rawPath := tsWSStaticPath(pathNode, src)
		if rawPath == "" {
			continue
		}
		path := rawPath
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)

		for _, method := range tsRouteObjectMethods(tsRouteObjectField(object, src, "method"), src) {
			contractID := graphrelations.BuildContractID("http", method, canonical)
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
			if handler := tsRouteObjectField(object, src, "handler"); handler != nil && (handler.Type() == "identifier" || handler.Type() == "member_expression") {
				meta[basetypes.MetaRouteHandlers] = []string{handler.Content(src)}
			}
			meta[basetypes.MetaRouteParticipants] = jsts.FastifyRouteParticipants(call, src)
			meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			line := int(call.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
			em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				Kind: basetypes.KindEvent, Name: canonical, QualName: method + ":" + canonical,
				Ecosys: basetypes.FrameworkFastify, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
				StartLine: line, EndLine: line, StartCol: col, EndCol: col, Meta: meta,
			}))
		}
	}
	for _, call := range index.Nodes("call_expression") {
		function := call.ChildByFieldName("function")
		if function == nil || function.Type() != "member_expression" {
			continue
		}
		property := function.ChildByFieldName("property")
		if property == nil || !tsFastifyRouteMethod(property.Content(src)) {
			continue
		}
		router := tsCallReceiver(call, src)
		if !receivers[router] || tsFastifyReceiverShadowed(call, router, src, proven) {
			continue
		}
		args := call.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() == 0 {
			continue
		}
		rawPath := tsWSStaticPath(args.NamedChild(0), src)
		if !strings.HasPrefix(rawPath, "/") {
			continue
		}
		method := strings.ToUpper(property.Content(src))
		if method == "ALL" {
			method = "ANY"
		}
		path := rawPath
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)
		contractID := graphrelations.BuildContractID("http", method, canonical)
		meta := map[string]any{
			basetypes.MetaEventKind: basetypes.EventKindRoute, basetypes.MetaPath: canonical,
			basetypes.MetaHTTPMethod: method, basetypes.MetaFramework: basetypes.FrameworkFastify,
			basetypes.MetaContractID: contractID, basetypes.MetaRouterOperation: basetypes.RouterOperationRoute,
			basetypes.MetaRouterSymbol: router, basetypes.MetaRouterScopeID: em.FileID,
			basetypes.MetaRouterRawPath: rawPath, basetypes.MetaRouterFrameworkProof: "fastify_import_constructor",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if args.NamedChildCount() > 1 {
			handler := args.NamedChild(1)
			if handler != nil && (handler.Type() == "identifier" || handler.Type() == "member_expression") {
				meta[basetypes.MetaRouteHandlers] = []string{handler.Content(src)}
			}
		}
		meta[basetypes.MetaRouteParticipants] = jsts.FastifyRouteParticipants(call, src)
		meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		line := int(call.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindEvent, Name: canonical, QualName: method + ":" + canonical, Ecosys: basetypes.FrameworkFastify, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, StartLine: line, EndLine: line, StartCol: col, EndCol: col, Meta: meta}))
	}
	emitTSFastifyRouterFacts(index, src, em, receivers, proven)
}

// tsFastifyRouteMethod recognizes direct Fastify HTTP verb methods.
func tsFastifyRouteMethod(method string) bool {
	switch method {
	case "get", "post", "put", "delete", "patch", "options", "head", "all":
		return true
	}
	return false
}

// emitTSFastifyRouterFacts emits export and register facts for resolver propagation.
func emitTSFastifyRouterFacts(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter, receivers map[string]bool, proven map[uint32]bool) {
	facts := append(tsFastifyExportFacts(index, src, em.FilePath), tsFastifyMountFacts(index, src, receivers, proven)...) //nolint: gocritic
	seen := map[string]bool{}
	for _, fact := range facts {
		fact.ScopeID = em.FileID
		name := basetypes.EventKindRouterFact + ":" + fact.Operation + ":" + fact.ParentRouter + ":" + fact.RouterSymbol + ":" + fact.NormalizedPath
		if seen[name] {
			continue
		}
		seen[name] = true
		id := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: basetypes.FrameworkFastify, Name: name, FilePath: em.FilePath, IsResolved: true})
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, ID: id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, StartLine: fact.Line, EndLine: fact.Line, Meta: fact.Meta()}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeEmits, SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred}))
	}
}

// tsFastifyExportFacts extracts exported plugin receiver aliases from one file.
func tsFastifyExportFacts(index *basetypes.SyntaxFacts, src []byte, filePath string) []basetypes.RouterFact {
	moduleName := tsFastifyModuleName(filePath)
	var facts []basetypes.RouterFact
	for _, function := range index.All() {
		if function.Type() != "function_declaration" && function.Type() != "function_expression" && function.Type() != "arrow_function" {
			continue
		}
		if !tsFastifyDirectExport(function, src) {
			continue
		}
		parameters := function.ChildByFieldName("parameters")
		var parameter *sitter.Node
		if parameters != nil && parameters.NamedChildCount() > 0 {
			parameter = parameters.NamedChild(0)
		} else {
			parameter = function.ChildByFieldName("parameter")
		}
		receiver := tsParamName(parameter, src)
		if receiver == "" {
			continue
		}
		alias := moduleName
		if name := function.ChildByFieldName("name"); name != nil && name.Type() == "identifier" {
			alias = name.Content(src)
		}
		facts = append(facts, tsFastifyExportFact(alias, receiver, int(function.StartPoint().Row)+1))
	}
	return facts
}

// tsFastifyDirectExport accepts only callable values in a real export statement.
func tsFastifyDirectExport(function *sitter.Node, src []byte) bool {
	parent := function.Parent()
	if parent == nil {
		return false
	}
	if parent.Type() == "export_statement" {
		return strings.HasPrefix(strings.TrimSpace(parent.Content(src)), "export default")
	}
	if parent.Type() != "assignment_expression" {
		return false
	}
	left := parent.ChildByFieldName("left")
	return left != nil && (left.Content(src) == "module.exports" || left.Content(src) == "exports.default")
}

// tsFastifyExportFact builds an exported plugin RouterFact.
func tsFastifyExportFact(name, receiver string, line int) basetypes.RouterFact {
	return basetypes.RouterFact{Framework: basetypes.FrameworkFastify, FrameworkProof: "export_function", RouterSymbol: name, ParentRouter: receiver, Operation: basetypes.RouterOperationExport, Line: line, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved}
}

// tsFastifyMountFacts extracts static plugin mounts from actual register calls.
func tsFastifyMountFacts(index *basetypes.SyntaxFacts, src []byte, receivers map[string]bool, proven map[uint32]bool) []basetypes.RouterFact {
	var facts []basetypes.RouterFact
	for _, call := range index.Nodes("call_expression") {
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Type() != "member_expression" {
			continue
		}
		property := fn.ChildByFieldName("property")
		parent := fn.ChildByFieldName("object")
		if property == nil || property.Content(src) != "register" || parent == nil || parent.Type() != "identifier" || !receivers[parent.Content(src)] || tsFastifyReceiverShadowed(call, parent.Content(src), src, proven) {
			continue
		}
		args := call.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() < 2 {
			continue
		}
		plugin := tsFastifyPluginNode(args.NamedChild(0), src)
		options := args.NamedChild(1)
		if plugin == "" || options == nil || options.Type() != "object" {
			continue
		}
		prefixNode := tsRouteObjectField(options, src, "prefix")
		prefix := tsWSStaticPath(prefixNode, src)
		if prefix == "" {
			continue
		}
		facts = append(facts, basetypes.RouterFact{Framework: basetypes.FrameworkFastify, FrameworkProof: "register_plugin_prefix", RouterSymbol: plugin, ParentRouter: parent.Content(src), Operation: basetypes.RouterOperationMount, RawPath: prefix, NormalizedPath: prefix, Line: int(call.StartPoint().Row) + 1, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved})
	}
	return facts
}

// tsFastifyPluginNode accepts an identifier or a literal CommonJS require path.
func tsFastifyPluginNode(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "identifier" {
		return node.Content(src)
	}
	if node.Type() != "call_expression" {
		return ""
	}
	fn := node.ChildByFieldName("function")
	args := node.ChildByFieldName("arguments")
	if fn == nil || fn.Type() != "identifier" || fn.Content(src) != "require" ||
		!tsRuntimeNameVisibleAtCall(node, "require", src) || args == nil || args.NamedChildCount() != 1 {
		return ""
	}
	path := tsWSStaticPath(args.NamedChild(0), src)
	if path != "" {
		return tsFastifyModuleName(path)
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

// tsRouteObjectField reads a property after later writes in a route object.
func tsRouteObjectField(object *sitter.Node, src []byte, name string) *sitter.Node {
	var value *sitter.Node
	for i := 0; i < int(object.NamedChildCount()); i++ {
		pair := object.NamedChild(i)
		if pair == nil {
			continue
		}
		if pair.Type() == "spread_element" || pair.Type() == "shorthand_property_identifier" && pair.Content(src) == name {
			value = nil
			continue
		}
		if pair.Type() != "pair" && pair.Type() != "property_name_value_pair" {
			continue
		}
		key := pair.ChildByFieldName("key")
		if key == nil {
			continue
		}
		if key.Type() == "computed_property_name" {
			value = nil
			continue
		}
		keyText := strings.Trim(key.Content(src), "'\"")
		if key.Type() == "string" {
			keyText = tsStaticStringArg(key, src)
		}
		if keyText != name {
			continue
		}
		value = pair.ChildByFieldName("value")
	}
	return value
}

// tsRouteObjectMethods accepts complete static string values and arrays only.
func tsRouteObjectMethods(value *sitter.Node, src []byte) []string {
	if value == nil {
		return nil
	}
	if value.Type() == "array" {
		var methods []string
		for i := 0; i < int(value.NamedChildCount()); i++ {
			method := tsRouteObjectMethods(value.NamedChild(i), src)
			if len(method) != 1 {
				return nil
			}
			methods = append(methods, method[0])
		}
		return methods
	}
	if value.Type() != "string" && value.Type() != "template_string" {
		return nil
	}
	method := strings.ToUpper(tsWSStaticPath(value, src))
	if method == "ALL" {
		method = "ANY"
	}
	if method == "" || strings.IndexFunc(method, func(r rune) bool { return r < 'A' || r > 'Z' }) >= 0 {
		return nil
	}
	return []string{method}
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
	if arguments.NamedChildCount() == 0 {
		return nil
	}
	argument := arguments.NamedChild(0)
	if argument != nil && argument.Type() == "object" {
		return argument
	}
	return nil
}
