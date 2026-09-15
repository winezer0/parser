package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/externalapi"
	"github.com/winezer0/parser/langmeta/stdlib"
	sitter "github.com/winezer0/parser/tsitter"
)

// typeEnv maps variable names to inferred type names, maintained at the file level
type typeEnv map[string]string

type goTypeBinding struct {
	name        string
	typeName    string
	declaration *sitter.Node
	scope       *sitter.Node
}

// newGoTypeBinding records one lexical short-variable type fact.
func newGoTypeBinding(name, typeName string, declaration *sitter.Node) goTypeBinding {
	return goTypeBinding{name: name, typeName: typeName, declaration: declaration, scope: enclosingGoBindingScope(declaration)}
}

// lookupGoTypeBinding returns the nearest visible lexical binding at a use site.
func lookupGoTypeBinding(bindings []goTypeBinding, use *sitter.Node, name string) (string, bool) {
	if use == nil || name == "" {
		return "", false
	}
	matchedName := false
	bestStart := uint32(0)
	bestType := ""
	for _, binding := range bindings {
		if binding.name != name {
			continue
		}
		matchedName = true
		if binding.declaration == nil || binding.scope == nil || binding.declaration.StartByte() > use.StartByte() || !goNodeContains(binding.scope, use) {
			continue
		}
		if bestType == "" || binding.scope.StartByte() >= bestStart {
			bestStart = binding.scope.StartByte()
			bestType = binding.typeName
		}
	}
	return bestType, matchedName
}

func enclosingGoBindingScope(node *sitter.Node) *sitter.Node {
	for current := node; current != nil; current = current.Parent() {
		switch current.Type() {
		case "block", "function_declaration", "method_declaration", "func_literal":
			return current
		}
	}
	return nil
}

func goNodeContains(scope, node *sitter.Node) bool {
	return scope != nil && node != nil && scope.StartByte() <= node.StartByte() && scope.EndByte() >= node.EndByte()
}

// goRangeResultType returns the statically justified binding type for one range slot.
func goRangeResultType(container string, position int) string {
	container = strings.TrimSpace(container)
	if strings.HasPrefix(container, "[]") {
		if position == 1 {
			return strings.TrimSpace(container[2:])
		}
		return ""
	}
	if strings.HasPrefix(container, "[") {
		if end := strings.IndexByte(container, ']'); end >= 0 && position == 1 {
			return strings.TrimSpace(container[end+1:])
		}
		return ""
	}
	if strings.HasPrefix(container, "map[") {
		end := strings.IndexByte(container, ']')
		if end < 0 {
			return ""
		}
		if position == 0 {
			return strings.TrimSpace(container[4:end])
		}
		if position == 1 {
			return strings.TrimSpace(container[end+1:])
		}
	}
	return ""
}

// collectGoRangeTypes derives range bindings after call-result types are collected.
func collectGoRangeTypes(node *sitter.Node, src []byte, tenv typeEnv) {
	if node == nil {
		return
	}
	if node.Type() == "range_clause" {
		collectGoRangeClauseTypes(node, src, tenv)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		collectGoRangeTypes(node.NamedChild(index), src, tenv)
	}
}

// collectGoRangeClauseTypes records bindings for one range clause.
func collectGoRangeClauseTypes(node *sitter.Node, src []byte, tenv typeEnv) {
	left, right := node.ChildByFieldName("left"), node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	sourceType := tenv[strings.TrimSpace(right.Content(src))]
	items := []*sitter.Node{left}
	if left.Type() == "expression_list" {
		items = items[:0]
		for index := 0; index < int(left.NamedChildCount()); index++ {
			items = append(items, left.NamedChild(index))
		}
	}
	for position, item := range items {
		if item == nil || item.Type() != "identifier" {
			continue
		}
		name := item.Content(src)
		if name == "" || name == "_" {
			continue
		}
		if result := goRangeResultType(sourceType, position); result != "" {
			tenv[name] = result
		}
	}
}

