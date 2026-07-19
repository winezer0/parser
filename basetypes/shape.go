package basetypes

// Shape 描述类型的字段级外部可见结构
// parser 层在遍历类型定义时构建此结构，存入类型节点的 Meta[MetaShape]
// 下游 (contracts validate 等) 直接从图节点读取，无需重新解析源码
type Shape struct {
	// Kind 是定义类型的语法形式："struct" (Go), "interface"|"type" (TS), "class" (Python/Java)
	Kind   string       `json:"kind"`
	Fields []ShapeField `json:"fields"`
}

// ShapeField 描述类型中的一个字段/属性
type ShapeField struct {
	// Name 是字段声明名（Go struct field name, TS property name）
	Name string `json:"name"`
	// Type 是字段类型表达式文本 ("string", "int64", "[]User", "Profile")
	Type string `json:"type"`
	// JSONTag 是序列化名 (Go json:"..." tag, Java @JsonProperty, proto json_name)
	JSONTag string `json:"json_tag,omitempty"`
	// Required 为 true 时字段必须在序列化输出中出现
	Required bool `json:"required"`
	// Repeated 为 true 时字段是列表/数组/切片类型
	Repeated bool `json:"repeated,omitempty"`
	// Comment 是字段的行内文档注释（最多 120 字符）
	Comment string `json:"comment,omitempty"`
}
