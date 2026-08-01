//go:build !full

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

// registerLanguages registers all languages for slim build.
func registerLanguages(reg *Registry) {
	registerSlimLanguages(reg)
}

// registerSlimLanguages registers the slim-mode language extractors.
func registerSlimLanguages(reg *Registry) {
	// First priority: commonly used languages.
	reg.Register(golang.NewGoExtractor())
	reg.Register(python.NewPythonExtractor())
	reg.Register(java.NewJavaExtractor())
	reg.Register(typescript.NewTypeScriptExtractor())
	reg.Register(javascript.NewJavaScriptExtractor())

	// Second priority: mainstream languages.
	reg.Register(php.NewPHPExtractor())
	reg.Register(rust.NewRustExtractor())
	reg.Register(kotlin.NewKotlinExtractor())
	reg.Register(csharp.NewCSharpExtractor())
	reg.Register(cpp.NewCppExtractor())
	reg.Register(c_lang.NewCExtractor())

	// MyBatis SQL Mapper
	reg.Register(mybatis.NewMyBatisExtractor())

	// Forest long-tail languages (slim version: vue/svelte/graphql/prisma).
	registerSlimForestLanguages(reg)
}
