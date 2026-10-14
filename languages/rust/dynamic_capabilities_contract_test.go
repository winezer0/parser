package rust

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustDeclaredCapabilities guards the handler's public evidence contract.
func TestRustDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeRelations,
	}
	got := NewRustHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}
