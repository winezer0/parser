package system

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"github.com/winezer0/parser/langmeta/externalapi"
	"github.com/winezer0/parser/langmeta/stdlib"
)

// CallableAvailable applies declared constraints without inferring missing target facts.
// Unknown identities remain the responsibility of ordinary symbol resolution.
func CallableAvailable(identity SymbolIdentity) bool {
	availability := basetypes.CallableAvailability{}
	if identity.Layer == basetypes.SystemLayerBuiltin {
		name := identity.Name
		if identity.Receiver != "" {
			name = identity.Receiver + "." + name
		}
		if value, ok := builtin.LookupCallable(identity.Language, name, identity.Kind); ok {
			availability = value.Availability
		}
	} else if identity.Receiver != "" {
		if value, ok := stdlib.LookupReceiverMethod(identity.Language, identity.Package, identity.Receiver, identity.Name); ok {
			availability = value.Availability
		} else if value, ok := externalapi.LookupReceiverMethod(identity.Language, identity.Package, identity.Receiver, identity.Name); ok {
			availability = value.Availability
		}
	} else {
		if value, ok := stdlib.LookupFunction(identity.Language, identity.Package, identity.Name); ok {
			availability = value.Availability
		} else if value, ok := externalapi.LookupFunction(identity.Language, identity.Package, identity.Name); ok {
			availability = value.Availability
		}
	}
	return availability.Allows(identity.Environment)
}

// edgeMeta supports call-shape checks that intentionally lack a graph edge.
func edgeMeta(edge *basetypes.Edge) map[string]any {
	if edge == nil {
		return nil
	}
	return edge.Meta
}
