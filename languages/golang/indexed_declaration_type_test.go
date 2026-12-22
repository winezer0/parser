package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestIndexedDeclarationTypeKeepsStaticTypeSeparateFromValueProof covers source-owned and unknown container types.
func TestIndexedDeclarationTypeKeepsStaticTypeSeparateFromValueProof(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"field map", "package p\ntype Item struct{}\ntype Holder struct { items map[string]*Item }\nfunc (h *Holder) read(k string) { v := h.items[k]; _ = v }", "Item"},
		{"parameter map", "package p\ntype Item struct{}\nfunc read(items map[string]*Item,k string) { v := items[k]; _ = v }", "Item"},
		{"parameter slice", "package p\ntype Item struct{}\nfunc read(items []Item) { v := items[0]; _ = v }", "Item"},
		{"comma ok", "package p\ntype Item struct{}\ntype Holder struct { items map[string]*Item }\nfunc (h *Holder) read(k string) { v, ok := h.items[k]; _, _ = v, ok }", "Item"},
		{"foreign owner", "package p\nimport remote \"example.com/remote\"\ntype Holder struct { items map[string]int }\nfunc read(h *remote.Holder) { v := h.items[0]; _ = v }", ""},
		{"unknown local", "package p\nfunc values() map[string]int { return nil }\nfunc read() { items := values(); v := items[\"key\"]; _ = v }", ""},
		{"shadowed type", "package p\ntype Holder struct { items []string }\nfunc read() { type Holder struct { items []int }; var h *Holder; v := h.items[0]; _ = v }", "int"},
		{"later type does not rebind variable", "package p\ntype Holder struct { items []string }\nfunc read() { var h *Holder; type Holder struct { items []int }; v := h.items[0]; _ = v }", "string"},
		{"type shadowed by value", "package p\ntype Holder struct { items []string }\nfunc read(h *Holder) { Holder := 0; _ = Holder; v := h.items[0]; _ = v }", "string"},
		{"parameter named after type", "package p\ntype Holder struct { items []string }\nfunc read(Holder *Holder) { v := Holder.items[0]; _ = v }", "string"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractor().Extract("indexed.go", []byte(test.source), nil)
			require.NoError(t, err)
			locals := map[string]bool{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindLocal && node.Name == "v" {
					locals[node.ID] = true
				}
			}
			var got []string
			for _, edge := range result.Edges {
				if locals[edge.From] && edge.Kind == basetypes.EdgeTypedAs {
					got = append(got, basetypes.ToNodeFromID(edge.To).Name)
				}
			}
			if test.want == "" {
				require.Empty(t, got)
			} else {
				require.Equal(t, []string{test.want}, got)
			}
		})
	}
}
