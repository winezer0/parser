package basetypes

// PreParser 提取器可选扩展能力：tree-sitter语法解析前执行源码改写钩子
// 用于抹平干扰语法解析的特殊语法结构（例如C系预编译条件指令会割裂外层声明），且不会丢弃任何源码内容
//
// 实现强制约束：必须严格保持字节偏移与行数完全不变
// 返回的字节切片长度与入参完全一致、所有换行符位置不变，保证后续提取的节点区间、行号、定位逻辑字节级精准；
// 返回nil代表无需改写源码。
//
// 该钩子作为独立、语言无关通用接口，而非各语言内部私有逻辑：
// 任意提取器只需实现该接口即可启用，统一的偏移无损改写逻辑可跨语言复用。
type PreParser interface {
	PreParse(src []byte) []byte
}

// ApplyPreParse 执行前置改写：若提取器实现PreParser接口且钩子返回非nil改写内容，则返回改写后源码；否则原样返回原始源码
// 默认无改写逻辑，提取器按需实现接口即可开启，未实现的提取器行为无任何变更
func ApplyPreParse(e Extractor, src []byte) []byte {
	if parser, ok := e.(PreParser); ok {
		if rewritten := parser.PreParse(src); rewritten != nil {
			return rewritten
		}
	}
	return src
}
