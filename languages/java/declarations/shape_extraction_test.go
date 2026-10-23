package declarations_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestExtractFunctionShape tests function shape extraction (parameters, return type, generics)
func TestExtractFunctionShape(t *testing.T) {
	src := []byte(`public class GenericService<T> {
    public <E> List<E> process(List<E> input, String name) {
        return null;
    }
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Check parameter nodes
	hasParam := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam {
			hasParam = true
			break
		}
	}
	if !hasParam {
		t.Error("expected param node not found")
	}

	// Check generic parameter nodes
	hasGenericParam := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam {
			hasGenericParam = true
			break
		}
	}
	if !hasGenericParam {
		t.Error("expected generic param node not found")
	}

	// Check return type edges
	hasReturnEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturns {
			hasReturnEdge = true
			break
		}
	}
	if !hasReturnEdge {
		t.Error("expected returns edge not found")
	}
}

// TestExtractAnonymousClass tests anonymous class extraction
func TestExtractAnonymousClass(t *testing.T) {
	src := []byte(`public class UserService {
    public void process() {
        Runnable r = new Runnable() {
            @Override
            public void run() {
                System.out.println("hello");
            }
        };
    }
}`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasAnonymousClass := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Meta != nil {
			if anon, ok := n.Meta[basetypes.MetaAnonymous].(bool); ok && anon {
				hasAnonymousClass = true
				break
			}
		}
	}
	if !hasAnonymousClass {
		t.Error("expected anonymous class node not found")
	}
}
