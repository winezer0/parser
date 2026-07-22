package basetypes

var validNodeKinds = map[NodeKind]bool{
	KindFile: true, KindPackage: true, KindFunction: true,
	KindMethod: true, KindType: true, KindInterface: true,
	KindVariable: true, KindImport: true, KindGRPC: true, KindContract: true,
	KindField: true,
	// Coverage kinds - see Kind* doc comments above for usage notes.
	KindParam: true, KindClosure: true, KindConstant: true,
	KindEnumMember: true, KindGenericParam: true, KindModule: true,
	KindTable: true, KindColumn: true, KindConfigKey: true,
	KindFlag: true, KindEvent: true, KindMigration: true,
	KindFixture: true, KindTodo: true, KindTeam: true,
	KindRelease: true, KindLicense: true, KindString: true,
	KindResource: true, KindKustomization: true, KindImage: true,
	KindArtifact: true, KindDoc: true, KindTopic: true,
	KindMacro: true, KindAgent: true, KindContractBridge: true,
}

// ValidNodeKind validates whether a node kind is supported so parsing, extraction, and graph-building flows can reject unknown kinds.
func ValidNodeKind(k NodeKind) bool {
	return validNodeKinds[k]
}

// IsReferenceableSymbol reports whether a node kind can be used as a cross-file symbol reference target.
// These kinds support reverse binding through name-based resolution.
// File, import, package, parameter, local variable, builtin, generic parameter, and infrastructure-only kinds are excluded because they cannot be bound reliably from unresolved placeholders by name alone.
func IsReferenceableSymbol(k NodeKind) bool {
	switch k {
	case KindFunction, KindMethod, KindType, KindInterface,
		KindVariable, KindConstant, KindField, KindEnumMember:
		return true
	}
	return false
}
