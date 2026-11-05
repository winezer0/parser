package cpp

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppArrayArgumentOpaqueMutationRetainsTiming checks array decay and post-call reads in both stage configurations.
func TestCppArrayArgumentOpaqueMutationRetainsTiming(t *testing.T) {
	const source = `void update(char *buffer, const char *value);
void run(const char *input) {
    char buffer[64];
    char other[64] = {0};
    const char *before = buffer;
    update((buffer), input);
    const char *after = (buffer);
    const char *unrelated = other;
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewCppExtractorWithOptions(options).Extract("array.cpp", []byte(source), nil)
			require.NoError(t, err)
			var write *basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 6 {
					write = node
				}
			}
			require.NotNil(t, write)
			require.Equal(t, basetypes.ValueAssumptionOpaqueOutput, write.Meta[basetypes.MetaValueAssumption])
			var sourceCandidate, laterRead, earlierRead bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				sourceCandidate = sourceCandidate || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "input" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
				laterRead = laterRead || edge.From == write.ID && edge.Line == 7
				earlierRead = earlierRead || edge.From == write.ID && (edge.Line == 5 || edge.Line == 8)
			}
			require.True(t, sourceCandidate)
			require.True(t, laterRead)
			require.False(t, earlierRead)
		})
	}
}

func TestCppAddressArgumentOpaqueMutation(t *testing.T) {
	const source = `void update(int *output, int value);
void run(int input) {
    int target = 0;
    int before = target;
    update(&target, input);
    int after = target;
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("address.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 5 {
			write = node
		}
	}
	require.NotNil(t, write)
	var read, before, candidate bool
	for _, edge := range result.Edges {
		read = read || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 6
		before = before || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 4
		candidate = candidate || edge.Kind == basetypes.EdgeValueFlow && edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "input" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
	}
	require.True(t, read)
	require.False(t, before)
	require.True(t, candidate)
}

func TestCppUninitializedAddressArgument(t *testing.T) {
	const source = `void update(int *output, int value);
void run(int input) {
    int target;
    update(&target, input);
    int after = target;
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("uninitialized.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 4 {
			write = node
		}
	}
	require.NotNil(t, write)
	var read bool
	for _, edge := range result.Edges {
		read = read || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 5
	}
	require.True(t, read)
}

func TestCppAddressOfArrayElementArgument(t *testing.T) {
	const source = `void update(char *output, char value);
void run(char input) {
    char buffer[8] = {0};
    update(&(buffer[2]), input);
    const char *after = buffer;
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("element.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 4 {
			write = node
		}
	}
	require.NotNil(t, write)
	var read bool
	for _, edge := range result.Edges {
		read = read || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 5
	}
	require.True(t, read)
}

func TestCppAddressObjectFieldOpaqueMutation(t *testing.T) {
	const source = `struct Result { int value; };
void update(int *output, int value);
void run(int input) {
    Result target = {};
    update(&(target.value), input);
    int after = target.value;
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("field.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 5 {
			write = node
		}
	}
	require.NotNil(t, write)
	var read bool
	for _, edge := range result.Edges {
		read = read || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 6
	}
	require.True(t, read)
}

func TestCppAddressPointerFieldOpaqueMutation(t *testing.T) {
	const source = `struct Result { int value; };
void update(int *output, int value);
void run(Result *target, int input) {
    update(&target->value, input);
    int after = target->value;
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("pointer-field.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 4 {
			write = node
		}
	}
	require.NotNil(t, write)
	var read bool
	for _, edge := range result.Edges {
		read = read || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 5
	}
	require.True(t, read)
}

func TestCppReaddressedPointerOpaqueMutation(t *testing.T) {
	const source = `void update(char *output, char value);
void run(char input) {
    char buffer[8] = {0};
    char other[8] = {0};
    char *alias = buffer;
    const char *before = buffer;
    update(&*alias, input);
    const char *after = buffer;
    const char *unrelated = other;
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("alias.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 7 {
			write = node
		}
	}
	require.NotNil(t, write)
	var read, other bool
	for _, edge := range result.Edges {
		read = read || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 8
		other = other || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && (edge.Line == 6 || edge.Line == 9)
	}
	require.True(t, read)
	require.False(t, other)
}

func TestCppUnknownWritableAddressHasLocatedGap(t *testing.T) {
	const source = `void update(int *output, int value);
void run(int **target, int input) {
    update(&**target, input);
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("unknown.cpp", []byte(source), nil)
	require.NoError(t, err)
	var located bool
	for _, diagnostic := range result.Quality.Diagnostics {
		located = located || diagnostic.Code == basetypes.GapValueDefinitionMissing && diagnostic.FilePath == "unknown.cpp" && diagnostic.Line == 3 && diagnostic.Column > 0
	}
	require.True(t, located)
	for _, node := range result.Nodes {
		if node.Name == "run" && basetypes.IsCallableNodeKind(node.Kind) {
			require.Contains(t, basetypes.ValueFlowGapCodes(node), basetypes.GapValueDefinitionMissing)
			return
		}
	}
	t.Fatal("missing callable carrying the unknown writable-target gap")
}

func TestCppConditionalPointerArgumentRetainsBothTargets(t *testing.T) {
	const source = `void update(char *output, char value);
void run(char input, int choose) {
    char first[8] = {0};
    char second[8] = {0};
    char other[8] = {0};
    char *alias = first;
    if (choose) alias = second;
    update(alias, input);
    const char *outFirst = first;
    const char *outSecond = second;
    const char *outOther = other;
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("branch.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 8 {
			write = node
		}
	}
	require.NotNil(t, write)
	var first, second, other bool
	for _, edge := range result.Edges {
		first = first || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 9
		second = second || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 10
		other = other || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 11
	}
	require.True(t, first)
	require.True(t, second)
	require.False(t, other)
}
