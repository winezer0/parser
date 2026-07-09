package basetypes

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

// CalcNodeUID 计算节点基于源码位置的不变哈希标识
// 拼接串：filePath::startLine::startCol::name
// 用于跨仓库关联、去重、缓存 key 等场景。
//
// 与 ID 的区别：
//   - 不包含 Kind → 节点类型重分类时 UID 不变
//   - 不包含 RepoPrefix → 同一源码在不同仓库中产生相同 UID
//
// 如需包含仓库前缀的完整唯一标识，使用 CalcRepoNodeUID()。
func (n *Node) CalcNodeUID() string {
	if n.UID != "" {
		return n.UID
	}
	src := fmt.Sprintf("%s::%d::%d::%s",
		n.FilePath, n.StartLine, n.StartCol, n.Name)
	sum := md5.Sum([]byte(src))
	n.UID = hex.EncodeToString(sum[:])
	return n.UID
}

// CalcRepoNodeUID 计算包含仓库前缀的全局唯一哈希标识
// 拼接串：repoPrefix::filePath::startLine::startCol::name
// 在跨仓库场景需要确保 UID 绝对不冲突时使用。
// 注意：在提取阶段（RepoPrefix 为空时），此方法退化为 CalcNodeUID()。
func (n *Node) CalcRepoNodeUID() string {
	if n.RepoPrefix == "" {
		return n.CalcNodeUID()
	}
	src := fmt.Sprintf("%s::%s::%d::%d::%s",
		n.RepoPrefix, n.FilePath, n.StartLine, n.StartCol, n.Name)
	sum := md5.Sum([]byte(src))
	return hex.EncodeToString(sum[:])
}
