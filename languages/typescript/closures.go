package typescript

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// repairTSFunctionBodies replaces line-only matches with exact emitted callable positions.
func repairTSFunctionBodies(root *sitter.Node, result *basetypes.ExtractionResult, bodies *functions.FunctionBodyIndex) {
	if root == nil || result == nil || bodies == nil {
		return
	}
	walkTSNodes(root, func(decl *sitter.Node) bool {
		switch decl.Type() {
		case "function_declaration", "generator_function_declaration", "method_definition":
		default:
			return true
		}
		body := decl.ChildByFieldName("body")
		if body == nil {
			return true
		}
		line := int(decl.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column)
		endLine := int(decl.EndPoint().Row) + 1
		for _, node := range result.Nodes {
			if node == nil || (node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod) {
				continue
			}
			if node.StartLine != line || node.StartCol != col || node.EndLine != endLine {
				continue
			}
			if _, exists := bodies.ByID[node.ID]; !exists {
				bodies.Order = append(bodies.Order, node.ID)
			}
			bodies.ByID[node.ID] = functions.FunctionBody{Declaration: decl, Body: body, StartLine: line}
			break
		}
		return true
	})
}

// indexTSClosureNodes creates stable closure identities before call extraction.
func (h *TSHandler) indexTSClosureNodes(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx, bodies *functions.FunctionBodyIndex) {
	hc, _ := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if hc == nil || bodies == nil {
		return
	}
	hc.closureSyntaxIDs = make(map[uint32]string)
	for _, owner := range em.Result.Nodes {
		if owner == nil || (owner.Kind != basetypes.KindFunction && owner.Kind != basetypes.KindMethod) || owner.FilePath != em.FilePath {
			continue
		}
		if entry, ok := bodies.ByID[owner.ID]; ok {
			h.emitTSClosureNodes(entry.Body, em, hc.closureSyntaxIDs, bodies)
		}
	}
	walkTSNodes(em.Root, func(field *sitter.Node) bool {
		if field.Type() != "public_field_definition" {
			return true
		}
		if value := field.ChildByFieldName("value"); value != nil {
			h.emitTSClosureNodes(value, em, hc.closureSyntaxIDs, bodies)
		}
		return false
	})
	owners := make(map[string]string)
	for id, entry := range bodies.ByID {
		if entry.Declaration != nil && entry.Declaration.Type() == operationSyntaxArrowFunction {
			owners[id] = hc.closureSyntaxIDs[entry.Declaration.StartByte()]
		}
	}
	em.RebindCallableParameters(owners)
}

// emitTSClosureNodes records arrow and function expression identities.
func (h *TSHandler) emitTSClosureNodes(body *sitter.Node, em *tsemitter.NodeEmitter, syntaxIDs map[uint32]string, bodies *functions.FunctionBodyIndex) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkTSNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "arrow_function" && n.Type() != "function_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		if syntaxIDs[n.StartByte()] != "" {
			return false
		}
		closureName := langnaming.MakeClosureName(startLine)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: closureName, FilePath: filePath,
			StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
			EndLine: int(n.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(n.EndPoint().Column),
			Language: basetypes.LanguageTypeScript, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		closureID := node.ID
		result.AddNode(node)
		syntaxIDs[n.StartByte()] = closureID
		if parameters := n.ChildByFieldName("parameters"); parameters != nil {
			h.emitTSClosureNodes(parameters, em, syntaxIDs, bodies)
		}
		if parameter := n.ChildByFieldName("parameter"); parameter != nil {
			h.emitTSClosureNodes(parameter, em, syntaxIDs, bodies)
		}
		if arrowBody := n.ChildByFieldName("body"); arrowBody != nil {
			bodies.ByID[closureID] = functions.FunctionBody{Declaration: n, Body: arrowBody, StartLine: startLine}
			bodies.Order = append(bodies.Order, closureID)
			h.emitTSClosureNodes(arrowBody, em, syntaxIDs, bodies)
		}
		return false
	})
}

