// Package lexical validates and queries immutable lexical binding snapshots.
package lexical

import (
	"fmt"
	"sort"

	"github.com/winezer0/parser/basetypes"
)

// Index owns a detached snapshot and precomputed name/scope indexes.
type Index struct {
	snapshot   basetypes.LexicalSnapshot
	scopes     map[int]basetypes.LexicalScopeFact
	bindings   map[int]map[nameKey][]basetypes.LexicalBindingFact
	ordered    []basetypes.LexicalScopeFact
	redirects  map[int]map[nameKey]int
	regions    []basetypes.LexicalRegionFact
	nameWrites []basetypes.LexicalNameWriteFact
}

// Before reports strict source order for known positions.
func Before(a, b basetypes.LexicalPosition) bool {
	return a.Line < b.Line || a.Line == b.Line && a.Column < b.Column
}

// Contains reports containment in a half-open source range.
func Contains(scope basetypes.LexicalScopeFact, at basetypes.LexicalPosition) bool {
	return known(at) && !Before(at, scope.Start) && Before(at, scope.End)
}

// known reports whether both source coordinates are present.
func known(at basetypes.LexicalPosition) bool { return at.Line > 0 && at.Column > 0 }

// New validates and detaches a snapshot before exposing read-only queries.
func New(snapshot *basetypes.LexicalSnapshot) (*Index, error) {
	if snapshot == nil {
		return nil, nil
	}
	if snapshot.Version != basetypes.LexicalVersion {
		return nil, fmt.Errorf("unsupported lexical snapshot version %d", snapshot.Version)
	}
	index := &Index{scopes: make(map[int]basetypes.LexicalScopeFact), bindings: make(map[int]map[nameKey][]basetypes.LexicalBindingFact), redirects: make(map[int]map[nameKey]int)}
	index.snapshot = *snapshot
	index.snapshot.Scopes = nil
	index.snapshot.Bindings = nil
	index.snapshot.Redirects = nil
	index.snapshot.Regions = nil
	index.snapshot.NameWrites = nil
	index.snapshot.Diagnostics = append([]string(nil), snapshot.Diagnostics...)
	for _, scope := range snapshot.Scopes {
		if scope.ID <= 0 || !known(scope.Start) || !known(scope.End) || !Before(scope.Start, scope.End) {
			return nil, fmt.Errorf("invalid lexical scope %d", scope.ID)
		}
		if _, duplicate := index.scopes[scope.ID]; duplicate {
			return nil, fmt.Errorf("duplicate lexical scope %d", scope.ID)
		}
		if scope.LookupParentID != nil {
			parent := *scope.LookupParentID
			scope.LookupParentID = &parent
		}
		index.scopes[scope.ID] = scope
		index.snapshot.Scopes = append(index.snapshot.Scopes, scope)
	}
	if err := index.validateScopes(); err != nil {
		return nil, err
	}
	if err := index.prepareLookup(snapshot); err != nil {
		return nil, err
	}
	if err := index.prepareNameWrites(snapshot.NameWrites); err != nil {
		return nil, err
	}
	for _, binding := range snapshot.Bindings {
		if err := index.addBinding(binding); err != nil {
			return nil, err
		}
	}
	index.ordered = append([]basetypes.LexicalScopeFact(nil), index.snapshot.Scopes...)
	sort.Slice(index.ordered, func(i, j int) bool {
		a, b := index.ordered[i], index.ordered[j]
		if a.Start != b.Start {
			return Before(b.Start, a.Start)
		}
		if a.End == b.End {
			return index.scopeDepth(a.ID) > index.scopeDepth(b.ID)
		}
		return Before(a.End, b.End)
	})
	return index, nil
}

// validateScopes rejects orphaned, cyclic, and escaping parent ranges.
func (index *Index) validateScopes() error {
	roots := 0
	children := make(map[int][]basetypes.LexicalScopeFact)
	for _, scope := range index.scopes {
		children[scope.ParentID] = append(children[scope.ParentID], scope)
		if scope.ParentID == 0 {
			roots++
			continue
		}
		parent, exists := index.scopes[scope.ParentID]
		if !exists || Before(scope.Start, parent.Start) || Before(parent.End, scope.End) {
			return fmt.Errorf("invalid parent of lexical scope %d", scope.ID)
		}
		seen := map[int]bool{scope.ID: true}
		for id := scope.ParentID; id != 0; id = index.scopes[id].ParentID {
			if seen[id] {
				return fmt.Errorf("cyclic lexical scope %d", id)
			}
			seen[id] = true
		}
	}
	if roots != 1 {
		return fmt.Errorf("lexical snapshot requires one root, got %d", roots)
	}
	for _, siblings := range children {
		sort.Slice(siblings, func(i, j int) bool { return Before(siblings[i].Start, siblings[j].Start) })
		for i := 1; i < len(siblings); i++ {
			if Before(siblings[i].Start, siblings[i-1].End) {
				return fmt.Errorf("overlapping lexical scopes %d and %d", siblings[i-1].ID, siblings[i].ID)
			}
		}
	}
	return nil
}

