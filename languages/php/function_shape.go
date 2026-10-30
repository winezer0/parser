package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPHPFunctionShapeSubGraph emits the subgraph nodes and edges for a PHP function signature:
//   - KindParam nodes + EdgeParamOf + EdgeTypedAs (parameters)
//   - EdgeReturns (return value type)
//
// It runs independently from emitPHPFunctionShape (metadata population) without interfering with it.
func (h *PhpHandler) emitPHPFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	if declNode == nil {
		return
	}
	params := declNode.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for _, declaration := range parsePHPParameterDeclarations(params, src) {
		param := declaration.node
		startLine := declaration.startLine
		if startLine == 0 {
			startLine = declLine
		}
		typeRef := phpDeclaredTypeRef("", basetypes.TypeEvidenceDeclared, basetypes.TypeEvidenceSourceASTAnnotation)
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			typeRef = phpDeclaredTypeRef(typeNode.Content(src), basetypes.TypeEvidenceDeclared, basetypes.TypeEvidenceSourceASTAnnotation)
		}
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(declaration.ordinal)}
		meta[basetypes.MetaParameterSourceName] = findPHPParamName(param).Content(src)
		meta[basetypes.MetaParameterKind] = basetypes.ParameterPositionalOrKeyword
		if param.ChildByFieldName(operationReference) != nil || phpFindNamedChild(param, operationReference) != nil {
			meta[basetypes.MetaParameterKind] = basetypes.ParameterByReference
			meta[basetypes.MetaReferenceMode] = basetypes.ReferenceReadWrite
		}
		if param.Type() == operationVariadicParameter {
			meta[basetypes.MetaVariadic] = true
		}
		phpStampDeclaration(meta, phpPosition(findPHPParamName(param)))
		for key, value := range declare.DeclaredTypeMetadata(typeRef) {
			meta[key] = value
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindParam, Name: declaration.name, FilePath: filePath,
			StartLine: startLine, StartCol: declaration.startCol, EndLine: declaration.endLine, EndCol: declaration.endCol, Language: basetypes.LanguagePHP,
			Meta: meta,
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
			From: node.ID, Kind: basetypes.EdgeTypedAs, Ref: typeRef,
			SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTInferred,
		})
		emitPHPCompositeTypeReferences(node.ID, typeRef, em, startLine)
	}
	position := 0
	returnRef := phpDeclaredTypeRef(phpReturnType(declNode, src), basetypes.TypeEvidenceDeclared, basetypes.TypeEvidenceSourceASTAnnotation)
	declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
		From: ownerID, Kind: basetypes.EdgeReturns,
		Ref:        returnRef,
		SourceFile: filePath, Line: declLine, ReturnPosition: &position, Origin: basetypes.OriginASTInferred,
	})
	emitPHPCompositeTypeReferences(ownerID, returnRef, em, declLine)
}

func emitPHPCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, em *tsemitter.NodeEmitter, line int) {
	if ref.Annotation != basetypes.TypeAnnotationComposite {
		return
	}
	parts := strings.FieldsFunc(ref.Raw, func(r rune) bool { return r == '|' || r == '&' })
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		name := strings.TrimPrefix(strings.TrimSpace(part), "\\")
		if !phpNonNominalTypeName(name) {
			names = append(names, name)
		}
	}
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: names, Raw: ref.Raw, Language: basetypes.LanguagePHP, SourceFile: em.FilePath, Line: line,
	}); err != nil {
		panic(err)
	}
}

func phpNonNominalTypeName(name string) bool {
	switch strings.ToLower(name) {
	case "null", "true", "false", "bool", "boolean", "int", "integer", "float", "string", "array", "object", "callable", "iterable", "mixed", "void", "never":
		return true
	default:
		return name == ""
	}
}

