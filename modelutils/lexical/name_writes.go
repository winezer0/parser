package lexical

import (
	"fmt"
	"sort"

	"github.com/winezer0/parser/basetypes"
)

// prepareNameWrites validates and detaches external writes without creating lexical slots.
func (index *Index) prepareNameWrites(writes []basetypes.LexicalNameWriteFact) error {
	for _, write := range writes {
		scope, exists := index.scopes[write.ScopeID]
		if !exists || !validNamespace(write.Namespace) || write.Name == "" && !write.Wildcard || write.Name != "" && write.Wildcard || !known(write.At) || Before(write.At, scope.Start) || Before(scope.End, write.At) {
			return fmt.Errorf("invalid external lexical write %q", write.Name)
		}
		if write.EffectiveFrom != nil {
			from := *write.EffectiveFrom
			root := scope
			for root.ParentID != 0 {
				root = index.scopes[root.ParentID]
			}
			if !known(from) || Before(from, root.Start) || Before(write.At, from) {
				return fmt.Errorf("invalid external lexical write activation %q", write.Name)
			}
			write.EffectiveFrom = &from
		}
		index.nameWrites = append(index.nameWrites, write)
	}
	sort.SliceStable(index.nameWrites, func(i, j int) bool { return Before(index.nameWrites[i].At, index.nameWrites[j].At) })
	return nil
}

// externalNameState applies ambient writes only after ordinary lexical lookup is exhausted.
func (index *Index) externalNameState(key nameKey, at basetypes.LexicalPosition, delayed bool) basetypes.LexicalLookup {
	for _, write := range index.nameWrites {
		if write.Namespace != key.namespace || !write.Wildcard && write.Name != key.name {
			continue
		}
		from := write.At
		if write.EffectiveFrom != nil {
			from = *write.EffectiveFrom
		}
		if delayed || write.Deferred || !Before(at, from) {
			return basetypes.LexicalLookup{State: basetypes.LexicalUnknown, Deferred: delayed || write.Deferred, Dynamic: true}
		}
	}
	return basetypes.LexicalLookup{State: basetypes.LexicalAbsent}
}
