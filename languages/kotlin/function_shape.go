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
// Runs independently from emitKotlinFunctionShape (metadata population)
func (h *KtHandler) emitKotlinFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	if declNode == nil {
		return
	}
	paramsNode := kotlinFindChild(declNode, "function_value_parameters")
	if paramsNode == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil || param.Type() != "parameter" {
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
		paramNode := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindParam, Name: name, FilePath: filePath, StartLine: startLine,
			StartCol: startCol, EndLine: int(param.EndPoint().Row) + 1,
			EndCol: basetypes.SourceColumnFromTreeSitterColumn(param.EndPoint().Column), Language: basetypes.LanguageKotlin,
			Meta: map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(pos)},
		})
		result.AddNode(paramNode)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: paramNode.ID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeParamOf, SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved}))
		// Extract the parameter type and emit the typed_as edge
		typeName := kotlinParamType(declNode, name, src)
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
	text := strings.TrimSpace(declNode.Content(src))
	start := strings.Index(text, "(")
	end := strings.Index(text, ")")
	if start < 0 || end <= start {
		return ""
	}
	body := strings.TrimSpace(text[start+1 : end])
	if body == "" {
		return ""
	}
	parts := strings.Split(body, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		fields := strings.SplitN(part, ":", 2)
		if len(fields) != 2 {
			continue
		}
		name := strings.TrimSpace(fields[0])
		if name == paramName {
			typeName := strings.TrimSpace(fields[1])
			if idx := strings.Index(typeName, "="); idx >= 0 {
				typeName = strings.TrimSpace(typeName[:idx])
			}
			return typeName
		}
	}
	return ""
}

// emitKotlinFunctionShape extracts Kotlin function parameter and return type metadata.
func (h *KtHandler) emitKotlinFunctionShape(node *sitter.Node, src []byte, target *basetypes.Node) {
	if node == nil || target == nil {
		return
	}
	meta := target.Meta
	if meta == nil {
		meta = map[string]any{}
		target.Meta = meta
	}
	if params := kotlinParamNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	if receiver := kotlinFindChild(node, "receiver_type"); receiver != nil {
		if receiverName := strings.TrimSpace(receiver.Content(src)); receiverName != "" {
			meta[basetypes.MetaReceiver] = receiverName
		}
	}
	target.ArgCount = kotlinArgCount(node, src)
	if ret := kotlinReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

func kotlinArgCount(node *sitter.Node, src []byte) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	if paramsNode := kotlinFindChild(node, "function_value_parameters"); paramsNode != nil {
		defaultCount := 0
		for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
			param := paramsNode.NamedChild(i)
			if param != nil && param.Type() != "parameter" {
				defaultCount++
			}
		}
		parameterOrdinal := 0
		parameterCount := int(paramsNode.NamedChildCount()) - defaultCount
		return arity.CountParameters(paramsNode, src, func(param *sitter.Node, source []byte) arity.ParameterKind {
			if param == nil || param.Type() != "parameter" {
				return arity.ParameterIgnored
			}
			isDefault := parameterOrdinal >= parameterCount-defaultCount
			parameterOrdinal++
			text := param.Content(source)
			if strings.Contains(text, "vararg") {
				return arity.ParameterVariadic
			}
			if isDefault || strings.Contains(text, "=") || kotlinParameterHasDefault(param, source) {
				return arity.ParameterOptional
			}
			return arity.ParameterRequired
		})
	}
	return kotlinArgCountFromText(node, src)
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

func kotlinArgCountFromText(node *sitter.Node, src []byte) *basetypes.ArityRange {
	params := kotlinParamNames(node, src)
	if len(params) == 0 {
		zero := 0
		text := strings.TrimSpace(node.Content(src))
		if strings.Contains(text, "()") {
			return basetypes.ArityPtr(basetypes.ExactArity(zero))
		}
		return nil
	}
	count := len(params)
	return basetypes.ArityPtr(basetypes.ExactArity(count))
}

func kotlinParamNames(node *sitter.Node, src []byte) []string {
	text := strings.TrimSpace(node.Content(src))
	start := strings.Index(text, "(")
	end := strings.Index(text, ")")
	if start < 0 || end <= start {
		return nil
	}
	body := strings.TrimSpace(text[start+1 : end])
	if body == "" {
		return nil
	}
	parts := strings.Split(body, ",")
	params := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		fields := strings.Split(part, ":")
		name := strings.TrimSpace(fields[0])
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func kotlinReturnType(node *sitter.Node, src []byte) string {
	text := strings.TrimSpace(node.Content(src))
	closeIdx := strings.Index(text, ")")
	if closeIdx < 0 {
		return ""
	}
	rest := strings.TrimSpace(text[closeIdx+1:])
	if !strings.HasPrefix(rest, ":") {
		return ""
	}
	rest = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
	for _, sep := range []string{"{", "="} {
		if idx := strings.Index(rest, sep); idx >= 0 {
			rest = rest[:idx]
		}
	}
	return strings.TrimSpace(rest)
}
