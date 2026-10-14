package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustDeclarationFormsKeepOwnership checks composite declaration graphs.
func TestRustDeclarationFormsKeepOwnership(t *testing.T) {
	for _, test := range []struct {
		name, source          string
		ownerKind, memberKind basetypes.NodeKind
		owner, member         string
	}{
		{"trait method", `trait Reader<T> { fn read(&self, input: T) -> T; }`, basetypes.KindInterface, basetypes.KindMethod, "Reader", "read"},
		{"trait default method", `trait Runner { fn run(&self) {} }`, basetypes.KindInterface, basetypes.KindMethod, "Runner", "run"},
		{"enum variant", `enum Status { Ready, Failed(i32), Named { code: i32 } }`, basetypes.KindType, basetypes.KindEnumMember, "Status", "Named"},
		{"generic struct field", `struct Item<T> { value: T }`, basetypes.KindType, basetypes.KindField, "Item", "value"},
		{"impl method", `struct Item; impl Item { pub fn run(&self) {} }`, basetypes.KindType, basetypes.KindMethod, "Item", "run"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewRustExtractor().Extract(test.name+".rs", []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, member := "", ""
			memberCount := 0
			for _, node := range result.Nodes {
				if node.Kind == test.ownerKind && node.Name == test.owner {
					owner = node.ID
				}
				if node.Kind == test.memberKind && node.Name == test.member {
					member = node.ID
					memberCount++
				}
				if test.name == "trait default method" && node.Kind == basetypes.KindFunction && node.Name == "run" {
					t.Error("trait method also emitted as a free function")
				}
			}
			if owner == "" || member == "" || memberCount != 1 {
				t.Fatalf("owner=%q member=%q count=%d", owner, member, memberCount)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeMemberOf && edge.From == member && edge.To == owner {
					return
				}
			}
			t.Fatalf("missing member_of %q -> %q", member, owner)
		})
	}
}

// TestRustTraitDefaultMethodKeepsReturnFlow checks method body ownership.
func TestRustTraitDefaultMethodKeepsReturnFlow(t *testing.T) {
	const source = `trait Runner { fn run(&self, value: i32) -> i32 { value } }`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("trait_return.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	method, param := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			method = node.ID
		}
		if node.Kind == basetypes.KindParam && node.Name == "value" {
			param = node.ID
		}
	}
	if method == "" || param == "" {
		t.Fatalf("method=%q parameter=%q", method, param)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == param && edge.To == method {
			return
		}
	}
	t.Fatal("missing trait method return flow")
}

// TestRustGenericMethodsOwnTheirTypeParameters checks method-local generic facts.
func TestRustGenericMethodsOwnTheirTypeParameters(t *testing.T) {
	for _, test := range []struct{ name, source string }{
		{"trait", `trait Converter { fn convert<U>(&self, value: U) -> U; }`},
		{"impl", `struct Converter; impl Converter { fn convert<U>(&self, value: U) -> U { value } }`},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewRustExtractor().Extract(test.name+".rs", []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			method, generic := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "convert" {
					method = node.ID
				}
				if node.Kind == basetypes.KindGenericParam && node.Name == "U" {
					generic = node.ID
				}
			}
			if method == "" || generic == "" {
				t.Fatalf("method=%q generic=%q", method, generic)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeMemberOf && edge.From == generic && edge.To == method {
					return
				}
			}
			t.Fatal("generic parameter is not owned by its method")
		})
	}
}
