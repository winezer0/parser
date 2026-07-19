// Package builtin 提供语言内置符号检测与 ToNode 生成能力。
// 所有节点 ID 均通过 ToNode{...} 直接构造在运行时统一生成，无硬编码字符串。
//
// 该包维护每种语言的全局内置符号注册表，由每个 data_<lang>.go 文件的 init() 自动填充。
// 所有公开 API 均并发安全。
package builtin

import (
	"sync"

	"github.com/winezer0/parser/basetypes"
)

// BuiltinKind 内置符号分类。
type BuiltinKind string

const (
	BuiltinFunc   BuiltinKind = "func"   // 内置函数（如 append, len）
	BuiltinType   BuiltinKind = "type"   // 内置类型（如 bool, int）
	BuiltinConst  BuiltinKind = "const"  // 内置常量（如 nil, true）
	BuiltinMethod BuiltinKind = "method" // 内置方法（如 slice.append）
)

// langBuiltins 单语言完整内置符号表。
type langBuiltins struct {
	Language string
	Entries  map[string]BuiltinKind // name → kind
}

// registry 全局注册表，按语言名索引。
var (
	registry   = map[string]*langBuiltins{}
	registryMu sync.RWMutex
)

// Register 注册某语言的内置符号表（由 init() 调用）。
// 参数 entries 为符号名到种类的映射，注册后不可变。
func Register(lang string, entries map[string]BuiltinKind) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[lang] = &langBuiltins{
		Language: lang,
		Entries:  entries,
	}
}

// Lookup 查找内置符号，返回其种类及是否找到。
// 参数 lang 为语言名，name 为符号名。
func Lookup(lang, name string) (BuiltinKind, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if lb, ok := registry[lang]; ok {
		kind, ok := lb.Entries[name]
		return kind, ok
	}
	return "", false
}

// IsBuiltin 判断某符号是否为指定语言的内置符号。
// 参数 lang 为语言名，name 为符号名。
func IsBuiltin(lang, name string) bool {
	_, ok := Lookup(lang, name)
	return ok
}

// GetLanguageBuiltins 返回某语言全部内置符号表的副本。
// 参数 lang 为语言名，返回 nil 表示该语言未注册。
func GetLanguageBuiltins(lang string) map[string]BuiltinKind {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if lb, ok := registry[lang]; ok {
		out := make(map[string]BuiltinKind, len(lb.Entries))
		for k, v := range lb.Entries {
			out[k] = v
		}
		return out
	}
	return nil
}

// GetRegisteredLanguages 返回已注册的语言列表。
func GetRegisteredLanguages() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()
	langs := make([]string, 0, len(registry))
	for lang := range registry {
		langs = append(langs, lang)
	}
	return langs
}

// MakeToNode 为内置符号生成对应的 ToNode。
// 委托 basetypes.ToNode{...} 直接构造实现统一 ID 生成。
// 参数 lang 为语言名，name 为符号名。
func MakeToNode(lang, name string) basetypes.ToNode {
	return basetypes.ToNode{NodeKind: basetypes.KindBuiltin, Language: lang, Name: name, IsResolved: true}
}

// MakeToNodeID 生成内置符号的规范化节点 ID 字符串。
// 使用 basetypes.ToNode{...} 直接构造后调用 ToNodeID()。
// 参数 lang 为语言名，name 为符号名。
func MakeToNodeID(lang, name string) string {
	return MakeToNodeIDWithContext(lang, name, nil)
}

// MakeToNodeIDWithContext 生成带 ParserContext 的内置符号节点 ID。
func MakeToNodeIDWithContext(lang, name string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindBuiltin, Language: lang, Name: name, IsResolved: true},
		pc,
	)
}

// LookupAndMakeToNode 查找内置符号并生成其 ToNode。
// 参数 lang 为语言名，name 为符号名。
// 返回 ToNode 及是否找到；未找到时返回零值 ToNode 和 false。
func LookupAndMakeToNode(lang, name string) (basetypes.ToNode, bool) {
	if _, ok := Lookup(lang, name); ok {
		return MakeToNode(lang, name), true
	}
	return basetypes.ToNode{}, false
}
