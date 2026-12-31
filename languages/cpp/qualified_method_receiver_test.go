package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppQualifiedTypeReceiverResolvesMethod checks a namespace-qualified local type.
func TestCppQualifiedTypeReceiverResolvesMethod(t *testing.T) {
	const source = `namespace api {
class Client { public: int ping() { return 1; } };
}
int run(api::Client client) { return client.ping(); }
`
	result, err := NewCppExtractor().Extract("qualified_receiver.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := findCppFuncNodeID(result, "run")
	if owner == "" {
		t.Fatal("missing run owner")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.From != owner || edge.Line != 4 {
			continue
		}
		if !result.EdgeTargetIdentity(edge).IsResolved || edge.Meta[basetypes.MetaReceiverType] != "api::Client" {
			t.Fatalf("qualified receiver call=%#v", edge)
		}
		return
	}
	t.Fatal("missing qualified Client.ping call")
}

// TestCppQualifiedTypeReceiverResolvesField checks a namespace-qualified field receiver.
func TestCppQualifiedTypeReceiverResolvesField(t *testing.T) {
	const source = `namespace api { class Client { public: int value; }; }
int readQualified(api::Client client) { return client.value; }
`
	result, err := NewCppExtractor().Extract("qualified_field.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, field := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "readQualified" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindField && node.Name == "value" {
			field = node.ID
		}
	}
	if owner == "" || field == "" {
		t.Fatalf("owner=%q field=%q", owner, field)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.Line == 2 {
			if edge.To != field || edge.Meta[basetypes.MetaReceiverType] != "api::Client" {
				t.Fatalf("qualified field read=%#v, want field=%q receiver=api::Client", edge, field)
			}
			return
		}
	}
	t.Fatal("missing qualified Client.value read")
}

// TestCppQualifiedReceiverDoesNotBorrowSameNamedNamespaceMember checks exact namespace lookup.
func TestCppQualifiedReceiverDoesNotBorrowSameNamedNamespaceMember(t *testing.T) {
	const source = `namespace api {
class Client { public: int ping() { return 1; } };
}
namespace other {
class Client { public: int ping() { return 2; } };
}
int runOther(other::Client client) { return client.ping(); }
`
	result, err := NewCppExtractor().Extract("qualified_collision.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, target := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "runOther" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "ping" && node.TypeName == "other::Client" && node.PkgName == "other" {
			target = node.ID
		}
	}
	if owner == "" || target == "" {
		t.Fatalf("owner=%q target=%q", owner, target)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == owner && edge.Line == 7 {
			if edge.To != target || edge.Meta[basetypes.MetaReceiverType] != "other::Client" {
				t.Fatalf("qualified collision call=%#v, want target=%q", edge, target)
			}
			return
		}
	}
	t.Fatal("missing other::Client.ping call")
}
