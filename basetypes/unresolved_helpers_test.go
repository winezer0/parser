package basetypes

import (
	"testing"
)

func TestUnresolvedHelpers(t *testing.T) {
	t.Parallel()

	// Test the new unified UNRS:: format
	unrsName := string(MakeToNodeUNRESOLVED("AddNode").ToNodeID())
	unrsWild := string(MakeToNodeUNRESOLVED("*.Foo").ToNodeID())
	unrsImport := string(MakeToNodeUNRESOLVED("import::fmt").ToNodeID())

	cases := []struct {
		id     string
		isU    bool
		name   string
		prefix string
	}{
		// Unified UNRS:: format
		{unrsName, true, "AddNode", ""},
		{unrsWild, true, "*.Foo", ""},
		{unrsImport, true, "import::fmt", ""},
		// Non-stubs
		{"gortex/internal/graph/graph.go::Graph.AddNode", false, "", ""},
		{"", false, "", ""},
		{"stdlib::fmt::Errorf", false, "", ""},
		{"gortex::stdlib::fmt::Errorf", false, "", ""},
	}
	for _, c := range cases {
		if got := IsUnresolvedTarget(c.id); got != c.isU {
			t.Errorf("IsUnresolvedTarget(%q) = %v, want %v", c.id, got, c.isU)
		}
		if got := UnresolvedName(c.id); got != c.name {
			t.Errorf("UnresolvedName(%q) = %q, want %q", c.id, got, c.name)
		}
		if got := UnresolvedRepoPrefix(c.id); got != c.prefix {
			t.Errorf("UnresolvedRepoPrefix(%q) = %q, want %q", c.id, got, c.prefix)
		}
	}
}
