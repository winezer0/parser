package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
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
			extractor := NewJavaExtractor()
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
			extractor := NewJavaExtractor()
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
	extractor := NewJavaExtractor()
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

func TestExtractMemberCallPreservesParameterReceiverType(t *testing.T) {
	src := []byte(`class Alpha { void run() {} }

class Invoker {
    void invoke(Alpha worker) { worker.run(); }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta == nil {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
			return
		}
	}
	t.Fatal("expected member call receiver type Alpha")
}

func TestExtractMemberCallPreservesLocalReceiverType(t *testing.T) {
	src := []byte(`class Alpha { void run() {} }
class Invoker {
    void invoke() {
        Alpha worker = new Alpha();
        worker.run();
    }
}
`)
	result, err := NewJavaExtractor().Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
			return
		}
	}
	t.Fatal("expected local receiver type Alpha")
}

func TestExtractEnumMethodArgCount(t *testing.T) {
	src := []byte(`enum Box {
    VALUE;
    void run(int value) {}
}
`)
	result, err := NewJavaExtractor().Extract("Box.java", src, nil)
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
	extractor := NewJavaExtractor()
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

// TestExtractImport tests import extraction
func TestExtractImport(t *testing.T) {
	src := []byte(`import java.util.List;

public class User {
    private List<String> names;
}

`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasImportEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports {
			hasImportEdge = true
			break
		}
	}
	if !hasImportEdge {
		t.Fatal("expected import edge not found")
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "java/util/List" || result.ImportBindingFacts[0].ImportedName != "List" {
		t.Fatalf("unexpected import binding facts: %#v", result.ImportBindingFacts)
	}
}

func TestExtractWildcardImportBinding(t *testing.T) {
	result, err := NewJavaExtractor().Extract("test.java", []byte(`import java.util.*;

class User { List<String> values; }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "java/util/*" {
			if fact.BindingKind != basetypes.ImportBindingKindWildcard || fact.LocalName != "*" || fact.ImportedName != "*" {
				t.Fatalf("wildcard binding = %#v", fact)
			}
			return
		}
	}
	t.Fatal("expected Java wildcard import binding")
}

// TestExtractEnum tests enum extraction
func TestExtractEnum(t *testing.T) {
	src := []byte(`public enum Color {
    RED, GREEN, BLUE
}
`)
	extractor := NewJavaExtractor()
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
	extractor := NewJavaExtractor()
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
	extractor := NewJavaExtractor()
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
	extractor := NewJavaExtractor()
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

func TestExtractSpringRouteDispatches(t *testing.T) {
	src := []byte(`import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class CmdController {
    @GetMapping("/")
    public String exec(String cmd) {
        return cmd;
    }
}

`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	methodID := findJavaTestNodeID(result, basetypes.KindMethod, "exec")
	eventID := findJavaTestNodeID(result, basetypes.KindEvent, "/")
	if methodID == "" {
		t.Fatal("expected method node 'exec' not found")
	}
	if eventID == "" {
		t.Fatal("expected event node '/' not found")
	}

	expectedEventID := basetypes.ToNode{
		FilePath:   "test.java",
		Name:       "/",
		NodeKind:   basetypes.KindEvent,
		StartLine:  6,
		StartCol:   0,
		Language:   basetypes.LanguageJava,
		IsResolved: true,
	}.ToNodeID()
	if eventID != expectedEventID {
		t.Fatalf("event ID mismatch: want %s, got %s", expectedEventID, eventID)
	}

	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeProvides && edge.From == methodID && edge.To == eventID {
			return
		}
	}
	t.Fatalf("expected provides edge from %s to %s", methodID, eventID)
}

func TestExtractSpringRouteRegistrationDoesNotEmitCall(t *testing.T) {
	result, err := NewJavaExtractor().Extract("test.java", []byte(`import org.springframework.web.bind.annotation.GetMapping;

class UsersController {
    @GetMapping("/users")
    String listUsers() { return "ok"; }
}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls {
			t.Fatalf("Spring route registration emitted EdgeCalls: %#v", edge)
		}
	}
}

// TestExtractSpringRoutePathForms verifies positional and named path forms in Spring route annotations.
func TestExtractSpringRoutePathForms(t *testing.T) {
	tests := []struct {
		name       string
		annotation string
		wantPath   string
	}{
		{name: "positional", annotation: `@GetMapping("/exec")`, wantPath: "/exec"},
		{name: "named value", annotation: `@GetMapping(value = "/users")`, wantPath: "/users"},
		{name: "named path", annotation: `@GetMapping(path = "/health")`, wantPath: "/health"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte("import org.springframework.web.bind.annotation.GetMapping;\n" +
				"class Controller {\n" + tt.annotation + "\nString handle() { return \"ok\"; }\n}\n")
			result, err := NewJavaExtractor().Extract("test.java", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := findJavaTestNodeID(result, basetypes.KindEvent, tt.wantPath); got == "" {
				t.Fatalf("expected route event %q", tt.wantPath)
			}
			if tt.wantPath != "/" && findJavaTestNodeID(result, basetypes.KindEvent, "/") != "" {
				t.Fatal("unexpected fallback route event '/' present")
			}
		})
	}
}

func findJavaTestNodeID(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) string {
	for _, node := range result.Nodes {
		if node.Kind == kind && node.Name == name {
			return node.ID
		}
	}
	return ""
}

// TestExtractThrows tests throws edge extraction
func TestExtractThrows(t *testing.T) {
	src := []byte(`public class UserService {
    public void saveUser() throws IOException, SQLException {
        // implementation
    }
}
`)
	extractor := NewJavaExtractor()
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

func TestExtractRuntimeExecReceiverType(t *testing.T) {
	src := []byte(`public class VulnParent {
    public String exec(String cmd) {
        Runtime.getRuntime().exec(cmd);
        return cmd;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("VulnParent.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 3 {
			continue
		}
		target := basetypes.ParseUnifiedNodeID(edge.To)
		if target.Method != "exec" {
			continue
		}
		if edge.Meta == nil || edge.Meta[basetypes.MetaReceiverType] != "Runtime" {
			t.Fatalf("expected Runtime.exec receiver_type=Runtime, got meta=%#v to=%s", edge.Meta, edge.To)
		}
		if got := edge.Meta[basetypes.MetaReceiverEvidence]; got != basetypes.ReceiverEvidenceExplicit {
			t.Fatalf("expected explicit receiver evidence, got %v", got)
		}
		return
	}
	t.Fatal("expected Runtime.exec call edge not found")
}

// TestExtractStaticMethodReceiverType verifies that static method calls record the receiver type.
func TestExtractStaticMethodReceiverType(t *testing.T) {
	src := []byte(`import org.springframework.boot.SpringApplication;

public class Application {
    public static void main(String[] args) {
        SpringApplication.run(Application.class, args);
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("Application.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 5 {
			continue
		}
		target := basetypes.ParseUnifiedNodeID(edge.To)
		if target.Method != "run" {
			continue
		}
		if edge.Meta == nil || edge.Meta[basetypes.MetaReceiverType] != "SpringApplication" {
			t.Fatalf("expected SpringApplication.run receiver_type=SpringApplication, got meta=%#v to=%s", edge.Meta, edge.To)
		}
		if got := edge.Meta[basetypes.MetaReceiverEvidence]; got != basetypes.ReceiverEvidenceExplicit {
			t.Fatalf("expected explicit receiver evidence, got %v", got)
		}
		return
	}
	t.Fatal("expected SpringApplication.run call edge not found")
}
