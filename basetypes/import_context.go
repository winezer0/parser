package basetypes

// ApplyImportContext 将 parser 上下文应用到 import 路径与来源。
//
// 入参说明：
//   - importPath 是语言解析器提取出的 import 路径。
//   - source 是语言启发式得到的 basetypes.Source*。
//
// 返回值说明：返回规范化后的 import 路径和最终 Source。显式上下文命中优先于语言启发式。
func (e *NodeEmitter) ApplyImportContext(importPath, source string) (string, string) {
	source = NormalizeImportSource(source)
	if e == nil || e.Context == nil {
		return importPath, source
	}
	if ctxSource, ok := e.Context.LookupImportSource(importPath); ok {
		return e.Context.NormalizeImportPath(importPath), ctxSource
	}
	normalized := e.Context.NormalizeImportPath(importPath)
	if ctxSource, ok := e.Context.LookupImportSource(normalized); ok {
		return normalized, ctxSource
	}
	return normalized, source
}
