package golang

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the Go handler can emit.
func (h *GoHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityStdlibResolution,
		basetypes.CapabilityBaseValueFlow, basetypes.CapabilityCallSiteIdentity, basetypes.CapabilityFullValueFlow,
	}
}
