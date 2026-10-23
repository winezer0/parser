package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessRoutes emits Express, NestJS, Fastify, Hapi, and tRPC registration facts.
func (h *TSHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.emitExpressRoutes(src, em)
	h.emitNestJSRoutes(index, src, em)
	h.emitFastifyRoutes(index, src, em)
	h.emitHapiRoutes(index, src, em)
	h.emitTRPCRoutes(index, src, em)
}

// tsFastifyReceivers resolves documented factory forms and exported plugin parameters.
func tsFastifyReceivers(index *basetypes.SyntaxFacts, src []byte) (map[string]bool, map[uint32]bool) {
	direct := map[string]bool{}
	required := map[string]bool{}
	requiredDeclarations := map[uint32]bool{}
	namespaces := map[string]bool{}
	for _, statement := range index.Nodes("import_statement") {
		path := statement.ChildByFieldName("source")
		if path == nil || tsWSStaticPath(path, src) != "fastify" {
			continue
		}
		for _, binding := range tsImportBindings(statement, src) {
			if binding.Alias == "" {
				continue
			}
			switch binding.ImportedName {
			case "default", "fastify":
				direct[binding.Alias] = true
			case "*":
				namespaces[binding.Alias] = true
			}
		}
	}
	receivers := map[string]bool{}
	proven := map[uint32]bool{}
	for _, declaration := range index.Nodes("variable_declarator") {
		name := declaration.ChildByFieldName("name")
		value := declaration.ChildByFieldName("value")
		if name == nil || name.Type() != "identifier" || value == nil || value.Type() != "call_expression" {
			continue
		}
		function := value.ChildByFieldName("function")
		if function == nil {
			continue
		}
		if function.Type() == "identifier" && function.Content(src) == "require" {
			args := value.ChildByFieldName("arguments")
			if args != nil && args.NamedChildCount() == 1 && tsWSStaticPath(args.NamedChild(0), src) == "fastify" && tsRuntimeNameVisibleAtCall(value, "require", src) {
				required[name.Content(src)] = true
				requiredDeclarations[declaration.StartByte()] = true
			}
			continue
		}
		if function.Type() == "identifier" && ((direct[function.Content(src)] && tsImportVisibleAtCall(value, function.Content(src), src)) || (required[function.Content(src)] && !tsFastifyBindingShadowed(value, function.Content(src), src, requiredDeclarations, false))) {
			receivers[name.Content(src)] = true
			proven[declaration.StartByte()] = true
			continue
		}
		if function.Type() == "member_expression" {
			object := function.ChildByFieldName("object")
			property := function.ChildByFieldName("property")
			if object != nil && property != nil && namespaces[object.Content(src)] && property.Content(src) == "fastify" && tsImportVisibleAtCall(value, object.Content(src), src) {
				receivers[name.Content(src)] = true
				proven[declaration.StartByte()] = true
			}
		}
	}
	for _, fact := range tsFastifyExportFacts(index, src, "") {
		receivers[fact.ParentRouter] = true
	}
	return receivers, proven
}

// tsFastifyReceiverParameterShadowed rejects unrelated callback parameters.
func tsFastifyReceiverShadowed(call *sitter.Node, receiver string, src []byte, proven map[uint32]bool) bool {
	return tsFastifyBindingShadowed(call, receiver, src, proven, true)
}

func tsFastifyBindingShadowed(call *sitter.Node, receiver string, src []byte, proven map[uint32]bool, allowExportedPlugin bool) bool {
	for parent := call.Parent(); parent != nil; parent = parent.Parent() {
		if tsFunctionLike(parent) && tsFastifyParameterBinds(parent, receiver, src) {
			return !allowExportedPlugin || !tsFastifyDirectExport(parent, src)
		}
		if parent.Type() != "statement_block" && parent.Type() != "program" && parent.Type() != "switch_body" {
			continue
		}
		found, valid := tsFastifyScopeBinding(parent, receiver, src, proven)
		if found {
			return !valid
		}
	}
	return false
}

func tsFastifyScopeBinding(scope *sitter.Node, name string, src []byte, proven map[uint32]bool) (bool, bool) {
	found, valid := false, false
	for i := 0; i < int(scope.NamedChildCount()); i++ {
		statement := scope.NamedChild(i)
		if statement.Type() == "export_statement" && statement.NamedChildCount() > 0 {
			statement = statement.NamedChild(0)
		}
		if statement.Type() != "lexical_declaration" && statement.Type() != "variable_declaration" {
			continue
		}
		for j := 0; j < int(statement.NamedChildCount()); j++ {
			declaration := statement.NamedChild(j)
			if declaration.Type() != "variable_declarator" || !tsBindingContains(declaration.ChildByFieldName("name"), name, src) {
				continue
			}
			if found {
				return true, false
			}
			found, valid = true, proven[declaration.StartByte()]
		}
	}
	return found, valid
}

func tsFastifyParameterBinds(function *sitter.Node, name string, src []byte) bool {
	if tsBindingContains(function.ChildByFieldName("parameter"), name, src) {
		return true
	}
	params := function.ChildByFieldName("parameters")
	if params == nil {
		return false
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		parameter := params.NamedChild(i)
		pattern := parameter.ChildByFieldName("pattern")
		if pattern == nil {
			pattern = parameter
		}
		if tsBindingContains(pattern, name, src) {
			return true
		}
	}
	return false
}

// tsDecoratorHandlerName returns the method name following a TypeScript decorator.
func tsDecoratorHandlerName(decorator *sitter.Node, src []byte) string {
	if decorator == nil {
		return ""
	}
	method := decorator.NextNamedSibling()
	if method == nil || method.Type() != "method_definition" {
		return ""
	}
	name := method.ChildByFieldName("name")
	if name == nil {
		return ""
	}
	return name.Content(src)
}
