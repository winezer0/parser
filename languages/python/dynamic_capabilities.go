package python

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the Python handler can emit.
func (h *PyHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch}
}
