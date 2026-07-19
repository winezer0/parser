package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFieldWriteEdgeForExplicitLocalType(t *testing.T) {
	src := []byte(`public class UserService {
    public string Name;
}

public class Controller {
    public void Write() {
        UserService service = null;
        service.Name = "ok";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpWriteEdge(t, result, "Write", "Name", "UserService")
}

func TestExtractPropertyWriteEdgeForVarLocalType(t *testing.T) {
	src := []byte(`public class UserService {
    public string Name { get; set; }
}

public class Controller {
    public void Write() {
        var service = new UserService();
        service.Name = "ok";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpWriteEdge(t, result, "Write", "Name", "UserService")
}

func TestExtractPropertyWriteEdgeForThisReceiver(t *testing.T) {
	src := []byte(`public class Controller {
    public string Name { get; set; }

    public void Write() {
        this.Name = "ok";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpWriteEdge(t, result, "Write", "Name", "Controller")
}

func TestExtractPropertyWriteEdgeForStaticReceiver(t *testing.T) {
	src := []byte(`public class Settings {
    public static string Name { get; set; }
}

public class Controller {
    public void Write() {
        Settings.Name = "ok";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpWriteEdge(t, result, "Write", "Name", "Settings")
	assertCSharpWriteEdgeStaticAccess(t, result, "Write", "Name", "Settings")
}

func TestExtractPropertyWriteEdgeForChainReceiver(t *testing.T) {
	src := []byte(`public class Profile {
    public string Name { get; set; }
}

public class UserService {
    public Profile Profile { get; set; }
}

public class Factory {
    public UserService Build() {
        return new UserService();
    }
}

public class Controller {
    public void Write() {
        Factory factory = new Factory();
        factory.Build().Profile.Name = "ok";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpWriteEdge(t, result, "Write", "Name", "Profile")
}

func TestExtractPropertyWriteEdgeForStaticChainReceiver(t *testing.T) {
	src := []byte(`public class Profile {
    public static string Name { get; set; }
}

public class UserService {
    public Profile Profile { get; set; }
}

public class Factory {
    public static UserService Build() {
        return new UserService();
    }
}

public class Controller {
    public void Write() {
        Factory.Build().Profile.Name = "ok";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpWriteEdge(t, result, "Write", "Name", "Profile")
}

func assertCSharpWriteEdgeStaticAccess(t *testing.T, result *basetypes.ExtractionResult, callerName string, fieldName string, receiverType string) {
	t.Helper()
	var callerNode *basetypes.Node
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == callerName {
			callerNode = n
		}
		if n.Kind == basetypes.KindField && n.Name == fieldName && n.Meta[basetypes.MetaReceiver] == receiverType {
			fieldNode = n
		}
	}
	if callerNode == nil || fieldNode == nil {
		t.Fatalf("expected caller %s and field %s.%s", callerName, receiverType, fieldName)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.From == callerNode.ID && edge.To == fieldNode.ID {
			if edge.Meta[basetypes.MetaIsStaticAccess] != true {
				t.Fatalf("expected static write access meta, got %#v", edge.Meta)
			}
			return
		}
	}
	t.Fatalf("expected static writes edge from %s to %s.%s not found", callerName, receiverType, fieldName)
}

func assertCSharpWriteEdge(t *testing.T, result *basetypes.ExtractionResult, callerName string, fieldName string, receiverType string) {
	t.Helper()
	var callerNode *basetypes.Node
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == callerName {
			callerNode = n
		}
		if n.Kind == basetypes.KindField && n.Name == fieldName && n.Meta[basetypes.MetaReceiver] == receiverType {
			fieldNode = n
		}
	}
	if callerNode == nil {
		t.Fatalf("expected caller method %s not found", callerName)
	}
	if fieldNode == nil {
		t.Fatalf("expected field/property %s on %s not found", fieldName, receiverType)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.From == callerNode.ID && edge.To == fieldNode.ID {
			if edge.Meta[basetypes.MetaReceiverType] != receiverType {
				t.Fatalf("expected receiver_type %s, got %#v", receiverType, edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatalf("expected writes edge from %s to %s.%s not found", callerName, receiverType, fieldName)
}
