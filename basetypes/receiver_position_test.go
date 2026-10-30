package basetypes

import "testing"

// TestReceiverParameterPosition keeps zero unknown and explicitly separates the receiver slot.
func TestReceiverParameterPosition(t *testing.T) {
	for _, test := range []struct {
		name, mode       string
		actual, expected int
		receiver         bool
	}{
		{"unknown", CallReceiverExplicit, 0, 0, false},
		{"bound", CallReceiverBound, 2, 2, false},
		{"explicit object", CallReceiverExplicit, 1, 0, true},
		{"explicit ordinary", CallReceiverExplicit, 2, 1, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			position, receiver := ParameterPositionForCall(test.actual, test.mode)
			if position != test.expected || receiver != test.receiver {
				t.Fatalf("got (%d,%v) want (%d,%v)", position, receiver, test.expected, test.receiver)
			}
		})
	}
}
