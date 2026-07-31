package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitTSClosureNodes traverses arrow_function closures in the function body, emitting:
//   - KindClosure node (with is_closure meta)
//   - EdgeMemberOf pointing to the outer function
//   - EdgeCaptures for captured outer variables
func (h *TSHandler) emitTSClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkTSNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "arrow_function" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		closureName := basetypes.MakeClosureName(startLine)
		node := &basetypes.Node{
			Kind:      basetypes.KindClosure,
			Name:      closureName,
			FilePath:  filePath,
			StartLine: startLine,
			StartCol:  int(n.StartPoint().Column),
			EndLine:   int(n.EndPoint().Row) + 1,
			EndCol:    int(n.EndPoint().Column),
			Language:  basetypes.LanguageTypeScript,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
		}
		node = em.PrepareNode(node)
		closureID := node.ID
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       closureID,
			To:         ownerID,
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		h.emitTSClosureCaptures(closureID, n, src, filePath, result, em.Context)
		return false
	})
}

// emitTSClosureCaptures detects free variables in closures and emits EdgeCaptures
func (h *TSHandler) emitTSClosureCaptures(closureID string, arrowFn *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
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
	walkTSNodes(body, func(n *sitter.Node) bool {
		if n.Type() == "arrow_function" || n.Type() == "function_declaration" {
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
		// skip function/method definition names
		if isTSFuncDeclName(n) {
			return true
		}
		if locals[name] {
			return true
		}
		if seen[name] {
			return true
		}
		seen[name] = true
		edge := &basetypes.Edge{
			From:       closureID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, IsResolved: false}, pc),
			Kind:       basetypes.EdgeCaptures,
			SourceFile: filePath,
			Line:       int(n.StartPoint().Row) + 1,
			Origin:     basetypes.OriginASTInferred,
			Meta:       map[string]any{basetypes.MetaName: name},
		}
		result.AddEdge(edge)
		return true
	})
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
			if n.Type() == "arrow_function" || n.Type() == "function_declaration" {
				return false
			}
			if n.Type() == "identifier" {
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
		if n.Type() == "arrow_function" || n.Type() == "function_declaration" {
			return false
		}
		switch n.Type() {
		case "lexical_declaration", "variable_declaration":
			for i := 0; i < int(n.NamedChildCount()); i++ {
				decl := n.NamedChild(i)
				if decl == nil || decl.Type() != "variable_declarator" {
					continue
				}
				if name := decl.ChildByFieldName("name"); name != nil {
					addIdentNames(name)
				}
			}
		case "function_declaration":
			for i := 0; i < int(n.NamedChildCount()); i++ {
				child := n.NamedChild(i)
				if child != nil && child.Type() == "identifier" {
					locals[child.Content(src)] = true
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
	walkTSNodes(pattern, func(n *sitter.Node) bool {
		if n.Type() == "identifier" {
			locals[n.Content(src)] = true
		}
		return true
	})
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

// isTSFuncDeclName checks if this is a name in a function/method declaration
func isTSFuncDeclName(n *sitter.Node) bool {
	if n == nil {
		return false
	}
	p := n.Parent()
	if p == nil {
		return false
	}
	if p.Type() == "function_declaration" && n.Type() == "identifier" {
		return true
	}
	if p.Type() == "method_definition" && n.Type() == "property_identifier" {
		return true
	}
	return false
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

// tsFuncBody finds the function/method body from the root node
func tsFuncBody(n *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	var findDecl func(*sitter.Node) *sitter.Node
	findDecl = func(node *sitter.Node) *sitter.Node {
		if node == nil {
			return nil
		}
		startLine := int(node.StartPoint().Row) + 1
		endLine := int(node.EndPoint().Row) + 1
		if startLine == n.StartLine && endLine == n.EndLine {
			if body := node.ChildByFieldName("body"); body != nil {
				return body
			}
			return nil
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if found := findDecl(node.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	return findDecl(root)
}
