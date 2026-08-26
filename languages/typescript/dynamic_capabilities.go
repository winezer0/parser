package typescript

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the TypeScript handler can emit.
func (h *TSHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch, basetypes.CapabilityReceiverEvidence}
}
