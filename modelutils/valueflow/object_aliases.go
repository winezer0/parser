package valueflow

import (
	"fmt"
	"sort"
)

// objectAliasIdentity separates owner-local object identities without delimiter ambiguity.
func objectAliasIdentity(owner, object string) string {
	return fmt.Sprintf("%q|%q", owner, object)
}

// PossibleObjects returns a detached bounded alias component, or no conditional join.
func (state *State) PossibleObjects(owner, object string) []string {
	return append([]string(nil), state.aliases[objectAliasIdentity(owner, object)]...)
}

// JoinObjects retains both actual reference targets after a conditional binding.
func (state *State) JoinObjects(owner, left, right string) {
	if owner == "" || left == "" || right == "" || left == right {
		return
	}
	objects := map[string]bool{left: true, right: true}
	for _, object := range append(state.PossibleObjects(owner, left), state.PossibleObjects(owner, right)...) {
		objects[object] = true
	}
	newKeys := 0
	var joined []string
	for object := range objects {
		joined = append(joined, object)
		if _, exists := state.aliases[objectAliasIdentity(owner, object)]; !exists {
			newKeys++
		}
	}
	if len(joined) > state.limits.MaxValues || len(state.definitions)+len(state.aliases)+newKeys > state.limits.MaxStates {
		state.truncated = true
		return
	}
	sort.Strings(joined)
	for _, object := range joined {
		state.aliases[objectAliasIdentity(owner, object)] = joined
	}
}

// objectsMayAlias requires an actual conditional reference join in the same callable.
func objectsMayAlias(objects []string, left, right Location) bool {
	if left.OwnerID != right.OwnerID || left.ObjectID == right.ObjectID {
		return false
	}
	index := sort.SearchStrings(objects, right.ObjectID)
	return index < len(objects) && objects[index] == right.ObjectID
}
