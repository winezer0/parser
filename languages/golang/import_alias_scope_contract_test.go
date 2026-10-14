package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoImportedCallAliasIsNotUsedWhenShadowedByParameter(t *testing.T) {
	source := []byte(`package sample
import "fmt"
func run(fmt interface{ Println(string) }) { fmt.Println("local") }
`)
	result, err := NewGoExtractor().Extract("main.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		caller := basetypes.ToNodeFromID(edge.From)
		if caller.Name != "run" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "Println" {
			continue
		}
		if target.NodeKind != basetypes.KindMethod || target.PkgName != "" || target.IsResolved {
			t.Fatalf("shadowed fmt.Println target = %#v, want unresolved method without imported package", target)
		}
		if edge.Meta[basetypes.MetaReceiver] != "fmt" {
			t.Fatalf("shadowed fmt.Println receiver = %#v, want local receiver fmt", edge.Meta)
		}
		return
	}
	t.Fatal("missing fmt.Println call edge")
}

func TestGoImportedCallAliasVisibilityFollowsNestedBlockScope(t *testing.T) {
	source := []byte(`package sample
import "fmt"
func run() {
	{
		var fmt interface{ Println() }
		fmt.Println()
	}
	fmt.Println()
}
`)
	result, err := NewGoExtractor().Extract("main.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seenShadowed, seenRestored := false, false
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		caller := basetypes.ToNodeFromID(edge.From)
		if caller.Name != "run" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "Println" {
			continue
		}
		switch edge.Line {
		case 6:
			seenShadowed = true
			if target.NodeKind != basetypes.KindMethod || target.PkgName != "" || edge.Meta[basetypes.MetaReceiver] != "fmt" {
				t.Fatalf("inner shadow call = target:%#v meta:%#v", target, edge.Meta)
			}
		case 8:
			seenRestored = true
			if target.NodeKind != basetypes.KindFunction || target.PkgName != "fmt" || edge.Meta[basetypes.MetaImportPath] != "fmt" {
				t.Fatalf("outer import call = target:%#v meta:%#v", target, edge.Meta)
			}
		}
	}
	if !seenShadowed || !seenRestored {
		t.Fatalf("nested import alias calls missing: shadowed=%v restored=%v", seenShadowed, seenRestored)
	}
}

func TestGoImportAliasRemainsVisibleInLocalDeclarationInitializer(t *testing.T) {
	tests := []struct {
		name        string
		declaration string
	}{
		{name: "short declaration", declaration: `fmt := fmt.Sprintf("%s", "local")`},
		{name: "var declaration", declaration: `var fmt = fmt.Sprintf("%s", "local")`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte("package sample\nimport \"fmt\"\nfunc run() {\n" + test.declaration + "\nfmt.Println()\n}\n")
			result, err := NewGoExtractor().Extract("main.go", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			seenImport, seenShadow := false, false
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls {
					continue
				}
				caller := basetypes.ToNodeFromID(edge.From)
				if caller.Name != "run" {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				switch target.Name {
				case "Sprintf":
					seenImport = true
					if target.NodeKind != basetypes.KindFunction || target.PkgName != "fmt" {
						t.Fatalf("initializer call target = %#v, want imported fmt function", target)
					}
				case "Println":
					seenShadow = true
					if target.NodeKind != basetypes.KindMethod || target.PkgName != "" {
						t.Fatalf("post-declaration call target = %#v, want local method", target)
					}
				}
			}
			if !seenImport || !seenShadow {
				t.Fatalf("calls: initializer imported=%v, post-declaration shadowed=%v", seenImport, seenShadow)
			}
		})
	}
}
