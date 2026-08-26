package basetypes

import "strings"

// StampDynamicCallFact writes the parser-to-resolver dynamic call contract to
// edge metadata without changing the edge target or resolution state.
func StampDynamicCallFact(edge *Edge, fact DynamicCallFact) {
	if edge == nil {
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	if fact.Mechanism != "" {
		edge.Meta[MetaDynamicMechanism] = string(fact.Mechanism)
	}
	if fact.Expression != "" {
		edge.Meta[MetaDynamicExpression] = fact.Expression
	}
	if fact.Key != "" {
		edge.Meta[MetaDynKey] = fact.Key
	}
	if fact.KeyKind != "" {
		edge.Meta[MetaDynamicKeyKind] = string(fact.KeyKind)
	}
	if fact.Receiver != "" {
		edge.Meta[MetaDynReceiver] = fact.Receiver
	}
	if fact.ReceiverType.Name != "" {
		StampReceiverTypeEvidence(edge.Meta, nil, fact.ReceiverType.Name, receiverEvidenceFromLevel(fact.ReceiverType.Level))
	}
	edge.Meta[MetaSpeculative] = true
	if edge.Origin == "" || edge.Origin == OriginASTInferred || edge.Origin == OriginASTInferredFallback {
		edge.Origin = OriginSpeculative
	}
	if edge.Meta[MetaResolverReason] == nil {
		edge.Meta[MetaResolverReason] = ResolverReasonSpeculativeDispatch
	}
}

// DynamicCallFactFromEdge reads the stable parser metadata from an edge.
func DynamicCallFactFromEdge(edge *Edge) DynamicCallFact {
	if edge == nil || edge.Meta == nil {
		return DynamicCallFact{}
	}
	fact := DynamicCallFact{FilePath: edge.SourceFile, Line: edge.Line}
	if value, ok := edge.Meta[MetaDynamicMechanism].(string); ok {
		fact.Mechanism = DynamicCallMechanism(value)
	}
	if fact.Mechanism == "" {
		if shape, ok := edge.Meta[MetaDynShape].(string); ok && shape != "" {
			fact.Mechanism = DynamicMechanismDynamicProperty
		}
	}
	if value, ok := edge.Meta[MetaDynamicExpression].(string); ok {
		fact.Expression = value
	}
	if value, ok := edge.Meta[MetaDynKey].(string); ok {
		fact.Key = value
	}
	if value, ok := edge.Meta[MetaDynamicKeyKind].(string); ok {
		fact.KeyKind = DynamicKeyKind(value)
	}
	if fact.KeyKind == "" {
		fact.KeyKind = inferDynamicKeyKind(fact.Key)
	}
	if value, ok := edge.Meta[MetaDynReceiver].(string); ok {
		fact.Receiver = value
	}
	if value, ok := edge.Meta[MetaReceiverType].(string); ok {
		fact.ReceiverType.Name = value
		fact.ReceiverType.Level = typeEvidenceLevelFromReceiver(edge.Meta[MetaReceiverEvidence])
	}
	return fact
}

func inferDynamicKeyKind(key string) DynamicKeyKind {
	trimmed := strings.TrimSpace(key)
	if len(trimmed) >= 2 && ((trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"') || (trimmed[0] == '\'' && trimmed[len(trimmed)-1] == '\'')) {
		return DynamicKeyLiteral
	}
	if trimmed == "" {
		return DynamicKeyUnknown
	}
	return DynamicKeyUnknown
}

func receiverEvidenceFromLevel(level TypeEvidenceLevel) string {
	switch level {
	case TypeEvidenceDeclared, TypeEvidenceAnnotated, TypeEvidenceSemantic:
		return ReceiverEvidenceExplicit
	case TypeEvidenceInferred:
		return ReceiverEvidenceTyped
	default:
		return ReceiverEvidenceNone
	}
}

func typeEvidenceLevelFromReceiver(value any) TypeEvidenceLevel {
	switch value {
	case ReceiverEvidenceExplicit, ReceiverEvidenceExplicitAnnotation:
		return TypeEvidenceDeclared
	case ReceiverEvidenceTyped, ReceiverEvidenceTypedBinding:
		return TypeEvidenceInferred
	default:
		return TypeEvidenceUnavailable
	}
}
