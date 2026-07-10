package basetypes

import "strings"

const (
	OriginLocal = "local" // 本地定义节点
	OriginStd   = "std"   // 标准库来源
	OriginExt   = "ext"   // 外部来源（含 dep 和 ext）
	OriginRpc   = "rpc"   // 远程调用来源（gRPC、REST API 等）
	OriginSys   = "sys"   // 系统底层
	OriginDep   = "dep"   // 多余的类型 需要移除
)

// IsExternalOrigin 判断节点ID是否为存根节点
//
// 存根节点（stub node）是本仓库源码中仅存在引用、但找不到定义的符号的占位节点。
// 例如调用 fmt.Println 但未索引 Go 标准库源码时，会为它生成一个存根节点。
//
// 在新统一格式中，存根节点通过 Origin 字段标识：
//   - OriginStd / OriginExt / OriginSys / OriginRpc → 是存根
//   - OriginLocal → 本地定义，不是存根
//   - 无 Origin 字段 → 不是存根
func IsExternalOrigin(id string) bool {
	if tn := ParseUnifiedNodeID(id); tn.Origin != "" {
		return tn.Origin != OriginLocal
	}
	// 旧格式过渡兼容
	return strings.HasPrefix(id, "ext::") || strings.HasPrefix(id, "external::") ||
		strings.HasPrefix(id, "dep::") || strings.HasPrefix(id, "stdlib::")
}

// IsStdlibOrigin 判断节点ID是否为标准库存根节点
func IsStdlibOrigin(id string) bool {
	tn := ParseUnifiedNodeID(id)
	if tn.Origin == "" {
		return false
	}
	return tn.Origin == OriginStd
}

// OriginStubRest 获取存根节点ID的后缀内容
func OriginStubRest(id string) string {
	if tn := ParseUnifiedNodeID(id); tn.Origin != "" {
		if tn.Package != "" && tn.Name != "" {
			return tn.Package + "::" + tn.Name
		}
		if tn.Name != "" {
			return tn.Name
		}
		return tn.Package
	}
	// 旧格式过渡兼容：剥离已知存根前缀 //TODO 移除旧的格式支持
	for _, prefix := range []string{"stdlib::", "dep::", "ext::", "external::"} {
		if after, ok := strings.CutPrefix(id, prefix); ok {
			return after
		}
	}
	return ""
}

// IsStub 向后兼容旧版调用，等价于 IsExternalOrigin
func IsStub(id string) bool { return IsExternalOrigin(id) }

// IsStdlibStub 向后兼容旧版调用，等价于 IsStdlibOrigin
func IsStdlibStub(id string) bool { return IsStdlibOrigin(id) }

// StubRest 向后兼容旧版调用，等价于 OriginStubRest
func StubRest(id string) string { return OriginStubRest(id) }
