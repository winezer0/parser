package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp/framework"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func TestExtractResolvedMethodCallEdgeForVarStaticFactoryReturn(t *testing.T) {
	src := []byte(`public class Factory {
    public static Worker Build() {
        return new Worker();
    }
}

public class Worker {
    public string GetName() {
        return "ok";
    }
}

public class Controller {
    public string Read() {
        var name = Factory.Build().GetName();
        return name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var callerNode *basetypes.Node
	var calleeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "Read" {
			callerNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "GetName" {
			calleeNode = n
		}
	}
	if callerNode == nil {
		t.Fatal("expected caller method Read not found")
	}
	if calleeNode == nil {
		t.Fatal("expected callee method GetName not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerNode.ID && edge.To == calleeNode.ID {
			return
		}
	}
	t.Fatal("expected resolved calls edge from Read to var Factory.Build().GetName return not found")
}

func TestExtractResolvedMethodCallEdgeForThisReceiver(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetName() {
        return "ok";
    }

    public string Read() {
        return this.GetName();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var callerNode *basetypes.Node
	var calleeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "Read" {
			callerNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "GetName" {
			calleeNode = n
		}
	}
	if callerNode == nil {
		t.Fatal("expected caller method Read not found")
	}
	if calleeNode == nil {
		t.Fatal("expected callee method GetName not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerNode.ID && edge.To == calleeNode.ID {
			return
		}
	}
	t.Fatal("expected resolved calls edge from Read to this.GetName not found")
}

func TestBuildCSharpDeferredCallForThisReceiver(t *testing.T) {
	src := []byte(`public class UserService {
    public string Read() {
        return this.GetName();
    }
}
`)
	tree, err := prequery.ParseFile(src, NewCSharpHandler().Grammar())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	var invocation *sitter.Node
	var findInvocation func(node *sitter.Node)
	findInvocation = func(node *sitter.Node) {
		if node == nil || invocation != nil {
			return
		}
		if node.Type() == "invocation_expression" {
			invocation = node
			return
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			findInvocation(node.NamedChild(index))
		}
	}
	findInvocation(tree.RootNode())
	if invocation == nil {
		t.Fatal("expected invocation_expression node")
	}
	call := buildCSharpDeferredCall(invocation, src)
	if call.name != "GetName" {
		t.Fatalf("unexpected call name: %#v", call)
	}
	if call.receiver != "this" {
		t.Fatalf("unexpected call receiver: %#v", call)
	}
}

func TestExtractEventFieldDeclaration(t *testing.T) {
	src := []byte(`using System;

class Publisher {
    public event EventHandler MyEvent;
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundEvent bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "MyEvent" && n.Meta[basetypes.MetaIsEvent] == true {
			foundEvent = true
			break
		}
	}
	if !foundEvent {
		t.Fatal("expected event field 'MyEvent' with is_event meta not found")
	}

	var foundMemberOf bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf {
			foundMemberOf = true
			break
		}
	}
	if !foundMemberOf {
		t.Fatal("expected member_of edge for event field not found")
	}
}

