package basetypes

// compat_keys.go 中的兼容函数和常量集合
// 以下为过渡期兼容层，供旧版调用方使用

// KeyOf 向后兼容 EdgeKeyOf
func KeyOf(e *Edge) EdgeKey { return EdgeKeyOf(e) }

// DefaultOriginFor 根据关联类型返回默认解析来源
func DefaultOriginFor(kind EdgeKind, _ ...any) string {
	switch kind {
	case EdgeCalls, EdgeReferences, EdgeReads, EdgeWrites,
		EdgeTypedAs, EdgeReturns, EdgeInstantiates,
		EdgeImplements, EdgeExtends, EdgeComposes:
		return OriginASTResolved
	default:
		return OriginASTInferred
	}
}

// ResolvedBy 返回与解析来源对应的更高可信度来源（升级路径）
func ResolvedBy(origin string) string {
	switch origin {
	case OriginASTInferred, OriginASTResolved:
		return OriginASTResolved
	default:
		return origin
	}
}

// StubKindBuiltin 向后兼容：builtin 存根类型
const StubKindBuiltin = string(KindBuiltin)

// StubKindModule 向后兼容：module 存根类型
const StubKindModule = string(KindModule)

// StubKindStdlib 向后兼容：stdlib 存根类型
const StubKindStdlib = OriginStd

// StubID 向后兼容：生成存根节点 ID（使用新统一格式）
func StubID(repoPrefix, kind string, parts ...string) string {
	// 兼容旧版调用，映射到 ToNode 格式
	var tn ToNode
	tn.RepoPrefix = repoPrefix
	tn.IsResolved = true

	switch {
	case kind == string(KindBuiltin):
		tn.Origin = OriginStd
		tn.NodeKind = KindBuiltin
		if len(parts) >= 3 {
			tn.Language = parts[0]  // lang
			tn.Package = parts[1]   // category (type/const)
			tn.Name = parts[2]      // methodName
		} else if len(parts) >= 2 {
			tn.Language = parts[0]  // lang
			tn.Name = parts[1]      // name
		} else if len(parts) >= 1 {
			tn.Name = parts[0]
		}
	case kind == OriginStd:
		tn.Origin = OriginStd
		tn.NodeKind = KindFunction
		tn.Language = "go"
		if len(parts) >= 2 {
			tn.Package = parts[0]   // importPath
			tn.Name = parts[1]      // symbol
		} else if len(parts) >= 1 {
			tn.Name = parts[0]
		}
	case kind == string(KindModule):
		tn.Origin = OriginExt
		tn.NodeKind = KindModule
		if len(parts) >= 1 {
			tn.Name = parts[0]
			tn.Package = parts[0]
		}
	default:
		tn.NodeKind = KindModule
		if len(parts) >= 1 {
			tn.Name = parts[0]
		}
	}
	return tn.ToString()
}

// StubRepoPrefix 向后兼容：提取存根节点的仓库前缀
func StubRepoPrefix(id string) string {
	tn := ParseUnifiedNodeID(id)
	return tn.RepoPrefix
}
