package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppTypeEnv maps variable names to inferred type names, maintained at function level
type cppTypeEnv map[string]string

// buildCppLocalTypeEnvs builds local type environments
func buildCppLocalTypeEnvs(root *sitter.Node, src []byte, funcRanges *funcRange) map[string]cppTypeEnv {
	envs := make(map[string]cppTypeEnv)
	owners := functions.BuildFunctionBodyIndex(root, funcRanges, "function_definition")
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "declaration" {
			callerID := cppOwnerIDAt(node, owners)
			if callerID != "" {
				typeName := cppDeclarationTypeName(node, src)
				if typeName != "" {
					names := cppDeclarationNames(node, src)
					if len(names) > 0 {
						env := envs[callerID]
						if env == nil {
							env = make(cppTypeEnv)
							envs[callerID] = env
						}
						for _, name := range names {
							env[name] = typeName
						}
					}
				}
			}
		}
		if cppIsValueParameter(node) {
			callerID := cppOwnerIDAt(node, owners)
			if callerID != "" {
				typeName := cppDeclarationTypeName(node, src)
				name := cppParameterName(node, src)
				if typeName != "" && name != "" {
					if envs[callerID] == nil {
						envs[callerID] = make(cppTypeEnv)
					}
					envs[callerID][name] = typeName
				}
			}
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			walk(node.NamedChild(index))
		}
	}
	walk(root)
	return envs
}

// cppDeclarationTypeName gets the type name from a declaration
func cppDeclarationTypeName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		typeName := cppNormalizeTypeName(typeNode.Content(src))
		if typeName == "auto" {
			return ""
		}
		return typeName
	}
	return ""
}

// cppNormalizeTypeName normalizes C++ type names  C++
func cppNormalizeTypeName(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	for _, prefix := range []string{"const ", "struct ", "class ", "typename ", "volatile "} {
		typeName = strings.TrimPrefix(typeName, prefix)
	}
	typeName = strings.TrimSpace(strings.TrimRight(typeName, "*& "))
	if index := strings.Index(typeName, "<"); index >= 0 {
		typeName = strings.TrimSpace(typeName[:index])
	}
	return typeName
}

// cppDeclarationNames gets the list of variable names from a declaration
func cppDeclarationNames(node *sitter.Node, src []byte) []string {
	var names []string
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_identifier", "primitive_type", "qualified_identifier", "template_type", "sized_type_specifier", "struct_specifier", "union_specifier", "enum_specifier", "storage_class_specifier", "type_qualifier":
			continue
		}
		if name := cppDeclarationName(child, src); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// cppDeclarationName extracts the variable name from a declaration
func cppDeclarationName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier":
		return strings.TrimSpace(node.Content(src))
	case "init_declarator":
		if declarator := node.ChildByFieldName("declarator"); declarator != nil {
			return cppExtractDeclaratorName(declarator, src)
		}
		return cppExtractDeclaratorName(node, src)
	case "pointer_declarator", "reference_declarator", "array_declarator", "parenthesized_declarator", "function_declarator":
		return cppExtractDeclaratorName(node, src)
	}
	return ""
}

// resolveCppReceiverTypeFromNode resolves the receiver type from a call node
func resolveCppReceiverTypeFromNode(callNode *sitter.Node, src []byte, callerID string, tenv map[string]cppTypeEnv, types map[string]bool, methods cppMethodIndex) string {
	if callNode == nil {
		return ""
	}
	function := callNode.ChildByFieldName("function")
	if function == nil {
		return ""
	}
	switch function.Type() {
	case "field_expression":
		return resolveCppValueTypeFromNode(cppFieldExpressionReceiverNode(function), src, callerID, tenv, types, methods)
	case "qualified_identifier":
		receiver := cppNormalizeTypeName(cppQualifiedIdentifierScope(function, src))
		if types[receiver] {
			return receiver
		}
	}
	return ""
}

// resolveCppValueTypeFromNode resolves the value type from an AST node  AST
func resolveCppValueTypeFromNode(node *sitter.Node, src []byte, callerID string, tenv map[string]cppTypeEnv, types map[string]bool, methods cppMethodIndex) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier":
		name := strings.TrimSpace(node.Content(src))
		if resolved, scoped := cppDeclaredValueTypeAt(node, src, name); scoped {
			if resolved != "" {
				return resolved
			}
			return ""
		}
		if env := tenv[callerID]; env != nil {
			if resolved := env[name]; resolved != "" {
				return resolved
			}
		}
		name = cppNormalizeTypeName(name)
		if types[name] {
			return name
		}
	case "qualified_identifier":
		name := cppNormalizeTypeName(node.Content(src))
		if types[name] {
			return name
		}
		scope := cppNormalizeTypeName(cppQualifiedIdentifierScope(node, src))
		if types[scope] {
			return scope
		}
	case "field_expression":
		return ""
	case "call_expression":
		return inferCppInvocationReturnType(node, src, callerID, tenv, types, methods)
	}
	text := cppNormalizeTypeName(strings.TrimSpace(node.Content(src)))
	if text != "" {
		if env := tenv[callerID]; env != nil {
			if resolved := env[text]; resolved != "" {
				return resolved
			}
		}
		if types[text] {
			return text
		}
	}
	return ""
}

