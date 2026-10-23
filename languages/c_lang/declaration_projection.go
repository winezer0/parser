package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	clexical "github.com/winezer0/parser/languages/c_lang/lexical"

	"github.com/winezer0/parser/languages/langutils/functions"
	sitter "github.com/winezer0/parser/tsitter"
)

type cBinding struct {
	name, typeName, raw  string
	key                  uint32
	declarator, typeNode *sitter.Node
	isParam              bool
}

type cDeclarationContext struct {
	declarations map[string][]cBinding
	sites        map[basetypes.LexicalPosition]*cBinding
	query        basetypes.LexicalQuery
}

// cBuildDeclarationContext indexes syntax by exact declaration position; callable lists only materialize graph locals.
func cBuildDeclarationContext(bodies *functions.FunctionBodyIndex, src []byte) *cDeclarationContext {
	env := &cDeclarationContext{declarations: make(map[string][]cBinding), sites: make(map[basetypes.LexicalPosition]*cBinding)}
	if bodies == nil {
		return env
	}
	for _, ownerID := range bodies.Order {
		entry := bodies.ByID[ownerID]
		if entry.Declaration == nil || entry.Body == nil {
			continue
		}
		if len(env.declarations[""]) == 0 {
			root := entry.Declaration
			for root.Parent() != nil {
				root = root.Parent()
			}
			env.collectLocals("", root, root, src)
		}
		env.addParameters(ownerID, entry.Declaration, entry.Body, src)
		env.collectLocals(ownerID, entry.Body, entry.Body, src)
	}
	for owner := range env.declarations {
		for i := range env.declarations[owner] {
			binding := &env.declarations[owner][i]
			if token := cDeclaratorIdentifier(binding.declarator); token != nil {
				env.sites[cPosition(token)] = binding
			}
		}
	}
	return env
}

// addParameters places parameters in the callable body's outer lexical scope.
func (env *cDeclarationContext) addParameters(ownerID string, fn, body *sitter.Node, src []byte) {
	params := cFindParameterList(fn.ChildByFieldName("declarator"))
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil || param.Type() != "parameter_declaration" {
			continue
		}
		typeNode := param.ChildByFieldName("type")
		name := cExtractParamName(param, src)
		if typeNode == nil || name == "" {
			continue
		}
		env.declarations[ownerID] = append(env.declarations[ownerID], cBinding{
			name: name, typeName: cNormalizeTypeName(typeNode.Content(src)), raw: cParameterTypeText(param, src),
			key:        param.StartByte(),
			declarator: param.ChildByFieldName("declarator"), typeNode: typeNode, isParam: true,
		})
	}
}

// collectLocals walks a callable's AST and records each local in its nearest block or for scope.
func (env *cDeclarationContext) collectLocals(ownerID string, node, scope *sitter.Node, src []byte) {
	if node == nil || node.Type() == "function_definition" {
		return
	}
	if node.Type() == "compound_statement" || node.Type() == "for_statement" {
		scope = node
	}
	if node.Type() == "declaration" {
		env.addLocalDeclaration(ownerID, node, scope, src)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		env.collectLocals(ownerID, node.NamedChild(i), scope, src)
	}
}

// addLocalDeclaration records each declarator independently, including uninitialized locals.
func (env *cDeclarationContext) addLocalDeclaration(ownerID string, node, scope *sitter.Node, src []byte) {
	typeNode := node.ChildByFieldName("type")
	typeName := cExtractDeclType(node, src)
	if typeNode == nil || typeName == "" || scope == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Equal(typeNode) {
			continue
		}
		declarator := child
		if child.Type() == "init_declarator" {
			declarator = child.ChildByFieldName("declarator")
		}
		if clexical.DeclaratorIsFunction(declarator) {
			continue
		}
		name := cExtractDeclaratorName(declarator, src)
		if name == "" {
			continue
		}
		env.declarations[ownerID] = append(env.declarations[ownerID], cBinding{
			name: name, typeName: typeName, raw: cDeclaredTypeText(node, typeNode, declarator, name, src),
			key:        declarator.StartByte(),
			declarator: declarator, typeNode: typeNode,
		})
	}
}

// resolve projects only the exact declaration selected by the shared lexical authority.
func (env *cDeclarationContext) resolve(ownerID, name string, use *sitter.Node) *cBinding {
	if env == nil || env.query == nil || use == nil || name == "" {
		return nil
	}
	selected := env.query.Lookup(name, cPosition(use))
	if selected.Binding.Name == "" || selected.State == basetypes.LexicalAbsent || selected.Binding.Kind == basetypes.LexicalUnknown {
		return nil
	}
	return env.sites[selected.Binding.Declaration]
}

// cPosition converts a syntax token to the shared source coordinate contract.
func cPosition(node *sitter.Node) basetypes.LexicalPosition {
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
}

// cDeclaredTypeText preserves a declaration's base spelling and one declarator's modifiers.
func cDeclaredTypeText(node, typeNode, declarator *sitter.Node, name string, src []byte) string {
	if node == nil || typeNode == nil || declarator == nil || name == "" {
		return ""
	}
	base := strings.TrimSpace(string(src[node.StartByte():typeNode.EndByte()]))
	words := strings.Fields(base)
	start := 0
storageClass:
	for start < len(words) {
		switch words[start] {
		case "static", "extern", "auto", "register", "_Thread_local":
			start++
		default:
			break storageClass
		}
	}
	base = strings.Join(words[start:], " ")
	shape := cDeclaratorWithoutName(declarator, src)
	return strings.TrimSpace(base + " " + shape)
}

// cDeclaratorWithoutName removes the identifier owned by a declarator, not a same-named nested identifier.
func cDeclaratorWithoutName(declarator *sitter.Node, src []byte) string {
	identifier := cDeclaratorIdentifier(declarator)
	if declarator == nil || identifier == nil {
		return ""
	}
	return strings.TrimSpace(string(src[declarator.StartByte():identifier.StartByte()]) + string(src[identifier.EndByte():declarator.EndByte()]))
}

// cDeclaratorIdentifier follows the declarator branch and excludes nested parameter names.
func cDeclaratorIdentifier(node *sitter.Node) *sitter.Node {
	return clexical.DeclaratorIdentifier(node)
}

// cExtractDeclType extracts the declared type name
func cExtractDeclType(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "declaration" {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	switch typeNode.Type() {
	case "primitive_type":
		return typeNode.Content(src)
	case "struct_specifier":
		nameNode := typeNode.ChildByFieldName("name")
		if nameNode != nil {
			return nameNode.Content(src)
		}
		return ""
	case "union_specifier", "enum_specifier":
		nameNode := typeNode.ChildByFieldName("name")
		if nameNode != nil {
			return nameNode.Content(src)
		}
		return ""
	case "type_identifier":
		return typeNode.Content(src)
	case "sized_type_specifier":
		return typeNode.Content(src)
	default:
		return typeNode.Content(src)
	}
}

// cExtractDeclaratorName returns the identifier owned by a declarator.
func cExtractDeclaratorName(node *sitter.Node, src []byte) string {
	identifier := cDeclaratorIdentifier(node)
	if identifier == nil {
		return ""
	}
	return identifier.Content(src)
}

// cNormalizeTypeName normalized type name: remove struct/union/enum prefix
func cNormalizeTypeName(raw string) string {
	raw = strings.TrimSpace(raw)
	for _, prefix := range []string{"struct ", "union ", "enum "} {
		if strings.HasPrefix(raw, prefix) {
			return strings.TrimSpace(raw[len(prefix):])
		}
	}
	return raw
}
