package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const (
	pyBuiltinGetattr      = "getattr"
	pyLookupComment       = "comment"
	pyDynamicStringSyntax = "string"
)

// pyDynamicKey admits a literal only from one actual string expression, never quoted compound syntax.
func pyDynamicKey(call pyDeferredCall) (string, basetypes.DynamicKeyKind) {
	raw := strings.TrimSpace(call.key)
	if call.keyNode == nil || (call.keyNode.Type() != sourceProjectionIdentifier && call.keyNode.Type() != pyDynamicStringSyntax) ||
		strings.HasPrefix(raw, `'''`) || strings.HasPrefix(raw, `"""`) {
		return raw, basetypes.DynamicKeyUnknown
	}
	return normalizeDynamicKey(raw)
}

// pyReflectionCall extracts actual positional lookup arguments after establishing builtin identity.
func pyReflectionCall(call pyDeferredCall, result *basetypes.ExtractionResult) (pyDeferredCall, bool) {
	if !pyBuiltinLookupCall(call, result) {
		return call, false
	}
	lookup := call.expr.ChildByFieldName(pyFunctionField)
	arguments := lookup.ChildByFieldName(operationArgumentsField)
	var values []*tsitter.Node
	for i := 0; arguments != nil && i < int(arguments.NamedChildCount()); i++ {
		child := arguments.NamedChild(i)
		switch child.Type() {
		case pyLookupComment:
			continue
		case operationKeywordArgument, operationListSplat, operationDictionarySplat:
			return call, false
		}
		values = append(values, child)
	}
	if len(values) < 2 || len(values) > 3 {
		return call, false
	}
	call.receiver, call.key = values[0].Content(call.src), values[1].Content(call.src)
	call.keyNode = values[1]
	return call, true
}

// pyBuiltinLookupCall requires the actual lookup identifier to select the builtin runtime slot.
func pyBuiltinLookupCall(call pyDeferredCall, result *basetypes.ExtractionResult) bool {
	if result == nil || call.expr == nil {
		return false
	}
	lookup := call.expr.ChildByFieldName(pyFunctionField)
	if lookup == nil {
		return false
	}
	function := lookup.ChildByFieldName(pyFunctionField)
	if function != nil && function.Type() == operationSyntaxAttribute {
		object, member := function.ChildByFieldName(pyObjectField), function.ChildByFieldName(operationSyntaxAttribute)
		if object == nil || member == nil || object.Type() != sourceProjectionIdentifier || member.Content(call.src) != pyBuiltinGetattr {
			return false
		}
		selected := pyLexicalAt(object, object.Content(call.src), result.LexicalIndex)
		module, name, imported := lookupPyImport(object.Content(call.src), lookup, result)
		return !selected.Dynamic && selected.Binding.Stable && imported && module == pyBuiltinModule && name == object.Content(call.src)
	}
	selected := pyLexicalAt(lookup, call.name, result.LexicalIndex)
	if selected.Dynamic || selected.Deferred && !selected.Binding.Stable {
		return false
	}
	if call.name == pyBuiltinGetattr && selected.State == basetypes.LexicalAbsent {
		return true
	}
	module, name, imported := lookupPyImport(call.name, lookup, result)
	return imported && module == pyBuiltinModule && name == pyBuiltinGetattr
}

// resolveOpaqueReturnedCall preserves a callable-result boundary without guessing its returned target.
func (h *PyHandler) resolveOpaqueReturnedCall(em *tsemitter.NodeEmitter, caller string, call pyDeferredCall) {
	target := pyCallCandidate(em.ScopeID(), em.FilePath, call, basetypes.KindFunction, "*", "")
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: caller, To: target, Kind: basetypes.EdgeCalls, SourceNode: call.expr,
		Origin:         basetypes.OriginASTInferred,
		Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
		Meta:           map[string]any{basetypes.MetaLexicalState: basetypes.LexicalUnknown},
	}))
}
