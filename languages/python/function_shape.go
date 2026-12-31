package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyFunctionShape emits structured edges for a Python function signature.
func (h *PyHandler) emitPyFunctionShape(ownerID string, funcNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	if funcNode == nil {
		return
	}
	if params := funcNode.ChildByFieldName("parameters"); params != nil {
		h.emitPyParamNodes(ownerID, params, src, em, declLine)
	}
	h.emitPyReturnEdges(ownerID, pyReturnTypeRaw(funcNode, src), pyReturnAnnotationNode(funcNode), src, declLine, em)
	h.emitPyGenericParamNodes(ownerID, funcNode, src, em, declLine)
}

// emitPyParamNodes emits Python parameter nodes.
func (h *PyHandler) emitPyParamNodes(ownerID string, paramList *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	if paramList == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		param := paramList.NamedChild(i)
		if param == nil {
			continue
		}
		name := extractPyParamName(param, src)
		if name == "" {
			continue
		}
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(pos)}
		meta[basetypes.MetaParameterKind] = pyParameterKind(paramList, i, src)
		receiver := pyImplicitReceiver(paramList.Parent(), param, src)
		if receiver {
			meta[basetypes.MetaPosition] = 0
			meta[basetypes.MetaParameterKind] = basetypes.ParameterReceiver
		}
		// Variadic marker: *args / **kwargs.
		if strings.HasPrefix(name, "*") {
			meta[basetypes.MetaVariadic] = true
		}
		typeRef := pyDeclaredTypeRef(extractPyParamTypeText(param, src))
		for key, value := range declare.DeclaredTypeMetadata(typeRef) {
			meta[key] = value
		}
		if typeRef.EmitEdge {
			meta[basetypes.MetaType] = typeRef.Target.Name
		}
		node := newPyParameterNode(em, param, name, meta)
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: node.ID, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeParamOf, SourceFile: filePath, Line: line}))
		h.emitPyParamTypeEdge(node.ID, param, src, em, line)
		if !receiver {
			pos++
		}
	}
}

// newPyParameterNode shares the actual declaration coordinates with flow seeding.
func newPyParameterNode(em *tsemitter.NodeEmitter, param *sitter.Node, name string, meta map[string]any) *basetypes.Node {
	return em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindParam, Name: name,
		StartLine: basetypes.SourceLineFromTreeSitterRow(param.StartPoint().Row), EndLine: basetypes.SourceLineFromTreeSitterRow(param.EndPoint().Row),
		StartCol: basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(param.EndPoint().Column), Meta: meta})
}

// pyParameterKind identifies separator and splat boundaries without inferring call arguments.
func pyParameterKind(params *sitter.Node, index int, src []byte) string {
	name := extractPyParamName(params.NamedChild(index), src)
	if strings.HasPrefix(name, "**") {
		return basetypes.ParameterVarKeyword
	}
	if strings.HasPrefix(name, "*") {
		return basetypes.ParameterVarPositional
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		child := params.NamedChild(i)
		if child == nil {
			continue
		}
		if i > index && child.Type() == "positional_separator" {
			return basetypes.ParameterPositionalOnly
		}
		if i < index && (child.Type() == "keyword_separator" || strings.HasPrefix(extractPyParamName(child, src), "*")) {
			return basetypes.ParameterKeywordOnly
		}
	}
	return basetypes.ParameterPositionalOrKeyword
}

// extractPyParamTypeText extracts the parameter type annotation text.
func extractPyParamTypeText(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	switch param.Type() {
	case "typed_parameter", "typed_default_parameter":
		// Try NamedChild first to find the type child node.
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "type" {
				return child.Content(src)
			}
		}
	}
	return ""
}

