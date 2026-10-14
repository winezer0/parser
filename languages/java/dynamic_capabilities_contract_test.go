package java

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaDeclaredCapabilities guards the handler's public evidence contract.
func TestJavaDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeRelations,
		basetypes.CapabilityStdlibResolution,
		basetypes.CapabilityBaseValueFlow,
		basetypes.CapabilityCallSiteIdentity,
		basetypes.CapabilityFullValueFlow,
	}
	got := NewJavaHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}
