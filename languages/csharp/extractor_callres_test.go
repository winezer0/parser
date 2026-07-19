package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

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
	t.Fatal("expected resolved calls edge from Read to var factory.Build().GetName return not found")
}
