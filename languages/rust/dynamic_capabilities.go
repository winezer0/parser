package rust

import "github.com/winezer0/parser/basetypes"

// Capabilities declares semantic evidence that the Rust handler can emit.
func (h *RustHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeRelations,
	}
}
