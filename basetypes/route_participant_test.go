package basetypes

import "testing"

// TestDecodeRouteParticipants rejects malformed evidence without losing duplicates.
func TestDecodeRouteParticipants(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		valid bool
	}{
		{"typed", []RouteParticipant{{Expression: "auth"}, {Expression: "auth"}}, true},
		{"persisted", []any{map[string]any{"expression": "serve", "position": float64(1)}}, true},
		{"missing expression", []any{map[string]any{}}, false},
		{"negative position", []RouteParticipant{{Expression: "auth", Position: -1}}, false},
		{"negative coordinate", []RouteParticipant{{Expression: "auth", Column: -1}}, false},
		{"wrong shape", "serve", false},
		{"empty", nil, false},
		{"encoding error", make(chan int), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, valid := DecodeRouteParticipants(tc.value)
			if valid != tc.valid {
				t.Fatalf("valid=%v participants=%#v", valid, got)
			}
			if tc.name == "typed" && len(got) != 2 {
				t.Fatalf("duplicate evidence lost: %#v", got)
			}
		})
	}
}

// TestDecodeRouteParticipantAlternatives keeps valid conflicting observations and rejects bad shapes.
func TestDecodeRouteParticipantAlternatives(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		count int
	}{
		{"typed", [][]RouteParticipant{{{Expression: "auth"}}, {{Expression: "serve"}}}, 2},
		{"mixed", []any{[]any{map[string]any{"expression": "auth"}}, "invalid", []any{map[string]any{}}}, 1},
		{"wrong shape", "invalid", 0},
		{"encoding error", make(chan int), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := DecodeRouteParticipantAlternatives(tc.value)
			if len(got) != tc.count {
				t.Fatalf("alternatives = %#v", got)
			}
		})
	}
}
