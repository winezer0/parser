package basetypes

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

// frozenNormalizedEdgeKey preserves the complete normalization pipeline used before H22.
func frozenNormalizedEdgeKey(edge *Edge) EdgeKey {
	copy := *edge
	if edge.Meta != nil {
		copy.Meta = make(map[string]any, len(edge.Meta))
		for key, value := range edge.Meta {
			copy.Meta[key] = value
		}
	}
	copy.NormalizeEdge()
	copy.Vias = NormalizeVias(copy.Vias)
	NormalizeEdgeLocation(&copy)
	return EdgeKeyOf(&copy)
}

// assertNormalizedEdgeKey checks the complete key and keeps the caller's input unchanged.
func assertNormalizedEdgeKey(t testing.TB, edge *Edge, supported bool) {
	t.Helper()
	before := cloneNormalizeInput(edge)
	got, ok := NormalizedEdgeKeyOf(edge)
	if ok != supported {
		t.Fatalf("supported = %v, want %v", ok, supported)
	}
	if !reflect.DeepEqual(edge, before) {
		t.Fatal("normalized-key lookup changed its input")
	}
	if !ok {
		if got != (EdgeKey{}) {
			t.Fatal("unsupported input returned a nonzero key")
		}
		return
	}
	if want := frozenNormalizedEdgeKey(edge); got != want {
		t.Fatalf("key = %#v, want %#v", got, want)
	}
}

// assertNormalizedTargetBytes verifies the target-byte invariant independently of key projection.
func assertNormalizedTargetBytes(t testing.TB, target string) {
	t.Helper()
	decoded, err := decodeCanonicalToNodeID(target)
	if err == nil && decoded.ID != target {
		t.Fatalf("decoded target = %q, want original bytes %q", decoded.ID, target)
	}
	edge := fullNormalizeEdge(target, OriginASTInferredFallback, nil)
	key, ok := NormalizedEdgeKeyOf(edge)
	if !ok || key.To != target {
		t.Fatalf("key target = %q, supported = %v, want original bytes %q", key.To, ok, target)
	}
	edge.NormalizeEdge()
	if edge.To != target {
		t.Fatalf("normalized target = %q, want original bytes %q", edge.To, target)
	}
}

// TestNormalizedEdgeKeyTargetBytes covers successful, empty-kind, and rejected target decoding.
func TestNormalizedEdgeKeyTargetBytes(t *testing.T) {
	var accepted, rejected, emptyKind bool
	for _, endpoint := range normalizeEndpointCases() {
		t.Run(endpoint.name, func(t *testing.T) {
			assertNormalizedTargetBytes(t, endpoint.id)
		})
		decoded, err := decodeCanonicalToNodeID(endpoint.id)
		accepted = accepted || err == nil
		rejected = rejected || err != nil
		emptyKind = emptyKind || (err == nil && decoded.NodeKind == "")
	}
	if !accepted || !rejected || !emptyKind {
		t.Fatal("target fixtures must include accepted, rejected, and valid empty-kind IDs")
	}
}

// TestNormalizedEdgeKeyMatchesFrozenHelper covers endpoints, source locations, and relation slots.
func TestNormalizedEdgeKeyMatchesFrozenHelper(t *testing.T) {
	assertNormalizedEdgeKey(t, nil, false)
	locations := []struct {
		name, path string
		line, col  int
	}{
		{"physical", " ./pkg\\main.go ", 8, 3},
		{"negative line", "pkg/main.go", -8, -3},
		{"unknown path", "", 8, -3},
		{"dot path", " . ", 8, -3},
		{"synthetic", " ./UNRS::[file]::[unknown] ", 8, -3},
		{"embedded synthetic", "repo::UNRS::[file]", -8, 3},
	}
	kinds := []EdgeKind{EdgeCalls, EdgeArgOf, EdgeReturns, EdgeTypeCandidate, EdgeReturnsTo}
	for _, endpoint := range normalizeEndpointCases() {
		t.Run(endpoint.name, func(t *testing.T) {
			for _, location := range locations {
				t.Run(location.name, func(t *testing.T) {
					for _, kind := range kinds {
						edge := fullNormalizeEdge(endpoint.id, OriginASTInferredFallback, map[string]any{
							MetaArgIndex: 2, MetaArgumentName: "keyword", MetaReturnPosition: float64(2.8),
							MetaTypeCandidateRole: string(TypeCandidateReturn), MetaResolverReason: nil,
							"nested": map[string]any{"values": []any{"unchanged", 7}},
						})
						edge.Kind = kind
						edge.SourceFile, edge.Line, edge.SourceCol = location.path, location.line, location.col
						assertNormalizedEdgeKey(t, edge, true)
					}
				})
			}
		})
	}
}

