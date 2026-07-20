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

func TestExtractFunctionShapeUsesTypeEndpoints(t *testing.T) {
	src := []byte(`class AppConfig {};

AppConfig make_config(const AppConfig& cfg) {
    return cfg;
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var typedAsOK, returnsOK bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeTypedAs && edge.Kind != basetypes.EdgeReturns {
			continue
		}
		to := basetypes.ParseToNode(edge.To)
		if to.Name != "AppConfig" {
			continue
		}
		if to.NodeKind != basetypes.KindType {
			t.Fatalf("expected AppConfig endpoint kind type, got %s in edge %#v", to.NodeKind, edge)
		}
		if edge.Kind == basetypes.EdgeTypedAs {
			typedAsOK = true
		}
		if edge.Kind == basetypes.EdgeReturns {
			returnsOK = true
		}
	}
	if !typedAsOK || !returnsOK {
		t.Fatalf("expected typed_as and returns AppConfig type endpoints, got typed_as=%v returns=%v", typedAsOK, returnsOK)
	}
}
