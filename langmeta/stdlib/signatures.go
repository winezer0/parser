package stdlib

import "github.com/winezer0/parser/langmeta/callshape"

// MatchFunction selects call-compatible facts without changing the callable's shared identity.
func MatchFunction(function Function, call callshape.Call) (Function, bool) {
	signatures := function.Signatures
	if len(signatures) == 0 {
		signatures = []callshape.Signature{{ArgCount: function.ArgCount, ParamTypes: function.ParamTypes, ReturnTypes: function.ReturnTypes, Availability: function.Availability, ContentModel: function.ContentModel}}
	}
	selected, ok := callshape.Select(function.Language, signatures, call)
	function.ArgCount, function.ParamTypes, function.ReturnTypes = selected.ArgCount, selected.ParamTypes, selected.ReturnTypes
	function.Availability, function.ContentModel = selected.Availability, selected.ContentModel
	return function, ok
}

// MatchMethod keeps different overload models separate and retains common facts under ambiguity.
func MatchMethod(method Method, call callshape.Call) (Method, bool) {
	signatures := method.Signatures
	if len(signatures) == 0 {
		signatures = []callshape.Signature{{ArgCount: method.ArgCount, ParamTypes: method.ParamTypes, ReturnTypes: method.ReturnTypes, Availability: method.Availability, ContentModel: method.ContentModel}}
	}
	selected, ok := callshape.Select(method.Language, signatures, call)
	method.ArgCount, method.ParamTypes, method.ReturnTypes = selected.ArgCount, selected.ParamTypes, selected.ReturnTypes
	method.Availability, method.ContentModel = selected.Availability, selected.ContentModel
	return method, ok
}
