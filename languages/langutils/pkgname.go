package langutils

import (
	"path/filepath"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// DerivePackageName 统一包名推导
// 根据语言特性选择策略：
//   - 有 AST package/namespace 声明的（Go/PHP/Java/Kotlin/C#/C++）：从 AST 提取
//   - 无包声明的（TypeScript/JavaScript/Rust/Python）：从文件路径推导目录层级
//   - 无包概念的（C）：返回空字符串
//
// 所有语言统一调用此函数，消除各语言各自实现的重复逻辑。
// Python 的特殊处理：__init__.py 返回所在目录名，非 __init__.py 仅用目录路径（不含文件名），
// 与其他 file-path 推导语言保持一致。
func DerivePackageName(filePath string, language string, root *sitter.Node, src []byte) string {
	switch language {
	case basetypes.LanguageGo:
		return deriveGoPackage(root, src)
	case basetypes.LanguagePHP:
		return derivePHPPackage(root, src)
	case basetypes.LanguageJava:
		return deriveJavaPackage(root, src)
	case basetypes.LanguageKotlin:
		return deriveKotlinPackage(root, src)
	case basetypes.LanguageCSharp:
		return deriveCSharpPackage(root, src)
	case basetypes.LanguageCpp:
		return deriveCppPackage(root, src)
	case basetypes.LanguagePython:
		return derivePythonPackage(filePath)
	case basetypes.LanguageTypeScript,
		basetypes.LanguageJavaScript,
		basetypes.LanguageRust:
		return derivePackageFromPath(filePath)
	default:
		// C / Ruby / Swift / 其他：无包概念或暂不处理
		return ""
	}
}

// FillPkgNames 为提取结果中所有空 PkgName/QualName 的节点补充包名
// 替代 Go 和 C++ handler.go 中重复的后处理循环。
func FillPkgNames(em *basetypes.NodeEmitter) {
	if em.PkgName == "" {
		return
	}
	for _, n := range em.Result.Nodes {
		if n.PkgName == "" {
			n.PkgName = em.PkgName
		}
		if n.QualName == "" {
			n.UpdateQualName(n.Name, n.Kind)
		}
	}
}

// deriveGoPackage 从 Go AST 的 package_clause 提取包名
// package_clause: 'package' identifier （标识符是第一个命名子节点）
func deriveGoPackage(root *sitter.Node, src []byte) string {
	n := int(root.NamedChildCount())
	for i := 0; i < n; i++ {
		child := root.NamedChild(i)
		if child.Type() == "package_clause" && child.NamedChildCount() > 0 {
			return child.NamedChild(0).Content(src)
		}
	}
	return ""
}

// derivePHPPackage 从 PHP AST 的 namespace_definition 提取命名空间
func derivePHPPackage(root *sitter.Node, src []byte) string {
	n := int(root.NamedChildCount())
	for i := 0; i < n; i++ {
		child := root.NamedChild(i)
		if child.Type() == "namespace_definition" {
			if name := child.ChildByFieldName("name"); name != nil {
				return name.Content(src)
			}
		}
	}
	return ""
}

// deriveJavaPackage 从 Java AST 的 package_declaration 提取包名
// Java 包名使用 scoped_identifier（com.example）或 identifier（简单情况）
func deriveJavaPackage(root *sitter.Node, src []byte) string {
	n := int(root.NamedChildCount())
	for i := 0; i < n; i++ {
		child := root.NamedChild(i)
		if child.Type() == "package_declaration" {
			m := int(child.NamedChildCount())
			for j := 0; j < m; j++ {
				grand := child.NamedChild(j)
				typ := grand.Type()
				if typ == "scoped_identifier" || typ == "identifier" {
					return strings.TrimSpace(grand.Content(src))
				}
			}
		}
	}
	return ""
}

// deriveKotlinPackage 从 Kotlin AST 的 package_header 提取包名
// tree-sitter-kotlin 语法中 package 声明对应 package_header 节点，
// 包名在其 identifier 子节点中。
func deriveKotlinPackage(root *sitter.Node, src []byte) string {
	n := int(root.NamedChildCount())
	for i := 0; i < n; i++ {
		child := root.NamedChild(i)
		if child.Type() == "package_header" {
			// package_header → identifier 是第一个命名子节点
			if child.NamedChildCount() > 0 {
				return strings.TrimSpace(child.NamedChild(0).Content(src))
			}
		}
	}
	return ""
}

// deriveCSharpPackage 从 C# AST 的 namespace_declaration 提取命名空间
func deriveCSharpPackage(root *sitter.Node, src []byte) string {
	n := int(root.NamedChildCount())
	for i := 0; i < n; i++ {
		child := root.NamedChild(i)
		if child.Type() == "namespace_declaration" {
			if name := child.ChildByFieldName("name"); name != nil {
				return name.Content(src)
			}
		}
	}
	return ""
}

// deriveCppPackage 从 C++ AST 的 namespace_definition 提取最外层命名空间
func deriveCppPackage(root *sitter.Node, src []byte) string {
	n := int(root.NamedChildCount())
	for i := 0; i < n; i++ {
		child := root.NamedChild(i)
		if child.Type() == "namespace_definition" {
			if name := child.ChildByFieldName("name"); name != nil {
				return name.Content(src)
			}
		}
	}
	return ""
}

// derivePythonPackage 从文件路径推导 Python 包名
// Python 无包声明，包路径由文件目录结构决定。
// __init__.py 返回所在目录的包路径，非 __init__.py 仅用目录路径（不含文件名）。
func derivePythonPackage(filePath string) string {
	base := filepath.Base(filePath)
	if base == "__init__.py" {
		return dirToPackage(filepath.Dir(filePath))
	}
	return derivePackageFromPath(filePath)
}

// dirToPackage 将目录路径转换为点号分隔的包名
// 统一处理 Unix（/）和 Windows（\）路径分隔符。
func dirToPackage(dir string) string {
	if dir == "." || dir == "" {
		return ""
	}
	// 去掉前导 ./、/、\（跨平台）
	dir = strings.TrimPrefix(dir, "./")
	dir = strings.TrimLeft(dir, "/")
	dir = strings.TrimLeft(dir, "\\")
	// 统一替换分隔符为 .
	dir = strings.ReplaceAll(dir, "/", ".")
	dir = strings.ReplaceAll(dir, "\\", ".")
	return dir
}

// derivePackageFromPath 从文件路径推导包名（目录 → 点号分隔）
// 供 TypeScript/JavaScript/Rust/Python 使用，统一使用 filepath.Dir。
func derivePackageFromPath(filePath string) string {
	return dirToPackage(filepath.Dir(filePath))
}
