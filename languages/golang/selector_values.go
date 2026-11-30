package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/externalapi"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	goSelectorFieldName          = "field"
	goSelectorArgumentList       = "argument_list"
	goSelectorIncrement          = "inc_statement"
	goSelectorDecrement          = "dec_statement"
	goRouteFunctionHandlerMethod = "HandleFunc"
)

// goSelectorIsRead excludes callees and direct write targets handled by their own extractors.
func goSelectorIsRead(selector *sitter.Node) bool {
	if selector == nil {
		return false
	}
	parent := selector.Parent()
	operation := selector
	for parent != nil && parent.Type() == operationSyntaxParenthesizedValue {
		operation, parent = parent, parent.Parent()
	}
	if parent == nil {
		return true
	}
	if parent.Type() == operationSyntaxCallExpression {
		function := parent.ChildByFieldName(operationSyntaxFunctionField)
		return function == nil || !function.Equal(operation)
	}
	if parent.Type() == goSelectorIncrement || parent.Type() == goSelectorDecrement {
		return false
	}
	if parent.Type() != operationSyntaxExpressionList {
		return true
	}
	assignment := parent.Parent()
	if assignment == nil || assignment.Type() != operationSyntaxAssignmentStatement {
		return true
	}
	left := assignment.ChildByFieldName(operationSyntaxLeftField)
	return left == nil || !left.Equal(parent)
}

// goImportedValueKind uses exact catalog evidence before retaining an unknown package value.
func goImportedValueKind(packagePath string, value goDeferredValueSel, context goValueSelContext) basetypes.NodeKind {
	name := value.field
	if global, ok := stdlib.LookupGlobal(basetypes.LanguageGo, packagePath, name); ok {
		return global.Kind
	}
	if global, ok := externalapi.LookupGlobal(basetypes.LanguageGo, packagePath, name); ok {
		return global.Kind
	}
	if _, ok := stdlib.LookupFunction(basetypes.LanguageGo, packagePath, name); ok {
		return basetypes.KindFunction
	}
	if _, ok := externalapi.LookupFunction(basetypes.LanguageGo, packagePath, name); ok {
		return basetypes.KindFunction
	}
	if _, ok := stdlib.LookupType(basetypes.LanguageGo, packagePath, name); ok {
		return basetypes.KindType
	}
	if _, ok := externalapi.LookupType(basetypes.LanguageGo, packagePath, name); ok {
		return basetypes.KindType
	}
	if goSelectorIsRouteCallable(value.node, context) {
		return basetypes.KindFunction
	}
	return basetypes.KindVariable
}

// goSelectorIsRouteCallable reuses proven route signatures for otherwise unknown imported callback values.
func goSelectorIsRouteCallable(selector *sitter.Node, context goValueSelContext) bool {
	if selector == nil || selector.Parent() == nil {
		return false
	}
	arguments := selector.Parent()
	if arguments.Type() != goSelectorArgumentList {
		return false
	}
	call := arguments.Parent()
	if call == nil || call.Type() != operationSyntaxCallExpression {
		return false
	}
	function := goCallableBase(call.ChildByFieldName(operationSyntaxFunctionField))
	if function == nil || function.Type() != operationSyntaxSelectorExpression {
		return false
	}
	receiver, method := function.ChildByFieldName(operationSyntaxOperandField), function.ChildByFieldName(goSelectorFieldName)
	if receiver == nil || method == nil {
		return false
	}
	_, _, framework, ok := detectGoFrameworkRoute(call, receiver.Content(context.source), method.Content(context.source), context.source, context.imports)
	if !ok {
		return false
	}
	callableArgs := framework == basetypes.FrameworkGin || framework == basetypes.FrameworkEcho || framework == basetypes.FrameworkFiber || method.Content(context.source) == goRouteFunctionHandlerMethod
	return callableArgs && arguments.NamedChildCount() > 1 && !arguments.NamedChild(0).Equal(selector)
}

// scopedGoSelectorContext reuses declaration-owned type evidence and masks shadowed file-wide hints.
func scopedGoSelectorContext(value goDeferredValueSel, context goValueSelContext, em *tsemitter.NodeEmitter) goValueSelContext {
	root := strings.SplitN(stripGoChainArguments(value.receiver), ".", 2)[0]
	declared, bound := lookupGoTypeBinding(em.Result.LexicalIndex, context.localTypes, value.node, root)
	if !bound {
		return context
	}
	env := make(typeEnv, len(context.tenv)+1)
	for name, typ := range context.tenv {
		env[name] = typ
	}
	env[root] = normalizeGoParamTypeName(declared)
	imports := make(map[string]string, len(context.imports))
	for name, path := range context.imports {
		if name != root {
			imports[name] = path
		}
	}
	context.tenv, context.imports, context.paramsByFunc = env, imports, nil
	return context
}
