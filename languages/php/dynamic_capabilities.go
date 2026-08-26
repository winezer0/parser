package php

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the PHP handler can emit.
func (h *PhpHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityTypeRelations,
	}
}
