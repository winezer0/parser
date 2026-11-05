package rust

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustMutableBorrowCallRecordsTimedCandidateWrites verifies writable borrows in both full-flow configurations.
func TestRustMutableBorrowCallRecordsTimedCandidateWrites(t *testing.T) {
	const source = `fn run(reader: Stream, old: Vec<u8>, other: Vec<u8>) {
    let mut buffer = old;
    inspect(&buffer);
    reader.read(&mut buffer);
    let output = buffer;
    let untouched = other;
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewRustExtractorWithOptions(options).Extract("mutable.rs", []byte(source), nil)
			require.NoError(t, err)
			var write *basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaOutputArgument] == nil {
					continue
				}
				require.Nil(t, write, "read-only borrow must not create a write")
				write = node
			}
			require.NotNil(t, write)
			require.Equal(t, 2, write.Meta[basetypes.MetaOutputArgument])
			require.Equal(t, basetypes.ValueAssumptionOpaqueOutput, write.Meta[basetypes.MetaValueAssumption])
			var readerInput, laterRead, outputBinding bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				if edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "reader" {
					readerInput = edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
				}
				if edge.From == write.ID && edge.Line == 5 {
					laterRead = true
				}
				if basetypes.ToNodeFromID(edge.To).Name == "output" && edge.Line == 5 && basetypes.ToNodeFromID(edge.From).Name == "$access_value" {
					outputBinding = true
				}
			}
			require.True(t, readerInput, "missing candidate receiver input")
			require.True(t, laterRead, "missing later content read")
			require.True(t, outputBinding, "missing later output binding")
		})
	}
}

// TestRustParenthesizedMutableBorrow retains the same possible output as an unwrapped borrow.
func TestRustParenthesizedMutableBorrow(t *testing.T) {
	const source = `fn run(reader: Stream, old: Vec<u8>) {
    let mut buffer = old;
    reader.read((&mut (buffer)));
    let output = buffer;
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("parentheses.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			require.Nil(t, write)
			write = node
		}
	}
	require.NotNil(t, write)
	var readerInput, laterRead bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		readerInput = readerInput || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "reader" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
		laterRead = laterRead || edge.From == write.ID && edge.Line == 4
	}
	require.True(t, readerInput)
	require.True(t, laterRead)
}

// TestRustReborrowedMutableCallTracksOriginal checks the actual object behind an explicit borrow.
func TestRustReborrowedMutableCallTracksOriginal(t *testing.T) {
	const source = `fn run(reader: Stream, old: Vec<u8>) {
    let mut buffer = old;
    let alias = &mut buffer;
    reader.read(&mut *alias);
    let output = buffer;
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("reborrow.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			require.Nil(t, write)
			write = node
		}
	}
	require.NotNil(t, write)
	var readerInput, laterRead bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		readerInput = readerInput || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "reader" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
		laterRead = laterRead || edge.From == write.ID && edge.Line == 5
	}
	require.True(t, readerInput)
	require.True(t, laterRead)
}

// TestRustUnknownDereferenceDoesNotInventBorrowIdentity keeps overloaded dereferences unresolved.
func TestRustUnknownDereferenceDoesNotInventBorrowIdentity(t *testing.T) {
	const source = `fn run(reader: Stream, mut unknown: Custom) {
    reader.read(&mut *unknown);
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("unknown_deref.rs", []byte(source), nil)
	require.NoError(t, err)
	for _, node := range result.Nodes {
		require.Nil(t, node.Meta[basetypes.MetaOutputArgument])
	}
	var located bool
	for _, diagnostic := range result.Quality.Diagnostics {
		located = located || diagnostic.Code == basetypes.GapValueDefinitionMissing && diagnostic.FilePath == "unknown_deref.rs" && diagnostic.Line == 2 && diagnostic.Column > 0
	}
	require.True(t, located, "unknown writable target must retain a located gap")
	for _, node := range result.Nodes {
		if node.Name == "run" && basetypes.IsCallableNodeKind(node.Kind) {
			diagnostics, err := basetypes.ValueFlowDiagnostics(node)
			require.NoError(t, err)
			require.Contains(t, basetypes.ValueFlowGapCodes(node), basetypes.GapValueDefinitionMissing)
			require.NotEmpty(t, diagnostics)
			return
		}
	}
	t.Fatal("missing callable carrying the unknown writable-target gap")
}

// TestRustMutableBorrowPassedByName retains writes through an existing mutable reference.
func TestRustMutableBorrowPassedByName(t *testing.T) {
	const source = `fn run(reader: Stream, old: Vec<u8>) {
    let mut buffer = old;
    let readonly = &buffer;
    inspect(readonly);
    let alias = &mut buffer;
    reader.read(alias);
    let output = buffer;
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("borrow_argument.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			require.Nil(t, write)
			write = node
		}
	}
	require.NotNil(t, write)
	var readerInput, laterRead bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		readerInput = readerInput || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "reader" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
		laterRead = laterRead || edge.From == write.ID && edge.Line == 7
	}
	require.True(t, readerInput)
	require.True(t, laterRead)
}

// TestRustMutableParameterPassedByName retains writes within the parameter's callable.
func TestRustMutableParameterPassedByName(t *testing.T) {
	const source = `fn run(reader: Stream, buffer: &mut [u8], readonly: &[u8]) {
    inspect(readonly);
    reader.read(buffer);
    let output = buffer;
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("borrow_parameter.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			require.Nil(t, write)
			write = node
		}
	}
	require.NotNil(t, write)
	var readerInput, laterRead bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		readerInput = readerInput || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "reader" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
		laterRead = laterRead || edge.From == write.ID && edge.Line == 4
	}
	require.True(t, readerInput)
	require.True(t, laterRead)
}

