package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	pyDecoratedDefinition = "decorated_definition"
	pyDecoratorKind       = "decorator"
	pyFunctionField       = "function"
	pyObjectField         = "object"
	pyDecoratorPrefix     = "@"
	pyClassDefinitionKind = "class_definition"
	pyBodyField           = "body"
)

// pyMethodReceiverBinding admits only proven builtin descriptors and ordinary instance methods.
func pyMethodReceiverBinding(function *tsitter.Node, source []byte) string {
	parent := function.Parent()
	if parent == nil || parent.Type() != pyDecoratedDefinition {
		return basetypes.CallReceiverBound
	}
	mode, count := "", 0
	for index := uint32(0); index < parent.NamedChildCount(); index++ {
		decorator := parent.NamedChild(int(index))
		if decorator.Type() != pyDecoratorKind {
			continue
		}
		count++
		expression := strings.TrimPrefix(strings.TrimSpace(decorator.Content(source)), pyDecoratorPrefix)
		if !pyDecoratorScopeUnshadowed(function, expression, source) {
			return ""
		}
		switch {
		case pyModuleDecoratorAlias(function, expression, source, pyBuiltinClassmethod):
			mode = basetypes.CallReceiverClass
		case pyModuleDecoratorAlias(function, expression, source, pyBuiltinStaticmethod):
			mode = basetypes.CallReceiverNone
		default:
			return ""
		}
	}
	if count != 1 {
		return ""
	}
	return mode
}

// pyDecoratorScopeUnshadowed rejects enclosing callable and class-local decorator rebindings.
func pyDecoratorScopeUnshadowed(function *tsitter.Node, expression string, source []byte) bool {
	name := strings.Split(expression, ".")[0]
	for ancestor := function.Parent(); ancestor != nil; ancestor = ancestor.Parent() {
		if ancestor.Type() == operationCallableKind0 {
			return false
		}
		if ancestor.Type() == pyClassDefinitionKind && pyClassDecoratorNameBound(ancestor, function, name, source) {
			return false
		}
	}
	return true
}

// pyClassDecoratorNameBound checks only statements preceding the current decorated method.
func pyClassDecoratorNameBound(class, function *tsitter.Node, name string, source []byte) bool {
	body := class.ChildByFieldName(pyBodyField)
	for index := uint32(0); body != nil && index < body.NamedChildCount(); index++ {
		statement := body.NamedChild(int(index))
		if statement.StartByte() >= function.StartByte() {
			break
		}
		if pyModuleStatementMayBind(statement, name, nil, source) {
			return true
		}
	}
	return false
}

// pyStampCallReceiverMode distinguishes a lexical class from a bound object without guessing names.
func pyStampCallReceiverMode(meta map[string]any, call pyDeferredCall, result *basetypes.ExtractionResult) {
	selected := pyLexicalAt(call.expr, call.receiver, result.LexicalIndex)
	if selected.State != basetypes.LexicalBound {
		return
	}
	switch selected.Binding.Kind {
	case basetypes.LexicalType:
		meta[basetypes.MetaCallReceiverMode] = basetypes.CallReceiverExplicit
		basetypes.StampReceiverTypeEvidence(meta, result, call.receiver, basetypes.ReceiverEvidenceExplicit)
	case basetypes.LexicalVariable, basetypes.LexicalParameter:
		meta[basetypes.MetaCallReceiverMode] = basetypes.CallReceiverBound
	}
}
