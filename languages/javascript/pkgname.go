package javascript

import (
	"path/filepath"
	"strings"
)

// deriveJSPkgName 从文件路径推导包名（目录路径转点分表示）
// TODO 后续从 package.json 提取模块名替代文件路径推导
func deriveJSPkgName(filePath string) string {
	dir := filepath.Dir(filePath)
	if dir == "." || dir == "/" || dir == "" {
		return ""
	}
	dir = strings.TrimPrefix(dir, "./")
	dir = strings.TrimPrefix(dir, "/")
	return strings.ReplaceAll(filepath.ToSlash(dir), "/", ".")
}
