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
	var paramType string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "cfg" {
			paramType, _ = node.Meta[basetypes.MetaFieldType].(string)
		}
	}
	if paramType != "const AppConfig&" {
		t.Fatalf("cfg declared type = %q, want const AppConfig&", paramType)
	}
	var typedAsOK, returnsOK bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeTypedAs && edge.Kind != basetypes.EdgeReturns {
			continue
		}
		to := basetypes.ToNodeFromID(edge.To)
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

func TestExtractCppConceptConstraint(t *testing.T) {
	src := []byte(`template<typename T>
requires Sortable<T>
T identity(T value) { return value; }
`)
	result, err := NewCppExtractor().Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var genericID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindGenericParam && node.Name == "T" {
			genericID = node.ID
			if node.Meta == nil || node.Meta[basetypes.MetaBound] != "Sortable" {
				t.Fatalf("expected T bound Sortable, got %#v", node.Meta)
			}
		}
	}
	if genericID == "" {
		t.Fatal("expected constrained generic parameter T")
	}
	for _, edge := range result.Edges {
		if edge.From != genericID || edge.Kind != basetypes.EdgeTypedAs {
			continue
		}
		to := basetypes.ToNodeFromID(edge.To)
		if to.NodeKind == basetypes.KindType && to.Name == "Sortable" {
			return
		}
	}
	t.Fatal("expected T typed_as Sortable")
}

func TestExtractCppComplexCallbackParameters(t *testing.T) {
	src := []byte(`using Callback = int (*)(const std::string&, int);
void invoke(Callback cb, int (&values)[4], const char* name) {
    cb(name, values[0]);
}
`)
	result, err := NewCppExtractor().Extract("callback.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantTypes := map[string]string{"cb": "Callback", "values": "int (&)[4]", "name": "const char*"}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindParam {
			continue
		}
		want, ok := wantTypes[node.Name]
		if !ok {
			continue
		}
		got, _ := node.Meta[basetypes.MetaFieldType].(string)
		if got != want {
			t.Fatalf("parameter %s declared type = %q, want %q", node.Name, got, want)
		}
		delete(wantTypes, node.Name)
	}
	if len(wantTypes) != 0 {
		t.Fatalf("missing complex callback parameters: %#v", wantTypes)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeTypedAs {
			continue
		}
		if basetypes.ToNodeFromID(edge.To).NodeKind != basetypes.KindType {
			t.Fatalf("typed_as target kind = %q, edge=%#v", basetypes.ToNodeFromID(edge.To).NodeKind, edge)
		}
	}
}

// TestCppDefaultParameterKeepsOnlyDeclaredType excludes the default expression.
func TestCppDefaultParameterKeepsOnlyDeclaredType(t *testing.T) {
	const source = `void process(int value = 42, const int* next = nullptr) {}`
	result, err := NewCppExtractor().Extract("defaults.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"value": "int", "next": "const int*"}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindParam {
			continue
		}
		if expected, ok := want[node.Name]; ok {
			if got := node.Meta[basetypes.MetaFieldType]; got != expected {
				t.Fatalf("%s type=%v, want %s", node.Name, got, expected)
			}
			delete(want, node.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing defaulted parameters: %v", want)
	}
}