// normalizeGoTypeName normalizes Go type name
// "*pkg.Foo" → "Foo", "[]*Foo" → "Foo", "map[K]V" → ""
func normalizeGoTypeName(t string) string {
	t = strings.TrimSpace(t)
	// Remove array/slice prefix
	t = strings.TrimPrefix(t, "[]")
	if strings.HasPrefix(t, "[") {
		if end := strings.Index(t, "]"); end >= 0 {
			t = t[end+1:]
		}
	}
	// Skip map/chan/func types
	if strings.HasPrefix(t, "map[") || strings.HasPrefix(t, "chan ") || strings.HasPrefix(t, "func(") {
		return ""
	}
	// Remove pointer prefix
	t = strings.TrimPrefix(t, "*")
	// Preserve the last segment of the package qualified name
	if i := strings.LastIndex(t, "."); i >= 0 {
		t = t[i+1:]
	}
	// Remove generic parameters
	if i := strings.Index(t, "["); i >= 0 {
		t = t[:i]
	}
	// Skip Go basic types
	switch t {
	case "string", "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64", "complex64", "complex128",
		"bool", "byte", "rune", "error", "any":
		return ""
	}
	if t == "" {
		return ""
	}
	return t
}

// inferTypeFromGoExpr infers type from RHS of short variable declaration
// Supports compound literals, pointer compound literals, qualified compound literals, and constructor conventions
func inferTypeFromGoExpr(node *sitter.Node, src []byte) string {
	return inferTypeFromGoExprWithContext(node, src, nil, nil)
}

// inferTypeFromGoExprWithContext adds exact imported API return facts to syntax inference.
func inferTypeFromGoExprWithContext(node *sitter.Node, src []byte, tenv typeEnv, imports map[string]string) string {
	return inferTypeFromGoExprAtPosition(node, src, tenv, imports, 0)
}

// inferTypeFromGoExprAtPosition returns the declared result type for one assignment slot.
func inferTypeFromGoExprAtPosition(node *sitter.Node, src []byte, tenv typeEnv, imports map[string]string, position int) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "expression_list":
		if node.NamedChildCount() == 1 {
			return inferTypeFromGoExprAtPosition(node.NamedChild(0), src, tenv, imports, position)
		}
	case "composite_literal":
		return compositeLiteralType(node, src)
	case "unary_expression":
		// &Foo{...} — The operator is "&" (the first child) and the operand is a compound literal
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() == "composite_literal" {
				return compositeLiteralType(c, src)
			}
		}
	case "call_expression":
		if typeName := catalogCallReturnTypeAtPosition(node, src, tenv, imports, position); typeName != "" {
			return typeName
		}
		if position != 0 {
			return ""
		}
		// Constructor convention: NewFoo(...) → Foo
		fn := node.ChildByFieldName("function")
		if fn == nil {
			return ""
		}
		var callName string
		switch fn.Type() {
		case "identifier":
			callName = fn.Content(src)
		case "selector_expression":
			field := fn.ChildByFieldName("field")
			if field != nil {
				callName = field.Content(src)
			}
		}
		if strings.HasPrefix(callName, "New") && len(callName) > 3 {
			return callName[3:]
		}
	}
	return ""
}

// catalogCallReturnType returns a type only for an exact imported API signature.
func catalogCallReturnType(call *sitter.Node, src []byte, tenv typeEnv, imports map[string]string) string {
	return catalogCallReturnTypeAtPosition(call, src, tenv, imports, 0)
}

// catalogCallReturnTypeAtPosition returns an exact catalog result for one call slot.
func catalogCallReturnTypeAtPosition(call *sitter.Node, src []byte, tenv typeEnv, imports map[string]string, position int) string {
	if call == nil || call.Type() != "call_expression" {
		return ""
	}
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != "selector_expression" {
		return ""
	}
	operand := function.ChildByFieldName("operand")
	field := function.ChildByFieldName("field")
	if operand == nil || field == nil {
		return ""
	}
	receiver, name := strings.TrimSpace(operand.Content(src)), strings.TrimSpace(field.Content(src))
	if packagePath := imports[receiver]; packagePath != "" {
		return catalogPackageCallReturnType(packagePath, name, position)
	}
	if chain, ok := resolveGoStdlibChainType(receiver, tenv, imports); ok {
		if returnType := catalogMethodReturnTypeAtPosition(chain.packagePath, chain.name, name, position); returnType != "" {
			return returnType
		}
	}
	receiverType := normalizeGoTypeName(tenv[receiver])
	if receiverType == "" {
		receiverType = normalizeGoTypeName(enclosingGoParameterType(call, src, receiver))
	}
	return uniqueCatalogMethodReturnTypeAtPosition(imports, receiverType, name, position)
}

