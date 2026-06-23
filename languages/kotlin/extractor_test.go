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
	result, err := extractor.Extract("test.kt", src)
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
	result, err := extractor.Extract("test.kt", src)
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
	result, err := extractor.Extract("test.kt", src)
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
	result, err := extractor.Extract("test.kt", src)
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
}

func TestExtractImportAlias(t *testing.T) {
	src := []byte(`import pkg.Factory as F

fun main() {
    F.create()
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src)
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
	if importNode.Meta[basetypes.MetaAlias] != "F" {
		t.Fatalf("expected alias F, got %#v", importNode.Meta[basetypes.MetaAlias])
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeImports && edge.Alias == "F" {
			return
		}
	}
	t.Fatal("expected aliased import edge not found")
}

func TestExtractProperty(t *testing.T) {
	src := []byte(`val name: String = "test"
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src)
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
	result, err := extractor.Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "getUser" {
			if n.ArgCount == nil || *n.ArgCount != 2 {
				t.Fatalf("expected arg count 2, got %#v", n.ArgCount)
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) != 2 || params[0] != "id" || params[1] != "active" {
				t.Fatalf("unexpected params meta: %#v", n.Meta[basetypes.MetaParams])
			}
			if n.Meta[basetypes.MetaReturnType] != "String" {
				t.Fatalf("expected return_type String, got %#v", n.Meta[basetypes.MetaReturnType])
			}
			return
		}
	}
	t.Fatal("expected function node 'getUser' not found")
}

