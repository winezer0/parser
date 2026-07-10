package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppTypeEnv 映射变量名到推断的类型名，在函数级别维护
type cppTypeEnv map[string]string

// buildCppLocalTypeEnvs 构建局部类型环境
func buildCppLocalTypeEnvs(root *sitter.Node, src []byte, funcRanges []funcRange) map[string]cppTypeEnv {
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
		for index := 0; index < int(node.NamedChildCount()); index++ {
			walk(node.NamedChild(index))
		}
	}
	walk(root)
	return envs
}

// cppDeclarationTypeName 获取声明中的类型名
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

// cppIsDeclarationTypeNode 判断节点是否为声明中的类型节点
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

// cppNormalizeTypeName 规范化 C++ 类型名称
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

// cppDeclarationNames 获取声明中的变量名列表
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

// cppDeclarationName 提取声明中的变量名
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

// resolveCppReceiverTypeFromNode 从调用节点解析接收者类型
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

// resolveCppValueTypeFromNode 从 AST 节点解析值的类型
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

// inferCppInvocationReturnType 推断函数/方法调用的返回类型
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

// resolveCppCallReceiverType 从 deferred 调用结构体解析接收者类型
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

// buildCppTypeIndex 构建类型名索引,包含 using namespace 展开
func (h *CppHandler) buildCppTypeIndex(result *basetypes.ExtractionResult, nsMap cppNamespaceMap) map[string]bool {
	index := make(map[string]bool)
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindType && node.Name != "" {
			index[node.Name] = true
			// 如果类型名包含 ::,提取最后一段作为未限定名
			if i := strings.LastIndex(node.Name, "::"); i > 0 {
				shortName := node.Name[i+2:]
				index[shortName] = true
			}
		}
	}
	return index
}
