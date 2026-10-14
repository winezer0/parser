package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustDeclarationFormsKeepDistinctSemanticNodes checks enum variants and named declarations.
func TestRustDeclarationFormsKeepDistinctSemanticNodes(t *testing.T) {
	const source = `pub enum Event { Ready, Data(i32), Failure { code: i32 } }
const NAME: &str = "service";
static COUNT: i32 = 1;
mod internal { pub struct Item; }
`
	result, err := NewRustExtractor().Extract("forms.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	variants := map[string]bool{}
	named := map[string]basetypes.NodeKind{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEnumMember {
			variants[node.Name] = true
		}
		if node.Name == "NAME" || node.Name == "COUNT" || node.Name == "Item" {
			named[node.Name] = node.Kind
		}
	}
	if len(variants) != 3 || !variants["Ready"] || !variants["Data"] || !variants["Failure"] {
		t.Fatalf("variants=%v", variants)
	}
	if named["NAME"] != basetypes.KindConstant || named["COUNT"] != basetypes.KindVariable || named["Item"] != basetypes.KindType {
		t.Fatalf("declarations=%v", named)
	}
}

// TestRustLiteralConstantsPersistExactValues verifies parser-owned literal evidence.
func TestRustLiteralConstantsPersistExactValues(t *testing.T) {
	const source = `const TEXT: &str = "service";
const COUNT: i32 = 1;
const RATIO: f64 = 1.5;
const READY: bool = true;
const MARK: char = 'x';
`
	result, err := NewRustExtractor().Extract("constants.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{}
	for _, value := range result.ConstValues {
		for _, node := range result.Nodes {
			if node.ID == value.NodeID {
				values[node.Name] = value.Value
			}
		}
	}
	want := map[string]string{"TEXT": `"service"`, "COUNT": "1", "RATIO": "1.5", "READY": "true", "MARK": "'x'"}
	if len(values) != len(want) {
		t.Fatalf("values=%v", values)
	}
	for name, value := range want {
		if values[name] != value {
			t.Fatalf("constant %s=%q, want %q", name, values[name], value)
		}
	}
}
