package typescript

import (
	"path/filepath"
	"strings"
)

// deriveTSPkgName 从文件路径推导包名（目录路径转点分表示）
func deriveTSPkgName(filePath string) string {
	dir := filepath.Dir(filePath)
	if dir == "." || dir == "/" || dir == "" {
		return ""
	}
	dir = strings.TrimPrefix(dir, "./")
	dir = strings.TrimPrefix(dir, "/")
	return strings.ReplaceAll(filepath.ToSlash(dir), "/", ".")
}
