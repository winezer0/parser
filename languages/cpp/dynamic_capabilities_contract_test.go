package cpp

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppDeclaredCapabilities guards the handler's public evidence contract.
func TestCppDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityTypeRelations,
		basetypes.CapabilityBaseValueFlow,
	}
	got := NewCppHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}
