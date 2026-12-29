package system

import (
	"encoding/json"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"github.com/winezer0/parser/langmeta/callshape"
	"github.com/winezer0/parser/langmeta/externalapi"
	"github.com/winezer0/parser/langmeta/stdlib"
)

// CallableAvailability returns deployment conditions without restricting audit identity.
// An absent catalog entry does not establish identity; normal resolution remains required.
func CallableAvailability(identity SymbolIdentity) basetypes.CallableAvailability {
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
	availability.Platforms = append([]string(nil), availability.Platforms...)
	return availability
}

// AnnotateNodeAvailability preserves API deployment conditions independently of project assumptions.
// JSON text keeps metadata identical through memory and SQLite restoration.
func AnnotateNodeAvailability(node *basetypes.Node) {
	if node == nil || node.FilePath != "" || node.SystemLayer == "" && node.ModuleClass != basetypes.ModuleStandardLibrary && node.ModuleClass != basetypes.ModuleDependency {
		return
	}
	availability := CallableAvailability(SymbolIdentity{Language: node.Language, Layer: node.SystemLayer,
		Package: node.PkgName, Receiver: node.TypeName, Name: node.Name, Kind: node.Kind})
	var signatures []callshape.Signature
	if node.SystemLayer == basetypes.SystemLayerStdlib || node.ModuleClass == basetypes.ModuleStandardLibrary {
		if node.TypeName != "" {
			method, _ := stdlib.LookupReceiverMethod(node.Language, node.PkgName, node.TypeName, node.Name)
			signatures = method.Signatures
		} else {
			function, _ := stdlib.LookupFunction(node.Language, node.PkgName, node.Name)
			signatures = function.Signatures
		}
	}
	if len(signatures) > 0 {
		// Audit metadata needs declarations and applicability; executable models remain catalog-owned.
		signatures = append([]callshape.Signature(nil), signatures...)
		for i := range signatures {
			signatures[i].ContentModel = nil
		}
		data, err := json.Marshal(signatures)
		if err != nil {
			return
		} // The contract contains only finite serializable fields.
		if node.Meta == nil {
			node.Meta = make(map[string]any)
		}
		node.Meta[basetypes.MetaCallableSignatures] = string(data)
	}
	if availability.Since == "" && availability.Before == "" && len(availability.Platforms) == 0 {
		return
	}
	data, err := json.Marshal(availability)
	if err != nil {
		return // The contract contains only strings and slices; serialization cannot fail.
	}
	if node.Meta == nil {
		node.Meta = make(map[string]any)
	}
	node.Meta[basetypes.MetaCallableAvailability] = string(data)
}
