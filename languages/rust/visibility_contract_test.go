package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustRestrictedCallableVisibility checks public scope facts from Rust declarations.
func TestRustRestrictedCallableVisibility(t *testing.T) {
	src := []byte(`pub(crate) fn crate_only() {}
pub(super) fn parent_only() {}
pub(in crate::inner) fn inner_only() {}
pub(in self::nested) fn nested_only() {}
pub(in super::nested) fn sibling_only() {}
`)
	result, err := NewRustExtractor().Extract("visibility.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]struct {
		visibility string
		scope      basetypes.AccessScopeKind
		root       string
	}{
		"crate_only":   {basetypes.VisibilityInternal, basetypes.AccessScopeCrate, ""},
		"parent_only":  {basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootParentModule},
		"inner_only":   {basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootCratePrefix + "inner"},
		"nested_only":  {basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootCurrentPrefix + "nested"},
		"sibling_only": {basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootParentPrefix + "nested"},
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction {
			continue
		}
		expected, ok := want[node.Name]
		if !ok {
			continue
		}
		if node.Meta[basetypes.MetaVisibility] != expected.visibility {
			t.Errorf("%s visibility: %v", node.Name, node.Meta[basetypes.MetaVisibility])
		}
		if len(node.AccessScopes) != 1 || node.AccessScopes[0].Scope != expected.scope || node.AccessScopes[0].Root != expected.root {
			t.Errorf("%s access scopes: %#v", node.Name, node.AccessScopes)
		}
		delete(want, node.Name)
	}
	if len(want) != 0 {
		t.Fatalf("missing functions: %#v", want)
	}
}
