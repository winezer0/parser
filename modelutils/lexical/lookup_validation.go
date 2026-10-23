package lexical

import (
	"fmt"
	"sort"

	"github.com/winezer0/parser/basetypes"
)

// validState accepts only the public lexical result states.
func validState(state string) bool {
	return state == basetypes.LexicalBound || state == basetypes.LexicalUninitialized || state == basetypes.LexicalUnknown
}

// validNamespace rejects unsupported lookup categories instead of proving false absence.
func validNamespace(namespace string) bool {
	switch namespace {
	case "", basetypes.LexicalNamespaceValue, basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceMethod, basetypes.LexicalNamespaceMacro, basetypes.LexicalNamespaceFunction, basetypes.LexicalNamespaceConstant, basetypes.LexicalNamespaceTag, basetypes.LexicalNamespaceLabel, basetypes.LexicalNamespaceMember:
		return true
	default:
		return false
	}
}

// prepareLookup validates name redirects, independent lookup parents, and evaluation regions.
func (index *Index) prepareLookup(snapshot *basetypes.LexicalSnapshot) error {
	for _, scope := range index.scopes {
		if err := index.validateLookupChain(scope.ID, nameKey{}); err != nil {
			return err
		}
	}
	for _, redirect := range snapshot.Redirects {
		if redirect.Name == "" || !validNamespace(redirect.Namespace) || index.scopes[redirect.ScopeID].ID == 0 || index.scopes[redirect.TargetScopeID].ID == 0 {
			return fmt.Errorf("invalid lexical redirect %q", redirect.Name)
		}
		if index.redirects[redirect.ScopeID] == nil {
			index.redirects[redirect.ScopeID] = make(map[nameKey]int)
		}
		key := nameKey{name: redirect.Name, namespace: redirect.Namespace}
		if _, exists := index.redirects[redirect.ScopeID][key]; exists {
			return fmt.Errorf("duplicate lexical redirect %q", redirect.Name)
		}
		index.redirects[redirect.ScopeID][key] = redirect.TargetScopeID
	}
	for _, redirect := range snapshot.Redirects {
		if err := index.validateLookupChain(redirect.ScopeID, nameKey{name: redirect.Name, namespace: redirect.Namespace}); err != nil {
			return err
		}
	}
	index.regions = append([]basetypes.LexicalRegionFact(nil), snapshot.Regions...)
	var root basetypes.LexicalScopeFact
	for _, scope := range index.scopes {
		if scope.ParentID == 0 {
			root = scope
		}
	}
	for _, region := range index.regions {
		if index.scopes[region.ScopeID].ID == 0 || !known(region.Start) || !known(region.End) || !Before(region.Start, region.End) || Before(region.Start, root.Start) || Before(root.End, region.End) {
			return fmt.Errorf("invalid lexical evaluation region")
		}
	}
	sort.SliceStable(index.regions, func(i, j int) bool {
		a, b := index.regions[i], index.regions[j]
		if a.Start != b.Start {
			return Before(b.Start, a.Start)
		}
		return Before(a.End, b.End)
	})
	return nil
}

// validateLookupChain rejects both missing lookup parents and name-specific cycles.
func (index *Index) validateLookupChain(id int, key nameKey) error {
	seen := make(map[int]bool)
	for id != 0 {
		if seen[id] || index.scopes[id].ID == 0 {
			return fmt.Errorf("invalid lexical lookup chain at scope %d for %q", id, key.name)
		}
		seen[id] = true
		if target := index.redirects[id][key]; target != 0 {
			id = target
		} else {
			id = index.lookupParent(id)
		}
	}
	return nil
}