func phpDeclaredTypeRef(raw string, level basetypes.TypeEvidenceLevel, source string) basetypes.DeclaredTypeRef {
	raw = strings.TrimSpace(raw)
	evidence := basetypes.TypeEvidence{Level: level, Source: source, Language: basetypes.LanguagePHP}
	if raw == "" {
		return basetypes.DeclaredTypeRef{Annotation: basetypes.TypeAnnotationAbsent, Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceUnavailable, Source: basetypes.TypeEvidenceSourceFallback, Language: basetypes.LanguagePHP}, Reason: basetypes.TypeDecisionMissingAnnotation}
	}
	if strings.Contains(raw, "|") || strings.Contains(raw, "&") {
		shape := basetypes.DeclaredTypeShapeUnion
		if strings.Contains(raw, "&") {
			shape = basetypes.DeclaredTypeShapeIntersection
		}
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: shape, Annotation: basetypes.TypeAnnotationComposite, Evidence: evidence, Reason: basetypes.TypeDecisionCompositeType}
	}
	name := raw
	shape := basetypes.DeclaredTypeShapeNamed
	modifiers := []string(nil)
	if strings.HasPrefix(name, "?") {
		name = strings.TrimSpace(strings.TrimPrefix(name, "?"))
		shape = basetypes.DeclaredTypeShapeDecoratedNamed
		modifiers = []string{"nullable"}
	}
	name = strings.TrimPrefix(name, "\\")
	if name == "" {
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: basetypes.DeclaredTypeShapeUnknown, Annotation: basetypes.TypeAnnotationUnresolved, Evidence: evidence, Reason: basetypes.TypeDecisionParseFailure}
	}
	return basetypes.DeclaredTypeRef{
		Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: basetypes.LanguagePHP},
		Classification: basetypes.UnresolvedTargetClassification(), Shape: shape, Modifiers: modifiers,
		Annotation: basetypes.TypeAnnotationExplicit, Evidence: evidence, EmitEdge: true,
		Reason: basetypes.TypeDecisionUnresolvedTarget,
	}
}

// emitPHPFunctionShape extracts parameter and return type metadata for PHP functions and methods.
func (h *PhpHandler) emitPHPFunctionShape(node *sitter.Node, src []byte, target *basetypes.Node) {
	if node == nil || target == nil {
		return
	}
	meta := target.Meta
	if meta == nil {
		meta = map[string]any{}
		target.Meta = meta
	}
	if params := phpParamNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	target.ArgCount = arity.CountFieldParameterRange(node, "parameters", src)
	if ret := phpReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

func phpParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		return nil
	}
	declarations := parsePHPParameterDeclarations(paramsNode, src)
	params := make([]string, 0, len(declarations))
	for _, declaration := range declarations {
		params = append(params, declaration.name)
	}
	return params
}

type phpParameterDeclaration struct {
	node                *sitter.Node
	name                string
	ordinal             int
	startLine, startCol int
	endLine, endCol     int
}

// parsePHPParameterDeclarations returns the canonical supported parameter sequence.
func parsePHPParameterDeclarations(parameters *sitter.Node, src []byte) []phpParameterDeclaration {
	if parameters == nil {
		return nil
	}
	declarations := make([]phpParameterDeclaration, 0, parameters.NamedChildCount())
	for i := 0; i < int(parameters.NamedChildCount()); i++ {
		declaration, ok := parsePHPParameterDeclaration(parameters.NamedChild(i), len(declarations), src)
		if ok {
			declarations = append(declarations, declaration)
		}
	}
	return declarations
}

func parsePHPParameterDeclaration(node *sitter.Node, ordinal int, src []byte) (phpParameterDeclaration, bool) {
	if node == nil || !phpIsParameterNode(node) {
		return phpParameterDeclaration{}, false
	}
	nameNode := findPHPParamName(node)
	if nameNode == nil {
		return phpParameterDeclaration{}, false
	}
	name := strings.TrimPrefix(strings.TrimSpace(nameNode.Content(src)), "$")
	if name == "" {
		return phpParameterDeclaration{}, false
	}
	return phpParameterDeclaration{
		node: node, name: name, ordinal: ordinal,
		startLine: int(nameNode.StartPoint().Row) + 1, startCol: basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column),
		endLine: int(nameNode.EndPoint().Row) + 1, endCol: basetypes.SourceColumnFromTreeSitterColumn(nameNode.EndPoint().Column),
	}, true
}

func findPHPParamName(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}
	if nameNode.Type() == "by_ref" {
		return phpFindNamedChild(nameNode, "variable_name")
	}
	if nameNode.Type() == "variable_name" {
		return nameNode
	}
	return nil
}

// phpIsParameterNode reports whether a node declares a supported PHP parameter.
func phpIsParameterNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "simple_parameter", "property_promotion_parameter", "variadic_parameter":
		return true
	default:
		return false
	}
}

func phpReturnType(node *sitter.Node, src []byte) string {
	returnNode := node.ChildByFieldName("return_type")
	if returnNode == nil {
		return ""
	}
	return strings.TrimSpace(returnNode.Content(src))
}
