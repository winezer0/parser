package basetypes

// PrefixOf 返回完整前缀字符串（带 ::）。
func PrefixOf(kind string) string { return kind + "::" }