// cppDeclaredValueTypeAt chooses only declarations visible before an identifier access.
func cppDeclaredValueTypeAt(node *sitter.Node, src []byte, name string) (string, bool) {
	var callable *sitter.Node
	for current := node.Parent(); current != nil; current = current.Parent() {
		if current.Type() == "function_definition" || current.Type() == "lambda_expression" {
			callable = current
			break
		}
	}
	if callable == nil {
		return "", false
	}
	return cppCanonicalAliasAt(node, cppDeclaredValueTypeInCallable(node, callable, src, name), src), true
}

// cppDeclaredValueTypeInCallable resolves a visible declaration through explicit lambda captures.
func cppDeclaredValueTypeInCallable(node, callable *sitter.Node, src []byte, name string) string {
	resolved := ""
	declared := false
	var walk func(*sitter.Node)
	walk = func(current *sitter.Node) {
		if current == nil || current.StartByte() >= node.StartByte() {
			return
		}
		if current != callable && (current.Type() == "function_definition" || current.Type() == "lambda_expression") {
			return
		}
		if current.Type() == "declaration" && current.EndByte() <= node.StartByte() && cppIsAncestor(current.Parent(), node) {
			for _, declaredName := range cppDeclarationNames(current, src) {
				if declaredName == name {
					declared = true
					resolved = cppDeclarationTypeName(current, src)
				}
			}
		}
		for i := 0; i < int(current.NamedChildCount()); i++ {
			walk(current.NamedChild(i))
		}
	}
	walk(callable)
	if declared {
		return resolved
	}
	if parameterType := cppParameterTypeAt(callable, src, name); parameterType != "" {
		return parameterType
	}
	if callable.Type() != "lambda_expression" || !cppLambdaCapturesName(callable, src, name) {
		return ""
	}
	for parent := callable.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "function_definition" || parent.Type() == "lambda_expression" {
			return cppDeclaredValueTypeInCallable(node, parent, src, name)
		}
	}
	return ""
}

// cppIsAncestor reports lexical containment for a C++ declaration scope.
func cppIsAncestor(scope, node *sitter.Node) bool {
	for current := node; current != nil; current = current.Parent() {
		if current.Equal(scope) {
			return true
		}
	}
	return false
}

// cppParameterTypeAt recovers a parameter type from the owning function signature.
func cppParameterTypeAt(callable *sitter.Node, src []byte, name string) string {
	declarator := callable.ChildByFieldName("declarator")
	if declarator == nil {
		return ""
	}
	var result string
	var walk func(*sitter.Node)
	walk = func(current *sitter.Node) {
		if current == nil {
			return
		}
		if cppIsValueParameter(current) && cppParameterName(current, src) == name {
			result = cppDeclarationTypeName(current, src)
			return
		}
		for i := 0; i < int(current.NamedChildCount()); i++ {
			walk(current.NamedChild(i))
		}
	}
	walk(declarator)
	return result
}

// inferCppInvocationReturnType infers the return type of a function/method call /
func inferCppInvocationReturnType(node *sitter.Node, src []byte, callerID string, tenv map[string]cppTypeEnv, types map[string]bool, methods cppMethodIndex) string {
	if node == nil || node.Type() != "call_expression" {
		return ""
	}
	call := cppDeferredCall{
		name:     cppCallName(node, src),
		receiver: cppCallReceiverText(node, src),
		isMember: cppIsMemberCallNode(node),
		node:     node,
	}
	if call.name == "" || !call.isMember {
		return ""
	}
	receiverType := resolveCppCallReceiverType(call, callerID, src, tenv, types, methods)
	if receiverType == "" {
		return ""
	}
	method := findCppMethodInfo(methods, receiverType, call.name, cppCallArity(node))
	return cppNormalizeTypeName(method.returnType)
}

// resolveCppCallReceiverType resolves the receiver type from a deferred call struct  deferred
func resolveCppCallReceiverType(call cppDeferredCall, callerID string, src []byte, tenv map[string]cppTypeEnv, types map[string]bool, methods cppMethodIndex) string {
	if !call.isMember {
		return ""
	}
	if receiverType := resolveCppReceiverTypeFromNode(call.node, src, callerID, tenv, types, methods); receiverType != "" {
		return receiverType
	}
	if call.node != nil {
		if fn := call.node.ChildByFieldName("function"); fn != nil && fn.Type() == "field_expression" {
			if receiverNode := cppFieldExpressionReceiverNode(fn); receiverNode != nil && receiverNode.Type() == "identifier" {
				if _, scoped := cppDeclaredValueTypeAt(receiverNode, src, receiverNode.Content(src)); scoped {
					return ""
				}
			}
		}
	}
	receiver := cppNormalizeTypeName(call.receiver)
	if receiver == "" {
		return ""
	}
	if env := tenv[callerID]; env != nil {
		if receiverType := env[receiver]; receiverType != "" {
			return receiverType
		}
	}
	if types[receiver] {
		return receiver
	}
	return ""
}

// buildCppTypeIndex builds a type name index, including using namespace expansion , using namespace
func (h *CppHandler) buildCppTypeIndex(result *basetypes.ExtractionResult, nsMap cppNamespaceMap) map[string]bool {
	index := make(map[string]bool)
	if result != nil && result.FileFactIndex != nil {
		for _, name := range result.FileFactIndex.TypeNames() {
			index[name] = true
			if i := strings.LastIndex(name, "::"); i > 0 {
				index[name[i+2:]] = true
			}
		}
		return index
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindType && node.Name != "" {
			index[node.Name] = true
			// If the type name contains ::, extract the last segment as an unqualified name ::,
			if i := strings.LastIndex(node.Name, "::"); i > 0 {
				shortName := node.Name[i+2:]
				index[shortName] = true
			}
		}
	}
	return index
}
