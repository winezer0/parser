package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppPartialSourceKeepsCompleteDeclarations protects editor-time extraction from trailing invalid syntax.
func TestCppPartialSourceKeepsCompleteDeclarations(t *testing.T) {
	for _, tail := range []string{
		`void broken(int`, `void broken() { obj. }`, `void broken() { obj-> }`,
		`void broken() { obj.call( }`, `void broken() { return; }`,
		`class Broken { public: int`, `class Broken :`, `template<class T`,
		`void broken() { auto x = ; }`, `void broken() { int x, y; x = y; }`,
		`void broken() { int x; x++; --x; }`, `void broken() { obj.value++; --obj.value; }`,
		`void broken() { unknown[0] = value; }`, `void broken() { *unknown = value; }`,
		`void broken() { return unknown.field; }`, `void broken() { return (unknown); }`,
		`void broken() { return a ? b : c; }`, `void broken() { return unknown(); }`,
		`void broken() { consume(unknown.field); }`, `void broken() { consume([](){return 1;}()); }`,
		`void broken() { auto x = new Unknown; }`, `void broken() { auto x = new Unknown(1); }`,
		`void broken() { auto x = new Unknown{1}; }`, `void broken() { throw value; }`,
		`extern int value;`, `using Name = ;`, `namespace space {`,
		`void broken() { ::missing(); }`, `void broken() { function.template call<int>(); }`,
		`class Broken { public: Broken(); ~Broken(); operator bool() const; };`,
		`class Broken { public: Broken() {} ~Broken() {} operator bool() const { return true; } };`,
		`class Broken { int (*callback)(int); int values[3]; };`,
		`struct { int value; } instance;`, `union Value { int number; char letter; };`,
		`enum class Value : int { First=1 };`, `enum { First=1, Second };`,
		`template<int Count=1> class Broken {};`, `template<class... Ts> void broken(Ts... args) { consume(args...); }`,
		`class Broken { public: template<class T> T method(T value) { return value; } };`,
		`void broken(int (*callback)(int), int value) { callback(value); }`,
		`void broken(int input) { auto lambda=[input]() mutable { return input; }; lambda(); }`,
		`void broken(int input) { auto lambda=[&]() { return input; }; }`,
		`void broken(int input) { auto lambda=[](int value) { return value; }; lambda(input); }`,
		`int broken(int value) { try { return value; } catch(...) { throw; } }`,
		`void broken(int value) { switch(value) { case 1: consume(value); break; default: break; } }`,
		`void broken(int input) { int output = (input); consume(output); }`,
		`void broken(int input) { int output = input + input; consume(output); }`,
		`void broken(int input) { int output = input ? input : input; consume(output); }`,
	} {
		t.Run(tail, func(t *testing.T) {
			for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
				result, err := NewCppExtractorWithOptions(opts).Extract("partial.cpp", []byte("int Complete(int value) { return value; }\n"+tail), nil)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, node := range result.Nodes {
					if node.Kind == basetypes.KindFunction && node.Name == "Complete" {
						found = true
						if node.StartLine != 1 {
							t.Fatalf("complete declaration moved to %d", node.StartLine)
						}
					}
				}
				if !found {
					t.Fatal("complete declaration lost")
				}
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeCalls {
						target := result.EdgeTargetIdentity(edge)
						if target.Name == "" {
							t.Fatalf("unnamed call target=%s", edge.To)
						}
					}
				}
			}
		})
	}
}
