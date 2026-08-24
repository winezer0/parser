package kotlin

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractClass(t *testing.T) {
	src := []byte(`class User {
    private var name: String = ""
    
    fun getName(): String {
        return name
    }
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var classNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			classNode = n
			break
		}
	}
	if classNode == nil {
		t.Fatal("expected class node 'User' not found")
	}
}

func TestExtractFunction(t *testing.T) {
	src := []byte(`fun getUser(id: Int): String {
    return "user"
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "getUser" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'getUser' not found")
	}
}

func TestExtractObject(t *testing.T) {
	src := []byte(`object Config {
    const val MAX_SIZE = 1024
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var objNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Config" {
			objNode = n
			break
		}
	}
	if objNode == nil {
		t.Fatal("expected object node 'Config' not found")
	}
}

func TestExtractImport(t *testing.T) {
	src := []byte(`import java.util.List

fun main() {
    val list = List<String>()
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var importNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindImport {
			importNode = n
			break
		}
	}
	if importNode == nil {
		t.Fatal("expected import node not found")
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "java.util" || result.ImportBindingFacts[0].LocalName != "List" {
		t.Fatalf("unexpected import binding facts: %#v", result.ImportBindingFacts)
	}
}

func TestExtractImportAlias(t *testing.T) {
	src := []byte(`import pkg.Factory as F

fun main() {
    F.create()
}

`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var importNode *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindImport && node.Name == "F" {
			importNode = node
			break
		}
	}
	if importNode == nil {
		t.Fatal("expected aliased import node not found")
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "pkg" || result.ImportBindingFacts[0].LocalName != "F" || result.ImportBindingFacts[0].ImportedName != "Factory" {
		t.Fatalf("unexpected aliased import binding facts: %#v", result.ImportBindingFacts)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeImports && edge.Alias == "F" {
			if edge.Meta[basetypes.MetaImportedName] != "Factory" || edge.Meta[basetypes.MetaImportPath] != "pkg" {
				t.Fatalf("unexpected alias binding meta: %#v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("expected aliased import edge not found")
}

func TestExtractWildcardImportBinding(t *testing.T) {
	result, err := NewKotlinExtractor().Extract("test.kt", []byte(`import kotlinx.coroutines.*

fun main() {}
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "kotlinx.coroutines" {
			if fact.BindingKind != basetypes.ImportBindingKindWildcard || fact.LocalName != "*" || fact.ImportedName != "*" {
				t.Fatalf("wildcard binding = %#v", fact)
			}
			return
		}
	}
	t.Fatal("expected Kotlin wildcard import binding")
}

func TestExtractProperty(t *testing.T) {
	src := []byte(`val name: String = "test"
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var propNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable && n.Name == "name" {
			propNode = n
			break
		}
	}
	if propNode == nil {
		t.Fatal("expected property node 'name' not found")
	}
}

func TestExtractFunctionShape(t *testing.T) {
	src := []byte(`fun getUser(id: Int, active: Boolean): String {
    return "user"
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "getUser" {
			funcID = n.ID
			if n.ArgCount == nil || !n.ArgCount.Contains(2) {
				t.Fatalf("expected arg count 2, got %#v", n.ArgCount)
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) != 2 || params[0] != "id" || params[1] != "active" {
				t.Fatalf("unexpected params meta: %#v", n.Meta[basetypes.MetaParams])
			}
			if n.Meta[basetypes.MetaReturnType] != "String" {
				t.Fatalf("expected return_type String, got %#v", n.Meta[basetypes.MetaReturnType])
			}
			break
		}
	}
	if funcID == "" {
		t.Fatal("expected function node 'getUser' not found")
	}
	assertKotlinTypeShapeTargetKind(t, result.Edges, funcID, basetypes.EdgeReturns, "String")
	assertKotlinTypeShapeTargetKind(t, result.Edges, "", basetypes.EdgeTypedAs, "Int")
}

func assertKotlinTypeShapeTargetKind(t *testing.T, edges []*basetypes.Edge, from string, kind basetypes.EdgeKind, name string) {
	t.Helper()
	for _, edge := range edges {
		if edge == nil || edge.Kind != kind {
			continue
		}
		if from != "" && edge.From != from {
			continue
		}
		if strings.Contains(edge.To, "::[type]::["+name+"]") {
			return
		}
		if strings.Contains(edge.To, "::[function]::["+name+"]") {
			t.Fatalf("%s target %q must use KindType, not KindFunction", kind, edge.To)
		}
	}
	t.Fatalf("expected %s target type %q", kind, name)
}

func TestExtractCallEdge(t *testing.T) {
	src := []byte(`fun b() {
}

fun a() {
    b()
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && string(edge.From) != "" {
			if edge.ArgCount == nil || !edge.ArgCount.Contains(0) {
				t.Fatalf("expected call arg count 0, got %#v", edge.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected call edge not found")
}

func TestExtractMemberCallPreservesParameterReceiverType(t *testing.T) {
	src := []byte(`class Alpha { fun run() {} }

class Invoker {
    fun invoke(worker: Alpha) { worker.run() }
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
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
	src := []byte(`class Alpha { fun run() {} }
class Beta { fun run() {} }
class Invoker {
    fun invoke() {
        val worker: Alpha = Alpha()
        worker.run()
    }
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src, nil)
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

func TestExtractMemberCallInfersConstructorReceiverType(t *testing.T) {
	src := []byte(`class Alpha { fun run() {} }
class Invoker {
    fun invoke() {
        val worker = Alpha()
        worker.run()
    }
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
			return
		}
	}
	t.Fatal("expected constructor-inferred receiver type Alpha")
}

func TestExtractStaticCallEdge(t *testing.T) {
	src := []byte(`class Factory {
    companion object Named {
        fun create(): Factory {
            return Factory()
        }
    }
}

fun load(): Factory {
    return Factory.create()
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Factory" && edge.Meta[basetypes.MetaDispatch] == basetypes.MetaDispatchStatic {
			return
		}
	}
	t.Fatal("expected static companion call edge not found")
}

func TestExtractStaticReadEdge(t *testing.T) {
	src := []byte(`class Factory {
    companion object Named {
        const val VERSION: String = "1"
    }
}

fun version(): String {
    return Factory.VERSION
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Factory" && edge.Meta[basetypes.MetaDispatch] == basetypes.MetaDispatchStatic {
			return
		}
	}
	t.Fatal("expected static companion read edge not found")
}

func TestExtractLambdaCaptureEdge(t *testing.T) {
	src := []byte(`fun buildGreeting(prefix: String): (String) -> String {
    return { name ->
        prefix + name
    }
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.Meta != nil && edge.Meta[basetypes.MetaName] == "prefix" {
			return
		}
	}
	t.Fatal("expected lambda capture edge not found")
}

func TestExtractMethod(t *testing.T) {
	src := []byte(`class UserService {
    fun getUser(id: Int): String {
        return "user"
    }
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getUser" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'getUser' not found")
	}
	if methodNode.ArgCount == nil || !methodNode.ArgCount.Contains(1) {
		t.Fatalf("expected method arg count 1, got %#v", methodNode.ArgCount)
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "UserService" {
		t.Fatalf("expected receiver UserService, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == methodNode.ID {
			return
		}
	}
	t.Fatal("expected member_of edge for method not found")
}

func TestExtractAliasStaticCallAndRead(t *testing.T) {
	src := []byte(`import pkg.Factory as F

class Factory {
    companion object Named {
        const val VERSION: String = "1"
        fun create(): Factory {
            return Factory()
        }
    }
}

fun load(): Factory {
    val version = F.VERSION
    return F.create()
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var foundStaticCall bool
	var foundStaticRead bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Factory" && edge.Meta[basetypes.MetaDispatch] == basetypes.MetaDispatchStatic {
			foundStaticCall = true
		}
		if edge.Kind == basetypes.EdgeReads && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Factory" && edge.Meta[basetypes.MetaDispatch] == basetypes.MetaDispatchStatic {
			foundStaticRead = true
		}
	}
	if !foundStaticCall {
		t.Fatal("expected alias static call edge not found")
	}
	if !foundStaticRead {
		t.Fatal("expected alias static read edge not found")
	}
}
