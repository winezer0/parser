// Package valueflow maintains bounded language-neutral location/value definitions.
package valueflow

import (
	"fmt"
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

const invalidLimitsMessage = "valueflow: limits must be positive"

// Limits bounds local location and definition expansion independently of graph budgets.
type Limits struct{ MaxStates, MaxLocations, MaxValues, MaxPathDepth int }

// DefaultLimits returns the frozen local abstraction limits.
func DefaultLimits() Limits {
	return Limits{MaxStates: 1024, MaxLocations: 64, MaxValues: 32, MaxPathDepth: 8}
}

// NormalizeLimits applies bounded defaults while rejecting negative configuration values.
func NormalizeLimits(limits Limits) (Limits, error) {
	defaults := DefaultLimits()
	for _, pair := range [][2]*int{{&limits.MaxStates, &defaults.MaxStates}, {&limits.MaxLocations, &defaults.MaxLocations}, {&limits.MaxValues, &defaults.MaxValues}, {&limits.MaxPathDepth, &defaults.MaxPathDepth}} {
		if *pair[0] < 0 {
			return Limits{}, fmt.Errorf(invalidLimitsMessage)
		}
		if *pair[0] == 0 {
			*pair[0] = *pair[1]
		}
	}
	return limits, nil
}

// Location identifies one object and typed element or field in its callable context.
type Location struct {
	ObjectID, OwnerID, Field, AliasGroup string
	Key                                  basetypes.ValueKey
}

// Value carries a real graph value and whether its definition is conditional.
type Value struct {
	ID        string
	Candidate bool
}

type definition struct {
	location Location
	values   []Value
}

// State stores reaching location definitions with explicit truncation.
type State struct {
	limits      Limits
	definitions map[string]definition
	objectKeys  map[string][]string
	aliases     map[string][]string
	truncated   bool
}

// New creates a state using the fixed bounded defaults.
func New() *State { return newState(DefaultLimits()) }

// NewBounded validates caller-supplied local abstraction limits.
func NewBounded(limits Limits) (*State, error) {
	if limits.MaxStates <= 0 || limits.MaxLocations <= 0 || limits.MaxValues <= 0 || limits.MaxPathDepth <= 0 {
		return nil, fmt.Errorf(invalidLimitsMessage)
	}
	return newState(limits), nil
}

// newState initializes independent definition ownership.
func newState(limits Limits) *State {
	return &State{limits: limits, definitions: map[string]definition{}, objectKeys: map[string][]string{}, aliases: map[string][]string{}}
}

// Truncated reports whether any possible definition was rejected by a bound.
func (state *State) Truncated() bool { return state.truncated }

// Clone creates an independent control-flow snapshot with the same configured bounds.
func (state *State) Clone() *State {
	cloned := newState(state.limits)
	cloned.truncated = state.truncated
	for key, objects := range state.aliases {
		cloned.aliases[key] = append([]string(nil), objects...)
	}
	for key, current := range state.definitions {
		current.values = append([]Value(nil), current.values...)
		cloned.definitions[key] = current
		cloned.objectKeys[current.location.ObjectID] = append(cloned.objectKeys[current.location.ObjectID], key)
	}
	return cloned
}

// Write replaces only a unique exact location; conditional writes preserve reaching values.
func (state *State) Write(location Location, values []Value, weak bool) {
	weak = weak || len(state.PossibleObjects(location.OwnerID, location.ObjectID)) > 1
	key := locationIdentity(location)
	if !state.admit(location, key) {
		state.truncated = true
		return
	}
	if location.Key.Identity() == "" && location.Field == "" {
		weak = true
	}
	if location.AliasGroup != "" {
		weak = true
	}
	if weak {
		values = append(append([]Value(nil), state.definitions[key].values...), values...)
	}
	values = uniqueValues(values, weak)
	if len(values) > state.limits.MaxValues {
		state.truncated = true
		values = values[:state.limits.MaxValues]
	}
	if _, exists := state.definitions[key]; !exists {
		state.objectKeys[location.ObjectID] = append(state.objectKeys[location.ObjectID], key)
	}
	state.definitions[key] = definition{location: location, values: values}
}

// SummarizeCandidate replaces a content location's representations after its graph summary preserves every prior definition.
func (state *State) SummarizeCandidate(location Location, summary string) bool {
	if summary == "" || state.truncated || location.AliasGroup != "" || len(state.PossibleObjects(location.OwnerID, location.ObjectID)) > 1 || location.Field != basetypes.ContentStorageField || location.Key.Identity() != "" {
		return false
	}
	key := locationIdentity(location)
	current, ok := state.definitions[key]
	if !ok {
		return false
	}
	for _, value := range current.values {
		if value.ID == summary && value.Candidate {
			current.values = []Value{{ID: summary, Candidate: true}}
			state.definitions[key] = current
			return true
		}
	}
	return false
}

// Read returns only definitions with an actual same-location or bounded may-alias basis.
func (state *State) Read(location Location) []Value {
	var values []Value
	objects := state.aliases[objectAliasIdentity(location.OwnerID, location.ObjectID)]
	for _, key := range state.readKeys(location, objects) {
		definition := state.definitions[key]
		other := definition.location
		aliased := objectsMayAlias(objects, location, other)
		if aliased {
			other.ObjectID = location.ObjectID
		}
		possible, candidate := locationsIntersect(location, other)
		candidate = candidate || aliased || len(objects) > 1
		if !possible {
			continue
		}
		for _, value := range definition.values {
			value.Candidate = value.Candidate || candidate
			values = append(values, value)
		}
	}
	values = uniqueValues(values, false)
	if len(values) > state.limits.MaxValues {
		state.truncated = true
		values = values[:state.limits.MaxValues]
	}
	return values
}

// CopyObject snapshots value-type fields without sharing subsequent writes.
func (state *State) CopyObject(from, to, owner string) {
	var copies []definition
	objects := state.PossibleObjects(owner, from)
	if len(objects) == 0 {
		objects = []string{from}
	}
	for _, definition := range state.definitions {
		if !containsObject(objects, definition.location.ObjectID) || definition.location.OwnerID != owner {
			continue
		}
		definition.location.ObjectID = to
		definition.location.AliasGroup = ""
		definition.values = append([]Value(nil), definition.values...)
		copies = append(copies, definition)
	}
	sort.Slice(copies, func(i, j int) bool {
		return locationIdentity(copies[i].location) < locationIdentity(copies[j].location)
	})
	for _, definition := range copies {
		state.Write(definition.location, definition.values, len(objects) > 1)
	}
}

// containsObject checks an admitted object identity without broadening the snapshot scope.
func containsObject(objects []string, object string) bool {
	for _, candidate := range objects {
		if candidate == object {
			return true
		}
	}
	return false
}

// admit checks both per-object locations and per-callable state bounds.
func (state *State) admit(location Location, key string) bool {
	if location.ObjectID == "" || location.OwnerID == "" || len(strings.Split(location.Field, ".")) > state.limits.MaxPathDepth {
		return false
	}
	if _, exists := state.definitions[key]; exists {
		return true
	}
	if len(state.definitions)+len(state.aliases) >= state.limits.MaxStates {
		return false
	}
	return len(state.objectKeys[location.ObjectID]) < state.limits.MaxLocations
}

// readKeys narrows exact object reads while retaining group and conditional aliases.
func (state *State) readKeys(location Location, objects []string) []string {
	if location.AliasGroup != "" {
		keys := make([]string, 0, len(state.definitions))
		for key := range state.definitions {
			keys = append(keys, key)
		}
		return keys
	}
	keys := state.objectKeys[location.ObjectID]
	if len(objects) == 0 {
		return keys
	}
	keys = append([]string(nil), keys...)
	for _, object := range objects {
		if object != location.ObjectID {
			keys = append(keys, state.objectKeys[object]...)
		}
	}
	return keys
}

// locationIdentity includes callable, object, field and typed key without separator ambiguity.
func locationIdentity(location Location) string {
	return fmt.Sprintf("%q|%q|%q|%q", location.OwnerID, location.ObjectID, location.Field, location.Key.Identity())
}

// locationsIntersect never joins provably distinct allocations, fields or exact typed keys.
func locationsIntersect(left, right Location) (bool, bool) {
	if left.OwnerID != right.OwnerID {
		return false, false
	}
	alias := left.ObjectID != right.ObjectID
	if alias && (left.AliasGroup == "" || left.AliasGroup != right.AliasGroup) {
		return false, false
	}
	if left.Field != "" || right.Field != "" {
		if left.Field != right.Field {
			return false, false
		}
		if left.Key.Kind == "" && right.Key.Kind == "" {
			return true, alias
		}
	}
	lkey, rkey := left.Key.Identity(), right.Key.Identity()
	if lkey != "" && rkey != "" {
		return lkey == rkey, alias
	}
	return true, true
}

// uniqueValues sorts and merges uncertainty without retaining caller-owned slices.
func uniqueValues(values []Value, candidate bool) []Value {
	byID := map[string]Value{}
	for _, value := range values {
		if value.ID == "" {
			continue
		}
		value.Candidate = value.Candidate || candidate || byID[value.ID].Candidate
		byID[value.ID] = value
	}
	result := make([]Value, 0, len(byID))
	for _, value := range byID {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
