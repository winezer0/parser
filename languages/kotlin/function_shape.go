package kotlin

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKotlinFunctionShapeSubGraph emits subgraph nodes and edges of a Kotlin function signature:
// - KindParam node + EdgeParamOf + EdgeTypedAs (formal parameter)
// - EdgeReturns (return value type)
//
// Runs alongside function metadata emission.
func (h *KtHandler) emitKotlinFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	if declNode == nil {
		return
	}
	paramsNode := kotlinFindChild(declNode, "function_value_parameters")
	if declNode.Type() == kotlinLambdaLiteral {
		paramsNode = kotlinFindChild(declNode, kotlinLambdaParameters)
	}
	if paramsNode == nil {
		return
	}
	pos := 0
	keywordOnly := false
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil || param.Type() != "parameter" && !(declNode.Type() == kotlinLambdaLiteral && param.Type() == kotlinLambdaParameter) {
			continue
		}
		nameNode := kotlinParameterNameNode(param)
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		startLine := int(param.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		startCol := basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column)
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(pos), basetypes.MetaParameterKind: basetypes.ParameterPositionalOrKeyword}
		if keywordOnly {
			meta[basetypes.MetaParameterKind] = basetypes.ParameterKeywordOnly
		}
		if kotlinParameterIsVariadic(paramsNode, i) {
			meta[basetypes.MetaVariadic] = true
			keywordOnly = true
		}
		paramNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindParam, Name: name, FilePath: filePath, StartLine: startLine,
			StartCol: startCol, EndLine: int(param.EndPoint().Row) + 1,
			EndCol: basetypes.SourceColumnFromTreeSitterColumn(param.EndPoint().Column), Language: basetypes.LanguageKotlin,
			Meta: meta,
		})
		result.AddNode(paramNode)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: paramNode.ID, To: result.EndpointIdentity(ownerID), Kind: basetypes.EdgeParamOf, SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved}))
		// Extract the parameter type and emit the typed_as edge
		typeName := kotlinParamType(declNode, name, src)
		if typeName == "" {
			pos++
			continue
		}
		ref := kotlinDeclaredTypeRef(typeName)
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: paramNode.ID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: filePath, SourceNode: param, Line: startLine, Origin: basetypes.OriginASTInferred})
		emitKotlinCompositeTypeReferences(paramNode.ID, ref, param, src, em, startLine)
		pos++
	}
	// Emit return type edge
	if ret := kotlinReturnType(declNode, src); ret != "" {
		position := 0
		ref := kotlinDeclaredTypeRef(ret)
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: ownerID, Kind: basetypes.EdgeReturns, Ref: ref, SourceFile: filePath, Line: declLine, ReturnPosition: &position, Origin: basetypes.OriginASTInferred})
		emitKotlinRawCompositeTypeReferences(ownerID, ref, em, declLine)
	}
}

func emitKotlinRawCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, em *tsemitter.NodeEmitter, line int) {
	if ref.Annotation != basetypes.TypeAnnotationComposite {
		return
	}
	names := strings.FieldsFunc(ref.Raw, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '.'
	})
	names = filterKotlinTypeNames(names)
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: names, Raw: ref.Raw, Language: basetypes.LanguageKotlin, SourceFile: em.FilePath, Line: line,
	}); err != nil {
		panic(err)
	}
}

func filterKotlinTypeNames(names []string) []string {
	filtered := names[:0]
	for _, name := range names {
		switch name {
		case "suspend", "in", "out", "reified", "where":
			continue
		default:
			filtered = append(filtered, name)
		}
	}
	return filtered
}

func emitKotlinCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if ref.Annotation != basetypes.TypeAnnotationComposite {
		return
	}
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: kotlinCompositeTypeNames(node, src), Raw: ref.Raw,
		Language: basetypes.LanguageKotlin, SourceFile: em.FilePath, SourceNode: node, Line: line,
	}); err != nil {
		panic(err)
	}
}

