package callsutils

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/tsitter"
	cgrammar "github.com/winezer0/parser/tsitter/c"
	cppgrammar "github.com/winezer0/parser/tsitter/cpp"
)

// TestCSymbolLookupRequiresActualCallee validates the same structural evidence against both grammars.
func TestCSymbolLookupRequiresActualCallee(t *testing.T) {
	for _, grammar := range []struct {
		name     string
		language *tsitter.Language
	}{
		{"c", cgrammar.GetLanguage()}, {"cpp", cppgrammar.GetLanguage()},
	} {
		for _, test := range []struct{ expression, key string }{
			{`dlsym(handle, "run")`, "run"},
			{`GetProcAddress(handle, /* key */ "run")`, "run"},
			{`consume(dlsym(handle, "run"))`, ""},
			{`my_dlsym(handle, "run")`, ""},
			{`dlsym(handle, key)`, ""},
			{`dlsym(handle, "run", extra)`, ""},
			{`dlsym("run")`, ""},
			{`dlsym(handle, L"run")`, ""},
			{`dlsym(handle, "r" "un")`, ""},
			{`other(handle, "dlsym(handle, run)")`, ""},
		} {
			t.Run(grammar.name+"/"+test.expression, func(t *testing.T) {
				parser := tsitter.NewParser()
				t.Cleanup(parser.Close)
				require.NoError(t, parser.SetLanguage(grammar.language))
				source := []byte("void invoke(){" + test.expression + ";}")
				tree, err := parser.ParseCtx(t.Context(), nil, source)
				require.NoError(t, err)
				t.Cleanup(tree.Close)
				call := tree.RootNode().NamedChild(0).ChildByFieldName("body").NamedChild(0).NamedChild(0)
				require.Equal(t, test.key, CSymbolLookupKey(call, source))
			})
		}
	}
	require.Empty(t, CSymbolLookupKey(nil, nil))
}
