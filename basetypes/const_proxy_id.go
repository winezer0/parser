package basetypes

import (
	"strings"
)

// TODO 理解并优化ProxyID的命名规则，符合统一化命名方案
// proxyIDPrefix 代理节点ID的来源命名空间前缀标识
const proxyIDPrefix = "remote:"

// proxyIDSep 分隔符，用于区分来源标识段与远端原始节点ID
const proxyIDSep = "~"

// ProxyNodeID 拼接生成带来源命名空间的远端符号代理节点ID
// 该格式可确保：即便多个服务进程共用相同仓库前缀，远端代理节点ID也绝不会与本地节点ID重名冲突
// 完整格式示例：remote:<服务标识>~<远端仓库前缀>/<文件路径>::<符号名>
// repo prefix: "remote:<slug>~<remoteRepoPrefix>/<file>::<sym>".
func ProxyNodeID(slug, remoteID string) string {
	return proxyIDPrefix + slug + proxyIDSep + remoteID
}

// IsProxyID 报告 id 是否为一个源命名空间的代理 ID。
func IsProxyID(id string) bool {
	if !strings.HasPrefix(id, proxyIDPrefix) {
		return false
	}
	return strings.Contains(id[len(proxyIDPrefix):], proxyIDSep)
}

// ProxyOriginSlug 返回代理 ID 的 <slug>，如果该 ID 不是代理 ID，则返回空字符串。
func ProxyOriginSlug(id string) string {
	if !strings.HasPrefix(id, proxyIDPrefix) {
		return ""
	}
	rest := id[len(proxyIDPrefix):]
	i := strings.Index(rest, proxyIDSep)
	if i < 0 {
		return ""
	}
	return rest[:i]
}

// ProxyRemoteID 返回远程节点的原生 ID，以代理 ID 的形式编码，如果 ID 不是代理 ID，则返回 ""。
func ProxyRemoteID(id string) string {
	if !strings.HasPrefix(id, proxyIDPrefix) {
		return ""
	}
	rest := id[len(proxyIDPrefix):]
	i := strings.Index(rest, proxyIDSep)
	if i < 0 {
		return ""
	}
	return rest[i+len(proxyIDSep):]
}

// IsProxyNode 判断当前节点是否为跨服务代理边节点
// 该判断依据节点结构体字段实现，而非节点ID格式；
// 与 IsExternalOrigin（判断标准库/内置/外部模块存根节点）逻辑相互独立。
// 代理节点归属 remote:<slug>~ 来源命名空间，存根节点识别逻辑无法识别此类节点。
// 代理节点不参与图统计、BM25检索、社区聚类、各类分析器运算，也不会持久化到持久化存储。
func IsProxyNode(n *Node) bool {
	return n != nil && n.Stub && n.Origin != ""
}
