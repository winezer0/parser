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

// IsReferenceableSymbol 判断当前节点类型是否可作为跨文件符号引用目标
// 这类节点支持通过名称反向解析绑定；
// 排除文件、导入项、包、参数、局部变量、内置对象、泛型参数、统计/基础架构类节点，
// 以上类型无法通过普通名称从未解析占位标识完成绑定。
func IsReferenceableSymbol(k NodeKind) bool {
	switch k {
	case KindFunction, KindMethod, KindType, KindInterface,
		KindVariable, KindConstant, KindField, KindEnumMember:
		return true
	}
	return false
}

// IsResolvableRefEdge 判断当前关系边是否为可解析引用边 TODO 暂未使用，需要分析原理并优化
// 这类边属于符号级引用关系，解析器可将其从未解析占位标识绑定到真实节点；
// 包含调用、引用、变量读写、类型声明、返回值、类型实例化、继承、实现、组合等关系。
// 这类边在代码重新索引时会保留为待解析占位，不会直接丢弃。
// 结构归属边、辅助拓展类边不属于名称解析范畴，不做保留，重复占位无意义。
func IsResolvableRefEdge(k EdgeKind) bool {
	switch k {
	case EdgeCalls, EdgeReferences, EdgeReads, EdgeWrites,
		EdgeTypedAs, EdgeReturns, EdgeInstantiates,
		EdgeImplements, EdgeExtends, EdgeComposes:
		return true
	}
	return false
}
