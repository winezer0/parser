package golang

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoConstantFactsBelongToConstantNodes rejects callable IDs in the constant side table.
func TestGoConstantFactsBelongToConstantNodes(t *testing.T) {
	for _, body := range []string{`return "a\x2fb"`, "return `raw\\name`", `return ""`, `return variable`} {
		t.Run(body, func(t *testing.T) {
			src := []byte("package demo\nconst Declared = \"declared\"\ntype Holder struct{}\nfunc name() string {" + body + "}\nfunc (Holder) method() string {" + body + "}\n")
			result, err := NewGoExtractor().Extract("constants.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			nodes := make(map[string]*basetypes.Node, len(result.Nodes))
			callables := make(map[string]basetypes.NodeKind)
			for _, node := range result.Nodes {
				nodes[node.ID] = node
				if node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod {
					callables[node.Name] = node.Kind
				}
			}
			wantCallables := map[string]basetypes.NodeKind{"name": basetypes.KindFunction, "method": basetypes.KindMethod}
			if !reflect.DeepEqual(callables, wantCallables) {
				t.Fatalf("callables=%v, want %v", callables, wantCallables)
			}
			values := make(map[string]string)
			for _, fact := range result.ConstValues {
				node := nodes[fact.NodeID]
				if node == nil || (node.Kind != basetypes.KindConstant && node.Kind != basetypes.KindEnumMember) {
					t.Fatalf("constant fact references a nonconstant node: fact=%+v node=%+v", fact, node)
				}
				values[node.Name] = fact.Value
			}
			if values["Declared"] != "declared" {
				t.Fatalf("declaration value lost: %v", values)
			}
		})
	}
}
