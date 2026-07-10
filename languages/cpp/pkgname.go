package cpp

import (
	"github.com/winezer0/parser/tsitter"
)

// findOutermostCppNamespace 查找 C++ 文件中最外层命名空间名
// C++ 的命名空间是代码级的包标识，但并非所有 C++ 代码都有 namespace 声明。
// 没有 namespace 时返回空字符串，由 prefixer 兜底填充 indexer 配置的包名。
// TODO 后续可以考虑处理嵌套 namespace 的全路径
func findOutermostCppNamespace(root *tsitter.Node, src []byte) string {
	if root == nil {
		return ""
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "namespace_definition" {
			nameNode := child.ChildByFieldName("name")
			if nameNode != nil {
				return nameNode.Content(src)
			}
			return ""
		}
	}
	return ""
}