// addBinding validates and copies one name binding into the index.
func (index *Index) addBinding(binding basetypes.LexicalBindingFact) error {
	scope, exists := index.scopes[binding.ScopeID]
	if !exists || binding.Name == "" || !validNamespace(binding.Namespace) || binding.Kind == "" || !validDeclaration(binding) || !known(binding.VisibleFrom) || Before(binding.VisibleFrom, scope.Start) || Before(scope.End, binding.VisibleFrom) {
		return fmt.Errorf("invalid lexical binding %q", binding.Name)
	}
	for _, at := range binding.AdditionalDeclarations {
		if binding.Implicit || !known(at) {
			return fmt.Errorf("invalid additional declaration for %q", binding.Name)
		}
	}
	binding.AdditionalDeclarations = append([]basetypes.LexicalPosition(nil), binding.AdditionalDeclarations...)
	if binding.CallableDeclaration != nil {
		at := *binding.CallableDeclaration
		if !known(at) || binding.Implicit {
			return fmt.Errorf("invalid callable declaration for %q", binding.Name)
		}
		binding.CallableDeclaration = &at
	}
	if binding.InitializedAt != nil {
		at := *binding.InitializedAt
		if !known(at) {
			return fmt.Errorf("invalid initialization for %q", binding.Name)
		}
		binding.InitializedAt = &at
	}
	if binding.CallableAt != nil {
		at := *binding.CallableAt
		if !known(at) {
			return fmt.Errorf("invalid callable for %q", binding.Name)
		}
		binding.CallableAt = &at
	}
	binding.Events = append([]basetypes.LexicalBindingEvent(nil), binding.Events...)
	for _, event := range binding.Events {
		if !known(event.At) || !validState(event.State) || event.WriteTarget != (basetypes.LexicalPosition{}) && !known(event.WriteTarget) || event.CallableDeclaration != (basetypes.LexicalPosition{}) && (!known(event.CallableDeclaration) || event.State != basetypes.LexicalBound) {
			return fmt.Errorf("invalid lexical event for %q", binding.Name)
		}
	}
	sort.SliceStable(binding.Events, func(i, j int) bool { return Before(binding.Events[i].At, binding.Events[j].At) })
	if index.bindings[binding.ScopeID] == nil {
		index.bindings[binding.ScopeID] = make(map[nameKey][]basetypes.LexicalBindingFact)
	}
	key := nameKey{name: binding.Name, namespace: binding.Namespace}
	index.bindings[binding.ScopeID][key] = append(index.bindings[binding.ScopeID][key], binding)
	index.snapshot.Bindings = append(index.snapshot.Bindings, binding)
	return nil
}

// validDeclaration distinguishes source declarations from genuinely implicit names.
func validDeclaration(binding basetypes.LexicalBindingFact) bool {
	if binding.Implicit {
		return binding.Declaration == (basetypes.LexicalPosition{})
	}
	return known(binding.Declaration)
}

// FileBindings returns detached file and package declarations for same-package lookup.
func (index *Index) FileBindings() ([]basetypes.LexicalBindingFact, bool) {
	if index == nil {
		return nil, false
	}
	var result []basetypes.LexicalBindingFact
	for _, binding := range index.snapshot.Bindings {
		if scope := index.scopes[binding.ScopeID]; scope.ParentID == 0 || scope.Kind == basetypes.LexicalPackage {
			result = append(result, detachedBinding(binding))
		}
	}
	return result, index.snapshot.Complete
}

// BindingFacts returns detached declarations for consumers that need structural import evidence.
func (index *Index) BindingFacts() ([]basetypes.LexicalBindingFact, bool) {
	if index == nil {
		return nil, false
	}
	result := make([]basetypes.LexicalBindingFact, 0, len(index.snapshot.Bindings))
	for _, binding := range index.snapshot.Bindings {
		result = append(result, detachedBinding(binding))
	}
	return result, index.snapshot.Complete
}

// scopeDepth orders nested scopes whose syntax ranges are identical.
func (index *Index) scopeDepth(id int) int {
	depth := 0
	for id != 0 {
		depth++
		id = index.scopes[id].ParentID
	}
	return depth
}
