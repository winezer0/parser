package kotlin

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the Kotlin handler can emit.
func (h *KtHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeRelations,
	}
}
