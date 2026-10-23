package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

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
			if fact.BindingKind != basetypes.ImportBindingKindWildcard || fact.LocalName != "" || fact.ImportedName != "*" {
				t.Fatalf("wildcard binding = %#v", fact)
			}
			return
		}
	}
	t.Fatal("expected Java wildcard import binding")
}

func TestExtractSpringRouteToHandler(t *testing.T) {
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
		target := basetypes.ToNodeFromID(edge.To)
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
		target := basetypes.ToNodeFromID(edge.To)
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
