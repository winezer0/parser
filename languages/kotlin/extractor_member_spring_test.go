package kotlin

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/pipeline"
)

func TestKotlinMemberWrite(t *testing.T) {
	src := []byte(`class User(var name: String)

fun main() {
    val u = User("alice")
    u.name = "bob"
}
`)
	result, err := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("edges:")
	for _, e := range result.Edges {
		t.Logf("  %s from=%s to=%s meta=%v", e.Kind, e.From, e.To, e.Meta)
	}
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
	result, err := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("test.kt", src, nil)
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
	result, err := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("test.kt", src, nil)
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

func TestKotlinMemberAccessUsesFieldTargetsAtBothEntrances(t *testing.T) {
	src := []byte(`class Box(var value: Int)

fun run(box: Box, input: Int) {
    box.value = input
    val copy = box.value
}
`)

	for _, tc := range []struct {
		name      string
		extractor *pipeline.ExtractPipeline
	}{
		{name: "default", extractor: NewKotlinExtractor()},
		{name: "full", extractor: NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.extractor.Extract("test.kt", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var reads, writes int
			for _, edge := range result.Edges {
				if edge == nil || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) {
					continue
				}
				target := result.EdgeTargetIdentity(edge)
				if target.NodeKind != basetypes.KindField {
					t.Fatalf("property access target kind = %q, edge=%#v", target.NodeKind, edge)
				}
				if edge.Kind == basetypes.EdgeReads {
					reads++
				} else {
					writes++
				}
			}
			if reads == 0 || writes == 0 {
				t.Fatalf("expected reads and writes, got reads=%d writes=%d; edges=%#v", reads, writes, result.Edges)
			}
		})
	}
}

