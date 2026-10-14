package golang

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoDeclaredCapabilities guards the handler's public evidence contract.
func TestGoDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityStdlibResolution,
		basetypes.CapabilityBaseValueFlow,
		basetypes.CapabilityCallSiteIdentity,
		basetypes.CapabilityFullValueFlow,
	}
	got := NewGoHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}
