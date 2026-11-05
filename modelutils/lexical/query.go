package lexical

import "github.com/winezer0/parser/basetypes"

// Lookup finds a name using evaluation regions and explicit lexical lookup parents.
func (index *Index) Lookup(name string, at basetypes.LexicalPosition) basetypes.LexicalLookup {
	return index.LookupNamespace(name, "", at)
}

// LookupNamespace selects one explicit namespace; the empty namespace preserves default lookup.
func (index *Index) LookupNamespace(name, namespace string, at basetypes.LexicalPosition) basetypes.LexicalLookup {
	unknown := basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	if index == nil || !index.snapshot.Complete || name == "" || !validNamespace(namespace) || !known(at) {
		return unknown
	}
	key := nameKey{name: name, namespace: namespace}
	for _, region := range index.regions {
		if !Before(at, region.Start) && Before(at, region.End) {
			return index.lookupFrom(region.ScopeID, key, at)
		}
	}
	for _, scope := range index.ordered {
		if Contains(scope, at) {
			return index.lookupFrom(scope.ID, key, at)
		}
	}
	return unknown
}

// lookupParent keeps syntax containment independent from language name lookup.
func (index *Index) lookupParent(id int) int {
	scope := index.scopes[id]
	if scope.LookupParentID != nil {
		return *scope.LookupParentID
	}
	return scope.ParentID
}

// lookupFrom follows validated redirects without imposing execution order on closures.
func (index *Index) lookupFrom(id int, key nameKey, at basetypes.LexicalPosition) basetypes.LexicalLookup {
	delayed := false
	for id != 0 {
		scope := index.scopes[id]
		if target := index.redirects[id][key]; target != 0 {
			delayed = delayed || scope.Deferred
			id = target
			continue
		}
		binding := index.selectBinding(id, key, at, delayed)
		if binding != nil {
			result := bindingState(*binding, at, delayed)
			if scope.Dynamic {
				result.State = basetypes.LexicalUnknown
				result.Dynamic = true
			}
			if delayed || !binding.FallbackOnUnbound || result.State != basetypes.LexicalUninitialized {
				return result
			}
		} else if scope.Dynamic {
			return basetypes.LexicalLookup{State: basetypes.LexicalUnknown, BoundaryKind: scope.Kind}
		}
		delayed = delayed || scope.Deferred
		id = index.lookupParent(id)
	}
	return index.externalNameState(key, at, delayed)
}

// selectBinding respects ordered visibility even when execution is delayed.
func (index *Index) selectBinding(id int, key nameKey, at basetypes.LexicalPosition, delayed bool) *basetypes.LexicalBindingFact {
	var chosen *basetypes.LexicalBindingFact
	for _, binding := range index.bindings[id][key] {
		if (delayed && !binding.Ordered || !Before(at, binding.VisibleFrom)) && (chosen == nil || Before(chosen.VisibleFrom, binding.VisibleFrom)) {
			copy := binding
			chosen = &copy
		}
	}
	return chosen
}

// bindingState evaluates explicit direct-state events while preserving delayed uncertainty.
func bindingState(binding basetypes.LexicalBindingFact, at basetypes.LexicalPosition, delayed bool) basetypes.LexicalLookup {
	result := basetypes.LexicalLookup{State: basetypes.LexicalBound, Binding: detachedBinding(binding), Deferred: delayed || binding.DeferredWrite}
	if delayed && !binding.Stable {
		result.State = basetypes.LexicalUnknown
		return result
	}
	if binding.DeferredWrite && !delayed && binding.InitializedAt != nil && Before(at, *binding.InitializedAt) {
		result.State = basetypes.LexicalUninitialized
		return result
	}
	if binding.InitializedAt == nil {
		result.State = basetypes.LexicalUnknown
	} else if Before(at, *binding.InitializedAt) && !(delayed && binding.Stable) {
		result.State = basetypes.LexicalUninitialized
	}
	for _, event := range binding.Events {
		if Before(at, event.At) {
			break
		}
		result.State = event.State
		result.Binding.CallableDeclaration = nil
		result.Binding.CallableAt = nil
		if event.State == basetypes.LexicalBound && known(event.CallableDeclaration) {
			declaration, callableAt := event.CallableDeclaration, event.At
			result.Binding.CallableDeclaration = &declaration
			result.Binding.CallableAt = &callableAt
		}
		if event.Kind != "" {
			result.Binding.Kind = event.Kind
		}
		if known(event.Declaration) {
			result.Binding.Declaration = event.Declaration
		}
	}
	return result
}

// detachedBinding prevents callers from changing cached facts through pointer or slice fields.
func detachedBinding(binding basetypes.LexicalBindingFact) basetypes.LexicalBindingFact {
	if binding.CallableDeclaration != nil {
		at := *binding.CallableDeclaration
		binding.CallableDeclaration = &at
	}
	if binding.InitializedAt != nil {
		at := *binding.InitializedAt
		binding.InitializedAt = &at
	}
	if binding.CallableAt != nil {
		at := *binding.CallableAt
		binding.CallableAt = &at
	}
	binding.Events = append([]basetypes.LexicalBindingEvent(nil), binding.Events...)
	binding.AdditionalDeclarations = append([]basetypes.LexicalPosition(nil), binding.AdditionalDeclarations...)
	return binding
}
