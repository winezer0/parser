package basetypes

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

// BuildNodeID 构造节点 ID，统一通过 ToNode 方法生成
func BuildNodeID(filePath string, startLine, startCol int, kind NodeKind, name string) NodeString {
	return ToNode{
		FilePath: filePath, Name: name, NodeKind: kind,
		StartLine: startLine, StartCol: startCol,
		IsResolved: true,
	}.ToNodeID()
}

// BuildParamNodeID 参数专用 ID
func BuildParamNodeID(filePath string, paramLine, paramCol int, paramName, methodName string, pos int) NodeString {
	return ToNode{
		FilePath: filePath, Name: paramName, NodeKind: KindParam,
		Method: methodName, StartLine: paramLine, StartCol: paramCol,
		PosIndex: pos, IsResolved: true,
	}.ToNodeParamID(methodName, pos)
}

// BuildID 从 Node 自身字段生成 ID
func (n *Node) BuildID() NodeString {
	return BuildNodeID(n.FilePath, n.StartLine, n.StartCol, n.Kind, n.Name)
}

// CalcNodeUID 计算节点全局唯一哈希标识
// 拼接串：RepoPrefix::filePath::startLine::startCol::name
// 用于去重、分片、缓存 key
// 注意：不包含 Kind，因为 filePath+startLine+startCol+name 已唯一确定源码位置，
// 去掉 Kind 可使 UID 在节点类型重分类时保持稳定，且与 ToNode 侧兼容。
func (n *Node) CalcNodeUID() string {
	src := fmt.Sprintf("%s::%s::%d::%d::%s",
		n.RepoPrefix, n.FilePath, n.StartLine, n.StartCol, n.Name)
	sum := md5.Sum([]byte(src))
	return hex.EncodeToString(sum[:])
}

// ParseNodeID 解析节点 ID，委托给 ParseToNode
// 返回 filePath, kind, name, startLine, startCol
// 仅当 ToNode.IsResolved=true 时有意义
func ParseNodeID(id NodeString) (filePath, kind, name string, startLine, startCol int) {
	tn := ParseToNode(id)
	if !tn.IsResolved {
		return
	}
	filePath = tn.FilePath
	kind = string(tn.NodeKind)
	name = tn.Name
	startLine = tn.StartLine
	startCol = tn.StartCol
	return
}
