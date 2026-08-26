package basetypes

import "strings"

// StampReceiverTypeEvidence preserves the receiver type and records only
// evidence sources that are safe for exact receiver matching.
func StampReceiverTypeEvidence(meta map[string]any, result *ExtractionResult, receiverType, source string) {
	if meta == nil {
		return
	}
	receiverType = strings.TrimSpace(receiverType)
	if receiverType == "" {
		return
	}
	meta[MetaReceiverType] = receiverType
	canonical := canonicalReceiverEvidence(source)
	if canonical != ReceiverEvidenceExplicit && canonical != ReceiverEvidenceTyped {
		meta[MetaReceiverEvidence] = ReceiverEvidenceNone
		return
	}
	if receiverTypeIsNonConcrete(result, receiverType) {
		meta[MetaReceiverEvidence] = ReceiverEvidenceNone
		return
	}
	meta[MetaReceiverEvidence] = canonical
}

func canonicalReceiverEvidence(source string) string {
	switch source {
	case ReceiverEvidenceExplicit, ReceiverEvidenceExplicitAnnotation:
		return ReceiverEvidenceExplicit
	case ReceiverEvidenceTyped, ReceiverEvidenceTypedBinding:
		return ReceiverEvidenceTyped
	default:
		return ReceiverEvidenceNone
	}
}

func canonicalReceiverEvidenceFromLegacy(value any) string {
	source, _ := value.(string)
	return canonicalReceiverEvidence(source)
}

func receiverTypeIsNonConcrete(result *ExtractionResult, receiverType string) bool {
	raw := strings.TrimSpace(receiverType)
	if raw == "" || strings.ContainsAny(raw, "|(){}[]") || strings.Contains(raw, "->") || strings.Contains(raw, "=>") {
		return true
	}
	name := simpleReceiverTypeName(receiverType)
	if name == "" {
		return true
	}
	switch strings.ToLower(name) {
	case "interface", "interface{}", "any", "unknown":
		return true
	}
	if result == nil {
		return false
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == KindInterface && simpleReceiverTypeName(node.Name) == name {
			return true
		}
	}
	return false
}

func simpleReceiverTypeName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimLeft(name, "*&")
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndex(name, "."); index >= 0 {
		name = name[index+1:]
	}
	if index := strings.LastIndex(name, "::"); index >= 0 {
		name = name[index+2:]
	}
	return strings.TrimSpace(name)
}
