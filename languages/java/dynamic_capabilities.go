package java

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the Java handler can emit.
func (h *JavaHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch, basetypes.CapabilityReceiverEvidence, basetypes.CapabilityTypeRelations, basetypes.CapabilityStdlibResolution}
}
