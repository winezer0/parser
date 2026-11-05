package basetypes

import "testing"

// TestContentResultProjectionSatisfied checks every projection against all explicit evidence combinations.
func TestContentResultProjectionSatisfied(t *testing.T) {
	for _, projection := range []string{"", ContentProjectionAwaited, ContentProjectionSuccess, ContentProjectionAwaitedSuccess, "unknown"} {
		for _, evidence := range []struct{ awaited, succeeded bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
			awaited, succeeded := evidence.awaited, evidence.succeeded
			want := projection == "" || projection == ContentProjectionAwaited && awaited || projection == ContentProjectionSuccess && succeeded || projection == ContentProjectionAwaitedSuccess && awaited && succeeded
			if got := ContentResultProjectionSatisfied(projection, awaited, succeeded); got != want {
				t.Errorf("projection %q awaited=%t succeeded=%t: got %t, want %t", projection, awaited, succeeded, got, want)
			}
		}
	}
}
