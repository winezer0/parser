// Package callshape owns conservative callable signature matching shared by catalogs and resolvers.
package callshape

import (
	"reflect"

	"github.com/winezer0/parser/basetypes"
)

// Call contains observed argument facts, independently of deployment assumptions.
type Call struct {
	Arity         *basetypes.ArityRange
	ArgumentTypes []string
}

// Signature describes one declared alternative without merging its behavior with another overload.
type Signature struct {
	ArgCount     *basetypes.ArityRange          `json:"arity,omitempty"`
	ParamTypes   []string                       `json:"param_types,omitempty"`
	ReturnTypes  []string                       `json:"return_types,omitempty"`
	Availability basetypes.CallableAvailability `json:"availability"`
	ContentModel *basetypes.ContentModel        `json:"content_model,omitempty"`
}

// FromEdge restores persisted argument facts and the actual call arity.
func FromEdge(edge *basetypes.Edge) Call {
	if edge == nil {
		return Call{}
	}
	call := Call{Arity: edge.ArgCount}
	if call.Arity == nil {
		call.Arity = basetypes.ToNodeFromID(edge.To).ArgCount
	}
	switch values := edge.Meta[basetypes.MetaArgTypes].(type) {
	case []string:
		call.ArgumentTypes = append([]string(nil), values...)
	case []any:
		call.ArgumentTypes = make([]string, len(values))
		for i, value := range values {
			call.ArgumentTypes[i], _ = value.(string)
		}
	}
	return call
}

// Select retains every compatible declaration and exposes only facts shared by all survivors.
func Select(language string, signatures []Signature, call Call) (Signature, bool) {
	var matches []Signature
	for _, signature := range signatures {
		if signature.ArgCount != nil && call.Arity != nil && !signature.ArgCount.Intersects(*call.Arity) {
			continue
		}
		fixed := signature.ArgCount == nil || signature.ArgCount.Max != nil
		if fixed && Evaluate(language, signature.ParamTypes, call.ArgumentTypes) == basetypes.EvidenceConflict {
			continue
		}
		matches = append(matches, signature)
	}
	return Common(matches), len(matches) > 0
}

// Common preserves shared facts; the arity envelope is descriptive and never proves call admission.
func Common(signatures []Signature) Signature {
	if len(signatures) == 0 {
		return Signature{}
	}
	result := signatures[0]
	for _, signature := range signatures[1:] {
		result.ArgCount = envelope(result.ArgCount, signature.ArgCount)
		if !reflect.DeepEqual(result.ParamTypes, signature.ParamTypes) {
			result.ParamTypes = nil
		}
		if !reflect.DeepEqual(result.ReturnTypes, signature.ReturnTypes) {
			result.ReturnTypes = nil
		}
		if !reflect.DeepEqual(result.Availability, signature.Availability) {
			result.Availability = basetypes.CallableAvailability{}
		}
		if !reflect.DeepEqual(result.ContentModel, signature.ContentModel) {
			result.ContentModel = nil
		}
	}
	result.ParamTypes = append([]string(nil), result.ParamTypes...)
	result.ReturnTypes = append([]string(nil), result.ReturnTypes...)
	result.Availability.Platforms = append([]string(nil), result.Availability.Platforms...)
	if result.ArgCount != nil {
		arity := *result.ArgCount
		if arity.Max != nil {
			maximum := *arity.Max
			arity.Max = &maximum
		}
		result.ArgCount = &arity
	}
	return result
}

// envelope describes possible arities without filling gaps for the signature selector.
func envelope(left, right *basetypes.ArityRange) *basetypes.ArityRange {
	if left == nil || right == nil {
		return nil
	}
	result := *left
	if right.Min < result.Min {
		result.Min = right.Min
	}
	if left.Max == nil || right.Max == nil {
		result.Max = nil
	} else {
		maximum := *left.Max
		if *right.Max > maximum {
			maximum = *right.Max
		}
		result.Max = &maximum
	}
	return &result
}
