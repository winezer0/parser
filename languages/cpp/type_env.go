package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppTypeEnv maps variable names to inferred type names, maintained at function level
type cppTypeEnv map[string]string

// buildCppLocalTypeEnvs builds local type environments
func buildCppLocalTypeEnvs(root *sitter.Node, src []byte, funcRanges *funcRange) map[string]cppTypeEnv {
	envs := make(map[string]cppTypeEnv)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "declaration" {
			callerID := findEnclosingFunc(funcRanges, int(node.StartPoint().Row)+1)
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
		if node.Type() == "parameter_declaration" {
			callerID := findEnclosingFunc(funcRanges, int(node.StartPoint().Row)+1)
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
		if typeName != "" && typeName != "auto" {
			return typeName
		}
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if cppIsDeclarationTypeNode(child) {
			typeName := cppNormalizeTypeName(child.Content(src))
			if typeName != "" && typeName != "auto" {
				return typeName
			}
		}
		if cppDeclarationName(child, src) != "" {
			break
		}
	}
	return ""
}

// cppIsDeclarationTypeNode checks if the node is a type node in a declaration
func cppIsDeclarationTypeNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "type_identifier", "primitive_type", "qualified_identifier", "template_type", "sized_type_specifier", "struct_specifier", "union_specifier", "enum_specifier":
		return true
	default:
		return false
	}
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
		return resolveCppValueTypeFromNode(cppFieldExpressionReceiverNode(node), src, callerID, tenv, types, methods)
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
	if result != nil && result.FileAnalysisIndex != nil {
		for name := range result.FileAnalysisIndex.TypesByName {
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
