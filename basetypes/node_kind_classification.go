package basetypes

// NodeKind classification helpers provide stable, non-serialized semantic
// views over atomic NodeKind values. Classifications intentionally overlap:
// for example, a method is both callable and a member.

// IsCallableNodeKind reports whether kind can be the executable owner of a
// call, access, or data-flow relation.
func IsCallableNodeKind(kind NodeKind) bool {
	switch kind {
	case KindFunction, KindMethod, KindClosure, KindMacro:
		return true
	default:
		return false
	}
}

// IsTypeLikeNodeKind reports whether kind denotes a type declaration or type
// constraint rather than an instance or value.
func IsTypeLikeNodeKind(kind NodeKind) bool {
	switch kind {
	case KindType, KindInterface, KindGenericParam:
		return true
	default:
		return false
	}
}

// IsValueLikeNodeKind reports whether kind can represent a value-bearing
// program location or a first-class scalar/resource value.
func IsValueLikeNodeKind(kind NodeKind) bool {
	switch kind {
	case KindVariable, KindField, KindConstant, KindEnumMember, KindParam,
		KindLocal, KindString, KindColumn, KindConfigKey, KindFlag:
		return true
	default:
		return false
	}
}

// IsMemberNodeKind reports whether kind is normally owned by a callable or
// type through EdgeMemberOf or an equivalent containment relation.
func IsMemberNodeKind(kind NodeKind) bool {
	switch kind {
	case KindMethod, KindField, KindParam, KindGenericParam, KindLocal,
		KindVariable, KindConstant, KindClosure, KindEnumMember:
		return true
	default:
		return false
	}
}

// IsScopeNodeKind reports whether kind can own nested symbols or local values.
func IsScopeNodeKind(kind NodeKind) bool {
	switch kind {
	case KindFile, KindPackage, KindType, KindInterface, KindFunction,
		KindMethod, KindClosure, KindModule:
		return true
	default:
		return false
	}
}

// IsResourceNodeKind reports whether kind denotes an external or persisted
// resource rather than a source-code declaration.
func IsResourceNodeKind(kind NodeKind) bool {
	switch kind {
	case KindTable, KindColumn, KindConfigKey, KindFlag, KindModule,
		KindResource, KindImage, KindEvent, KindTopic, KindString,
		KindFixture, KindArtifact:
		return true
	default:
		return false
	}
}

// IsContractNodeKind reports whether kind participates in service, route, or
// messaging contract relations.
func IsContractNodeKind(kind NodeKind) bool {
	switch kind {
	case KindContract, KindContractBridge, KindEvent, KindTopic:
		return true
	default:
		return false
	}
}
