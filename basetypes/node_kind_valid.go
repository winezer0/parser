package basetypes

var validNodeKinds = map[NodeKind]bool{
	KindFile: true, KindPackage: true, KindFunction: true,
	KindMethod: true, KindType: true, KindInterface: true,
	KindVariable: true, KindImport: true, KindGRPC: true, KindContract: true,
	KindField: true,
	// Coverage kinds — see Kind* doc comments above for usage notes.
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

// ValidNodeKind 节点类型合法性校验，在代码解析、信息提取、图谱构建等流程中，过滤掉未知 / 不支持的节点类型，避免非法数据进入后续逻辑。
func ValidNodeKind(k NodeKind) bool {
	return validNodeKinds[k]
}
