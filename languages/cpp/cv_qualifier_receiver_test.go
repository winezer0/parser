package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppReorderedCVQualifiersKeepFieldTarget checks equivalent qualifiers.
func TestCppReorderedCVQualifiersKeepFieldTarget(t *testing.T) {
	const source = `class Box { public: int value; };
int read(volatile const Box& box) { return box.value; }
`
	result, err := NewCppExtractor().Extract("cv_qualifier.cpp", []byte(source), nil)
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
	t.Fatal("qualified Box.value read did not resolve")
}

// TestCppReorderedCVReturnKeepsFieldTarget checks call-chain return types.
func TestCppReorderedCVReturnKeepsFieldTarget(t *testing.T) {
	const source = `class Box { public: int value; };
class Factory { public: volatile const Box& make(); };
volatile const Box& Factory::make() { static Box box; return box; }
int read() { Factory factory; return factory.make().value; }
`
	result, err := NewCppExtractor().Extract("cv_return.cpp", []byte(source), nil)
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
	t.Fatal("call-chain receiver did not resolve Box.value")
}