func TestExtractIndexerDeclaration(t *testing.T) {
	src := []byte(`using System;

class ListWrapper {
    public string this[int index] {
        get { return ""; }
        set { }
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundIndexer bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == ".indexer" && n.Meta[basetypes.MetaIsIndexer] == true {
			foundIndexer = true
			break
		}
	}
	if !foundIndexer {
		t.Fatal("expected indexer node '.indexer' with is_indexer meta not found")
	}
}

func TestExtractEventAccessorDeclarations(t *testing.T) {
	src := []byte(`using System;

class Publisher {
    public event EventHandler CustomEvent {
        add { }
        remove { }
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundEvent bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "CustomEvent" && n.Meta[basetypes.MetaIsEvent] == true {
			foundEvent = true
			break
		}
	}
	if !foundEvent {
		t.Fatal("expected event field 'CustomEvent' (with accessors) and is_event meta not found")
	}
}

func TestCSharpAspNetController(t *testing.T) {
	src := []byte(`using Microsoft.AspNetCore.Mvc;

namespace App.Controllers;

[ApiController]
public class UsersController { }
`)
	result, err := NewCSharpExtractor().Extract("UsersController.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "UsersController" {
			if n.Meta != nil {
				v, _ := n.Meta[basetypes.MetaAspnetController].(bool)
				found = v
			}
			break
		}
	}
	if !found {
		t.Fatal("expected aspnet_controller=true on UsersController")
	}
}

func TestCSharpAspNetRoute(t *testing.T) {
	src := []byte(`using Microsoft.AspNetCore.Mvc;

[ApiController]
public class UsersController {
    [HttpGet("/users")]
    public string ListUsers() {
        return "ok";
    }
}
`)
	result, err := NewCSharpExtractor().Extract("UsersController.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkASPNet {
			handlers, _ := n.Meta[basetypes.MetaRouteHandlers].([]string)
			hasHandler := false
			for _, handler := range handlers {
				if handler == "ListUsers" {
					hasHandler = true
					break
				}
			}
			if hasHandler && n.Meta[basetypes.MetaHTTPMethod] == "GET" && n.Meta[basetypes.MetaPath] == "/users" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected ASP.NET route event for GET /users")
	}
	hasProvides := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeProvides {
			hasProvides = true
			break
		}
	}
	if !hasProvides {
		t.Fatal("expected EdgeProvides for ASP.NET route handler")
	}
	nodesByID := make(map[string]*basetypes.Node, len(result.Nodes))
	for _, node := range result.Nodes {
		if node != nil {
			nodesByID[node.ID] = node
		}
	}
	checked := false
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeEmits {
			continue
		}
		target := nodesByID[edge.To]
		if target == nil || target.Meta[basetypes.MetaFramework] != basetypes.FrameworkASPNet {
			continue
		}
		source := nodesByID[edge.From]
		if source == nil || !basetypes.IsScopeNodeKind(source.Kind) {
			t.Fatalf("ASP.NET route source is not an emitted scope node: %#v", edge)
		}
		checked = true
	}
	if !checked {
		t.Fatal("expected ASP.NET route EdgeEmits edge")
	}
}

func TestCSharpAzureFunctionHTTPTrigger(t *testing.T) {
	src := []byte(`using Microsoft.Azure.Functions.Worker;

public class UserFunctions {
    [Function("Users")]
    public string Run([HttpTrigger(AuthorizationLevel.Function, "get", "post", Route = "users/{id}")] object request) {
        return "ok";
    }
}
`)
	result, err := NewCSharpExtractor().Extract("UserFunctions.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"GET": false, "POST": false}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkASPNet {
			continue
		}
		if node.Meta[basetypes.MetaPath] != "/users/{p1}" || node.Meta[basetypes.MetaRouterFrameworkProof] != "azure_functions_http_trigger" {
			continue
		}
		method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
		if _, ok := want[method]; ok {
			want[method] = true
		}
	}
	for method, found := range want {
		if !found {
			t.Fatalf("missing Azure Functions %s route", method)
		}
	}
}

