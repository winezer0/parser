package javascript

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the JavaScript handler can emit.
func (h *JSHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch}
}