// extractPyParamName extracts the parameter name.
func extractPyParamName(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	switch param.Type() {
	case "identifier":
		return param.Content(src)
	case "typed_parameter", "default_parameter", "typed_default_parameter":
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && (child.Type() == "list_splat_pattern" || child.Type() == "dictionary_splat_pattern") {
				return extractPyParamName(child, src)
			}
			if child != nil && child.Type() == "identifier" {
				return child.Content(src)
			}
		}
	case "list_splat_pattern":
		if child := param.NamedChild(0); child != nil {
			return "*" + child.Content(src)
		}
	case "dictionary_splat_pattern":
		if child := param.NamedChild(0); child != nil {
			return "**" + child.Content(src)
		}
	}
	return ""
}

// emitPyParamTypeEdge emits a parameter edge only for explicit named annotations.
func (h *PyHandler) emitPyParamTypeEdge(paramID string, param *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if param == nil {
		return
	}
	ref := pyDeclaredTypeRef(extractPyParamTypeText(param, src))
	declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
		From: paramID, Kind: basetypes.EdgeTypedAs, Ref: ref,
		Line: line, Origin: basetypes.OriginASTInferred,
	})
	emitPyCompositeTypeReferences(paramID, ref, pyAnnotationNode(param), src, em, line)
}

func pyReturnTypeRaw(funcNode *sitter.Node, src []byte) string {
	if funcNode == nil {
		return ""
	}
	for i := 0; i < int(funcNode.NamedChildCount()); i++ {
		child := funcNode.NamedChild(i)
		if child != nil && child.Type() == "type" {
			return strings.TrimSpace(child.Content(src))
		}
	}
	return ""
}

// emitPyReturnEdges emits one declaration edge for a named return annotation.
func (h *PyHandler) emitPyReturnEdges(ownerID, returnType string, typeNode *sitter.Node, src []byte, line int, em *tsemitter.NodeEmitter) {
	position := 0
	ref := pyDeclaredTypeRef(returnType)
	declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
		From: ownerID, Kind: basetypes.EdgeReturns, Ref: ref,
		Line: line, ReturnPosition: &position, Origin: basetypes.OriginASTInferred,
	})
	emitPyCompositeTypeReferences(ownerID, ref, typeNode, src, em, line)
}

func pyReturnAnnotationNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "type" {
			return child
		}
	}
	return nil
}

func emitPyCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if ref.Annotation != basetypes.TypeAnnotationComposite || node == nil {
		return
	}
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: pyCompositeTypeNames(node, src), Raw: ref.Raw,
		Language: basetypes.LanguagePython, SourceFile: em.FilePath, SourceNode: node, Line: line,
	}); err != nil {
		panic(err)
	}
}

func pyAnnotationNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "type" {
		return node
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		if found := pyAnnotationNode(node.NamedChild(index)); found != nil {
			return found
		}
	}
	return nil
}

func pyCompositeTypeNames(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	if node.Type() == "attribute" {
		name := strings.TrimSpace(node.Content(src))
		switch name {
		case "typing.Optional", "typing.Union", "typing.Callable", "typing.Tuple", "typing.Literal", "typing.Concatenate":
			return nil
		default:
			return []string{name}
		}
	}
	if node.Type() == "identifier" {
		name := strings.TrimSpace(node.Content(src))
		switch name {
		case "Optional", "Union", "Callable", "Tuple", "Literal", "Concatenate", "typing", "None":
			return nil
		default:
			return []string{name}
		}
	}
	names := make([]string, 0, node.NamedChildCount())
	for index := 0; index < int(node.NamedChildCount()); index++ {
		names = append(names, pyCompositeTypeNames(node.NamedChild(index), src)...)
	}
	return names
}

