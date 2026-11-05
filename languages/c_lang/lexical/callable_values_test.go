package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestCallablePointerWrites keeps exact targets only while source-order evidence permits them.
func TestCallablePointerWrites(t *testing.T) {
	const prefix = "int first(int x){return x;} int second(int x){return 0;} int run(){int (*action)(int)=first;"
	for _, test := range []struct{ name, write, state, target string }{
		{"initializer", "", basetypes.LexicalBound, "first"},
		{"reassigned", "action=second;", basetypes.LexicalBound, "second"},
		{"cleared", "action=0;", basetypes.LexicalBound, ""},
		{"conditional", "if(1){action=second;}", basetypes.LexicalUnknown, ""},
		{"loop", "while(0){action=second;}", basetypes.LexicalUnknown, ""},
		{"shadow", "{int (*action)(int)=second;probe();}", basetypes.LexicalBound, "second"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := prefix + test.write + "probe();}"
			facts := Build(parse(t, source), []byte(source))
			index, err := shared.New(facts)
			require.NoError(t, err)
			got := index.Lookup("action", probePosition(source))
			require.Equal(t, test.state, got.State)
			if test.target == "" {
				require.Nil(t, got.Binding.CallableDeclaration)
				return
			}
			want := basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, test.target+"(") + 1}
			require.Equal(t, &want, got.Binding.CallableDeclaration)
		})
	}
}
