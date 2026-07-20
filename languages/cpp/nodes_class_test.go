package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractClassInheritanceUsesTypeEndpoint(t *testing.T) {
	src := []byte(`class Base {};

class Derived : public Base {};
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeExtends {
			continue
		}
		to := basetypes.ParseToNode(edge.To)
		if to.Name != "Base" {
			continue
		}
		if to.NodeKind != basetypes.KindType {
			t.Fatalf("expected Base extends endpoint kind type, got %s", to.NodeKind)
		}
		return
	}
	t.Fatal("expected Derived extends Base edge")
}

func TestExtractClassInheritanceUsesQualifiedBaseShortName(t *testing.T) {
	src := []byte(`namespace common { class Base {}; }
namespace app {
class Derived : public common::Base {};
}`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeExtends {
			continue
		}
		to := basetypes.ParseToNode(edge.To)
		if to.NodeKind == basetypes.KindType && to.Name == "Base" {
			return
		}
	}
	t.Fatal("expected Derived extends qualified Base edge")
}
