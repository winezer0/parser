package csharp

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpDeclaredCapabilities guards the handler's public evidence contract.
func TestCSharpDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeRelations,
		basetypes.CapabilityStdlibResolution,
	}
	got := NewCSharpHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}
