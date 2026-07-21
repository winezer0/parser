package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractClass 测试类提取
func TestExtractClass(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		expectClass string
		expectKind  string
	}{
		{
			name: "简单类",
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
			name: "带泛型的类",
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

// TestExtractMethod 测试方法提取
func TestExtractMethod(t *testing.T) {
	tests := []struct {
		name         string
		src          string
		expectMethod string
	}{
		{
			name: "简单方法",
			src: `public class User {
    public String getName() {
        return "user";
    }
}`,
			expectMethod: "getName",
		},
		{
			name: "带参数的方法",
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
			if n.ArgCount == nil || *n.ArgCount != 2 {
				t.Fatalf("expected arg count 2, got %#v", n.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected method node 'add' not found")
}

// TestExtractInterface 测试接口提取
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

// TestExtractImport 测试导入提取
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
}

// TestExtractEnum 测试枚举提取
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

// TestExtractExtends 测试继承边提取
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

// TestExtractImplements 测试实现边提取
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

// TestExtractAnnotations 测试注解边提取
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

func TestExtractSpringRouteHandlesRoute(t *testing.T) {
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
		if edge.Kind == basetypes.EdgeHandlesRoute && edge.From == methodID && edge.To == eventID {
			return
		}
	}
	t.Fatalf("expected handles_route edge from %s to %s", methodID, eventID)
}

// TestExtractSpringRoutePathForms 验证 Spring 路由注解的位置和命名路径。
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

// TestExtractThrows 测试 throws 边提取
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
		return
	}
	t.Fatal("expected Runtime.exec call edge not found")
}

// TestExtractStaticMethodReceiverType 验证静态方法调用会记录接收者类型。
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
		return
	}
	t.Fatal("expected SpringApplication.run call edge not found")
}
