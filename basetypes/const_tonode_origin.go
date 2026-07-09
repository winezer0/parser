package basetypes

import (
	"strings"
)

const (
	OriginLocal = "local" // 本地定义节点
	OriginStd   = "std"   // 标准库来源
	OriginExt   = "ext"   // 外部来源（含 dep 和 ext）
	OriginSys   = "sys"   // 系统底层
	OriginRpc   = "rpc"   // 远程调用来源（gRPC、REST API 等）
	OriginDep   = "dep"   // 多余的类型 需要移除
)

// 向后兼容别名 — 旧代码使用 PrefixTypeXxx，新代码应使用 OriginXxx
const (
// PrefixTypeLocal = OriginLocal
// PrefixTypeStd   = OriginStd
// PrefixTypeExt   = "ext"
// PrefixTypeSys = OriginSys
// PrefixTypeDep =OriginDep
)

// IsStub 判断节点ID是否为存根节点
func IsStub(id string) bool {
	return StubKind(id) != ""
}

// StubKind 从节点 ID 中提取存根类型
func StubKind(id string) string {
	for _, k := range stubKinds {
		if strings.HasPrefix(id, k+"::") {
			return k
		}
	}
	first := strings.Index(id, "::")
	if first < 0 {
		return ""
	}
	rest := id[first+2:]
	for _, k := range stubKinds {
		if strings.HasPrefix(rest, k+"::") {
			return k
		}
	}
	return ""
}

var stubKinds = []string{
	OriginStd,
	OriginExt,
	OriginRpc,
	string(KindBuiltin),
	string(KindModule),
}

// IsStdlibStub 判断节点ID是否为标准库存根节点
func IsStdlibStub(id string) bool { return StubKind(id) == OriginStd }

// IsBuiltinStub 判断节点ID是否为语言内置类型存根节点
func IsBuiltinStub(id string) bool { return StubKind(id) == string(KindBuiltin) }

// IsExternalCallStub 判断节点ID是否为外部服务调用存根节点
func IsExternalCallStub(id string) bool { return StubKind(id) == OriginExt }

// IsModuleStub 判断节点ID是否为外部依赖模块存根节点
func IsModuleStub(id string) bool { return StubKind(id) == string(KindModule) }

// StubRest 获取存根节点ID的后缀内容
func StubRest(id string) string {
	kind := StubKind(id)
	if kind == "" {
		return ""
	}
	prefix := kind + "::"
	if idx := strings.Index(id, prefix); idx >= 0 {
		return id[idx+len(prefix):]
	}
	return ""
}

// StubRepoPrefix 提取存根节点ID中的仓库前缀
func StubRepoPrefix(id string) string {
	kind := StubKind(id)
	if kind == "" {
		return ""
	}
	if strings.HasPrefix(id, kind+"::") {
		return ""
	}
	if idx := strings.Index(id, "::"); idx > 0 {
		return id[:idx]
	}
	return ""
}
