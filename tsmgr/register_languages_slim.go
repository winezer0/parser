//go:build !full

package tsmgr

import (
	"github.com/winezer0/parser/basetypes"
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
	"github.com/winezer0/parser/pipeline"
)

// registerLanguages registers the 12 semantic extractors supported by slim build.
func registerLanguages(reg *Registry, options *pipeline.ExtractOptions) error {
	return registerSlimLanguages(reg, options)
}

// registerSlimLanguages registers the current slim-mode semantic extractor set.
func registerSlimLanguages(reg *Registry, options *pipeline.ExtractOptions) error {
	// First priority: commonly used languages.
	extractors := []basetypes.Extractor{
		golang.NewGoExtractor(),
		python.NewPythonExtractor(),
		java.NewJavaExtractor(),
		typescript.NewTypeScriptExtractor(),
		javascript.NewJavaScriptExtractor(),
		php.NewPHPExtractor(),
		rust.NewRustExtractor(),
		kotlin.NewKotlinExtractor(),
		csharp.NewCSharpExtractor(),
		cpp.NewCppExtractor(),
		c_lang.NewCExtractor(),
		mybatis.NewMyBatisExtractor(),
	}
	for _, extractor := range extractors {
		if err := reg.registerWithOptions(extractor, options, false); err != nil {
			return err
		}
	}
	return nil
}
