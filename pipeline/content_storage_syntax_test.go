package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

// TestContentStorageSyntax distinguishes stable storage from dynamic or computed bases.
func TestContentStorageSyntax(t *testing.T) {
	syntax := SourceBindingSyntax{DirectTargets: []string{"identifier"}, TransparentValues: []string{"parenthesized_expression"}, Accesses: []SourceAccessSyntax{
		{Kind: "selector_expression", AccessKind: basetypes.SourceAccessMember, BaseField: "operand", SelectorField: "field", StaticSelectors: []string{"field_identifier"}},
		{Kind: "index_expression", AccessKind: basetypes.SourceAccessIndex, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{"int_literal"}, SelectorWrappers: []string{"parenthesized_expression"}},
		{Kind: "unary_expression", AccessKind: basetypes.SourceAccessDereference, BaseField: "operand", RequiredToken: "*"},
	}}
	for _, test := range []struct {
		expression, kind, base, selector string
		stable, fixed                    bool
	}{
		{"value.Field", "selector_expression", "value", "Field", true, true},
		{"value[0]", "index_expression", "value", "0", true, true},
		{"value[key]", "index_expression", "value", "key", true, false},
		{"value.Field[0]", "index_expression", "value.Field", "0", true, true},
		{"value[key].Field", "selector_expression", "value[key]", "Field", false, true},
		{"source().Field", "selector_expression", "source()", "Field", false, true},
		{"(value).Field", "selector_expression", "(value)", "Field", true, true},
		{"value[(0)]", "index_expression", "value", "0", true, true},
		{"*value", "unary_expression", "value", "", true, false},
	} {
		t.Run(test.expression, func(t *testing.T) {
			source := []byte("package p\nvar _ = " + test.expression)
			tree, err := prequery.ParseFile(source, golang.GetLanguage())
			require.NoError(t, err)
			defer tree.Close()
			require.NoError(t, tree.WithRootNode(func(root *tsitter.Node) error {
				node := firstBindingGrammarNode(root, test.kind)
				require.NotNil(t, node)
				facts := sourceAccessFacts(node, source, syntax)
				require.Len(t, facts, 1)
				require.Equal(t, test.base, facts[0].Base.Text)
				require.Equal(t, test.selector, facts[0].Selector.Text)
				require.Equal(t, test.stable, facts[0].BaseStable)
				require.Equal(t, test.fixed, facts[0].StaticSelector)
				require.Equal(t, basetypes.SourceTargetStorage, sourceResultTargetKind(node, syntax))
				return nil
			}))
		})
	}
	require.Equal(t, basetypes.SourceTargetUnknown, sourceResultTargetKind(nil, syntax))
	require.False(t, sourceStableStorageBase(nil, syntax, nil))
}
