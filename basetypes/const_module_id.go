package basetypes

// TODO 理解并优化 ModuleNodeID 的命名规则，符合统一化命名方案
// ModuleNodeID 生成模块节点的标准唯一标识
// 统一使用 module:: 作为前缀，专门用于标识公共外部依赖节点。
// 标识中会包含版本信息，例如不同仓库分别依赖 lodash@3 与 lodash@4 时，
// 会生成两个独立节点，便于后续开展版本差异相关查询分析。
func ModuleNodeID(ecosystem, path, version string) string {
	id := "module::" + ecosystem + ":" + path
	if version != "" {
		id += "@" + version
	}
	return id
}
