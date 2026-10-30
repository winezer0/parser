package tsmgr

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestReferenceParameterBindings retains declaration-side reference categories and ordinary parameter positions.
func TestReferenceParameterBindings(t *testing.T) {
	for _, test := range []struct {
		extension, source string
		want              []string
	}{
		{".php", "<?php function target(&$first, $second) {}", []string{"first:1:by_reference", "second:2:positional_or_keyword"}},
		{".cs", "class C { static void Target(ref string first, in string second, out string third, string last) { third = last; } }", []string{"first:1:by_reference", "second:2:by_reference", "third:3:by_reference", "last:4:positional_or_keyword"}},
		{".cpp", "void target(int& first, const int&& second, int (*callback)(int), int last) {}", []string{"first:1:by_reference", "second:2:by_reference", "callback:3:", "last:4:"}},
	} {
		t.Run(test.extension, func(t *testing.T) {
			registry := NewRegistry()
			if err := registry.RegisterAll(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := registry.Close(); err != nil {
					t.Error(err)
				}
			})
			extractor, ok := registry.GetByExtension(test.extension)
			if !ok {
				t.Fatal("grammar unavailable")
			}
			result, err := extractor.Extract("sample"+test.extension, []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindParam {
					continue
				}
				kind, _ := node.Meta[basetypes.MetaParameterKind].(string)
				got = append(got, fmt.Sprintf("%s:%v:%s", node.Name, node.Meta[basetypes.MetaPosition], kind))
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("parameters=%q want=%q", got, test.want)
			}
		})
	}
}
