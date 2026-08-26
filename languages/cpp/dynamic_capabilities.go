package cpp

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the C++ handler can emit.
func (h *CppHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityTypeRelations,
	}
}
