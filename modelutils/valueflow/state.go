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
	Candidate                            bool
	// Alternatives belongs to this access, never to the independent target allocations.
	Alternatives []ObjectReference
}

// ObjectReference identifies a known object reached through a stored reference.
type ObjectReference struct {
	ObjectID, AliasGroup string
	Candidate            bool
}

// Value carries a real graph value and whether its definition is conditional.
type Value struct {
	ID        string
	Candidate bool
}

type definition struct {
	location  Location
	values    []Value
	reference *objectReference
}

type objectReference struct {
	targets   []ObjectReference
	candidate bool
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
		current.reference = cloneObjectReference(current.reference)
		cloned.definitions[key] = current
		cloned.objectKeys[current.location.ObjectID] = append(cloned.objectKeys[current.location.ObjectID], key)
	}
	return cloned
}

// Write replaces only a unique exact location; conditional writes preserve reaching values.
func (state *State) Write(location Location, values []Value, weak bool) {
	if len(location.Alternatives) > 0 {
		for _, target := range state.alternativeLocations(location) {
			state.Write(target, values, weak || target.Candidate)
		}
		return
	}
	weak = weak || location.Candidate || len(state.PossibleObjects(location.OwnerID, location.ObjectID)) > 1
	if location.Key.Identity() == "" && location.Field == "" || location.AliasGroup != "" {
		weak = true
	}
	key := locationIdentity(location)
	if location.ObjectID != "" && location.OwnerID != "" && len(strings.Split(location.Field, ".")) <= state.limits.MaxPathDepth {
		state.updateDescendants(location, weak)
	}
	if !state.admit(location, key) {
		state.truncated = true
		return
	}
	var reference *objectReference
	if weak {
		reference = cloneObjectReference(state.definitions[key].reference)
		if reference != nil {
			reference.candidate = true
		}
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
	state.definitions[key] = definition{location: location, values: values, reference: reference}
}

// BindReference records the object reached through one exact field or element location.
func (state *State) BindReference(location, target Location, weak bool) {
	if len(location.Alternatives) > 0 || len(target.Alternatives) > 0 {
		for _, receiver := range state.alternativeLocations(location) {
			for _, object := range state.alternativeLocations(target) {
				state.BindReference(receiver, object, weak || receiver.Candidate || object.Candidate)
			}
		}
		return
	}
	key := locationIdentity(location)
	current, exists := state.definitions[key]
	if !exists {
		if !state.admit(location, key) {
			state.truncated = true
			return
		}
		current = definition{location: location}
		state.objectKeys[location.ObjectID] = append(state.objectKeys[location.ObjectID], key)
	}
	if target.ObjectID == "" || target.OwnerID != "" && target.OwnerID != location.OwnerID {
		if weak && current.reference != nil {
			current.reference.candidate = true
			state.definitions[key] = current
		} else {
			current.reference = nil
			state.definitions[key] = current
		}
		return
	}
	if target.OwnerID == "" {
		target.OwnerID = location.OwnerID
	}
	reference := &objectReference{targets: []ObjectReference{{ObjectID: target.ObjectID, AliasGroup: target.AliasGroup}}, candidate: target.Candidate}
	if weak {
		reference.candidate = true
		if current.reference != nil {
			reference.targets = append(reference.targets, current.reference.targets...)
			reference.candidate = reference.candidate || current.reference.candidate
		}
	}
	reference.targets = uniqueObjectReferences(reference.targets)
	if len(reference.targets) > state.limits.MaxValues {
		state.truncated = true
		reference.targets = reference.targets[:state.limits.MaxValues]
	}
	if len(reference.targets) > 1 {
		reference.candidate = true
		// A stored pointer may select either object; that does not make the allocations aliases.
		// TestReferenceAlternativesDoNotJoinAllocations guards reads through saved pointers.
	}
	current.reference = reference
	state.definitions[key] = current
}

// References returns detached targets for a known reference-valued location.
func (state *State) References(location Location) []ObjectReference {
	if len(location.Alternatives) > 0 {
		var references []ObjectReference
		for _, target := range state.alternativeLocations(location) {
			for _, reference := range state.References(target) {
				reference.Candidate = reference.Candidate || target.Candidate
				references = append(references, reference)
			}
		}
		return state.boundedReferences(references)
	}
	definition, exists := state.definitions[locationIdentity(location)]
	if !exists || definition.reference == nil {
		return nil
	}
	targets := append([]ObjectReference(nil), definition.reference.targets...)
	for i := range targets {
		targets[i].Candidate = targets[i].Candidate || location.Candidate || definition.reference.candidate || len(targets) > 1
	}
	return targets
}

// ElementReferences returns reference targets stored in this object's keyed elements.
// Iteration cannot identify which runtime element is selected, so every result is a candidate.
func (state *State) ElementReferences(location Location) []ObjectReference {
	if len(location.Alternatives) > 0 {
		var references []ObjectReference
		for _, target := range state.alternativeLocations(location) {
			references = append(references, state.ElementReferences(target)...)
		}
		return state.boundedReferences(references)
	}
	objects := state.aliases[objectAliasIdentity(location.OwnerID, location.ObjectID)]
	keys := state.readKeys(location, objects)
	targets := make([]ObjectReference, 0)
	for _, key := range keys {
		definition, exists := state.definitions[key]
		if !exists {
			continue
		}
		other := definition.location
		aliased := objectsMayAlias(objects, location, other)
		if aliased {
			other.ObjectID = location.ObjectID
		}
		possible, _ := locationsIntersect(location, other)
		if !possible || definition.location.Field != "" || definition.location.Key.Identity() == "" || definition.reference == nil {
			continue
		}
		for _, target := range definition.reference.targets {
			target.Candidate = true
			targets = append(targets, target)
		}
	}
	return state.boundedReferences(targets)
}

// CopyElementFields joins keyed value fields into one uncertain iteration value.
func (state *State) CopyElementFields(from, to Location) bool {
	if len(from.Alternatives) > 0 {
		copied := false
		for _, target := range state.alternativeLocations(from) {
			copied = state.CopyElementFields(target, to) || copied
		}
		return copied
	}
	if from.OwnerID == "" || from.OwnerID != to.OwnerID || from.ObjectID == "" || to.ObjectID == "" {
		return false
	}
	objects := state.aliases[objectAliasIdentity(from.OwnerID, from.ObjectID)]
	keys := state.readKeys(from, objects)
	valuesByField := map[string][]Value{}
	referencesByField := map[string][]ObjectReference{}
	for _, key := range keys {
		definition, exists := state.definitions[key]
		if !exists {
			continue
		}
		other := definition.location
		aliased := objectsMayAlias(objects, from, other)
		if aliased {
			other.ObjectID = from.ObjectID
		}
		sameObject := definition.location.ObjectID == from.ObjectID || aliased
		if definition.location.OwnerID != from.OwnerID || !sameObject || definition.location.Field == "" || definition.location.Key.Identity() == "" {
			continue
		}
		field := definition.location.Field
		for _, value := range definition.values {
			value.Candidate = true
			valuesByField[field] = append(valuesByField[field], value)
		}
		if definition.reference != nil {
			for _, reference := range definition.reference.targets {
				reference.Candidate = true
				referencesByField[field] = append(referencesByField[field], reference)
			}
		}
	}
	fields := make([]string, 0, len(valuesByField)+len(referencesByField))
	seen := map[string]bool{}
	for field := range valuesByField {
		seen[field] = true
		fields = append(fields, field)
	}
	for field := range referencesByField {
		if !seen[field] {
			fields = append(fields, field)
		}
	}
	sort.Strings(fields)
	for _, field := range fields {
		location := to
		location.Field = field
		if values := uniqueValues(valuesByField[field], true); len(values) > 0 {
			state.Write(location, values, true)
		}
		if references := uniqueObjectReferences(referencesByField[field]); len(references) > 0 {
			for _, reference := range references {
				reference.Candidate = true
				state.BindReference(location, Location{ObjectID: reference.ObjectID, OwnerID: to.OwnerID, AliasGroup: reference.AliasGroup, Candidate: true}, true)
			}
		}
	}
	return len(fields) > 0
}

// SummarizeCandidate replaces a content location's representations after its graph summary preserves every prior definition.
func (state *State) SummarizeCandidate(location Location, summary string) bool {
	if summary == "" || state.truncated || len(location.Alternatives) > 0 || location.AliasGroup != "" || len(state.PossibleObjects(location.OwnerID, location.ObjectID)) > 1 || location.Field != basetypes.ContentStorageField || location.Key.Identity() != "" {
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
	if len(location.Alternatives) > 0 {
		var values []Value
		for _, target := range state.alternativeLocations(location) {
			values = append(values, state.Read(target)...)
		}
		values = uniqueValues(values, location.Candidate || len(location.Alternatives) > 1)
		if len(values) > state.limits.MaxValues {
			state.truncated = true
			values = values[:state.limits.MaxValues]
		}
		return values
	}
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
		candidate = candidate || location.Candidate || aliased || len(objects) > 1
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
	state.CopyObjectWithWeakUpdate(from, to, owner, false)
}

// CopyObjectWithWeakUpdate snapshots fields and retains the target only when assignment may not execute.
func (state *State) CopyObjectWithWeakUpdate(from, to, owner string, weak bool) {
	if from == to {
		return
	}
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
		definition.reference = cloneObjectReference(definition.reference)
		copies = append(copies, definition)
	}
	if weak {
		state.markObjectCandidate(to, owner)
	} else {
		state.clearObject(to, owner)
	}
	sort.Slice(copies, func(i, j int) bool {
		return locationIdentity(copies[i].location) < locationIdentity(copies[j].location)
	})
	for _, definition := range copies {
		writeWeak := weak || len(objects) > 1
		state.Write(definition.location, definition.values, writeWeak)
		if definition.reference != nil {
			for _, target := range definition.reference.targets {
				target.Candidate = target.Candidate || definition.reference.candidate
				state.BindReference(definition.location, Location{ObjectID: target.ObjectID, OwnerID: owner, AliasGroup: target.AliasGroup, Candidate: target.Candidate}, writeWeak || target.Candidate)
			}
		}
	}
}

// clearObject drops every stored field fact when a definite copy replaces its target value.
func (state *State) clearObject(object, owner string) {
	for _, key := range append([]string(nil), state.objectKeys[object]...) {
		current, exists := state.definitions[key]
		if exists && current.location.OwnerID == owner {
			state.removeDefinition(key, object)
		}
	}
}

// markObjectCandidate downgrades every prior target fact for a conditional copy.
func (state *State) markObjectCandidate(object, owner string) {
	for _, key := range state.objectKeys[object] {
		current := state.definitions[key]
		if current.location.OwnerID != owner {
			continue
		}
		for i := range current.values {
			current.values[i].Candidate = true
		}
		if current.reference != nil {
			current.reference.candidate = true
		}
		state.definitions[key] = current
	}
}

// updateDescendants removes invalid child facts after strong writes and downgrades them after weak writes.
func (state *State) updateDescendants(location Location, weak bool) {
	for key, current := range state.definitions {
		if key == locationIdentity(location) || !locationContains(location, current.location) {
			continue
		}
		if !weak {
			state.removeDefinition(key, current.location.ObjectID)
			continue
		}
		for i := range current.values {
			current.values[i].Candidate = true
		}
		if current.reference != nil {
			current.reference.candidate = true
		}
		state.definitions[key] = current
	}
}

// removeDefinition also releases its per-object location slot.
func (state *State) removeDefinition(key, object string) {
	delete(state.definitions, key)
	keys := state.objectKeys[object]
	for i, existing := range keys {
		if existing == key {
			keys = append(keys[:i], keys[i+1:]...)
			break
		}
	}
	if len(keys) == 0 {
		delete(state.objectKeys, object)
	} else {
		state.objectKeys[object] = keys
	}
}

// locationContains reports whether a location write replaces a descendant field or element.
func locationContains(parent, child Location) bool {
	if parent.OwnerID != child.OwnerID || parent.ObjectID != child.ObjectID {
		return false
	}
	parentKey, childKey := parent.Key.Identity(), child.Key.Identity()
	if parent.Field == child.Field {
		return parentKey == "" && childKey != ""
	}
	if parentKey != "" {
		return false
	}
	if parent.Field == "" {
		return child.Field != "" || childKey != ""
	}
	return strings.HasPrefix(child.Field, parent.Field+".")
}

// cloneObjectReference detaches a reference alternative set.
func cloneObjectReference(reference *objectReference) *objectReference {
	if reference == nil {
		return nil
	}
	return &objectReference{targets: append([]ObjectReference(nil), reference.targets...), candidate: reference.candidate}
}

// uniqueObjectReferences keeps reference alternatives deterministic and distinct.
func uniqueObjectReferences(targets []ObjectReference) []ObjectReference {
	byIdentity := make(map[string]ObjectReference, len(targets))
	for _, target := range targets {
		key := fmt.Sprintf("%q|%q", target.ObjectID, target.AliasGroup)
		if previous, exists := byIdentity[key]; exists {
			target.Candidate = target.Candidate || previous.Candidate
		}
		byIdentity[key] = target
	}
	result := make([]ObjectReference, 0, len(byIdentity))
	for _, target := range byIdentity {
		result = append(result, target)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].ObjectID != result[j].ObjectID {
			return result[i].ObjectID < result[j].ObjectID
		}
		return result[i].AliasGroup < result[j].AliasGroup
	})
	return result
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