// TestKotlinConstructorCall test constructor call detection
func TestKotlinConstructorCall(t *testing.T) {
	src := []byte(`class User(val name: String)

fun main() {
    val u = User("alice")
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := result.EdgeTargetIdentity(e).SymbolName()
			if strings.Contains(to, "User") && e.Meta != nil {
				if isCtor, ok := e.Meta[basetypes.MetaIsConstructor].(bool); ok && isCtor {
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

// TestKotlinStaticDispatchCall tests static distribution call (companion object method)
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
	result, err := NewKotlinExtractor().Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := result.EdgeTargetIdentity(e).SymbolName()
			if strings.Contains(to, "create") && e.Meta != nil {
				if rcv, ok := e.Meta[basetypes.MetaReceiverType].(string); ok && strings.Contains(rcv, "Factory") {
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

// TestKotlinLowercaseCallNotConstructor tests that calls starting with lowercase will not be marked as constructors
func TestKotlinLowercaseCallNotConstructor(t *testing.T) {
	src := []byte(`fun run() {
    process(data)
}
`)
	result, err := NewKotlinExtractor().Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			if e.Meta != nil {
				if isCtor, ok := e.Meta[basetypes.MetaIsConstructor].(bool); ok && isCtor {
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
	result, err := NewKotlinExtractor().Extract("test.kt", src, nil)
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
	if strings.Contains(closureNode.ID, "#closure@+") {
		t.Fatalf("expected canonical closure ID, got %s", closureNode.ID)
	}
	toNode := closureNode.IdentityTarget()
	if toNode.NodeKind != basetypes.KindClosure {
		t.Fatalf("closure ID kind mismatch: got %q", toNode.NodeKind)
	}
	if toNode.Name != langnaming.MakeClosureName(2) {
		t.Fatalf("closure ID name mismatch: got %q", toNode.Name)
	}
	if toNode.FilePath != "test.kt" {
		t.Fatalf("closure ID file mismatch: got %q", toNode.FilePath)
	}
	if toNode.StartLine != 2 {
		t.Fatalf("closure ID line mismatch: got %d", toNode.StartLine)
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
	result, err := NewKotlinExtractor().Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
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
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && result.EdgeTargetIdentity(e).Name == "runner" {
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
	result, err := NewKotlinExtractor().Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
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
			if name, ok := e.Meta[basetypes.MetaName].(string); ok && name == "s" {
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
	result, err := NewKotlinExtractor().Extract("UserController.kt", src, nil)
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
	result, err := NewKotlinExtractor().Extract("UserController.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkSpring {
			handlers, _ := n.Meta[basetypes.MetaRouteHandlers].([]string)
			hasHandler := false
			for _, handler := range handlers {
				if handler == "listUsers" {
					hasHandler = true
					break
				}
			}
			if hasHandler && n.Meta[basetypes.MetaHTTPMethod] == "GET" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected Spring MVC route event for GET /users")
	}
	hasProvides := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeProvides {
			hasProvides = true
			break
		}
	}
	if !hasProvides {
		t.Fatal("expected EdgeProvides for Spring MVC route handler")
	}
}

func TestKotlinSpringService(t *testing.T) {
	src := []byte(`@Service
class UserService {
    fun getUser(id: Long): String = "user"
}
`)
	result, err := NewKotlinExtractor().Extract("UserService.kt", src, nil)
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
	result, err := NewKotlinExtractor().Extract("Application.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	foundRoute := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkKtor {
			if n.Meta[basetypes.MetaHTTPMethod] == "GET" && n.Meta[basetypes.MetaPath] == "/api/users" {
				foundRoute = true
				break
			}
		}
	}
	if !foundRoute {
		t.Fatal("expected Ktor route event for GET /api/users")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			t.Fatalf("Ktor route registration must not emit EdgeCalls: %#v", e)
		}
	}
}

func TestKotlinKtorRouteWithNamedHandler(t *testing.T) {
	src := []byte(`import io.ktor.routing.*

fun Application.module() {
    get("/api/users", ::listUsers)
}

fun listUsers() {}
`)
	result, err := NewKotlinExtractor().Extract("Application.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	foundHandler := false
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindEvent || n.Meta[basetypes.MetaFramework] != basetypes.FrameworkKtor {
			continue
		}
		handlers, _ := n.Meta[basetypes.MetaRouteHandlers].([]string)
		for _, handler := range handlers {
			if handler == "listUsers" {
				foundHandler = true
			}
		}
	}
	if !foundHandler {
		t.Fatal("expected Ktor route handler metadata")
	}
	hasProvides := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeProvides {
			hasProvides = true
			break
		}
	}
	if !hasProvides {
		t.Fatal("expected EdgeProvides for named Ktor route handler")
	}
}

func TestKotlinKtorHTTPMethods(t *testing.T) {
	src := []byte(`import io.ktor.server.routing.*

fun Application.module() {
    get("/api/users") {}
    post("/api/users") {}
    put("/api/users") {}
    delete("/api/users/{id}") {}
    patch("/api/users/{id}") {}
    head("/api/health") {}
    options("/api/users") {}
}
`)
	result, err := NewKotlinExtractor().Extract("Application.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantMethods := map[string]bool{
		"GET": true, "POST": true, "PUT": true, "DELETE": true,
		"PATCH": true, "HEAD": true, "OPTIONS": true,
	}
	gotMethods := make(map[string]int)
	routeCount := 0
	parameterizedRoutes := 0
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindEvent || n.Meta[basetypes.MetaFramework] != basetypes.FrameworkKtor {
			continue
		}
		routeCount++
		method, _ := n.Meta[basetypes.MetaHTTPMethod].(string)
		gotMethods[method]++
		if method == "DELETE" || method == "PATCH" {
			parameterizedRoutes++
			if n.Meta[basetypes.MetaPath] != "/api/users/{p1}" {
				t.Fatalf("expected normalized parameterized Ktor path, got %#v", n.Meta[basetypes.MetaPath])
			}
			params, _ := n.Meta[basetypes.MetaPathParams].([]string)
			if len(params) != 1 || params[0] != "id" {
				t.Fatalf("expected Ktor route parameter metadata, got %#v", n.Meta[basetypes.MetaPathParams])
			}
		}
	}
	if routeCount != len(wantMethods) {
		t.Fatalf("expected %d Ktor route events, got %d", len(wantMethods), routeCount)
	}
	for method := range wantMethods {
		if gotMethods[method] != 1 {
			t.Fatalf("expected one Ktor %s route, got %d", method, gotMethods[method])
		}
	}
	if parameterizedRoutes != 2 {
		t.Fatalf("expected two parameterized Ktor routes, got %d", parameterizedRoutes)
	}
}

func TestKotlinKtorRootRouteAndNonRouteCalls(t *testing.T) {
	src := []byte(`import io.ktor.routing.*

fun Application.module() {
    get("") {}
    get("/api/users") {}
    getUser("/api/not-a-route")
    route("/api/group") {}
}
`)
	result, err := NewKotlinExtractor().Extract("Application.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	routePaths := make(map[string]int)
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkKtor {
			path, _ := n.Meta[basetypes.MetaPath].(string)
			routePaths[path]++
		}
	}
	if routePaths["/"] != 1 || routePaths["/api/users"] != 1 || len(routePaths) != 2 {
		t.Fatalf("expected Ktor root and /api/users routes, got %#v", routePaths)
	}
}

func TestKotlinKtorRouteDoesNotTreatPlainCallsAsRoutes(t *testing.T) {
	src := []byte(`fun Application.module() {
    get("/api/not-ktor") {}
}
`)
	result, err := NewKotlinExtractor().Extract("Application.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkKtor {
			t.Fatalf("plain get call was incorrectly classified as Ktor route: %#v", n.Meta)
		}
	}
}

func TestKotlinSpringEntity(t *testing.T) {
	src := []byte(`@Entity
class User {
    @Id
    var id: Long = 0
    var name: String = ""
}
`)
	result, err := NewKotlinExtractor().Extract("User.kt", src, nil)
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