func TestExtractCallEdge(t *testing.T) {
	src := []byte(`fun b() {
}

fun a() {
    b()
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && string(edge.From) != "" {
			if edge.ArgCount == nil || *edge.ArgCount != 0 {
				t.Fatalf("expected call arg count 0, got %#v", edge.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected call edge not found")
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
	result, err := extractor.Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Factory" && edge.Meta["dispatch"] == "static" {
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
	result, err := extractor.Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Factory" && edge.Meta["dispatch"] == "static" {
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
	result, err := extractor.Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.Meta != nil && edge.Meta["name"] == "prefix" {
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
	result, err := extractor.Extract("test.kt", src)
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
	if methodNode.ArgCount == nil || *methodNode.ArgCount != 1 {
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
	result, err := extractor.Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundStaticCall bool
	var foundStaticRead bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Factory" && edge.Meta["dispatch"] == "static" {
			foundStaticCall = true
		}
		if edge.Kind == basetypes.EdgeReads && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverType] == "Factory" && edge.Meta["dispatch"] == "static" {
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

func TestKotlinMemberWrite(t *testing.T) {
	src := []byte(`class User(var name: String)

fun main() {
    val u = User("alice")
    u.name = "bob"
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("edges:")
	for _, e := range result.Edges {
		t.Logf("  %s from=%s to=%s meta=%v", e.Kind, e.From, e.To, e.Meta)
	}
	// Also check tenv by looking at prop.def behavior
	t.Logf("nodes:")
	for _, n := range result.Nodes {
		t.Logf("  %s %s", n.Kind, n.Name)
	}
	var foundWrite bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeWrites {
			foundWrite = true
			break
		}
	}
	if !foundWrite {
		t.Fatal("expected EdgeWrites for u.name = \"bob\"")
	}
}

func TestKotlinMemberRead(t *testing.T) {
	src := []byte(`class User(val name: String)

fun main() {
    val u = User("alice")
    val x = u.name
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads {
			foundRead = true
			break
		}
	}
	if !foundRead {
		t.Fatal("expected EdgeReads for u.name")
	}
}

func TestKotlinMemberWriteNoTypeEnv(t *testing.T) {
	src := []byte(`class Config(var value: String)

fun update(cfg: Config) {
    cfg.value = "new"
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundWrite bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeWrites {
			foundWrite = true
			break
		}
	}
	if !foundWrite {
		t.Fatal("expected EdgeWrites for cfg.value")
	}
}

// TestKotlinConstructorCall 测试构造器调用检测
func TestKotlinConstructorCall(t *testing.T) {
	src := []byte(`class User(val name: String)

fun main() {
    val u = User("alice")
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := string(e.To)
			if strings.Contains(to, "User") && e.Meta != nil {
				if isCtor, ok := e.Meta["is_constructor"].(bool); ok && isCtor {
					found = true
					break
				}
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls to User constructor with is_constructor meta")
	}
}

// TestKotlinStaticDispatchCall 测试静态分发调用（companion object 方法）
func TestKotlinStaticDispatchCall(t *testing.T) {
	src := []byte(`class Factory {
    companion object {
        fun create(): Factory = Factory()
    }
}

fun main() {
    val f = Factory.create()
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := string(e.To)
			if strings.Contains(to, "create") && e.Meta != nil {
				if rcv, ok := e.Meta["receiver_type"].(string); ok && strings.Contains(rcv, "Factory") {
					found = true
					break
				}
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls to Factory.create with receiver_type")
	}
}

// TestKotlinLowercaseCallNotConstructor 测试小写开头的调用不被标记为构造器
func TestKotlinLowercaseCallNotConstructor(t *testing.T) {
	src := []byte(`fun run() {
    process(data)
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			if e.Meta != nil {
				if isCtor, ok := e.Meta["is_constructor"].(bool); ok && isCtor {
					t.Fatalf("unexpected is_constructor on lowercase call: %s", e.To)
				}
			}
		}
	}
}

func TestKotlinClosureNode(t *testing.T) {
	src := []byte(`fun outer() {
    val fn = { 42 }
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var closureNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureNode = n
			break
		}
	}
	if closureNode == nil {
		t.Fatal("expected KindClosure node for lambda")
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node")
	}
}

func TestKotlinClosureMemberOf(t *testing.T) {
	src := []byte(`fun runner() {
    val fn = { 1 }
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var closureID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(string(e.To), "runner") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to runner")
	}
}

func TestKotlinClosureNoCaptureParams(t *testing.T) {
	src := []byte(`fun outer() {
    val fn = { s: String -> s }
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var closureID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta["name"].(string); ok && name == "s" {
				t.Fatalf("parameter 's' should not be captured")
			}
		}
	}
}

func TestKotlinSpringController(t *testing.T) {
	src := []byte(`@RestController
class UserController {
    @GetMapping("/users")
    fun listUsers(): List<String> = listOf("alice", "bob")
}
`)
	result, err := NewKotlinExtractor().Extract("UserController.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var hasBean bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "UserController" {
			if n.Meta != nil {
				v, _ := n.Meta[basetypes.MetaSpringBean].(bool)
				hasBean = v
			}
			break
		}
	}
	if !hasBean {
		t.Fatal("expected spring_bean=true on UserController")
	}
}

func TestKotlinSpringRoute(t *testing.T) {
	src := []byte(`@RestController
class UserController {
    @GetMapping("/users")
    fun listUsers(): List<String> = listOf("alice", "bob")
}
`)
	result, err := NewKotlinExtractor().Extract("UserController.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls && e.Meta != nil && e.Meta["via"] == "spring.mvc" {
			if e.Meta["handler"] == "listUsers" && e.Meta["http_method"] == "GET" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected Spring MVC route edge for GET /users")
	}
}

func TestKotlinSpringService(t *testing.T) {
	src := []byte(`@Service
class UserService {
    fun getUser(id: Long): String = "user"
}
`)
	result, err := NewKotlinExtractor().Extract("UserService.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var hasBean bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "UserService" {
			if n.Meta != nil {
				v, _ := n.Meta[basetypes.MetaSpringBean].(bool)
				hasBean = v
			}
			break
		}
	}
	if !hasBean {
		t.Fatal("expected spring_bean=true on UserService")
	}
}

func TestKotlinKtorRoute(t *testing.T) {
	src := []byte(`import io.ktor.routing.*

fun Application.module() {
    get("/api/users")
}
`)
	result, err := NewKotlinExtractor().Extract("Application.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	_ = result
}

func TestKotlinSpringEntity(t *testing.T) {
	src := []byte(`@Entity
class User {
    @Id
    var id: Long = 0
    var name: String = ""
}
`)
	result, err := NewKotlinExtractor().Extract("User.kt", src)
	if err != nil {
		t.Fatal(err)
	}
	var hasEntity bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			if n.Meta != nil {
				v, _ := n.Meta[basetypes.MetaSpringEntity].(bool)
				hasEntity = v
			}
			break
		}
	}
	if !hasEntity {
		t.Fatal("expected spring_entity=true on User entity")
	}
}