// TestNormalizedEdgeKeyArgumentScalars retains the old formatter's scalar representations.
func TestNormalizedEdgeKeyArgumentScalars(t *testing.T) {
	values := []struct {
		name  string
		value any
	}{
		{"nil", nil}, {"empty string", ""}, {"string", "value:name:1"},
		{"bool", true}, {"int", int(-2)}, {"int8", int8(-2)}, {"int16", int16(-2)},
		{"int32", int32(-2)}, {"int64", int64(-2)}, {"uint", uint(2)},
		{"uint8", uint8(2)}, {"uint16", uint16(2)}, {"uint32", uint32(2)},
		{"uint64", uint64(2)}, {"uintptr", uintptr(2)},
		{"float32", float32(1.25)}, {"float64", float64(-1.25)},
		{"json integer", json.Number("2")}, {"json decimal", json.Number("1.0")},
		{"json lexical zero", json.Number("01")}, {"json nonnumeric", json.Number("not-a-number")},
	}
	for _, key := range []string{MetaArgIndex, MetaArgumentName} {
		t.Run(key, func(t *testing.T) {
			for _, value := range values {
				t.Run(value.name, func(t *testing.T) {
					edge := fullNormalizeEdge("opaque-target", OriginSpeculative,
						map[string]any{MetaArgIndex: 1, MetaArgumentName: "argument"})
					edge.Kind = EdgeArgOf
					edge.Meta[key] = value.value
					assertNormalizedEdgeKey(t, edge, true)
				})
			}
		})
	}
	for _, meta := range []map[string]any{nil, {}, {MetaArgumentName: ""}, {MetaArgIndex: nil}, {MetaArgumentName: nil}} {
		edge := fullNormalizeEdge("opaque-target", OriginSpeculative, meta)
		edge.Kind = EdgeArgOf
		assertNormalizedEdgeKey(t, edge, true)
	}
}

type normalizedKeyNamedInt int
type normalizedKeyNamedString string
type normalizedKeyNamedBool bool
type normalizedKeyNamedNumber json.Number

type normalizedKeyStringer struct{ calls *int }

// String records any forbidden formatting of identity metadata.
func (value *normalizedKeyStringer) String() string {
	(*value.calls)++
	return "formatted"
}

type normalizedKeyFormatter struct{ calls *int }

// Format records any forbidden custom formatting of identity metadata.
func (value normalizedKeyFormatter) Format(fmt.State, rune) { (*value.calls)++ }

type normalizedKeyError struct{ calls *int }

// Error records any forbidden error formatting of identity metadata.
func (value normalizedKeyError) Error() string {
	(*value.calls)++
	return "formatted error"
}

// TestNormalizedEdgeKeyRejectsImpureArguments never formats unsupported identity values.
func TestNormalizedEdgeKeyRejectsImpureArguments(t *testing.T) {
	calls, number := 0, 2
	var nilPointer *int
	var nilStringer *normalizedKeyStringer
	var nilMap map[string]string
	var nilSlice []string
	var nilChannel chan int
	var nilFunction func()
	values := []struct {
		name  string
		value any
	}{
		{"named int", normalizedKeyNamedInt(2)}, {"named string", normalizedKeyNamedString("argument")},
		{"named bool", normalizedKeyNamedBool(true)}, {"named json number", normalizedKeyNamedNumber("2")},
		{"complex64", complex64(1 + 2i)}, {"complex128", complex128(1 + 2i)},
		{"array", [2]int{1, 2}}, {"slice", []any{1, "argument"}},
		{"map", map[string]any{"value": 2}}, {"struct", struct{ Value int }{2}},
		{"pointer", &number}, {"channel", make(chan int)},
		{"typed nil pointer", nilPointer}, {"typed nil stringer", nilStringer},
		{"typed nil map", nilMap}, {"typed nil slice", nilSlice},
		{"typed nil channel", nilChannel}, {"typed nil function", nilFunction},
		{"stringer", &normalizedKeyStringer{calls: &calls}},
		{"formatter", normalizedKeyFormatter{calls: &calls}},
		{"error", normalizedKeyError{calls: &calls}},
	}
	for _, key := range []string{MetaArgIndex, MetaArgumentName} {
		t.Run(key, func(t *testing.T) {
			for _, value := range values {
				t.Run(value.name, func(t *testing.T) {
					edge := fullNormalizeEdge("opaque-target", OriginASTInferredFallback,
						map[string]any{MetaArgIndex: 1, MetaArgumentName: "argument"})
					edge.Kind = EdgeArgOf
					edge.Meta[key] = value.value
					assertNormalizedEdgeKey(t, edge, false)
					if calls != 0 {
						t.Fatal("unsupported identity metadata was formatted")
					}
				})
			}
		})
	}
}

