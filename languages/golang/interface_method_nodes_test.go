package golang

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestExtractInterfaceMethodDeclarationNodes preserves direct method identities and owners.
func TestExtractInterfaceMethodDeclarationNodes(t *testing.T) {
	source := `package services

type Runner interface { Start() error; Stop(value string) }
type Other interface { Start() }
type Extended interface { Runner }
type RunnerImpl struct{}
func (RunnerImpl) Start() error { return nil }
`
	result, err := NewGoExtractor().Extract("runner.go", []byte(source), nil)
	require.NoError(t, err)

	methods := make(map[string]*basetypes.Node)
	interfaces := make(map[string]*basetypes.Node)
	fileID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFile {
			fileID = node.ID
		}
		if node.Kind == basetypes.KindInterface {
			interfaces[node.Name] = node
		}
		if node.Kind == basetypes.KindMethod {
			methods[node.TypeName+"."+node.Name] = node
		}
	}
	require.Len(t, methods, 4)
	runnerStart := requireInterfaceMethod(t, methods, "Runner.Start")
	runnerStop := requireInterfaceMethod(t, methods, "Runner.Stop")
	otherStart := requireInterfaceMethod(t, methods, "Other.Start")
	implementationStart := requireInterfaceMethod(t, methods, "RunnerImpl.Start")
	runnerLine := strings.Split(source, "\n")[2]

	require.NotEqual(t, runnerStart.ID, runnerStop.ID, "same-line methods need distinct identities")
	require.NotEqual(t, runnerStart.ID, otherStart.ID, "same-named methods need owner-scoped identities")
	require.Equal(t, strings.Index(runnerLine, "Start() error")+1, runnerStart.StartCol)
	require.Equal(t, strings.Index(runnerLine, "Stop(value string)")+1, runnerStop.StartCol)
	require.Equal(t, "func (Runner) Start() error", runnerStart.Meta[basetypes.MetaSignature])
	require.Equal(t, "func (Runner) Stop(value string)", runnerStop.Meta[basetypes.MetaSignature])
	require.Equal(t, "func (RunnerImpl) Start() error", implementationStart.Meta[basetypes.MetaSignature])
	require.NotNil(t, runnerStart.ArgCount)
	require.NotNil(t, runnerStop.ArgCount)
	require.True(t, runnerStart.ArgCount.Contains(0))
	require.True(t, runnerStop.ArgCount.Contains(1))

	for key, method := range map[string]*basetypes.Node{"Runner.Start": runnerStart, "Runner.Stop": runnerStop, "Other.Start": otherStart} {
		ownerName := strings.SplitN(key, ".", 2)[0]
		owner := interfaces[ownerName]
		require.NotNil(t, owner)
		require.True(t, hasInterfaceMethodEdge(result.Edges, method.ID, owner.ID, basetypes.EdgeMemberOf), key)
		require.True(t, hasInterfaceMethodEdge(result.Edges, fileID, method.ID, basetypes.EdgeDefines), key)
	}
	require.NotContains(t, methods, "Extended.Runner", "embedded interface methods must not be copied into the embedding declaration")
	require.Empty(t, interfaces["Extended"].Meta[basetypes.MetaMethods])
}

// requireInterfaceMethod fetches one explicitly owned method from the extracted graph.
func requireInterfaceMethod(t *testing.T, methods map[string]*basetypes.Node, key string) *basetypes.Node {
	t.Helper()
	node := methods[key]
	require.NotNil(t, node, key)
	require.Equal(t, basetypes.KindMethod, node.Kind)
	return node
}

// hasInterfaceMethodEdge checks one exact declaration or membership fact.
func hasInterfaceMethodEdge(edges []*basetypes.Edge, from, to string, kind basetypes.EdgeKind) bool {
	for _, edge := range edges {
		if edge != nil && edge.From == from && edge.To == to && edge.Kind == kind {
			return true
		}
	}
	return false
}
