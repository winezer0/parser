package csharp

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the C# handler can emit.
func (h *CSharpHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch, basetypes.CapabilityReceiverEvidence, basetypes.CapabilityTypeRelations, basetypes.CapabilityStdlibResolution}
}
