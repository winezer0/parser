package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppFullFlowMemberUpdate checks both access directions for an update.
func TestCppFullFlowMemberUpdate(t *testing.T) {
	const source = `class User { public: int age; };
void run() {
    User user;
    ++user.age;
    user.age++;
}
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCppExtractorWithOptions(options).Extract("member_update.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := findTestCppFuncID(result, "run")
	if owner == "" {
		t.Fatal("missing run owner")
	}
	seen := map[int]map[basetypes.EdgeKind]int{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Line != 4 && edge.Line != 5 || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
			continue
		}
		if seen[edge.Line] == nil {
			seen[edge.Line] = map[basetypes.EdgeKind]int{}
		}
		seen[edge.Line][edge.Kind]++
		target := result.EdgeTargetIdentity(edge)
		if edge.From != owner || target.Name != "age" || target.TypeName != "User" || edge.Meta[basetypes.MetaReceiverType] != "User" {
			t.Errorf("line %d: member update=%#v target=%#v", edge.Line, edge, target)
		}
	}
	for _, line := range []int{4, 5} {
		if seen[line][basetypes.EdgeReads] != 1 || seen[line][basetypes.EdgeWrites] != 1 {
			t.Errorf("line %d: access directions=%#v, want one read and one write", line, seen[line])
		}
	}
}

// TestCppFullFlowNestedMemberUpdate checks the declared type of a chained update target.
func TestCppFullFlowNestedMemberUpdate(t *testing.T) {
	const source = `class Child { public: int value; };
class Parent { public: Child next; };
void run(Parent parent) { ++parent.next.value; }`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCppExtractorWithOptions(options).Extract("nested_update.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := findTestCppFuncID(result, "run")
	if owner == "" {
		t.Fatal("missing run owner")
	}
	accesses := map[basetypes.EdgeKind]int{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Line != 3 || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
			continue
		}
		target := result.EdgeTargetIdentity(edge)
		if target.Name == "value" {
			accesses[edge.Kind]++
			if edge.From != owner || target.TypeName != "Child" || edge.Meta[basetypes.MetaReceiverType] != "Child" {
				t.Errorf("nested update edge=%#v target=%#v", edge, target)
			}
		}
	}
	if accesses[basetypes.EdgeReads] != 1 || accesses[basetypes.EdgeWrites] != 1 {
		t.Fatalf("nested value accesses=%v, want one read and one write", accesses)
	}
}
