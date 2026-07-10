package rust

import (
	"path"
	"strings"
)

// deriveRustPkgName 从文件路径推导包名（目录路径转点分表示）
// TODO 后续从 Cargo.toml 提取 crate 名替代文件路径推导
func deriveRustPkgName(filePath string) string {
	dir := path.Dir(filePath)
	if dir == "." {
		return ""
	}
	return strings.ReplaceAll(dir, "/", ".")
}
