package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

func TestExtractClass(t *testing.T) {
	src := []byte(`namespace App.Core;

public class UserService { }
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "UserService" {
			return
		}
	}
	t.Fatal("expected class node not found")
}

func TestExtractMethodFunctionShape(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetUser(int id, bool active) {
        return "ok";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "GetUser" {
			if n.ArgCount == nil || *n.ArgCount != 2 {
				t.Fatalf("expected arg count 2, got %#v", n.ArgCount)
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) != 2 || params[0] != "id" || params[1] != "active" {
				t.Fatalf("unexpected params: %#v", n.Meta[basetypes.MetaParams])
			}
			if n.Meta[basetypes.MetaReturnType] != "string" && n.Meta[basetypes.MetaReturnType] != "String" {
				t.Fatalf("unexpected return_type: %#v", n.Meta[basetypes.MetaReturnType])
			}
			return
		}
	}
	t.Fatal("expected method node not found")
}

func TestExtractMethodCallArgCount(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetName(string prefix, int id) {
        return "ok";
    }
}

public class Controller {
    public string Read() {
        var service = new UserService();
        return service.GetName("u", 1);
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
			if n.ArgCount == nil || *n.ArgCount != 2 {
				t.Fatalf("expected callee arg count 2, got %#v", n.ArgCount)
			}
		}
	}
	if callerNode == nil || calleeNode == nil {
		t.Fatal("expected caller or callee node not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerNode.ID && edge.To == calleeNode.ID {
			if edge.ArgCount == nil || *edge.ArgCount != 2 {
				t.Fatalf("expected edge arg count 2, got %#v", edge.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected resolved calls edge not found")
}

func TestExtractUsingAliasAndConsume(t *testing.T) {
	src := []byte(`using WorkerAlias = App.Core.Worker;

public class Worker {
    public static string Run() {
        return "ok";
    }

    public string Name { get; set; }
}

public class Controller {
    public string Read() {
        WorkerAlias value = new WorkerAlias();
        value.Name = "x";
        return WorkerAlias.Run() + value.Name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	var importFound bool
	var runNode *basetypes.Node
	var nameNode *basetypes.Node
	var readNode *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindImport && node.Name == "WorkerAlias" {
			if node.Meta[basetypes.MetaAlias] != "WorkerAlias" {
				t.Fatalf("expected alias WorkerAlias, got %#v", node.Meta[basetypes.MetaAlias])
			}
			importFound = true
		}
		if node.Kind == basetypes.KindMethod && node.Name == "Run" {
			runNode = node
		}
		if node.Kind == basetypes.KindMethod && node.Name == "Read" {
			readNode = node
		}
		if node.Kind == basetypes.KindField && node.Name == "Name" {
			nameNode = node
		}
	}
	if !importFound || runNode == nil || readNode == nil || nameNode == nil {
		t.Fatal("expected alias import, run method, read method, and Name field")
	}
	var foundCall bool
	var foundRead bool
	var foundWrite bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeImports && edge.Alias == "WorkerAlias" {
			foundCall = true
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == readNode.ID && edge.To == runNode.ID {
			foundCall = true
		}
		if edge.Kind == basetypes.EdgeReads && edge.From == readNode.ID && edge.To == nameNode.ID {
			foundRead = true
		}
		if edge.Kind == basetypes.EdgeWrites && edge.From == readNode.ID && edge.To == nameNode.ID {
			foundWrite = true
		}
	}
	if !foundCall {
		t.Fatal("expected alias import edge and resolved static call edge")
	}
	if !foundRead {
		t.Fatal("expected alias-backed property read edge")
	}
	if !foundWrite {
		t.Fatal("expected alias-backed property write edge")
	}
}

func TestExtractStaticFieldNodeMeta(t *testing.T) {
	src := []byte(`public class Settings {
    public static string Name;
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "Name" && n.Meta[basetypes.MetaReceiver] == "Settings" {
			if n.Meta[basetypes.MetaIsStatic] != true {
				t.Fatalf("expected static field meta, got %#v", n.Meta)
			}
			return
		}
	}
	t.Fatal("expected static field node not found")
}

func TestExtractStaticPropertyNodeMeta(t *testing.T) {
	src := []byte(`public class Settings {
    public static string Name { get; set; }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "Name" && n.Meta[basetypes.MetaReceiver] == "Settings" {
			if n.Meta[basetypes.MetaIsStatic] != true {
				t.Fatalf("expected static property meta, got %#v", n.Meta)
			}
			return
		}
	}
	t.Fatal("expected static property node not found")
}

func TestExtractExtendsImplementsEdges(t *testing.T) {
	src := []byte(`public interface IWorker { }
public class WorkerBase { }
public class UserService : WorkerBase, IWorker { }
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundExtends bool
	var foundImplements bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeExtends {
			foundExtends = true
		}
		if edge.Kind == basetypes.EdgeImplements {
			foundImplements = true
		}
	}
	if !foundExtends {
		t.Fatal("expected extends edge not found")
	}
	if !foundImplements {
		t.Fatal("expected implements edge not found")
	}
}

func TestExtractResolvedMethodCallEdgeForExplicitLocalType(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetName() {
        return "ok";
    }
}

public class Controller {
    public string Read() {
        UserService service = null;
        return service.GetName();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
	t.Fatal("expected resolved calls edge from Read to UserService.GetName not found")
}

func TestExtractResolvedMethodCallEdgeForVarLocalType(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetName() {
        return "ok";
    }
}

public class Controller {
    public string Read() {
        var service = new UserService();
        return service.GetName();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
	t.Fatal("expected resolved calls edge from Read to var service.GetName not found")
}

func TestExtractResolvedMethodCallEdgeForVarFactoryReturn(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetName() {
        return "ok";
    }
}

public class Factory {
    public UserService Build() {
        return new UserService();
    }
}

public class Controller {
    public string Read() {
        Factory factory = new Factory();
        var service = factory.Build();
        return service.GetName();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
	t.Fatal("expected resolved calls edge from Read to var factory.Build().GetName not found")
}

func TestExtractResolvedMethodCallEdgeForVarImplicitFactoryReturn(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetName() {
        return "ok";
    }
}

public class Controller {
    public UserService Build() {
        return new UserService();
    }

    public string Read() {
        var service = Build();
        return service.GetName();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
	t.Fatal("expected resolved calls edge from Read to var Build().GetName not found")
}

func TestExtractResolvedMethodCallEdgeForStaticReceiver(t *testing.T) {
	src := []byte(`public class UserService {
    public static string GetName() {
        return "ok";
    }
}

public class Controller {
    public string Read() {
        return UserService.GetName();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
	t.Fatal("expected resolved calls edge from Read to UserService.GetName static call not found")
}

func TestExtractResolvedMethodCallEdgeForFactoryChainReceiver(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetName() {
        return "ok";
    }
}

public class Factory {
    public UserService Build() {
        return new UserService();
    }
}

public class Controller {
    public string Read() {
        Factory factory = new Factory();
        return factory.Build().GetName();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
	t.Fatal("expected resolved calls edge from Read to factory.Build().GetName not found")
}

func TestExtractResolvedMethodCallEdgeForStaticFactoryChainReceiver(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetName() {
        return "ok";
    }
}

public class Factory {
    public static UserService Build() {
        return new UserService();
    }
}

public class Controller {
    public string Read() {
        return Factory.Build().GetName();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
	t.Fatal("expected resolved calls edge from Read to Factory.Build().GetName not found")
}

func TestExtractResolvedMethodCallEdgeForVarChainReturn(t *testing.T) {
	src := []byte(`public class Factory {
    public Worker Build() {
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
        Factory factory = new Factory();
        var name = factory.Build().GetName();
        return name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src)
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
	t.Fatal("expected resolved calls edge from Read to var factory.Build().GetName return not found")
}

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
	result, err := extractor.Extract("test.cs", src)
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
	result, err := extractor.Extract("test.cs", src)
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
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}

	var foundEvent bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "MyEvent" && n.Meta["is_event"] == true {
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
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}

	var foundIndexer bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == ".indexer" && n.Meta["is_indexer"] == true {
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
	result, err := extractor.Extract("test.cs", src)
	if err != nil {
		t.Fatal(err)
	}

	var foundEvent bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "CustomEvent" && n.Meta["is_event"] == true {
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
	result, err := NewCSharpExtractor().Extract("UsersController.cs", src)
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
	result, err := NewCSharpExtractor().Extract("UsersController.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls && e.Meta != nil && e.Meta[basetypes.MetaVia] == "aspnet.action" {
			if e.Meta["handler"] == "ListUsers" && e.Meta["http_method"] == "GET" && e.Meta["route_path"] == "/users" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected ASP.NET action edge for GET /users")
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
	result, err := NewCSharpExtractor().Extract("UsersController.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls && e.Meta != nil && e.Meta[basetypes.MetaVia] == "aspnet.action" {
			t.Fatal("should not emit ASP.NET edges without Microsoft.AspNetCore import")
		}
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
	result, err := NewCSharpExtractor().Extract("AppDbContext.cs", src)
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
	result, err := NewCSharpExtractor().Extract("AppDbContext.cs", src)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeConsumes && e.Meta != nil && e.Meta[basetypes.MetaVia] == "efcore.dbset" {
			if e.Meta["entity_type"] == "User" {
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
	result, err := NewCSharpExtractor().Extract("User.cs", src)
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
