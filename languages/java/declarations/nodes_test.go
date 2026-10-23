package declarations_test

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestFunctionNode tests function node extraction
func TestJavaFunctionNode(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantName string
		wantKind basetypes.NodeKind
	}{
		{
			name:     "public static method",
			src:      "public class App {\n    public static String greet(String name) {\n        return \"Hello\";\n    }\n}\n",
			wantName: "greet",
			wantKind: basetypes.KindMethod,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := java.NewJavaExtractor()
			result, err := extractor.Extract("test.java", []byte(tt.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, n := range result.Nodes {
				if n.Kind == tt.wantKind && n.Name == tt.wantName {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected %s node '%s' not found", tt.wantKind, tt.wantName)
			}
		})
	}
}

// TestJavaClassNode tests class node extraction
func TestJavaClassNode(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantClass string
	}{
		{
			name:      "public class",
			src:       "public class User {\n    private String name;\n}\n",
			wantClass: "User",
		},
		{
			name:      "generic class",
			src:       "public class Box<T> {\n    private T item;\n}\n",
			wantClass: "Box",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := java.NewJavaExtractor()
			result, err := extractor.Extract("test.java", []byte(tt.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindType && n.Name == tt.wantClass {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected class node '%s' not found", tt.wantClass)
			}
		})
	}
}

// TestJavaFieldNode tests field node extraction
func TestJavaFieldNode(t *testing.T) {
	src := []byte(`public class User {
    private String name;
    public int age;
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	fieldNames := map[string]bool{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			fieldNames[n.Name] = true
		}
	}
	if !fieldNames["name"] {
		t.Error("expected field 'name' not found")
	}
	if !fieldNames["age"] {
		t.Error("expected field 'age' not found")
	}
}

// TestJavaInterfaceNode tests interface node extraction
func TestJavaInterfaceNode(t *testing.T) {
	src := []byte(`public interface Runner {
    String run(String cmd);
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Runner" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected interface node 'Runner' not found")
	}
}

// TestJavaExtendsImplements tests extends and implements edges
func TestJavaExtendsImplements(t *testing.T) {
	src := []byte(`interface Runner {
    String run(String cmd);
}

class BaseRunner implements Runner {
    public String run(String cmd) { return cmd; }
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasImplements bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImplements {
			hasImplements = true
			break
		}
	}
	if !hasImplements {
		t.Error("expected implements edge")
	}
}

// TestJavaAnnotationEdges tests annotation edges
func TestJavaAnnotationEdges(t *testing.T) {
	src := []byte(`import org.springframework.web.bind.annotation.GetMapping;

class Controller {
    @GetMapping("/api")
    public String get() { return "ok"; }
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasAnnotated bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeAnnotated {
			hasAnnotated = true
			if strings.HasPrefix(e.To, "UNRS::") {
				t.Fatalf("expected resolved annotation target, got %q", e.To)
			}
			if !javaTestHasNodeID(result.Nodes, e.To) {
				t.Fatalf("expected annotation node for target %q", e.To)
			}
			break
		}
	}
	if !hasAnnotated {
		t.Error("expected annotated edge for @GetMapping")
	}
}

func javaTestHasNodeID(nodes []*basetypes.Node, id string) bool {
	for _, node := range nodes {
		if node != nil && node.ID == id {
			return true
		}
	}
	return false
}

// TestJavaDefinesEdge tests defines edge
func TestJavaDefinesEdge(t *testing.T) {
	src := []byte(`public class App {
    public void run() {}
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var classID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "App" {
			classID = n.ID
			break
		}
	}
	if classID == "" {
		t.Fatal("expected class node 'App'")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeDefines && e.To == classID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected defines edge for 'App' not found")
	}
}

// TestJavaImportBindings tests import bindings.
func TestJavaImportBindings(t *testing.T) {
	src := []byte(`import java.util.List;
import java.util.Map;
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 2 || result.ImportBindingFacts[0].ImportedName != "List" || result.ImportBindingFacts[1].ImportedName != "Map" {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}

// TestJavaVisibility tests visibility extraction
func TestJavaVisibility(t *testing.T) {
	src := []byte(`public class App {
    private String secret;
    public String name;
    protected int count;
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	visMap := map[string]string{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Meta != nil {
			if v, ok := n.Meta[basetypes.MetaVisibility].(string); ok {
				visMap[n.Name] = v
			}
		}
	}
	if visMap["secret"] != "private" {
		t.Errorf("expected secret to be private, got %q", visMap["secret"])
	}
	if visMap["name"] != "public" {
		t.Errorf("expected name to be public, got %q", visMap["name"])
	}
}
