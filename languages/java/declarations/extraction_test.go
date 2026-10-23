package declarations_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestExtractClass tests class extraction
func TestExtractClass(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		expectClass string
		expectKind  string
	}{
		{
			name: "simple class",
			src: `public class User {
    private String name;
    
    public String getName() {
        return name;
    }
}`,
			expectClass: "User",
			expectKind:  string(basetypes.KindType),
		},
		{
			name: "generic class",
			src: `public class Container<T> {
    private T value;
}`,
			expectClass: "Container",
			expectKind:  string(basetypes.KindType),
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
				if n.Kind == basetypes.KindType && n.Name == tt.expectClass {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected class node '%s' not found", tt.expectClass)
			}
		})
	}
}

// TestExtractMethod tests method extraction
func TestExtractMethod(t *testing.T) {
	tests := []struct {
		name         string
		src          string
		expectMethod string
	}{
		{
			name: "simple method",
			src: `public class User {
    public String getName() {
        return "user";
    }
}`,
			expectMethod: "getName",
		},
		{
			name: "method with parameters",
			src: `public class Calculator {
    public int add(int a, int b) {
        return a + b;
    }
}`,
			expectMethod: "add",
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
				if n.Kind == basetypes.KindMethod && n.Name == tt.expectMethod {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected method node '%s' not found", tt.expectMethod)
			}
		})
	}
}

func TestExtractMethodArgCount(t *testing.T) {
	src := []byte(`public class Calculator {
    public int add(int a, int b) {
        return a + b;
    }
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "add" {
			if n.ArgCount == nil || !n.ArgCount.Contains(2) {
				t.Fatalf("expected arg count 2, got %#v", n.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected method node 'add' not found")
}

func TestExtractEnumMethodArgCount(t *testing.T) {
	src := []byte(`enum Box {
    VALUE;
    void run(int value) {}
}
`)
	result, err := java.NewJavaExtractor().Extract("Box.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindMethod && node.Name == "run" {
			if node.ArgCount == nil || node.ArgCount.String() != "1" {
				t.Fatalf("enum method ArgCount = %#v, want 1", node.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected enum method node run")
}

// TestExtractInterface tests interface extraction
func TestExtractInterface(t *testing.T) {
	src := []byte(`public interface Reader {
    void read(byte[] buffer);
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Reader" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'Reader' not found")
	}
}

// TestExtractEnum tests enum extraction
func TestExtractEnum(t *testing.T) {
	src := []byte(`public enum Color {
    RED, GREEN, BLUE
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Color" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum node 'Color' not found")
	}
}

// TestExtractExtends tests extends edge extraction
func TestExtractExtends(t *testing.T) {
	src := []byte(`public class Child extends Parent {
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasExtendsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeExtends {
			hasExtendsEdge = true
			break
		}
	}
	if !hasExtendsEdge {
		t.Error("expected extends edge not found")
	}
}

// TestExtractImplements tests implements edge extraction
func TestExtractImplements(t *testing.T) {
	src := []byte(`public class User implements Serializable {
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasImplementsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImplements {
			hasImplementsEdge = true
			break
		}
	}
	if !hasImplementsEdge {
		t.Error("expected implements edge not found")
	}
}

// TestExtractAnnotations tests annotation edge extraction
func TestExtractAnnotations(t *testing.T) {
	src := []byte(`@RestController
public class UserController {
    
    @GetMapping("/users")
    public List<User> getUsers() {
        return null;
    }
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasAnnotationEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeAnnotated {
			hasAnnotationEdge = true
			break
		}
	}
	if !hasAnnotationEdge {
		t.Error("expected annotation edge not found")
	}
}

// TestExtractThrows tests throws edge extraction
func TestExtractThrows(t *testing.T) {
	src := []byte(`public class UserService {
    public void saveUser() throws IOException, SQLException {
        // implementation
    }
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	throwsCount := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeThrows {
			throwsCount++
		}
	}
	if throwsCount < 1 {
		t.Error("expected at least one throws edge")
	}
}
