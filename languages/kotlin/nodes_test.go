package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinClassNode test class node extraction
func TestKotlinClassNode(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantClass string
	}{
		{
			name:      "simple class",
			src:       "class User {\n    var name: String = \"\"\n}\n",
			wantClass: "User",
		},
		{
			name:      "data class",
			src:       "data class Result(val code: Int, val message: String)\n",
			wantClass: "Result",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
			result, err := extractor.Extract("test.kt", []byte(tt.src), nil)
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

// TestKotlinFunctionNode tests the top-level function node
func TestKotlinFunctionNode(t *testing.T) {
	src := []byte(`fun greet(name: String): String {
    return "Hello, $name!"
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "greet" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'greet' not found")
	}
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(1) {
		t.Fatalf("expected arg count 1, got %#v", funcNode.ArgCount)
	}
}

// TestKotlinMethodNode test method node
func TestKotlinMethodNode(t *testing.T) {
	src := []byte(`class Service {
    fun run(cmd: String): String {
        return cmd
    }
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "run" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'run' not found")
	}
	if methodNode.Meta == nil || methodNode.Meta[basetypes.MetaReceiver] != "Service" {
		t.Fatalf("expected receiver 'Service', got %#v", methodNode.Meta)
	}
}

// TestKotlinObjectNode test object declaration
func TestKotlinObjectNode(t *testing.T) {
	src := []byte(`object Config {
    val MAX_SIZE = 1024
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Config" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected object node 'Config' not found")
	}
}

// TestKotlinInterfaceNode test interface node
func TestKotlinInterfaceNode(t *testing.T) {
	src := []byte(`interface Runner {
    fun run(cmd: String): String
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var interfaceID, methodID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Runner" {
			interfaceID = n.ID
		}
		if n.Kind == basetypes.KindMethod && n.Name == "run" {
			methodID = n.ID
		}
	}
	if interfaceID == "" {
		t.Fatal("expected interface node 'Runner' not found")
	}
	if methodID == "" {
		t.Fatal("expected interface method 'run' not found")
	}
	assertKotlinEdge(t, result, basetypes.EdgeMemberOf, methodID, interfaceID)
}

// TestKotlinDefinesEdge test defines edges
func TestKotlinDefinesEdge(t *testing.T) {
	src := []byte(`fun ping(): String = "pong"
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "ping" {
			funcID = n.ID
			break
		}
	}
	if funcID == "" {
		t.Fatal("expected function node 'ping'")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeDefines && e.To == funcID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected defines edge for 'ping' not found")
	}
}

// TestKotlinImportBindings tests import bindings.
func TestKotlinImportBindings(t *testing.T) {
	src := []byte(`import java.util.List
import java.util.Map
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 2 || result.ImportBindingFacts[0].ImportedName != "List" || result.ImportBindingFacts[1].ImportedName != "Map" {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}

// TestKotlinPropertyNode test property node
func TestKotlinPropertyNode(t *testing.T) {
	src := []byte(`class Config {
    val name: String = "default"
    var count: Int = 0
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	propNames := map[string]bool{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			propNames[n.Name] = true
		}
	}
	if !propNames["name"] {
		t.Error("expected property 'name' not found")
	}
	if !propNames["count"] {
		t.Error("expected property 'count' not found")
	}
}

func TestKotlinCompanionObjectMethodResolution(t *testing.T) {
	src := []byte(`class App private constructor(val name: String) {
    companion object {
        fun create(name: String): App {
            return App(name)
        }
    }

    fun transform(data: String): String {
        return data
    }
}

fun main() {
    val app = App.create("demo")
    val result = app.transform("hello")
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	appType := kotlinFindNode(result, basetypes.KindType, "App")
	createMethod := kotlinFindNode(result, basetypes.KindMethod, "create")
	appLocal := kotlinFindNode(result, basetypes.KindLocal, "app")
	if appType == nil || createMethod == nil || appLocal == nil {
		t.Fatal("expected App type, create method and app local")
	}
	if createMethod.TypeName != "App" {
		t.Fatalf("expected create receiver App, got %s", createMethod.TypeName)
	}
	if createMethod.Meta[basetypes.MetaDispatch] != basetypes.MetaDispatchStatic {
		t.Fatalf("expected static dispatch meta, got %#v", createMethod.Meta)
	}

	assertKotlinEdge(t, result, basetypes.EdgeMemberOf, createMethod.ID, appType.ID)
	assertKotlinEdge(t, result, basetypes.EdgeReturns, createMethod.ID, appType.ID)
	assertKotlinEdge(t, result, basetypes.EdgeReturnsTo, appType.ID, createMethod.ID)
	assertKotlinEdge(t, result, basetypes.EdgeCalls, "", createMethod.ID)
	assertKotlinEdge(t, result, basetypes.EdgeReturnsTo, createMethod.ID, appLocal.ID)
	assertKotlinEdge(t, result, basetypes.EdgeReturnsTo, createMethod.ID, appLocal.ID)
}

func kotlinFindNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range result.Nodes {
		if node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}

func assertKotlinEdge(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.EdgeKind, from, to string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge.Kind != kind {
			continue
		}
		if from != "" && edge.From != from {
			continue
		}
		if to != "" && edge.To != to {
			continue
		}
		return
	}
	t.Fatalf("expected %s edge from %q to %q", kind, from, to)
}
