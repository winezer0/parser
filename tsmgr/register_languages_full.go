//go:build !slim

package tsmgr

import (
	"github.com/winezer0/parser/direct/mybatis"
	"github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
)

// registerLanguages registers all languages for full build.
// This function is called by RegisterAll() in register.go.
func registerLanguages(reg *Registry) {
	registerFullLanguages(reg)
}

func registerFullLanguages(reg *Registry) {
	// First priority: commonly used languages (migrated to standalone packages).
	reg.Register(golang.NewGoExtractor())
	reg.Register(python.NewPythonExtractor())
	reg.Register(java.NewJavaExtractor())
	reg.Register(typescript.NewTypeScriptExtractor())
	reg.Register(javascript.NewJavaScriptExtractor())

	// Second priority: mainstream languages (migrated to standalone packages).
	reg.Register(php.NewPHPExtractor())
	reg.Register(rust.NewRustExtractor())
	reg.Register(kotlin.NewKotlinExtractor())
	reg.Register(csharp.NewCSharpExtractor())
	reg.Register(cpp.NewCppExtractor())
	reg.Register(c_lang.NewCExtractor())

	// MyBatis SQL Mapper
	reg.Register(mybatis.NewMyBatisExtractor())

	// Forest long-tail languages (510+ languages).
	registerForestLanguages(reg)
}
