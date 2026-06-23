// Package csharp re-exports the tree-sitter-c-sharp grammar.
package csharp

import (
	tree_sitter_csharp "github.com/tree-sitter/tree-sitter-c-sharp/bindings/go"
	"github.com/winezer0/parser/tsitter"
)

func GetLanguage() *tsitter.Language {
	return tsitter.NewLanguage(tree_sitter_csharp.Language())
}
