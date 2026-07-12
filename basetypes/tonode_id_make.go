package basetypes

// MakeToNodeFUNC 创建已解析的函数类型 ToNode
func MakeToNodeFUNC(filePath, name, pkg string) ToNode {
	return ToNode{NodeKind: KindFunction, FilePath: filePath, Name: name, PkgName: pkg, IsResolved: true}
}

// MakeToNodeTYPE 创建已解析的类型/类 ToNode
func MakeToNodeTYPE(filePath, name, pkg string) ToNode {
	return ToNode{NodeKind: KindType, FilePath: filePath, Name: name, PkgName: pkg, IsResolved: true}
}

// MakeToNodeMETH 创建已解析的方法 ToNode
func MakeToNodeMETH(filePath, typeName, method, pkg string) ToNode {
	return ToNode{NodeKind: KindMethod, FilePath: filePath, TypeName: typeName, Method: method, PkgName: pkg, IsResolved: true}
}

// MakeToNodeFIELD 创建已解析的字段 ToNode
func MakeToNodeFIELD(filePath, typeName, name, pkg string) ToNode {
	return ToNode{NodeKind: KindField, FilePath: filePath, TypeName: typeName, Name: name, PkgName: pkg, IsResolved: true}
}

// MakeToNodePARAM 创建参数 ToNode（unresolved）
// filePath 和 startLine 用于生成唯一 ID，不改变 isComplete 行为
func MakeToNodePARAM(name string, posIndex int, filePath string, startLine int) ToNode {
	return ToNode{NodeKind: KindParam, Name: name, PosIndex: posIndex, FilePath: filePath, StartLine: startLine, IsResolved: false}
}

// MakeToNodeIMPORT 创建已解析的导入 ToNode
func MakeToNodeIMPORT(importPath, name, importType string) ToNode {
	return ToNode{NodeKind: KindImport, PkgName: importPath, Name: name, ImportType: importType, IsResolved: true}
}

// MakeToNodeIMPORTWithAlias 创建已解析的带别名导入 ToNode
func MakeToNodeIMPORTWithAlias(importPath, name, importType, alias string) ToNode {
	return ToNode{NodeKind: KindImport, PkgName: importPath, Name: name, ImportType: importType, Alias: alias, IsResolved: true}
}

// MakeToNodeFILE 创建已解析的文件 ToNode
func MakeToNodeFILE(filePath, name string) ToNode {
	return ToNode{NodeKind: KindFile, FilePath: filePath, Name: name, IsResolved: true}
}

// MakeToNodeVARI 创建已解析的变量 ToNode
func MakeToNodeVARI(filePath, name, pkg string) ToNode {
	return ToNode{NodeKind: KindVariable, FilePath: filePath, Name: name, PkgName: pkg, IsResolved: true}
}

// MakeToNodeBUILTIN 创建内置符号 ToNode
func MakeToNodeBUILTIN(language, name string) ToNode {
	return ToNode{NodeKind: KindBuiltin, Language: language, Name: name, Source: SourceStd, IsResolved: true}
}

// MakeToNodeLOCAL 创建局部变量 ToNode（数据流）
// filePath 用于生成唯一 ID，不改变 isComplete 行为
func MakeToNodeLOCAL(name string, startLine int, filePath string) ToNode {
	return ToNode{NodeKind: KindLocal, Name: name, StartLine: startLine, FilePath: filePath, IsResolved: false}
}

// MakeToNodeTPARAM 创建已解析的泛型参数 ToNode
func MakeToNodeTPARAM(filePath, typeName, name string) ToNode {
	return ToNode{NodeKind: KindGenericParam, FilePath: filePath, TypeName: typeName, Name: name, IsResolved: true}
}

// MakeToNodeCLOSURE 创建已解析的闭包 ToNode
func MakeToNodeCLOSURE(filePath, name, typeName string, startLine int) ToNode {
	return ToNode{NodeKind: KindClosure, FilePath: filePath, Name: name, TypeName: typeName, StartLine: startLine, IsResolved: true}
}

// MakeToNodeGRPC 创建已解析的 gRPC 方法 ToNode
func MakeToNodeGRPC(service, method, pkg string) ToNode {
	return ToNode{NodeKind: KindGRPC, Name: service, Method: method, PkgName: pkg, Source: SourceRpc, IsResolved: true}
}

// MakeToNodeBASE 创建已解析的基础库 ToNode（外部函数/基础类型符号）
func MakeToNodeBASE(language, name, pkg string) ToNode {
	return ToNode{NodeKind: KindFunction, Language: language, Name: name, PkgName: pkg, Source: SourceStd, IsResolved: true}
}