func kotlinCompositeTypeNames(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	if node.Type() == "user_type" || node.Type() == "type_identifier" {
		return []string{strings.TrimSpace(node.Content(src))}
	}
	names := make([]string, 0, node.NamedChildCount())
	for index := 0; index < int(node.NamedChildCount()); index++ {
		names = append(names, kotlinCompositeTypeNames(node.NamedChild(index), src)...)
	}
	return names
}

func kotlinDeclaredTypeRef(raw string) basetypes.DeclaredTypeRef {
	raw = strings.TrimSpace(raw)
	evidence := basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageKotlin}
	if raw == "" {
		return basetypes.DeclaredTypeRef{Annotation: basetypes.TypeAnnotationAbsent, Evidence: evidence, Reason: basetypes.TypeDecisionMissingAnnotation}
	}
	if strings.Contains(raw, "->") || strings.HasPrefix(raw, "(") {
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: basetypes.DeclaredTypeShapeFunction, Annotation: basetypes.TypeAnnotationComposite, Evidence: evidence, Reason: basetypes.TypeDecisionCompositeType}
	}
	name := strings.TrimSuffix(raw, "?")
	shape, modifiers := basetypes.DeclaredTypeShapeNamed, []string(nil)
	if strings.HasSuffix(raw, "?") {
		shape, modifiers = basetypes.DeclaredTypeShapeDecoratedNamed, []string{"nullable"}
	}
	if index := strings.IndexByte(name, '<'); index > 0 {
		name, shape = strings.TrimSpace(name[:index]), basetypes.DeclaredTypeShapeNamedGeneric
	}
	return basetypes.DeclaredTypeRef{Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: basetypes.LanguageKotlin}, Classification: basetypes.UnresolvedTargetClassification(), Shape: shape, Modifiers: modifiers, Annotation: basetypes.TypeAnnotationExplicit, Evidence: evidence, EmitEdge: name != "", Reason: basetypes.TypeDecisionUnresolvedTarget}
}

func kotlinParameterNameNode(param *sitter.Node) *sitter.Node {
	for i := 0; i < int(param.NamedChildCount()); i++ {
		child := param.NamedChild(i)
		if child != nil && child.Type() == "simple_identifier" {
			return child
		}
	}
	return nil
}

// kotlinParamType extracts the type of the specified parameter name
func kotlinParamType(declNode *sitter.Node, paramName string, src []byte) string {
	if paramsNode := kotlinFindChild(declNode, "function_value_parameters"); paramsNode != nil {
		for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
			param := paramsNode.NamedChild(i)
			if param == nil || param.Type() != "parameter" {
				continue
			}
			var nameNode *sitter.Node
			nameIndex := -1
			for j := 0; j < int(param.NamedChildCount()); j++ {
				child := param.NamedChild(j)
				if child != nil && child.Type() == "simple_identifier" {
					nameNode = child
					nameIndex = j
					break
				}
			}
			if nameNode == nil || strings.TrimSpace(nameNode.Content(src)) != paramName {
				continue
			}
			var typeNode *sitter.Node
			for j := 0; j < int(param.NamedChildCount()); j++ {
				child := param.NamedChild(j)
				if child == nil || j == nameIndex || strings.HasSuffix(child.Type(), "_literal") {
					continue
				}
				typeNode = child
				break
			}
			if typeNode != nil {
				return strings.TrimSpace(typeNode.Content(src))
			}
		}
	}
	// The grammar supplies function_value_parameters for valid declarations.
	// A textual fallback can turn an incomplete signature into a false type.
	return ""
}

