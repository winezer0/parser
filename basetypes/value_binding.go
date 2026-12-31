package basetypes

import (
	"strconv"
	"strings"
)

const (
	DefaultMaxAsyncBindings          = 64
	MetaValueAccess                  = "value_access"
	MetaValueProof                   = "value_proof"
	MetaContainerKeyState            = "container_key_state"
	MetaValueAssumption              = "value_assumption"
	MetaValueBindingTarget           = "value_binding_target"
	MetaCallableCaptureInvocation    = "callable_capture_invocation"
	MetaAsyncCallbackInvocation      = "async_callback_invocation"
	MetaAsyncCallbackTarget          = "async_callback_target"
	MetaCallReceiverValues           = "call_receiver_values"
	MetaCallReceiverContentValues    = "call_receiver_content_values"
	ValueAccessBind                  = "bind"
	ValueAccessRead                  = "read"
	ValueAccessWrite                 = "write"
	ValueProofVerified               = "verified"
	ValueProofCandidate              = "candidate"
	ValueKeyKnown                    = "known"
	ValueKeyUnknown                  = "unknown"
	ValueKeyString                   = "string"
	ValueKeyInteger                  = "integer"
	ValueAssumptionMayAlias          = "may_alias"
	ValueAssumptionUnknownKey        = "unknown_key"
	ValueAssumptionControlFlow       = "control_flow"
	ValueAssumptionAsync             = "async_message"
	ValueAssumptionContainerProtocol = "container_protocol_unconfirmed"
	ValueAssumptionDeferredCapture   = "deferred_capture"
	GapValueBindingBudget            = "value_binding_budget"
	GapValueDefinitionMissing        = "value_definition_missing"
	MetaValueFlowGaps                = "value_flow_gaps"
	MetaValueFlowDiagnostics         = "value_flow_diagnostics"
	GapValueContextBudget            = "value_context_budget"
)

// RewriteValueBindingReferences updates only node identities owned by the value-binding contract.
func RewriteValueBindingReferences(meta map[string]any, rewrite func(string) string) {
	if meta == nil || rewrite == nil {
		return
	}
	rewriteValueFlowDiagnostics(meta, rewrite)
	for _, key := range []string{MetaMemoryLocation, MetaCallerCallable, MetaValueBindingTarget, MetaAsyncCallbackTarget} {
		if identity, ok := meta[key].(string); ok && identity != "" {
			meta[key] = rewrite(identity)
		}
	}
	if objects := ValuePossibleObjects(meta); len(objects) > 0 {
		for index, object := range objects {
			objects[index] = rewrite(object)
		}
		meta[MetaValuePossibleObjects] = objects
	}
	for _, key := range []string{MetaCallReceiverValues, MetaCallReceiverContentValues} {
		values := callReceiverValues(meta, key)
		for index, value := range values {
			values[index] = rewrite(value)
		}
		if _, present := meta[key]; present {
			meta[key] = values
		}
	}
}

// CallReceiverValues decodes actual receiver value identities across memory and JSON persistence.
func CallReceiverValues(meta map[string]any) []string {
	return callReceiverValues(meta, MetaCallReceiverValues)
}

// CallReceiverContentValues selects frozen content inputs when emitted, otherwise direct receiver values.
// Explicit empty content is authoritative; content values never establish object identity.
func CallReceiverContentValues(meta map[string]any) []string {
	if _, present := meta[MetaCallReceiverContentValues]; present {
		return callReceiverValues(meta, MetaCallReceiverContentValues)
	}
	return CallReceiverValues(meta)
}

// callReceiverValues copies one reference list from native or persisted metadata.
func callReceiverValues(meta map[string]any, key string) []string {
	var values []string
	switch stored := meta[key].(type) {
	case []string:
		values = append(values, stored...)
	case []any:
		for _, item := range stored {
			if value, ok := item.(string); ok && value != "" {
				values = append(values, value)
			}
		}
	}
	return values
}

// ValueKey distinguishes exact typed keys, including empty strings, from unknown keys.
type ValueKey struct {
	Kind  string
	Value string
}

// Identity returns an unambiguous typed key identity, or an empty unknown marker.
func (key ValueKey) Identity() string {
	if key.Kind != ValueKeyString && key.Kind != ValueKeyInteger {
		return ""
	}
	return key.Kind + ":" + strconv.Quote(key.Value)
}

// ValueKeyFromIdentity decodes only canonical typed identities emitted by ValueKey.
func ValueKeyFromIdentity(identity string) ValueKey {
	kind, value, ok := strings.Cut(identity, ":")
	if !ok || (kind != ValueKeyString && kind != ValueKeyInteger) {
		return ValueKey{}
	}
	decoded, err := strconv.Unquote(value)
	if err != nil {
		return ValueKey{}
	}
	return ValueKey{Kind: kind, Value: decoded}
}

// ValueBinding records the actual location and operation behind a value-flow edge.
type ValueBinding struct {
	ObjectID   string
	OwnerID    string
	Field      string
	Key        ValueKey
	Access     string
	Candidate  bool
	Assumption string
}

// Metadata constructs the shared location/value contract without creating graph edges.
func (binding ValueBinding) Metadata() map[string]any {
	proof := ValueProofVerified
	if binding.Candidate {
		proof = ValueProofCandidate
	}
	meta := map[string]any{MetaMemoryLocation: binding.ObjectID, MetaCallerCallable: binding.OwnerID, MetaValueAccess: binding.Access, MetaValueProof: proof}
	if binding.Field != "" {
		meta[MetaFieldPath] = binding.Field
	}
	if binding.Field == "" || binding.Key.Kind != "" {
		meta[MetaContainerKey] = binding.Key.Identity()
		meta[MetaContainerKeyState] = ValueKeyKnown
		if binding.Key.Identity() == "" {
			meta[MetaContainerKeyState] = ValueKeyUnknown
		}
	}
	if binding.Candidate {
		meta[MetaCandidate] = true
	}
	if binding.Assumption != "" {
		meta[MetaValueAssumption] = binding.Assumption
	}
	return meta
}

// IsCandidateValueEdge keeps value uncertainty separate from target resolution.
func IsCandidateValueEdge(edge *Edge) bool {
	if edge == nil || edge.Meta == nil {
		return false
	}
	candidate, _ := edge.Meta[MetaCandidate].(bool)
	return candidate || edge.Meta[MetaValueProof] == ValueProofCandidate
}
