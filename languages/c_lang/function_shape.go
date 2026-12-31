package c_lang

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	clexical "github.com/winezer0/parser/languages/c_lang/lexical"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCFunctionShapeSubGraph emits subgraph nodes and edges of a C function signature:
// - KindParam node + EdgeParamOf + EdgeTypedAs (formal parameter)
// - EdgeReturns (return value type)
//
// Runs independently with stampCFunctionShape (metadata filling) without interfering with each other
func (h *CHandler) emitCFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	if declNode == nil {
		return
	}
	// The parameter list is located in declarator → function_declarator → parameter_list
	declarator := declNode.ChildByFieldName("declarator")
	if declarator == nil {
		return
	}
	paramList := cFindParameterList(declarator)
	if paramList == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		p := paramList.NamedChild(i)
		if p == nil || p.Type() != "parameter_declaration" {
			continue
		}
		if cParameterIsVoid(p, src) {
			continue
		}
		position := basetypes.ParameterIndexFromZeroBased(pos)
		pos++
		name := cExtractParamName(p, src)
		if name == "" {
			continue
		}
		startLine := int(p.StartPoint().Row) + 1
		token := cDeclaratorIdentifier(p.ChildByFieldName("declarator"))
		startCol := basetypes.SourceColumnFromTreeSitterColumn(p.StartPoint().Column)
		if token != nil {
			startLine, startCol = cPosition(token).Line, cPosition(token).Column
		}
		if startLine == 0 {
			startLine = declLine
		}
		nodeSpec := tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindParam, Name: name, FilePath: filePath,
			StartLine: startLine, EndLine: int(p.EndPoint().Row) + 1,
			Language: basetypes.LanguageC, Meta: map[string]any{basetypes.MetaPosition: position},
			StartCol: startCol, EndCol: basetypes.SourceColumnFromTreeSitterColumn(p.EndPoint().Column),
		}
		if declaredType := cParameterTypeText(p, src); declaredType != "" {
			nodeSpec.Meta[basetypes.MetaFieldType] = declaredType
		}
		mode := sourceReferenceMode(p, src)
		if mode == "" {
			mode = cAliasReferenceMode(p, src, em.Result.LexicalIndex)
		}
		if mode != "" {
			nodeSpec.Meta[basetypes.MetaReferenceMode] = mode
		}
		cStampDeclaration(nodeSpec.Meta, cDeclaratorIdentifier(p.ChildByFieldName("declarator")))
		node := em.Node(nodeSpec)
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: result.EndpointIdentity(ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		// Extract parameter type declarations and emit the typed_as edge
		if typeNode := p.ChildByFieldName("type"); typeNode != nil {
			ref := cDeclaredTypeRef(cParameterTypeText(p, src), typeNode.Content(src))
			declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: node.ID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: filePath, SourceNode: typeNode, Line: startLine, Origin: basetypes.OriginASTInferred})
			emitCCompositeTypeReferences(node.ID, ref, p, em, startLine)
		}
	}
	// Emit return type edge
	if ret := cReturnType(declNode, src); ret != "" {
		position := 0
		base := strings.TrimSpace(declNode.ChildByFieldName("type").Content(src))
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: ownerID, Kind: basetypes.EdgeReturns, Ref: cDeclaredTypeRef(ret, base), SourceFile: filePath, Line: declLine, ReturnPosition: &position, Origin: basetypes.OriginASTInferred})
	}
}

func emitCCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, node *sitter.Node, em *tsemitter.NodeEmitter, line int) {
	if ref.Annotation != basetypes.TypeAnnotationComposite {
		return
	}
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: cCompositeTypeNames(ref.Raw), Raw: ref.Raw,
		Language: basetypes.LanguageC, SourceFile: em.FilePath, SourceNode: node, Line: line,
	}); err != nil {
		panic(err)
	}
}

func cCompositeTypeNames(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' })
	names := parts[:0]
	for _, name := range parts {
		switch name {
		case "const", "volatile", "restrict", "struct", "union", "enum", "signed", "unsigned", "short", "long", "void", "char", "int", "float", "double", "bool", "_Bool":
			continue
		}
		if name != "" && !unicode.IsDigit([]rune(name)[0]) {
			names = append(names, name)
		}
	}
	return names
}

