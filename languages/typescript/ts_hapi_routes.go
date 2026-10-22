// Package typescript Hapi object route detection
package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Hapi: server.route({ method: 'GET', path: '/users/{id}', handler: fn })
// method can be a string or array ["GET", "POST"]

// emitHapiRoutes scans indexed call expressions for Hapi object route patterns.
func (h *TSHandler) emitHapiRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "hapi") && !strings.Contains(text, "@hapi") {
		return
	}
	receivers := tsHapiReceivers(index, src)
	for _, call := range index.Nodes("call_expression") {
		if !receivers[tsCallReceiver(call, src)] {
			continue
		}
		object := routeObjectArgument(call, src)
		if object == nil {
			continue
		}
		pathNode := tsRouteObjectField(object, src, "path")
		if pathNode == nil || (pathNode.Type() != "string" && pathNode.Type() != "template_string") {
			continue
		}
		path := tsWSStaticPath(pathNode, src)
		if path == "" {
			continue
		}
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)

		for _, method := range tsRouteObjectMethods(tsRouteObjectField(object, src, "method"), src) {
			contractID := graphrelations.BuildContractID("http", method, canonical)
			meta := map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindRoute,
				basetypes.MetaPath:       canonical,
				basetypes.MetaHTTPMethod: method,
				basetypes.MetaFramework:  basetypes.FrameworkHapi,
				basetypes.MetaContractID: contractID,
			}
			if handler := tsRouteObjectField(object, src, "handler"); handler != nil && (handler.Type() == "identifier" || handler.Type() == "member_expression") {
				meta[basetypes.MetaRouteHandlers] = []string{handler.Content(src)}
			}
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			line := int(call.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
			em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				Kind: basetypes.KindEvent, Name: canonical, QualName: method + ":" + canonical,
				Ecosys: basetypes.FrameworkHapi, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
				StartLine: line, EndLine: line, StartCol: col, EndCol: col,
				Meta: meta,
			}))
		}
	}
}

// tsHapiReceivers recognizes server variables created from an imported Hapi factory.
func tsHapiReceivers(index *basetypes.SyntaxFacts, src []byte) map[string]bool {
	imports := map[string]bool{}
	for _, statement := range index.Nodes("import_statement") {
		path := statement.ChildByFieldName("source")
		if path == nil || tsWSStaticPath(path, src) != "@hapi/hapi" {
			continue
		}
		for _, binding := range tsImportBindings(statement, src) {
			if binding.Alias != "" && (binding.ImportedName == "default" || binding.ImportedName == "*") {
				imports[binding.Alias] = true
			}
		}
	}
	receivers := map[string]bool{}
	for _, declaration := range index.Nodes("variable_declarator") {
		name := declaration.ChildByFieldName("name")
		value := declaration.ChildByFieldName("value")
		if name == nil || name.Type() != "identifier" || value == nil || value.Type() != "call_expression" {
			continue
		}
		function := value.ChildByFieldName("function")
		if !tsHapiFactoryCall(function, src, imports) {
			continue
		}
		receivers[name.Content(src)] = true
	}
	return receivers
}

// tsHapiFactoryCall checks the imported namespace and server method exactly.
func tsHapiFactoryCall(function *sitter.Node, src []byte, imports map[string]bool) bool {
	if function == nil || function.Type() != "member_expression" {
		return false
	}
	object := function.ChildByFieldName("object")
	property := function.ChildByFieldName("property")
	return object != nil && object.Type() == "identifier" && imports[object.Content(src)] && property != nil && property.Content(src) == "server"
}
