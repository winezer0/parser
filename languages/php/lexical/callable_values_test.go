package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestPHPCallableInitializerIdentity checks persisted source identities without graph-name lookup.
func TestPHPCallableInitializerIdentity(t *testing.T) {
	for _, test := range []struct {
		name, initializer string
		known             bool
	}{
		{"single quoted", `'run'`, true},
		{"double quoted", `"RUN"`, true},
		{"global name", `'\run'`, true},
		{"closure", `function () {}`, true},
		{"arrow", `fn() => 1`, true},
		{"empty", `''`, false},
		{"unknown function", `'missing'`, false},
		{"interpolation", `"$name"`, false},
		{"expression", `'ru'.'n'`, false},
		{"unknown alias", `$missing`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "<?php function run() {} $fn=" + test.initializer + "; probe();"
			snapshot := Build(parse(t, source), []byte(source))
			query, err := shared.New(snapshot)
			require.NoError(t, err)
			selected := query.Lookup("$fn", basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "probe()") + 1})
			require.Equal(t, basetypes.LexicalBound, selected.State)
			require.Equal(t, test.known, selected.Binding.CallableDeclaration != nil)
		})
	}
}

// TestPHPCallableLiteralEscapes preserves PHP quoting rules and rejects incomplete tokens.
func TestPHPCallableLiteralEscapes(t *testing.T) {
	for _, test := range []struct{ raw, value string }{
		{`''`, ""}, {`'a\\b'`, `a\b`}, {`'a\'b'`, "a'b"}, {`"run"`, "run"},
		{`"$value"`, ""}, {`"\q"`, ""}, {`unquoted`, ""}, {`'`, ""},
	} {
		require.Equal(t, test.value, decodeCallableString(test.raw), "%s", test.raw)
	}
}
