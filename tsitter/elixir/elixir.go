// Package elixir re-exports tree-sitter-elixir.
// Now imported directly from the canonical elixir-lang repository.
package elixir

import (
	tree_sitter_elixir "github.com/elixir-lang/tree-sitter-elixir/bindings/go"
	"github.com/winezer0/parser/tsitter"
)

func GetLanguage() *tsitter.Language {
	return tsitter.NewLanguage(tree_sitter_elixir.Language())
}
