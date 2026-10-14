package kotlin

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinDeclaredCapabilities guards the handler's public evidence contract.
func TestKotlinDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeRelations,
	}
	got := NewKtHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}
