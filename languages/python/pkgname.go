package python

import (
	"path/filepath"
	"strings"
)

// pythonPackageName 从文件路径推导 Python 模块名
// Python 没有 package 声明，模块名由文件路径决定。
// TODO 后续通过查找 __init__.py 链确定完整模块路径
func pythonPackageName(filePath string) string {
	ext := filepath.Ext(filePath)
	base := strings.TrimSuffix(filepath.Base(filePath), ext)
	dir := filepath.Dir(filePath)
	if base == "__init__" {
		base = filepath.Base(dir)
		dir = filepath.Dir(dir)
	}
	if dir == "." || dir == "/" || dir == "" {
		return base
	}
	rel := strings.ReplaceAll(dir, string(filepath.Separator), ".")
	return rel + "." + base
}