// emitKotlinGenericParams records declared type parameters and their inline bounds.
func (h *KtHandler) emitKotlinGenericParams(ownerID string, declaration *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	params := kotlinFindChild(declaration, "type_parameters")
	if params == nil {
		return
	}
	whereBounds := kotlinWhereBounds(declaration, src)
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil || param.Type() != "type_parameter" {
			continue
		}
		name, bound := "", ""
		for j := 0; j < int(param.NamedChildCount()); j++ {
			child := param.NamedChild(j)
			if child == nil {
				continue
			}
			if name == "" && child.Type() == "type_identifier" {
				name = child.Content(src)
			} else if name != "" && child.Type() != "type_parameter_modifiers" {
				bound = strings.TrimSpace(child.Content(src))
			}
		}
		if name == "" {
			continue
		}
		bounds := append([]string(nil), whereBounds[name]...)
		if bound != "" {
			bounds = append([]string{bound}, bounds...)
		}
		line := int(param.StartPoint().Row) + 1
		meta := map[string]any{}
		if len(bounds) != 0 {
			meta[basetypes.MetaBound] = strings.Join(bounds, " & ")
		}
		paramNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindGenericParam, Name: name, StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), EndLine: int(param.EndPoint().Row) + 1, Language: basetypes.LanguageKotlin, Meta: meta})
		em.Result.AddNode(paramNode)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: paramNode.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: line}))
		for _, typeName := range bounds {
			declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: paramNode.ID, Kind: basetypes.EdgeTypedAs, Ref: kotlinDeclaredTypeRef(typeName), SourceFile: em.FilePath, SourceNode: param, Line: line, Origin: basetypes.OriginASTInferred})
		}
	}
}

// kotlinWhereBounds collects explicit Kotlin where-clause constraints by parameter name.
func kotlinWhereBounds(declaration *sitter.Node, src []byte) map[string][]string {
	result := map[string][]string{}
	constraints := kotlinFindChild(declaration, "type_constraints")
	if constraints == nil {
		return result
	}
	for i := 0; i < int(constraints.NamedChildCount()); i++ {
		constraint := constraints.NamedChild(i)
		if constraint == nil || constraint.Type() != "type_constraint" || constraint.NamedChildCount() < 2 {
			continue
		}
		name := strings.TrimSpace(constraint.NamedChild(0).Content(src))
		bound := strings.TrimSpace(constraint.NamedChild(1).Content(src))
		if name != "" && bound != "" {
			result[name] = append(result[name], bound)
		}
	}
	return result
}

func kotlinArgCount(node *sitter.Node, src []byte) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	if paramsNode := kotlinFindChild(node, "function_value_parameters"); paramsNode != nil {
		index := 0
		return arity.CountParameters(paramsNode, src, func(param *sitter.Node, source []byte) arity.ParameterKind {
			current := index
			index++
			if param != nil && param.Type() == "parameter_modifiers" {
				return arity.ParameterIgnored
			}
			if param == nil || param.Type() != "parameter" {
				return arity.ParameterIgnored
			}
			if kotlinParameterIsVariadic(paramsNode, current) {
				return arity.ParameterVariadic
			}
			if kotlinParameterHasDefault(param, source) {
				return arity.ParameterOptional
			}
			if current+1 < int(paramsNode.NamedChildCount()) {
				next := paramsNode.NamedChild(current + 1)
				if next != nil && next.Type() != "parameter" && next.Type() != "parameter_modifiers" {
					return arity.ParameterOptional
				}
			}
			return arity.ParameterRequired
		})
	}
	return nil
}

func kotlinParameterHasDefault(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		kind := strings.ToLower(child.Type())
		if strings.Contains(kind, "default") || strings.Contains(child.Content(src), "=") || kotlinParameterHasDefault(child, src) {
			return true
		}
	}
	return false
}

func kotlinParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := kotlinFindChild(node, "function_value_parameters")
	if paramsNode == nil {
		return nil
	}
	params := make([]string, 0, paramsNode.NamedChildCount())
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil || param.Type() != "parameter" {
			continue
		}
		name := kotlinParameterName(param, src)
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func kotlinReturnType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	seenParams := false
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "function_value_parameters" {
			seenParams = true
			continue
		}
		if seenParams {
			switch child.Type() {
			case "user_type", "nullable_type", "function_type", "parenthesized_type", "dynamic_type":
				return strings.TrimSpace(child.Content(src))
			}
		}
	}
	return ""
}
