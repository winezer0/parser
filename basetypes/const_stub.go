package basetypes

import (
	"strings"
)

// 存根节点（Stub-node）命名标识规范
//
// 存根（stub）是由**解析器**生成的占位节点：
// 索引器在当前代码仓库的源码中识别到了某个符号引用，但该符号并未在本仓库中定义；
// 例如：标准库调用、语言内置语法、外部模块导入等。
// 引入存根节点后，代码图可以统一管理「外部目标节点」与「本仓库自有节点」之间的关联边，保证图结构规则一致。

// 所有存根节点统一格式：
// 	<仓库前缀>::<类型>::<自定义内容>
//
// 各字段说明：
// 	repoPrefix — 所属仓库前缀，对应索引器配置项 Indexer.RepoPrefix。
//	             仅在非多仓库场景、传统单仓库服务中允许为空。
//	kind       — 存根类型，固定取值：stdlib、builtin、external_call、module。
//	rest       — 类型专属内容，根据不同存根类型填写具体路径/名称；
//	             示例：标准库 fmt::Errorf
//
// 为何要按仓库区分存根节点？
// 不同仓库可能绑定不同版本的语言 SDK，导致同名标准库符号语义存在差异。
// 例如 Go 1.21 中的 min 是语言内置函数，而 Go 1.20 中并非内置。
// 如果使用全局统一标识 builtin::go::min，会混淆不同语义的同名符号，最终生成错误的跨仓库关联边。
// 加上仓库前缀可将其拆分为相互独立的节点；后续若工作区识别到多仓库 SDK 版本一致，
// 可通过「等价关联边」将同源符号合并关联。

// PrefixType 前缀类型常量，标识节点来源
// 同一目标节点，不同调用链路可拥有不同PrefixType，归属Edge而非Node/ToNode
// 示例：本地代码调用标准库fmt → PrefixTypeStd；本地代码调用内部私有仓库包 → PrefixTypeExt
const (
	PrefixTypeLocal = "local" // 当前工作空间/仓库内本地定义节点，示例：本仓库内部函数调用
	PrefixTypeExt   = "ext"   // 内部私有依赖包节点，示例：公司内部私有模块、私有Git仓库依赖
	PrefixTypeStd   = "std"   // 语言标准库内置节点，示例：go fmt、java.lang、python builtins
	PrefixTypeSys   = "sys"   // 系统底层调用节点，示例：操作系统API、socket、文件系统底层调用
	PrefixTypeDep   = "dep"   // 第三方开源依赖包节点，示例：github.com/gin-gonic/gin、npm lodash
)

// StubKind 存根节点虚拟类型常量
// 存根节点：本仓库源码内仅存在引用，但找不到定义，生成虚拟节点保证图谱边完整
const (
	StubKindStdlib       = "stdlib"        // 标准库存根，示例：调用fmt.Println但不解析标准库源码
	StubKindBuiltin      = "builtin"       // 语言内置关键字/函数存根，示例：python print、go len()
	StubKindExternalCall = "external_call" // 外部服务调用存根，示例：调用跨仓库微服务GRPC、第三方OpenAPI接口
	StubKindModule       = "module"        // 外部依赖模块存根，示例：引入第三方开源包但未加载对应源码
)

// 解析器路由前缀常量（不含 ::，使用时通过 PrefixOf 或手动拼接）
// 这些是解析器内部路由命名约定，与 StubKind 概念独立。
// 当前缀值与 StubKind 相同时（如 stdlib），应直接使用 StubKind。
const (
	PrefixDep      = "dep"      // Go 依赖模块路由前缀
	PrefixExternal = "external" // 外部包路由前缀
	PrefixExtShort = "ext"      // 外部短前缀（SCIP 富化使用）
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
	StubKindStdlib,
	StubKindExternalCall,
	StubKindBuiltin,
	StubKindModule,
}

// IsStdlibStub 判断节点ID是否为【标准库】类型存根节点
func IsStdlibStub(id string) bool { return StubKind(id) == StubKindStdlib }

// IsBuiltinStub 判断节点ID是否为【语言内置】类型存根节点
func IsBuiltinStub(id string) bool { return StubKind(id) == StubKindBuiltin }

// IsExternalCallStub 判断节点ID是否为【外部调用】类型存根节点
func IsExternalCallStub(id string) bool { return StubKind(id) == StubKindExternalCall }

// IsModuleStub 判断节点ID是否为【外部模块】类型存根节点
func IsModuleStub(id string) bool { return StubKind(id) == StubKindModule }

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
