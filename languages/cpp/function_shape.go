package cpp

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCppFunctionShapeSubGraph emits parameter and return type signature facts.
// It operates independently from stampCppFunctionShape metadata emission.
func (h *CppHandler) emitCppFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, declLine int, em *tsemitter.NodeEmitter) {
	filePath, result := em.FilePath, em.Result
	if declNode == nil {
		return
	}
	declarator := declNode.ChildByFieldName("declarator")
	if declarator == nil {
		return
	}
	paramList := cppFindParametersNode(declarator)
	if paramList == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		p := paramList.NamedChild(i)
		if !cppIsValueParameter(p) {
			continue
		}
		if cppParameterIsVoid(p, src) {
			continue
		}
		name := cppParameterName(p, src)
		if name == "" {
			pos++
			continue
		}
		token := cpplexical.DeclaratorIdentifier(p.ChildByFieldName("declarator"))
		if token == nil {
			continue
		}
		startLine := basetypes.SourceLineFromTreeSitterRow(token.StartPoint().Row)
		if startLine == 0 {
			startLine = declLine
		}
		startCol := basetypes.SourceColumnFromTreeSitterColumn(token.StartPoint().Column)
		publicPos := basetypes.ParameterIndexFromZeroBased(pos)
		paramID := em.ToNodeID(basetypes.ToNode{
			NodeKind: basetypes.KindParam, Name: name, PosIndex: publicPos,
			FilePath: filePath, StartLine: startLine, StartCol: startCol, IsResolved: false,
		})
		meta := map[string]any{basetypes.MetaPosition: publicPos, basetypes.MetaLexicalDeclaration: fmt.Sprintf("%d:%d", startLine, startCol)}
		if cppReferenceParameter(p) {
			meta[basetypes.MetaParameterKind] = basetypes.ParameterByReference
		}
		mode := sourceReferenceMode(p, src)
		if mode == "" {
			mode = cppAliasReferenceMode(p, src, em.Result.LexicalIndex)
		}
		if mode != "" {
			meta[basetypes.MetaReferenceMode] = mode
		}
		if declaredType := cppParameterTypeText(p, src); declaredType != "" {
			meta[basetypes.MetaFieldType] = declaredType
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: paramID, Kind: basetypes.KindParam, Name: name, FilePath: filePath,
			StartLine: startLine, EndLine: int(p.EndPoint().Row) + 1,
			Language: basetypes.LanguageCpp, Meta: meta,
			StartCol: startCol, EndCol: basetypes.SourceColumnFromTreeSitterColumn(p.EndPoint().Column),
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeParamOf,
			Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		// Extract parameter type declaration and emit typed_as edge
		if typeNode := p.ChildByFieldName("type"); typeNode != nil {
			ref := cppDeclaredTypeRef(cppParameterTypeText(p, src), typeNode.Content(src))
			declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: node.ID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: filePath, SourceNode: typeNode, Line: startLine, Origin: basetypes.OriginASTInferred})
			emitCppCompositeTypeReferences(node.ID, ref, typeNode, src, cppTypeProjection{em: em, line: startLine})
		}
		pos++
	}
	// Emit return type edge
	if ret := cppReturnType(declNode, src); ret != "" {
		position := 0
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: ownerID, Kind: basetypes.EdgeReturns, Ref: cppDeclaredTypeRef(ret, ret), SourceFile: filePath, Line: declLine, ReturnPosition: &position, Origin: basetypes.OriginASTInferred})
	}
}

// cppTypeProjection carries output ownership for composite type references.
type cppTypeProjection struct {
	em   *tsemitter.NodeEmitter
	line int
}

// emitCppCompositeTypeReferences emits component types without rebuilding callable ownership.
func emitCppCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, node *sitter.Node, src []byte, projection cppTypeProjection) {
	em, line := projection.em, projection.line
	if ref.Annotation != basetypes.TypeAnnotationComposite {
		return
	}
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: cppCompositeTypeNames(node, src), Raw: ref.Raw,
		Language: basetypes.LanguageCpp, SourceFile: em.FilePath, SourceNode: node, Line: line,
	}); err != nil {
		panic(err)
	}
}

