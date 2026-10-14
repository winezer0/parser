package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCDeclaratorRemovesOnlyDeclaredIdentifier preserves identical names in nested declarators.
func TestCDeclaratorRemovesOnlyDeclaredIdentifier(t *testing.T) {
	source := []byte(`struct Holder { int (*callback)(int callback); };
void apply(int (*callback)(int callback), int count[count]) {
    int (*local)(int local);
}
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("declarators.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[basetypes.NodeKind]map[string]string{
				basetypes.KindField: {"callback": "int (*)(int callback)"},
				basetypes.KindParam: {"callback": "int (*)(int callback)", "count": "int [count]"},
				basetypes.KindLocal: {"local": "int (*)(int local)"},
			}
			for _, node := range result.Nodes {
				byName := want[node.Kind]
				declared, ok := byName[node.Name]
				if !ok {
					continue
				}
				if got := node.Meta[basetypes.MetaFieldType]; got != declared {
					t.Errorf("%s %s type = %#v, want %q", node.Kind, node.Name, got, declared)
				}
				delete(byName, node.Name)
			}
			for kind, missing := range want {
				if len(missing) != 0 {
					t.Errorf("missing %s: %v", kind, missing)
				}
			}
		})
	}
}

// TestCReturnPointerQualifiers preserves qualifiers attached to each pointer level.
func TestCReturnPointerQualifiers(t *testing.T) {
	source := []byte(`int *const one(void) { return 0; }
int *volatile *two(void) { return 0; }
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("returns.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"one": "int *const", "two": "int *volatile *"}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReturns {
					continue
				}
				name := basetypes.ToNodeFromID(edge.From).Name
				declared, ok := want[name]
				if !ok {
					continue
				}
				if got := edge.Meta[basetypes.MetaDeclaredType]; got != declared {
					t.Errorf("%s return type = %#v, want %q", name, got, declared)
				}
				delete(want, name)
			}
			if len(want) != 0 {
				t.Errorf("missing return edges: %v", want)
			}
		})
	}
}
