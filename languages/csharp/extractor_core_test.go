package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractClass(t *testing.T) {
	src := []byte(`namespace App.Core;

public class UserService { }
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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

func TestExtractTopLevelStatementsFact(t *testing.T) {
	result, err := NewCSharpExtractor().Extract("Program.cs", []byte("using System;\nConsole.WriteLine(\"hello\");\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) == 0 || result.Nodes[0].Meta[basetypes.MetaTopLevelStatements] != true {
		t.Fatalf("file metadata = %#v, want top-level statements fact", result.Nodes[0].Meta)
	}
}

func TestExtractClassWithoutTopLevelStatementsHasNoFact(t *testing.T) {
	result, err := NewCSharpExtractor().Extract("Program.cs", []byte("public class Program { static void Main() {} }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) == 0 || result.Nodes[0].Meta[basetypes.MetaTopLevelStatements] == true {
		t.Fatalf("file metadata = %#v, class-only file must not have top-level fact", result.Nodes[0].Meta)
	}
}

func TestExtractMethodFunctionShape(t *testing.T) {
	src := []byte(`public class UserService {
    public string GetUser(int id, bool active) {
        return "ok";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "GetUser" {
			if n.ArgCount == nil || !n.ArgCount.Contains(2) {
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
			if n.ArgCount == nil || !n.ArgCount.Contains(2) {
				t.Fatalf("expected callee arg count 2, got %#v", n.ArgCount)
			}
		}
	}
	if callerNode == nil || calleeNode == nil {
		t.Fatal("expected caller or callee node not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerNode.ID && edge.To == calleeNode.ID {
			if edge.ArgCount == nil || !edge.ArgCount.Contains(2) {
				t.Fatalf("expected edge arg count 2, got %#v", edge.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected resolved calls edge not found")
}

// TestExtractStaticProcessStartCallPreservesReceiverAndMethod verifies framework-like static calls.
func TestExtractStaticProcessStartCallPreservesReceiverAndMethod(t *testing.T) {
	src := []byte(`using System.Diagnostics;

namespace common {
    public class VulnParent {
        public void Exec(string cmd) {
            Process.Start("cmd.exe", "/c " + cmd);
        }
    }
}
`)
	result, err := NewCSharpExtractor().Extract("common/VulnParent.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Method == "Start" || target.Name == "Start" {
			if target.TypeName != "Process" {
				t.Fatalf("Process.Start target type = %q, want Process", target.TypeName)
			}
			if edge.Meta[basetypes.MetaReceiverType] != "Process" {
				t.Fatalf("Process.Start receiver metadata = %#v, want Process", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected Process.Start call edge")
}

// TestExtractParameterReceiverCallPreservesDeclaredType verifies cross-file method targets.
func TestExtractParameterReceiverCallPreservesDeclaredType(t *testing.T) {
	src := []byte(`class Invoker {
    void Invoke(Alpha worker) { worker.Run(); }
}
`)
	result, err := NewCSharpExtractor().Extract("Invoker.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Method != "Run" {
			continue
		}
		if target.TypeName != "Alpha" {
			t.Fatalf("parameter receiver target type = %q, want Alpha", target.TypeName)
		}
		if edge.Meta[basetypes.MetaReceiverType] != "Alpha" {
			t.Fatalf("parameter receiver metadata = %#v, want Alpha", edge.Meta[basetypes.MetaReceiverType])
		}
		return
	}
	t.Fatal("expected parameter receiver call edge")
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
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var importFound bool
	var runNode *basetypes.Node
	var nameNode *basetypes.Node
	var readNode *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindImport && node.Name == "WorkerAlias" {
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
	if len(result.ImportBindingFacts) != 1 {
		t.Fatalf("expected one structured using fact, got %#v", result.ImportBindingFacts)
	}
	fact := result.ImportBindingFacts[0]
	if fact.ImportPath != "App.Core.Worker" || fact.LocalName != "WorkerAlias" || fact.ImportedName != "Worker" {
		t.Fatalf("unexpected using fact: %#v", fact)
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
	result, err := extractor.Extract("test.cs", src, nil)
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
	result, err := extractor.Extract("test.cs", src, nil)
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
	result, err := extractor.Extract("test.cs", src, nil)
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
