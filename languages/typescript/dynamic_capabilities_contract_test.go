package typescript

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTypeScriptDeclaredCapabilities guards the handler's public evidence contract.
func TestTypeScriptDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityBaseValueFlow,
	}
	got := NewTSHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}