// MakeToNodeMODULE 创建已解析的外部模块 ToNode
func MakeToNodeMODULE(language, name, pkg, version string) ToNode {
	return ToNode{NodeKind: KindModule, Language: language, Name: name, PkgName: pkg, Version: version, Source: SourceExt, IsResolved: true}
}

// MakeToNodeDB 创建已解析的数据库表 ToNode
func MakeToNodeDB(name, pkg string) ToNode {
	return ToNode{NodeKind: KindTable, Name: name, PkgName: pkg, IsResolved: true}
}

// MakeToNodeCFG 创建已解析的配置键 ToNode
func MakeToNodeCFG(language, name string) ToNode {
	return ToNode{NodeKind: KindConfigKey, Language: language, Name: name, IsResolved: true}
}

// MakeToNodeFLAG 创建已解析的功能标志 ToNode
func MakeToNodeFLAG(language, name string) ToNode {
	return ToNode{NodeKind: KindFlag, Language: language, Name: name, IsResolved: true}
}

// MakeToNodeEVENT 创建已解析的事件/日志 ToNode
func MakeToNodeEVENT(language, name string) ToNode {
	return ToNode{NodeKind: KindEvent, Language: language, Name: name, IsResolved: true}
}

// MakeToNodeTODO 创建待办事项 ToNode
func MakeToNodeTODO(filePath string, startLine int) ToNode {
	return ToNode{NodeKind: KindTodo, FilePath: filePath, StartLine: startLine, IsResolved: true}
}

// MakeToNodeK8S 创建已解析的 K8s 资源 ToNode
func MakeToNodeK8S(language, name, pkg string) ToNode {
	return ToNode{NodeKind: KindResource, Language: language, Name: name, PkgName: pkg, IsResolved: true}
}

// MakeToNodeIMAGE 创建已解析的容器镜像 ToNode
func MakeToNodeIMAGE(name string) ToNode {
	return ToNode{NodeKind: KindImage, Name: name, IsResolved: true}
}

// MakeToNodeTOPIC 创建已解析的消息主题 ToNode
func MakeToNodeTOPIC(language, name string) ToNode {
	return ToNode{NodeKind: KindTopic, Language: language, Name: name, IsResolved: true}
}

// MakeToNodeSTR 创建已解析的字符串常量 ToNode
func MakeToNodeSTR(language, name string) ToNode {
	return ToNode{NodeKind: KindString, Language: language, Name: name, IsResolved: true}
}

// MakeToNodeDOC 创建已解析的文档章节 ToNode
func MakeToNodeDOC(filePath, name string) ToNode {
	return ToNode{NodeKind: KindDoc, FilePath: filePath, Name: name, IsResolved: true}
}

// MakeToNodeLICENSE 创建已解析的许可证 ToNode
func MakeToNodeLICENSE(name string) ToNode {
	return ToNode{NodeKind: KindLicense, Name: name, IsResolved: true}
}

// MakeToNodeRELEASE 创建已解析的发布版本 ToNode
func MakeToNodeRELEASE(name string) ToNode {
	return ToNode{NodeKind: KindRelease, Name: name, IsResolved: true}
}

// MakeToNodeTEAM 创建已解析的团队 ToNode
func MakeToNodeTEAM(name string) ToNode {
	return ToNode{NodeKind: KindTeam, Name: name, IsResolved: true}
}

// MakeToNodeFIXTURE 创建已解析的测试固件 ToNode
func MakeToNodeFIXTURE(name string) ToNode {
	return ToNode{NodeKind: KindFixture, Name: name, IsResolved: true}
}

// MakeToNodeMIGRATION 创建已解析的数据迁移 ToNode
func MakeToNodeMIGRATION(language, name string) ToNode {
	return ToNode{NodeKind: KindMigration, Language: language, Name: name, IsResolved: true}
}

// MakeToNodeKUSTOMIZE 创建已解析的 Kustomize 配置 ToNode
func MakeToNodeKUSTOMIZE(name string) ToNode {
	return ToNode{NodeKind: KindKustomization, Name: name, IsResolved: true}
}

// MakeToNodeARTIFACT 创建已解析的制品 ToNode
func MakeToNodeARTIFACT(name string) ToNode {
	return ToNode{NodeKind: KindArtifact, Name: name, IsResolved: true}
}

