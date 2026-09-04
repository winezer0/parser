package basetypes

import "testing"

func TestEdgeKeyIncludesImportAlias(t *testing.T) {
	base := &Edge{From: "file", To: "pkg", Kind: EdgeImports, SourceFile: "main.go", Line: 1, Alias: "alpha"}
	other := *base
	other.Alias = "beta"
	if EdgeKeyOf(base) == EdgeKeyOf(&other) {
		t.Fatal("import aliases must distinguish edge identity")
	}
}

func TestEdgeKeyIgnoresAliasForNonImportEdges(t *testing.T) {
	base := &Edge{From: "file", To: "fn", Kind: EdgeCalls, SourceFile: "main.go", Line: 1, Alias: "not-an-import-alias"}
	other := *base
	other.Alias = "another-alias"
	if EdgeKeyOf(base) != EdgeKeyOf(&other) {
		t.Fatal("non-import aliases must not affect edge identity")
	}
}

func TestEdgeKeyIncludesSourceColumn(t *testing.T) {
	base := &Edge{From: "caller", To: "callee", Kind: EdgeCalls, SourceFile: "main.go", Line: 7, SourceCol: 3}
	other := *base
	other.SourceCol = 19
	if EdgeKeyOf(base) == EdgeKeyOf(&other) {
		t.Fatal("same-line occurrences at different columns must have distinct identities")
	}
}
