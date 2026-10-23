package declarations_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestJavaImplementsGenericAndImportedInterfaces checks declared interface targets.
func TestJavaImplementsGenericAndImportedInterfaces(t *testing.T) {
	src := []byte(`import external.Reader;
interface Local<T> {}
class Worker implements Reader, Local<String> {}`)
	result, err := java.NewJavaExtractor().Extract("Worker.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"Reader": false, "Local": false}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeImplements {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if _, ok := want[target.Name]; !ok {
			t.Errorf("unexpected interface target: %#v", target)
			continue
		}
		want[target.Name] = true
		if target.Name == "Reader" && target.IsResolved {
			t.Errorf("imported Reader was falsely resolved")
		}
		if target.Name == "Reader" && target.PkgName != "external.Reader" {
			t.Errorf("Reader import package=%q", target.PkgName)
		}
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("missing implements edge to %s", name)
		}
	}
}

// TestJavaQualifiedInterfacesKeepPackageIdentity checks same-name qualified interfaces.
func TestJavaQualifiedInterfacesKeepPackageIdentity(t *testing.T) {
	src := []byte(`class Worker implements alpha.Reader, beta.Reader<String> {}`)
	result, err := java.NewJavaExtractor().Extract("Worker.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"alpha.Reader": false, "beta.Reader": false}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeImplements {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		identity := target.PkgName
		if identity == "" {
			identity = target.Name
		}
		if _, ok := want[identity]; !ok {
			t.Errorf("unexpected target: %+v", target)
			continue
		}
		want[identity] = true
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("missing qualified interface %s", name)
		}
	}
}

// TestJavaQualifiedSuperclassKeepsPackageIdentity checks extends targets.
func TestJavaQualifiedSuperclassKeepsPackageIdentity(t *testing.T) {
	src := []byte(`class Worker extends alpha.Base {}`)
	result, err := java.NewJavaExtractor().Extract("Worker.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeExtends {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "Base" || target.PkgName != "alpha.Base" {
			t.Fatalf("qualified superclass target=%+v", target)
		}
		return
	}
	t.Fatal("missing extends edge")
}
