package metaconfig

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

const invalidContentModel = "%s has an invalid content model: %s"
const contentModelIdentityRequired = "identity, version and effects or a valid state-only contract are required"
const contentModelInvalidPort = "invalid or undeclared content port"
const contentModelDuplicateSlot = "duplicate or undeclared complete return slot"
const contentModelInvalidState = "invalid receiver state contract"

// ValidateSymbolContract validates shared availability and finite behavior contracts.
func ValidateSymbolContract(symbol SymbolSpec, arity *basetypes.ArityRange, context string) error {
	if symbol.Overloads != nil {
		return fmt.Errorf(invalidOverloads, context, "overloads require a signature-aware catalog consumer")
	}
	if err := symbol.Availability.Validate(); err != nil {
		return fmt.Errorf("%s: %w", context, err)
	}
	return validateContentModel(symbol, arity, context)
}

// validateContentModel checks finite ports against the declared callable signature.
func validateContentModel(symbol SymbolSpec, arity *basetypes.ArityRange, context string) error {
	model := symbol.ContentModel
	if model == nil {
		return nil
	}
	preservingOnly := model.PreservesReceiverState && model.DefaultReturnState == "" && !model.RequiresDefaultReceiver && len(model.RequiredOrigins) == 0 && model.ResultProjection == ""
	stateOnly := (model.DefaultReturnState == basetypes.ContentStateFresh || preservingOnly) && len(model.CompleteReturns) == 0
	if strings.TrimSpace(model.ID) == "" || model.Version <= 0 || len(model.Effects) == 0 && !stateOnly {
		return fmt.Errorf(invalidContentModel, context, contentModelIdentityRequired)
	}
	if !contentStateValid(symbol, model) {
		return fmt.Errorf(invalidContentModel, context, contentModelInvalidState)
	}
	if !contentProjectionValid(model.ResultProjection) {
		return fmt.Errorf(invalidContentModel, context, contentModelInvalidPort)
	}
	if !contentOriginsValid(symbol, arity, model.RequiredOrigins) {
		return fmt.Errorf(invalidContentModel, context, contentModelInvalidOrigin)
	}
	seen := map[int]bool{}
	for _, slot := range model.CompleteReturns {
		if seen[slot] || !contentReturnDeclared(symbol, slot) {
			return fmt.Errorf(invalidContentModel, context, contentModelDuplicateSlot)
		}
		seen[slot] = true
	}
	for _, effect := range model.Effects {
		if !contentPortValid(symbol, arity, effect.From, false) || !contentPortValid(symbol, arity, effect.To, true) || !contentExtentValid(symbol, effect) {
			return fmt.Errorf(invalidContentModel, context, contentModelInvalidPort)
		}
	}
	return nil
}

// contentProjectionValid admits only explicitly supported actual result projections.
func contentProjectionValid(projection string) bool {
	return projection == "" || projection == basetypes.ContentProjectionAwaited || projection == basetypes.ContentProjectionSuccess || projection == basetypes.ContentProjectionAwaitedSuccess
}

// contentStateValid restricts default-state evidence to explicit callable and result contracts.
func contentStateValid(symbol SymbolSpec, model *basetypes.ContentModel) bool {
	if model.DefaultReturnState != "" && model.ResultProjection != "" {
		return false
	}
	method := CallableKind(symbol.Kind) == CallableMethod
	if model.AcceptsZeroReceiver && (!method || !model.RequiresDefaultReceiver) {
		return false
	}
	if (model.RequiresDefaultReceiver || model.PreservesReceiverState) && !method {
		return false
	}
	switch model.DefaultReturnState {
	case "":
		return true
	case basetypes.ContentStateFresh:
		return !model.RequiresDefaultReceiver && !model.PreservesReceiverState && len(model.RequiredOrigins) == 0 && contentReturnDeclared(symbol, 0)
	case basetypes.ContentStateReceiver:
		return method && model.RequiresDefaultReceiver && len(model.RequiredOrigins) == 0 && contentReturnDeclared(symbol, 0)
	}
	return false
}

// contentExtentValid allows finite output extents only with a declared actual length result.
func contentExtentValid(symbol SymbolSpec, effect basetypes.ContentEffect) bool {
	if effect.Extent == "" {
		return effect.LengthReturn == nil
	}
	output := effect.To.Kind == basetypes.ContentPortArgument || effect.To.Kind == basetypes.ContentPortReceiver
	if !output || effect.To.Field != basetypes.ContentStorageField {
		return false
	}
	if effect.Extent == basetypes.ContentExtentPartial {
		return effect.LengthReturn == nil
	}
	return effect.Extent == basetypes.ContentExtentWrittenPrefix && effect.LengthReturn != nil && contentReturnDeclared(symbol, *effect.LengthReturn)
}

// contentReturnDeclared rejects unknown result slots instead of assuming an arbitrary tuple shape.
func contentReturnDeclared(symbol SymbolSpec, slot int) bool {
	return slot >= 0 && slot < len(symbol.ReturnTypes)
}

// contentPortValid distinguishes independent external content, fields, outputs and callback parameters.
func contentPortValid(symbol SymbolSpec, arity *basetypes.ArityRange, port basetypes.ContentPort, target bool) bool {
	if port.Position < 0 || port.Parameter < 0 {
		return false
	}
	if port.AllArguments && (target || port.Kind != basetypes.ContentPortArgument || port.Position != 0 || port.Parameter != 0 || port.Field != "") {
		return false
	}
	switch port.Kind {
	case basetypes.ContentPortExternal:
		return !target && port.Position == 0 && port.Parameter == 0 && port.Field == ""
	case basetypes.ContentPortReturn:
		return contentReturnDeclared(symbol, port.Position) && port.Parameter == 0
	case basetypes.ContentPortReceiver:
		return CallableKind(symbol.Kind) == CallableMethod && port.Position == 0 && port.Parameter == 0
	case basetypes.ContentPortArgument:
		if port.AllArguments {
			return arity != nil && (arity.Max == nil || *arity.Max > 0)
		}
		if port.Position <= 0 || arity == nil || arity.Max == nil || port.Position > *arity.Max {
			return false
		}
		return port.Parameter == 0
	case basetypes.ContentPortCallback:
		return !port.AllArguments && target && port.Position > 0 && arity != nil && arity.Max != nil && port.Position <= *arity.Max && port.Parameter > 0
	}
	return false
}
