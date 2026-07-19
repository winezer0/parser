package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFieldReadEdgeForExplicitLocalType(t *testing.T) {
	src := []byte(`public class UserService {
    public string Name;
}

public class Controller {
    public string Read() {
        UserService service = null;
        return service.Name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpReadEdge(t, result, "Read", "Name", "UserService")
}

func TestExtractPropertyReadEdgeForVarLocalType(t *testing.T) {
	src := []byte(`public class UserService {
    public string Name { get; set; }
}

public class Controller {
    public string Read() {
        var service = new UserService();
        return service.Name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpReadEdge(t, result, "Read", "Name", "UserService")
}

func TestExtractPropertyReadEdgeForThisReceiver(t *testing.T) {
	src := []byte(`public class Controller {
    public string Name { get; set; }

    public string Read() {
        return this.Name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpReadEdge(t, result, "Read", "Name", "Controller")
}

func TestExtractPropertyReadEdgeForStaticReceiver(t *testing.T) {
	src := []byte(`public class Settings {
    public static string Name { get; set; }
}

public class Controller {
    public string Read() {
        return Settings.Name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpReadEdge(t, result, "Read", "Name", "Settings")
	assertCSharpReadEdgeStaticAccess(t, result, "Read", "Name", "Settings")
}

func TestExtractPropertyReadEdgeForChainReceiver(t *testing.T) {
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
    public string Read() {
        Factory factory = new Factory();
        return factory.Build().Profile.Name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpReadEdge(t, result, "Read", "Name", "Profile")
}

func TestExtractPropertyReadEdgeForStaticChainReceiver(t *testing.T) {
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
    public string Read() {
        return Factory.Build().Profile.Name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCSharpReadEdge(t, result, "Read", "Name", "Profile")
}

func assertCSharpReadEdgeStaticAccess(t *testing.T, result *basetypes.ExtractionResult, callerName string, fieldName string, receiverType string) {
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
		if edge.Kind == basetypes.EdgeReads && edge.From == callerNode.ID && edge.To == fieldNode.ID {
			if edge.Meta[basetypes.MetaIsStaticAccess] != true {
				t.Fatalf("expected static read access meta, got %#v", edge.Meta)
			}
			return
		}
	}
	t.Fatalf("expected static reads edge from %s to %s.%s not found", callerName, receiverType, fieldName)
}

func assertCSharpReadEdge(t *testing.T, result *basetypes.ExtractionResult, callerName string, fieldName string, receiverType string) {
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
		if edge.Kind == basetypes.EdgeReads && edge.From == callerNode.ID && edge.To == fieldNode.ID {
			if edge.Meta[basetypes.MetaReceiverType] != receiverType {
				t.Fatalf("expected receiver_type %s, got %#v", receiverType, edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatalf("expected reads edge from %s to %s.%s not found", callerName, receiverType, fieldName)
}
