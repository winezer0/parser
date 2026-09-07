package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPyHandlerCapabilitiesDeclareEmittedEvidence(t *testing.T) {
	capabilities := NewPyHandler().Capabilities()
	tests := []struct {
		name       string
		capability basetypes.Capability
	}{
		{name: "dynamic dispatch", capability: basetypes.CapabilityDynamicDispatch},
		{name: "receiver evidence", capability: basetypes.CapabilityReceiverEvidence},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !capabilities.Has(tt.capability) {
				t.Fatalf("Python handler does not declare %q", tt.capability)
			}
		})
	}
}
