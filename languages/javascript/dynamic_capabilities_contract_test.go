package javascript

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaScriptDeclaredCapabilities guards the handler's public evidence contract.
func TestJavaScriptDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityBaseValueFlow,
		basetypes.CapabilityCallSiteIdentity,
		basetypes.CapabilityFullValueFlow,
	}
	got := NewJSHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}