// TestRustMutableSliceBorrowPassedByName keeps possible writes on the original object.
func TestRustMutableSliceBorrowPassedByName(t *testing.T) {
	const source = `fn run(reader: Stream, old: Vec<u8>) {
    let mut buffer = old;
    let alias = &mut buffer[2..];
    reader.read(alias);
    let output = buffer;
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("borrow_slice.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			require.Nil(t, write)
			write = node
		}
	}
	require.NotNil(t, write)
	var readerInput, laterRead bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		readerInput = readerInput || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "reader" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
		laterRead = laterRead || edge.From == write.ID && edge.Line == 5
	}
	require.True(t, readerInput)
	require.True(t, laterRead)
}

// TestRustConditionalSliceBorrowKeepsCandidate tracks a branch-local borrow as a weak write.
func TestRustConditionalSliceBorrowKeepsCandidate(t *testing.T) {
	const source = `fn run(reader: Stream, mut buffer: Vec<u8>, condition: bool) {
    if condition {
        let alias = &mut buffer[2..];
        reader.read(alias);
    }
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("conditional_borrow.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			write = node
		}
	}
	require.NotNil(t, write)
	require.Equal(t, basetypes.ValueAssumptionOpaqueOutput, write.Meta[basetypes.MetaValueAssumption])
	var candidate bool
	for _, edge := range result.Edges {
		candidate = candidate || edge.Kind == basetypes.EdgeValueFlow && edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "reader" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
	}
	require.True(t, candidate, "branch-local write must retain the reader as a candidate")
}

// TestRustConditionalSliceReassignmentKeepsBothRoots preserves both actual objects as candidates.
func TestRustConditionalSliceReassignmentKeepsBothRoots(t *testing.T) {
	const source = `fn run(reader: Stream, mut first: Vec<u8>, mut second: Vec<u8>, condition: bool) {
    let mut alias = &mut first[1..];
    if condition {
        alias = &mut second[2..];
    }
    reader.read(alias);
    let first_out = first;
    let second_out = second;
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("conditional_reassign.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			write = node
		}
	}
	require.NotNil(t, write)
	reads := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate {
			reads[edge.Line] = true
		}
	}
	require.True(t, reads[7], "missing possible write to the original slice")
	require.True(t, reads[8], "missing possible write to the replacement slice")
}

// TestRustConditionalSliceReassignmentToWholeArray keeps both proven candidate objects.
func TestRustConditionalSliceReassignmentToWholeArray(t *testing.T) {
	const source = `fn run(reader: Stream, mut first: [u8; 32], mut second: [u8; 32], condition: bool) {
    let mut alias = &mut first[1..];
    if condition {
        alias = &mut second;
    }
    reader.read(alias);
    let first_out = first;
    let second_out = second;
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("conditional_whole.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			write = node
		}
	}
	require.NotNil(t, write)
	reads := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate {
			reads[edge.Line] = true
		}
	}
	require.True(t, reads[7])
	require.True(t, reads[8])
}

// TestRustConditionalSliceAliasAssignment keeps roots selected through another reference.
func TestRustConditionalSliceAliasAssignment(t *testing.T) {
	const source = `fn run(reader: Stream, mut first: Vec<u8>, mut second: Vec<u8>, condition: bool) {
    let mut alias = &mut first[1..];
    let replacement = &mut second[2..];
    if condition {
        alias = replacement;
    }
    reader.read(alias);
    let first_out = first;
    let second_out = second;
}`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("conditional_alias.rs", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] != nil {
			write = node
		}
	}
	require.NotNil(t, write)
	reads := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate {
			reads[edge.Line] = true
		}
	}
	require.True(t, reads[8])
	require.True(t, reads[9])
}
