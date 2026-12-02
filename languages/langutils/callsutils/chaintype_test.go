package callsutils

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestResolveChainTypeRequiresReceiverAndReturnFacts checks complete chains and unknown boundaries.
func TestResolveChainTypeRequiresReceiverAndReturnFacts(t *testing.T) {
	nodes := []*basetypes.Node{
		{Kind: basetypes.KindType, Name: "Client"},
		{Kind: basetypes.KindInterface, Name: "Service"},
		{Kind: basetypes.KindFunction, Name: "NewClient", Meta: map[string]any{basetypes.MetaReturnType: "Client"}},
		{Kind: basetypes.KindMethod, Name: "Start", Meta: map[string]any{basetypes.MetaReceiver: "Client", basetypes.MetaReturnType: "Builder"}},
		{Kind: basetypes.KindMethod, Name: "Finish", Meta: map[string]any{basetypes.MetaReceiver: "Builder", basetypes.MetaReturnType: "Result"}},
		{Kind: basetypes.KindMethod, Name: "Create", Meta: map[string]any{basetypes.MetaReceiver: "Service", basetypes.MetaReturnType: "Client"}},
		{Kind: basetypes.KindFunction, Name: "UnknownFactory"},
		{Kind: basetypes.KindMethod, Name: "NoReturn", Meta: map[string]any{basetypes.MetaReceiver: "Client"}},
		{Kind: basetypes.KindField, Name: "NewClient"},
	}
	for _, indexed := range []bool{false, true} {
		result := &basetypes.ExtractionResult{Nodes: nodes}
		if indexed {
			result.FileFactIndex = basetypes.BuildFileFactIndex(result)
		}
		for _, test := range []struct{ name, expression, want string }{
			{"local receiver", "client.Start()", "Builder"},
			{"full chain", "client.Start(choose(1)).Finish()", "Result"},
			{"factory", "NewClient().Start().Finish()", "Result"},
			{"static receiver", "Service.Create().Start()", "Builder"},
			{"qualified separator", "Service::Create().Start()", "Builder"},
			{"unknown local", "missing.Start()", ""},
			{"unknown method", "client.Missing()", ""},
			{"receiver mismatch", "client.Finish()", ""},
			{"missing return", "client.NoReturn()", ""},
			{"unknown factory", "UnknownFactory().Start()", ""},
			{"missing factory", "Missing().Start()", ""},
			{"empty", "", ""},
			{"typed value", "client", "Client"},
		} {
			t.Run(test.name+map[bool]string{false: "/scan", true: "/index"}[indexed], func(t *testing.T) {
				require.Equal(t, test.want, ResolveChainType(test.expression, map[string]string{"client": "Client"}, result))
			})
		}
	}
	require.Empty(t, ResolveChainType("NewClient().Start()", nil, nil))
	require.Empty(t, ResolveChainType("Service.Create()", nil, nil))
	require.Empty(t, ResolveChainType("client.Start()", map[string]string{"client": "Client"}, nil))
}

// TestCallableNameComponents keeps receiver selection separate from plain builtin lookup.
func TestCallableNameComponents(t *testing.T) {
	for _, test := range []struct {
		name, receiver, method, builtin string
		selected                        bool
	}{
		{"pkg.Client.run", "pkg.Client", "run", "run", true},
		{"client->run", "client", "run", "run", true},
		{" plain ", "", " plain ", "plain", false},
		{"", "", "", "", false},
	} {
		receiver, method, selected := SplitReceiverCallName(test.name)
		require.Equal(t, test.receiver, receiver)
		require.Equal(t, test.method, method)
		require.Equal(t, test.selected, selected)
		require.Equal(t, test.builtin, BuiltinFunctionName(test.name))
	}
}
