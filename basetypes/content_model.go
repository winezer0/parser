package basetypes

const (
	ContentPortArgument             = "argument"
	ContentPortReceiver             = "receiver"
	ContentPortReturn               = "return"
	ContentPortExternal             = "external"
	ContentPortCallback             = "callback"
	ContentStorageField             = "$content"
	MetaContentModel                = "content_model"
	MetaContentModelVersion         = "content_model_version"
	MetaIndependentReturn           = "independent_return"
	MetaOutputArgument              = "output_argument"
	MetaOutputReceiver              = "output_receiver"
	MetaContentExtent               = "content_extent"
	MetaContentLengthReturn         = "content_length_return"
	ContentExtentWrittenPrefix      = "written_prefix"
	ContentExtentPartial            = "partial"
	ValueAssumptionPartialContent   = "partial_content_write"
	MetaOpaqueCallbackInvocation    = "opaque_callback_invocation"
	ValueAssumptionOpaqueOutput     = "opaque_call_output"
	ValueAssumptionOpaqueCallback   = "opaque_callback_execution"
	ContentStateFresh               = "fresh"
	ContentStateReceiver            = "receiver"
	MetaValueZeroInitialized        = "value_zero_initialized"
	MetaCallResultAwaited           = "call_result_awaited"
	MetaCallResultSucceeded         = "call_result_succeeded"
	MetaCallContentMode             = "call_content_mode"
	CallContentModeReturn           = "return"
	CallContentModeOutput           = "output"
	CallContentModeUnknown          = "unknown"
	ContentProjectionAwaited        = "awaited"
	ContentProjectionSuccess        = "success"
	ContentProjectionAwaitedSuccess = "awaited_success"
	MetaInlineCallResult            = "inline_call_result"
	MaxContentOriginDepth           = 6
)

// ContentResultProjectionSatisfied checks explicit await and success evidence without assuming missing projections.
func ContentResultProjectionSatisfied(projection string, awaited, succeeded bool) bool {
	switch projection {
	case "":
		return true
	case ContentProjectionAwaited:
		return awaited
	case ContentProjectionSuccess:
		return succeeded
	case ContentProjectionAwaitedSuccess:
		return awaited && succeeded
	default:
		return false
	}
}

// ContentPort identifies a bounded actual call value; argument positions are one-based and return slots are zero-based.
type ContentPort struct {
	Kind         string `yaml:"kind" json:"kind"`
	Position     int    `yaml:"position,omitempty" json:"position,omitempty"`
	AllArguments bool   `yaml:"all_arguments,omitempty" json:"all_arguments,omitempty"`
	Field        string `yaml:"field,omitempty" json:"field,omitempty"`
	Parameter    int    `yaml:"parameter,omitempty" json:"parameter,omitempty"`
}

// ContentEffect describes one content dependency without classifying it as a taint source.
type ContentEffect struct {
	From         ContentPort `yaml:"from" json:"from"`
	To           ContentPort `yaml:"to" json:"to"`
	Extent       string      `yaml:"extent,omitempty" json:"extent,omitempty"`
	LengthReturn *int        `yaml:"length_return,omitempty" json:"length_return,omitempty"`
}

// ContentModel declares only the operations and return slots whose semantics are covered.
type ContentModel struct {
	ResultProjection        string          `yaml:"result_projection,omitempty" json:"result_projection,omitempty"`
	RequiredOrigins         []ContentOrigin `yaml:"requires_origins,omitempty" json:"requires_origins,omitempty"`
	AcceptsZeroReceiver     bool            `yaml:"accepts_zero_receiver,omitempty" json:"accepts_zero_receiver,omitempty"`
	RequiresDefaultReceiver bool            `yaml:"requires_default_receiver,omitempty" json:"requires_default_receiver,omitempty"`
	DefaultReturnState      string          `yaml:"default_return_state,omitempty" json:"default_return_state,omitempty"`
	PreservesReceiverState  bool            `yaml:"preserves_receiver_state,omitempty" json:"preserves_receiver_state,omitempty"`
	ID                      string          `yaml:"id" json:"id"`
	Version                 int             `yaml:"version" json:"version"`
	CompleteReturns         []int           `yaml:"complete_returns,omitempty" json:"complete_returns,omitempty"`
	Effects                 []ContentEffect `yaml:"effects" json:"effects"`
}

// ContentOrigin requires one actual slot-zero factory result before interpreting content effects.
type ContentOrigin struct {
	ResultProjection        string          `yaml:"result_projection,omitempty" json:"result_projection,omitempty"`
	ResultField             string          `yaml:"result_field,omitempty" json:"result_field,omitempty"`
	AnyOf                   []ContentOrigin `yaml:"any_of,omitempty" json:"any_of,omitempty"`
	Port                    ContentPort     `yaml:"port" json:"port"`
	Package                 string          `yaml:"package" json:"package"`
	Receiver                string          `yaml:"receiver,omitempty" json:"receiver,omitempty"`
	Name                    string          `yaml:"name" json:"name"`
	Names                   []string        `yaml:"names,omitempty" json:"names,omitempty"`
	Arity                   *int            `yaml:"arity" json:"arity"`
	RequiresDefaultReceiver bool            `yaml:"requires_default_receiver,omitempty" json:"requires_default_receiver,omitempty"`
	Inputs                  []ContentOrigin `yaml:"inputs,omitempty" json:"inputs,omitempty"`
}

// HasIndependentContentReturn accepts only a versioned modeled actual result binding.
func HasIndependentContentReturn(edge *Edge) bool {
	if edge == nil || edge.Kind != EdgeReturnsTo || edge.Meta[MetaIndependentReturn] != true || edge.Meta[MetaReturnsToCall] != true {
		return false
	}
	id, _ := edge.Meta[MetaContentModel].(string)
	version := DataflowFactFromEdge(&Edge{Meta: map[string]any{MetaArgIndex: edge.Meta[MetaContentModelVersion]}}).ArgIndex
	fact := DataflowFactFromEdge(edge)
	return id != "" && version > 0 && fact.CallSiteID != "" && fact.OccurrenceID != "" && fact.HasReturnIndex
}
