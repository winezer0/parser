package php

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
	phpgrammar "github.com/winezer0/parser/tsitter/php"
)

// TestPHPLocationKeys checks exact key coercion and conservative unknown expressions.
func TestPHPLocationKeys(t *testing.T) {
	for _, test := range []struct{ expression, kind, value string }{
		{"1", basetypes.ValueKeyInteger, "1"},
		{"0x10", basetypes.ValueKeyInteger, "16"},
		{"'1'", basetypes.ValueKeyInteger, "1"},
		{"'01'", basetypes.ValueKeyString, "01"},
		{"''", basetypes.ValueKeyString, ""},
		{"'value'", basetypes.ValueKeyString, "value"},
		{"\"value\"", basetypes.ValueKeyString, "value"},
		{"\"$key\"", "", ""},
		{"'a\\nb'", "", ""},
		{"$key", "", ""},
		{"99999999999999999999999999", "", ""},
	} {
		t.Run(test.expression, func(t *testing.T) {
			parser := tsitter.NewParser()
			t.Cleanup(parser.Close)
			require.NoError(t, parser.SetLanguage(phpgrammar.GetLanguage()))
			source := []byte("<?php " + test.expression + ";")
			tree, err := parser.ParseCtx(t.Context(), nil, source)
			require.NoError(t, err)
			t.Cleanup(tree.Close)
			expression := tree.RootNode().NamedChild(1).NamedChild(0)
			require.Equal(t, basetypes.ValueKey{Kind: test.kind, Value: test.value}, phpLocationKey(expression, source))
		})
	}
	require.Equal(t, basetypes.ValueKey{}, phpLocationKey(nil, nil))
}

// TestPHPArrayNext rejects overflowing implicit offsets and preserves integer/string distinctions.
func TestPHPArrayNext(t *testing.T) {
	for _, test := range []struct {
		key        basetypes.ValueKey
		next, want int64
		overflow   bool
	}{
		{basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "2"}, 0, 3, false},
		{basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "1"}, 3, 3, false},
		{basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: "4"}, 0, 0, false},
		{basetypes.ValueKey{}, 0, 0, false},
		{basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "9223372036854775807"}, 0, 0, true},
		{basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "9223372036854775806"}, 0, math.MaxInt64, false},
	} {
		t.Run(test.key.Identity(), func(t *testing.T) {
			next, overflow := phpArrayNext(test.key, test.next)
			require.Equal(t, test.want, next)
			require.Equal(t, test.overflow, overflow)
		})
	}
}
