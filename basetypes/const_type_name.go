package basetypes

// TypeNameAny 类型约束无法精确解析时的兜底类型名
// 用于所有语言泛型参数的 typed_as 边，当约束无法提取规范名时回退为此值
// 与 Go 内置类型 "any"（interface{} 的别名）语义一致
const TypeNameAny = "any"
