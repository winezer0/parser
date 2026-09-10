package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTypeScriptDeclaredTypeShapes(t *testing.T) {
	src := []byte(`interface User { name: string }
function named(value: User): Promise<User> { throw new Error(); }
function untyped(value) { return value; }
function union(value: User | null): User & object { throw new Error(); }
function array(value: User[]): [User, User] { return [value[0], value[0]]; }
`)
	result, err := NewTypeScriptExtractor().Extract("types.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"value@2": "User", "named@return": "Promise"}
	for _, edge := range result.Edges {
		if edge == nil || (edge.Kind != basetypes.EdgeTypedAs && edge.Kind != basetypes.EdgeReturns) {
			continue
		}
		from := basetypes.ToNodeFromID(edge.From)
		key := from.Name + "@return"
		if edge.Kind == basetypes.EdgeTypedAs {
			key = from.Name + "@" + lineKey(from.StartLine)
		}
		if key == "value@3" || key == "value@4" || key == "value@5" || key == "union@return" || key == "array@return" {
			t.Fatalf("non-named TypeScript declaration emitted edge: key=%s edge=%#v", key, edge)
		}
		if expected, ok := want[key]; ok {
			if target := basetypes.ToNodeFromID(edge.To); target.Name != expected {
				t.Fatalf("%s target = %q, want %q", key, target.Name, expected)
			}
			delete(want, key)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing TypeScript declared type edges: %#v", want)
	}
	refs := map[string]bool{}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeReferences && edge.Meta[basetypes.MetaRefContext] == basetypes.RefContextType {
			refs[basetypes.ToNodeFromID(edge.To).Name] = true
		}
	}
	if !refs["User"] {
		t.Fatalf("composite TypeScript references = %#v", refs)
	}
}

func lineKey(line int) string {
	switch line {
	case 2:
		return "2"
	case 3:
		return "3"
	case 4:
		return "4"
	case 5:
		return "5"
	default:
		return "other"
	}
}