func pyDeclaredTypeRef(raw string) basetypes.DeclaredTypeRef {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return basetypes.DeclaredTypeRef{
			Annotation: basetypes.TypeAnnotationAbsent,
			Evidence:   basetypes.TypeEvidence{Level: basetypes.TypeEvidenceUnavailable, Source: basetypes.TypeEvidenceSourceFallback, Language: basetypes.LanguagePython},
			Reason:     basetypes.TypeDecisionMissingAnnotation,
		}
	}
	if pyIsCompositeAnnotation(raw) {
		return basetypes.DeclaredTypeRef{
			Raw: raw, Shape: basetypes.DeclaredTypeShapeAnonymousComposite,
			Annotation: basetypes.TypeAnnotationComposite,
			Evidence:   basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguagePython},
			Reason:     basetypes.TypeDecisionCompositeType,
		}
	}
	base := raw
	shape := basetypes.DeclaredTypeShapeNamed
	if index := strings.IndexByte(base, '['); index > 0 && strings.HasSuffix(base, "]") {
		base = strings.TrimSpace(base[:index])
		shape = basetypes.DeclaredTypeShapeNamedGeneric
	}
	pkgName := ""
	name := strings.TrimSpace(base)
	if index := strings.LastIndexByte(name, '.'); index > 0 {
		pkgName, name = name[:index], name[index+1:]
	}
	if name == "" || strings.Trim(name, ".") == "" {
		return basetypes.DeclaredTypeRef{
			Raw: raw, Shape: basetypes.DeclaredTypeShapeUnknown,
			Annotation: basetypes.TypeAnnotationUnresolved,
			Evidence:   basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguagePython},
			Reason:     basetypes.TypeDecisionParseFailure,
		}
	}
	return basetypes.DeclaredTypeRef{
		Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, PkgName: pkgName, Language: basetypes.LanguagePython},
		Classification: basetypes.UnresolvedTargetClassification(), Shape: shape,
		Annotation: basetypes.TypeAnnotationExplicit,
		Evidence:   basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguagePython},
		EmitEdge:   true, Reason: basetypes.TypeDecisionUnresolvedTarget,
	}
}

func pyIsCompositeAnnotation(raw string) bool {
	if len(pyResolveUnionType(raw)) > 1 {
		return true
	}
	base := raw
	if index := strings.IndexByte(raw, '['); index > 0 {
		base = strings.TrimSpace(raw[:index])
	}
	base = strings.TrimPrefix(base, "typing.")
	switch base {
	case "Optional", "Union", "Callable", "Tuple", "tuple", "Literal", "Concatenate":
		return true
	default:
		return strings.HasPrefix(raw, "(")
	}
}

func (h *PyHandler) emitPyGenericParamNodes(ownerID string, funcNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	if funcNode == nil {
		return
	}
	typeParams := funcNode.ChildByFieldName("type_parameters")
	if typeParams == nil {
		return
	}
	for i := 0; i < int(typeParams.NamedChildCount()); i++ {
		param := typeParams.NamedChild(i)
		if param == nil || param.Type() != "type" {
			continue
		}
		name := strings.TrimSpace(param.Content(src))
		bound := ""
		if before, after, ok := strings.Cut(name, ":"); ok {
			name = strings.TrimSpace(before)
			bound = strings.TrimSpace(after)
		}
		if name == "" {
			continue
		}
		tn := basetypes.ToNode{NodeKind: basetypes.KindGenericParam, FilePath: filePath, TypeName: "", Name: name, IsResolved: true}
		tn.StartLine = line
		gpID := em.ToNodeID(tn)
		ref := pyUnboundedGenericRef()
		if bound != "" {
			ref = pyDeclaredTypeRef(bound)
		}
		meta := declare.DeclaredTypeMetadata(ref)
		if bound != "" {
			meta[basetypes.MetaBound] = bound
		}
		genericNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: gpID, Kind: basetypes.KindGenericParam, Name: name,
			FilePath: filePath, StartLine: line, EndLine: line, Language: basetypes.LanguagePython, Meta: meta,
		})
		result.AddNode(genericNode)
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: genericNode.ID, Kind: basetypes.EdgeTypedAs, Ref: ref, Line: line, Origin: basetypes.OriginASTInferred})
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: gpID, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf,
			SourceFile: filePath, Line: line, Origin: basetypes.OriginASTResolved,
		}))
	}
}

func pyUnboundedGenericRef() basetypes.DeclaredTypeRef {
	ref := pyDeclaredTypeRef("")
	ref.Reason = basetypes.TypeDecisionUnboundedGeneric
	return ref
}
