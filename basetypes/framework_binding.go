package basetypes

import (
	"strconv"
	"strings"
)

const frameworkRegistrationIDSeparator = ":"

// FrameworkBindingKind identifies one framework-managed runtime boundary.
type FrameworkBindingKind string

const (
	FrameworkBindingRoute    FrameworkBindingKind = "route"
	FrameworkBindingCallback FrameworkBindingKind = "callback"
	FrameworkBindingMessage  FrameworkBindingKind = "message"
	FrameworkBindingRPC      FrameworkBindingKind = "rpc"
	FrameworkBindingCLI      FrameworkBindingKind = "cli"
)

// FrameworkBindingStatus describes whether runtime dispatch is proven.
type FrameworkBindingStatus string

const (
	FrameworkBindingAuthoritative FrameworkBindingStatus = "authoritative"
	FrameworkBindingCandidate     FrameworkBindingStatus = "candidate"
	FrameworkBindingUnsupported   FrameworkBindingStatus = "unsupported"
)

const (
	MetaFrameworkBindingKind      = "framework_binding_kind"
	MetaFrameworkRegistrationID   = "framework_registration_id"
	MetaFrameworkRuntimeEntryID   = "framework_runtime_entry_id"
	MetaFrameworkSourceContractID = "framework_source_contract_id"
	MetaFrameworkTargetCallableID = "framework_target_callable_id"
	MetaFrameworkTargetValueID    = "framework_target_value_id"
	MetaFrameworkTargetSlot       = "framework_target_slot"
	MetaFrameworkHasTargetSlot    = "framework_has_target_slot"
	MetaFrameworkDispatchID       = "framework_dispatch_id"
	MetaFrameworkBindingStatus    = "framework_binding_status"
	MetaFrameworkBindingEvidence  = "framework_binding_evidence"
)

// FrameworkBinding is the language-neutral framework registration and runtime-entry contract.
type FrameworkBinding struct {
	Kind             FrameworkBindingKind
	RegistrationID   string
	RuntimeEntryID   string
	SourceContractID string
	TargetCallableID string
	TargetValueID    string
	TargetSlot       int
	HasTargetSlot    bool
	DispatchID       string
	Status           FrameworkBindingStatus
	Evidence         string
}

// NewAuthoritativeRouteBinding creates the canonical binding for one resolved route registration.
func NewAuthoritativeRouteBinding(filePath string, line int, dispatchID, sourceContractID, targetCallableID string) FrameworkBinding {
	return FrameworkBinding{
		Kind:           FrameworkBindingRoute,
		RegistrationID: strings.Join([]string{filePath, strconv.Itoa(line), dispatchID}, frameworkRegistrationIDSeparator),
		RuntimeEntryID: targetCallableID, SourceContractID: sourceContractID, TargetCallableID: targetCallableID,
		DispatchID: dispatchID, Status: FrameworkBindingAuthoritative, Evidence: string(EdgeProvides),
	}
}

// Valid reports whether the binding proves one concrete runtime entry.
func (b FrameworkBinding) Valid() bool {
	return b.Kind != "" && b.SourceContractID != "" && b.TargetCallableID != "" &&
		b.RuntimeEntryID != "" && b.Status == FrameworkBindingAuthoritative
}

// HasRouteIdentity reports whether the binding can identify one authoritative route registration.
func (b FrameworkBinding) HasRouteIdentity() bool {
	return b.Kind == FrameworkBindingRoute && b.Valid() && b.RegistrationID != "" && b.DispatchID != ""
}

// ApplyFrameworkBinding writes a framework binding into edge metadata.
func ApplyFrameworkBinding(meta map[string]any, binding FrameworkBinding) map[string]any {
	if meta == nil {
		meta = make(map[string]any)
	}
	meta[MetaFrameworkBindingKind] = string(binding.Kind)
	meta[MetaFrameworkRegistrationID] = binding.RegistrationID
	meta[MetaFrameworkRuntimeEntryID] = binding.RuntimeEntryID
	meta[MetaFrameworkSourceContractID] = binding.SourceContractID
	meta[MetaFrameworkTargetCallableID] = binding.TargetCallableID
	meta[MetaFrameworkTargetValueID] = binding.TargetValueID
	meta[MetaFrameworkDispatchID] = binding.DispatchID
	meta[MetaFrameworkBindingStatus] = string(binding.Status)
	meta[MetaFrameworkBindingEvidence] = binding.Evidence
	if binding.HasTargetSlot {
		meta[MetaFrameworkTargetSlot] = binding.TargetSlot
		meta[MetaFrameworkHasTargetSlot] = true
	}
	return meta
}

// FrameworkBindingFromMeta decodes a binding from in-memory or JSON-backed metadata.
func FrameworkBindingFromMeta(meta map[string]any) (FrameworkBinding, bool) {
	if meta == nil {
		return FrameworkBinding{}, false
	}
	binding := FrameworkBinding{
		Kind: FrameworkBindingKind(metaString(meta, MetaFrameworkBindingKind)), RegistrationID: metaString(meta, MetaFrameworkRegistrationID),
		RuntimeEntryID: metaString(meta, MetaFrameworkRuntimeEntryID), SourceContractID: metaString(meta, MetaFrameworkSourceContractID),
		TargetCallableID: metaString(meta, MetaFrameworkTargetCallableID), TargetValueID: metaString(meta, MetaFrameworkTargetValueID),
		DispatchID: metaString(meta, MetaFrameworkDispatchID), Status: FrameworkBindingStatus(metaString(meta, MetaFrameworkBindingStatus)),
		Evidence: metaString(meta, MetaFrameworkBindingEvidence),
	}
	binding.TargetSlot, binding.HasTargetSlot = frameworkMetaInt(meta[MetaFrameworkTargetSlot])
	if value, ok := meta[MetaFrameworkHasTargetSlot].(bool); ok {
		binding.HasTargetSlot = value
	}
	return binding, binding.Kind != ""
}

func metaString(meta map[string]any, key string) string {
	value, _ := meta[key].(string)
	return value
}

func frameworkMetaInt(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int64:
		return int(typed), true
	case float64:
		return int(typed), true
	case string:
		parsed, err := strconv.Atoi(typed)
		return parsed, err == nil
	default:
		return 0, false
	}
}
