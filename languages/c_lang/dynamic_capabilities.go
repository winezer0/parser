package c_lang

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the C handler can emit.
func (h *CHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityTypeInference,
	}
}