// TestNormalizedEdgeKeyIgnoresUnformattedMetadata keeps the safety check local to argument identity.
func TestNormalizedEdgeKeyIgnoresUnformattedMetadata(t *testing.T) {
	calls := 0
	value := &normalizedKeyStringer{calls: &calls}
	cases := []struct {
		name string
		kind EdgeKind
		meta map[string]any
	}{
		{"call metadata", EdgeCalls, map[string]any{MetaArgIndex: value, MetaArgumentName: value}},
		{"return metadata", EdgeReturns, map[string]any{MetaReturnPosition: value, MetaArgIndex: value}},
		{"candidate role", EdgeTypeCandidate, map[string]any{MetaTypeCandidateRole: value, MetaReturnPosition: value}},
		{"candidate return", EdgeTypeCandidate, map[string]any{MetaTypeCandidateRole: string(TypeCandidateReturn), MetaReturnPosition: value}},
		{"unrelated argument metadata", EdgeArgOf, map[string]any{MetaArgIndex: 1, "unrelated": value}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			edge := fullNormalizeEdge("opaque-target", OriginSpeculative, test.meta)
			edge.Kind = test.kind
			assertNormalizedEdgeKey(t, edge, true)
			if calls != 0 {
				t.Fatal("nonidentity metadata was formatted")
			}
		})
	}
}

// TestNormalizedEdgeKeyStructuredSlots preserves return positions and candidate roles exactly.
func TestNormalizedEdgeKeyStructuredSlots(t *testing.T) {
	positions := []any{nil, 0, -2, int64(3), float64(2.8), float64(-2.8), "3", json.Number("3"), true}
	roles := []any{nil, "", string(TypeCandidateValue), string(TypeCandidateReceiver), string(TypeCandidateReturn), "custom-role", 7}
	for _, position := range positions {
		edge := fullNormalizeEdge("opaque-target", "", map[string]any{MetaReturnPosition: position})
		edge.Kind = EdgeReturns
		assertNormalizedEdgeKey(t, edge, true)
		for _, role := range roles {
			edge.Kind = EdgeTypeCandidate
			edge.Meta[MetaTypeCandidateRole] = role
			assertNormalizedEdgeKey(t, edge, true)
		}
	}
}

// TestNormalizedEdgeKeyRetainsInputAliases leaves every caller-owned container attached.
func TestNormalizedEdgeKeyRetainsInputAliases(t *testing.T) {
	for _, meta := range []map[string]any{{}, {MetaArgIndex: 1}} {
		edge := fullNormalizeEdge("opaque-target", OriginSpeculative, meta)
		edge.Kind = EdgeArgOf
		vias, arity, maximum := edge.Vias, edge.ArgCount, edge.ArgCount.Max
		assertNormalizedEdgeKey(t, edge, true)
		meta[MetaDoc] = "visible through the original map"
		if edge.Meta[MetaDoc] != meta[MetaDoc] || &edge.Vias[0] != &vias[0] || edge.ArgCount != arity || edge.ArgCount.Max != maximum {
			t.Fatal("normalized-key lookup replaced caller-owned containers")
		}
	}
}

// FuzzNormalizedEdgeKeyOf compares the complete old helper without mutating arbitrary raw edges.
func FuzzNormalizedEdgeKeyOf(f *testing.F) {
	for index, endpoint := range normalizeEndpointCases() {
		f.Add(endpoint.id, " ./main.go ", "argument", uint8(index), 8, -3)
	}
	f.Fuzz(func(t *testing.T, target, source, name string, mode uint8, line, col int) {
		assertNormalizedTargetBytes(t, target)
		values := []any{nil, name, int64(line), uint64(mode), float64(line) / 2, json.Number(name), mode%2 == 0}
		kinds := []EdgeKind{EdgeCalls, EdgeArgOf, EdgeReturns, EdgeTypeCandidate, EdgeReturnsTo}
		edge := fullNormalizeEdge(target, OriginASTInferredFallback, map[string]any{
			MetaArgIndex: values[int(mode)%len(values)], MetaArgumentName: name,
			MetaReturnPosition: line, MetaTypeCandidateRole: string(TypeCandidateReturn),
		})
		edge.Kind = kinds[int(mode)%len(kinds)]
		edge.SourceFile, edge.Line, edge.SourceCol = source, line, col
		assertNormalizedEdgeKey(t, edge, true)
	})
}
