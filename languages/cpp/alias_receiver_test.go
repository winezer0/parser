package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppTypeAliasParameterReadsDeclaredField checks alias receiver identity.
func TestCppTypeAliasParameterReadsDeclaredField(t *testing.T) {
	src := []byte(`class Box { public: int value; }; using Alias = Box; using Alias2 = Alias; int read(Alias2& box) { return box.value; }`)
	result, err := NewCppExtractor().Extract("alias.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, field := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "read" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindField && node.Name == "value" {
			field = node.ID
		}
	}
	if owner == "" || field == "" {
		t.Fatalf("owner=%q field=%q", owner, field)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.To == field {
			return
		}
	}
	t.Fatal("type alias receiver did not resolve to Box.value")
}

// TestCppLocalAliasShadowsOtherFunctionAlias checks lexical alias selection.
func TestCppLocalAliasShadowsOtherFunctionAlias(t *testing.T) {
	src := []byte(`class Left { public: int value; }; class Right { public: int value; };
int first() { using Alias = Left; Alias box; return box.value; }
int second() { using Alias = Right; Alias box; return box.value; }
`)
	result, err := NewCppExtractor().Extract("local_alias.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	fields := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			owners[node.ID] = node.Name
		}
		if node.Kind == basetypes.KindField && node.Name == "value" {
			receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
			fields[receiver] = node.ID
		}
	}
	reads := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && owners[edge.From] != "" {
			reads[owners[edge.From]] = edge.To
		}
	}
	if fields["Left"] == "" || fields["Right"] == "" || reads["first"] != fields["Left"] || reads["second"] != fields["Right"] {
		t.Fatalf("fields=%v reads=%v", fields, reads)
	}
}
