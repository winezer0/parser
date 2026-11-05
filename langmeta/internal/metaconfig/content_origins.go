package metaconfig

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

const contentModelInvalidOrigin = "invalid or unbounded actual-result origin condition"

// contentOriginsValid validates only finite actual argument or receiver provenance requirements.
func contentOriginsValid(symbol SymbolSpec, arity *basetypes.ArityRange, origins []basetypes.ContentOrigin) bool {
	maximum := -1
	if arity != nil && arity.Max != nil {
		maximum = *arity.Max
	}
	return contentOriginInputsValid(origins, CallableKind(symbol.Kind) == CallableMethod, maximum, 1)
}

// contentOriginInputsValid bounds recursive requirements and rejects undeclared or field-based ports.
func contentOriginInputsValid(origins []basetypes.ContentOrigin, receiver bool, maximum, depth int) bool {
	if len(origins) != 0 && depth > basetypes.MaxContentOriginDepth {
		return false
	}
	for _, origin := range origins {
		if len(origin.AnyOf) > 0 {
			if !contentOriginAlternativeValid(origin) || !contentOriginInputsValid(origin.AnyOf, receiver, maximum, depth+1) {
				return false
			}
			continue
		}
		if origin.Package == "" || origin.Package != strings.TrimSpace(origin.Package) || !contentOriginNamesValid(origin) || origin.Receiver != strings.TrimSpace(origin.Receiver) || origin.Arity == nil || *origin.Arity < 0 || origin.RequiresDefaultReceiver && origin.Receiver == "" {
			return false
		}
		port := origin.Port
		if !contentProjectionValid(origin.ResultProjection) {
			return false
		}
		if origin.ResultField != strings.TrimSpace(origin.ResultField) || strings.ContainsAny(origin.ResultField, ".*[]/?") || origin.ResultField == basetypes.ContentStorageField {
			return false
		}
		if port.Field != "" || port.Parameter != 0 {
			return false
		}
		valid := port.Kind == basetypes.ContentPortReceiver && receiver && port.Position == 0 || port.Kind == basetypes.ContentPortArgument && port.Position > 0 && port.Position <= maximum
		if !valid || !contentOriginInputsValid(origin.Inputs, origin.Receiver != "", *origin.Arity, depth+1) {
			return false
		}
	}
	return true
}

// contentOriginAlternativeValid rejects mixed predicates so alternatives cannot silently weaken conjunctions.
func contentOriginAlternativeValid(origin basetypes.ContentOrigin) bool {
	return origin.ResultProjection == "" && origin.ResultField == "" && origin.Port == (basetypes.ContentPort{}) && origin.Package == "" && origin.Receiver == "" && origin.Name == "" && len(origin.Names) == 0 && origin.Arity == nil && !origin.RequiresDefaultReceiver && len(origin.Inputs) == 0
}

// contentOriginNamesValid accepts one exact name or a finite explicit set without duplicates or patterns.
func contentOriginNamesValid(origin basetypes.ContentOrigin) bool {
	if origin.Name != "" {
		return origin.Name == strings.TrimSpace(origin.Name) && len(origin.Names) == 0
	}
	if len(origin.Names) == 0 {
		return false
	}
	seen := map[string]bool{}
	for _, name := range origin.Names {
		if name == "" || name != strings.TrimSpace(name) || seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}