// emitTSClosureFacts emits ownership and captures for indexed closures.
func (h *TSHandler) emitTSClosureFacts(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, syntaxIDs map[uint32]string) {
	walkTSNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "arrow_function" && n.Type() != "function_expression" {
			return true
		}
		closureID := syntaxIDs[n.StartByte()]
		if closureID == "" {
			return false
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: closureID, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf,
			SourceFile: em.FilePath, Line: int(n.StartPoint().Row) + 1, Origin: basetypes.OriginASTResolved,
		}))
		h.emitTSClosureCaptures(closureID, n, src, em.FilePath, em.Result, em)
		if parameters := n.ChildByFieldName("parameters"); parameters != nil {
			h.emitTSClosureFacts(closureID, parameters, src, em, syntaxIDs)
		}
		if parameter := n.ChildByFieldName("parameter"); parameter != nil {
			h.emitTSClosureFacts(closureID, parameter, src, em, syntaxIDs)
		}
		if nestedBody := n.ChildByFieldName("body"); nestedBody != nil {
			h.emitTSClosureFacts(closureID, nestedBody, src, em, syntaxIDs)
		}
		return false
	})
}

// emitTSClosureCaptures detects free variables in closures and emits EdgeCaptures
func (h *TSHandler) emitTSClosureCaptures(closureID string, arrowFn *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if arrowFn == nil {
		return
	}
	body := arrowFn.ChildByFieldName("body")
	if body == nil {
		return
	}
	locals := map[string]bool{}
	collectTSClosureLocals(arrowFn, src, locals)

	seen := map[string]bool{}
	visitCapture := func(n *sitter.Node) bool {
		if tsFunctionLike(n) {
			return false
		}
		if n.Type() != "identifier" {
			return true
		}
		if !isTSClosureCapture(n) {
			return true
		}
		name := n.Content(src)
		if name == "" || name == "_" || isTSBuiltinOrKeyword(name) {
			return true
		}
		if tsCatchBindsIdentifier(n, name, src) {
			return true
		}
		if locals[name] || tsClosureLocalVisible(n, arrowFn, name, src) {
			return true
		}
		if seen[name] {
			return true
		}
		seen[name] = true
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: closureID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: name, Language: basetypes.LanguageTypeScript, IsResolved: false},
			Kind: basetypes.EdgeCaptures, SourceFile: filePath, Line: int(n.StartPoint().Row) + 1,
			Origin: basetypes.OriginASTInferred, Meta: map[string]any{basetypes.MetaName: name},
		}))
		return true
	}
	walkTSNodes(body, visitCapture)
	// Default parameter expressions execute in the closure and can read outer bindings.
	walkTSNodes(arrowFn, func(node *sitter.Node) bool {
		if node.Equal(body) {
			return false
		}
		if node.Type() != "assignment_pattern" && node.Type() != "object_assignment_pattern" {
			return true
		}
		walkTSNodes(node.ChildByFieldName("right"), visitCapture)
		return false
	})
}

// tsClosureLocalVisible checks lexical bindings at the identifier's own scope.
func tsClosureLocalVisible(identifier, closure *sitter.Node, name string, src []byte) bool {
	for scope := identifier.Parent(); scope != nil && !scope.Equal(closure); scope = scope.Parent() {
		switch scope.Type() {
		case "statement_block", "switch_body":
			if tsDirectLexicalScopeBinds(scope, name, src) {
				return true
			}
		case "for_statement", "for_in_statement", "for_of_statement":
			if tsForScopeBinds(scope, name, src) {
				return true
			}
		}
	}
	return false
}

// tsCatchBindsIdentifier checks only the enclosing catch scope for its parameter.
func tsCatchBindsIdentifier(identifier *sitter.Node, name string, src []byte) bool {
	for ancestor := identifier.Parent(); ancestor != nil; ancestor = ancestor.Parent() {
		if ancestor.Type() != "catch_clause" {
			continue
		}
		parameter := ancestor.ChildByFieldName("parameter")
		if parameter == nil {
			return false
		}
		bound := false
		walkTSNodes(parameter, func(node *sitter.Node) bool {
			if (node.Type() == "identifier" || node.Type() == "shorthand_property_identifier_pattern") && node.Content(src) == name {
				bound = true
			}
			return true
		})
		return bound
	}
	return false
}

