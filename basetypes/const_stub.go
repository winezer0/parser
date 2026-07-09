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
)

// PrefixType 旧常量名，保留向后兼容。新代码应使用 Origin。
const (
	PrefixTypeLocal = OriginLocal
	PrefixTypeStd   = OriginStd
	PrefixTypeExt   = "ext"   // 外部包引用
	PrefixTypeDep   = "dep"   // 第三方依赖
	PrefixTypeSys   = OriginSys
)

// StubID 拼接生成标准存根节点 ID，自动携带仓库前缀
// 若运行在传统单仓库服务、无仓库隔离场景，repoPrefix 传空字符串即可
func StubID(repoPrefix, kind string, parts ...string) string {
	var b strings.Builder
	if repoPrefix != "" {
		b.WriteString(repoPrefix)
		b.WriteString("::")
	}
	b.WriteString(kind)
	for _, p := range parts {
		b.WriteString("::")
		b.WriteString(p)
	}
	return b.String()
}

// IsStub 判断一个节点 ID 是否为任意类型的存根节点
// 仅需布尔结果时，该方法比直接调用 StubKind 性能更优
func IsStub(id string) bool {
	return StubKind(id) != ""
}

// StubKind 从节点 ID 中提取存根类型：
// stdlib / builtin / external_call / module
// 若不是合法存根节点，返回空字符串
//
// 兼容两种格式：
//  1. "<类型>::<剩余内容>"        — 旧版格式，无仓库前缀（单仓库）
//  2. "<仓库前缀>::<类型>::<剩余内容>" — 新版格式，带仓库前缀（多仓库）
//
// 匹配规则：在「::」分割的前两个分段中，识别预定义的合法存根类型
func StubKind(id string) string {
	for _, k := range stubKinds {
		// Without repo prefix: "<kind>::..."
		if strings.HasPrefix(id, k+"::") {
			return k
		}
	}
	// With repo prefix: "<repo>::<kind>::..."
	// Find the second "::" segment.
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

// stubKinds 存根类型全集（固定枚举）
// 按实际使用频率排序，让常规场景下的查询循环可提前终止，提升匹配效率
var stubKinds = []string{
	OriginStd,
	OriginExt,
	OriginRpc,
	string(KindBuiltin),
	string(KindModule),
}

// IsStdlibStub 判断节点ID是否为【标准库】类型存根节点
func IsStdlibStub(id string) bool { return StubKind(id) == OriginStd }

// IsBuiltinStub 判断节点ID是否为【语言内置】类型存根节点
func IsBuiltinStub(id string) bool { return StubKind(id) == string(KindBuiltin) }

// IsExternalCallStub 判断节点ID是否为【外部调用】类型存根节点
func IsExternalCallStub(id string) bool { return StubKind(id) == OriginExt }

// IsModuleStub 判断节点ID是否为【外部模块】类型存根节点
func IsModuleStub(id string) bool { return StubKind(id) == string(KindModule) }

// StubRest 获取存根节点ID的后缀内容
// 截取并返回 <仓库前缀>::<类型>:: 或 <类型>:: 之后的剩余部分
// 如果当前ID不是合法存根节点，直接返回空字符串
// 适用于解析标准库等存根的具体符号名称，例如提取 fmt::Errorf 这类业务标识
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
// 若该ID无仓库前缀、或并非合法存根节点，统一返回空字符串
func StubRepoPrefix(id string) string {
	kind := StubKind(id)
	if kind == "" {
		return ""
	}
	// If id starts with the kind directly, there's no repo prefix.
	if strings.HasPrefix(id, kind+"::") {
		return ""
	}
	if idx := strings.Index(id, "::"); idx > 0 {
		return id[:idx]
	}
	return ""
}
