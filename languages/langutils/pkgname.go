package langutils

import (
	"path/filepath"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// DerivePackageName unified package name derivation
// Choose a strategy based on language features:
// - With AST package/namespace declaration (Go/PHP/Java/Kotlin/C#/C++): extract from AST
// - Without package declaration (TypeScript/JavaScript/Rust/Python): infer directory hierarchy from file path
// - Without package concept (C): return empty string
//
// All languages ​​call this function uniformly to eliminate duplicate logic implemented by each language.
// Python’s special processing: __init__.py returns the directory name, non-__init__.py only uses the directory path (without file name),
// Consistent with other file-path deduction languages.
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
		// C/Ruby/Swift/Others: No package concept or not dealt with yet
		return ""
	}
}

// FillPkgNames is the node supplementary package name of all empty PkgName/QualName in the extraction results.
// Replaces duplicate post-processing loops in Go and C++ handler.go.
func FillPkgNames(em *tsemitter.NodeEmitter) {
	if em.PkgName == "" {
		return
	}
	for _, n := range em.Result.Nodes {
		if n.SystemLayer != basetypes.SystemLayerNone {
			continue
		}
		if n.PkgName == "" {
			n.PkgName = em.PkgName
		}
		if n.QualName == "" {
			n.UpdateQualName(n.Name, n.Kind)
		}
	}
}

// deriveGoPackage extracts the package name from the Go AST's package_clause
// package_clause: 'package' identifier (the identifier is the first named child node)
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

// derivePHPPackage extracts the namespace from the PHP AST's namespace_definition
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

// deriveJavaPackage extracts the package name from the Java AST's package_declaration
// Java package names use scoped_identifier (com.example) or identifier (simple case)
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

// deriveKotlinPackage extracts the package name from the Kotlin AST's package_header
// In the tree-sitter-kotlin syntax, the package statement corresponds to the package_header node.
// The package name is in its identifier child node.
func deriveKotlinPackage(root *sitter.Node, src []byte) string {
	n := int(root.NamedChildCount())
	for i := 0; i < n; i++ {
		child := root.NamedChild(i)
		if child.Type() == "package_header" {
			// package_header → identifier is the first named child node
			if child.NamedChildCount() > 0 {
				return strings.TrimSpace(child.NamedChild(0).Content(src))
			}
		}
	}
	return ""
}

// deriveCSharpPackage extracts the namespace from the namespace_declaration of the C# AST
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

// deriveCppPackage extracts the outermost namespace from the namespace_definition of the C++ AST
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

// derivePythonPackage derives the Python package name from the file path
// Python has no package declaration, and the package path is determined by the file directory structure.
// __init__.py returns the package path of the directory where it is located. Non-__init__.py only uses the directory path (without the file name).
func derivePythonPackage(filePath string) string {
	base := filepath.Base(filePath)
	if base == "__init__.py" {
		return dirToPackage(filepath.Dir(filePath))
	}
	return derivePackageFromPath(filePath)
}

// dirToPackage Converts a directory path to a dot-separated package name
// Uniform handling of Unix (/) and Windows (\) path separators.
func dirToPackage(dir string) string {
	if dir == "." || dir == "" {
		return ""
	}
	// Remove leading ./, /, \ (cross-platform)
	dir = strings.TrimPrefix(dir, "./")
	dir = strings.TrimLeft(dir, "/")
	dir = strings.TrimLeft(dir, "\\")
	// Uniformly replace the delimiter with .
	dir = strings.ReplaceAll(dir, "/", ".")
	dir = strings.ReplaceAll(dir, "\\", ".")
	return dir
}

// derivePackageFromPath derives package names from file paths (directory → dot-separated)
// For use by TypeScript/JavaScript/Rust/Python, filepath.Dir is used uniformly.
func derivePackageFromPath(filePath string) string {
	return dirToPackage(filepath.Dir(filePath))
}
