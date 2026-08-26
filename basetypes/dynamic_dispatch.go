package basetypes

// DynamicCallMechanism identifies the syntax or runtime mechanism behind a
// dynamically selected call target.
type DynamicCallMechanism string

const (
	DynamicMechanismReflection      DynamicCallMechanism = "reflection"
	DynamicMechanismTypeLookup      DynamicCallMechanism = "type_lookup"
	DynamicMechanismDynamicProperty DynamicCallMechanism = "dynamic_property"
	DynamicMechanismSymbolLookup    DynamicCallMechanism = "symbol_lookup"
	DynamicMechanismFunctionPointer DynamicCallMechanism = "function_pointer"
)

// DynamicKeyKind describes how precisely a dynamic method or symbol name was
// extracted by the parser.
type DynamicKeyKind string

const (
	DynamicKeyLiteral  DynamicKeyKind = "literal"
	DynamicKeyConstant DynamicKeyKind = "constant"
	DynamicKeyUnknown  DynamicKeyKind = "unknown"
)

// TypeEvidenceLevel describes the strength of a type fact.
type TypeEvidenceLevel string

const (
	TypeEvidenceDeclared    TypeEvidenceLevel = "declared"
	TypeEvidenceAnnotated   TypeEvidenceLevel = "annotated"
	TypeEvidenceSemantic    TypeEvidenceLevel = "semantic"
	TypeEvidenceInferred    TypeEvidenceLevel = "inferred"
	TypeEvidenceTextual     TypeEvidenceLevel = "textual"
	TypeEvidenceUnavailable TypeEvidenceLevel = "unavailable"
)

// TypeEvidence is the language-neutral representation of receiver or return
// type evidence. It is an explanation and filtering input, not a confidence score.
type TypeEvidence struct {
	Name     string            `json:"name,omitempty"`
	Level    TypeEvidenceLevel `json:"level"`
	Source   string            `json:"source,omitempty"`
	ScopeID  string            `json:"scope_id,omitempty"`
	Language string            `json:"language,omitempty"`
}

// ResolutionCandidate is a runtime resolver result. Rank is an ordering
// value only and must not be persisted as graph confidence.
type ResolutionCandidate struct {
	Target   string         `json:"target"`
	Evidence []TypeEvidence `json:"evidence,omitempty"`
	Origin   string         `json:"origin,omitempty"`
	Rank     int            `json:"rank"`
	Reason   string         `json:"reason,omitempty"`
}

// DynamicCallFact is the parser-to-resolver contract for one dynamic call.
type DynamicCallFact struct {
	Mechanism    DynamicCallMechanism `json:"mechanism"`
	Expression   string               `json:"expression,omitempty"`
	Key          string               `json:"key,omitempty"`
	KeyKind      DynamicKeyKind       `json:"key_kind"`
	Receiver     string               `json:"receiver,omitempty"`
	ReceiverType TypeEvidence         `json:"receiver_type,omitempty"`
	FilePath     string               `json:"file_path,omitempty"`
	Line         int                  `json:"line,omitempty"`
	Column       int                  `json:"column,omitempty"`
}

// IsDynamic reports whether a fact describes a supported dynamic call form.
func (f DynamicCallFact) IsDynamic() bool {
	return f.Mechanism != ""
}

// IsDynamicCallEdge reports whether an edge is a dynamic call fact owned by the resolver.
func IsDynamicCallEdge(edge *Edge) bool {
	if edge == nil || edge.Kind != EdgeCalls {
		return false
	}
	if DynamicCallFactFromEdge(edge).IsDynamic() {
		return true
	}
	if edge.Meta == nil {
		return false
	}
	_, ok := edge.Meta[MetaDynShape].(string)
	return ok
}

// Capability identifies an optional language extraction or semantic feature.
type Capability string

const (
	CapabilityReceiverEvidence Capability = "receiver_evidence"
	CapabilityReturnType       Capability = "return_type_evidence"
	CapabilityTypeInference    Capability = "type_inference"
	CapabilityTypeRelations    Capability = "type_relations"
	CapabilityDynamicDispatch  Capability = "dynamic_dispatch"
	CapabilityStdlibResolution Capability = "stdlib_resolution"
)

// LanguageCapabilities is an immutable-by-convention capability set.
type LanguageCapabilities []Capability

// Has reports whether the capability set contains capability.
func (c LanguageCapabilities) Has(capability Capability) bool {
	for _, value := range c {
		if value == capability {
			return true
		}
	}
	return false
}

// Copy returns a detached capability slice.
func (c LanguageCapabilities) Copy() LanguageCapabilities {
	return append(LanguageCapabilities(nil), c...)
}