// collectTSClosureLocals collects all variable names declared inside the closure
func collectTSClosureLocals(arrowFn *sitter.Node, src []byte, locals map[string]bool) {
	if arrowFn == nil {
		return
	}
	addIdentNames := func(root *sitter.Node) {
		if root == nil {
			return
		}
		walkTSNodes(root, func(n *sitter.Node) bool {
			if tsFunctionLike(n) {
				return false
			}
			if n.Type() == "identifier" || n.Type() == "shorthand_property_identifier_pattern" {
				locals[n.Content(src)] = true
			}
			return true
		})
	}
	// parameter names
	if params := arrowFn.ChildByFieldName("parameters"); params != nil {
		for i := 0; i < int(params.NamedChildCount()); i++ {
			collectTSClosureParamLocal(params.NamedChild(i), src, locals)
		}
	}
	collectTSClosureParamLocal(arrowFn.ChildByFieldName("parameter"), src, locals)
	// local declarations inside the function body
	body := arrowFn.ChildByFieldName("body")
	if body == nil {
		return
	}
	walkTSNodes(body, func(n *sitter.Node) bool {
		if tsFunctionLike(n) {
			return false
		}
		switch n.Type() {
		case "variable_declaration":
			for i := 0; i < int(n.NamedChildCount()); i++ {
				decl := n.NamedChild(i)
				if decl == nil || decl.Type() != "variable_declarator" {
					continue
				}
				if name := decl.ChildByFieldName("name"); name != nil {
					addIdentNames(name)
				}
			}
		}
		return true
	})
}

func collectTSClosureParamLocal(param *sitter.Node, src []byte, locals map[string]bool) {
	if param == nil {
		return
	}
	switch param.Type() {
	case "identifier":
		locals[param.Content(src)] = true
	case "required_parameter", "optional_parameter":
		if pat := param.ChildByFieldName("pattern"); pat != nil {
			collectTSClosureBindingPattern(pat, src, locals)
		}
	case "rest_pattern":
		collectTSClosureBindingPattern(param, src, locals)
	}
}

func collectTSClosureBindingPattern(pattern *sitter.Node, src []byte, locals map[string]bool) {
	if pattern == nil {
		return
	}
	switch pattern.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		locals[pattern.Content(src)] = true
	case "required_parameter", "optional_parameter":
		collectTSClosureBindingPattern(pattern.ChildByFieldName("pattern"), src, locals)
	case "pair_pattern":
		collectTSClosureBindingPattern(pattern.ChildByFieldName("value"), src, locals)
	case "assignment_pattern", "object_assignment_pattern":
		collectTSClosureBindingPattern(pattern.ChildByFieldName("left"), src, locals)
	case "rest_pattern", "array_pattern", "object_pattern":
		for i := 0; i < int(pattern.NamedChildCount()); i++ {
			collectTSClosureBindingPattern(pattern.NamedChild(i), src, locals)
		}
	}
}

// isTSClosureCapture determines whether an identifier should be captured
func isTSClosureCapture(n *sitter.Node) bool {
	if n == nil {
		return false
	}
	parent := n.Parent()
	if parent == nil {
		return true
	}
	switch parent.Type() {
	case "required_parameter", "optional_parameter":
		return false
	case "variable_declarator":
		if name := parent.ChildByFieldName("name"); name != nil && name.Equal(n) {
			return false
		}
	case "function_declaration":
		return false
	case "method_definition":
		return false
	case "property_identifier":
		return false
	case "pair":
		if key := parent.ChildByFieldName("key"); key != nil && key.Equal(n) {
			return false
		}
	}
	return true
}

// isTSBuiltinOrKeyword checks if the name is a TypeScript/JS built-in identifier or keyword
func isTSBuiltinOrKeyword(name string) bool {
	switch name {
	case "undefined", "null", "true", "false", "this", "super",
		"NaN", "Infinity", "eval", "parseInt", "parseFloat",
		"isNaN", "isFinite", "decodeURI", "encodeURI",
		"console", "window", "global", "process", "document",
		"Array", "Object", "String", "Number", "Boolean",
		"Map", "Set", "Promise", "Symbol", "BigInt",
		"Math", "JSON", "Date", "RegExp", "Error",
		"Function", "ArrayBuffer", "DataView", "Proxy", "Reflect",
		"setTimeout", "setInterval", "clearTimeout", "clearInterval",
		"require", "module", "exports", "__dirname", "__filename",
		"globalThis", "Intl", "Buffer",
		"let", "const", "var", "function", "class", "import", "export",
		"return", "if", "else", "for", "while", "do", "switch", "case",
		"break", "continue", "throw", "try", "catch", "finally",
		"new", "typeof", "instanceof", "void", "delete", "in", "of",
		"async", "await", "yield", "from", "as", "implements",
		"interface", "type", "enum", "namespace",
		"declare", "abstract", "private", "protected", "public",
		"static", "readonly", "override", "unknown", "any",
		"never", "symbol":
		return true
	}
	return false
}

// walkTSNodes traverses AST nodes
func walkTSNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !visit(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkTSNodes(node.NamedChild(i), visit)
	}
}