// catalogPackageCallReturnType returns one positional package-call result.
func catalogPackageCallReturnType(packagePath, name string, position int) string {
	if function, ok := stdlib.LookupFunction(basetypes.LanguageGo, packagePath, name); ok {
		if result := catalogResultAt(function.ReturnTypes, "", position); result != "" {
			return result
		}
	}
	if factory, ok := stdlib.LookupFactoryReturn(basetypes.LanguageGo, packagePath, name); ok {
		return catalogResultAt(factory.ReturnTypes, factory.ReturnType, position)
	}
	if function, ok := externalapi.LookupFunction(basetypes.LanguageGo, packagePath, name); ok {
		if result := catalogResultAt(function.ReturnTypes, "", position); result != "" {
			return result
		}
	}
	if factory, ok := externalapi.LookupFactoryReturn(basetypes.LanguageGo, packagePath, name); ok {
		return catalogResultAt(factory.ReturnTypes, factory.ReturnType, position)
	}
	return ""
}

// enclosingGoParameterType reads the receiver operand's declared parameter type.
func enclosingGoParameterType(node *sitter.Node, src []byte, name string) string {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() != "function_declaration" && current.Type() != "method_declaration" && current.Type() != "func_literal" {
			continue
		}
		parameters := current.ChildByFieldName("parameters")
		if parameters == nil {
			return ""
		}
		return extractGoParamTypes(parameters, src)[name]
	}
	return ""
}

func catalogFactoryReturnType(packagePath, name string) string {
	if factory, ok := stdlib.LookupFactoryReturn(basetypes.LanguageGo, packagePath, name); ok {
		return normalizeGoTypeName(factory.ReturnType)
	}
	if factory, ok := externalapi.LookupFactoryReturn(basetypes.LanguageGo, packagePath, name); ok {
		return normalizeGoTypeName(factory.ReturnType)
	}
	return ""
}

func uniqueCatalogMethodReturnType(imports map[string]string, receiverType, name string) string {
	return uniqueCatalogMethodReturnTypeAtPosition(imports, receiverType, name, 0)
}

// uniqueCatalogMethodReturnTypeAtPosition requires one imported package to own the method result.
func uniqueCatalogMethodReturnTypeAtPosition(imports map[string]string, receiverType, name string, position int) string {
	if receiverType == "" || name == "" {
		return ""
	}
	matched := ""
	for _, packagePath := range imports {
		returnType := catalogMethodReturnTypeAtPosition(packagePath, receiverType, name, position)
		if returnType == "" {
			continue
		}
		if matched != "" && matched != returnType {
			return ""
		}
		matched = returnType
	}
	return matched
}

func catalogMethodReturnType(packagePath, receiverType, name string) string {
	return catalogMethodReturnTypeAtPosition(packagePath, receiverType, name, 0)
}

// catalogMethodReturnTypeAtPosition returns one exact method result slot.
func catalogMethodReturnTypeAtPosition(packagePath, receiverType, name string, position int) string {
	if method, ok := stdlib.LookupReceiverMethod(basetypes.LanguageGo, packagePath, receiverType, name); ok {
		return catalogResultAt(method.ReturnTypes, method.ReturnType, position)
	}
	if method, ok := externalapi.LookupReceiverMethod(basetypes.LanguageGo, packagePath, receiverType, name); ok {
		return catalogResultAt(method.ReturnTypes, method.ReturnType, position)
	}
	return ""
}

// catalogResultAt reads a positional result while retaining the primary-result contract.
func catalogResultAt(returnTypes []string, primary string, position int) string {
	if position >= 0 && position < len(returnTypes) {
		return normalizeGoCatalogBindingType(returnTypes[position])
	}
	if position == 0 {
		return normalizeGoCatalogBindingType(primary)
	}
	return ""
}

// normalizeGoCatalogBindingType preserves container shape and normalizes named receiver types.
func normalizeGoCatalogBindingType(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "error" || strings.HasPrefix(raw, "[]") || strings.HasPrefix(raw, "[") || strings.HasPrefix(raw, "map[") || strings.HasPrefix(raw, "chan ") {
		return raw
	}
	return normalizeGoTypeName(raw)
}

// compositeLiteralType returns the type name of the composite literal
func compositeLiteralType(lit *sitter.Node, src []byte) string {
	t := lit.ChildByFieldName("type")
	if t == nil {
		return ""
	}
	switch t.Type() {
	case "type_identifier":
		return t.Content(src)
	case "qualified_type":
		nameNode := t.ChildByFieldName("name")
		if nameNode != nil {
			return nameNode.Content(src)
		}
	case "pointer_type":
		for i := 0; i < int(t.NamedChildCount()); i++ {
			c := t.NamedChild(i)
			if c != nil && c.Type() == "type_identifier" {
				return c.Content(src)
			}
		}
	}
	return ""
}
