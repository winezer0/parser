// Package dynamicdispatch provides operations over dynamic-call graph facts.
package dynamicdispatch

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// StampFact writes the parser-to-resolver dynamic call contract to edge metadata.
func StampFact(edge *basetypes.Edge, fact basetypes.DynamicCallFact) {
	if edge == nil {
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	if fact.Mechanism != "" {
		edge.Meta[basetypes.MetaDynamicMechanism] = string(fact.Mechanism)
	}
	if fact.Expression != "" {
		edge.Meta[basetypes.MetaDynamicExpression] = fact.Expression
	}
	if fact.Key != "" {
		edge.Meta[basetypes.MetaDynKey] = fact.Key
	}
	if fact.KeyKind != "" {
		edge.Meta[basetypes.MetaDynamicKeyKind] = string(fact.KeyKind)
	}
	if fact.Receiver != "" {
		edge.Meta[basetypes.MetaDynReceiver] = fact.Receiver
	}
	if fact.ReceiverType.Name != "" {
		basetypes.StampReceiverTypeEvidence(edge.Meta, nil, fact.ReceiverType.Name, receiverEvidenceFromLevel(fact.ReceiverType.Level))
	}
	edge.Origin = basetypes.OriginSpeculative
	if edge.Meta[basetypes.MetaResolverReason] == nil {
		edge.Meta[basetypes.MetaResolverReason] = basetypes.ResolverReasonSpeculativeDispatch
	}
}

// FactFromEdge reads stable dynamic-call metadata from an edge.
func FactFromEdge(edge *basetypes.Edge) basetypes.DynamicCallFact {
	if edge == nil || edge.Meta == nil {
		return basetypes.DynamicCallFact{}
	}
	fact := basetypes.DynamicCallFact{FilePath: edge.SourceFile, Line: edge.Line}
	if value, ok := edge.Meta[basetypes.MetaDynamicMechanism].(string); ok {
		fact.Mechanism = basetypes.DynamicCallMechanism(value)
	}
	if fact.Mechanism == "" {
		if shape, ok := edge.Meta[basetypes.MetaDynShape].(string); ok && shape != "" {
			fact.Mechanism = basetypes.DynamicMechanismDynamicProperty
		}
	}
	if value, ok := edge.Meta[basetypes.MetaDynamicExpression].(string); ok {
		fact.Expression = value
	}
	if value, ok := edge.Meta[basetypes.MetaDynKey].(string); ok {
		fact.Key = value
	}
	if value, ok := edge.Meta[basetypes.MetaDynamicKeyKind].(string); ok {
		fact.KeyKind = basetypes.DynamicKeyKind(value)
	}
	if fact.KeyKind == "" {
		fact.KeyKind = inferDynamicKeyKind(fact.Key)
	}
	if value, ok := edge.Meta[basetypes.MetaDynReceiver].(string); ok {
		fact.Receiver = value
	}
	if value, ok := edge.Meta[basetypes.MetaReceiverType].(string); ok {
		fact.ReceiverType.Name = value
		fact.ReceiverType.Level = typeEvidenceLevelFromReceiver(edge.Meta[basetypes.MetaReceiverEvidence])
	}
	return fact
}

// IsEdge reports whether an edge carries dynamic-call semantics.
func IsEdge(edge *basetypes.Edge) bool {
	if edge == nil || edge.Kind != basetypes.EdgeCalls {
		return false
	}
	if FactFromEdge(edge).IsDynamic() {
		return true
	}
	if edge.Meta == nil {
		return false
	}
	_, ok := edge.Meta[basetypes.MetaDynShape].(string)
	return ok
}

func inferDynamicKeyKind(key string) basetypes.DynamicKeyKind {
	trimmed := strings.TrimSpace(key)
	if len(trimmed) >= 2 && ((trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"') || (trimmed[0] == '\'' && trimmed[len(trimmed)-1] == '\'')) {
		return basetypes.DynamicKeyLiteral
	}
	return basetypes.DynamicKeyUnknown
}

func receiverEvidenceFromLevel(level basetypes.TypeEvidenceLevel) string {
	switch level {
	case basetypes.TypeEvidenceDeclared, basetypes.TypeEvidenceAnnotated, basetypes.TypeEvidenceSemantic:
		return basetypes.ReceiverEvidenceExplicit
	case basetypes.TypeEvidenceInferred:
		return basetypes.ReceiverEvidenceTyped
	default:
		return basetypes.ReceiverEvidenceNone
	}
}

func typeEvidenceLevelFromReceiver(value any) basetypes.TypeEvidenceLevel {
	switch value {
	case basetypes.ReceiverEvidenceExplicit:
		return basetypes.TypeEvidenceDeclared
	case basetypes.ReceiverEvidenceTyped:
		return basetypes.TypeEvidenceInferred
	default:
		return basetypes.TypeEvidenceUnavailable
	}
}
