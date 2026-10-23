package jsts_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/tsitter"
)

// TestLexicalSyntaxShapes retains the grammar shapes used by default and import adapters.
func TestLexicalSyntaxShapes(t *testing.T) {
	h := typescript.NewTSHandler()
	defer func() { require.NoError(t, h.Close()) }()
	p := tsitter.NewParser()
	defer p.Close()
	p.SetLanguage(h.Grammar())
	source := []byte("import parseInt = require('./lib'); function f(x=parseInt('1'),parseInt=0){}")
	tree, err := p.ParseCtx(t.Context(), nil, source)
	require.NoError(t, err)
	defer tree.Close()
	require.False(t, tree.RootNode().HasError())
	clause := tree.RootNode().NamedChild(0).NamedChild(0)
	require.Equal(t, "import_require_clause", clause.Type())
	require.Nil(t, clause.ChildByFieldName("name"))
	require.Equal(t, "parseInt", clause.NamedChild(0).Content(source))
	result, err := typescript.NewTypeScriptExtractor().Extract("source.ts", source, nil)
	require.NoError(t, err)
	require.True(t, result.LexicalSnapshot.Complete)
	require.Equal(t, basetypes.LexicalUninitialized, result.LexicalIndex.Lookup("parseInt", basetypes.LexicalPosition{Line: 1, Column: 50}).State)
}

// TestTypeScriptWriteWrappers checks grammar-accepted erased wrappers on assignment targets.
func TestTypeScriptWriteWrappers(t *testing.T) {
	for _, extension := range []string{".ts", ".tsx"} {
		targets := []string{"parseInt!", "(parseInt as any)", "(parseInt satisfies any)", "globalThis.parseInt!", "(globalThis.parseInt as any)", "(globalThis as any).parseInt", "globalThis!.parseInt"}
		if extension == ".ts" {
			targets = append(targets, "(<any>parseInt)", "(<any>globalThis.parseInt)")
		}
		for _, target := range targets {
			t.Run(extension+target, func(t *testing.T) {
				source := target + " = replacement; parseInt('1');"
				h := typescript.NewTSHandler()
				defer func() { require.NoError(t, h.Close()) }()
				p := tsitter.NewParser()
				defer p.Close()
				p.SetLanguage(h.Grammar())
				tree, err := p.ParseCtx(t.Context(), nil, []byte(source))
				require.NoError(t, err)
				defer tree.Close()
				require.False(t, tree.RootNode().HasError())
				require.Equal(t, "assignment_expression", tree.RootNode().NamedChild(0).NamedChild(0).Type())
				result, err := typescript.NewTypeScriptExtractor().Extract("wrappers"+extension, []byte(source), nil)
				require.NoError(t, err)
				require.True(t, result.LexicalSnapshot.Complete, "%v", result.LexicalSnapshot.Diagnostics)
				got := result.LexicalIndex.Lookup("parseInt", basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "parseInt('1')") + 1})
				require.Equal(t, basetypes.LexicalUnknown, got.State)
			})
		}
	}
}