func cppCompositeTypeNames(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "type_identifier", "qualified_identifier":
		return []string{cppNormalizeTypeName(node.Content(src))}
	}
	names := make([]string, 0, node.NamedChildCount())
	for index := 0; index < int(node.NamedChildCount()); index++ {
		names = append(names, cppCompositeTypeNames(node.NamedChild(index), src)...)
	}
	return names
}

func cppDeclaredTypeRef(raw, base string) basetypes.DeclaredTypeRef {
	raw = strings.TrimSpace(raw)
	evidence := basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageCpp}
	if strings.Contains(raw, "[") || strings.Contains(raw, "(*") || strings.Contains(raw, "(&") {
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: basetypes.DeclaredTypeShapeAnonymousComposite, Annotation: basetypes.TypeAnnotationComposite, Evidence: evidence, Reason: basetypes.TypeDecisionCompositeType}
	}
	name := cppNormalizeTypeName(base)
	pointerDepth := strings.Count(raw, "*")
	shape, modifiers := basetypes.DeclaredTypeShapeNamed, []string(nil)
	if pointerDepth > 0 || strings.Contains(raw, "&") {
		shape = basetypes.DeclaredTypeShapeDecoratedNamed
		if pointerDepth > 0 {
			modifiers = append(modifiers, "pointer")
		}
		if strings.Contains(raw, "&") {
			modifiers = append(modifiers, "reference")
		}
	}
	if strings.Contains(base, "<") {
		shape = basetypes.DeclaredTypeShapeNamedGeneric
	}
	return basetypes.DeclaredTypeRef{Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: basetypes.LanguageCpp}, Classification: basetypes.UnresolvedTargetClassification(), Shape: shape, Modifiers: modifiers, PointerDepth: pointerDepth, Annotation: basetypes.TypeAnnotationExplicit, Evidence: evidence, EmitEdge: name != "", Reason: basetypes.TypeDecisionUnresolvedTarget}
}

// cppParameterTypeText preserves pointer, reference, array, and function-pointer qualifiers.
func cppParameterTypeText(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	if defaultValue := node.ChildByFieldName("default_value"); defaultValue != nil {
		text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(string(src[node.StartByte():defaultValue.StartByte()])), "="))
	}
	name := cppParameterName(node, src)
	if name != "" {
		if index := strings.LastIndex(text, name); index >= 0 {
			text = strings.TrimSpace(text[:index] + text[index+len(name):])
		}
	}
	return strings.TrimSpace(text)
}

