package cpp

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCppFunctionShapeSubGraph emits C++ function signature sub-graph nodes and edges:
//   - KindParam node + EdgeParamOf + EdgeTypedAs (formal parameters)
//   - EdgeReturns (return type)
//
// Runs independently from stampCppFunctionShape (metadata filling), non-interfering
func (h *CppHandler) emitCppFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguageCpp, result)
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
		if p == nil || p.Type() != "parameter_declaration" {
			continue
		}
		if cppParameterIsVoid(p, src) {
			continue
		}
		name := cppParameterName(p, src)
		if name == "" {
			continue
		}
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: filePath, StartLine: declLine, IsResolved: false}, pc)
		startLine := int(p.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			ID:        paramID,
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(p.EndPoint().Row) + 1,
			Language:  basetypes.LanguageCpp,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
			StartCol:  int(p.StartPoint().Column), EndCol: int(p.EndPoint().Column),
		}
		if declaredType := cppParameterTypeText(p, src); declaredType != "" {
			node.Meta[basetypes.MetaFieldType] = declaredType
		}
		basetypes.ApplyParserContextToNode(node, pc)
		result.AddNode(node)
		edge := em.Edge(tsemitter.EdgeSpec{From: paramID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeParamOf, Line: startLine})
		edge.Origin = basetypes.OriginASTResolved
		basetypes.ApplyParserContextToEdge(edge, pc)
		result.AddEdge(edge)
		// Extract parameter type declaration and emit typed_as edge
		if typeNode := p.ChildByFieldName("type"); typeNode != nil {
			typeName := cppNormalizeTypeName(typeNode.Content(src))
			if typeName != "" {
				typedAsEdge := em.Edge(tsemitter.EdgeSpec{From: paramID, To: basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, IsResolved: false}, Kind: basetypes.EdgeTypedAs, Line: startLine})
				typedAsEdge.Origin = basetypes.OriginASTInferred
				basetypes.ApplyParserContextToEdge(typedAsEdge, pc)
				result.AddEdge(typedAsEdge)
			}
		}
		pos++
	}
	// Emit return type edge
	if ret := cppReturnType(declNode, src); ret != "" {
		edgeReturns := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: basetypes.ToNode{NodeKind: basetypes.KindType, Name: cppNormalizeTypeName(ret), IsResolved: false}, Kind: basetypes.EdgeReturns, Line: declLine})
		edgeReturns.Origin = basetypes.OriginASTInferred
		basetypes.ApplyParserContextToEdge(edgeReturns, pc)
		result.AddEdge(edgeReturns)
	}
}

// cppParameterTypeText preserves pointer, reference, array, and function-pointer qualifiers.
func cppParameterTypeText(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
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
		if param.Type() != "parameter_declaration" {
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
	return langutils.CountArguments(args)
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
		if param == nil || param.Type() != "parameter_declaration" {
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

// cppParameterIsVoid checks if the parameter declaration is void (C-style empty parameter)
func cppParameterIsVoid(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		if typeNode.Type() == "primitive_type" {
			return strings.TrimSpace(typeNode.Content(src)) == "void"
		}
		return false
	}
	return node.NamedChildCount() == 1 && node.NamedChild(0) != nil &&
		node.NamedChild(0).Type() == "primitive_type" &&
		strings.TrimSpace(node.NamedChild(0).Content(src)) == "void"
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
	text := strings.TrimSpace(node.Content(src))
	if text == "" {
		return ""
	}
	if idx := strings.Index(text, "="); idx >= 0 {
		text = text[:idx]
	}
	text = strings.TrimSpace(text)
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return ""
	}
	// Take the last field as the parameter name
	name := parts[len(parts)-1]
	name = strings.TrimLeft(name, "*&")
	if name == "" {
		return ""
	}
	// Exclude C++ keywords and type names
	if name == "const" || name == "volatile" || name == "auto" {
		return ""
	}
	return strings.TrimSpace(name)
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
	scope := qualified.ChildByFieldName("scope")
	if scope != nil {
		return strings.TrimSpace(scope.Content(src))
	}
	text := strings.TrimSpace(qualified.Content(src))
	name := qualified.ChildByFieldName("name")
	if name == nil {
		return ""
	}
	suffix := "::" + strings.TrimSpace(name.Content(src))
	if strings.HasSuffix(text, suffix) {
		return strings.TrimSpace(strings.TrimSuffix(text, suffix))
	}
	return ""
}

// cppFindQualifiedIdentifier recursively finds the qualified_identifier node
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
