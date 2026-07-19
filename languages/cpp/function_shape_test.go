package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFunctionShapeForFunction(t *testing.T) {
	src := []byte(`std::string greet(int id, bool active) {
    return "ok";
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Name != "greet" {
			continue
		}
		params, ok := n.Meta[basetypes.MetaParams].([]string)
		if !ok || len(params) != 2 || params[0] != "id" || params[1] != "active" {
			t.Fatalf("unexpected params meta: %#v", n.Meta[basetypes.MetaParams])
		}
		if n.Meta[basetypes.MetaReturnType] != "std::string" {
			t.Fatalf("expected return_type std::string, got %#v", n.Meta[basetypes.MetaReturnType])
		}
		return
	}
	t.Fatal("expected function node greet not found")
}

func TestExtractFunctionShapeForMethod(t *testing.T) {
	src := []byte(`class User {
public:
    std::string greet(int id, bool active);
};

std::string User::greet(int id, bool active) {
    return "ok";
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindMethod || n.Name != "greet" {
			continue
		}
		params, ok := n.Meta[basetypes.MetaParams].([]string)
		if !ok || len(params) != 2 || params[0] != "id" || params[1] != "active" {
			t.Fatalf("unexpected params meta: %#v", n.Meta[basetypes.MetaParams])
		}
		if n.Meta[basetypes.MetaReturnType] != "std::string" {
			t.Fatalf("expected return_type std::string, got %#v", n.Meta[basetypes.MetaReturnType])
		}
		if n.Meta[basetypes.MetaReceiver] != "User" {
			t.Fatalf("expected receiver User, got %#v", n.Meta[basetypes.MetaReceiver])
		}
		return
	}
	t.Fatal("expected method node greet not found")
}