func cDeclaredTypeRef(raw, base string) basetypes.DeclaredTypeRef {
	raw, base = strings.TrimSpace(raw), cNormalizeTypeName(base)
	evidence := basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageC}
	if strings.Contains(raw, "[") || strings.Contains(raw, "(*") {
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: basetypes.DeclaredTypeShapeAnonymousComposite, Annotation: basetypes.TypeAnnotationComposite, Evidence: evidence, Reason: basetypes.TypeDecisionCompositeType}
	}
	pointerDepth := strings.Count(raw, "*")
	shape, modifiers := basetypes.DeclaredTypeShapeNamed, []string(nil)
	if pointerDepth > 0 {
		shape, modifiers = basetypes.DeclaredTypeShapeDecoratedNamed, []string{"pointer"}
	}
	return basetypes.DeclaredTypeRef{Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: base, Language: basetypes.LanguageC}, Classification: basetypes.UnresolvedTargetClassification(), Shape: shape, Modifiers: modifiers, PointerDepth: pointerDepth, Annotation: basetypes.TypeAnnotationExplicit, Evidence: evidence, EmitEdge: base != "", Reason: basetypes.TypeDecisionUnresolvedTarget}
}

// cParameterTypeText preserves pointer, array, and function-pointer qualifiers for a parameter.
func cParameterTypeText(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	declarator := node.ChildByFieldName("declarator")
	identifier := cDeclaratorIdentifier(declarator)
	if identifier == nil {
		return strings.TrimSpace(node.Content(src))
	}
	return strings.TrimSpace(string(src[node.StartByte():identifier.StartByte()]) + string(src[identifier.EndByte():node.EndByte()]))
}

// stampCFunctionShape extracts the C function signature structure and writes it into meta
func stampCFunctionShape(node *sitter.Node, src []byte, meta map[string]any) {
	if node == nil || meta == nil {
		return
	}
	if params := cParameterNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	if ret := cReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

// cParameterNames extracts the parameter name list of the function declaration
func cParameterNames(node *sitter.Node, src []byte) []string {
	declarator := node.ChildByFieldName("declarator")
	if declarator == nil {
		return nil
	}
	paramsNode := findCParameterList(declarator)
	if paramsNode == nil {
		return nil
	}
	var params []string
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil {
			continue
		}
		name := cExtractFuncParamName(param, src)
		params = append(params, name)
	}
	return params
}

// findCParameterList recursively searches parameter_list nodes
func findCParameterList(node *sitter.Node) *sitter.Node { return clexical.DeclarationParameters(node) }

// cExtractParamName extracts a single parameter name
func cExtractFuncParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	declarator := node.ChildByFieldName("declarator")
	if declarator != nil {
		if name := cDeclaratorName(declarator, src); name != "" {
			return name
		}
	}
	text := strings.TrimSpace(node.Content(src))
	if text == "" {
		return ""
	}
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return ""
	}
	name := parts[len(parts)-1]
	name = strings.TrimLeft(name, "*")
	return strings.TrimSpace(name)
}

func cDeclaratorName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "identifier" || node.Type() == "field_identifier" {
		return strings.TrimSpace(node.Content(src))
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if name := cDeclaratorName(node.NamedChild(i), src); name != "" {
			return name
		}
	}
	return ""
}

// cReturnType preserves pointer declarators in a C function return type.
func cReturnType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	base := strings.TrimSpace(typeNode.Content(src))
	qualifiers := make([]string, 0, 2)
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child != nil && child.Type() == "type_qualifier" && child.StartByte() < typeNode.StartByte() {
			qualifiers = append(qualifiers, strings.TrimSpace(child.Content(src)))
		}
	}
	if len(qualifiers) > 0 {
		base = strings.Join(qualifiers, " ") + " " + base
	}
	modifiers := ""
	for declarator := node.ChildByFieldName("declarator"); declarator != nil; declarator = declarator.ChildByFieldName("declarator") {
		if declarator.Type() == "function_declarator" {
			break
		}
		if declarator.Type() == "pointer_declarator" {
			inner := declarator.ChildByFieldName("declarator")
			if inner == nil {
				break
			}
			part := strings.TrimSpace(string(src[declarator.StartByte():inner.StartByte()]))
			if strings.HasPrefix(part, "*") {
				part = "*" + strings.TrimSpace(strings.TrimPrefix(part, "*"))
			}
			if modifiers != "" && !strings.HasSuffix(modifiers, "*") {
				modifiers += " "
			}
			modifiers += part
		}
	}
	if modifiers == "" {
		return base
	}
	return base + " " + modifiers
}
