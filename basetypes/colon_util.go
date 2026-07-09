package basetypes

// PrefixOf 返回完整前缀字符串（带 ::）。
// 适用于 StubKind 和路由前缀常量。
func PrefixOf(kind string) string { return kind + "::" }
