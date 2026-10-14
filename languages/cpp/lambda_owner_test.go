package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppLambdaFactsUseClosureOwner checks that nested facts do not claim the outer function.
func TestCppLambdaFactsUseClosureOwner(t *testing.T) {
	const source = `class Box { public: int value; void ping() {} };
void outer(Box box) { auto run = [&]() { box.ping(); return box.value; }; }
`
	result, err := NewCppExtractor().Extract("lambda-owner.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	if closureID == "" {
		t.Fatal("missing lambda closure")
	}
	read, call := false, false
	for _, edge := range result.Edges {
		if edge.Line != 2 {
			continue
		}
		if edge.Kind == basetypes.EdgeReads && edge.To != "" && edge.From == closureID {
			read = true
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == closureID && edge.Meta[basetypes.MetaReceiverType] == "Box" {
			call = true
		}
	}
	if !read || !call {
		t.Fatalf("lambda read=%t call=%t, want both owned by %s", read, call, closureID)
	}
}

// TestCppLambdaReturnDoesNotClaimOuterFunction checks value-flow ownership.
func TestCppLambdaReturnDoesNotClaimOuterFunction(t *testing.T) {
	const source = `int outer(int input) { auto run = [&]() { return input; }; return 0; }
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCppExtractorWithOptions(options).Extract("lambda-return.cpp", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		outerID := ""
		closureID := ""
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindFunction && node.Name == "outer" {
				outerID = node.ID
			}
			if node.Kind == basetypes.KindClosure {
				closureID = node.ID
			}
		}
		if outerID == "" || closureID == "" {
			t.Fatal("missing outer function or closure")
		}
		closureFlow := false
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.Line == 1 && edge.To == outerID {
				t.Fatalf("lambda return falsely attributed to outer function: %#v", edge)
			}
			if edge.Kind == basetypes.EdgeValueFlow && edge.To == closureID {
				closureFlow = true
			}
		}
		if !closureFlow {
			t.Fatal("missing captured input flow to closure return")
		}
	}
}

// TestCppSameLineLambdasKeepSeparateOwners checks occurrence identity on one line.
func TestCppSameLineLambdasKeepSeparateOwners(t *testing.T) {
	const source = `class Box { public: int value; };
void outer(Box box) { auto first = [&]() { return box.value; }; auto second = [&]() { return box.value; }; }
`
	result, err := NewCppExtractor().Extract("same-line-lambdas.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closures[node.ID] = true
		}
	}
	reads := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Line == 2 && closures[edge.From] {
			reads[edge.From] = true
		}
	}
	if len(closures) != 2 || len(reads) != 2 {
		t.Fatalf("same-line lambda closures=%d read owners=%d, want 2 each", len(closures), len(reads))
	}
}

// TestCppLambdaWithoutCaptureDoesNotBorrowOuterType checks receiver evidence.
func TestCppLambdaWithoutCaptureDoesNotBorrowOuterType(t *testing.T) {
	const source = `class Box { public: int value; };
void outer(Box box) { auto run = []() { return box.value; }; }
`
	result, err := NewCppExtractor().Extract("no-capture.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	fieldID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "value" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("missing field declaration")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Line == 2 && edge.To == fieldID {
			t.Fatalf("uncaptured box falsely resolved to field: %#v", edge)
		}
	}
}

// TestCppLambdaFullCandidateOwnsComplexReturn checks isolated full flow selection.
func TestCppLambdaFullCandidateOwnsComplexReturn(t *testing.T) {
	const source = `int outer(int input, int other) { auto run = [&]() { return input + other; }; return 0; }
`
	baseline, err := NewCppExtractor().Extract("lambda-candidate.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID := ""
	for _, node := range baseline.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	if closureID == "" {
		t.Fatal("missing closure candidate")
	}
	options := pipeline.FullValueFlowForCandidates(closureID)
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCppExtractorWithOptions(options).Extract("lambda-candidate.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == closureID {
			for _, node := range result.Nodes {
				if node.ID == edge.From && node.Kind == basetypes.KindParam {
					sources[node.Name] = true
				}
			}
		}
	}
	if !sources["input"] || !sources["other"] || len(sources) != 2 {
		t.Fatalf("lambda candidate return sources=%v, want input and other", sources)
	}
}

// TestCppNestedLambdasHaveDistinctMembers checks nested closure identity.
func TestCppNestedLambdasHaveDistinctMembers(t *testing.T) {
	const source = `int outer(int input) { auto first = [&]() { auto second = [&]() { return input; }; return second(); }; return 0; }
`
	result, err := NewCppExtractor().Extract("nested-lambdas.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closures[node.ID] = true
		}
	}
	if len(closures) != 2 {
		t.Fatalf("nested closure count=%d, want 2", len(closures))
	}
	memberOfClosure, innerReturn := false, false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && closures[edge.From] && closures[edge.To] {
			memberOfClosure = true
		}
		if edge.Kind == basetypes.EdgeValueFlow && closures[edge.To] {
			innerReturn = true
		}
	}
	if !memberOfClosure || !innerReturn {
		t.Fatalf("nested membership=%t inner return=%t", memberOfClosure, innerReturn)
	}
}