// stampCppFunctionShape extracts the function signature structure and writes to meta.
func stampCppFunctionShape(node *sitter.Node, src []byte, meta map[string]any) {
	if node == nil || meta == nil {
		return
	}
	stampCppCallableIdentity(node, src, meta)
	if declarator := node.ChildByFieldName("declarator"); declarator != nil {
		if parameters := cppFindParametersNode(declarator); parameters != nil {
			types := make([]string, 0, parameters.NamedChildCount())
			for index := 0; index < int(parameters.NamedChildCount()); index++ {
				parameter := parameters.NamedChild(index)
				if !cppIsValueParameter(parameter) || cppParameterIsVoid(parameter, src) {
					continue
				}
				types = append(types, cppParameterTypeText(parameter, src))
			}
			meta[basetypes.MetaSignature] = "(" + strings.Join(types, ",") + ")"
		}
	}
	if params := cppParameterNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	if ret := cppReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

// cppCallableArgCount counts the number of formal parameters in a function declaration
func cppCallableArgCount(node *sitter.Node, src []byte) *basetypes.ArityRange {
	paramsNode := cppFindParametersNode(node.ChildByFieldName("declarator"))
	if paramsNode == nil {
		return nil
	}
	count := 0
	required := 0
	variadic := strings.Contains(paramsNode.Content(src), "...")
	for index := 0; index < int(paramsNode.NamedChildCount()); index++ {
		param := paramsNode.NamedChild(index)
		if param == nil {
			continue
		}
		kind := strings.ToLower(param.Type())
		text := param.Content(src)
		if strings.Contains(kind, "variadic") || strings.Contains(text, "...") {
			variadic = true
			continue
		}
		if !cppIsValueParameter(param) {
			continue
		}
		if cppParameterIsVoid(param, src) {
			continue
		}
		count++
		if !strings.Contains(text, "=") {
			required++
		}
	}
	if variadic {
		return basetypes.ArityPtr(mustCppArity(required, nil))
	}
	return basetypes.ArityPtr(mustCppArity(required, &count))
}

func mustCppArity(min int, max *int) basetypes.ArityRange {
	rangeValue, err := basetypes.NewArityRange(min, max)
	if err != nil {
		return basetypes.ArityRange{}
	}
	return rangeValue
}

// cppCallArgCount gets the number of actual arguments in a call expression
func cppCallArgCount(node *sitter.Node) *basetypes.ArityRange {
	args := cppArgumentList(node)
	if args == nil {
		return nil
	}
	return arity.CountArguments(args)
}

// cppParameterNames extracts the parameter name list of a function declaration (unnamed params use empty string placeholder)
func cppParameterNames(node *sitter.Node, src []byte) []string {
	declarator := node.ChildByFieldName("declarator")
	if declarator == nil {
		return nil
	}
	paramsNode := cppFindParametersNode(declarator)
	if paramsNode == nil {
		return nil
	}
	params := make([]string, 0, int(paramsNode.NamedChildCount()))
	for index := 0; index < int(paramsNode.NamedChildCount()); index++ {
		param := paramsNode.NamedChild(index)
		if !cppIsValueParameter(param) {
			continue
		}
		if cppParameterIsVoid(param, src) {
			continue
		}
		name := cppParameterName(param, src)
		if name != "" {
			params = append(params, name)
			continue
		}
		params = append(params, "")
	}
	return params
}

// cppFindParametersNode recursively finds the parameter_list node
func cppFindParametersNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "parameter_list" {
		return node
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if found := cppFindParametersNode(child); found != nil {
			return found
		}
	}
	return nil
}

// cppParameterName extracts the name of a single parameter, preferring the declarator child node
func cppParameterName(node *sitter.Node, src []byte) string {
	declarator := node.ChildByFieldName("declarator")
	if declarator != nil {
		if name := cppExtractDeclaratorName(declarator, src); name != "" {
			return name
		}
	}
	return ""
}

// cppExtractDeclaratorName extracts the parameter name from the declarator subtree
func cppExtractDeclaratorName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier", "field_identifier":
		return strings.TrimSpace(node.Content(src))
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if name := cppExtractDeclaratorName(child, src); name != "" {
			return name
		}
	}
	return ""
}

// cppReturnType extracts the return type string of a function declaration
func cppReturnType(node *sitter.Node, src []byte) string {
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	text := strings.TrimSpace(typeNode.Content(src))
	if text == "" {
		return ""
	}
	parts := strings.Fields(text)
	var filtered []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		filtered = append(filtered, p)
	}
	return strings.Join(filtered, " ")
}

// cppQualifiedReceiverName extracts the receiver type name from a qualified_identifier
func cppQualifiedReceiverName(node *sitter.Node, src []byte) string {
	declarator := node.ChildByFieldName("declarator")
	if declarator == nil {
		return ""
	}
	qualified := cppFindQualifiedIdentifier(declarator)
	if qualified == nil {
		return ""
	}
	return cppQualifiedIdentifierScope(qualified, src)
}

// cppFindQualifiedIdentifier recursively finds the qualified_identifier node.
func cppFindQualifiedIdentifier(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "qualified_identifier" {
		return node
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if found := cppFindQualifiedIdentifier(child); found != nil {
			return found
		}
	}
	return nil
}
