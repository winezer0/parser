package php

import (
	"testing"

	"github.com/winezer0/parser/prequery"
	phpgrammar "github.com/winezer0/parser/tsitter/php"
)

// TestPHPBaseSourceClassificationUnwrapsArguments checks stage ownership for actual call argument ASTs.
func TestPHPBaseSourceClassificationUnwrapsArguments(t *testing.T) {
	for _, tc := range []struct {
		name, expr string
		want       bool
	}{
		{"variable", "$missing", true},
		{"parenthesized", "($missing)", true},
		{"coalesce", "$missing ?? 1", true},
		{"complex_addition", "$missing + 1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("<?php function run() { sink(" + tc.expr + "); }")
			tree, err := prequery.ParseFile(src, phpgrammar.GetLanguage())
			if err != nil {
				t.Fatal(err)
			}
			arg := findPHPTestNode(tree.RootNode(), "argument")
			if arg == nil {
				t.Fatal("missing argument AST")
			}
			walker := &phpFlowWalker{src: src}
			if got := walker.isPhpBaseSource(arg); got != tc.want {
				t.Errorf("%s base source=%v, want %v", tc.expr, got, tc.want)
			}
		})
	}
}
