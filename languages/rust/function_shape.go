package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitRustFunctionShapeSubGraph Emits sub-graph nodes and edges for Rust function signatures:
//   - KindParam nodes + EdgeParamOf + EdgeTypedAs (parameters)
//   - EdgeReturns (return type)
//
// Runs independently from stampRustFunctionShape (metadata filling), non-interfering.
func (h *RustHandler) emitRustFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	if declNode == nil {
		return
	}
	params := declNode.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil {
			continue
		}
		name := rustParamName(param, src)
		if name == "" {
			continue
		}
		startLine := int(param.StartPoint().Row) + 1
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(pos)}
		if mode := sourceReferenceMode(param, src); mode != "" {
			meta[basetypes.MetaReferenceMode] = mode
		}
		receiver := rustIsReceiverParameter(param)
		if receiver {
			meta[basetypes.MetaPosition] = 0
			meta[basetypes.MetaParameterKind] = basetypes.ParameterReceiver
		}
		rustStampDeclaration(meta, rustParameterToken(param))
		if startLine == 0 {
			startLine = declLine
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindParam, Name: name, FilePath: filePath,
			StartLine: startLine, EndLine: startLine, Language: basetypes.LanguageRust,
			Meta:     meta,
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column) + len(name),
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeParamOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		// Extract parameter type and emit typed_as edge
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			ref := rustDeclaredTypeRef(typeNode.Content(src))
			declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
				From: node.ID, Kind: basetypes.EdgeTypedAs, Ref: ref,
				SourceFile: filePath, SourceNode: typeNode, Line: startLine, Origin: basetypes.OriginASTInferred,
			})
			emitRustCompositeTypeReferences(node.ID, ref, typeNode, src, em, startLine)
		}
		if !receiver {
			pos++
		}
	}
	// Emit return type edge
	if retNode := declNode.ChildByFieldName("return_type"); retNode != nil {
		position := 0
		ref := rustDeclaredTypeRef(retNode.Content(src))
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
			From: ownerID, Kind: basetypes.EdgeReturns, Ref: ref,
			SourceFile: filePath, SourceNode: retNode, Line: declLine, ReturnPosition: &position, Origin: basetypes.OriginASTInferred,
		})
		emitRustCompositeTypeReferences(ownerID, ref, retNode, src, em, declLine)
	}
}

func emitRustCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if ref.Annotation != basetypes.TypeAnnotationComposite {
		return
	}
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: rustCompositeTypeNames(node, src), Raw: ref.Raw,
		Language: basetypes.LanguageRust, SourceFile: em.FilePath, SourceNode: node, Line: line,
	}); err != nil {
		panic(err)
	}
}

func rustCompositeTypeNames(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "type_identifier", "scoped_type_identifier", "primitive_type":
		return []string{normalizeRustTypeName(node.Content(src))}
	}
	names := make([]string, 0, node.NamedChildCount())
	for index := 0; index < int(node.NamedChildCount()); index++ {
		names = append(names, rustCompositeTypeNames(node.NamedChild(index), src)...)
	}
	return names
}

func rustDeclaredTypeRef(raw string) basetypes.DeclaredTypeRef {
	raw = strings.TrimSpace(raw)
	evidence := basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageRust}
	if raw == "" {
		return basetypes.DeclaredTypeRef{Annotation: basetypes.TypeAnnotationAbsent, Evidence: evidence, Reason: basetypes.TypeDecisionMissingAnnotation}
	}
	if strings.HasPrefix(raw, "(") || strings.HasPrefix(raw, "[") || strings.HasPrefix(raw, "dyn ") || strings.HasPrefix(raw, "impl ") || strings.Contains(raw, " fn(") || strings.HasPrefix(raw, "fn(") {
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: basetypes.DeclaredTypeShapeAnonymousComposite, Annotation: basetypes.TypeAnnotationComposite, Evidence: evidence, Reason: basetypes.TypeDecisionCompositeType}
	}
	name := normalizeRustTypeName(raw)
	shape := basetypes.DeclaredTypeShapeNamed
	modifiers := []string(nil)
	if strings.HasPrefix(raw, "&") || strings.HasPrefix(raw, "*") {
		shape, modifiers = basetypes.DeclaredTypeShapeDecoratedNamed, []string{"reference"}
	}
	if index := strings.IndexByte(name, '<'); index > 0 {
		name, shape = strings.TrimSpace(name[:index]), basetypes.DeclaredTypeShapeNamedGeneric
	}
	return basetypes.DeclaredTypeRef{Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: basetypes.LanguageRust}, Classification: basetypes.UnresolvedTargetClassification(), Shape: shape, Modifiers: modifiers, Annotation: basetypes.TypeAnnotationExplicit, Evidence: evidence, EmitEdge: name != "", Reason: basetypes.TypeDecisionUnresolvedTarget}
}

func (h *RustHandler) stampRustFunctionShape(node *sitter.Node, src []byte, meta map[string]any) {
	if node == nil || meta == nil {
		return
	}
	if params := rustParamNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	if ret := rustReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

func rustParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		return nil
	}
	params := make([]string, 0, int(paramsNode.NamedChildCount()))
	for index := 0; index < int(paramsNode.NamedChildCount()); index++ {
		param := paramsNode.NamedChild(index)
		if param == nil {
			continue
		}
		name := rustParamName(param, src)
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func rustParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if token := rustParameterToken(node); token != nil {
		return token.Content(src)
	}
	if nameNode := node.ChildByFieldName("pattern"); nameNode != nil {
		return strings.TrimSpace(nameNode.Content(src))
	}
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		return strings.TrimSpace(nameNode.Content(src))
	}
	text := strings.TrimSpace(node.Content(src))
	if text == "" {
		return ""
	}
	if idx := strings.Index(text, ":"); idx >= 0 {
		text = text[:idx]
	}
	text = strings.TrimSpace(strings.TrimPrefix(text, "mut "))
	text = strings.TrimSpace(strings.TrimPrefix(text, "&"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "mut "))
	return text
}

func rustReturnType(node *sitter.Node, src []byte) string {
	retNode := node.ChildByFieldName("return_type")
	if retNode == nil {
		return ""
	}
	return normalizeRustTypeName(retNode.Content(src))
}

func rustArgCount(node *sitter.Node) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	return arity.CountFieldParameters(node, "parameters", nil, func(parameter *sitter.Node, _ []byte) arity.ParameterKind {
		if rustIsReceiverParameter(parameter) {
			return arity.ParameterIgnored
		}
		switch parameter.Type() {
		case rustParameterKind:
			return arity.ParameterRequired
		case rustVariadicParameterKind:
			return arity.ParameterVariadic
		default:
			return arity.ParameterIgnored
		}
	})
}
