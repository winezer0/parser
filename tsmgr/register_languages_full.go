//go:build !slim

package tsmgr

import (
	"github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/mybatis"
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
	// 第一优先级：常用语言（已迁移到独立包）
	reg.Register(golang.NewGoExtractor())
	reg.Register(python.NewPythonExtractor())
	reg.Register(java.NewJavaExtractor())
	reg.Register(typescript.NewTypeScriptExtractor())
	reg.Register(javascript.NewJavaScriptExtractor())

	// 第二优先级：主流语言（已迁移到独立包）
	reg.Register(php.NewPHPExtractor())
	reg.Register(rust.NewRustExtractor())
	reg.Register(kotlin.NewKotlinExtractor())
	reg.Register(csharp.NewCSharpExtractor())
	reg.Register(cpp.NewCppExtractor())
	reg.Register(c_lang.NewCExtractor())

	// MyBatis SQL Mapper
	reg.Register(mybatis.NewMyBatisExtractor())

	// Forest 长尾语言（510+种）
	registerForestLanguages(reg)
}