// MakeToNodeAGENT 创建已解析的 AI Agent ToNode
func MakeToNodeAGENT(name string) ToNode {
	return ToNode{NodeKind: KindAgent, Name: name, IsResolved: true}
}

// MakeToNodeBRIDGE 创建已解析的契约桥接 ToNode
func MakeToNodeBRIDGE(language, name string) ToNode {
	return ToNode{NodeKind: KindContractBridge, Language: language, Name: name, IsResolved: true}
}

// MakeToNodeCALL 创建数据流调用目标 ToNode（unresolved）
func MakeToNodeCALL(name string) ToNode {
	return ToNode{NodeKind: KindFunction, Name: name, IsResolved: false}
}

// MakeToNodeNEW 创建 new 实例化目标 ToNode（unresolved）
func MakeToNodeNEW(typeName string) ToNode {
	return ToNode{NodeKind: KindType, Name: typeName, TypeName: typeName, IsResolved: false}
}

// MakeToNodeLITERAL 创建数据流字面量 ToNode（unresolved）
func MakeToNodeLITERAL(value string) ToNode {
	return ToNode{Name: value, IsResolved: false}
}

// MakeToNodeUNRESOLVED 创建未解析调用目标 ToNode
func MakeToNodeUNRESOLVED(name string) ToNode {
	return ToNode{NodeKind: KindFunction, Name: name, IsResolved: false}
}

// MakeToNodeFNVALUE 创建函数值引用 ToNode（unresolved）
func MakeToNodeFNVALUE(name string) ToNode {
	return ToNode{Name: name, IsResolved: false}
}

// MakeToNodeVALUEREF 创建值引用 ToNode（unresolved）
func MakeToNodeVALUEREF(name string) ToNode {
	return ToNode{Name: name, IsResolved: false}
}

// MakeToNodeTHIS 创建 this 引用 ToNode（unresolved）
func MakeToNodeTHIS(name string) ToNode {
	return ToNode{Name: name, IsResolved: false}
}

// MakeContractID 生成统一格式的契约 ID。
// 契约是图中的真实节点（KindContract），使用 Resolved 前缀。
// source 参数使用 Contract* 常量（ContractHTTP、ContractGRPC 等）。
func MakeContractID(source, name, method, typeName, pkg string) ToNode {
	return ToNode{
		NodeKind:   KindContract,
		Name:       name,
		Method:     method,
		TypeName:   typeName,
		PkgName:    pkg,
		Source:     source,
		IsResolved: true,
	}
}

// MakeToNodeImport 构建 JS/TS 等语言的未解析导入目标节点。
func MakeToNodeImport(path string, language string, importType string) ToNode {
	return ToNode{NodeKind: KindImport, PkgName: path, Name: path, ImportType: importType, Language: language, IsResolved: false}
}

// MakeToNodeSymbol 构建未解析的普通符号目标节点。
func MakeToNodeSymbol(name string, language string, kind NodeKind) ToNode {
	return ToNode{Name: name, Language: language, NodeKind: kind, IsResolved: false}
}

// MakeToNodeMember 构建未解析的成员调用目标节点。
func MakeToNodeMember(typeName, method, language string) ToNode {
	return ToNode{TypeName: typeName, Method: method, Language: language, NodeKind: KindMethod, IsResolved: false}
}

// MakeToNodeFIELDREAD 构建未解析的字段读取目标（obj.field）。
// 编码：UNRS::[field]::[fieldName]::[]::[-1]::[-1]::[TypeName:receiver]
func MakeToNodeFIELDREAD(receiver, field string) ToNode {
	return ToNode{NodeKind: KindField, Name: field, TypeName: receiver, IsResolved: false}
}

// MakeToNodeFIELDWRITE 构建未解析的字段写入目标（obj.field = val）。
func MakeToNodeFIELDWRITE(receiver, field string) ToNode {
	return ToNode{NodeKind: KindField, Name: field, TypeName: receiver, IsResolved: false}
}

// MakeToNodeINDEXREAD 构建未解析的索引读取目标（obj[key]）。
// TypeName 尾部 "[]" 标记区别于字段访问。
func MakeToNodeINDEXREAD(receiver, key string) ToNode {
	return ToNode{NodeKind: KindField, Name: key, TypeName: receiver + "[]", IsResolved: false}
}

// MakeToNodeINDEXWRITE 构建未解析的索引写入目标（obj[key] = val）。
func MakeToNodeINDEXWRITE(receiver, key string) ToNode {
	return ToNode{NodeKind: KindField, Name: key, TypeName: receiver + "[]", IsResolved: false}
}
