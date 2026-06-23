package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFieldNodeAndMemberOfEdge(t *testing.T) {
	src := []byte(`class User {
public:
    int age;
};
`)

	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := basetypes.NodeString("")
	classID := basetypes.NodeString("")
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "age" {
			fieldID = node.ID
			if node.Meta[basetypes.MetaReceiver] != "User" {
				t.Fatalf("expected receiver User, got %#v", node.Meta[basetypes.MetaReceiver])
			}
			if node.Meta[basetypes.MetaFieldType] != "int" {
				t.Fatalf("expected field_type int, got %#v", node.Meta[basetypes.MetaFieldType])
			}
		}
		if node.Kind == basetypes.KindType && node.Name == "User" {
			classID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("expected field node age")
	}
	if classID == "" {
		t.Fatal("expected class node User")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == fieldID && edge.To == classID {
			return
		}
	}
	t.Fatal("expected member_of edge from field to class")
}

func TestExtractFieldReadEdgeForExplicitLocalType(t *testing.T) {
	src := []byte(`class User {
public:
    int age;
};

void run() {
    User user;
    int value = user.age;
}
`)

	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}

	callerID := findTestCppFuncID(result, "run")
	fieldID := basetypes.NodeString("")
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "age" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("expected field node age")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == callerID && edge.To == fieldID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected read edge from run to User.age")
}

func TestExtractFieldWriteEdgeForExplicitLocalType(t *testing.T) {
	src := []byte(`class User {
public:
    int age;
};

void run() {
    User user;
    user.age = 1;
}
`)

	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}

	callerID := findTestCppFuncID(result, "run")
	fieldID := basetypes.NodeString("")
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "age" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("expected field node age")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.From == callerID && edge.To == fieldID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected write edge from run to User.age")
}

func TestExtractFieldReadEdgeForChainReceiver(t *testing.T) {
	src := []byte(`class User {
public:
    int age;
};

class Factory {
public:
    User Build();
};

User Factory::Build() { return User(); }

void run() {
    Factory factory;
    int value = factory.Build().age;
}
`)

	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}

	callerID := findTestCppFuncID(result, "run")
	fieldID := basetypes.NodeString("")
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "age" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("expected field node age")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == callerID && edge.To == fieldID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected chained read edge from run to User.age")
}

func findTestCppFuncID(result *basetypes.ExtractionResult, name string) basetypes.NodeString {
	for _, n := range result.Nodes {
		if n != nil && n.Kind == basetypes.KindFunction && n.Name == name {
			return n.ID
		}
	}
	return ""
}
