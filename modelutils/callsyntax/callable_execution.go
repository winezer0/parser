package callsyntax

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	asyncKeyword               = "async"
	nativeGeneratorFunction    = "generator_function"
	nativeGeneratorDeclaration = "generator_function_declaration"
	// RustAsyncBlock identifies the native delayed block, not an ordinary lexical block.
	RustAsyncBlock = "async_block"
)

// CallableExecution reports native async syntax only on actual callable definitions.
// Library calls, Kotlin suspend modifiers and ordinary lambdas never prove task scheduling.
func CallableExecution(node *tsitter.Node, language string, source []byte) string {
	if node == nil || !asyncCallableKind(node.Type()) {
		return ""
	}
	if language == basetypes.LanguageCpp {
		if hasCoroutineSuspension(node.ChildByFieldName("body")) {
			return basetypes.CallableAsyncUnproven
		}
		return ""
	}
	if !hasAsyncModifier(node, source) {
		return ""
	}
	switch language {
	case basetypes.LanguagePython, basetypes.LanguageRust:
		return basetypes.CallableAsyncDeferred
	case basetypes.LanguageJavaScript, basetypes.LanguageTypeScript, basetypes.LanguageCSharp:
		if node.Type() == nativeGeneratorFunction || node.Type() == nativeGeneratorDeclaration {
			return basetypes.CallableAsyncDeferred
		}
		return basetypes.CallableAsyncEager
	default:
		return ""
	}
}

// asyncCallableKind limits modifier interpretation to native callable grammar nodes.
func asyncCallableKind(kind string) bool {
	switch kind {
	case "function_definition", "function_item", "function_declaration", "function_expression", "function", "arrow_function", "method_definition", "method_declaration", "local_function_statement", "lambda_expression", "anonymous_method_expression", "closure_expression", RustAsyncBlock, nativeGeneratorFunction, nativeGeneratorDeclaration:
		return true
	default:
		return false
	}
}

// RustCallableBody reads the grammar's unnamed async-block body or a named callable body.
func RustCallableBody(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() != RustAsyncBlock {
		return node.ChildByFieldName("body")
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if body := node.NamedChild(i); body.Type() == "block" {
			return body
		}
	}
	return nil
}

// hasCoroutineSuspension proves a C++ coroutine body without guessing promise initial-suspension policy.
func hasCoroutineSuspension(node *tsitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "co_await_expression", "co_return_statement", "co_yield_statement":
		return true
	case "lambda_expression", "function_definition":
		return false
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if hasCoroutineSuspension(node.NamedChild(i)) {
			return true
		}
	}
	return false
}

// hasAsyncModifier inspects only direct syntax modifiers, never nested callable bodies.
func hasAsyncModifier(node *tsitter.Node, source []byte) bool {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == asyncKeyword {
			return true
		}
		if child.Type() == "modifier" && child.Content(source) == asyncKeyword {
			return true
		}
		if child.Type() == "function_modifiers" && hasAsyncModifier(child, source) {
			return true
		}
	}
	return false
}
