package metaconfig

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
)

const invalidOverloads = "%s has invalid overloads: %s"

// ValidateSingleSignatureCatalog rejects overloads at consumers that cannot yet preserve alternatives.
func ValidateSingleSignatureCatalog(specs []CallableSpec, context string) error {
	for _, spec := range specs {
		if len(spec.Signatures) > 0 {
			return fmt.Errorf(invalidOverloads, context, "consumer supports single signatures only")
		}
	}
	return nil
}

// OverloadSpec declares a complete alternative under one shared callable identity.
type OverloadSpec struct {
	Availability basetypes.CallableAvailability `yaml:"availability,omitempty"`
	ContentModel *basetypes.ContentModel        `yaml:"content_model,omitempty"`
	ReturnTypes  []string                       `yaml:"return_types,omitempty"`
	Arity        *Arity                         `yaml:"arity"`
	ParamTypes   []string                       `yaml:"param_types,omitempty"`
}

// normalizeOverloads validates each alternative through the authoritative single-signature loader.
func normalizeOverloads(value SymbolSpec, context string) (CallableSpec, error) {
	if len(value.Overloads) == 0 {
		return CallableSpec{}, fmt.Errorf(invalidOverloads, context, "at least one signature is required")
	}
	identity := value
	identity.Package, identity.Receiver, identity.Name, identity.Kind = "", "", "", ""
	identity.Overloads = nil
	if !reflect.DeepEqual(identity, SymbolSpec{}) {
		return CallableSpec{}, fmt.Errorf(invalidOverloads, context, "group contains signature-specific fields")
	}
	seen := map[string]bool{}
	var result CallableSpec
	for _, alternative := range value.Overloads {
		if alternative.Arity == nil {
			return CallableSpec{}, fmt.Errorf(invalidOverloads, context, "explicit arity is required")
		}
		alternative.ParamTypes = append([]string(nil), alternative.ParamTypes...)
		for i, typ := range alternative.ParamTypes {
			alternative.ParamTypes[i] = strings.TrimSpace(typ)
			if alternative.ParamTypes[i] == "" {
				return CallableSpec{}, fmt.Errorf(invalidOverloads, context, "empty parameter type")
			}
		}
		symbol := SymbolSpec{Package: value.Package, Receiver: value.Receiver, Name: value.Name, Kind: value.Kind,
			Availability: alternative.Availability, ContentModel: alternative.ContentModel, ReturnTypes: alternative.ReturnTypes,
			Arity: alternative.Arity, ParamTypes: alternative.ParamTypes}
		entries, err := (SymbolCatalog{Symbols: []SymbolSpec{symbol}}).Callables(context)
		if err != nil {
			return CallableSpec{}, err
		}
		entry := entries[0]
		if len(alternative.ParamTypes) > 0 && entry.Arity.IsExact() && len(alternative.ParamTypes) != entry.Arity.Min {
			return CallableSpec{}, fmt.Errorf(invalidOverloads, context, "parameter count differs from arity")
		}
		key, err := json.Marshal(struct {
			Arity *basetypes.ArityRange
			Types []string
		}{entry.Arity, alternative.ParamTypes})
		if err != nil {
			return CallableSpec{}, err
		}
		if seen[string(key)] {
			return CallableSpec{}, fmt.Errorf(invalidOverloads, context, "duplicate input signature")
		}
		seen[string(key)] = true
		if len(result.Signatures) == 0 {
			result = entry
		}
		result.Signatures = append(result.Signatures, callshape.Signature{ArgCount: entry.Arity, ParamTypes: append([]string(nil), alternative.ParamTypes...), ReturnTypes: entry.ReturnTypes, Availability: entry.Availability, ContentModel: entry.ContentModel})
	}
	common := callshape.Common(result.Signatures)
	result.Arity, result.ParamTypes, result.ReturnTypes = common.ArgCount, common.ParamTypes, common.ReturnTypes
	result.Availability, result.ContentModel = common.Availability, common.ContentModel
	return result, nil
}