func TestCSharpAspNetRouteRegistrationDoesNotEmitCall(t *testing.T) {
	result, err := NewCSharpExtractor().Extract("UsersController.cs", []byte(`using Microsoft.AspNetCore.Mvc;

public class UsersController {
    [HttpGet("/users")]
    public string ListUsers() { return "ok"; }
}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls {
			t.Fatalf("ASP.NET route registration emitted EdgeCalls: %#v", edge)
		}
	}
}

func TestCSharpAspNetRouteWithoutMethodIsSkipped(t *testing.T) {
	src := []byte(`using Microsoft.AspNetCore.Mvc;

[ApiController]
public class UsersController {
    [HttpGet("/invalid")]
    public string ListUsers() { return "ok"; }
}`)
	tree, err := prequery.ParseFile(src, NewCSharpHandler().Grammar())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	var attrList *sitter.Node
	var methodNode *sitter.Node
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "method_declaration" {
			methodNode = node
		}
		if node.Type() == "attribute_list" && node.Parent() != nil && node.Parent().Type() == "method_declaration" {
			attrList = node
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			visit(node.NamedChild(index))
		}
	}
	visit(tree.RootNode())
	if attrList == nil || methodNode == nil {
		t.Fatal("expected method attribute and declaration")
	}

	result := &basetypes.ExtractionResult{}
	fileID := basetypes.ToNode{NodeKind: basetypes.KindFile, Name: "UsersController.cs", FilePath: "UsersController.cs", IsResolved: true}.ToNodeID()
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "UsersController.cs", FileID: fileID, Language: basetypes.LanguageCSharp, Result: result})
	frameworkHandler := framework.Handler{
		OwnerAt:   func(*sitter.Node) string { return "" },
		Container: findEnclosingCSharpContainerNode,
	}
	frameworkHandler.EmitAction(attrList, methodNode, src, em)
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeEmits {
			t.Fatalf("route without an indexed method emitted EdgeEmits: %#v", edge)
		}
	}
}

func TestCSharpAspNetNoImport(t *testing.T) {
	src := []byte(`[ApiController]
public class UsersController {
    [HttpGet("/users")]
    public string ListUsers() {
        return "ok";
    }
}
`)
	result, err := NewCSharpExtractor().Extract("UsersController.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits {
			for _, n := range result.Nodes {
				if n.ID == e.To && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkASPNet {
					t.Fatal("should not emit ASP.NET routes without Microsoft.AspNetCore import")
				}
			}
		}
	}
}

// TestCSharpAspNetMinimalAPIGroup verifies grouped Minimal API routes and filters.
func TestCSharpAspNetMinimalAPIGroup(t *testing.T) {
	src := []byte(`var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();
var api = app.MapGroup("/api");
var users = api.MapGroup("/users");
users.MapGet("/{id}", GetUser);
users.MapPatch("/", (User user) => user).AddEndpointFilter<AuthFilter>();
app.MapPost("/health", Health);`)
	result, err := NewCSharpExtractor().Extract("Program.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"GET": "/{p1}", "PATCH": "/", "POST": "/health"}
	groups := map[string]bool{"/api": false, "/users": false}
	var lambdaBound, filterFound bool
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkASPNet {
			method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
			if node.Meta[basetypes.MetaPath] == want[method] {
				delete(want, method)
			}
			if node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationGroup {
				path, _ := node.Meta[basetypes.MetaPath].(string)
				if _, ok := groups[path]; ok {
					groups[path] = true
				}
			}
			if method == "PATCH" {
				handlers, _ := node.Meta[basetypes.MetaRouteHandlers].([]string)
				middlewares, _ := node.Meta[basetypes.MetaRouteMiddlewares].([]string)
				lambdaBound = len(handlers) == 1 && handlers[0] != ""
				filterFound = len(middlewares) == 1 && middlewares[0] == "AuthFilter"
			}
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing Minimal API routes: %#v", want)
	}
	for path, found := range groups {
		if !found {
			t.Fatalf("missing MapGroup fact %s", path)
		}
	}
	if !lambdaBound || !filterFound {
		t.Fatalf("lambda/filter missing: lambda=%v filter=%v", lambdaBound, filterFound)
	}
}

// TestCSharpAspNetMinimalMapMethods emits every declared HTTP method.
func TestCSharpAspNetMinimalMapMethods(t *testing.T) {
	src := []byte(`var app = WebApplication.Create();
app.MapMethods("/items", new[] { "GET", "HEAD" }, HandleItems);`)
	result, err := NewCSharpExtractor().Extract("Program.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkASPNet && node.Meta[basetypes.MetaPath] == "/items" {
			method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
			methods[method] = true
		}
	}
	if !methods["GET"] || !methods["HEAD"] {
		t.Fatalf("MapMethods methods = %#v", methods)
	}
}

func TestCSharpEFCoreDbContext(t *testing.T) {
	src := []byte(`using Microsoft.EntityFrameworkCore;

public class AppDbContext : DbContext {
    public DbSet<User> Users { get; set; }
}

public class User {
    public int Id { get; set; }
    public string Name { get; set; }
}
`)
	result, err := NewCSharpExtractor().Extract("AppDbContext.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "AppDbContext" {
			if n.Meta != nil {
				v, _ := n.Meta[basetypes.MetaEFCoreDbContext].(bool)
				found = v
			}
			break
		}
	}
	if !found {
		t.Fatal("expected efcore_dbcontext=true on AppDbContext")
	}
}

func TestCSharpEFCoreDbSet(t *testing.T) {
	src := []byte(`using Microsoft.EntityFrameworkCore;

public class AppDbContext : DbContext {
    public DbSet<User> Users { get; set; }
}

public class User {
    public int Id { get; set; }
}
`)
	result, err := NewCSharpExtractor().Extract("AppDbContext.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeConsumes && len(e.Vias) == 1 && e.Vias[0] == basetypes.ViaEFCoreDbSet {
			if e.Meta[basetypes.MetaEntityType] == "User" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EF Core DbSet edge consuming User type")
	}
}

func TestCSharpEFCoreEntity(t *testing.T) {
	src := []byte(`using Microsoft.EntityFrameworkCore;
using System.ComponentModel.DataAnnotations;
using System.ComponentModel.DataAnnotations.Schema;

[Table("users")]
public class User {
    [Key]
    public int Id { get; set; }
}
`)
	result, err := NewCSharpExtractor().Extract("User.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			if n.Meta != nil {
				v, _ := n.Meta[basetypes.MetaEFCoreEntity].(bool)
				found = v
			}
			break
		}
	}
	if !found {
		t.Fatal("expected efcore_entity=true on User")
	}
}
